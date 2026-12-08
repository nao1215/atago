//go:build !windows && !linux && !darwin && !(freebsd && (amd64 || arm64 || riscv64))

package procgroup

// holdSupported is false here (OpenBSD, NetBSD, 32-bit FreeBSD): atago does
// not read these platforms' process sysctl, so the anchor could not be told
// apart from the group's members, and atago holds no group.
const holdSupported = false

// liveMember answers for platforms without /proc or the process sysctl atago
// reads: signal 0 already found a member, and nothing portable tells a zombie
// apart from a running process, so the group counts as alive. No group is held
// on these platforms, so this is only reached through groupAlive directly.
func liveMember(int, int) bool { return true }

// leftAfterExit is never reached here: AwaitExit cannot wait without reaping,
// so nothing asks what a leader left behind.
func leftAfterExit(int) bool { return false }
