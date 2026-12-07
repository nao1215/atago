//go:build !windows && !linux && !darwin

package procgroup

// holdSupported is false here: nothing portable lists a group's members, so
// the anchor could not be told apart from them, and atago holds no group.
const holdSupported = false

// liveMember answers for platforms without /proc or the process sysctl atago
// reads: signal 0 already found a member, and nothing portable tells a zombie
// apart from a running process, so the group counts as alive. No group is held
// on these platforms, so this is only reached through groupAlive directly.
func liveMember(int, int) bool { return true }

// leftAfterExit is never reached here: AwaitExit cannot wait without reaping,
// so nothing asks what a leader left behind.
func leftAfterExit(int) bool { return false }
