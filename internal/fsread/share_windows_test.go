//go:build windows

package fsread

import (
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/windows"
)

// TestReadFile_WhileTheFileIsBeingReplaced pins the share mode a read needs on
// Windows. Renaming a file over another holds the destination open with DELETE
// access; a reader that does not share delete got ERROR_SHARING_VIOLATION for
// as long as that lasted, which is how concurrent rerun-ledger saves failed a
// read. The held handle stands in for the rename in progress.
func TestReadFile_WhileTheFileIsBeingReplaced(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "ledger.json")
	if err := os.WriteFile(path, []byte("content"), 0o600); err != nil {
		t.Fatal(err)
	}
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		t.Fatal(err)
	}
	h, err := windows.CreateFile(name, windows.DELETE,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
		nil, windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = windows.CloseHandle(h) }()
	got, err := ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile while another handle holds DELETE access: %v", err)
	}
	if string(got) != "content" {
		t.Errorf("ReadFile = %q, want %q", got, "content")
	}
}

// TestOpen_LetsTheFileBeRemovedWhileOpen is the other side: a handle fsread
// holds must not stop another process from deleting or replacing the file.
func TestOpen_LetsTheFileBeRemovedWhileOpen(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "ledger.json")
	if err := os.WriteFile(path, []byte("content"), 0o600); err != nil {
		t.Fatal(err)
	}
	f, err := Open(path, true)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	if err := os.Remove(path); err != nil {
		t.Fatalf("os.Remove while fsread holds the file open: %v", err)
	}
}

// TestOpen_LongPath keeps a path past MAX_PATH readable, as os.Open allows.
func TestOpen_LongPath(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	for len(dir) < 300 {
		dir = filepath.Join(dir, "a-fairly-long-directory-name-to-pass-max-path")
	}
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "f.txt")
	if err := os.WriteFile(path, []byte("content"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "content" {
		t.Errorf("ReadFile = %q, want %q", got, "content")
	}
}

// TestOpen_MissingFileIsNotExist keeps os.IsNotExist working for callers such
// as the rerun ledger, which treat a missing file as an empty state.
func TestOpen_MissingFileIsNotExist(t *testing.T) {
	t.Parallel()
	_, err := ReadFile(filepath.Join(t.TempDir(), "missing"))
	if !os.IsNotExist(err) {
		t.Errorf("ReadFile(missing) error = %v, want not-exist", err)
	}
}
