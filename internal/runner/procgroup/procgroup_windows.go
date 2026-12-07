//go:build windows

package procgroup

// Windows has no process groups. Its runners stop a command's tree with
// taskkill /T and, for services, a job object, so there is nothing for this
// package to follow: no group is ever alive, and signaling one does nothing.

type signal int

const (
	sigTerm signal = iota
	sigKill
)

// Signal does nothing on Windows; see the package documentation.
func Signal(int, signal) error { return nil }

// Alive reports false on Windows; see the package documentation.
func Alive(int) bool { return false }
