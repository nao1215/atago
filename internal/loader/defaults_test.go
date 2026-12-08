package loader

import (
	"strings"
	"testing"
)

// TestApplyDefaults_RunAndScenarioEnv proves defaults.run and
// defaults.scenario.env expand into the concrete model: shell fills when unset, scalar
// fields fill only when unset, and env shallow-merges with the step/scenario
// value winning per key.
func TestApplyDefaults_RunAndScenarioEnv(t *testing.T) {
	t.Parallel()
	src := `
version: "1"
suite:
  name: sample
defaults:
  run:
    shell: true
    timeout: 5s
    env:
      A: from-default
      B: from-default
  scenario:
    env:
      HOME: ${workdir}/home
      SHARED: default
scenarios:
  - name: inherits and overrides
    env:
      SHARED: own
    steps:
      - run:
          command: echo hi
          timeout: 9s
          env:
            B: own
`
	s := mustLoadSpec(t, "sample.atago.yaml", src)
	sc := s.Scenarios[0]
	if sc.Env["HOME"] != "${workdir}/home" {
		t.Errorf("scenario env HOME = %q, want default applied", sc.Env["HOME"])
	}
	if sc.Env["SHARED"] != "own" {
		t.Errorf("scenario env SHARED = %q, want scenario value to win", sc.Env["SHARED"])
	}
	run := sc.Steps[0].Run
	if !run.ShellEnabled() {
		t.Errorf("run.shell = false, want default applied")
	}
	if run.Timeout != "9s" {
		t.Errorf("run.timeout = %q, want explicit 9s to win", run.Timeout)
	}
	if run.Env["A"] != "from-default" {
		t.Errorf("run.env[A] = %q, want default applied", run.Env["A"])
	}
	if run.Env["B"] != "own" {
		t.Errorf("run.env[B] = %q, want step value to win", run.Env["B"])
	}
}

// TestApplyDefaults_SSHStepNotRejected is a regression: defaults.run env/shell/
// cwd/… must NOT be layered onto a step targeting an ssh runner, because the
// SSH validator rejects those fields. Before the fix, any spec that combined a
// shared defaults.run with even one bare ssh step failed to load.
func TestApplyDefaults_SSHStepNotRejected(t *testing.T) {
	t.Parallel()
	src := `
version: "1"
suite:
  name: sample
runners:
  remote:
    type: ssh
    host: h
    user: u
defaults:
  run:
    env:
      FOO: bar
    shell: true
    cwd: /somewhere
scenarios:
  - name: bare ssh step
    steps:
      - run:
          runner: remote
          command: echo hi
      - assert:
          exit_code: 0
`
	s, err := LoadBytes("sample.atago.yaml", []byte(src))
	if err != nil {
		t.Fatalf("LoadBytes() error = %v (defaults.run must not leak onto ssh steps)", err)
	}
	run := s.Scenarios[0].Steps[0].Run
	// The ssh step stays bare: none of the ssh-incompatible defaults were merged.
	if len(run.Env) != 0 {
		t.Errorf("ssh step env = %v, want empty (defaults.run.env must not leak)", run.Env)
	}
	if run.Shell != nil {
		t.Errorf("ssh step shell = %v, want nil (defaults.run.shell must not leak)", *run.Shell)
	}
	if run.Cwd != "" {
		t.Errorf("ssh step cwd = %q, want empty (defaults.run.cwd must not leak)", run.Cwd)
	}
	// The runner default still resolves (only compatible defaults cross over).
	if run.Runner != "remote" {
		t.Errorf("ssh step runner = %q, want remote", run.Runner)
	}
}

// TestApplyDefaults_RunnerCwdBeatsDefaults is a regression for #498: a step
// naming a cmd runner that declares its own cwd must be left cwd-less by the
// merge, so the engine's runner layering still supplies it. Filling
// defaults.run.cwd here would erase the runner value and invert the documented
// step > runner > defaults.run precedence.
func TestApplyDefaults_RunnerCwdBeatsDefaults(t *testing.T) {
	t.Parallel()
	src := `
version: "1"
suite:
  name: sample
runners:
  located:
    type: cmd
    cwd: from-runner
  bare:
    type: cmd
defaults:
  run:
    cwd: from-defaults
scenarios:
  - name: cwd precedence
    steps:
      - run: {runner: located, command: echo hi}
      - run: {runner: located, cwd: from-step, command: echo hi}
      - run: {runner: bare, command: echo hi}
      - run: {command: echo hi}
`
	s, err := LoadBytes("sample.atago.yaml", []byte(src))
	if err != nil {
		t.Fatalf("LoadBytes() error = %v", err)
	}
	steps := s.Scenarios[0].Steps
	want := []string{"", "from-step", "from-defaults", "from-defaults"}
	for i, w := range want {
		if got := steps[i].Run.Cwd; got != w {
			t.Errorf("step %d cwd = %q, want %q", i, got, w)
		}
	}
}

