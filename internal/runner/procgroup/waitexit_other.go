//go:build !windows && !linux && !darwin

package procgroup

// AwaitExit reports false: this platform offers atago no way to wait for a
// child without reaping it, so the caller reaps at once.
func AwaitExit(int) bool { return false }
