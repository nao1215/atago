//go:build !windows

package procgroup

import (
	"errors"
	"syscall"
)

const (
	sigTerm = syscall.SIGTERM
	sigKill = syscall.SIGKILL
)

// Signal delivers sig to every member of group pgid. A group with no member
// left is not an error: the outcome the caller wants has already happened.
func Signal(pgid int, sig syscall.Signal) error {
	if pgid <= 0 {
		return nil
	}
	if err := syscall.Kill(-pgid, sig); err != nil && !errors.Is(err, syscall.ESRCH) {
		return err
	}
	return nil
}

// Alive reports whether group pgid has a member that has not exited. Signal 0
// answers that for most members, but it also reaches a zombie, which has
// exited and only waits to be collected; liveMember tells the two apart where
// the platform can.
func Alive(pgid int) bool {
	if pgid <= 0 {
		return false
	}
	if err := syscall.Kill(-pgid, 0); errors.Is(err, syscall.ESRCH) {
		return false
	}
	return liveMember(pgid)
}