// TestApplyDefaults_ExplicitShellFalseWins proves an authored `shell: false`
// beats a defaulted `shell: true` — the documented "an explicitly authored
// value always wins" rule holds for booleans too (Shell is a *bool so unset
// and false stay distinct).
func TestApplyDefaults_ExplicitShellFalseWins(t *testing.T) {
	t.Parallel()
	src := `
version: "1"
suite:
  name: sample
defaults:
  run:
    shell: true
  service:
    shell: true
scenarios:
  - name: opts out per element
    services:
      - name: mock
        shell: false
        command: ./mock
    steps:
      - run:
          shell: false
          command: echo hi
`
	s := mustLoadSpec(t, "sample.atago.yaml", src)
	if s.Scenarios[0].Steps[0].Run.ShellEnabled() {
		t.Errorf("run.shell = true, want the authored false to win over the default")
	}
	if s.Scenarios[0].Services[0].ShellEnabled() {
		t.Errorf("service.shell = true, want the authored false to win over the default")
	}
}

// TestApplyDefaults_ClearEnvPassEnv proves defaults.run.clear_env /
// defaults.run.pass_env layer into steps under the authored-value-wins rule,
// and the same for defaults.service (#16).
func TestApplyDefaults_ClearEnvPassEnv(t *testing.T) {
	t.Parallel()
	src := `
version: "1"
suite:
  name: sample
defaults:
  run:
    clear_env: true
    pass_env: [PATH, HOME]
  service:
    clear_env: true
    pass_env: [PATH]
scenarios:
  - name: hermetic by default
    services:
      - name: mock
        command: ./mock
    steps:
      - run:
          command: echo hi
      - run:
          command: echo bye
          clear_env: false
      - run:
          command: echo own
          pass_env: [LANG]
`
	s := mustLoadSpec(t, "sample.atago.yaml", src)
	sc := s.Scenarios[0]
	if !sc.Steps[0].Run.ClearEnvEnabled() {
		t.Error("step 0: clear_env default not applied")
	}
	if got := sc.Steps[0].Run.PassEnv; len(got) != 2 || got[0] != "PATH" || got[1] != "HOME" {
		t.Errorf("step 0: pass_env = %v, want default [PATH HOME]", got)
	}
	if sc.Steps[1].Run.ClearEnvEnabled() {
		t.Error("step 1: authored clear_env: false must win over the default")
	}
	if got := sc.Steps[1].Run.PassEnv; len(got) != 0 {
		t.Errorf("step 1: pass_env = %v, want none (pass_env is not inherited when clear_env is off)", got)
	}
	if got := sc.Steps[2].Run.PassEnv; len(got) != 1 || got[0] != "LANG" {
		t.Errorf("step 2: pass_env = %v, want the authored [LANG] to win", got)
	}
	if !sc.Services[0].ClearEnvEnabled() {
		t.Error("service: clear_env default not applied")
	}
	if got := sc.Services[0].PassEnv; len(got) != 1 || got[0] != "PATH" {
		t.Errorf("service: pass_env = %v, want default [PATH]", got)
	}
}

// TestApplyDefaults_PTYEnvFamily proves defaults.run's environment-shaping
// subset (env, clear_env, pass_env, sandbox_home) layers onto pty steps the
// same way it does onto run steps (#77): the environment surface of a pty step
// is identical to a run step's, so a shared defaults.run.sandbox_home must not
// leave pty children on the host home. Run-only fields (shell, cwd, runner) do
// NOT leak — pty owns its shell/cwd semantics — and authored pointer values win.
func TestApplyDefaults_PTYEnvFamily(t *testing.T) {
	t.Parallel()
	src := `
version: "1"
suite:
  name: sample
defaults:
  run:
    shell: true
    cwd: /run-only
    clear_env: true
    pass_env: [PATH, HOME]
    sandbox_home: true
    env:
      SHARED: from-default
      OVERRIDE: default
scenarios:
  - name: pty inherits the env family
    steps:
      - pty:
          command: wizard
          env:
            OVERRIDE: own
      - pty:
          command: wizard
          sandbox_home: false
          clear_env: false
`
	s := mustLoadSpec(t, "sample.atago.yaml", src)
	p0 := s.Scenarios[0].Steps[0].PTY
	if p0 == nil {
		t.Fatal("step 0 is not a pty step")
	}
	if !p0.ClearEnvEnabled() {
		t.Error("step 0: defaults.run.clear_env did not reach the pty step")
	}
	if !p0.SandboxHomeEnabled() {
		t.Error("step 0: defaults.run.sandbox_home did not reach the pty step")
	}
	if got := p0.PassEnv; len(got) != 2 || got[0] != "PATH" || got[1] != "HOME" {
		t.Errorf("step 0: pass_env = %v, want default [PATH HOME]", got)
	}
	if got := p0.Env["SHARED"]; got != "from-default" {
		t.Errorf("step 0: env[SHARED] = %q, want the default to fill", got)
	}
	if got := p0.Env["OVERRIDE"]; got != "own" {
		t.Errorf("step 0: env[OVERRIDE] = %q, want the authored value to win", got)
	}
	// Run-only fields must not leak onto a pty step: pty owns shell/cwd.
	if p0.Shell != nil {
		t.Errorf("step 0: defaults.run.shell leaked onto the pty step (shell=%v)", *p0.Shell)
	}
	if p0.Cwd != "" {
		t.Errorf("step 0: defaults.run.cwd leaked onto the pty step (cwd=%q)", p0.Cwd)
	}

	// Authored pointer values win over the default.
	p1 := s.Scenarios[0].Steps[1].PTY
	if p1.SandboxHomeEnabled() {
		t.Error("step 1: authored sandbox_home: false must beat the default")
	}
	if p1.ClearEnvEnabled() {
		t.Error("step 1: authored clear_env: false must beat the default")
	}
	// pass_env is not inherited without an effective clear_env (mirrors run).
	if got := p1.PassEnv; len(got) != 0 {
		t.Errorf("step 1: pass_env = %v, want none (clear_env is off)", got)
	}
}

