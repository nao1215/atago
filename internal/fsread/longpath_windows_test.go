//go:build windows

package fsread

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestLongPath_CountsTheWorkingDirectory pins the length a relative name is
// judged by: the path CreateFile resolves it to. A short relative name under
// a working directory near MAX_PATH resolves past it, and without the
// extended-length prefix CreateFile cannot open it unless the machine opted
// in to long paths. The rerun ledger is read by such a relative name.
func TestLongPath_CountsTheWorkingDirectory(t *testing.T) {
	deep := t.TempDir()
	for len(deep) < 245 {
		deep = filepath.Join(deep, "aaaaaaaaaa")
	}
	if err := os.MkdirAll(filepath.Join(deep, ".atago"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Chdir(deep)
	rel := `.atago\last-failed.json`
	if err := os.WriteFile(rel, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := longPath(rel); !strings.HasPrefix(got, `\\?\`) {
		t.Errorf("longPath(%q) = %q under a %d-character working directory, want the extended-length form", rel, got, len(deep))
	}
	got, err := ReadFile(rel)
	if err != nil {
		t.Fatalf("ReadFile(%q): %v", rel, err)
	}
	if string(got) != "{}" {
		t.Errorf("ReadFile = %q, want %q", got, "{}")
	}
}

func TestLongPath_KeepsAShortRelativePath(t *testing.T) {
	t.Chdir(t.TempDir())
	if got := longPath("a.txt"); got != "a.txt" {
		t.Errorf("longPath(%q) = %q, want it unchanged", "a.txt", got)
	}
}
