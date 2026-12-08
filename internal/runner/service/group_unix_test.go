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
	if _, err := p.Signal("TERM"); err != nil {
		t.Fatalf("Signal(TERM) error = %v", err)
	}
	if mustWaitExit(t, p, 500*time.Millisecond) {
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
			if _, err := p.Signal(tt.signal); err != nil {
				t.Fatalf("Signal() error = %v", err)
			}
			if !mustWaitExit(t, p, 5*time.Second) {
				t.Fatal("the service did not exit")
			}
			e, ok := p.ExitStatus()
			if !ok || e.Code != tt.want {
				t.Errorf("ExitStatus() = %+v, %v; want code %d, true", e, ok, tt.want)
			}
		})
	}
}

// TestStart_LauncherServiceBecomesReady proves readiness follows the process
// group: a launcher that starts the real server in the background and exits 0
// has not ended the service, so the probe keeps waiting for the server.
func TestStart_LauncherServiceBecomesReady(t *testing.T) {
	t.Parallel()
	const launcher = `sh -c 'echo $$ > server.pid; sleep 0.3; echo up > ready.txt; echo serving; exec sleep 300' >server.log 2>&1 &`
	tests := []struct {
		name  string
		ready *spec.Ready
	}{
		{"file", &spec.Ready{File: "ready.txt", Timeout: "5s"}},
		{"delay", &spec.Ready{Delay: "600ms", Timeout: "5s"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			wd := t.TempDir()
			svc := &spec.Service{Name: "launcher", Shell: spec.Bool(true), Command: launcher, Ready: tt.ready}
			p, _, err := Start(context.Background(), svc, wd)
			if p != nil {
				defer p.Stop()
			}
			if err != nil {
				t.Fatalf("Start() error = %v, want the launched server to become ready", err)
			}
			server := readPID(t, filepath.Join(wd, "server.pid"))
			if !pidAlive(server) {
				t.Fatalf("server %d is not running after readiness", server)
			}
		})
	}
}

// TestStart_LauncherServiceWhoseServerDiesIsNotReady proves the probe still
// ends when the whole group is gone, and names how the launcher ended.
func TestStart_LauncherServiceWhoseServerDiesIsNotReady(t *testing.T) {
	t.Parallel()
	svc := &spec.Service{
		Name:    "launcher",
		Shell:   spec.Bool(true),
		Command: `sh -c 'sleep 0.2; exit 4' >/dev/null 2>&1 &`,
		Ready:   &spec.Ready{File: "ready.txt", Timeout: "10s"},
	}
	start := time.Now()
	p, _, err := Start(context.Background(), svc, t.TempDir())
	if p != nil {
		defer p.Stop()
	}
	if err == nil || !errors.Is(err, errExitedEarly) {
		t.Fatalf("Start() error = %v, want the exited-early error", err)
	}
	if !strings.Contains(err.Error(), "exit status 0") {
		t.Errorf("error = %q, want the launcher's exit status", err)
	}
	if d := time.Since(start); d > 5*time.Second {
		t.Errorf("Start() took %s; the probe should end once the group is gone", d)
	}
}

// TestWaitExit_EndsWithItsContext proves a signal wait yields to cancellation:
// with a worker that ignores SIGTERM the group never empties, and the wait
// returns the context's error as soon as the run is canceled instead of
// running out its timeout.
func TestWaitExit_EndsWithItsContext(t *testing.T) {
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
	defer p.Stop()
	if _, err := p.Signal("TERM"); err != nil {
		t.Fatalf("Signal(TERM) error = %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(300*time.Millisecond, cancel)
	start := time.Now()
	exited, err := p.WaitExit(ctx, time.Hour)
	if exited || !errors.Is(err, context.Canceled) {
		t.Fatalf("WaitExit() = %v, %v; want false and the cancellation", exited, err)
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Errorf("WaitExit returned %s after a cancellation at 300ms", elapsed)
	}
}

// TestStart_CancelWhileStartingIsRaceFree is the regression for a data race
// the race detector caught: exec runs the cancel hook on its own goroutine as
// soon as the process starts, and that hook read the process group Start was
// still recording. A run canceled while a service starts must neither race nor
// leave the service behind.
func TestStart_CancelWhileStartingIsRaceFree(t *testing.T) {
	t.Parallel()
	svc := &spec.Service{Name: "s", Shell: spec.Bool(true), Command: "sleep 5"}
	for i := range 20 {
		ctx, cancel := context.WithCancel(context.Background())
		delay := time.Duration(i) * 100 * time.Microsecond
		go func() {
			time.Sleep(delay)
			cancel()
		}()
		p, _, _ := Start(ctx, svc, t.TempDir())
		if p != nil {
			p.Stop()
		}
		cancel()
	}
}

// withoutGroupHold makes the services the test starts take the path of a
// platform that cannot hold a process group (FreeBSD and the other BSDs). It
// changes a package variable, so a test using it must not be parallel.
func withoutGroupHold(t *testing.T) {
	t.Helper()
	prev := groupHoldable
	groupHoldable = func() bool { return false }
	t.Cleanup(func() { groupHoldable = prev })
}

// trappingLeader is a service whose leader traps sig and waits for a child in
// the foreground, the way a shell running a pipeline does: it ends only once
// the child does, so a signal that reaches the leader alone never ends it.
func trappingLeader(sig string) string {
	return `trap : ` + sig + `; sh -c 'echo $$ > child.pid; exec sleep 300'; echo child-ended`
}

// TestSignal_ReachesTheGroupWithoutHold proves a signal step reaches every
// member of the group on a platform that cannot hold the group. v0.33.0 sent
// it to the leader alone there, so a leader that traps INT and waits for its
// child never ended (ATG4302 on FreeBSD).
func TestSignal_ReachesTheGroupWithoutHold(t *testing.T) {
	withoutGroupHold(t)
	wd := t.TempDir()
	svc := &spec.Service{Name: "pipeline", Shell: spec.Bool(true), Command: trappingLeader("INT")}
	p, _, err := Start(context.Background(), svc, wd)
	if err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	defer p.Stop()
	child := readPID(t, filepath.Join(wd, "child.pid"))
	if _, err := p.Signal("INT"); err != nil {
		t.Fatalf("Signal(INT) error = %v", err)
	}
	if !mustWaitExit(t, p, 5*time.Second) {
		t.Fatal("the service did not exit within 5s after SIGINT: the signal did not reach its child")
	}
	if !waitGone(child, 2*time.Second) {
		t.Errorf("child %d survived SIGINT to the group", child)
	}
}

// TestStop_StopsTheGroupWithoutHold proves teardown's SIGTERM reaches every
// member of the group on a platform that cannot hold it. Sent to the leader
// alone, it left the leader waiting, SIGKILL then ended only the leader, and
// the child outlived atago.
func TestStop_StopsTheGroupWithoutHold(t *testing.T) {
	withoutGroupHold(t)
	wd := t.TempDir()
	svc := &spec.Service{Name: "pipeline", Shell: spec.Bool(true), Command: trappingLeader("TERM")}
	p, _, err := Start(context.Background(), svc, wd)
	if err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	child := readPID(t, filepath.Join(wd, "child.pid"))
	got := p.Stop()
	if !waitGone(child, 2*time.Second) {
		t.Fatalf("child %d survived Stop", child)
	}
	if !got.Terminated || got.Killed {
		t.Errorf("Stop() = %+v, want terminated by SIGTERM without SIGKILL", got)
	}
}