// TestValidate_PassEnvRequiresClearEnv proves pass_env without clear_env: true
// is a load-time validation error with a positioned message (#16).
func TestValidate_PassEnvRequiresClearEnv(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, src, wantPos string
	}{
		{
			name: "run step",
			src: `
version: "1"
suite:
  name: sample
scenarios:
  - name: s
    steps:
      - run:
          command: echo hi
          pass_env: [PATH]
`,
			wantPos: `scenario "s".steps[0].run`,
		},
		{
			name: "scenario service",
			src: `
version: "1"
suite:
  name: sample
scenarios:
  - name: s
    services:
      - name: mock
        command: ./mock
        pass_env: [PATH]
    steps:
      - run:
          command: echo hi
`,
			wantPos: `service "mock"`,
		},
		{
			name: "pty step",
			src: `
version: "1"
suite:
  name: sample
scenarios:
  - name: s
    steps:
      - pty:
          command: cat
          pass_env: [PATH]
`,
			wantPos: `scenario "s".steps[0].pty`,
		},
		{
			name: "suite setup service",
			src: `
version: "1"
suite:
  name: sample
  setup:
    - service:
        name: shared
        command: ./mock
        pass_env: [PATH]
scenarios:
  - name: s
    steps:
      - run:
          command: echo hi
`,
			wantPos: "suite.setup[0].service",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := LoadBytes("sample.atago.yaml", []byte(tc.src))
			if err == nil {
				t.Fatal("LoadBytes() = nil error, want a pass_env-requires-clear_env validation error")
			}
			if !strings.Contains(err.Error(), "pass_env") || !strings.Contains(err.Error(), "clear_env") {
				t.Errorf("error = %q, want it to mention pass_env requiring clear_env", err)
			}
			if !strings.Contains(err.Error(), tc.wantPos) {
				t.Errorf("error = %q, want position %q", err, tc.wantPos)
			}
		})
	}
}

// TestValidate_PassEnvEmptyEntryRejected proves an empty variable name inside
// pass_env is rejected at load time (#16).
func TestValidate_PassEnvEmptyEntryRejected(t *testing.T) {
	t.Parallel()
	src := `
version: "1"
suite:
  name: sample
scenarios:
  - name: s
    steps:
      - run:
          command: echo hi
          clear_env: true
          pass_env: ["PATH", ""]
`
	_, err := LoadBytes("sample.atago.yaml", []byte(src))
	if err == nil {
		t.Fatal("LoadBytes() = nil error, want an empty-pass_env-entry validation error")
	}
	if !strings.Contains(err.Error(), "pass_env") {
		t.Errorf("error = %q, want it to mention pass_env", err)
	}
}

// TestValidate_StdinShapes proves the stdin one-of rule and base64 validation
// fire at load time with positioned messages (#18).
func TestValidate_StdinShapes(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, src, wantMsg string
	}{
		{
			name: "empty mapping",
			src: `
version: "1"
suite:
  name: sample
scenarios:
  - name: s
    steps:
      - run:
          command: cat
          stdin: {}
`,
			wantMsg: "exactly one of file/base64",
		},
		{
			name: "both file and base64",
			src: `
version: "1"
suite:
  name: sample
scenarios:
  - name: s
    steps:
      - run:
          command: cat
          stdin: {file: in.txt, base64: AAEC}
`,
			wantMsg: "exactly one of file/base64",
		},
		{
			name: "invalid base64",
			src: `
version: "1"
suite:
  name: sample
scenarios:
  - name: s
    steps:
      - run:
          command: cat
          stdin: {base64: "not!!base64"}
`,
			wantMsg: "not valid base64",
		},
		{
			name: "unknown stdin key",
			src: `
version: "1"
suite:
  name: sample
scenarios:
  - name: s
    steps:
      - run:
          command: cat
          stdin: {fil: in.txt}
`,
			wantMsg: "accepted: file, base64",
		},
		{
			name: "defaults.run.stdin rejected",
			src: `
version: "1"
suite:
  name: sample
defaults:
  run:
    stdin: "shared input"
scenarios:
  - name: s
    steps:
      - run:
          command: cat
`,
			wantMsg: "defaults.run.stdin is not supported",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := LoadBytes("sample.atago.yaml", []byte(tc.src))
			if err == nil {
				t.Fatal("LoadBytes() = nil error, want a stdin validation error")
			}
			if !strings.Contains(err.Error(), tc.wantMsg) {
				t.Errorf("error = %q, want substring %q", err, tc.wantMsg)
			}
		})
	}
}

