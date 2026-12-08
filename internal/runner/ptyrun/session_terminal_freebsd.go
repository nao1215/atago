//go:build freebsd

package ptyrun

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/unix"
)

// On FreeBSD atago never opens the slave of the terminal a pty step or
// `record --pty` runs its program in. The program opens it itself, through a
// trampoline: atago starts its own executable, which opens the slave, makes it
// the controlling terminal of the session it leads, and execs the program in
// its place.
//
// Any slave handle open elsewhere loses the program's output. When a session
// leader exits while its controlling terminal is still open somewhere else,
// the kernel revokes the terminal (killjobc's VOP_REVOKE), and a revoking close
// flushes the output queue before the master has read it (ttydev_close with
// FREVOKE). A program that printed and exited at once came back with an empty
// transcript. atago's own handle, which macOS needs (see
// session_terminal_other.go), was one such elsewhere; closing it right after
// the program started still lost the race to a program that exits at once.
// And while atago holds a handle, every process another goroutine forks
// inherits a copy until its exec closes it, so even a handle closed before the
// program runs could be the one the revoke sees. With no handle in atago,
// there is nothing to inherit: the program's own descriptors are the last
// ones, its exit is the terminal's last close, and a last close waits for the
// reader to drain the output (tty_drain).
//
// The master needs no slave to wait on: until a slave is opened, a read of the
// master neither returns data nor reports the end, it waits (ptsdev_read).

// Environment of the trampoline. A process started with trampolineSlaveEnv set
// is the trampoline; init runs it before anything else of atago's.
const (
	trampolineSlaveEnv = "ATAGO_INTERNAL_PTY_SLAVE"
	trampolinePathEnv  = "ATAGO_INTERNAL_PTY_PATH"
	trampolineErrFDEnv = "ATAGO_INTERNAL_PTY_ERRFD"
)

func init() { //nolint:gochecknoinits // the trampoline has to take over before atago does anything else
	if slave, ok := os.LookupEnv(trampolineSlaveEnv); ok {
		runTrampoline(slave)
	}
}

// OpenSessionTerminal opens the terminal a pty step or `record --pty` runs its
// program in, sized rows×cols. On FreeBSD only the master is opened, and tty
// is nil: StartChild has the program open the slave itself (see the comment at
// the top of this file). A nil *os.File is safe to close, and StartChild
// replaces cmd's standard streams, so callers handle tty as elsewhere. The master is non-blocking and owned by the runtime
// poller, so closing it ends a read in flight, which a master whose slave was
// never opened would otherwise wait in forever.
func OpenSessionTerminal(rows, cols uint16) (master, tty *os.File, err error) {
	r0, _, errno := unix.Syscall(unix.SYS_POSIX_OPENPT, uintptr(unix.O_RDWR|unix.O_NOCTTY|unix.O_CLOEXEC), 0, 0)
	if errno != 0 {
		return nil, nil, fmt.Errorf("posix_openpt: %w", errno)
	}
	fd := int(r0) // #nosec G115 -- a descriptor the kernel returned
	if err := unix.SetNonblock(fd, true); err != nil {
		_ = unix.Close(fd)
		return nil, nil, err
	}
	name, err := slaveName(fd)
	if err != nil {
		_ = unix.Close(fd)
		return nil, nil, err
	}
	master = os.NewFile(uintptr(fd), name) // #nosec G115 -- a descriptor the kernel returned
	if err := setTerminalSize(master, rows, cols); err != nil {
		_ = master.Close()
		return nil, nil, err
	}
	return master, nil, nil
}

// fiodgnameArg is FreeBSD's struct fiodgname_arg (<sys/filio.h>).
type fiodgnameArg struct {
	len int32
	buf unsafe.Pointer
}

// slaveName returns the path of the slave of the pty master fd, the name
// FIODGNAME reports under /dev ("pts/3").
func slaveName(fd int) (string, error) {
	// _IOW('f', 120, struct fiodgname_arg)
	const iocIn = 0x80000000
	fiodgname := iocIn | (unsafe.Sizeof(fiodgnameArg{})&0x1fff)<<16 | 'f'<<8 | 120
	const bufLen = 64
	buf := make([]byte, bufLen)
	// #nosec G103 -- FIODGNAME writes the name into buf
	arg := fiodgnameArg{len: bufLen, buf: unsafe.Pointer(&buf[0])}
	// #nosec G103 G115 -- fd is the master just opened; arg lives until the call returns
	_, _, errno := unix.Syscall(unix.SYS_IOCTL, uintptr(fd), fiodgname, uintptr(unsafe.Pointer(&arg)))
	runtime.KeepAlive(buf)
	if errno != 0 {
		return "", fmt.Errorf("FIODGNAME: %w", errno)
	}
	name, _, ok := strings.Cut(string(buf), "\x00")
	if !ok || name == "" {
		return "", errors.New("FIODGNAME: no terminal name")
	}
	return "/dev/" + name, nil
}

