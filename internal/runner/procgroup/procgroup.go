// Package procgroup follows the process groups atago creates, so that what a
// command leaves behind is stopped with it.
//
// Every command atago starts on POSIX (a run step, a service, a pty session, a
// pty exec helper) gets its own process group whose id is the command's pid.
// The command atago started is only the group's leader: a launcher that forks
// a server and exits, or a step that puts a helper in the background with `&`,
// leaves processes in the group after the leader has been reaped. Watching the
// leader alone made those processes outlive the scenario, and made a signal
// wait report a service gone while its worker still ran.
//
// A process that leaves the group on purpose (setsid, setpgid, a daemon that
// double-forks into its own session) is outside what atago can follow: nothing
// ties it to the group any more, and atago does not hunt for it by name.
//
// Windows has no process groups. Its runners tear trees down with taskkill and
// job objects, and the registry here does nothing there.
package procgroup

import (
	"context"
	"sync"
	"time"
)

// StopGrace is how long Stop lets a group's members exit after SIGTERM before
// it sends SIGKILL. It matches the grace a service's teardown has always had.
const StopGrace = 2 * time.Second

// reapWait bounds how long Stop waits after SIGKILL for the members to be gone.
// They cannot refuse it, but an orphan is reaped by init, not by atago, so it
// can stay visible for a moment.
const reapWait = 2 * time.Second

// pollInterval spaces the liveness checks: nothing notifies atago when a
// process it is not the parent of exits.
const pollInterval = 10 * time.Millisecond

// Outcome records what Stop had to send to a group.
type Outcome struct {
	// PGID is the group the outcome is about.
	PGID int
	// Terminated is true when a member was still running and got SIGTERM.
	Terminated bool
	// Killed is true when a member outlived the grace and got SIGKILL.
	Killed bool
	// Survived is true when a member was still there after SIGKILL and the
	// reap wait: something atago cannot stop, such as a process in
	// uninterruptible sleep.
	Survived bool
}

// WaitGone polls until no member of pgid is alive or the deadline passes,
// and reports whether the group is gone.
func WaitGone(deadline time.Time, pgid int) bool {
	for Alive(pgid) {
		if !time.Now().Before(deadline) {
			return false
		}
		time.Sleep(min(pollInterval, time.Until(deadline)))
	}
	return true
}

// Stop ends every member of the groups: SIGTERM to each group with a live
// member, up to grace for all of them to exit, then SIGKILL to the groups
// still alive. The groups share one grace, so stopping many costs no more
// than stopping one. It returns one Outcome per group that had a live member.
//
// It takes no context on purpose: it is teardown, and runs precisely when the
// scenario's context may already be canceled. The grace and the reap wait
// bound it.
func Stop(grace time.Duration, pgids ...int) []Outcome {
	var out []Outcome
	for _, pgid := range pgids {
		if !Alive(pgid) {
			continue
		}
		_ = Signal(pgid, sigTerm)
		out = append(out, Outcome{PGID: pgid, Terminated: true})
	}
	if len(out) == 0 {
		return nil
	}
	deadline := time.Now().Add(grace)
	for i := range out {
		WaitGone(deadline, out[i].PGID)
	}
	killed := false
	for i := range out {
		if Alive(out[i].PGID) {
			_ = Signal(out[i].PGID, sigKill)
			out[i].Killed = true
			killed = true
		}
	}
	if killed {
		deadline = time.Now().Add(reapWait)
		for i := range out {
			if out[i].Killed {
				out[i].Survived = !WaitGone(deadline, out[i].PGID)
			}
		}
	}
	return out
}

// Registry collects the groups a scenario's commands left running, so they
// can be stopped when the scenario ends. It is safe for concurrent use.
type Registry struct {
	mu    sync.Mutex
	pgids []int
}

// NewRegistry returns an empty registry.
func NewRegistry() *Registry { return &Registry{} }

// StopAll stops every adopted group (see Stop) and forgets them. A nil
// registry stops nothing.
func (r *Registry) StopAll() []Outcome {
	if r == nil {
		return nil
	}
	r.mu.Lock()
	pgids := r.pgids
	r.pgids = nil
	r.mu.Unlock()
	return Stop(StopGrace, pgids...)
}

func (r *Registry) add(pgid int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, p := range r.pgids {
		if p == pgid {
			return
		}
	}
	r.pgids = append(r.pgids, pgid)
}

type registryKey struct{}

// WithRegistry returns ctx carrying r, which Adopt records groups into.
func WithRegistry(ctx context.Context, r *Registry) context.Context {
	if r == nil {
		return ctx
	}
	return context.WithValue(ctx, registryKey{}, r)
}

// Adopt hands group pgid to the registry ctx carries, if any member of the
// group is still alive. Runners call it once the command they started has
// been reaped: a group whose members all exited with the leader needs nothing,
// so the common case records nothing, and a recorded group has a live member,
// which keeps its id from being handed to an unrelated process.
func Adopt(ctx context.Context, pgid int) {
	r, _ := ctx.Value(registryKey{}).(*Registry)
	if r == nil || pgid <= 0 || !Alive(pgid) {
		return
	}
	r.add(pgid)
}
