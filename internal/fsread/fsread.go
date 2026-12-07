// Package fsread opens files for atago without letting the open block, even
// when the path is replaced between a check and the open. Every file a spec
// names is read through it: the
// workdir-confined reads in package security, the author's own files (fixture
// sources, goldens, keys), and the walks that hash a tree. Before it, each of
// those called os.ReadFile or os.Open itself, and a named pipe left at any of
// the paths that skipped the one guarded helper hung the whole run.
//
// It sits below package security so the filesystem walkers that security's own
// tests import can use it without an import cycle.
package fsread

import (
	"fmt"
	"io"
	"os"

	"github.com/nao1215/atago/internal/fskind"
)

// Nonblock is the open flag that makes opening a named pipe return at once
// instead of waiting for a writer, so the descriptor can be checked by kind and
// refused. A read of a regular file ignores it. It is zero on Windows, whose
// named pipes live in their own namespace (\\.\pipe\) rather than in a
// directory a spec path can name.
const Nonblock = openNonblock

// RequireReadable reports an error when mode is a kind whose bytes cannot be read
// in bounded time. Opening a named pipe for reading blocks until another process
// writes to it, and a device can block or stream the host's data forever; a
// spec read has no timeout around it, so either used to hang the whole run. A
// directory is let through: reading it fails with the platform's own "is a
// directory" error, which already says what is wrong.
func RequireReadable(dest string, mode os.FileMode) error {
	if mode.IsDir() || fskind.Openable(mode) {
		return nil
	}
	return fmt.Errorf("%q is a %s, not a regular file", dest, fskind.Name(mode))
}

// ReadFile reads a file the spec author supplies rather than the program under
// test: a spec or manifest, a fixture source, a committed golden or mock body
// beside the spec, an ssh key. Those paths may lie outside the workdir and may
// be symlinks by the author's choice, so a symlink is followed; only an entry
// whose bytes cannot be read in bounded time (a named pipe, a device) is
// refused, without blocking. A file the program under test produced is read
// with security.ReadWorkdirFile instead, which also confines it.
func ReadFile(path string) ([]byte, error) {
	f, err := Open(path, true)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	return io.ReadAll(f)
}

// Open opens path for reading and returns the file once CheckOpened agrees it is
// readable. With follow false a symlink at the leaf is refused, both when it is
// there already and when one is swapped in before the open (O_NOFOLLOW): a
// walk that found a regular file must not be led out of its tree.
func Open(path string, follow bool) (*os.File, error) {
	flag := os.O_RDONLY | Nonblock
	if !follow {
		fi, err := os.Lstat(path)
		if err == nil && fi.Mode()&os.ModeSymlink != 0 {
			return nil, fmt.Errorf("refusing to read through the symlink %q", path)
		}
		flag |= openNoFollow
	}
	f, err := os.OpenFile(path, flag, 0) // #nosec G304 -- callers pass a path they resolved or the spec author declared
	if err != nil {
		return nil, err
	}
	if err := CheckOpened(f, path); err != nil {
		_ = f.Close()
		return nil, err
	}
	return f, nil
}

// CheckOpened refuses an opened file whose bytes cannot be read in bounded time.
// The open is non-blocking, so a named pipe opens at once instead of waiting for
// a writer — including one swapped in after any earlier stat — and the
// descriptor's own stat names what was really opened. Checking the descriptor
// rather than the path is what makes the refusal hold at the moment of the read.
func CheckOpened(f *os.File, dest string) error {
	got, err := f.Stat()
	if err != nil {
		return err
	}
	return RequireReadable(dest, got.Mode())
}
