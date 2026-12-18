package procgroup

import (
	"errors"
	"unsafe"
)

// This file holds the platform-neutral half of reading a Windows job's
// process list, so the rules for when the answer counts as complete are
// tested on every OS. The Windows build supplies the system calls.

// jobListHeader is how many uintptr slots the list's two leading ULONGs take.
const jobListHeader = int(8 / unsafe.Sizeof(uintptr(0)))

// jobListAttempts bounds the retries when the job grows between queries.
const jobListAttempts = 5

// errMoreData is the query's "buffer too small" (ERROR_MORE_DATA).
var errMoreData = errors.New("more data")

// jobQuery fills buf with the job's process id list and returns the number
// of processes assigned to the job and the number of ids it wrote.
type jobQuery func(buf []uintptr) (assigned, inList uint32, err error)

// jobIDs reads the job's complete process id list, growing the buffer while
// it is too small. A list shorter than the job's process count is never
// returned as complete: ok is false when completeness cannot be established.
func jobIDs(query jobQuery) (ids []uintptr, ok bool) {
	n := 64
	for range jobListAttempts {
		buf := make([]uintptr, jobListHeader+n)
		assigned, inList, err := query(buf)
		switch {
		case err != nil && !errors.Is(err, errMoreData):
			return nil, false
		case err == nil && inList >= assigned && int(inList) <= n:
			return append([]uintptr(nil), buf[jobListHeader:jobListHeader+int(inList)]...), true
		}
		n = max(n*2, int(assigned)+32)
	}
	return nil, false
}

// procState is what inspecting one process of the job found.
type procState int

const (
	// procLive is a running process created since the step began.
	procLive procState = iota
	// procSkip is a process that is gone or older than the step.
	procSkip
	// procUnknown is a process atago could not inspect.
	procUnknown
)

// collectLive keeps the live processes among ids. One process that could not
// be inspected makes the whole answer unknown: it may be the holder.
func collectLive(ids []uintptr, inspect func(pid uint32) (Proc, procState)) ([]Proc, bool) {
	var out []Proc
	for _, id := range ids {
		p, st := inspect(uint32(id)) // #nosec G115 -- a Windows pid fits a uint32
		switch st {
		case procLive:
			out = append(out, p)
		case procUnknown:
			return nil, false
		case procSkip:
		}
	}
	return out, true
}
