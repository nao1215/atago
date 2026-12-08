//go:build !windows && !freebsd

package ptyrun

import (
	"os"
	"os/exec"
)

// OpenSessionTerminal opens the terminal a pty step or `record --pty` runs its
// program in: the pair OpenTerminal opens. tty is atago's own slave handle,
// which the caller hands to the program as its standard streams and keeps open
// until the program has been reaped: on macOS the terminal discards whatever it
// still holds the moment its last slave handle closes, even to a read already
// parked in the kernel, so the last close has to come after atago has read.
// FreeBSD needs the opposite (see session_terminal_freebsd.go).
func OpenSessionTerminal(rows, cols uint16) (master, tty *os.File, err error) {
	return OpenTerminal(rows, cols)
}

// StartChild starts cmd, whose standard streams are the slave from
// OpenSessionTerminal. Here that is cmd.Start; master is used on FreeBSD only.
func StartChild(cmd *exec.Cmd, _ *os.File) error { return cmd.Start() }
