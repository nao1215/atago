//go:build !windows

package cmd

import (
	"errors"
	"os"

	"golang.org/x/sys/unix"
)

// isExecutable reports whether atago may execute p, the way Go's own lookup
// decides: access(2) with X_OK (atago is never setuid, so the real and
// effective ids agree), so a file whose execute bit belongs to another
// user, or one on a noexec mount, is not a hit. Only when the kernel cannot
// answer does it fall back to the mode bits.
func isExecutable(p string) bool {
	fi, err := os.Stat(p)
	if err != nil || !fi.Mode().IsRegular() {
		return false
	}
	err = unix.Access(p, unix.X_OK)
	if err == nil {
		return true
	}
	if errors.Is(err, unix.ENOSYS) || errors.Is(err, unix.EPERM) {
		return fi.Mode().Perm()&0o111 != 0
	}
	return false
}
