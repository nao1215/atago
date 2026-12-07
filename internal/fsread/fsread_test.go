package fsread

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/nao1215/atago/internal/security/securitytest"
)

// TestReadFile_RefusesANamedPipeWithoutBlocking pins the contract every author
// read relies on: a named pipe, reached directly or through a symlink the author
// wrote, is refused at once by kind instead of opened for a writer that never
// comes.
func TestReadFile_RefusesANamedPipeWithoutBlocking(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	pipe := filepath.Join(dir, "pipe")
	securitytest.Mkfifo(t, pipe)
	securitytest.Symlink(t, pipe, filepath.Join(dir, "link"))
	for _, name := range []string{"pipe", "link"} {
		err := securitytest.Bounded(t, 5*time.Second, "fsread.ReadFile("+name+")", func() error {
			_, err := ReadFile(filepath.Join(dir, name))
			return err
		})
		if err == nil || !strings.Contains(err.Error(), "is a named pipe, not a regular file") {
			t.Errorf("ReadFile(%s) error = %v, want a refusal naming the named pipe", name, err)
		}
	}
}

// TestReadFile_FollowsTheAuthorsSymlink keeps the other half: an author file
// may be a symlink by the author's choice, and a regular file reads in full.
func TestReadFile_FollowsTheAuthorsSymlink(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "real.txt"), []byte("content"), 0o600); err != nil {
		t.Fatal(err)
	}
	securitytest.Symlink(t, "real.txt", filepath.Join(dir, "alias.txt"))
	got, err := ReadFile(filepath.Join(dir, "alias.txt"))
	if err != nil || string(got) != "content" {
		t.Fatalf("ReadFile(alias) = %q, %v; want the target's content", got, err)
	}
}

// TestOpen_NoFollowRefusesALeafSymlink pins the walk mode: a walk found a
// regular file, and a symlink at that path is not followed out of the tree.
func TestOpen_NoFollowRefusesALeafSymlink(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	secret := filepath.Join(t.TempDir(), "secret.txt")
	if err := os.WriteFile(secret, []byte("HOST"), 0o600); err != nil {
		t.Fatal(err)
	}
	securitytest.Symlink(t, secret, filepath.Join(dir, "f.txt"))
	f, err := Open(filepath.Join(dir, "f.txt"), false)
	if err == nil {
		_ = f.Close()
		t.Fatal("Open(follow=false) opened a leaf symlink")
	}
	if !strings.Contains(err.Error(), "symlink") {
		t.Errorf("error %q should name the refused symlink", err)
	}
}

// TestReadFile_MissingIsNotExist keeps the error callers match on: a missing
// author file is os.IsNotExist, which fixture.from and similar_to turn into
// their "no such file" hints and the workdir fallback.
func TestReadFile_MissingIsNotExist(t *testing.T) {
	t.Parallel()
	if _, err := ReadFile(filepath.Join(t.TempDir(), "absent")); !os.IsNotExist(err) {
		t.Errorf("ReadFile(absent) error = %v, want os.IsNotExist", err)
	}
}
