//go:build !windows

package fsread

import (
	"os"
	"syscall"
)

const (
	openNonblock = syscall.O_NONBLOCK
	openNoFollow = syscall.O_NOFOLLOW
)

// openReadOnly opens path for reading with the given flags.
func openReadOnly(path string, flag int) (*os.File, error) {
	return os.OpenFile(path, flag, 0) // #nosec G304 -- callers pass a path they resolved or the spec author declared
}