// TestValidate_ExitCodeIn proves the exit_code in-set rules (#19): one-of
// violations, an empty set, duplicate values, and non-int entries all fail at
// load time.
func TestValidate_ExitCodeIn(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, src, wantMsg string
	}{
		{
			name: "not and in together",
			src: `
version: "1"
suite:
  name: sample
scenarios:
  - name: s
    steps:
      - run:
          command: echo hi
      - assert:
          exit_code: {not: 1, in: [0, 2]}
`,
			wantMsg: "exactly one of",
		},
		{
			name: "empty in list",
			src: `
version: "1"
suite:
  name: sample
scenarios:
  - name: s
    steps:
      - run:
          command: echo hi
      - assert:
          exit_code: {in: []}
`,
			wantMsg: "at least one accepted exit code",
		},
		{
			name: "duplicate values",
			src: `
version: "1"
suite:
  name: sample
scenarios:
  - name: s
    steps:
      - run:
          command: echo hi
      - assert:
          exit_code: {in: [0, 2, 0]}
`,
			wantMsg: "more than once",
		},
		{
			name: "non-int entry",
			src: `
version: "1"
suite:
  name: sample
scenarios:
  - name: s
    steps:
      - run:
          command: echo hi
      - assert:
          exit_code: {in: [0, ok]}
`,
			wantMsg: "exit_code",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := LoadBytes("sample.atago.yaml", []byte(tc.src))
			if err == nil {
				t.Fatal("LoadBytes() = nil error, want an exit_code validation error")
			}
			if !strings.Contains(err.Error(), tc.wantMsg) {
				t.Errorf("error = %q, want substring %q", err, tc.wantMsg)
			}
		})
	}
}

// TestValidate_DurationAssert proves the #31 rules: at least one bound,
// mutually-exclusive lt/lte and gt/gte, non-empty interval, valid duration
// strings, and a preceding measurable step.
func TestValidate_DurationAssert(t *testing.T) {
	t.Parallel()
	step := func(assert string) string {
		return `
version: "1"
suite:
  name: sample
scenarios:
  - name: s
    steps:
      - run: {command: echo hi}
      - assert:
          duration: ` + assert + `
`
	}
	cases := []struct{ name, src, wantMsg string }{
		{"no bounds", step("{}"), "set at least one bound"},
		{"lt and lte", step("{lt: 2s, lte: 3s}"), "only one upper bound"},
		{"gt and gte", step("{gt: 1s, gte: 2s}"), "only one lower bound"},
		{"empty interval", step("{gt: 2s, lt: 1s}"), "empty interval"},
		{"touching strict", step("{gt: 1s, lt: 1s}"), "empty interval"},
		{"bad duration", step("{lt: soon}"), "not a valid duration"},
		{"negative lower bound", step("{gt: -1s}"), "must not be negative"},
		{"negative upper bound", step("{lt: -5ms}"), "must not be negative"},
		{"valid interval loads", step("{gte: 100ms, lt: 60s}"), ""},
		{"inclusive point loads", step("{gte: 1s, lte: 1s}"), ""},
		{
			name: "misplaced after fixture",
			src: `
version: "1"
suite:
  name: sample
scenarios:
  - name: s
    steps:
      - fixture: {path: a.txt, content: x}
      - assert:
          duration: {lt: 2s}
`,
			wantMsg: "requires an immediately preceding",
		},
		{
			name: "first in scenario",
			src: `
version: "1"
suite:
  name: sample
scenarios:
  - name: s
    steps:
      - assert:
          duration: {lt: 2s}
`,
			wantMsg: "requires an immediately preceding",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := LoadBytes("sample.atago.yaml", []byte(tc.src))
			if tc.wantMsg == "" {
				if err != nil {
					t.Fatalf("LoadBytes() error = %v, want clean load", err)
				}
				return
			}
			if err == nil {
				t.Fatal("LoadBytes() = nil error, want a duration validation error")
			}
			if !strings.Contains(err.Error(), tc.wantMsg) {
				t.Errorf("error = %q, want substring %q", err, tc.wantMsg)
			}
		})
	}
}

// TestValidate_ScreenNeedsPTY proves a screen assert without a pty step in
// the scenario is a load-time error (#27), and one after a pty loads.
func TestValidate_ScreenNeedsPTY(t *testing.T) {
	t.Parallel()
	bad := `
version: "1"
suite:
  name: sample
scenarios:
  - name: s
    steps:
      - run: {command: echo hi}
      - assert:
          screen: {contains: hi}
`
	_, err := LoadBytes("sample.atago.yaml", []byte(bad))
	if err == nil || !strings.Contains(err.Error(), "requires a preceding pty step") {
		t.Errorf("error = %v, want the preceding-pty message", err)
	}

	good := `
version: "1"
suite:
  name: sample
scenarios:
  - name: s
    steps:
      - pty: {command: cat, session: [{send: ""}]}
      - assert:
          screen: {contains: x}
`
	if _, err := LoadBytes("sample.atago.yaml", []byte(good)); err != nil {
		t.Errorf("screen after pty should load: %v", err)
	}
}

