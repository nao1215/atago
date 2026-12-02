package cmd

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/nao1215/atago/internal/spec"
)

// writeStub puts an executable named name in dir that prints out.
func writeStub(t *testing.T, dir, name, out string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		body := "@echo off\r\necho " + out + "\r\n"
		if err := os.WriteFile(filepath.Join(dir, name+".cmd"), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		return
	}
	body := "#!/bin/sh\necho " + out + "\n"
	if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o700); err != nil { // #nosec G306 -- the stub has to be executable
		t.Fatal(err)
	}
}

// TestRun_ArgvCommandUsesTheStepPATH is a regression: a bare program name in an
// argv-form run step was resolved on atago's own PATH, so a stub directory put
// in front of PATH through the step's env was used by shell: true steps and
// silently ignored by the same command without a shell.
//
// Not parallel: it writes an executable and then runs it. A parallel test that
// forks in between inherits the still-open write descriptor, and exec of the
// stub then fails with ETXTBSY ("text file busy").
func TestRun_ArgvCommandUsesTheStepPATH(t *testing.T) { //nolint:paralleltest // see above
	bin := t.TempDir()
	writeStub(t, bin, "atago-envpath-stub", "from-the-step-path")
	path := bin + string(os.PathListSeparator) + os.Getenv("PATH")
	res, err := New().Run(context.Background(), &spec.Run{
		Command: "atago-envpath-stub",
		Env:     map[string]string{"PATH": path},
	}, t.TempDir())
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if got := strings.TrimSpace(string(res.Stdout)); got != "from-the-step-path" {
		t.Errorf("stdout = %q, want the stub on the step PATH to run", got)
	}
}

// TestUseEnvPath_KeepsTheHostLookupWithoutAHit: a step PATH that does not hold
// the program leaves the lookup exec.Command already made, so setting PATH for
// another reason does not change which program runs.
func TestUseEnvPath_KeepsTheHostLookupWithoutAHit(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("uses a POSIX program name")
	}
	res, err := New().Run(context.Background(), &spec.Run{
		Command: "echo kept",
		Env:     map[string]string{"PATH": t.TempDir() + string(os.PathListSeparator) + os.Getenv("PATH")},
	}, t.TempDir())
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if got := strings.TrimSpace(string(res.Stdout)); got != "kept" {
		t.Errorf("stdout = %q, want kept", got)
	}
}

// TestFindIn covers the lookup rules: relative entries are skipped, a
// non-executable file is not a hit on POSIX, and the first directory wins.
func TestFindIn(t *testing.T) {
	t.Parallel()
	first, second := t.TempDir(), t.TempDir()
	writeStub(t, second, "tool", "second")
	writeStub(t, first, "tool", "first")
	sep := string(os.PathListSeparator)
	got := findIn("tool", "relative"+sep+first+sep+second, "")
	if !strings.HasPrefix(got, filepath.Join(first, "tool")) {
		t.Errorf("findIn = %q, want the stub in the first directory", got)
	}
	if runtime.GOOS != "windows" {
		plain := t.TempDir()
		if err := os.WriteFile(filepath.Join(plain, "data"), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
		if got := findIn("data", plain, ""); got != "" {
			t.Errorf("findIn returned a non-executable file: %q", got)
		}
	}
	if got := findIn("tool", "relative", ""); got != "" {
		t.Errorf("findIn used a relative PATH entry: %q", got)
	}
}

// TestUseEnvPath_LeavesGoLookupAlone: a child PATH equal to atago's own, or a
// lookup Go refused because it resolved to the current directory, is not
// second-guessed.
func TestUseEnvPath_LeavesGoLookupAlone(t *testing.T) { //nolint:paralleltest // writes and execs a stub
	bin := t.TempDir()
	writeStub(t, bin, "atago-envpath-stub", "x")

	c := exec.CommandContext(context.Background(), "atago-envpath-stub")
	c.Env = []string{"PATH=" + os.Getenv("PATH")}
	before, beforeErr := c.Path, c.Err
	UseEnvPath(c)
	if c.Path != before || c.Err != beforeErr { //nolint:errorlint // identity is the point
		t.Errorf("an unchanged PATH changed the lookup: %q %v", c.Path, c.Err)
	}

	c = exec.CommandContext(context.Background(), "atago-envpath-stub")
	c.Err = exec.ErrDot
	c.Env = []string{"PATH=" + bin}
	UseEnvPath(c)
	if !errors.Is(c.Err, exec.ErrDot) {
		t.Errorf("an ErrDot lookup was replaced: %q %v", c.Path, c.Err)
	}
}

// TestCandidates_Windows follows Go's PATHEXT rules: a dotted name is tried
// as is and then with each extension, and an extension without its dot gets
// one.
func TestCandidates_Windows(t *testing.T) {
	t.Parallel()
	if runtime.GOOS != "windows" {
		t.Skip("PATHEXT applies only on Windows")
	}
	got := candidates("my.tool", ".EXE;CMD")
	want := []string{"my.tool", "my.tool.exe", "my.tool.cmd"}
	if !slices.Equal(got, want) {
		t.Errorf("candidates = %v, want %v", got, want)
	}
}
