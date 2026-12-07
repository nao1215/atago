//go:build !windows && !linux

package procgroup

// liveMember answers for platforms without /proc: signal 0 already found a
// member, and nothing portable tells a zombie apart from a running process, so
// the group counts as alive. A zombie only lingers when its parent never
// collects it, which init does for an orphan.
func liveMember(int) bool { return true }