// TestValidate_PTYNamedKeys proves the #26 rules: an unknown key name lists
// the vocabulary, malformed send mappings fail, and a valid key loads.
func TestValidate_PTYNamedKeys(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, send, wantMsg string
	}{
		{"unknown key lists vocabulary", "{key: entr}", "not a supported key (supported: enter, tab"},
		{"unknown mapping field", "{kye: enter}", "unknown key"},
		{"valid named key", "{key: ctrl-c}", ""},
		{"valid control punctuation alias", "{key: ctrl-hyphen}", ""},
		{"valid scalar still works", `"hello"`, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			src := `
version: "1"
suite:
  name: sample
scenarios:
  - name: s
    steps:
      - pty:
          command: cat
          session:
            - send: ` + tc.send + `
`
			_, err := LoadBytes("sample.atago.yaml", []byte(src))
			if tc.wantMsg == "" {
				if err != nil {
					t.Fatalf("LoadBytes() error = %v, want clean load", err)
				}
				return
			}
			if err == nil {
				t.Fatal("LoadBytes() = nil error, want a pty send validation error")
			}
			if !strings.Contains(err.Error(), tc.wantMsg) {
				t.Errorf("error = %q, want substring %q", err, tc.wantMsg)
			}
		})
	}
}

// TestValidate_DirTreeRules proves the #25 combination rules: snapshot is
// exclusive with the matcher family, ignore needs recursive/snapshot, bad
// ignore globs fail, and bare recursive needs a matcher.
func TestValidate_DirTreeRules(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, dir, wantMsg string
	}{
		{"snapshot with contains", "{path: out, snapshot: t.txt, contains: [a]}", "snapshot cannot be combined"},
		{"snapshot with recursive", "{path: out, snapshot: t.txt, recursive: true}", "recursive is implied by snapshot"},
		{"ignore without recursive", "{path: out, contains: [a], ignore: ['*.log']}", "ignore only applies to recursive or snapshot"},
		{"bare recursive", "{path: out, recursive: true}", "recursive needs at least one of"},
		{"invalid ignore glob", "{path: out, snapshot: t.txt, ignore: ['[']}", "not a valid glob"},
		{"snapshot alone is valid", "{path: out, snapshot: t.txt, ignore: ['*.log']}", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			src := `
version: "1"
suite:
  name: sample
scenarios:
  - name: s
    steps:
      - run: {command: echo hi}
      - assert:
          dir: ` + tc.dir + `
`
			_, err := LoadBytes("sample.atago.yaml", []byte(src))
			if tc.wantMsg == "" {
				if err != nil {
					t.Fatalf("LoadBytes() error = %v, want clean load", err)
				}
				return
			}
			if err == nil {
				t.Fatal("LoadBytes() = nil error, want a dir validation error")
			}
			if !strings.Contains(err.Error(), tc.wantMsg) {
				t.Errorf("error = %q, want substring %q", err, tc.wantMsg)
			}
		})
	}
}

// TestValidate_MockServers proves the mock-server rules (#24): duplicate
// names, route payload one-of, unknown mock names in asserts (listing the
// declared ones), and count-0-with-matchers contradictions all fail at load.
func TestValidate_MockServers(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, src, wantMsg string
	}{
		{
			name: "duplicate mock names",
			src: `
version: "1"
suite:
  name: sample
scenarios:
  - name: s
    mock_servers:
      - name: api
        routes: [{method: GET, path: /}]
      - name: api
        routes: [{method: GET, path: /}]
    steps:
      - run: {command: echo hi}
`,
			wantMsg: `duplicate mock server name "api"`,
		},
		{
			// The mock serves the FIRST route whose method and path match, so a
			// second one for the same pair never answers. Method comparison is
			// case-insensitive at serve time, so GET and get are the same route.
			name: "duplicate route never answers",
			src: `
version: "1"
suite:
  name: sample
scenarios:
  - name: s
    mock_servers:
      - name: api
        routes:
          - {method: GET, path: /ping, status: 200, body: first}
          - {method: get, path: /ping, status: 500, body: second}
    steps:
      - run: {command: echo hi}
`,
			wantMsg: `duplicate route GET /ping`,
		},
		{
			// Matching compares the request's path, which never carries a query,
			// so a route declaring one can never answer.
			name: "route path carrying a query string",
			src: `
version: "1"
suite:
  name: sample
scenarios:
  - name: s
    mock_servers:
      - name: api
        routes:
          - {method: GET, path: "/ping?a=1", status: 200, body: pong}
    steps:
      - run: {command: echo hi}
`,
			wantMsg: `must not contain a query string`,
		},
		{
			name: "route with two payload sources",
			src: `
version: "1"
suite:
  name: sample
scenarios:
  - name: s
    mock_servers:
      - name: api
        routes:
          - method: GET
            path: /
            body: inline
            body_file: canned.json
    steps:
      - run: {command: echo hi}
`,
			wantMsg: "at most one of json/body/body_file",
		},
		{
			name: "unknown mock name in assert lists declared",
			src: `
version: "1"
suite:
  name: sample
scenarios:
  - name: s
    mock_servers:
      - name: api
        routes: [{method: GET, path: /}]
    steps:
      - run: {command: echo hi}
      - assert:
          mock: {name: apo, count: 1}
`,
			wantMsg: `"apo" is not a declared mock server (declared: api)`,
		},
		{
			name: "count zero with body matcher",
			src: `
version: "1"
suite:
  name: sample
scenarios:
  - name: s
    mock_servers:
      - name: api
        routes: [{method: GET, path: /}]
    steps:
      - run: {command: echo hi}
      - assert:
          mock:
            name: api
            count: 0
            body: {contains: x}
`,
			wantMsg: "count: 0 cannot be combined",
		},
		{
			name: "relative route path",
			src: `
version: "1"
suite:
  name: sample
scenarios:
  - name: s
    mock_servers:
      - name: api
        routes: [{method: GET, path: v1/x}]
    steps:
      - run: {command: echo hi}
`,
			wantMsg: `must start with "/"`,
		},
		{
			name: "suite mock is a legal assert target",
			src: `
version: "1"
suite:
  name: sample
  setup:
    - mock_server:
        name: shared
        routes: [{method: GET, path: /}]
scenarios:
  - name: s
    steps:
      - run: {command: echo hi}
      - assert:
          mock: {name: shared, count: 0}
`,
			wantMsg: "",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := LoadBytes("sample.atago.yaml", []byte(tc.src))
			if tc.wantMsg == "" {
				if err != nil {
					t.Fatalf("LoadBytes() error = %v, want clean load", err)
				}
				return
			}
			if err == nil {
				t.Fatal("LoadBytes() = nil error, want a mock validation error")
			}
			if !strings.Contains(err.Error(), tc.wantMsg) {
				t.Errorf("error = %q, want substring %q", err, tc.wantMsg)
			}
		})
	}
}

