//go:build !windows

package procgroup

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// startGroup runs a shell command as the leader of a new process group,
// holds the group before the leader is reaped (as the runners do), waits for
// the leader to exit, and returns the group. Whatever the command put in the
// background is left in it; cleanup kills the group and releases it so a
// failing test leaves nothing behind.
func startGroup(t *testing.T, script string) *Group {
	t.Helper()
	c := exec.CommandContext(t.Context(), "sh", "-c", script)
	c.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := c.Start(); err != nil {
		t.Fatalf("start: %v", err)
	}
	g := Hold(c.Process.Pid)
	t.Cleanup(func() {
		_ = g.Signal(syscall.SIGKILL)
		g.Release()
	})
	if err := c.Wait(); err != nil {
		t.Fatalf("leader: %v", err)
	}
	if holdSupported && !g.Held() {
		t.Fatal("Hold() did not hold the group")
	}
	return g
}

// requireHold skips a test of holding on a platform where atago holds nothing.
func requireHold(t *testing.T) {
	t.Helper()
	if !holdSupported {
		t.Skip("this platform cannot tell an anchor from the other members")
	}
}

// groupExists reports whether any process, a zombie or the anchor included,
// is still in group pgid, which is what keeps the id from being reused.
func groupExists(pgid int) bool {
	return !errors.Is(syscall.Kill(-pgid, 0), syscall.ESRCH)
}

// runWait runs script as the leader of a new process group through Wait, as
// the runners do, and returns the group id. Cleanup kills the group, so a
// failing test leaves nothing behind.
func runWait(t *testing.T, ctx context.Context, script string) int {
	t.Helper()
	c := exec.CommandContext(ctx, "sh", "-c", script)
	c.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := c.Start(); err != nil {
		t.Fatalf("start: %v", err)
	}
	pgid := c.Process.Pid
	t.Cleanup(func() { _ = syscall.Kill(-pgid, syscall.SIGKILL) })
	if err := Wait(ctx, c); err != nil {
		t.Fatalf("leader: %v", err)
	}
	return pgid
}

func TestWait_HoldsOnlyAGroupWithALiveMember(t *testing.T) {
	t.Parallel()
	requireHold(t)
	r := NewRegistry()
	ctx := WithRegistry(context.Background(), r)
	empty := runWait(t, ctx, "true")
	left := runWait(t, ctx, "sleep 300 >/dev/null 2>&1 &")
	if len(r.groups) != 1 || r.groups[0].PGID() != left {
		t.Fatalf("registry holds %d groups, want only group %d", len(r.groups), left)
	}
	if groupExists(empty) {
		t.Error("a group with nothing left is still held")
	}
	out := r.StopAll()
	if len(out) != 1 || !out[0].Terminated || out[0].Killed {
		t.Fatalf("StopAll() = %+v, want one group terminated by SIGTERM", out)
	}
	// StopAll waits until no member runs; the stopped sleep can still be a
	// zombie until launchd or init reaps it, which kill(-pgid, 0) counts
	// (macOS runner, atago#869), so check what StopAll promises.
	if groupAlive(left, 0) {
		t.Fatal("the group still has a running member after StopAll")
	}
	if again := r.StopAll(); again != nil {
		t.Errorf("a second StopAll() = %+v, want nothing", again)
	}
}

func TestWait_WithoutARegistryHoldsNothing(t *testing.T) {
	t.Parallel()
	pgid := runWait(t, context.Background(), "sleep 300 >/dev/null 2>&1 &")
	// The background member is still there, unheld and unstopped.
	if !groupExists(pgid) {
		t.Fatal("the background member is gone; the test proves nothing")
	}
	var r *Registry
	if out := r.StopAll(); out != nil {
		t.Errorf("nil registry StopAll() = %+v", out)
	}
}

