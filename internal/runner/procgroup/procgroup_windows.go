//go:build windows

package procgroup

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Windows has no process groups, so no Group is ever held there: Alive is
// false and nothing is signaled. A registry owns a job object instead (see the
// package documentation).

type signal int

const (
	sigTerm signal = iota
	sigKill
)

func (g *Group) signal(signal) error { return nil }

func groupAlive(int, int) bool { return false }

// Hold holds nothing on Windows; see the package documentation.
func Hold(pgid int) *Group { return &Group{pgid: pgid} }

// Prepare makes cmd start suspended when ctx carries a registry, so Started
// can put it in the registry's job before it runs anything. A process that
// starts running first could start a child before the assignment, and that
// child would be outside the job. Call it after anything else that sets
// cmd.SysProcAttr, since it keeps what is there.
func Prepare(ctx context.Context, cmd *exec.Cmd) {
	if registryFrom(ctx) == nil {
		return
	}
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	cmd.SysProcAttr.CreationFlags |= windows.CREATE_SUSPENDED
}

// Started puts cmd, started suspended by Prepare, in the job of the registry
// ctx carries and resumes it. Every process it starts from then on is in the
// job too. The error means the process could not be resumed; the caller has
// to kill it, or it waits suspended forever.
func Started(ctx context.Context, cmd *exec.Cmd) error {
	r := registryFrom(ctx)
	if r == nil || cmd.Process == nil || cmd.SysProcAttr == nil || cmd.SysProcAttr.CreationFlags&windows.CREATE_SUSPENDED == 0 {
		return nil
	}
	h, err := windows.OpenProcess(windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE|windows.PROCESS_SUSPEND_RESUME, false, uint32(cmd.Process.Pid)) // #nosec G115 -- pid fits a uint32 on Windows
	if err != nil {
		return fmt.Errorf("open the suspended process: %w", err)
	}
	defer windows.CloseHandle(h)
	// A failed assignment leaves the process outside the job, which is how it
	// ran before jobs; it must still be resumed.
	if j, err := r.job.get(); err == nil {
		_ = windows.AssignProcessToJobObject(j, h)
	}
	if err := resumeProcess(h); err != nil {
		return fmt.Errorf("resume the suspended process: %w", err)
	}
	return nil
}

// Wait is cmd.Wait on Windows: the job, not a group, holds what the command
// leaves running.
func Wait(_ context.Context, cmd *exec.Cmd) error { return cmd.Wait() }

var procNtResumeProcess = windows.NewLazySystemDLL("ntdll.dll").NewProc("NtResumeProcess")

// resumeProcess resumes every thread of a process created suspended. Go's
// os/exec does not hand out the primary thread's handle, which ResumeThread
// would need; NtResumeProcess takes the process handle.
func resumeProcess(h windows.Handle) error {
	if err := procNtResumeProcess.Find(); err != nil {
		return err
	}
	status, _, _ := procNtResumeProcess.Call(uintptr(h))
	if status != 0 {
		return fmt.Errorf("NtResumeProcess: NTSTATUS 0x%08x", status)
	}
	return nil
}

// job is a registry's job object, created on first use. KILL_ON_JOB_CLOSE ends
// what is left in it if atago exits without stopping it. BREAKAWAY_OK lets a
// process that asks to leave the job (CREATE_BREAKAWAY_FROM_JOB) do so, as a
// setsid leaves a group on POSIX; without it, such a process would fail to
// start at all.
type job struct {
	mu sync.Mutex
	h  windows.Handle
}

func (j *job) get() (windows.Handle, error) {
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.h != 0 {
		return j.h, nil
	}
	h, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return 0, err
	}
	info := windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION{
		BasicLimitInformation: windows.JOBOBJECT_BASIC_LIMIT_INFORMATION{
			LimitFlags: windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE | windows.JOB_OBJECT_LIMIT_BREAKAWAY_OK,
		},
	}
	if _, err := windows.SetInformationJobObject(
		h,
		uint32(windows.JobObjectExtendedLimitInformation),
		uintptr(unsafe.Pointer(&info)), // #nosec G103 -- documented x/sys pattern: pass the struct address to a uintptr-typed syscall arg
		uint32(unsafe.Sizeof(info)),
	); err != nil {
		_ = windows.CloseHandle(h)
		return 0, err
	}
	j.h = h
	return h, nil
}

// jobAccounting is JOBOBJECT_BASIC_ACCOUNTING_INFORMATION, which x/sys does
// not declare.
type jobAccounting struct {
	TotalUserTime             int64
	TotalKernelTime           int64
	ThisPeriodTotalUserTime   int64
	ThisPeriodTotalKernelTime int64
	TotalPageFaultCount       uint32
	TotalProcesses            uint32
	ActiveProcesses           uint32
	TotalTerminatedProcesses  uint32
}