// TestValidate_SignalStep proves the signal-step rules (#23): the target must
// be a declared service (with the declared names listed), the signal name
// must be in the accepted set, and wait.timeout must parse.
func TestValidate_SignalStep(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, src, wantMsg string
	}{
		{
			name: "unknown service lists declared names",
			src: `
version: "1"
suite:
  name: sample
scenarios:
  - name: s
    services:
      - name: web
        command: ./web
      - name: db
        command: ./db
    steps:
      - signal:
          service: cache
          signal: TERM
`,
			wantMsg: `signal.service "cache" is not a declared service (declared: db, web)`,
		},
		{
			name: "invalid signal name",
			src: `
version: "1"
suite:
  name: sample
scenarios:
  - name: s
    services:
      - name: web
        command: ./web
    steps:
      - signal:
          service: web
          signal: STOP
`,
			wantMsg: "not an accepted signal",
		},
		{
			name: "bad wait timeout",
			src: `
version: "1"
suite:
  name: sample
scenarios:
  - name: s
    services:
      - name: web
        command: ./web
    steps:
      - signal:
          service: web
          signal: TERM
          wait:
            timeout: soon
`,
			wantMsg: "signal.wait.timeout",
		},
		{
			name: "suite service is a legal target",
			src: `
version: "1"
suite:
  name: sample
  setup:
    - service:
        name: shared
        command: ./shared
scenarios:
  - name: s
    steps:
      - signal:
          service: shared
          signal: SIGHUP
      - run:
          command: echo ok
`,
			wantMsg: "", // loads cleanly
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := LoadBytes("sample.atago.yaml", []byte(tc.src))
			if tc.wantMsg == "" {
				if err != nil {
					t.Fatalf("LoadBytes() error = %v, want clean load", err)
				}
				return
			}
			if err == nil {
				t.Fatal("LoadBytes() = nil error, want a signal validation error")
			}
			if !strings.Contains(err.Error(), tc.wantMsg) {
				t.Errorf("error = %q, want substring %q", err, tc.wantMsg)
			}
		})
	}
}

// TestValidate_SuiteTimeoutInvalid proves an unparsable suite.timeout is a
// load-time validation error (exit 2) naming the field (#17).
func TestValidate_SuiteTimeoutInvalid(t *testing.T) {
	t.Parallel()
	src := `
version: "1"
suite:
  name: sample
  timeout: fast
scenarios:
  - name: s
    steps:
      - run:
          command: echo hi
`
	_, err := LoadBytes("sample.atago.yaml", []byte(src))
	if err == nil {
		t.Fatal("LoadBytes() = nil error, want a suite.timeout validation error")
	}
	if !strings.Contains(err.Error(), "suite.timeout") {
		t.Errorf("error = %q, want it to mention suite.timeout", err)
	}
}

// TestApplyDefaults_DoesNotMergeTimeout proves defaults.run.timeout is left to
// the engine's precedence resolver instead of being string-merged into steps
// (#17): the merged step keeps an empty timeout so the resolver can tell the
// levels apart.
func TestApplyDefaults_DoesNotMergeTimeout(t *testing.T) {
	t.Parallel()
	src := `
version: "1"
suite:
  name: sample
defaults:
  run:
    timeout: 5s
scenarios:
  - name: s
    steps:
      - run:
          command: echo hi
`
	s := mustLoadSpec(t, "sample.atago.yaml", src)
	if got := s.Scenarios[0].Steps[0].Run.Timeout; got != "" {
		t.Errorf("run.timeout = %q, want empty (the engine resolves defaults.run.timeout itself)", got)
	}
}

