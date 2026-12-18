package procgroup

import (
	"errors"
	"reflect"
	"testing"
)

// fakeJob answers a query with ids, writing as many as fit and reporting
// ERROR_MORE_DATA when they do not, the way QueryInformationJobObject does.
// short makes it report fewer ids in the list than are assigned even though
// they fit.
func fakeJob(ids []uintptr, short bool, calls *int) jobQuery {
	return func(buf []uintptr) (uint32, uint32, error) {
		*calls++
		room := len(buf) - jobListHeader
		n := min(room, len(ids))
		if short && n > 0 {
			n--
		}
		copy(buf[jobListHeader:], ids[:n])
		var err error
		if room < len(ids) {
			err = errMoreData
		}
		return uint32(len(ids)), uint32(n), err
	}
}

func seq(n int) []uintptr {
	out := make([]uintptr, n)
	for i := range out {
		out[i] = uintptr(1000 + i)
	}
	return out
}

func TestJobIDs(t *testing.T) {
	t.Parallel()
	t.Run("fits the first buffer", func(t *testing.T) {
		t.Parallel()
		calls := 0
		got, ok := jobIDs(fakeJob(seq(3), false, &calls))
		if !ok || !reflect.DeepEqual(got, seq(3)) || calls != 1 {
			t.Errorf("jobIDs = %v, %v after %d calls; want all 3 ids in 1 call", got, ok, calls)
		}
	})
	t.Run("grows past a truncated list", func(t *testing.T) {
		t.Parallel()
		calls := 0
		got, ok := jobIDs(fakeJob(seq(300), false, &calls))
		if !ok || !reflect.DeepEqual(got, seq(300)) {
			t.Errorf("jobIDs returned %d ids, ok=%v; want all 300", len(got), ok)
		}
		if calls < 2 {
			t.Errorf("jobIDs made %d calls; the 64-slot first buffer cannot hold 300", calls)
		}
	})
	t.Run("never complete is unknown", func(t *testing.T) {
		t.Parallel()
		calls := 0
		if got, ok := jobIDs(fakeJob(seq(5), true, &calls)); ok {
			t.Errorf("jobIDs = %v, ok=true for a list that never holds every assigned process", got)
		}
	})
	t.Run("query failure is unknown", func(t *testing.T) {
		t.Parallel()
		fail := func([]uintptr) (uint32, uint32, error) { return 0, 0, errors.New("denied") }
		if _, ok := jobIDs(fail); ok {
			t.Error("jobIDs ok=true after the query failed")
		}
	})
}

func TestCollectLive(t *testing.T) {
	t.Parallel()
	states := map[uint32]procState{1: procLive, 2: procSkip, 3: procLive}
	inspect := func(pid uint32) (Proc, procState) { return Proc{PID: int(pid)}, states[pid] }
	got, ok := collectLive([]uintptr{1, 2, 3}, inspect)
	if !ok || !reflect.DeepEqual(got, []Proc{{PID: 1}, {PID: 3}}) {
		t.Errorf("collectLive = %v, %v; want pids 1 and 3", got, ok)
	}
	states[2] = procUnknown
	if got, ok := collectLive([]uintptr{1, 2, 3}, inspect); ok {
		t.Errorf("collectLive = %v, ok=true although pid 2 could not be inspected", got)
	}
}
