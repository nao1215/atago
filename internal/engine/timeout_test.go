package engine

import (
	"fmt"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/nao1215/atago/internal/spec"
	"github.com/nao1215/atago/internal/store"
)

// TestResolveHTTPConfig_DefaultsRunTimeout proves an http step honors
// defaults.run.timeout when it declares no runner or step timeout (#17). The
// suite comment puts http in the same precedence chain as run, but the config
// builder dropped the defaults.run level, so an http step fell straight through
// to suite.timeout / the built-in 60s.
func TestResolveHTTPConfig_DefaultsRunTimeout(t *testing.T) {
	t.Parallel()
	cfg, err := resolveHTTPConfig(&spec.HTTP{Path: "/"}, store.New(), runConfig{defaultsRunTimeout: "150ms"})
	if err != nil {
		t.Fatalf("resolveHTTPConfig: %v", err)
	}
	if cfg.Timeout != 150*time.Millisecond {
		t.Errorf("cfg.Timeout = %s, want 150ms (defaults.run.timeout must bound an http step)", cfg.Timeout)
	}
}

// fakeCloser is a no-op io.Closer for the resolveConn timeout test.
type fakeCloser struct{}

func (fakeCloser) Close() error { return nil }

// TestResolveConn_DefaultsRunTimeout proves query/grpc connections honor
// defaults.run.timeout when the runner declares none (#17). resolveConn opted
// into the precedence chain but passed an empty defaults.run level, so these
// steps skipped defaults.run and used suite.timeout / the built-in 60s instead.
func TestResolveConn_DefaultsRunTimeout(t *testing.T) {
	t.Parallel()
	rc := runConfig{
		defaultsRunTimeout: "150ms",
		runners:            map[string]spec.Runner{"db": {Type: "db", DSN: "sqlite::memory:"}},
	}
	var got time.Duration
	_, err := resolveConn("db", "query step", "db", rc, map[string]fakeCloser{}, true,
		func(_ spec.Runner, timeout time.Duration) (fakeCloser, error) {
			got = timeout
			return fakeCloser{}, nil
		})
	if err != nil {
		t.Fatalf("resolveConn: %v", err)
	}
	if got != 150*time.Millisecond {
		t.Errorf("open received timeout %s, want 150ms (defaults.run.timeout must bound a query/grpc step)", got)
	}
}

// TestResolveTimeout proves the five-level precedence chain (#17): step >
// runner > defaults.run > suite > built-in 60s, with an explicit "0" at any
// level stopping the walk (the documented escape hatch).
func TestResolveTimeout(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, step, runner, defaults, suite string
		wantValue, wantSource               string
	}{
		{"step wins over all", "1s", "2s", "3s", "4s", "1s", "run.timeout"},
		{"runner beats defaults and suite", "", "2s", "3s", "4s", "2s", "runner.timeout"},
		{"defaults beats suite", "", "", "3s", "4s", "3s", "defaults.run.timeout"},
		{"suite beats built-in", "", "", "", "4s", "4s", "suite.timeout"},
		{"built-in when nothing set", "", "", "", "", "60s", "built-in 60s default timeout"},
		{"explicit step 0 disables", "0", "2s", "3s", "4s", "0", "run.timeout"},
		{"explicit suite 0s disables the built-in", "", "", "", "0s", "0s", "suite.timeout"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			v, src := resolveTimeout(tc.step, tc.runner, tc.defaults, tc.suite)
			if v != tc.wantValue || src != tc.wantSource {
				t.Errorf("resolveTimeout(%q,%q,%q,%q) = (%q,%q), want (%q,%q)",
					tc.step, tc.runner, tc.defaults, tc.suite, v, src, tc.wantValue, tc.wantSource)
			}
		})
	}
}