// TestApplyDefaults_Service proves defaults.service fills shell/env and copies a
// whole ready probe into a service that declares none, while a service with its
// own ready keeps it.
func TestApplyDefaults_Service(t *testing.T) {
	t.Parallel()
	src := `
version: "1"
suite:
  name: sample
defaults:
  service:
    shell: true
    ready:
      file: ready.txt
      store: addr
      timeout: 5s
scenarios:
  - name: uses default ready
    services:
      - name: mock
        command: ./mock --ready-file ready.txt
    steps:
      - run:
          command: echo ${addr}
  - name: keeps its own ready
    services:
      - name: mock
        command: ./mock
        ready:
          port: 127.0.0.1:9000
    steps:
      - run:
          command: echo hi
`
	s := mustLoadSpec(t, "sample.atago.yaml", src)
	svc := s.Scenarios[0].Services[0]
	if !svc.ShellEnabled() {
		t.Errorf("service.shell = false, want default applied")
	}
	if svc.Ready == nil || svc.Ready.File != "ready.txt" || svc.Ready.Store != "addr" {
		t.Fatalf("service.ready = %+v, want default probe copied in", svc.Ready)
	}
	own := s.Scenarios[1].Services[0]
	if own.Ready == nil || own.Ready.Port != "127.0.0.1:9000" || own.Ready.File != "" {
		t.Errorf("service.ready = %+v, want the service's own probe kept", own.Ready)
	}
}

// TestApplyDefaults_MatrixInstancesInherit proves defaults are applied to every
// concrete scenario produced by matrix expansion (applyDefaults runs after
// expandMatrix).
func TestApplyDefaults_MatrixInstancesInherit(t *testing.T) {
	t.Parallel()
	src := `
version: "1"
suite:
  name: sample
defaults:
  run:
    shell: true
scenarios:
  - name: "greets ${who}"
    matrix:
      - { who: Alice }
      - { who: Bob }
    steps:
      - run:
          command: echo ${who}
`
	s := mustLoadSpec(t, "sample.atago.yaml", src)
	if len(s.Scenarios) != 2 {
		t.Fatalf("got %d scenarios, want 2 matrix instances", len(s.Scenarios))
	}
	for _, sc := range s.Scenarios {
		if !sc.Steps[0].Run.ShellEnabled() {
			t.Errorf("scenario %q: run.shell = false, want default applied", sc.Name)
		}
	}
}

// TestValidateDefaults_RejectsUnsupportedFields proves fields the loader would
// silently ignore are load-time errors instead of no-ops.
func TestValidateDefaults_RejectsUnsupportedFields(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"defaults.run.command":     "run:\n    command: echo hi\n",
		"defaults.run.retry":       "run:\n    retry:\n      times: 2\n      until:\n        exit_code: 0\n",
		"defaults.service.name":    "service:\n    name: mock\n",
		"defaults.service.command": "service:\n    command: ./mock\n",
	}
	for want, frag := range cases {
		src := "version: \"1\"\nsuite:\n  name: sample\ndefaults:\n  " + frag +
			"scenarios:\n  - name: ok\n    steps:\n      - run:\n          command: echo hi\n"
		_, err := LoadBytes("sample.atago.yaml", []byte(src))
		if err == nil {
			t.Errorf("%s: expected a validation error, got nil", want)
			continue
		}
		if !strings.Contains(err.Error(), want) {
			t.Errorf("%s: error = %v, want it to mention %q", want, err, want)
		}
	}
}

// TestApplyDefaults_UnknownKeyRejected proves an unknown key under defaults is a
// load error (strict decode), matching the merge-rule contract.
func TestApplyDefaults_UnknownKeyRejected(t *testing.T) {
	t.Parallel()
	src := `
version: "1"
suite:
  name: sample
defaults:
  bogus: true
scenarios:
  - name: ok
    steps:
      - run:
          command: echo hi
`
	if _, err := LoadBytes("sample.atago.yaml", []byte(src)); err == nil {
		t.Fatal("expected an error for an unknown defaults key, got nil")
	}
}

// TestApplyDefaults_AbsentIsNoOp proves a spec without defaults is unchanged
// (backward compatibility).
func TestApplyDefaults_AbsentIsNoOp(t *testing.T) {
	t.Parallel()
	src := `
version: "1"
suite:
  name: sample
scenarios:
  - name: ok
    steps:
      - run:
          command: echo hi
`
	s := mustLoadSpec(t, "sample.atago.yaml", src)
	if s.Defaults != nil {
		t.Errorf("Defaults = %+v, want nil", s.Defaults)
	}
	if s.Scenarios[0].Steps[0].Run.ShellEnabled() {
		t.Errorf("run.shell = true, want unchanged false without defaults")
	}
}

