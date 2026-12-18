//go:build !windows

package procgroup

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"runtime"
	"syscall"
	"time"
)

const (
	sigTerm = syscall.SIGTERM
	sigKill = syscall.SIGKILL
)

// anchorShell runs the anchor. It is a fixed path rather than the shell a
// spec's commands use: the anchor is atago's own process, and the program
// under test must not be able to supply it through PATH or ATAGO_SHELL.
const anchorShell = "/bin/sh"

// anchorScript ignores every signal a spec's commands are likely to send their
// own group (a `kill 0`, a terminal's SIGHUP), so the anchor outlives them,
// and exits when atago closes the other end of its stdin, which also happens
// when atago itself dies.
const anchorScript = `trap '' HUP INT QUIT TERM USR1 USR2 PIPE ALRM; read _`

// Hold anchors group pgid so its id stays reserved until Release. Call it
// while the group's leader, a child of atago, is not yet reaped: that is what
// makes the group the one atago created. When the anchor cannot be started, or
// the platform cannot tell it apart from the other members, the group is
// returned unheld, and atago follows its leader alone.
func Hold(pgid int) *Group {
	g := &Group{pgid: pgid}
	if !holdSupported || pgid <= 0 {
		return g
	}
	p, w, err := startAnchor(pgid)
	if err != nil {
		return g
	}
	g.held, g.anchor, g.hold = true, p, w
	return g
}

func startAnchor(pgid int) (*os.Process, *os.File, error) {
	r, w, err := os.Pipe()
	if err != nil {
		return nil, nil, err
	}
	p, err := os.StartProcess(anchorShell, []string{"sh", "-c", anchorScript}, &os.ProcAttr{
		Dir:   "/",
		Env:   []string{},
		Files: []*os.File{r},
		Sys:   &syscall.SysProcAttr{Setpgid: true, Pgid: pgid},
	})
	_ = r.Close()
	if err != nil {
		_ = w.Close()
		return nil, nil, err
	}
	return p, w, nil
}

// Holdable reports whether this platform can hold a group (see Hold): true on
// Linux, macOS and 64-bit FreeBSD, false on the other POSIX platforms, where
// Hold always returns the group unheld.
func Holdable() bool { return holdSupported }

// Prepare readies cmd before it is started. Nothing is needed on POSIX: the
// runners put the command in its own group themselves.
func Prepare(context.Context, *exec.Cmd) {}

// Started is called right after cmd started. Nothing is needed on POSIX; the
// error is for the Windows build and is always nil here.
func Started(context.Context, *exec.Cmd) error { return nil }

// Wait waits for cmd, the leader of its own process group, like cmd.Wait, and
// hands what it left running in the group to the registry ctx carries.
//
// It first waits for the leader to exit without reaping it: the unreaped
// leader keeps its pid, the group's id, from going to anyone else. Only then
// does it look for a member still running, which costs little because only
// processes created after the leader can be members. When there is one, it
// anchors the group (Hold) before reaping the leader, so the id stays
// reserved for as long as the registry keeps the group, and a later step can
// still use what is running. A group that cannot be anchored is stopped
// before the leader is reaped instead, which leaves nothing behind. When
// there is none, which is the common case, nothing is started and nothing is
// held: no member is left to start another.
//
// Without a registry, or where the platform cannot wait without reaping, it
// is cmd.Wait.
func Wait(ctx context.Context, cmd *exec.Cmd) error {
	r := registryFrom(ctx)
	if r == nil || cmd.Process == nil || !AwaitExit(cmd.Process.Pid) {
		return cmd.Wait()
	}
	pgid := cmd.Process.Pid
	if !leftAfterExit(pgid) {
		return cmd.Wait()
	}
	g := Hold(pgid)
	if !g.Held() {
		StopLeftovers(ctx, pgid)
		return cmd.Wait()
	}
	err := cmd.Wait()
	r.add(g)
	return err
}

// Signal delivers sig to every member of the group, the anchor included,
// which ignores it. A group atago does not hold is not signaled. A group with
// no member left is not an error: the outcome the caller wants has already
// happened.
func (g *Group) Signal(sig syscall.Signal) error {
	return g.signal(sig)
}

func (g *Group) signal(sig syscall.Signal) error {
	if g == nil {
		return nil
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if !g.held || g.pgid <= 0 {
		return nil
	}
	err := syscall.Kill(-g.pgid, sig)
	if err == nil || errors.Is(err, syscall.ESRCH) {
		return nil
	}
	// macOS can refuse a signal to a group with EPERM while one of its
	// members is exiting, although it delivers the signal to the others.
	// atago holds the group through its own child (the anchor or the
	// unreaped leader), so it may signal the group; the refusal is about a
	// member that is going away anyway.
	if runtime.GOOS == "darwin" && errors.Is(err, syscall.EPERM) {
		return nil
	}
	return err
}

// StopLeftovers stops what is left in group pgid, whose leader (a child of
// atago) has exited but is not yet reaped, and records the outcome in the
// registry ctx carries. The unreaped leader keeps its pid, the group's id,
// from being reused, so the stop cannot reach another group. Without a
// registry it does nothing, as Started holds nothing then.
func StopLeftovers(ctx context.Context, pgid int) {
	r := registryFrom(ctx)
	if r == nil || pgid <= 0 || !leftAfterExit(pgid) {
		return
	}
	g := &Group{pgid: pgid, held: true}
	out := Stop(StopGrace, g)
	g.Release()
	r.record(out)
}

// groupAlive reports whether group pgid has a member other than exclude that
// has not exited. Signal 0 answers that for most members, but it also reaches
// a zombie, which has exited and only waits to be collected, and the anchor;
// liveMember tells those apart.
func groupAlive(pgid, exclude int) bool {
	if pgid <= 0 {
		return false
	}
	if err := syscall.Kill(-pgid, 0); errors.Is(err, syscall.ESRCH) {
		return false
	}
	return liveMember(pgid, exclude)
}

func (r *Registry) add(g *Group) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.groups = append(r.groups, g)
}

func (r *Registry) record(out []Outcome) {
	if len(out) == 0 {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.stopped = append(r.stopped, out...)
}

// job is the Windows registry's job object; POSIX has none.
type job struct{}

func (job) stop() []Outcome { return nil }

// running cannot tell on POSIX, which has no job: see LeftRunning.
func (job) running(time.Time) ([]Proc, bool) { return nil, false }
