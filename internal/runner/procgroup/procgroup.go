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
// A group id is only a number, and the kernel hands it out again once the
// group has no member left. Signaling a group atago does not hold any more
// could reach an unrelated one, so atago signals a group only while it holds
// the id, in one of two ways:
//
//   - An anchor (Hold): a tiny process of atago's own, started into the group
//     while the leader is not yet reaped, so the group is certain to be the
//     one atago created. The group exists as long as the anchor does, and the
//     anchor lives until atago releases it, so the id cannot pass to anyone
//     else in between. Liveness and the stop sequence look at every member
//     but the anchor. The anchor ignores the catchable signals and exits on
//     its own when atago's end of its stdin closes, so atago dying does not
//     leak it. A run step or exec helper gets one only when it left something
//     running (see Wait), at the cost of one /bin/sh; one that left nothing
//     costs a wait that does not reap and a read of the processes created
//     since it started. A service gets one when it starts, since its leader
//     may exit at any time.
//   - The leader itself: a pty session leads its own session, which no anchor
//     can join, so its leftovers are stopped when the session ends, after the
//     leader exited but before atago reaps it. An unreaped leader keeps its
//     pid, which is the group's id, from being reused.
//
// A process that leaves the group on purpose (setsid, setpgid, a daemon that
// double-forks into its own session) is outside what atago can follow: nothing
// ties it to the group any more, and atago does not hunt for it by name.
//
// On a POSIX platform without a way to tell the anchor from the other members
// (neither /proc nor the BSD process sysctl; see Holdable), atago holds
// nothing and watches the leader alone, as it did before it followed groups.
// A service is still signaled as a whole there, by its group id, without the
// id being reserved (see the service runner).
//
// Windows has no process groups. A registry there owns a job object instead:
// the commands it covers are created suspended, put in the job, and resumed,
// so every process they start is in the job from its first instruction, and
// the scenario terminates the job when it ends.
package procgroup

import (
	"context"
	"os"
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
	// Terminated is true when a member was still running and got SIGTERM (on
	// Windows, when the job still held a process and was terminated).
	Terminated bool
	// Killed is true when a member outlived the grace and got SIGKILL.
	Killed bool
	// Survived is true when a member was still there after SIGKILL and the
	// reap wait: something atago cannot stop, such as a process in
	// uninterruptible sleep.
	Survived bool
}

// Group is a process group atago created. While atago holds it (Held), its
// id cannot name any other group, so signaling it is safe; once released, it
// is never signaled again. The zero of every method is the safe answer for a
// group atago does not hold: not alive, nothing signaled.
type Group struct {
	pgid int

	mu sync.Mutex
	// held is true while the id is reserved for this group: by the anchor, or
	// by the unreaped leader for a pty session.
	held bool
	// anchor and hold are the anchor process and atago's end of its stdin;
	// nil for a group held by its leader.
	anchor *os.Process
	hold   *os.File
}

// PGID returns the group's id.
func (g *Group) PGID() int {
	if g == nil {
		return 0
	}
	return g.pgid
}

// Held reports whether atago still holds the group's id.
func (g *Group) Held() bool {
	if g == nil {
		return false
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.held
}

// Alive reports whether a member of the group other than the anchor is still
// running. A group atago does not hold is never alive: its id may already
// name somebody else's group.
func (g *Group) Alive() bool {
	if g == nil {
		return false
	}
	g.mu.Lock()
	held, exclude := g.held, 0
	if g.anchor != nil {
		exclude = g.anchor.Pid
	}
	g.mu.Unlock()
	if !held {
		return false
	}
	return groupAlive(g.pgid, exclude)
}

// Release gives the id back: it stops and reaps the anchor. Nothing signals
// the group afterwards. It is idempotent.
func (g *Group) Release() {
	if g == nil {
		return
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	g.held = false
	if g.anchor == nil {
		return
	}
	_ = g.hold.Close()
	_ = g.anchor.Kill()
	_, _ = g.anchor.Wait()
	g.anchor, g.hold = nil, nil
}

// WaitGone polls until no member of g is alive or the deadline passes, and
// reports whether the group is gone.
func WaitGone(deadline time.Time, g *Group) bool {
	for g.Alive() {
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
// It leaves the groups held; the caller releases them.
//
// It takes no context on purpose: it is teardown, and runs precisely when the
// scenario's context may already be canceled. The grace and the reap wait
// bound it.
func Stop(grace time.Duration, groups ...*Group) []Outcome {
	var out []Outcome
	var live []*Group
	for _, g := range groups {
		if !g.Alive() {
			continue
		}
		_ = g.signal(sigTerm)
		out = append(out, Outcome{PGID: g.pgid, Terminated: true})
		live = append(live, g)
	}
	if len(out) == 0 {
		return nil
	}
	deadline := time.Now().Add(grace)
	for _, g := range live {
		WaitGone(deadline, g)
	}
	killed := false
	for i, g := range live {
		if g.Alive() {
			_ = g.signal(sigKill)
			out[i].Killed = true
			killed = true
		}
	}
	if killed {
		deadline = time.Now().Add(reapWait)
		for i, g := range live {
			if out[i].Killed {
				out[i].Survived = !WaitGone(deadline, g)
			}
		}
	}
	return out
}

// Registry collects what a scenario's commands left running, so it can be
// stopped when the scenario ends: the process groups on POSIX, the job object
// on Windows. It is safe for concurrent use.
type Registry struct {
	mu     sync.Mutex
	groups []*Group
	// stopped holds outcomes of groups that were stopped before the scenario
	// ended (a pty session's leftovers), so StopAll reports them with its own.
	stopped []Outcome
	job     job
}

// NewRegistry returns an empty registry.
func NewRegistry() *Registry { return &Registry{} }

// StopAll stops every adopted group (see Stop), releases them, and ends the
// job on Windows. It returns the outcomes, including those recorded earlier,
// and forgets them. A nil registry stops nothing.
func (r *Registry) StopAll() []Outcome {
	if r == nil {
		return nil
	}
	r.mu.Lock()
	groups, out := r.groups, r.stopped
	r.groups, r.stopped = nil, nil
	r.mu.Unlock()
	out = append(out, Stop(StopGrace, groups...)...)
	for _, g := range groups {
		g.Release()
	}
	out = append(out, r.job.stop()...)
	if len(out) == 0 {
		return nil
	}
	return out
}

// Proc is a process found still running in a registry's job.
type Proc struct {
	// PID is the process id.
	PID int
	// Image is the base name of the process's executable, or "" when Windows
	// would not say.
	Image string
}

// LeftRunning lists the processes in the job of the registry ctx carries that
// were created at or after since and are still running. A run step passes its
// own start, which leaves out what earlier steps left in the scenario's job.
//
// known is false when atago cannot tell: there is no registry, the platform has
// no job (POSIX), or Windows refused the query. An empty list with known true
// means the job holds no process the step could have started.
func LeftRunning(ctx context.Context, since time.Time) (procs []Proc, known bool) {
	r := registryFrom(ctx)
	if r == nil {
		return nil, false
	}
	return r.job.running(since)
}

type registryKey struct{}

// WithRegistry returns ctx carrying r, which the runners hand what their
// commands leave running to.
func WithRegistry(ctx context.Context, r *Registry) context.Context {
	if r == nil {
		return ctx
	}
	return context.WithValue(ctx, registryKey{}, r)
}

func registryFrom(ctx context.Context) *Registry {
	r, _ := ctx.Value(registryKey{}).(*Registry)
	return r
}