// StartChild starts cmd in the terminal behind master, which came from
// OpenSessionTerminal. cmd is started through the trampoline: atago's own
// executable, which opens the slave, takes it as its standard streams and as
// the controlling terminal of the session cmd.SysProcAttr.Setsid created, and
// execs cmd.Path with cmd.Args in its place. cmd's standard streams and Setctty
// are replaced to that end.
//
// It returns once the program has been executed, like cmd.Start, and with the
// error cmd.Start would have returned when the trampoline could not open the
// terminal or execute the program: the trampoline reports either through a
// close-on-exec pipe, which its exec closes without a word.
func StartChild(cmd *exec.Cmd, master *os.File) error {
	if cmd.Err != nil {
		return cmd.Err
	}
	self, err := os.Executable()
	if err != nil {
		return fmt.Errorf("pty: locate atago's executable: %w", err)
	}
	errRead, errWrite, err := os.Pipe()
	if err != nil {
		return err
	}
	defer func() { _ = errRead.Close() }()

	path := cmd.Path
	cmd.Path = self
	cmd.Env = append(cmd.Environ(),
		trampolineSlaveEnv+"="+master.Name(),
		trampolinePathEnv+"="+path,
		trampolineErrFDEnv+"="+strconv.Itoa(3+len(cmd.ExtraFiles)),
	)
	cmd.ExtraFiles = append(cmd.ExtraFiles, errWrite)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = nil, nil, nil
	attr := syscall.SysProcAttr{}
	if cmd.SysProcAttr != nil {
		attr = *cmd.SysProcAttr
	}
	attr.Setctty = false
	cmd.SysProcAttr = &attr

	startErr := cmd.Start()
	_ = errWrite.Close()
	cmd.Path = path
	if startErr != nil {
		return startErr
	}
	report, _ := io.ReadAll(errRead)
	if len(report) == 0 {
		return nil
	}
	// The trampoline has exited; reap it, as a failed cmd.Start leaves no
	// process behind.
	_ = cmd.Wait()
	op, code, _ := strings.Cut(string(report), ":")
	n, err := strconv.Atoi(code)
	if err != nil {
		return fmt.Errorf("pty: start %s: %s", path, report)
	}
	return &os.PathError{Op: op, Path: path, Err: syscall.Errno(n)} // #nosec G115 -- an errno the trampoline got from the kernel
}

// runTrampoline is the trampoline's whole life (see StartChild). It never
// returns: it either becomes the program or exits 127 after reporting why it
// could not, as "<op>:<errno>" on the descriptor trampolineErrFDEnv names.
func runTrampoline(slave string) {
	errFD, err := strconv.Atoi(os.Getenv(trampolineErrFDEnv))
	if err != nil || errFD < 3 {
		os.Exit(127)
	}
	// The pipe came in as an extra file, which is not close-on-exec; it has to
	// be, so the program's exec is what tells atago it started.
	unix.CloseOnExec(errFD)
	fail := func(op string, err error) {
		var errno syscall.Errno
		if !errors.As(err, &errno) {
			errno = syscall.EIO
		}
		_, _ = unix.Write(errFD, []byte(op+":"+strconv.Itoa(int(errno))))
		os.Exit(127)
	}

	fd, err := unix.Open(slave, unix.O_RDWR, 0)
	if err != nil {
		fail("open", err)
	}
	if err := unix.IoctlSetInt(fd, unix.TIOCSCTTY, 0); err != nil {
		fail("ioctl", err)
	}
	for target := range 3 {
		if fd == target {
			continue
		}
		if err := unix.Dup2(fd, target); err != nil {
			fail("dup2", err)
		}
	}
	if fd > 2 {
		_ = unix.Close(fd)
	}

	path := os.Getenv(trampolinePathEnv)
	env := make([]string, 0, len(os.Environ()))
	for _, kv := range os.Environ() {
		if strings.HasPrefix(kv, trampolineSlaveEnv+"=") ||
			strings.HasPrefix(kv, trampolinePathEnv+"=") ||
			strings.HasPrefix(kv, trampolineErrFDEnv+"=") {
			continue
		}
		env = append(env, kv)
	}
	fail("fork/exec", unix.Exec(path, os.Args, env))
}
