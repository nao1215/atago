//go:build !windows

package engine

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/nao1215/atago/internal/loader"
)

// These tests pin what a scenario leaves behind and how a stopped service's
// exit status is judged. Each one publishes the pid of a process the scenario
// starts into a directory outside the workdir (the workdir is gone once the
// scenario ends), so the test can check the process after atago is done with
// it, and kill it in cleanup if it is not.

// lifecyclePIDAlive reports whether pid has not exited yet. A zombie has
// exited: signal 0 still reaches it until its parent collects the status.
func lifecyclePIDAlive(pid int) bool {
	if err := syscall.Kill(pid, 0); errors.Is(err, syscall.ESRCH) {
		return false
	}
	if b, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid)); err == nil {
		if i := bytes.LastIndexByte(b, ')'); i >= 0 && i+2 < len(b) && b[i+2] == 'Z' {
			return false
		}
	}
	return true
}

// publishedPID reads the pid a scenario wrote to path, and kills that process
// in cleanup so a failing test does not leave it running.
func publishedPID(t *testing.T, path string) int {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("the scenario did not publish a pid: %v", err)
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(b)))
	if err != nil || pid <= 0 {
		t.Fatalf("bad pid %q in %s", b, path)
	}
	t.Cleanup(func() { _ = syscall.Kill(pid, syscall.SIGKILL) })
	return pid
}

