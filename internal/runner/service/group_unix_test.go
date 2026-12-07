//go:build !windows

package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/nao1215/atago/internal/spec"
)

// pidAlive reports whether pid names a process that has not exited. A zombie
// counts as exited: it is a process that already ended and only waits for its
// parent to collect the status, and signal 0 still succeeds against it.
func pidAlive(pid int) bool {
	if err := syscall.Kill(pid, 0); errors.Is(err, syscall.ESRCH) {
		return false
	}
	if b, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid)); err == nil {
		if i := bytes.LastIndexByte(b, ')'); i >= 0 && i+2 < len(b) && b[i+2] == 'Z' {
			return false
		}
	}
	return true
}

// waitGone polls until pid has exited or d elapses.
func waitGone(pid int, d time.Duration) bool {
	deadline := time.Now().Add(d)
	for {
		if !pidAlive(pid) {
			return true
		}
		if time.Now().After(deadline) {
			return false
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// readPID waits for a service to publish a pid in path and registers a cleanup
// that kills it, so a failing assertion does not leave the process behind.
func readPID(t *testing.T, path string) int {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		if b, err := os.ReadFile(path); err == nil {
			if pid, err := strconv.Atoi(strings.TrimSpace(string(b))); err == nil && pid > 0 {
				t.Cleanup(func() { _ = syscall.Kill(pid, syscall.SIGKILL) })
				return pid
			}
		}
		if time.Now().After(deadline) {
			t.Fatalf("no pid published in %s", path)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// TestStop_StopsWhatTheLauncherLeftInItsGroup proves teardown follows the
// process group rather than the leader: a launcher that starts a server in the
// background and exits used to make Stop a no-op, and the server outlived atago.
func TestStop_StopsWhatTheLauncherLeftInItsGroup(t *testing.T) {
	t.Parallel()
	wd := t.TempDir()
	svc := &spec.Service{
		Name:    "launcher",
		Shell:   spec.Bool(true),
		Command: `sleep 300 >/dev/null 2>&1 & echo $! > child.pid`,
	}
	p, _, err := Start(context.Background(), svc, wd)
	if err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	pid := readPID(t, filepath.Join(wd, "child.pid"))
	select {
	case <-p.done:
	case <-time.After(5 * time.Second):
		t.Fatal("the launcher did not exit")
	}
	got := p.Stop()
	if !waitGone(pid, 2*time.Second) {
		t.Fatalf("the launcher's child %d survived Stop", pid)
	}
	if !got.Terminated || got.Killed {
		t.Errorf("Stop() = %+v, want terminated by SIGTERM without SIGKILL", got)
	}
}

// TestWaitExit_WaitsForEveryGroupMember proves the signal wait does not end
// when only the leader is gone: a worker that ignores SIGTERM is still the
// service, so the wait times out and teardown escalates to SIGKILL.
func TestWaitExit_WaitsForEveryGroupMember(t *testing.T) {
	t.Parallel()
	wd := t.TempDir()
	svc := &spec.Service{
		Name:  "server",
		Shell: spec.Bool(true),
		Command: `sh -c 'trap "" TERM; echo $$ > worker.pid; while :; do sleep 0.1; done' >/dev/null 2>&1 & ` +
			`while [ ! -s worker.pid ]; do sleep 0.01; done; echo booted; wait`,
		Ready: &spec.Ready{Log: "booted", Timeout: "5s"},
	}
	p, _, err := Start(context.Background(), svc, wd)
	if err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	worker := readPID(t, filepath.Join(wd, "worker.pid"))
	if err := p.Signal("TERM"); err != nil {
		t.Fatalf("Signal(TERM) error = %v", err)
	}
	if p.WaitExit(500 * time.Millisecond) {
		t.Fatalf("WaitExit reported the service gone while worker %d still runs", worker)
	}
	got := p.Stop()
	if !waitGone(worker, 2*time.Second) {
		t.Fatalf("worker %d survived Stop", worker)
	}
	if !got.Terminated || !got.Killed {
		t.Errorf("Stop() = %+v, want SIGTERM then SIGKILL", got)
	}
}

// TestExitStatus_ReportsHowTheLeaderEnded proves the exit status survives a
// stop: it is what a signal step judges a graceful shutdown by.
func TestExitStatus_ReportsHowTheLeaderEnded(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		command string
		signal  string
		want    int
	}{
		{"trap exits 3", `trap 'exit 3' TERM; echo booted; while :; do sleep 0.1; done`, "TERM", 3},
		{"default action of TERM", `echo booted; while :; do sleep 0.1; done`, "TERM", 128 + int(syscall.SIGTERM)},
		{"clean exit", `trap 'exit 0' INT; echo booted; while :; do sleep 0.1; done`, "INT", 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			svc := &spec.Service{Name: "s", Shell: spec.Bool(true), Command: tt.command, Ready: &spec.Ready{Log: "booted", Timeout: "5s"}}
			p, _, err := Start(context.Background(), svc, t.TempDir())
			if err != nil {
				t.Fatalf("Start() error = %v", err)
			}
			defer p.Stop()
			if err := p.Signal(tt.signal); err != nil {
				t.Fatalf("Signal() error = %v", err)
			}
			if !p.WaitExit(5 * time.Second) {
				t.Fatal("the service did not exit")
			}
			code, desc, ok := p.ExitStatus()
			if !ok || code != tt.want {
				t.Errorf("ExitStatus() = %d, %q, %v; want %d, true", code, desc, ok, tt.want)
			}
		})
	}
}
