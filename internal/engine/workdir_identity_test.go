package engine

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestEngine_ReplacedWorkdirStaysConfined is the regression for a program that
// replaces the scenario workdir itself. Every confined read and write opened
// the root again by its pathname, so after `mv <workdir> <workdir>.moved; ln -s
// <outside> <workdir>` the pathname named a host directory and the next
// fixture wrote into it while the next file assertion read from it. Nothing
// had to be timed: the swap stayed in place for the rest of the scenario.
//
// The teardown puts the original directory back so the workdir cleanup removes
// it instead of leaving it in the temp directory.
func TestEngine_ReplacedWorkdirStaysConfined(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("replacing a directory with a symlink needs POSIX mv and ln -s")
	}
	t.Parallel()
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "secret.txt"), []byte("HOST-SECRET"), 0o600); err != nil {
		t.Fatal(err)
	}
	res := runSpec(t, fmt.Sprintf(`
version: "1"
suite:
  name: workdir identity
scenarios:
  - name: the workdir is swapped for a link to a host directory
    steps:
      - run:
          shell: true
          command: 'mv "${workdir}" "${workdir}.moved" && ln -s %q "${workdir}"'
      - fixture:
          path: planted.txt
          content: written outside
      - assert:
          file:
            path: secret.txt
            contains: HOST-SECRET
    teardown:
      - run:
          shell: true
          command: 'unlink "${workdir}" && mv "${workdir}.moved" "${workdir}"'
`, outside))
	if _, err := os.Lstat(filepath.Join(outside, "planted.txt")); err == nil {
		t.Error("the fixture was written into the host directory the replaced workdir pointed at")
	}
	if res.Status == StatusPassed {
		t.Fatalf("status = passed; the file assertion read %q from the host directory", "secret.txt")
	}
	var msgs []string
	for _, st := range res.Scenarios[0].Steps {
		msgs = append(msgs, st.ErrMsg)
	}
	if joined := strings.Join(msgs, "\n"); !strings.Contains(joined, "no longer names the directory atago created") {
		t.Errorf("step errors %q should say the scenario workdir was replaced", joined)
	}
}
