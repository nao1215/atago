//go:build windows

package fsread

import (
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"
)

// Windows has neither flag; os.OpenFile there does not follow a symlink's
// target for a plain read open any differently, and its named pipes are not in
// the filesystem namespace.
const (
	openNonblock = 0
	openNoFollow = 0
)

// openReadOnly opens path for reading and lets other processes read, write,
// delete and rename it while the handle is open. os.Open shares only read and
// write, so a read that overlaps another process replacing the file (an atomic
// rename over it holds the destination with DELETE access) failed with
// ERROR_SHARING_VIOLATION, and the open handle in turn made that rename fail.
// Sharing delete removes both conflicts: the reader keeps the bytes it opened
// and the rename goes ahead. FILE_FLAG_BACKUP_SEMANTICS lets a directory open
// the way os.Open allows, so reading it fails with the platform's own error.
// The handle is not inheritable, matching os.Open's O_CLOEXEC.
func openReadOnly(path string, _ int) (*os.File, error) {
	if path == "" {
		return nil, &os.PathError{Op: "open", Path: path, Err: windows.ERROR_FILE_NOT_FOUND}
	}
	name, err := windows.UTF16PtrFromString(longPath(path))
	if err != nil {
		return nil, &os.PathError{Op: "open", Path: path, Err: err}
	}
	h, err := windows.CreateFile(name, windows.GENERIC_READ,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
		nil, windows.OPEN_EXISTING,
		windows.FILE_ATTRIBUTE_NORMAL|windows.FILE_FLAG_BACKUP_SEMANTICS, 0)
	if err != nil {
		return nil, &os.PathError{Op: "open", Path: path, Err: err}
	}
	return os.NewFile(uintptr(h), path), nil
}

// longPath adds the \\?\ prefix os.Open would add to a path past the legacy
// MAX_PATH limit, since CreateFile is called here without os's own rewriting.
// The limit applies to the path CreateFile resolves, so a relative name is
// measured with the working directory in front of it: a short name under a
// deep working directory is past the limit too.
func longPath(path string) string {
	const legacyMax = 248 // CreateDirectory's limit, the one os also uses
	if strings.HasPrefix(path, `\\?\`) || strings.HasPrefix(path, `\\.\`) {
		return path
	}
	if len(path) < legacyMax && filepath.IsAbs(path) {
		return path
	}
	abs, err := filepath.Abs(path)
	if err != nil || len(abs) < legacyMax {
		return path
	}
	if strings.HasPrefix(abs, `\\`) {
		return `\\?\UNC\` + abs[2:]
	}
	return `\\?\` + abs
}
