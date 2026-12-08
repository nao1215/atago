//go:build freebsd && (amd64 || arm64 || riscv64)

package procgroup

import (
	"encoding/binary"
	"errors"

	"golang.org/x/sys/unix"
)

// holdSupported is true where liveMember can tell the anchor and zombies
// apart from the members that still run.
const holdSupported = true

// The parts of FreeBSD's struct kinfo_proc (<sys/user.h>) that liveMember
// reads. x/sys/unix has no Go type for it on FreeBSD, so the record is read
// from its bytes. The offsets hold on the 64-bit (LP64, little-endian)
// platforms this file builds for; 32-bit FreeBSD lays the record out
// differently and keeps the behavior of alive_other.go.
const (
	// kinfoStructSize is ki_structsize, the size of each record, which the
	// kernel puts first so a reader can step over records of a newer layout.
	kinfoStructSize = 0
	// kinfoPID is ki_pid, after two ints and eight pointers.
	kinfoPID = 72
	// kinfoStat is ki_stat, the S* process state.
	kinfoStat = 388
)

// szomb is the ki_stat of a process that exited and was not reaped yet
// (SZOMB in <sys/proc.h>).
const szomb = 5

// sysctlAttempts bounds the retries when the group grew between the sysctl's
// size query and its read (ENOMEM).
const sysctlAttempts = 3

// emptyScans is how many scans in a row must find no running member before
// a group counts as gone.
const emptyScans = 2

// liveMember asks the kernel for the members of pgid (the kern.proc.pgrp
// sysctl, which lists zombies too) and reports whether one of them is neither
// a zombie nor exclude (the group's anchor, or 0). The kernel walks the
// process table one hash bucket at a time and drops its locks between
// buckets, so one list is not a snapshot: a member can fork a child into a
// bucket the walk already passed and exit before the walk reaches its own.
// The group therefore counts as gone only after emptyScans scans in a row
// find no running member; a child forked during one scan is listed by the
// next. When the sysctl fails there is nothing better to ask, so the group
// counts as alive.
func liveMember(pgid, exclude int) bool {
	return anyRunning(func() ([]byte, error) { return groupRecords(pgid) }, exclude)
}

// anyRunning reports whether one of emptyScans scans finds a running member,
// stopping at the first that does. A failed scan counts as alive.
func anyRunning(scan func() ([]byte, error), exclude int) bool {
	for range emptyScans {
		buf, err := scan()
		if err != nil || runningMember(buf, exclude) {
			return true
		}
	}
	return false
}

// groupRecords reads the kinfo_proc records of pgid, retrying when the group
// grew between the sysctl's size query and its read (ENOMEM).
func groupRecords(pgid int) ([]byte, error) {
	var buf []byte
	var err error
	for range sysctlAttempts {
		buf, err = unix.SysctlRaw("kern.proc.pgrp", pgid)
		if !errors.Is(err, unix.ENOMEM) {
			break
		}
	}
	return buf, err
}

// runningMember walks the kinfo_proc records in buf and reports whether one
// of them is neither a zombie nor exclude. A record shorter than the fields
// it needs means a layout atago does not know; it counts as alive, as a failed
// sysctl does.
func runningMember(buf []byte, exclude int) bool {
	for len(buf) > 0 {
		if len(buf) < kinfoStat+1 {
			return true
		}
		size := int(binary.LittleEndian.Uint32(buf[kinfoStructSize:]))
		if size < kinfoStat+1 || size > len(buf) {
			return true
		}
		pid := int(int32(binary.LittleEndian.Uint32(buf[kinfoPID:]))) // #nosec G115 -- ki_pid is a pid_t
		if pid != exclude && buf[kinfoStat] != szomb {
			return true
		}
		buf = buf[size:]
	}
	return false
}

// leftAfterExit reports whether group pgid, whose leader has exited and is not
// reaped yet, still has a running member. The sysctl lists only the group's
// members, so asking costs little, and the zombie leader is skipped.
func leftAfterExit(pgid int) bool { return liveMember(pgid, 0) }