// activeProcesses reports how many processes of the job are still running.
func activeProcesses(h windows.Handle) (uint32, error) {
	var info jobAccounting
	err := windows.QueryInformationJobObject(h, windows.JobObjectBasicAccountingInformation,
		uintptr(unsafe.Pointer(&info)), // #nosec G103 -- see SetInformationJobObject above
		uint32(unsafe.Sizeof(info)), nil)
	return info.ActiveProcesses, err
}

// stop terminates every process still in the job and closes it. Windows has no
// SIGTERM to send first, so a process left running is terminated outright,
// which the outcome records as Terminated. It waits, bounded, for the
// processes to be gone, since one that still runs keeps its files open and
// the scenario's workdir could not be removed.
func (j *job) stop() []Outcome {
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.h == 0 {
		return nil
	}
	defer func() {
		_ = windows.CloseHandle(j.h)
		j.h = 0
	}()
	n, err := activeProcesses(j.h)
	if err != nil || n == 0 {
		_ = windows.TerminateJobObject(j.h, 1)
		return nil
	}
	_ = windows.TerminateJobObject(j.h, 1)
	out := Outcome{Terminated: true}
	deadline := time.Now().Add(reapWait)
	for {
		n, err := activeProcesses(j.h)
		if err != nil || n == 0 {
			break
		}
		if !time.Now().Before(deadline) {
			out.Survived = true
			break
		}
		time.Sleep(pollInterval)
	}
	return []Outcome{out}
}

// running lists the job's processes created at or after since. It answers
// known=false rather than a partial list: a holder missing from the list would
// make the caller wait longer and then say no process was running.
func (j *job) running(since time.Time) ([]Proc, bool) {
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.h == 0 {
		return nil, false
	}
	ids, ok := jobIDs(func(buf []uintptr) (uint32, uint32, error) { return queryJobIDs(j.h, buf) })
	if !ok {
		return nil, false
	}
	return collectLive(ids, func(pid uint32) (Proc, procState) { return inspect(pid, since) })
}

// queryJobIDs fills buf with a JOBOBJECT_BASIC_PROCESS_ID_LIST, which x/sys
// does not declare: two ULONGs (assigned, in list) and then ULONG_PTR ids.
// The ids land in buf[jobListHeader:]; it returns the two counts.
func queryJobIDs(h windows.Handle, buf []uintptr) (assigned, inList uint32, err error) {
	err = windows.QueryInformationJobObject(h, windows.JobObjectBasicProcessIdList,
		uintptr(unsafe.Pointer(&buf[0])),                     // #nosec G103 -- see SetInformationJobObject above
		uint32(uintptr(len(buf))*unsafe.Sizeof(buf[0])), nil) // #nosec G115 -- the buffer is far below 4GiB
	head := (*[2]uint32)(unsafe.Pointer(&buf[0])) // #nosec G103 -- the list's two leading ULONGs
	if errors.Is(err, windows.ERROR_MORE_DATA) {
		err = errMoreData
	}
	return head[0], head[1], err
}

// inspect classifies one process of the job. Only a process that is certainly
// gone, or certainly older than since, is left out; any other failure makes
// the answer unknown. The image name is optional.
func inspect(pid uint32, since time.Time) (Proc, procState) {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		// A pid that no longer names a process is refused as an invalid
		// parameter; access denied and the like say nothing about liveness.
		if errors.Is(err, windows.ERROR_INVALID_PARAMETER) {
			return Proc{}, procSkip
		}
		return Proc{}, procUnknown
	}
	defer windows.CloseHandle(h)
	var code uint32
	if err := windows.GetExitCodeProcess(h, &code); err != nil {
		return Proc{}, procUnknown
	}
	if code != stillActive {
		return Proc{}, procSkip
	}
	var created, exited, kernel, user windows.Filetime
	if err := windows.GetProcessTimes(h, &created, &exited, &kernel, &user); err != nil {
		return Proc{}, procUnknown
	}
	if time.Unix(0, created.Nanoseconds()).Before(since) {
		return Proc{}, procSkip
	}
	p := Proc{PID: int(pid)}
	buf := make([]uint16, windows.MAX_LONG_PATH)
	size := uint32(len(buf)) // #nosec G115 -- MAX_LONG_PATH fits a uint32
	if err := windows.QueryFullProcessImageName(h, 0, &buf[0], &size); err == nil {
		p.Image = filepath.Base(windows.UTF16ToString(buf[:size]))
	}
	return p, procLive
}

// stillActive is STILL_ACTIVE, the exit code GetExitCodeProcess reports for a
// process that has not exited.
const stillActive = 259
