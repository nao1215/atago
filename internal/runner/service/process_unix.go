//go:build !windows

package service

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"syscall"
	"time"

	"github.com/nao1215/atago/internal/diag"
	"github.com/nao1215/atago/internal/runner/procgroup"
	"golang.org/x/sys/unix"
)

// processCmd wraps an *exec.Cmd whose children are placed in their own process
// group so the whole tree can be signaled at once — a service started with
// `shell: true` may fork further children that a bare process kill would orphan.
type processCmd struct {
	cmd *exec.Cmd
}

func newProcessCmd(ctx context.Context, name string, args []string) *processCmd {
	c := exec.CommandContext(ctx, name, args...) // #nosec G204 -- executing user-declared service commands is the purpose of atago
	c.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	// On scenario-context cancellation, signal the whole group (not just the
	// leader) and force-kill if it lingers past WaitDelay.
	c.Cancel = func() error { return signalGroup(c, syscall.SIGTERM) }
	c.WaitDelay = 5 * time.Second
	return &processCmd{cmd: c}
}

// started is a no-op on POSIX: the process group is established at spawn time by
// Setpgid, so there is nothing to wire up after Start (the Windows build assigns
// a job object here instead).
func (p *processCmd) started() error { return nil }

func (p *processCmd) terminate() { _ = signalGroup(p.cmd, syscall.SIGTERM) }
func (p *processCmd) kill()      { _ = signalGroup(p.cmd, syscall.SIGKILL) }

// sweep is a no-op on POSIX: the group signals in terminate and kill already
// reach every member, including those the leader left behind.
func (p *processCmd) sweep() {}

// pgid is the service's process group: Setpgid made the leader's pid its id,
// and the id stays the group's after the leader is reaped, as long as a member
// remains.
func (p *processCmd) pgid() int {
	if p.cmd.Process == nil {
		return 0
	}
	return p.cmd.Process.Pid
}

// namedSignals maps the signal names a `signal:` step accepts (#23) to their
// POSIX numbers. The loader validates against the same set, so an unknown
// name here means the spec bypassed validation.
var namedSignals = map[string]syscall.Signal{
	"TERM": syscall.SIGTERM,
	"INT":  syscall.SIGINT,
	"HUP":  syscall.SIGHUP,
	"USR1": syscall.SIGUSR1,
	"USR2": syscall.SIGUSR2,
	"KILL": syscall.SIGKILL,
}

// signalByName delivers the named signal to the whole process group (#23),
// consistent with terminate/kill.
func (p *processCmd) signalByName(name string) error {
	sig, ok := namedSignals[name]
	if !ok {
		return diag.InputNotSupported.Errorf("unknown signal %q (accepted: TERM, INT, HUP, USR1, USR2, KILL)", name)
	}
	return signalGroup(p.cmd, sig)
}

// signalGroup sends sig to the command's process group. It addresses the group
// by the leader's pid rather than asking the kernel for the leader's group:
// that question fails once the leader is reaped, which is exactly when a
// launcher's child still needs the signal.
func signalGroup(c *exec.Cmd, sig syscall.Signal) error {
	if c.Process == nil {
		return nil
	}
	return procgroup.Signal(c.Process.Pid, sig)
}

// signalNumber returns the number of a signal name signalByName accepts.
func signalNumber(name string) (int, bool) {
	sig, ok := namedSignals[name]
	return int(sig), ok
}

// describeExit names how a reaped process ended: its exit code, or the signal
// that killed it together with the 128+N code atago reports for it everywhere.
func describeExit(ps *os.ProcessState) string {
	if ws, ok := ps.Sys().(syscall.WaitStatus); ok && ws.Signaled() {
		return fmt.Sprintf("killed by %s (exit code %d)", unix.SignalName(ws.Signal()), 128+int(ws.Signal()))
	}
	return fmt.Sprintf("exit code %d", ps.ExitCode())
}
