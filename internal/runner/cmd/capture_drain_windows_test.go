//go:build windows

package cmd

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/nao1215/atago/internal/runner/procgroup"
	"github.com/nao1215/atago/internal/spec"
)

// withJob returns a context carrying a fresh registry, as the engine gives
// every scenario, so the step runs in a job atago can query.
func withJob(t *testing.T) context.Context {
	t.Helper()
	reg := procgroup.NewRegistry()
	t.Cleanup(func() { reg.StopAll() })
	return procgroup.WithRegistry(context.Background(), reg)
}

// TestRun_DrainDeadlineNamesTheHolder: when the pipe is still open 2s after the
// command exited and a process the step started is still running in the job,
// ATG4403 must name that process. Before, the message asserted a process
// outlived the command without having looked for one.
func TestRun_DrainDeadlineNamesTheHolder(t *testing.T) {
	t.Parallel()
	// Not t.TempDir(): the grandchild is still alive when the step returns; see
	// TestRun_CaptureFailureIsNotSilentEmptyOutput.
	//nolint:usetesting // Deliberate: TempDir's cleanup is fatal.
	wd, err := os.MkdirTemp("", "atago-holder-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(wd) })
	// Registered after the RemoveAll cleanup, so it runs first: the job is
	// emptied before the directory is removed.
	ctx := withJob(t)
	pidFile := filepath.Join(wd, "grandchild.pid")

	res, err := New().Run(ctx, &spec.Run{
		Command: helperCommand(),
		Env: map[string]string{
			"ATAGO_CMD_HELPER":         "lingering-writer-pid",
			"ATAGO_CMD_HELPER_PIDFILE": pidFile,
		},
	}, wd)
	if err == nil {
		t.Fatalf("Run() error = nil, Stdout %q; a pipe held past the grace must be reported", res.Stdout)
	}
	pid, rerr := os.ReadFile(pidFile)
	if rerr != nil {
		t.Fatalf("the helper wrote no grandchild pid: %v (Run error: %v)", rerr, err)
	}
	msg := err.Error()
	if !strings.Contains(msg, "ATG4403") {
		t.Errorf("error %q does not carry ATG4403", msg)
	}
	want := "pid " + strings.TrimSpace(string(pid)) + " (" + filepath.Base(os.Args[0]) + ")"
	if !strings.Contains(msg, want) {
		t.Errorf("error %q does not name the running grandchild %q", msg, want)
	}
	if !strings.Contains(msg, "outlived it") {
		t.Errorf("error %q lost the service: advice, which applies when a process is holding the pipe", msg)
	}
}

// TestRun_LateDrainWithNothingRunningSucceeds: a drain goroutine that is
// scheduled late (held back past the 2s grace here, by a loaded runner in the
// wild) must not turn into ATG4403 when the job shows nothing of the step is
// still running. The pipe has already closed; the output is complete and the
// step succeeds.
//
// Not parallel: drainStartHook is package state, and top-level parallel tests
// do not run while a sequential one does.
func TestRun_LateDrainWithNothingRunningSucceeds(t *testing.T) {
	drainStartHook = func() { time.Sleep(3 * time.Second) }
	t.Cleanup(func() { drainStartHook = nil })
	ctx := withJob(t)

	res, err := New().Run(ctx, &spec.Run{Command: `cmd /c echo complete-output`}, t.TempDir())
	if err != nil {
		t.Fatalf("Run() error = %v; a late drain with no live process must wait for EOF", err)
	}
	if got := strings.TrimSpace(string(res.Stdout)); got != "complete-output" {
		t.Errorf("Stdout = %q, want %q", res.Stdout, "complete-output")
	}
	if res.ExitCode != 0 {
		t.Errorf("ExitCode = %d, want 0", res.ExitCode)
	}
}
