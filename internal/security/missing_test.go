package security

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLookInOtherBase_NamesTheFileInTheOtherDirectory(t *testing.T) {
	t.Parallel()
	work, specDir := t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(specDir, "in.txt"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	err := fmt.Errorf("ATG4003: run.stdin.file: %w", Missing("run.stdin.file", "in.txt", WorkdirBase, filepath.Join(work, "in.txt"), fs.ErrNotExist))
	msg := LookInOtherBase(err, work, specDir).Error()
	for _, want := range []string{"resolves a relative path against the scenario workdir", "tried " + filepath.ToSlash(filepath.Join(work, "in.txt")), "A file of that name is at " + filepath.ToSlash(filepath.Join(specDir, "in.txt")), "fixture: {path: in.txt, from: in.txt}"} {
		if !strings.Contains(msg, want) {
			t.Errorf("message lacks %q:\n%s", want, msg)
		}
	}
	// Nothing in the other directory: the message stops at the path tried.
	err = Missing("http.body_file", "none.txt", WorkdirBase, filepath.Join(work, "none.txt"), fs.ErrNotExist)
	if strings.Contains(LookInOtherBase(err, work, specDir).Error(), "A file of that name") {
		t.Errorf("named a file that is not there: %s", err)
	}
	// Any other read failure is left as it was.
	other := fmt.Errorf("permission denied")
	var m *MissingFileError
	if got := Missing("x", "y", WorkdirBase, "/z", other); errors.As(got, &m) {
		t.Errorf("Missing rewrote a non-missing error: %v", got)
	}
}