// timeoutHint digs the exit_code check hint out of the first failing step so
// the tests can assert which level the timeout-kill message names.
func timeoutHint(t *testing.T, res *SuiteResult) string {
	t.Helper()
	for _, sc := range res.Scenarios {
		for _, st := range sc.Steps {
			for _, c := range st.Checks {
				if c != nil && !c.OK && strings.Contains(c.Hint, "was killed") {
					return c.Hint
				}
			}
		}
	}
	t.Fatalf("no timeout-kill hint found in result: %+v", res.Scenarios)
	return ""
}

// TestEngine_SuiteTimeoutBoundsSteps proves suite.timeout bounds a step with
// no timeout of its own (#17) and the failure hint names suite.timeout.
func TestEngine_SuiteTimeoutBoundsSteps(t *testing.T) {
	t.Parallel()
	res := runSpec(t, `
version: "1"
suite:
  name: s
  timeout: 150ms
scenarios:
  - name: suite timeout kills the sleeping step
    steps:
      - run: {shell: true, command: `+sleepCmd(5)+`}
      - assert:
          exit_code: 0
`)
	if res.Status != StatusFailed {
		t.Fatalf("status = %s, want failed: %+v", res.Status, res.Scenarios)
	}
	if hint := timeoutHint(t, res); !strings.Contains(hint, "suite.timeout") {
		t.Errorf("hint = %q, want it to name suite.timeout", hint)
	}
}

// TestEngine_DefaultsRunTimeoutApplies proves defaults.run.timeout bounds a
// bare step (#17) and the hint names defaults.run.timeout — even though the
// loader no longer string-merges it into the step.
func TestEngine_DefaultsRunTimeoutApplies(t *testing.T) {
	t.Parallel()
	res := runSpec(t, `
version: "1"
suite:
  name: s
  timeout: 10s
defaults:
  run:
    timeout: 150ms
scenarios:
  - name: defaults timeout kills the sleeping step
    steps:
      - run: {shell: true, command: `+sleepCmd(5)+`}
      - assert:
          exit_code: 0
`)
	if res.Status != StatusFailed {
		t.Fatalf("status = %s, want failed: %+v", res.Status, res.Scenarios)
	}
	if hint := timeoutHint(t, res); !strings.Contains(hint, "defaults.run.timeout") {
		t.Errorf("hint = %q, want it to name defaults.run.timeout", hint)
	}
}

// TestEngine_RunnerTimeoutBeatsDefaultsRun proves the runner-common timeout
// outranks defaults.run.timeout in the chain (#17) — the level the loader
// string-merge used to invert.
func TestEngine_RunnerTimeoutBeatsDefaultsRun(t *testing.T) {
	t.Parallel()
	res := runSpec(t, `
version: "1"
suite:
  name: s
runners:
  slow:
    type: cmd
    timeout: 10s
defaults:
  run:
    timeout: 50ms
scenarios:
  - name: runner timeout wins so the short sleep survives
    steps:
      - run: {shell: true, runner: slow, command: `+sleepCmd(1)+`}
      - assert:
          exit_code: 0
`)
	if res.Status != StatusPassed {
		t.Fatalf("status = %s, want passed (runner 10s must beat defaults 50ms): %+v", res.Status, res.Scenarios)
	}
}

// TestEngine_StepTimeoutZeroDisables proves `timeout: "0"` opts a step out of
// every timeout level, including a short suite.timeout (#17).
func TestEngine_StepTimeoutZeroDisables(t *testing.T) {
	t.Parallel()
	res := runSpec(t, `
version: "1"
suite:
  name: s
  timeout: 150ms
scenarios:
  - name: step zero disables the suite bound
    steps:
      - run: {shell: true, timeout: "0", command: `+sleepCmd(1)+`}
      - assert:
          exit_code: 0
`)
	if res.Status != StatusPassed {
		t.Fatalf("status = %s, want passed (timeout 0 must disable the 150ms suite bound): %+v", res.Status, res.Scenarios)
	}
}

