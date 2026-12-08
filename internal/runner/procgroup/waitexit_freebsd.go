//go:build freebsd && (amd64 || arm64 || riscv64)

package procgroup

import "golang.org/x/sys/unix"

// pPID is P_PID of FreeBSD's idtype_t (<sys/wait.h>): wait6 waits for the
// process whose id it is given.
const pPID = 0

// AwaitExit blocks until pid, a child of atago, has exited, and leaves it
// unreaped (wait6 with WNOWAIT), so the caller can still act on its group
// before the pid is freed. x/sys/unix has no wrapper for wait6, so it is
// called directly; on these 64-bit platforms every argument fits a register.
// It reports false when it could not wait, and the caller then reaps without
// that window.
func AwaitExit(pid int) bool {
	for {
		_, _, errno := unix.Syscall6(unix.SYS_WAIT6, pPID, uintptr(pid), 0, unix.WEXITED|unix.WNOWAIT, 0, 0) // #nosec G115 -- a pid atago's own child got from the kernel
		if errno == unix.EINTR {
			continue
		}
		return errno == 0
	}
}
