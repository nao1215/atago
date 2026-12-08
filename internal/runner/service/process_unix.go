//go:build !windows

package service

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"sync"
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
	// group holds the service's process group from the moment it started
	// (see procgroup.Hold), so it can be signaled after the leader is reaped
	// without the id having passed to an unrelated group. mu guards it: exec
	// runs the cancel hook on its own goroutine as soon as the process starts,
	// which can be before started records the group.
	mu    sync.Mutex
	group *procgroup.Group
	// byID is true where the platform cannot hold a group (see
	// groupHoldable): the group is then signaled by its id, the leader's pid.
	// It is fixed before the process starts, since the cancel hook can run
	// before started.
	byID bool
}

// groupHoldable reports whether procgroup can hold a service's group on this
// platform. It is a variable so tests on Linux can take the path of a platform
// that cannot (FreeBSD and the other BSDs), which they would never run
// otherwise.
var groupHoldable = procgroup.Holdable

func newProcessCmd(ctx context.Context, name string, args []string) *processCmd {
	c := exec.CommandContext(ctx, name, args...) // #nosec G204 -- executing user-declared service commands is the purpose of atago
	c.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	p := &processCmd{cmd: c, byID: !groupHoldable()}
	// On scenario-context cancellation, signal the whole group (not just the
	// leader) and force-kill if it lingers past WaitDelay.
	c.Cancel = func() error { return p.signal(syscall.SIGTERM) }
	c.WaitDelay = 5 * time.Second
	return p
}

// started holds the process group Setpgid created, while the leader cannot
// have been reaped yet. A group that cannot be held is followed through its
// leader alone.
func (p *processCmd) started() error {
	if p.cmd.Process == nil || p.byID {
		return nil
	}
	g := procgroup.Hold(p.cmd.Process.Pid)
	p.mu.Lock()
	p.group = g
	p.mu.Unlock()
	return nil
}

// heldGroup returns the group started recorded, nil before that.
func (p *processCmd) heldGroup() *procgroup.Group {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.group
}

func (p *processCmd) terminate() { _ = p.signal(syscall.SIGTERM) }
func (p *processCmd) kill()      { _ = p.signal(syscall.SIGKILL) }

// sweep releases the group once the service is stopped: the signals in
// terminate and kill already reached every member, including those the leader
// left behind.
func (p *processCmd) sweep() { p.heldGroup().Release() }

// alive reports whether a member of the group other than the leader atago
// reaps is still running. A group atago does not hold reports false: the
// leader alone stands for the service then.
func (p *processCmd) alive() bool { return p.heldGroup().Alive() }

// waitGone waits, up to deadline, for the group's members to be gone.
func (p *processCmd) waitGone(deadline time.Time) bool {
	return procgroup.WaitGone(deadline, p.heldGroup())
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
	return p.signal(sig)
}

// signal sends sig to the service's process group while atago holds it.
//
// Where the platform cannot hold a group (byID), it sends sig to the group by
// its id, the leader's pid, as atago did before it held groups: a service is a
// group, and a signal step, teardown and a canceled scenario must reach the
// children a leader waits for. Nothing reserves the id there, so once every
// member has exited and the leader is reaped, the kernel may hand the id to an
// unrelated group, and a signal sent after that would reach it. Callers signal
// only while the service runs, which keeps that window small; it is accepted
// as the cost of reaching the group at all.
//
// Otherwise, when the group could not be held, only the leader is signaled,
// through its process handle, which refuses once the leader is reaped: the
// group's id alone could name another group by then.
func (p *processCmd) signal(sig syscall.Signal) error {
	if g := p.heldGroup(); g.Held() {
		return g.Signal(sig)
	}
	if p.cmd.Process == nil {
		return nil
	}
	if p.byID {
		err := syscall.Kill(-p.cmd.Process.Pid, sig)
		if err == nil || errors.Is(err, syscall.ESRCH) {
			return nil
		}
		return err
	}
	if err := p.cmd.Process.Signal(sig); err != nil && !errors.Is(err, os.ErrProcessDone) {
		return err
	}
	return nil
}

// signalNumber returns the number of a signal name signalByName accepts.
func signalNumber(name string) (int, bool) {
	sig, ok := namedSignals[name]
	return int(sig), ok
}

// killSignal returns the number of the signal that killed a reaped process,
// or 0 when it exited on its own.
func killSignal(ps *os.ProcessState) int {
	if ws, ok := ps.Sys().(syscall.WaitStatus); ok && ws.Signaled() {
		return int(ws.Signal())
	}
	return 0
}

// describeExit names how a reaped process ended: its exit code, or the signal
// that killed it together with the 128+N code atago reports for it everywhere.
func describeExit(ps *os.ProcessState) string {
	if ws, ok := ps.Sys().(syscall.WaitStatus); ok && ws.Signaled() {
		return fmt.Sprintf("killed by %s (exit code %d)", unix.SignalName(ws.Signal()), 128+int(ws.Signal()))
	}
	return fmt.Sprintf("exit code %d", ps.ExitCode())
}