// TestEngine_StepTimeoutHintNamesRunTimeout proves a step-authored timeout
// kill still says run.timeout (#17).
func TestEngine_StepTimeoutHintNamesRunTimeout(t *testing.T) {
	t.Parallel()
	res := runSpec(t, `
version: "1"
suite:
  name: s
scenarios:
  - name: step timeout kills the sleeping step
    steps:
      - run: {shell: true, timeout: 150ms, command: `+sleepCmd(5)+`}
      - assert:
          exit_code: 0
`)
	if res.Status != StatusFailed {
		t.Fatalf("status = %s, want failed: %+v", res.Status, res.Scenarios)
	}
	if hint := timeoutHint(t, res); !strings.Contains(hint, "run.timeout") {
		t.Errorf("hint = %q, want it to name run.timeout", hint)
	}
}

// TestEngine_TimeoutKillFailsWithoutAssert pins what issue #17 set out to
// deliver: a hanging command must fail, not stall. Every other timeout test
// here pairs the killed step with an `assert: exit_code: 0`, so the failure
// they observe comes from the assertion, not from the kill. A spec that just
// runs a command — the shape a first-time user writes — used to go green after
// the timeout fired, which is the "no failure, just a frozen run" outcome #17
// exists to prevent, only slower.
func TestEngine_TimeoutKillFailsWithoutAssert(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, src, wantSource string
	}{
		{
			name: "step timeout with no assert",
			src: `
version: "1"
suite:
  name: s
scenarios:
  - name: the killed step has nothing asserting on it
    steps:
      - run: {shell: true, timeout: 150ms, command: ` + sleepCmd(5) + `}
`,
			wantSource: "run.timeout",
		},
		{
			name: "suite timeout with no assert",
			src: `
version: "1"
suite:
  name: s
  timeout: 150ms
scenarios:
  - name: the killed step has nothing asserting on it
    steps:
      - run: {shell: true, command: ` + sleepCmd(5) + `}
`,
			wantSource: "suite.timeout",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			res := runSpec(t, tc.src)
			if res.Status != StatusFailed {
				t.Fatalf("status = %s, want failed (a killed command must not pass): %+v", res.Status, res.Scenarios)
			}
			if hint := timeoutHint(t, res); !strings.Contains(hint, tc.wantSource) {
				t.Errorf("hint = %q, want it to name %s", hint, tc.wantSource)
			}
		})
	}
}

// TestEngine_TimeoutKillFailsWhenAssertIgnoresTheResult pins that only an
// assert reading the killed command's own result counts as observing it. A
// file/dir/image/pdf/mock assert inspects something the step wrote, not whether
// the command finished, so it must not suppress the timeout failure.
func TestEngine_TimeoutKillFailsWhenAssertIgnoresTheResult(t *testing.T) {
	t.Parallel()
	res := runSpec(t, `
version: "1"
suite:
  name: s
scenarios:
  - name: the assert looks at a file, not at the killed command
    steps:
      - fixture:
          path: made.txt
          content: "hi\n"
      - run: {shell: true, timeout: 150ms, command: `+sleepCmd(5)+`}
      - assert:
          file:
            path: made.txt
            contains: hi
`)
	if res.Status != StatusFailed {
		t.Fatalf("status = %s, want failed (a file assert does not observe the kill): %+v", res.Status, res.Scenarios)
	}
	if hint := timeoutHint(t, res); !strings.Contains(hint, "run.timeout") {
		t.Errorf("hint = %q, want it to name run.timeout", hint)
	}
}

// TestEngine_TimeoutZeroStillPassesWithoutAssert guards the escape hatch
// against the fix above: opting out of the timeout means the command is never
// killed, so a bare run step with no assert stays green.
func TestEngine_TimeoutZeroStillPassesWithoutAssert(t *testing.T) {
	t.Parallel()
	res := runSpec(t, `
version: "1"
suite:
  name: s
  timeout: 150ms
scenarios:
  - name: an opted-out step is never killed
    steps:
      - run: {shell: true, timeout: "0", command: `+sleepCmd(1)+`}
`)
	if res.Status != StatusPassed {
		t.Fatalf("status = %s, want passed (timeout 0 must keep the step unbounded): %+v", res.Status, res.Scenarios)
	}
}

