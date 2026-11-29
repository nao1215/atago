//go:build windows

package ptyrun

import (
	"context"
	"errors"
	"os/exec"
	"runtime"
	"strconv"

	"github.com/nao1215/atago/internal/diag"
	runnercmd "github.com/nao1215/atago/internal/runner/cmd"

	"github.com/nao1215/atago/internal/conpty"
	"github.com/nao1215/atago/internal/runner"
	"github.com/nao1215/atago/internal/spec"
)

// Run executes p.Command inside a Windows pseudo-console (ConPTY) and drives the
// expect/send session against it via the shared driveSession core, so pty specs
// that were POSIX-only now run on Windows too (follow-up to #78). The loader
// still accepts pty steps on every platform; here they execute instead of
// returning the old "unsupported" error. ConPTY needs Windows 10 (1809) or
// later — an older host gets one clear execution error (exit 4).
func Run(ctx context.Context, p *spec.PTY, workdir string, env []string, options ...Option) (*runner.Result, *ExpectFailure, error) {
	if !conpty.IsAvailable() {
		return nil, nil, diag.UnsupportedOnPlatform.Errorf("pty steps need ConPTY, which requires Windows 10 version 1809 or later (gate the scenario with `skip: {os: windows}` for older hosts)")
	}

	cmdLine, err := conpty.CommandLine(p.Command, p.Shell != nil && *p.Shell)
	if err != nil {
		return nil, nil, err
	}

	dir := workdir
	if p.Cwd != "" {
		dir = runnercmd.ResolveDir(workdir, p.Cwd)
	}

	rows, cols := defaultRows, defaultCols
	if p.Rows > 0 {
		rows = p.Rows
	}
	if p.Cols > 0 {
		cols = p.Cols
	}

	// env is whatever the engine resolved (clear_env/pass_env already applied):
	// nil inherits the parent's environment; a non-nil slice starts the child
	// from exactly that set.
	// The console host in Windows drops the kitty graphics protocol on its way
	// through (#676), so a step that emulates a graphics terminal runs behind
	// the Windows Terminal host atago bundles instead. Every other step keeps
	// the in-box host.
	start := conpty.Start
	if p.Graphics != "" {
		start = conpty.StartOpenConsole
	}
	cpty, err := start(cmdLine, dir, env, rows, cols)
	if errors.Is(err, conpty.ErrNoOpenConsole) {
		return nil, nil, diag.UnsupportedOnPlatform.Errorf("pty `graphics: kitty` on Windows needs the Windows Terminal console host, which atago bundles only for amd64 and arm64, not %s (gate the scenario with `skip: {os: windows}`)", runtime.GOARCH)
	}
	if err != nil {
		return nil, nil, diag.CommandNotStarted.Errorf("pty: start %q: %w", p.Command, err)
	}

	pid := cpty.Pid()
	// The teardown below runs precisely when ctx is done — a session timeout or
	// an abort — so it keeps ctx's VALUES and drops its cancellation: handing
	// taskkill an already-cancelled context would kill the killer before it
	// reached the tree.
	teardown := context.WithoutCancel(ctx)

	// Reap in one place, mirroring the POSIX runner. cpty.Wait blocks on the
	// process handle and returns its exit code; a parent-context cancel that
	// unblocks it early, or an unreadable code, maps to -1. On a normal run the
	// parent context stays alive, so Wait blocks until the child exits; on
	// abort/timeout driveSession kills the tree, which lets Wait return. The
	// buffered channel lets a kill path drain the code later.
	exitCh := make(chan int, 1)
	go func() { exitCh <- cpty.Wait(ctx) }()

	proc := ptyProcess{
		rw:        cpty,
		exit:      exitCh,
		kill:      func() { killTree(teardown, pid) },
		closeTerm: func() { _ = cpty.Close() },
		// ResizePseudoConsole notifies the ConPTY client of the new size, which
		// is how a Windows console application learns about a window change —
		// the platform's answer to the POSIX SIGWINCH (#379).
		resize: func(rows, cols int) error { return cpty.Resize(rows, cols) },
		dir:    dir,
		env:    env,
	}
	proc.screenEnv.Workdir = workdir
	for _, option := range options {
		option(&proc)
	}
	return driveSession(ctx, p, proc)
}

// killTree force-terminates the child and every descendant. Windows has no
// process groups, so taskkill /T walks the process tree — the closest analog to
// the POSIX runner's kill of the whole Setsid group, so a timed-out or aborted
// pty session never leaks a running child. ctx must outlive the cancellation
// that triggered the teardown; see the caller.
func killTree(ctx context.Context, pid int) {
	_ = exec.CommandContext(ctx, "taskkill", "/T", "/F", "/PID", strconv.Itoa(pid)).Run() // #nosec G204 -- fixed argv, pid from our own child
}
