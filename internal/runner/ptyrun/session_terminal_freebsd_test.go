//go:build freebsd

package ptyrun

import (
	"context"
	"errors"
	"os/exec"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"

	"github.com/nao1215/atago/internal/spec"
)

// TestRun_ParallelFastExitOutputNotLostWithForksAlongside is the FreeBSD
// shape of the fast-exit loss: when a session leader exits while its
// controlling terminal is open in another process, the kernel revokes the
// terminal and discards what the master has not read. Any slave handle in
// atago is inherited by whatever another goroutine forks meanwhile, so pty
// steps run side by side with plain commands, as a parallel scenario does.
// Before the trampoline, 8 starts at a time lost about a third of the
// transcripts.
func TestRun_ParallelFastExitOutputNotLostWithForksAlongside(t *testing.T) {
	stop := make(chan struct{})
	var forks sync.WaitGroup
	for range 4 {
		forks.Add(1)
		go func() {
			defer forks.Done()
			for {
				select {
				case <-stop:
					return
				default:
				}
				_ = exec.CommandContext(context.Background(), "true").Run()
			}
		}()
	}
	defer func() {
		close(stop)
		forks.Wait()
	}()

	var lost atomic.Int64
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 25 {
				res, _, err := Run(context.Background(), &spec.PTY{Command: "echo done"}, t.TempDir(), nil)
				if err != nil {
					t.Errorf("Run: %v", err)
					return
				}
				if !strings.Contains(string(res.Stdout), "done") {
					lost.Add(1)
				}
			}
		}()
	}
	wg.Wait()
	if n := lost.Load(); n > 0 {
		t.Fatalf("%d of 200 transcripts lost the program's output", n)
	}
}

// TestStartChild_ReportsAnExecFailureAsStartWould pins the trampoline's error
// path: a program that cannot be executed fails StartChild with the error
// cmd.Start would have returned, and leaves no process behind.
func TestStartChild_ReportsAnExecFailureAsStartWould(t *testing.T) {
	master, _, err := OpenSessionTerminal(24, 80)
	if err != nil {
		t.Fatalf("OpenSessionTerminal: %v", err)
	}
	defer master.Close()

	const missing = "/nonexistent/atago-pty-program"
	cmd := exec.CommandContext(context.Background(), missing)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true}
	err = StartChild(cmd, master)
	if !errors.Is(err, syscall.ENOENT) {
		t.Fatalf("StartChild = %v, want ENOENT", err)
	}
	if !strings.Contains(err.Error(), missing) {
		t.Fatalf("StartChild error %q does not name the program", err)
	}
	if cmd.ProcessState == nil {
		t.Fatalf("the trampoline was not reaped")
	}
}