// TestEngine_PTYTimeoutFailsWithoutExpect covers the same false green on the
// pty side. A session whose expectations all pass (or that has none) leaves
// nothing to notice that the program never exited before the session timeout.
func TestEngine_PTYTimeoutFailsWithoutExpect(t *testing.T) {
	skipOnWindows(t)
	t.Parallel()
	res := runSpec(t, `
version: "1"
suite:
  name: s
scenarios:
  - name: the session sends but never waits for the program to finish
    steps:
      - pty:
          command: `+sleepCmd(5)+`
          timeout: 150ms
          session:
            - send: "x"
`)
	if res.Status != StatusFailed {
		t.Fatalf("status = %s, want failed (a killed pty program must not pass): %+v", res.Status, res.Scenarios)
	}
}

// TestResolveRunTarget_SSHStepsWalkTheTimeoutChain pins the precedence for a
// remote run step: the same chain as a local one, with the ssh runner's own
// timeout as the runner level, ending at the built-in default. An explicit
// "0" stops the walk.
func TestResolveRunTarget_SSHStepsWalkTheTimeoutChain(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name                  string
		step, runner          string
		defaultsRun, suite    string
		wantValue, wantSource string
	}{
		{"nothing set", "", "", "", "", DefaultStepTimeout, defaultTimeoutSource},
		{"suite", "", "", "", "2m", "2m", "suite.timeout"},
		{"defaults.run", "", "", "30s", "2m", "30s", "defaults.run.timeout"},
		{"runner", "", "10s", "30s", "2m", "10s", "runner.timeout"},
		{"step", "5s", "10s", "30s", "2m", "5s", "run.timeout"},
		{"step zero", "0", "10s", "30s", "2m", "0", "run.timeout"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			rc := runConfig{
				runners:            map[string]spec.Runner{"box": {Type: "ssh", Timeout: tt.runner}},
				defaultsRunTimeout: tt.defaultsRun,
				suiteTimeout:       tt.suite,
			}
			run := &spec.Run{Runner: "box", Command: "true", Timeout: tt.step}
			remote, err := resolveRunTarget(run, store.New(), rc)
			if err != nil || !remote {
				t.Fatalf("resolveRunTarget() = %v, %v; want remote", remote, err)
			}
			if run.Timeout != tt.wantValue || run.TimeoutSource != tt.wantSource {
				t.Errorf("timeout = %q from %q, want %q from %q", run.Timeout, run.TimeoutSource, tt.wantValue, tt.wantSource)
			}
		})
	}
}

// TestResolveRunTarget_AuthoredEmptyCwdBeatsRunner: a step that writes
// cwd: "" asks for the workdir, so a cmd runner's cwd does not fill it; a step
// that leaves cwd out still takes the runner's.
func TestResolveRunTarget_AuthoredEmptyCwdBeatsRunner(t *testing.T) {
	t.Parallel()
	rc := runConfig{runners: map[string]spec.Runner{"here": {Type: "cmd", Cwd: "sub"}}}
	authored := &spec.Run{Runner: "here", Command: "true", CwdSet: true}
	if _, err := resolveRunTarget(authored, store.New(), rc); err != nil {
		t.Fatal(err)
	}
	if authored.Cwd != "" {
		t.Errorf("cwd: \"\" resolved to %q, want the workdir", authored.Cwd)
	}
	omitted := &spec.Run{Runner: "here", Command: "true"}
	if _, err := resolveRunTarget(omitted, store.New(), rc); err != nil {
		t.Fatal(err)
	}
	if omitted.Cwd != "sub" {
		t.Errorf("cwd left out resolved to %q, want the runner's sub", omitted.Cwd)
	}
}

