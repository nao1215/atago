package procgroup

import (
	"bytes"
	"os"
	"strconv"
	"sync/atomic"
	"syscall"
)

// holdSupported is true where liveMember can tell the anchor and zombies
// apart from the members that still run.
const holdSupported = true

// liveMember scans /proc for a member of pgid that is not a zombie and not
// exclude (the group's anchor, or 0).
//
// A zombie matters here because of who reaps it. An orphaned member is
// reparented to init, and when atago itself runs as pid 1 (the container image
// starts it that way), nothing ever collects the status: the zombie stays a
// group member forever, and a wait on signal 0 alone would always time out.
// Without /proc there is nothing better to ask, so the group counts as alive.
//
// A scan that finds nobody is confirmed with the group stopped (see
// confirmGone).
func liveMember(pgid, exclude int) bool {
	return !confirmGone(pgid, func() bool { return scanMembers(pgid, exclude) })
}

// scanMembers is one pass of liveMember over /proc.
func scanMembers(pgid, exclude int) bool {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return true
	}
	afterListing(pgid)
	want := []byte(strconv.Itoa(pgid))
	skip := strconv.Itoa(exclude)
	for _, e := range entries {
		name := e.Name()
		if name == "" || name[0] < '0' || name[0] > '9' || name == skip {
			continue
		}
		pid, err := strconv.Atoi(name)
		if err != nil {
			continue
		}
		if memberRunning(pid, want) {
			return true
		}
	}
	return false
}

// leftAfterExit reports whether group pgid, whose leader (pid pgid) has exited
// and is not reaped yet, still has a running member. It is asked once per
// command, so it avoids reading every process: a member was forked, directly
// or not, from the leader, after it, so its pid comes after the leader's in
// the kernel's cyclic allocation, up to the last pid handed out
// (ns_last_pid). Only those processes are read. When the counter wrapped all
// the way past the leader during the command, which takes pid_max forks, a
// member can be missed and is then left running, as before atago followed
// groups; nothing is ever signaled by mistake. Without ns_last_pid it reads
// every process. A scan that finds nobody is confirmed with the group stopped
// (see confirmGone).
func leftAfterExit(pgid int) bool {
	return !confirmGone(pgid, func() bool { return scanLeftAfterExit(pgid) })
}

// scanLeftAfterExit is one pass of leftAfterExit.
func scanLeftAfterExit(pgid int) bool {
	b, err := os.ReadFile("/proc/sys/kernel/ns_last_pid")
	if err != nil {
		return scanMembers(pgid, 0)
	}
	last, err := strconv.Atoi(string(bytes.TrimSpace(b)))
	if err != nil {
		return scanMembers(pgid, 0)
	}
	want := []byte(strconv.Itoa(pgid))
	if last >= pgid && last-pgid <= directScanLimit {
		afterListing(pgid)
		// Few pids were handed out since the leader: read each of them, most
		// of which are gone already, rather than list every process.
		for pid := pgid + 1; pid <= last; pid++ {
			if memberRunning(pid, want) {
				return true
			}
		}
		return false
	}
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return true
	}
	afterListing(pgid)
	for _, e := range entries {
		pid, err := strconv.Atoi(e.Name())
		if err != nil || !after(pid, pgid, last) {
			continue
		}
		if memberRunning(pid, want) {
			return true
		}
	}
	return false
}

// confirmGone reports whether group pgid has no running member, given scan,
// one pass over /proc that reports whether it found one. A pass is not a
// snapshot: after it has fixed which processes it reads, a member it reads
// later can fork a successor and exit, and the successor is in none of the
// processes the pass reads. A pass that finds nobody therefore proves nothing
// on its own, so it is repeated with every member of the group stopped. A
// signal to a group reaches every member atomically with respect to fork, so
// once SIGSTOP is sent, no member can start another until SIGCONT: the
// second pass sees every process the group has, and a successor the first one
// missed is found, stopped, and counts as running. SIGCONT then lets the group
// go on. The stop reaches only what the first pass found not running (the
// anchor, zombies) unless a member was hiding.
//
// Call it only while the id is reserved for the group (by its anchor or its
// unreaped leader), which every caller does: the stop must not reach another
// group. When the group cannot be stopped (no process of it can be signaled
// any more, which ESRCH reports, or none may be), the first pass stands.
func confirmGone(pgid int, scan func() bool) bool {
	if scan() {
		return false
	}
	if pgid <= 0 || syscall.Kill(-pgid, syscall.SIGSTOP) != nil {
		return true
	}
	defer func() { _ = syscall.Kill(-pgid, syscall.SIGCONT) }()
	return !scan()
}

// directScanLimit is how many pids handed out since the leader leftAfterExit
// reads one by one before it lists /proc instead. A read of a pid that no
// longer exists fails at once, so this is cheaper than a listing up to about
// the number of processes a machine runs.
const directScanLimit = 1024

// after reports whether pid was handed out after leader, up to last, in the
// kernel's cyclic pid allocation.
func after(pid, leader, last int) bool {
	if last >= leader {
		return pid > leader && pid <= last
	}
	return pid > leader || pid <= last
}

// memberRunning reports whether process pid is in group want (its id as
// text) and has not exited.
func memberRunning(pid int, want []byte) bool {
	b, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat") // #nosec G304 -- a procfs path built from a pid
	if err != nil {
		return false // exited between the listing and the read
	}
	i := bytes.LastIndexByte(b, ')')
	if i < 0 {
		return false
	}
	fields := bytes.Fields(b[i+1:])
	if len(fields) < 3 || !bytes.Equal(fields[2], want) {
		return false
	}
	state := fields[0]
	return len(state) != 1 || (state[0] != 'Z' && state[0] != 'X')
}

// scanHook, when set, runs once a scan of group pgid has fixed the processes it
// will read and before it reads them. Tests use it to change the group in that
// window, which is where a fork can hide a member from the scan.
var scanHook atomic.Pointer[func(pgid int)]

func afterListing(pgid int) {
	if h := scanHook.Load(); h != nil {
		(*h)(pgid)
	}
}