// TestApplyDefaults_ScenarioGate covers the file-level selection gate. A
// probe-first suite states "these scenarios exist only where the tool is
// installed" once, and a scenario that states its own condition keeps it: the
// two are not combined, because a scenario's own `only:` line has to keep
// describing when that scenario runs.
func TestApplyDefaults_ScenarioGate(t *testing.T) {
	t.Parallel()
	src := `
version: "1"
suite:
  name: gate
defaults:
  scenario:
    only:
      command: mytool --version
    skip:
      os: windows
scenarios:
  - name: takes both defaults
    steps:
      - run: {command: "true"}
  - name: states its own only
    only:
      env: MYTOOL_HOME
    steps:
      - run: {command: "true"}
  - name: states its own skip
    skip:
      os: darwin
    steps:
      - run: {command: "true"}
`
	s, err := LoadBytes("gate.atago.yaml", []byte(src))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	tests := []struct {
		idx      int
		wantOnly string
		wantSkip string
	}{
		{idx: 0, wantOnly: "mytool --version", wantSkip: "windows"},
		{idx: 1, wantOnly: "", wantSkip: "windows"},
		{idx: 2, wantOnly: "mytool --version", wantSkip: "darwin"},
	}
	for _, tt := range tests {
		sc := s.Scenarios[tt.idx]
		gotOnly := ""
		if sc.Only != nil {
			gotOnly = sc.Only.Command
		}
		if gotOnly != tt.wantOnly {
			t.Errorf("scenario %q only.command = %q, want %q", sc.Name, gotOnly, tt.wantOnly)
		}
		gotSkip := ""
		if sc.Skip != nil {
			gotSkip = sc.Skip.OS
		}
		if gotSkip != tt.wantSkip {
			t.Errorf("scenario %q skip.os = %q, want %q", sc.Name, gotSkip, tt.wantSkip)
		}
	}
	// The scenario that stated its own only: keeps it whole, rather than
	// inheriting the default's command alongside its own env.
	if s.Scenarios[1].Only == nil || s.Scenarios[1].Only.Env != "MYTOOL_HOME" {
		t.Errorf("scenario 1 lost its own only: %+v", s.Scenarios[1].Only)
	}
}

// TestApplyDefaults_ExplicitEmptyOverrides: an authored empty runner or cwd is
// a decision, not a gap. It puts the step back on the built-in value (a local
// command, the working directory) instead of taking the default; only a key
// the step leaves out takes it.
func TestApplyDefaults_ExplicitEmptyOverrides(t *testing.T) {
	t.Parallel()
	src := `
version: "1"
suite:
  name: sample
runners:
  box: {type: ssh, host: example.invalid, user: u}
  here: {type: cmd, cwd: from-runner}
defaults:
  run:
    runner: box
    cwd: from-default
  service:
    cwd: from-default
scenarios:
  - name: explicit empty
    services:
      - name: svc
        command: sleep 60
        cwd: ""
      - name: inherits
        command: sleep 60
    steps:
      - run:
          command: echo local
          runner: ""
          cwd: ""
      - run:
          command: echo remote
      - run:
          command: echo runner cwd
          runner: here
          cwd: ""
  - name: matrix ${r}
    matrix:
      - {r: one}
      - {r: two}
    steps:
      - run:
          command: echo ${r}
          runner: ""
`
	s := mustLoadSpec(t, "sample.atago.yaml", src)
	steps := s.Scenarios[0].Steps
	if steps[0].Run.Runner != "" {
		t.Errorf("runner: \"\" took the default %q, want a local command", steps[0].Run.Runner)
	}
	if steps[0].Run.Cwd != "" || !steps[0].Run.CwdSet {
		t.Errorf("cwd: \"\" = %q (set %t), want the working directory, marked as authored", steps[0].Run.Cwd, steps[0].Run.CwdSet)
	}
	if steps[1].Run.Runner != "box" {
		t.Errorf("a step without runner = %q, want the default box", steps[1].Run.Runner)
	}
	if !steps[2].Run.CwdSet {
		t.Error("cwd: \"\" under a runner with its own cwd is not marked as authored, so the runner's cwd would win")
	}
	svcs := s.Scenarios[0].Services
	if svcs[0].Cwd != "" || !svcs[0].CwdSet {
		t.Errorf("service cwd: \"\" = %q (set %t), want the working directory", svcs[0].Cwd, svcs[0].CwdSet)
	}
	if svcs[1].Cwd != "from-default" {
		t.Errorf("service without cwd = %q, want the default", svcs[1].Cwd)
	}
	for _, sc := range s.Scenarios[1:] {
		if r := sc.Steps[0].Run.Runner; r != "" {
			t.Errorf("%s: runner: \"\" took the default %q", sc.Name, r)
		}
	}
}

// TestMarkAuthoredKeys_SuiteSteps: a suite.setup or suite.teardown run step
// takes no defaults, but a cmd runner's cwd is layered beneath it when it
// runs, so its authored cwd: "" is marked like a scenario step's.
func TestMarkAuthoredKeys_SuiteSteps(t *testing.T) {
	t.Parallel()
	src := `
version: "1"
suite:
  name: sample
  setup:
    - run: {runner: located, cwd: "", command: echo setup}
  teardown:
    - run: {runner: located, cwd: "", command: echo teardown}
runners:
  located: {type: cmd, cwd: sub}
scenarios:
  - name: a
    steps:
      - run: {command: echo}
`
	s := mustLoadSpec(t, "sample.atago.yaml", src)
	if !s.Suite.Setup[0].Run.CwdSet || !s.Suite.Teardown[0].Run.CwdSet {
		t.Errorf("suite step cwd: \"\" not marked (setup %t, teardown %t)", s.Suite.Setup[0].Run.CwdSet, s.Suite.Teardown[0].Run.CwdSet)
	}
}