// TestEngine_TimeoutFailsUnlessTimedOutIsAsserted pins that a timeout kill is
// accepted only by `timed_out: true` on an assert that reads that step. Any
// assert reading the result used to count as observing the kill, so the
// partial output of a hung command passed a stdout check, and
// `exit_code: {not: 0}` or `exit_code: -1` accepted the kill as an ordinary
// failure.
func TestEngine_TimeoutFailsUnlessTimedOutIsAsserted(t *testing.T) {
	t.Parallel()
	hang := "      - run: {shell: true, timeout: 300ms, command: '" + echoThenSleep("ready", 5) + "'}\n"
	quick := "      - run: {shell: true, timeout: 5s, command: echo ready}\n"
	cases := []struct {
		name, steps string
		want        Status
	}{
		{"partial stdout does not accept the kill", hang + "      - assert: {stdout: {contains: ready}}\n", StatusFailed},
		{"exit_code not 0 does not accept the kill", hang + "      - assert: {exit_code: {not: 0}}\n", StatusFailed},
		{"exit_code -1 does not accept the kill", hang + "      - assert: {exit_code: -1}\n", StatusFailed},
		{"timed_out false fails on a kill", hang + "      - assert: {timed_out: false}\n", StatusFailed},
		{"timed_out true accepts the kill", hang + "      - assert: {timed_out: true}\n", StatusPassed},
		{"timed_out true with the partial output", hang + "      - assert: {timed_out: true, stdout: {contains: ready}}\n", StatusPassed},
		{"timed_out true after a store", hang + "      - store: {name: v, from: {stdout: {trim: true}}}\n      - assert: {timed_out: true}\n", StatusPassed},
		{"timed_out true fails when the command exits", quick + "      - assert: {timed_out: true}\n", StatusFailed},
		{"timed_out false passes when the command exits", quick + "      - assert: {timed_out: false}\n", StatusPassed},
		{"timed_out belongs to the step it follows", hang + quick + "      - assert: {timed_out: false}\n", StatusFailed},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			res := runSpec(t, "version: \"1\"\nsuite: {name: s}\nscenarios:\n  - name: a\n    steps:\n"+tc.steps)
			if res.Status != tc.want {
				t.Fatalf("status = %s, want %s: %+v", res.Status, tc.want, res.Scenarios[0].Steps)
			}
		})
	}
}

// TestEngine_TimeoutFailureNamesTimedOut: a kill that an assert reading the
// result used to accept now fails, and the failure names the key that accepts
// it, so a spec written for the old rule says how to move.
func TestEngine_TimeoutFailureNamesTimedOut(t *testing.T) {
	t.Parallel()
	res := runSpec(t, `
version: "1"
suite: {name: s}
scenarios:
  - name: a
    steps:
      - run: {shell: true, timeout: 150ms, command: `+sleepCmd(5)+`}
      - assert: {exit_code: {not: 0}}
`)
	if hint := timeoutHint(t, res); !strings.Contains(hint, "timed_out: true") {
		t.Errorf("hint = %q, want it to name timed_out: true", hint)
	}
}

// TestEngine_PTYTimeoutAcceptedByTimedOut: a pty session that a timeout ends
// is accepted the same way a run step's kill is.
func TestEngine_PTYTimeoutAcceptedByTimedOut(t *testing.T) {
	skipOnWindows(t)
	t.Parallel()
	res := runSpec(t, `
version: "1"
suite: {name: s}
scenarios:
  - name: the program is left running on purpose
    steps:
      - pty:
          command: `+sleepCmd(5)+`
          timeout: 150ms
          session:
            - send: "x"
      - assert: {timed_out: true}
`)
	if res.Status != StatusPassed {
		t.Fatalf("status = %s, want passed: %+v", res.Status, res.Scenarios[0].Steps)
	}
}

// echoThenSleep prints word and then sleeps, in the test shell of the OS.
func echoThenSleep(word string, sec int) string {
	if runtime.GOOS == "windows" {
		return fmt.Sprintf("echo %s & %s", word, sleepCmd(sec))
	}
	return fmt.Sprintf("echo %s; %s", word, sleepCmd(sec))
}