// TestHold_KeepsTheIDAfterTheMembersExit pins what holding is for: once the
// last member of a held group exits, the id still names the group (the anchor
// is in it), so nothing else can be given that id and later be signaled as
// the group. StopAll gives the id back.
func TestHold_KeepsTheIDAfterTheMembersExit(t *testing.T) {
	t.Parallel()
	requireHold(t)
	r := NewRegistry()
	pgid := runWait(t, WithRegistry(context.Background(), r), "sleep 0.3 >/dev/null 2>&1 &")
	if len(r.groups) != 1 {
		t.Fatalf("registry holds %d groups, want 1", len(r.groups))
	}
	if !WaitGone(time.Now().Add(5*time.Second), r.groups[0]) {
		t.Fatal("the background member did not exit")
	}
	if !groupExists(pgid) {
		t.Fatal("the group's id was given back while the registry held it")
	}
	if out := r.StopAll(); out != nil {
		t.Errorf("StopAll() = %+v, want nothing sent to a group with no live member", out)
	}
	// The background member was orphaned when its shell exited, so init, not
	// atago, reaps it, and until then its zombie still answers signal 0 for the
	// group. FreeBSD's init can take a moment; allow it.
	deadline := time.Now().Add(5 * time.Second)
	for groupExists(pgid) && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if groupExists(pgid) {
		t.Error("the group's id is still held after StopAll")
	}
}

// TestHold_AnchorOutlivesASignalToTheGroup proves a signal a step sends its
// own group (or atago's SIGTERM) does not end the anchor, which would give the
// id back while atago still signals it.
func TestHold_AnchorOutlivesASignalToTheGroup(t *testing.T) {
	t.Parallel()
	requireHold(t)
	g := startGroup(t, "sleep 300 >/dev/null 2>&1 &")
	for _, sig := range []syscall.Signal{syscall.SIGHUP, syscall.SIGINT, syscall.SIGTERM} {
		if err := g.Signal(sig); err != nil {
			t.Fatalf("Signal(%v): %v", sig, err)
		}
	}
	if !WaitGone(time.Now().Add(5*time.Second), g) {
		t.Fatal("the member did not die on SIGHUP")
	}
	if !groupExists(g.PGID()) {
		t.Fatal("the anchor died with the group's members")
	}
}

// TestStopLeftovers_StopsTheGroupOfAnUnreapedLeader covers the pty session
// path: the leader leads a session no anchor can join, so its leftovers are
// stopped after it exits and before it is reaped.
func TestStopLeftovers_StopsTheGroupOfAnUnreapedLeader(t *testing.T) {
	t.Parallel()
	c := exec.CommandContext(t.Context(), "sh", "-c", "sleep 300 >/dev/null 2>&1 &")
	c.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := c.Start(); err != nil {
		t.Fatalf("start: %v", err)
	}
	pid := c.Process.Pid
	t.Cleanup(func() { _ = syscall.Kill(-pid, syscall.SIGKILL) })
	if !AwaitExit(pid) {
		_ = c.Wait()
		t.Skip("this platform cannot wait without reaping")
	}
	if err := syscall.Kill(pid, 0); err != nil {
		t.Fatalf("AwaitExit reaped the leader: %v", err)
	}
	r := NewRegistry()
	StopLeftovers(WithRegistry(context.Background(), r), pid)
	_ = c.Wait()
	out := r.StopAll()
	if len(out) != 1 || !out[0].Terminated || out[0].Killed {
		t.Fatalf("StopAll() = %+v, want the leftovers recorded as terminated", out)
	}
	// The stopped member is reaped by init, not by atago, and its zombie answers
	// signal 0 until then.
	deadline := time.Now().Add(5 * time.Second)
	for groupExists(pid) && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if groupExists(pid) {
		t.Error("a member of the session's group survived")
	}
}

// stubbornScript leaves a member that ignores SIGTERM in the group. The
// leader exits only once the member has installed its trap: a TERM that
// arrived before the trap would end it and prove nothing.
func stubbornScript(t *testing.T) string {
	t.Helper()
	ready := filepath.Join(t.TempDir(), "ready")
	return `sh -c 'trap "" TERM; : > "` + ready + `"; while :; do sleep 0.05; done' >/dev/null 2>&1 & ` +
		`while [ ! -e "` + ready + `" ]; do sleep 0.01; done`
}

func TestStop_KillsAMemberThatIgnoresTERM(t *testing.T) {
	t.Parallel()
	requireHold(t)
	g := startGroup(t, stubbornScript(t))
	start := time.Now()
	out := Stop(200*time.Millisecond, g)
	if len(out) != 1 || !out[0].Terminated || !out[0].Killed || out[0].Survived {
		t.Fatalf("Stop() = %+v, want SIGTERM then SIGKILL", out)
	}
	if g.Alive() {
		t.Fatal("the group is still alive after SIGKILL")
	}
	if d := time.Since(start); d < 200*time.Millisecond {
		t.Errorf("Stop() returned after %s, before the grace ended", d)
	}
}

