//go:build freebsd && (amd64 || arm64 || riscv64)

package procgroup

import (
	"encoding/binary"
	"os"
	"syscall"
	"testing"

	"golang.org/x/sys/unix"
)

// kinfoRecord builds one kinfo_proc record of size bytes with the fields
// runningMember reads.
func kinfoRecord(size, pid int, stat byte) []byte {
	b := make([]byte, size)
	binary.LittleEndian.PutUint32(b[kinfoStructSize:], uint32(size)) // #nosec G115 -- test sizes are small
	binary.LittleEndian.PutUint32(b[kinfoPID:], uint32(pid))         // #nosec G115 -- test pids are small
	b[kinfoStat] = stat
	return b
}

func TestRunningMember_ReadsTheRecords(t *testing.T) {
	t.Parallel()

	const size, sleeping = 1088, 3
	join := func(recs ...[]byte) []byte {
		var b []byte
		for _, r := range recs {
			b = append(b, r...)
		}
		return b
	}
	tests := []struct {
		name    string
		buf     []byte
		exclude int
		want    bool
	}{
		{name: "no member", buf: nil, want: false},
		{name: "a running member", buf: kinfoRecord(size, 10, sleeping), want: true},
		{name: "only a zombie", buf: kinfoRecord(size, 10, szomb), want: false},
		{name: "only the anchor", buf: kinfoRecord(size, 11, sleeping), exclude: 11, want: false},
		{name: "zombie leader and anchor", buf: join(kinfoRecord(size, 10, szomb), kinfoRecord(size, 11, sleeping)), exclude: 11, want: false},
		{name: "a running member after the zombie", buf: join(kinfoRecord(size, 10, szomb), kinfoRecord(size, 12, sleeping)), exclude: 11, want: true},
		{name: "a record of a larger layout", buf: join(kinfoRecord(size+64, 10, szomb), kinfoRecord(size+64, 12, sleeping)), want: true},
		{name: "a truncated record counts as alive", buf: kinfoRecord(size, 10, szomb)[:kinfoStat], want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := runningMember(tt.buf, tt.exclude); got != tt.want {
				t.Errorf("runningMember() = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestLiveMember_MatchesTheKernelLayout checks the offsets against the kernel:
// the records of the test's own group step by ki_structsize, and the test
// process is among them with its pid and a state that is not a zombie.
func TestLiveMember_MatchesTheKernelLayout(t *testing.T) {
	t.Parallel()

	pgid, err := syscall.Getpgid(0)
	if err != nil {
		t.Fatal(err)
	}
	buf, err := unix.SysctlRaw("kern.proc.pgrp", pgid)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for b := buf; len(b) > 0; {
		size := int(binary.LittleEndian.Uint32(b[kinfoStructSize:]))
		if size < kinfoStat+1 || size > len(b) {
			t.Fatalf("ki_structsize = %d with %d bytes left", size, len(b))
		}
		if int(int32(binary.LittleEndian.Uint32(b[kinfoPID:]))) == os.Getpid() { // #nosec G115 -- ki_pid is a pid_t
			found = true
			if b[kinfoStat] == szomb {
				t.Error("the running test process reads as a zombie")
			}
		}
		b = b[size:]
	}
	if !found {
		t.Fatalf("pid %d not found in the records of its own group %d", os.Getpid(), pgid)
	}
	if !liveMember(pgid, 0) {
		t.Error("liveMember() = false for the test's own group")
	}
}

// A child forked into a bucket the first scan had passed shows in the next
// scan, so one empty scan does not make the group gone.
func TestAnyRunning_NeedsTwoEmptyScans(t *testing.T) {
	t.Parallel()

	const size, sleeping = 1088, 3
	zombieLeader := kinfoRecord(size, 10, szomb)
	child := kinfoRecord(size, 11, sleeping)
	scans := [][]byte{zombieLeader, append(append([]byte(nil), zombieLeader...), child...)}
	calls := 0
	scan := func() ([]byte, error) {
		buf := scans[min(calls, len(scans)-1)]
		calls++
		return buf, nil
	}
	if !anyRunning(scan, 0) {
		t.Fatal("a member that appeared in the second scan was missed")
	}
	if calls != 2 {
		t.Fatalf("scanned %d times, want 2", calls)
	}

	calls = 0
	if anyRunning(func() ([]byte, error) { calls++; return zombieLeader, nil }, 0) {
		t.Fatal("a group of zombies counted as alive")
	}
	if calls != emptyScans {
		t.Fatalf("a gone group was scanned %d times, want %d", calls, emptyScans)
	}

	if !anyRunning(func() ([]byte, error) { return nil, unix.EPERM }, 0) {
		t.Fatal("a failed scan counted as gone")
	}
}
