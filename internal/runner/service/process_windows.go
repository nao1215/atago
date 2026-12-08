//go:build windows

package service

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"sync"
	"time"
	"unsafe"

	"github.com/nao1215/atago/internal/diag"
	runnercmd "github.com/nao1215/atago/internal/runner/cmd"
	"golang.org/x/sys/windows"
)

// processCmd wraps an *exec.Cmd and tears down the whole process tree on
// teardown. Windows has no process groups, so a service launched with `shell:
// true` that forks further children would orphan them on a bare process kill
// (the previous behavior). Explicit teardown uses `taskkill /T`, which walks the
// LIVE process tree at kill time — race-free, and the same mechanism the pty
// runner uses. Separately, the process is tied to a kill-on-close job object
// whose JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE reaps survivors if atago itself exits
// without a clean teardown; that path is best-effort (a child forked before the
// post-Start assignment lands would escape the job, though not taskkill).
type processCmd struct {
	cmd *exec.Cmd
	// teardown carries the launch context's VALUES with its cancellation
	// removed. killTree has to spawn taskkill at moments when the launch context
	// is already done — that is what a cancel-driven teardown is — so an
	// inherited cancellation would kill the killer before it reached the tree.
	teardown context.Context

	mu   sync.Mutex
	job  windows.Handle
	down bool
}

func newProcessCmd(ctx context.Context, name string, args []string) *processCmd {
	c := exec.CommandContext(ctx, name, args...) // #nosec G204 -- executing user-declared service commands is the purpose of atago
	c.WaitDelay = 5 * time.Second
	p := &processCmd{cmd: c, teardown: context.WithoutCancel(ctx)}
	// On scenario-context cancellation, tear down the whole tree, not just the
	// leader — mirroring the POSIX runner's process-group kill on cancel.
	c.Cancel = func() error { p.killTree(); return nil }
	return p
}

// started ties the freshly-started process to a kill-on-close job object as
// crash-insurance. Start calls it right after cmd.Start(); children the service
// spawns afterward join the job automatically. A child forked before this
// assignment lands would escape the job, but that only weakens the
// atago-crashed-without-teardown path — explicit teardown goes through
// killTree's race-free taskkill /T. A failure here is non-fatal: the service
// still runs and killTree still tears the tree down.
func (p *processCmd) started() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.cmd.Process == nil || p.down {
		return nil
	}
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return err
	}
	info := windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION{
		BasicLimitInformation: windows.JOBOBJECT_BASIC_LIMIT_INFORMATION{
			LimitFlags: windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE,
		},
	}
	if _, err := windows.SetInformationJobObject(
		job,
		uint32(windows.JobObjectExtendedLimitInformation),
		uintptr(unsafe.Pointer(&info)), // #nosec G103 -- documented x/sys pattern: pass the struct address to a uintptr-typed syscall arg
		uint32(unsafe.Sizeof(info)),
	); err != nil {
		_ = windows.CloseHandle(job)
		return err
	}
	h, err := windows.OpenProcess(windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE, false, uint32(p.cmd.Process.Pid)) // #nosec G115 -- pid fits a uint32 on Windows
	if err != nil {
		_ = windows.CloseHandle(job)
		return err
	}
	defer windows.CloseHandle(h)
	if err := windows.AssignProcessToJobObject(job, h); err != nil {
		_ = windows.CloseHandle(job)
		return err
	}
	p.job = job
	return nil
}

// terminate and kill are identical on Windows: there is no SIGTERM to deliver, so
// a "graceful" stop is the same hard tree kill as the escalated one. This mirrors
// the pre-existing Windows behavior (both were a process kill); the only change
// is that the whole tree now goes down, not just the leader.
func (p *processCmd) terminate() { p.killTree() }
func (p *processCmd) kill()      { p.killTree() }

// sweep ends whatever is left in the job after the leader has exited. taskkill
// /T cannot help then: it walks the tree from the leader's pid, and a child the
// leader left behind is no longer under it. The job still holds that child, so
// terminating the job reaches it. Without a job (its creation failed), there is
// nothing left to follow.
func (p *processCmd) sweep() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.job != 0 {
		_ = windows.TerminateJobObject(p.job, 1)
		_ = windows.CloseHandle(p.job)
		p.job = 0
	}
	p.down = true
}

// alive reports false: Windows has no process groups, so liveness is the
// leader's alone and the job object stands in for the group at teardown.
func (p *processCmd) alive() bool { return false }

// waitGone has no group to wait for; see alive.
func (p *processCmd) waitGone(time.Time) bool { return true }

// signalNumber reports no signal: signal steps are refused on Windows.
func signalNumber(string) (int, bool) { return 0, false }

// killSignal returns 0: Windows has no signals to die by.
func killSignal(*os.ProcessState) int { return 0 }

// describeExit names a reaped process's exit code. Windows has no signals to
// report.
func describeExit(ps *os.ProcessState) string {
	return fmt.Sprintf("exit code %d", ps.ExitCode())
}

// killTree terminates the whole process tree and releases the job handle. It is
// idempotent: the graceful-then-hard teardown in service.Stop calls it twice,
// and once the tree is down the second call is a no-op.
func (p *processCmd) killTree() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.down {
		return
	}
	p.down = true
	// Race-free explicit teardown: taskkill /T walks the LIVE process tree at
	// kill time, so it reaps descendants even one spawned in the window between
	// Start and the job assignment, through the KillTree every runner shares.
	if p.cmd.Process != nil {
		runnercmd.KillTree(p.teardown, p.cmd.Process.Pid)
	}
	// Release the job. Its KILL_ON_JOB_CLOSE is crash-insurance (if atago dies
	// without a clean teardown); the taskkill above already stopped the tree,
	// and terminating the job also reaches a child the leader orphaned, which
	// the tree walk cannot find.
	if p.job != 0 {
		_ = windows.TerminateJobObject(p.job, 1)
		_ = windows.CloseHandle(p.job)
		p.job = 0
	}
}

// signalByName rejects signal steps on Windows (#23): there are no POSIX signals
// to deliver. The loader accepts the step everywhere; execution reports a clear
// error, mirroring the pty runner's contract.
func (p *processCmd) signalByName(string) error {
	return diag.UnsupportedOnPlatform.Errorf("signal steps are not supported on Windows (POSIX-only; gate the scenario with `skip: {os: windows}`)")
}
