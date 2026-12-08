package procgroup

import "golang.org/x/sys/unix"

// holdSupported is true where liveMember can tell the anchor and zombies
// apart from the members that still run.
const holdSupported = true

// szomb is the kinfo_proc p_stat of a process that exited and was not reaped
// yet (SZOMB in <sys/proc.h>).
const szomb = 5

// liveMember asks the kernel for the members of pgid (the kern.proc.pgrp
// sysctl) and reports whether one of them is neither a zombie nor exclude
// (the group's anchor, or 0). When the sysctl fails there is nothing better
// to ask, so the group counts as alive.
func liveMember(pgid, exclude int) bool {
	procs, err := unix.SysctlKinfoProcSlice("kern.proc.pgrp", pgid)
	if err != nil {
		return true
	}
	for i := range procs {
		p := &procs[i].Proc
		if int(p.P_pid) == exclude || p.P_stat == szomb {
			continue
		}
		return true
	}
	return false
}

// leftAfterExit reports whether group pgid, whose leader has exited and is not
// reaped yet, still has a running member. The sysctl lists only the group's
// members, so asking costs little, and the zombie leader is skipped.
func leftAfterExit(pgid int) bool { return liveMember(pgid, 0) }