// assertGone fails the test when pid is still running shortly after the
// scenario returned. The grace covers the reparenting and reaping of an orphan,
// which happens outside atago.
func assertGone(t *testing.T, pid int, what string) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for lifecyclePIDAlive(pid) {
		if time.Now().After(deadline) {
			t.Fatalf("%s (pid %d) is still running after the scenario ended", what, pid)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// failureText joins every check and error message of a scenario, for
// substring assertions on what the report will say.
func failureText(sc *ScenarioResult) string {
	var b strings.Builder
	for _, steps := range [][]StepResult{sc.Steps, sc.Teardown} {
		for _, st := range steps {
			if st.ErrMsg != "" {
				b.WriteString(st.ErrMsg + "\n")
			}
			for _, ck := range st.Checks {
				if ck != nil && !ck.OK {
					fmt.Fprintf(&b, "%s | %s | %s | %s\n", ck.Desc, ck.Expected, ck.Actual, ck.Hint)
				}
			}
		}
	}
	return b.String()
}

func TestEngine_RunStepBackgroundChildDoesNotOutliveTheScenario(t *testing.T) {
	t.Parallel()
	out := t.TempDir()
	pidFile := filepath.Join(out, "bg.pid")
	res := runSpec(t, fmt.Sprintf(`
version: "1"
suite:
  name: s
scenarios:
  - name: a run step leaves a background child
    steps:
      - run:
          shell: true
          command: %s
      - assert:
          exit_code: 0
`, shellCommand("sleep 300 >/dev/null 2>&1 & echo $! > %s", pidFile)))
	if res.Status != StatusPassed {
		t.Fatalf("status = %s, want passed: %s", res.Status, failureText(&res.Scenarios[0]))
	}
	assertGone(t, publishedPID(t, pidFile), "the run step's background child")
}

func TestEngine_RunStepBackgroundChildStaysForLaterSteps(t *testing.T) {
	t.Parallel()
	// A step that starts a helper in the background for the steps after it is a
	// pattern specs rely on, so the group is stopped when the scenario ends, not
	// when the step that started it does.
	res := runSpec(t, `
version: "1"
suite:
  name: s
scenarios:
  - name: a helper started by one step serves the next
    steps:
      - run:
          shell: true
          command: "(sleep 0.3; echo later > helper.txt) >/dev/null 2>&1 &"
      - run:
          shell: true
          command: "for i in $(seq 1 100); do [ -s helper.txt ] && break; sleep 0.05; done; cat helper.txt"
      - assert:
          stdout: {contains: later}
`)
	if res.Status != StatusPassed {
		t.Fatalf("status = %s, want passed: %s", res.Status, failureText(&res.Scenarios[0]))
	}
}

func TestEngine_ServiceLauncherChildDoesNotOutliveTheScenario(t *testing.T) {
	t.Parallel()
	out := t.TempDir()
	pidFile := filepath.Join(out, "leak.pid")
	res := runSpec(t, fmt.Sprintf(`
version: "1"
suite:
  name: s
scenarios:
  - name: launcher exits and leaves its child
    services:
      - name: launcher
        shell: true
        command: %s
    steps:
      - run: {shell: true, command: %s}
`, shellCommand("sleep 300 >/dev/null 2>&1 & echo $! > %s", pidFile),
		shellCommand("for i in $(seq 1 100); do [ -s %s ] && break; sleep 0.05; done", pidFile)))
	if res.Status != StatusPassed {
		t.Fatalf("status = %s, want passed: %s", res.Status, failureText(&res.Scenarios[0]))
	}
	assertGone(t, publishedPID(t, pidFile), "the launcher's child")
}

func TestEngine_SignalWaitWaitsForTheWholeGroup(t *testing.T) {
	t.Parallel()
	out := t.TempDir()
	pidFile := filepath.Join(out, "worker.pid")
	res := runSpec(t, fmt.Sprintf(`
version: "1"
suite:
  name: s
scenarios:
  - name: the leader dies on TERM but the worker ignores it
    services:
      - name: server
        shell: true
        command: %s
        ready: {log: booted}
    steps:
      - signal: {service: server, signal: TERM, wait: {timeout: 500ms}}
`, shellCommand(`sh -c 'trap "" TERM; echo $$ > "$1"; while :; do sleep 0.1; done' sh %s >/dev/null 2>&1 & `+
		`while [ ! -s %s ]; do sleep 0.01; done; echo booted; wait`, pidFile, pidFile)))
	sc := &res.Scenarios[0]
	if res.Status != StatusError {
		t.Fatalf("status = %s, want error (the worker never exited): %s", res.Status, failureText(sc))
	}
	if msg := failureText(sc); !strings.Contains(msg, `service "server" did not exit within 500ms after SIGTERM`) {
		t.Errorf("message = %q, want the did-not-exit message", msg)
	}
	assertGone(t, publishedPID(t, pidFile), "the TERM-ignoring worker")
	if msg := failureText(sc); !strings.Contains(msg, "SIGKILL") {
		t.Errorf("teardown did not report the SIGKILL it had to send: %q", msg)
	}
}

func TestEngine_SignalWaitJudgesTheExitStatus(t *testing.T) {
	t.Parallel()
	const server = `"trap 'echo graceful shutdown complete > server.log; exit 3' TERM; echo booted; while true; do sleep 0.1; done"`
	tests := []struct {
		name     string
		wait     string
		want     Status
		contains string
	}{
		{name: "an undeclared non-zero exit fails", wait: "{timeout: 5s}", want: StatusFailed, contains: "exit code 3"},
		{name: "a declared exit code passes", wait: "{timeout: 5s, exit_code: 3}", want: StatusPassed},
		{name: "a declared set passes", wait: "{timeout: 5s, exit_code: {in: [0, 3]}}", want: StatusPassed},
		{name: "a declared code that differs fails", wait: "{timeout: 5s, exit_code: 0}", want: StatusFailed, contains: "exit code 3"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			res := runSpec(t, `
version: "1"
suite:
  name: s
scenarios:
  - name: graceful shutdown
    services:
      - name: server
        shell: true
        command: `+server+`
        ready: {log: booted}
    steps:
      - signal: {service: server, signal: TERM, wait: `+tt.wait+`}
      - assert: {file: {path: server.log, contains: "graceful shutdown complete"}}
`)
			sc := &res.Scenarios[0]
			if res.Status != tt.want {
				t.Fatalf("status = %s, want %s: %s", res.Status, tt.want, failureText(sc))
			}
			if tt.contains != "" && !strings.Contains(failureText(sc), tt.contains) {
				t.Errorf("failure = %q, want it to mention %q", failureText(sc), tt.contains)
			}
		})
	}
}

func TestEngine_SignalWaitAcceptsDeathByTheSignalSent(t *testing.T) {
	t.Parallel()
	res := runSpec(t, `
version: "1"
suite:
  name: s
scenarios:
  - name: no handler, so TERM ends it
    services:
      - name: server
        shell: true
        command: "echo booted; while true; do sleep 0.1; done"
        ready: {log: booted}
    steps:
      - signal: {service: server, signal: TERM, wait: {timeout: 5s}}
`)
	if res.Status != StatusPassed {
		t.Fatalf("status = %s, want passed: %s", res.Status, failureText(&res.Scenarios[0]))
	}
}

// TestEngine_ServiceCrashMidScenarioFails crashes the service while the step
// runs, and the step does not end before the crash was reaped. The service
// used to crash on a 0.2s timer while the step slept 1s; on a loaded runner
// the crash could land after the step had ended, and this test is about the
// check under a step (TestEngine_ServiceCrashAfterLastStepFails covers the
// one after the last step). Here the step starts the crash and then waits
// until the service's pid is gone: `kill -0` succeeds on a zombie, so the pid
// disappears only once atago's Wait reaped it, and the grace after that
// covers the goroutine that publishes the exit.
func TestEngine_ServiceCrashMidScenarioFails(t *testing.T) {
	t.Parallel()
	res := runSpec(t, `
version: "1"
suite:
  name: s
scenarios:
  - name: the service crashes while a step runs
    services:
      - name: server
        shell: true
        command: "echo $$ > server.pid; echo booted; while [ ! -e crash ]; do sleep 0.02; done; kill -SEGV $$"
        ready: {log: booted}
    steps:
      - run:
          shell: true
          command: "touch crash; while kill -0 $(cat server.pid) 2>/dev/null; do sleep 0.02; done; sleep 0.2"
`)
	sc := &res.Scenarios[0]
	if res.Status != StatusFailed {
		t.Fatalf("status = %s, want failed: %s", res.Status, failureText(sc))
	}
	if msg := failureText(sc); !strings.Contains(msg, `service "server"`) || !strings.Contains(msg, "SIGSEGV") {
		t.Errorf("failure = %q, want it to name the service and SIGSEGV", msg)
	}
}

func TestEngine_ServiceThatFinishesCleanlyMidScenarioPasses(t *testing.T) {
	t.Parallel()
	res := runSpec(t, `
version: "1"
suite:
  name: s
scenarios:
  - name: a one-shot service exits 0
    services:
      - name: oneshot
        shell: true
        command: "echo booted"
        ready: {log: booted}
    steps:
      - run: {command: sleep 0.3}
`)
	if res.Status != StatusPassed {
		t.Fatalf("status = %s, want passed: %s", res.Status, failureText(&res.Scenarios[0]))
	}
}

func TestEngine_PTYExecChildDoesNotOutliveTheScenario(t *testing.T) {
	t.Parallel()
	out := t.TempDir()
	pidFile := filepath.Join(out, "exec.pid")
	// The exec helper times out while its shell waits on a child: before exec
	// got its own process group, the timeout killed the shell and orphaned the
	// child.
	res := runSpec(t, fmt.Sprintf(`
version: "1"
suite:
  name: s
scenarios:
  - name: a timed-out exec helper
    steps:
      - pty:
          command: cat
          timeout: 20s
          session:
            - exec: {shell: true, command: %s, timeout: 300ms}
`, shellCommand("sleep 300 & echo $! > %s; wait", pidFile)))
	if res.Status != StatusError {
		t.Fatalf("status = %s, want error (the exec helper timed out): %s", res.Status, failureText(&res.Scenarios[0]))
	}
	assertGone(t, publishedPID(t, pidFile), "the exec helper's child")
}

// groupGone reports whether no process group with id pgid exists any more.
func groupGone(pgid int) bool {
	return errors.Is(syscall.Kill(-pgid, 0), syscall.ESRCH)
}

func TestEngine_AdoptedGroupKeepsItsIDUntilTheScenarioEnds(t *testing.T) {
	t.Parallel()
	// A process group id is a number. Once the last member of an adopted group
	// exits, nothing holds that number, the kernel can hand it to an unrelated
	// group, and teardown would signal that group. The second step checks that
	// the id still names a group after the helper is gone.
	out := t.TempDir()
	pgidFile := filepath.Join(out, "pgid")
	res := runSpec(t, fmt.Sprintf(`
version: "1"
suite:
  name: s
scenarios:
  - name: a helper exits before the scenario does
    steps:
      - run: {shell: true, command: %s}
      - run: {shell: true, command: %s}
      - assert: {exit_code: 0}
`, shellCommand("sleep 0.5 >/dev/null 2>&1 & echo $$ > %s", pgidFile),
		shellCommand("sleep 1.2; kill -s 0 -- -$(cat %s)", pgidFile)))
	if res.Status != StatusPassed {
		t.Fatalf("status = %s, want passed (the group id was released while the scenario held it): %s", res.Status, failureText(&res.Scenarios[0]))
	}
	pgid := publishedPID(t, pgidFile)
	deadline := time.Now().Add(2 * time.Second)
	for !groupGone(pgid) {
		if time.Now().After(deadline) {
			t.Fatalf("group %d still exists after the scenario ended", pgid)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestEngine_SignalWaitRequiresARealDeathByTheSignalSent(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		command  string
		steps    string
		contains string
	}{
		{
			// 143 is what a death by SIGTERM is reported as, but this service
			// handled TERM and chose the number itself.
			name:     "exit 143 from a TERM handler",
			command:  `"trap 'exit 143' TERM; echo booted; while :; do sleep 0.1; done"`,
			steps:    `      - signal: {service: server, signal: TERM, wait: {timeout: 5s}}`,
			contains: "ended with exit code 143 instead of a clean exit",
		},
		{
			// An earlier signal step sent TERM, which the service handled and
			// survived. The wait after INT must not accept a death by that TERM.
			// On INT the service execs a fresh shell that sends itself TERM: a
			// shell signaling itself from inside a trap does not reliably die
			// on macOS's bash 3.2. The run step between the signals waits for
			// the TERM handler, so INT never lands in the middle of it.
			name:    "death by an earlier signal",
			command: `'trap ''exec sh -c "kill -s TERM \$\$; sleep 1"'' INT; trap '': > term.seen'' TERM; echo booted; while :; do sleep 0.1; done'`,
			steps: `      - signal: {service: server, signal: TERM}
      - run: {shell: true, command: "while [ ! -e term.seen ]; do sleep 0.01; done", timeout: 5s}
      - signal: {service: server, signal: INT, wait: {timeout: 5s}}`,
			contains: "ended with killed by SIGTERM (exit code 143) instead of a clean exit or a death by SIGINT",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			res := runSpec(t, `
version: "1"
suite:
  name: s
scenarios:
  - name: shutdown
    services:
      - name: server
        shell: true
        command: `+tt.command+`
        ready: {log: booted}
    steps:
`+tt.steps+`
`)
			sc := &res.Scenarios[0]
			if res.Status != StatusFailed {
				t.Fatalf("status = %s, want failed: %s", res.Status, failureText(sc))
			}
			if msg := failureText(sc); !strings.Contains(msg, tt.contains) {
				t.Errorf("failure = %q, want it to contain %q", msg, tt.contains)
			}
		})
	}
}

func TestEngine_SuiteServiceCrashFailsTheRun(t *testing.T) {
	t.Parallel()
	for _, parallel := range []int{1, 4} {
		t.Run(fmt.Sprintf("parallel %d", parallel), func(t *testing.T) {
			t.Parallel()
			s, err := loader.LoadBytes("t.atago.yaml", []byte(`
version: "1"
suite:
  name: s
  setup:
    - service:
        name: api
        shell: true
        command: "echo booted; sleep 0.3; exit 1"
        ready: {log: booted}
scenarios:
  - name: one
    steps:
      - run: {command: sleep 1}
  - name: two
    steps:
      - run: {command: sleep 1}
  - name: three
    steps:
      - run: {command: sleep 1}
`))
			if err != nil {
				t.Fatalf("load: %v", err)
			}
			e := New()
			e.Parallel = parallel
			res := e.Run(context.Background(), s, "t.atago.yaml")
			if res.Status != StatusFailed {
				t.Fatalf("status = %s, want failed (the suite service crashed)", res.Status)
			}
			reports := 0
			for i := range res.Scenarios {
				msg := failureText(&res.Scenarios[i])
				if strings.Contains(msg, `service "api"`) {
					reports++
					if !strings.Contains(msg, "exit code 1") {
						t.Errorf("failure = %q, want the exit code", msg)
					}
				}
			}
			if reports != 1 {
				t.Errorf("the crash is reported %d times, want once", reports)
			}
		})
	}
}

func TestEngine_ProbeBackgroundChildDoesNotOutliveTheRun(t *testing.T) {
	t.Parallel()
	for _, key := range []string{"only", "skip"} {
		t.Run(key, func(t *testing.T) {
			t.Parallel()
			pidFile := filepath.Join(t.TempDir(), "probe.pid")
			runSpec(t, fmt.Sprintf(`
version: "1"
suite:
  name: s
scenarios:
  - name: probed
    %s: {command: %s}
    steps:
      - run: {command: "true"}
`, key, shellCommand("sleep 300 >/dev/null 2>&1 & echo $! > %s", pidFile)))
			assertGone(t, publishedPID(t, pidFile), "the "+key+" probe's background child")
		})
	}
}

func TestEngine_ServiceLeaderExitIsJudgedWhileAChildHoldsItsOutput(t *testing.T) {
	t.Parallel()
	// The background sleep inherits the service's output pipe, so the output
	// is not drained until teardown stops the group. The leader's exit 3 is
	// over long before that, and the step that ran meanwhile has to see it.
	res := runSpec(t, `
version: "1"
suite:
  name: s
scenarios:
  - name: the leader fails while its child keeps the output open
    services:
      - name: server
        shell: true
        command: "sleep 300 & echo booted; sleep 0.1; exit 3"
        ready: {log: booted}
    steps:
      - run: {command: sleep 1}
`)
	sc := &res.Scenarios[0]
	if res.Status != StatusFailed {
		t.Fatalf("status = %s, want failed (the leader exited 3): %s", res.Status, failureText(sc))
	}
	if msg := failureText(sc); !strings.Contains(msg, `service "server"`) || !strings.Contains(msg, "exit code 3") {
		t.Errorf("failure = %q, want it to name the service and exit code 3", msg)
	}
}

func TestEngine_SignalToLeftoverWorkersDoesNotExplainTheLeadersEarlierDeath(t *testing.T) {
	t.Parallel()
	// The leader kills itself with SIGTERM and leaves a worker in the group.
	// The signal step's TERM reaches only the worker: it cannot be how the
	// leader ended, whatever the numbers say.
	const service = `
version: "1"
suite:
  name: s
scenarios:
  - name: the leader died before the signal
    services:
      - name: server
        shell: true
        command: "sleep 300 & exec kill -s TERM $$"
        ready: {delay: 300ms}
    steps:
`
	tests := []struct {
		name  string
		steps string
	}{
		{
			name:  "signal wait",
			steps: `      - signal: {service: server, signal: TERM, wait: {timeout: 5s}}`,
		},
		{
			name: "no wait",
			steps: `      - signal: {service: server, signal: TERM}
      - run: {command: sleep 0.3}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			res := runSpec(t, service+tt.steps+"\n")
			sc := &res.Scenarios[0]
			if res.Status != StatusFailed {
				t.Fatalf("status = %s, want failed (the leader died before the step signaled): %s", res.Status, failureText(sc))
			}
			if msg := failureText(sc); !strings.Contains(msg, "killed by SIGTERM") {
				t.Errorf("failure = %q, want it to name the leader's SIGTERM death", msg)
			}
		})
	}
}

func TestEngine_SignalCheckMasksSecrets(t *testing.T) {
	const secret = "tok3n_in_a_name"
	t.Setenv("ATAGO_TEST_SECRET", secret)
	res := runSpec(t, `
version: "1"
suite:
  name: s
secrets:
  - ATAGO_TEST_SECRET
scenarios:
  - name: a service named after a secret
    services:
      - name: server-`+secret+`
        shell: true
        command: "echo booted; while :; do sleep 0.1; done"
        ready: {log: booted}
    steps:
      - signal: {service: server-`+secret+`, signal: TERM, wait: {timeout: 5s}}
`)
	sc := &res.Scenarios[0]
	if res.Status != StatusPassed {
		t.Fatalf("status = %s, want passed: %s", res.Status, failureText(sc))
	}
	for _, st := range sc.Steps {
		for _, ck := range st.Checks {
			if strings.Contains(ck.Desc+ck.Expected+ck.Actual+ck.Hint, secret) {
				t.Errorf("the signal check leaked the secret: %+v", ck)
			}
		}
	}
}

// stubbornService is a service command whose whole group ignores SIGTERM
// (the disposition is inherited by sleep), so stopping it takes SIGKILL.
const stubbornService = `"trap '' TERM; echo booted; while :; do sleep 0.05; done"`

func TestEngine_SetupFailureReportsTheForcedCleanupOfAStartedService(t *testing.T) {
	t.Parallel()
	res := runSpec(t, `
version: "1"
suite:
  name: s
scenarios:
  - name: the second service never becomes ready
    services:
      - name: stubborn
        shell: true
        command: `+stubbornService+`
        ready: {log: booted}
      - name: broken
        shell: true
        command: "exit 1"
        ready: {log: never}
    steps:
      - run: {command: "true"}
`)
	sc := &res.Scenarios[0]
	if sc.Status != StatusError {
		t.Fatalf("status = %s, want error (a service failed readiness): %s", sc.Status, failureText(sc))
	}
	if msg := failureText(sc); !strings.Contains(msg, `service "stubborn" stops on SIGTERM`) {
		t.Errorf("failure = %q, want the SIGKILL the cleanup sent to the stubborn service", msg)
	}
}

func TestEngine_SuiteCleanupReportsWhatItHadToKill(t *testing.T) {
	t.Parallel()
	ready := filepath.Join(t.TempDir(), "trap.ready")
	tests := []struct {
		name  string
		setup string
		want  string
	}{
		{
			name: "service",
			setup: `    - service:
        name: api
        shell: true
        command: ` + stubbornService + `
        ready: {log: booted}`,
			want: `service "api" stops on SIGTERM`,
		},
		{
			name: "run step",
			setup: `    - run:
        shell: true
        command: ` + shellCommand(`sh -c 'trap "" TERM; : > "$1"; while :; do sleep 0.05; done' sh %s >/dev/null 2>&1 & while [ ! -e %s ]; do sleep 0.01; done`, ready, ready),
			want: "processes a step left running stop on SIGTERM",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			res := runSpec(t, `
version: "1"
suite:
  name: s
  setup:
`+tt.setup+`
scenarios:
  - name: one
    steps:
      - run: {command: "true"}
`)
			if res.Status != StatusPassed {
				t.Fatalf("status = %s, want passed (cleanup does not change the verdict)", res.Status)
			}
			var b strings.Builder
			for _, st := range res.Teardown {
				for _, ck := range st.Checks {
					if ck != nil && !ck.OK {
						b.WriteString(ck.Desc + "\n")
					}
				}
			}
			if !strings.Contains(b.String(), tt.want) {
				t.Errorf("suite teardown = %q, want %q", b.String(), tt.want)
			}
		})
	}
}

// shellQuote quotes s as one POSIX shell word.
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'"'"'`) + "'"
}

// shellCommand fills each %s of format with a path quoted for the shell, and
// returns the command as a YAML string. A temporary directory may contain a
// space, which an unquoted path would split at.
func shellCommand(format string, paths ...string) string {
	args := make([]any, len(paths))
	for i, p := range paths {
		args[i] = shellQuote(p)
	}
	return strconv.Quote(fmt.Sprintf(format, args...))
}

// TestEngine_ServiceCrashAfterLastStepFails: the service crashes after the
// last step's check, so no step is left to notice it. The scenario used to
// pass. It now fails: the services are checked once more when the steps and
// teardown are done, before atago stops them. The teardown sets off the crash
// and waits until it was reaped, so only that last check can see it, and it
// cannot race the crash.
func TestEngine_ServiceCrashAfterLastStepFails(t *testing.T) {
	t.Parallel()
	res := runSpec(t, `
version: "1"
suite:
  name: s
scenarios:
  - name: the service crashes after the last step
    services:
      - name: server
        shell: true
        command: "echo $$ > server.pid; echo booted; while [ ! -e crash ]; do sleep 0.02; done; kill -SEGV $$"
        ready: {log: booted}
    steps:
      - run: {command: "true"}
    teardown:
      - run:
          shell: true
          command: "touch crash; while kill -0 $(cat server.pid) 2>/dev/null; do sleep 0.02; done; sleep 0.2"
`)
	sc := &res.Scenarios[0]
	if res.Status != StatusFailed {
		t.Fatalf("status = %s, want failed: %s", res.Status, failureText(sc))
	}
	if msg := failureText(sc); !strings.Contains(msg, `service "server"`) || !strings.Contains(msg, "SIGSEGV") {
		t.Errorf("failure = %q, want it to name the service and SIGSEGV", msg)
	}
}

// TestEngine_SuiteServiceCrashAfterLastStepFails: a suite service is judged
// the same way, by the scenario that is still running when it crashes.
func TestEngine_SuiteServiceCrashAfterLastStepFails(t *testing.T) {
	t.Parallel()
	s, err := loader.LoadBytes("t.atago.yaml", []byte(`
version: "1"
suite:
  name: s
  setup:
    - service:
        name: api
        shell: true
        command: "echo $$ > ${suitedir}/api.pid; echo booted; while [ ! -e ${suitedir}/crash ]; do sleep 0.02; done; exit 3"
        ready: {log: booted}
scenarios:
  - name: only
    steps:
      - run: {command: "true"}
    teardown:
      - run:
          shell: true
          command: "touch ${suitedir}/crash; while kill -0 $(cat ${suitedir}/api.pid) 2>/dev/null; do sleep 0.02; done; sleep 0.2"
`))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	res := New().Run(context.Background(), s, "t.atago.yaml")
	if res.Status != StatusFailed {
		t.Fatalf("status = %s, want failed: %s", res.Status, failureText(&res.Scenarios[0]))
	}
	if msg := failureText(&res.Scenarios[0]); !strings.Contains(msg, `suite service "api"`) || !strings.Contains(msg, "exit code 3") {
		t.Errorf("failure = %q, want it to name the suite service and its exit", msg)
	}
}
