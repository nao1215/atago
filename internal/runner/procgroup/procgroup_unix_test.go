//go:build !windows

package procgroup

import (
	"context"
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

// startGroup runs a shell command as the leader of a new process group, waits
// for it to exit, and returns the group id. Whatever the command put in the
// background is left in the group; cleanup kills the group so a failing test
// leaves nothing behind.
func startGroup(t *testing.T, script string) int {
	t.Helper()
	c := exec.CommandContext(t.Context(), "sh", "-c", script)
	c.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := c.Start(); err != nil {
		t.Fatalf("start: %v", err)
	}
	pgid := c.Process.Pid
	t.Cleanup(func() { _ = syscall.Kill(-pgid, syscall.SIGKILL) })
	if err := c.Wait(); err != nil {
		t.Fatalf("leader: %v", err)
	}
	return pgid
}

func TestAdopt_RecordsOnlyAGroupWithALiveMember(t *testing.T) {
	t.Parallel()
	empty := startGroup(t, "true")
	left := startGroup(t, "sleep 300 >/dev/null 2>&1 &")
	r := NewRegistry()
	ctx := WithRegistry(context.Background(), r)
	Adopt(ctx, empty)
	Adopt(ctx, left)
	Adopt(ctx, left)
	if len(r.pgids) != 1 || r.pgids[0] != left {
		t.Fatalf("registry = %v, want only [%d]", r.pgids, left)
	}
	out := r.StopAll()
	if len(out) != 1 || !out[0].Terminated || out[0].Killed {
		t.Fatalf("StopAll() = %+v, want one group terminated by SIGTERM", out)
	}
	if Alive(left) {
		t.Fatal("the group is still alive after StopAll")
	}
	if again := r.StopAll(); again != nil {
		t.Errorf("a second StopAll() = %+v, want nothing", again)
	}
}

func TestAdopt_WithoutARegistryDoesNothing(t *testing.T) {
	t.Parallel()
	Adopt(context.Background(), startGroup(t, "sleep 300 >/dev/null 2>&1 &"))
	var r *Registry
	if out := r.StopAll(); out != nil {
		t.Errorf("nil registry StopAll() = %+v", out)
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
	pgid := startGroup(t, stubbornScript(t))
	start := time.Now()
	out := Stop(200*time.Millisecond, pgid)
	if len(out) != 1 || !out[0].Terminated || !out[0].Killed || out[0].Survived {
		t.Fatalf("Stop() = %+v, want SIGTERM then SIGKILL", out)
	}
	if Alive(pgid) {
		t.Fatal("the group is still alive after SIGKILL")
	}
	if d := time.Since(start); d < 200*time.Millisecond {
		t.Errorf("Stop() returned after %s, before the grace ended", d)
	}
}

func TestStop_SharesOneGraceAcrossGroups(t *testing.T) {
	t.Parallel()
	a, b := startGroup(t, stubbornScript(t)), startGroup(t, stubbornScript(t))
	start := time.Now()
	out := Stop(300*time.Millisecond, a, b)
	if len(out) != 2 || !out[0].Killed || !out[1].Killed {
		t.Fatalf("Stop() = %+v, want both groups killed", out)
	}
	if d := time.Since(start); d > 2*time.Second {
		t.Errorf("Stop() took %s for two groups; the grace should be shared", d)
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
	if Alive(pid) {
		t.Error("Alive() = true for a group whose only member is a zombie")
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
