package procgroup

import (
	"errors"

	"golang.org/x/sys/unix"
)

// AwaitExit blocks until pid, a child of atago, has exited, and leaves it
// unreaped (WNOWAIT), so the caller can still act on its group before the
// pid is freed. It reports false when it could not wait, and the caller then
// reaps without that window.
func AwaitExit(pid int) bool {
	var info unix.Siginfo
	for {
		err := unix.Waitid(unix.P_PID, pid, &info, unix.WEXITED|unix.WNOWAIT, nil)
		if errors.Is(err, unix.EINTR) {
			continue
		}
		return err == nil
	}
}
