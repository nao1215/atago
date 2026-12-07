package procgroup

import (
	"bytes"
	"os"
	"strconv"
)

// liveMember scans /proc for a member of pgid that is not a zombie.
//
// A zombie matters here because of who reaps it. An orphaned member is
// reparented to init, and when atago itself runs as pid 1 (the container image
// starts it that way), nothing ever collects the status: the zombie stays a
// group member forever, and a wait on signal 0 alone would always time out.
// Without /proc there is nothing better to ask, so the group counts as alive.
func liveMember(pgid int) bool {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return true
	}
	want := []byte(strconv.Itoa(pgid))
	for _, e := range entries {
		name := e.Name()
		if name == "" || name[0] < '0' || name[0] > '9' {
			continue
		}
		b, err := os.ReadFile("/proc/" + name + "/stat") // #nosec G304 -- a procfs path built from a /proc entry name
		if err != nil {
			continue // exited between the listing and the read
		}
		// The command name is in parentheses and may contain spaces or ')', so
		// the fields are counted from the last ')': state, ppid, pgrp.
		i := bytes.LastIndexByte(b, ')')
		if i < 0 {
			continue
		}
		fields := bytes.Fields(b[i+1:])
		if len(fields) < 3 || !bytes.Equal(fields[2], want) {
			continue
		}
		if state := fields[0]; len(state) == 1 && (state[0] == 'Z' || state[0] == 'X') {
			continue
		}
		return true
	}
	return false
}
