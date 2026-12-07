package procgroup

import (
	"errors"

	"golang.org/x/sys/unix"
)

// AwaitExit blocks until pid, a child of atago, has exited, and leaves it
// unreaped, so the caller can still act on its group before the pid is freed.
// macOS has no WNOWAIT, so it watches the process with kqueue's NOTE_EXIT,
// which reports the exit without collecting the status. A process that exited
// before the watch was set up cannot be watched (ESRCH); it is a child of
// atago that nobody reaped, so it is a zombie, which is the state the caller
// waits for. It reports false when it could not wait, and the caller then
// reaps without that window.
func AwaitExit(pid int) bool {
	kq, err := unix.Kqueue()
	if err != nil {
		return false
	}
	defer unix.Close(kq)
	change := unix.Kevent_t{
		Ident:  uint64(pid), // #nosec G115 -- a pid atago's own child got from the kernel
		Filter: unix.EVFILT_PROC,
		Flags:  unix.EV_ADD | unix.EV_ONESHOT,
		Fflags: unix.NOTE_EXIT,
	}
	events := make([]unix.Kevent_t, 1)
	for {
		n, err := unix.Kevent(kq, []unix.Kevent_t{change}, events, nil)
		switch {
		case errors.Is(err, unix.EINTR):
			// The change may already be registered; registering it again
			// replaces it, so retrying with it is harmless.
			continue
		case errors.Is(err, unix.ESRCH):
			return true
		case err != nil:
			return false
		case n == 1 && events[0].Flags&unix.EV_ERROR != 0:
			return unix.Errno(events[0].Data) == unix.ESRCH // #nosec G115 -- EV_ERROR carries an errno in data
		case n == 1:
			return true
		}
	}
}
