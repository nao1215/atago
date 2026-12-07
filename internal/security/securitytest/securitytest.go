// Package securitytest plants the filesystem entries a program under test can
// leave where a spec expects a regular file inside the workdir: a named pipe and
// a symlink out of the root. Every spec-driven read has to refuse both, and the
// tests of each reader build the same two hazards, so they are built here once.
package securitytest

import (
	"os"
	"os/exec"
	"runtime"
	"testing"
	"time"
)

// Mkfifo creates a named pipe at p, skipping the test where the filesystem has
// none (Windows) or the mkfifo utility is missing.
func Mkfifo(t *testing.T, p string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("no named pipes in the filesystem namespace on Windows")
	}
	bin, err := exec.LookPath("mkfifo")
	if err != nil {
		t.Skip("mkfifo not available")
	}
	if out, err := exec.CommandContext(t.Context(), bin, p).CombinedOutput(); err != nil { // #nosec G204 -- mkfifo from PATH on a test temp path
		t.Skipf("mkfifo %s: %v (%s)", p, err, out)
	}
}

// Symlink creates a symlink at link pointing to target, skipping the test on
// Windows, where creating one needs a privilege CI does not have.
func Symlink(t *testing.T, target, link string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("symlink creation is not reliably available on Windows CI")
	}
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
}

// Bounded runs fn and returns its result, failing the test when fn has not
// returned within d. A reader that opens a named pipe blocks until a writer
// appears, so without this bound the regression would hang the test binary
// instead of failing it. The blocked goroutine is left behind on failure; the
// test binary exits with it.
func Bounded[T any](t *testing.T, d time.Duration, what string, fn func() T) T {
	t.Helper()
	done := make(chan T, 1)
	go func() { done <- fn() }()
	select {
	case v := <-done:
		return v
	case <-time.After(d):
		t.Fatalf("%s did not return within %s; it must refuse a non-regular file instead of opening it", what, d)
		var zero T
		return zero
	}
}
