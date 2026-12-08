package procgroup

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"sync"
	"syscall"
	"testing"
	"time"
)

// These tests fork a successor into the group while a /proc scan runs: after
// the scan has fixed which processes it reads, a member forks a long sleep and
// exits. The sleep is not among the processes the scan reads, and the member
// it does read has exited, so the scan alone finds nobody running.

// setScanHook runs fn once, for group pgid, between a scan's listing and its
// reads. Other groups' scans, from tests running in parallel, pass through.
func setScanHook(t *testing.T, pgid int, fn func()) {
	t.Helper()
	var once sync.Once
	h := func(g int) {
		if g == pgid {
			once.Do(fn)
		}
	}
	scanHook.Store(&h)
	t.Cleanup(func() { scanHook.Store(nil) })
}

// exitedPID reports whether pid has exited: it is gone or a zombie.
func exitedPID(pid int) bool {
	b, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	if err != nil {
		return true
	}
	i := bytes.LastIndexByte(b, ')')
	return i >= 0 && i+2 < len(b) && (b[i+2] == 'Z' || b[i+2] == 'X')
}

func waitExited(t *testing.T, pid int) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !exitedPID(pid) {
		if time.Now().After(deadline) {
			t.Fatalf("pid %d did not exit", pid)
		}
		time.Sleep(time.Millisecond)
	}
}

func TestAlive_SeesAMemberForkedDuringTheScan(t *testing.T) {
	requireHold(t)
	// The leader stays a member until it is told to fork the sleep and exit.
	// It is the test's child, so it stays a zombie until the test reaps it.
	c := exec.CommandContext(t.Context(), "sh", "-c", "read _; sleep 300 & exit 0")
	c.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	in, err := c.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	pgid := c.Process.Pid
	g := Hold(pgid)
	t.Cleanup(func() {
		_ = g.Signal(syscall.SIGKILL)
		g.Release()
		_ = c.Wait()
	})
	if !g.Held() {
		t.Fatal("Hold() did not hold the group")
	}
	setScanHook(t, pgid, func() {
		_, _ = in.Write([]byte("\n"))
		waitExited(t, pgid)
	})
	if !g.Alive() {
		t.Fatal("Alive() = false while the sleep forked during the scan still runs")
	}
}

func TestLeftAfterExit_SeesAMemberForkedDuringTheScan(t *testing.T) {
	// A member waits on a fifo, then forks the sleep and exits; the leader
	// exits at once and stays unreaped, as Wait leaves it.
	fifo := filepath.Join(t.TempDir(), "go")
	if err := syscall.Mkfifo(fifo, 0o600); err != nil {
		t.Fatal(err)
	}
	pidFile := fifo + ".pid"
	c := exec.CommandContext(t.Context(), "sh", "-c", `sh -c 'read _ < "$1"; sleep 300 & exit 0' sh "$1" & echo $! > "$2"`, "sh", fifo, pidFile)
	c.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	pgid := c.Process.Pid
	t.Cleanup(func() {
		_ = syscall.Kill(-pgid, syscall.SIGKILL)
		_ = c.Wait()
	})
	if !AwaitExit(pgid) {
		t.Skip("cannot wait without reaping")
	}
	b, err := os.ReadFile(pidFile)
	if err != nil {
		t.Fatal(err)
	}
	member, err := strconv.Atoi(string(bytes.TrimSpace(b)))
	if err != nil {
		t.Fatal(err)
	}
	setScanHook(t, pgid, func() {
		f, err := os.OpenFile(fifo, os.O_WRONLY, 0)
		if err != nil {
			t.Error(err)
			return
		}
		_, _ = f.WriteString("\n")
		_ = f.Close()
		waitExited(t, member)
	})
	if !leftAfterExit(pgid) {
		t.Fatal("leftAfterExit() = false while the sleep forked during the scan still runs")
	}
}
