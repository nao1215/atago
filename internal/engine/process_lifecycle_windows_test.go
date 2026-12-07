//go:build windows

package engine

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

// stillActive is the exit code GetExitCodeProcess reports for a process that
// has not exited.
const stillActive = 259

// windowsPIDAlive reports whether pid names a process that has not exited.
func windowsPIDAlive(pid int) bool {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid)) // #nosec G115 -- a pid the test's own scenario published
	if err != nil {
		return false
	}
	defer windows.CloseHandle(h)
	var code uint32
	if err := windows.GetExitCodeProcess(h, &code); err != nil {
		return false
	}
	return code == stillActive
}

// windowsPublishedPID reads the pid a scenario wrote to path and terminates
// that process in cleanup, so a failing test leaves nothing running.
func windowsPublishedPID(t *testing.T, path string) int {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("the scenario did not publish a pid: %v", err)
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(b)))
	if err != nil || pid <= 0 {
		t.Fatalf("bad pid %q in %s", b, path)
	}
	t.Cleanup(func() {
		h, err := windows.OpenProcess(windows.PROCESS_TERMINATE, false, uint32(pid)) // #nosec G115 -- see above
		if err == nil {
			_ = windows.TerminateProcess(h, 1)
			_ = windows.CloseHandle(h)
		}
	})
	return pid
}

// launcherCommand starts ping in the background through PowerShell, which
// exits at once, and writes ping's pid to path. Nothing atago started is
// still running when the step ends, so only ownership taken at launch can
// reach ping.
func launcherCommand(path string) string {
	return fmt.Sprintf(`powershell -NoProfile -NonInteractive -Command "$p = Start-Process -FilePath ping.exe -ArgumentList '-n','300','127.0.0.1' -WindowStyle Hidden -PassThru; Set-Content -Path '%s' -Value $p.Id"`, path)
}

func TestEngine_WindowsRunStepBackgroundChildDoesNotOutliveTheScenario(t *testing.T) {
	t.Parallel()
	pidFile := filepath.Join(t.TempDir(), "bg.pid")
	res := runSpec(t, fmt.Sprintf(`
version: "1"
suite:
  name: s
scenarios:
  - name: a launcher exits and leaves its child
    steps:
      - run:
          command: >-
            %s
          timeout: 60s
      - assert: {exit_code: 0}
`, launcherCommand(pidFile)))
	if res.Status != StatusPassed {
		t.Fatalf("status = %s, want passed: %+v", res.Status, res.Scenarios[0].Steps)
	}
	pid := windowsPublishedPID(t, pidFile)
	deadline := time.Now().Add(5 * time.Second)
	for windowsPIDAlive(pid) {
		if time.Now().After(deadline) {
			t.Fatalf("the launcher's child (pid %d) is still running after the scenario ended", pid)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func TestEngine_WindowsRunStepBackgroundChildStaysForLaterSteps(t *testing.T) {
	t.Parallel()
	pidFile := filepath.Join(t.TempDir(), "bg.pid")
	res := runSpec(t, fmt.Sprintf(`
version: "1"
suite:
  name: s
scenarios:
  - name: a helper started by one step is still there for the next
    steps:
      - run:
          command: >-
            %s
          timeout: 60s
      - run:
          command: >-
            powershell -NoProfile -NonInteractive -Command "if (Get-Process -Id (Get-Content '%s') -ErrorAction SilentlyContinue) { exit 0 } else { exit 1 }"
          timeout: 60s
      - assert: {exit_code: 0}
`, launcherCommand(pidFile), pidFile))
	if res.Status != StatusPassed {
		t.Fatalf("status = %s, want passed: %+v", res.Status, res.Scenarios[0].Steps)
	}
	windowsPublishedPID(t, pidFile)
}