func TestStop_SharesOneGraceAcrossGroups(t *testing.T) {
	t.Parallel()
	requireHold(t)
	// Both groups ignore SIGTERM, so each needs the whole grace. One shared
	// grace takes a little over 1.5s and two in a row at least 3s; the bound
	// sits between them with room for a slow runner.
	const grace = 1500 * time.Millisecond
	a, b := startGroup(t, stubbornScript(t)), startGroup(t, stubbornScript(t))
	start := time.Now()
	out := Stop(grace, a, b)
	if len(out) != 2 || !out[0].Killed || !out[1].Killed {
		t.Fatalf("Stop() = %+v, want both groups killed", out)
	}
	if d := time.Since(start); d >= 2*grace-300*time.Millisecond {
		t.Errorf("Stop() took %s for two groups; one shared grace of %s should cover both", d, grace)
	}
}

func TestStop_NothingToSendForAnEmptyGroup(t *testing.T) {
	t.Parallel()
	if out := Stop(StopGrace, startGroup(t, "true")); out != nil {
		t.Errorf("Stop() = %+v, want nothing sent", out)
	}
}

// TestAlive_IgnoresAZombie proves a member that exited but was never reaped
// does not keep its group alive. When atago runs as pid 1 nothing reaps an
// orphan, and a wait that counted zombies would never end.
func TestAlive_IgnoresAZombie(t *testing.T) {
	t.Parallel()
	if runtime.GOOS != "linux" {
		t.Skip("telling a zombie apart needs /proc")
	}
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("no sh")
	}
	// ForkExec without a Wait: the child exits and stays a zombie of this
	// test process until cleanup reaps it.
	pid, err := syscall.ForkExec(sh, []string{"sh", "-c", "exit 0"}, &syscall.ProcAttr{
		Env: os.Environ(),
		Sys: &syscall.SysProcAttr{Setpgid: true},
	})
	if err != nil {
		t.Fatalf("fork: %v", err)
	}
	t.Cleanup(func() {
		var ws syscall.WaitStatus
		_, _ = syscall.Wait4(pid, &ws, 0, nil)
	})
	deadline := time.Now().Add(5 * time.Second)
	for !isZombie(pid) {
		if time.Now().After(deadline) {
			t.Fatal("the child never became a zombie")
		}
		time.Sleep(5 * time.Millisecond)
	}
	if err := syscall.Kill(-pid, 0); err != nil {
		t.Fatalf("signal 0 no longer reaches the zombie (%v); the test proves nothing", err)
	}
	if groupAlive(pid, 0) {
		t.Error("groupAlive() = true for a group whose only member is a zombie")
	}
}

func isZombie(pid int) bool {
	b, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	if err != nil {
		return false
	}
	s := string(b)
	i := strings.LastIndexByte(s, ')')
	return i >= 0 && i+2 < len(s) && s[i+2] == 'Z'
}

// TestSignal_ReachesAGroupThatHoldsAZombie pins a signal to a held group one
// of whose members has exited and is not reaped yet: it is not an error. On
// macOS, kill(-pgid) can fail with EPERM while a member is exiting, which
// made TestHold_AnchorOutlivesASignalToTheGroup fail now and then when the
// SIGHUP'd member was still going away at the SIGINT.
func TestSignal_ReachesAGroupThatHoldsAZombie(t *testing.T) {
	t.Parallel()
	requireHold(t)
	c := exec.CommandContext(t.Context(), "sh", "-c", "exit 0")
	c.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := c.Start(); err != nil {
		t.Fatalf("start: %v", err)
	}
	g := Hold(c.Process.Pid)
	t.Cleanup(func() {
		g.Release()
		_ = c.Wait()
	})
	if !g.Held() {
		t.Fatal("Hold() did not hold the group")
	}
	if !AwaitExit(c.Process.Pid) {
		t.Skip("cannot wait without reaping")
	}
	// The leader is now a zombie in the group, beside the anchor.
	if err := g.Signal(syscall.SIGINT); err != nil {
		t.Fatalf("Signal(SIGINT) to a group holding a zombie: %v", err)
	}
	if !groupExists(g.PGID()) {
		t.Fatal("the anchor died with the signal")
	}
}
