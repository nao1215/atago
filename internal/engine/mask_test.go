package engine

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/nao1215/atago/internal/loader"
)

// Regression for issue #11: a secret printed by the tool under test must be
// masked in a committed snapshot golden file written under --update-snapshots,
// not written verbatim.
func TestEngine_SnapshotMasksSecrets(t *testing.T) {
	const secret = "ghp_super_secret_token_value"
	t.Setenv("ATAGO_TEST_SECRET", secret)

	dir := t.TempDir()
	specPath := filepath.Join(dir, "s.atago.yaml")
	src := `
version: "1"
suite:
  name: snap
secrets:
  - ATAGO_TEST_SECRET
scenarios:
  - name: prints a secret then snapshots stdout
    steps:
      - run:
          shell: true
          command: echo Authorization Bearer ` + envRef("ATAGO_TEST_SECRET") + `
      - assert:
          stdout:
            snapshot: out.snap
`
	if err := os.WriteFile(specPath, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	s, err := loader.LoadBytes(specPath, []byte(src))
	if err != nil {
		t.Fatalf("load: %v", err)
	}

	eng := New()
	eng.UpdateSnapshots = true
	res := eng.Run(context.Background(), s, specPath)
	if res.Status != StatusPassed {
		t.Fatalf("status = %s, want passed", res.Status)
	}

	golden, err := os.ReadFile(filepath.Join(dir, "out.snap"))
	if err != nil {
		t.Fatalf("read golden: %v", err)
	}
	if strings.Contains(string(golden), secret) {
		t.Errorf("snapshot golden contains the raw secret:\n%s", golden)
	}
	if !strings.Contains(string(golden), "***") {
		t.Errorf("snapshot golden did not mask the secret with ***:\n%s", golden)
	}
}

// TestEngine_UpdateSnapshotsSharedGoldenParallel is the regression for #250:
// several matrix rows that assert against the SAME snapshot path, updated under
// the default parallelism, must update the shared golden deterministically when
// every row produces byte-identical output. Before the atomic-write fix the
// concurrent snapshot.Update calls raced in WriteFileNoFollow's non-atomic
// remove/create window and the update failed ~80% of the time with a confusing
// filesystem-race error.
func TestEngine_UpdateSnapshotsSharedGoldenParallel(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	specPath := filepath.Join(dir, "s.atago.yaml")
	src := `
version: "1"
suite:
  name: snap-race
scenarios:
  - name: row ${v}
    matrix:
      - { v: "a" }
      - { v: "b" }
      - { v: "c" }
      - { v: "d" }
      - { v: "e" }
      - { v: "f" }
      - { v: "g" }
      - { v: "h" }
    steps:
      - run: { shell: true, command: echo same }
      - assert:
          stdout:
            snapshot: snaps/race.txt
`
	if err := os.WriteFile(specPath, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	s, err := loader.LoadBytes(specPath, []byte(src))
	if err != nil {
		t.Fatalf("load: %v", err)
	}

	eng := New()
	eng.UpdateSnapshots = true
	eng.Parallel = 8
	res := eng.Run(context.Background(), s, specPath)
	if res.Status != StatusPassed {
		t.Fatalf("status = %s, want passed (identical-content rows must update a shared golden without racing): %+v", res.Status, res.Scenarios)
	}
	golden, err := os.ReadFile(filepath.Join(dir, "snaps", "race.txt"))
	if err != nil {
		t.Fatalf("read golden: %v", err)
	}
	if strings.TrimSpace(string(golden)) != "same" {
		t.Errorf("golden = %q, want %q", golden, "same")
	}
}

// requirePOSIXShell skips a test whose spec needs a POSIX shell builtin that
// has no Windows equivalent.
func requirePOSIXShell(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("needs a POSIX shell primitive that yields a different value per attempt")
	}
}

// TestSnapshotsUpdated_CountsEveryGoldenTheRunWrote is a regression: the count
// exists so a reviewer is told when a run rewrote committed goldens, and it was
// derived by walking the scenarios' numbered steps. That walk misses a
// scenario's teardown, both suite lifecycle blocks, and — because a repeat or
// retry reports one folded result — the iterations that are not the surviving
// one. It also counted a check per matrix row, so eight rows sharing one golden
// reported eight rewrites of one file.
func TestSnapshotsUpdated_CountsEveryGoldenTheRunWrote(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	specPath := filepath.Join(dir, "s.atago.yaml")
	src := `
version: "1"
suite:
  name: lifecycle
  setup:
    - run: {shell: true, command: echo setup banner}
    - assert:
        stdout:
          snapshot: snaps/setup.txt
  teardown:
    - run: {shell: true, command: echo suite teardown}
    - assert:
        stdout:
          snapshot: snaps/suite_teardown.txt
scenarios:
  - name: writes three goldens
    steps:
      - run: {shell: true, command: echo main output}
      - assert:
          stdout:
            snapshot: snaps/main.txt
    teardown:
      - run: {shell: true, command: echo scenario teardown}
      - assert:
          stdout:
            snapshot: snaps/scenario_teardown.txt
`
	if err := os.WriteFile(specPath, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	s, err := loader.LoadBytes(specPath, []byte(src))
	if err != nil {
		t.Fatalf("load: %v", err)
	}

	eng := New()
	eng.UpdateSnapshots = true
	res := eng.Run(context.Background(), s, specPath)
	if res.Status != StatusPassed {
		t.Fatalf("status = %s, want passed: %+v", res.Status, res.Scenarios)
	}
	for _, name := range []string{"setup.txt", "suite_teardown.txt", "main.txt", "scenario_teardown.txt"} {
		if _, err := os.Stat(filepath.Join(dir, "snaps", name)); err != nil {
			t.Fatalf("golden %s was not written: %v", name, err)
		}
	}
	if got := eng.SnapshotsUpdated(); got != 4 {
		t.Errorf("SnapshotsUpdated() = %d, want 4 (suite setup, suite teardown, a step, and a scenario teardown)", got)
	}
}

// TestSnapshotsUpdated_CountsAGoldenARedRunWrote pins the case the summary was
// silent about: a --repeat run whose scenario is not deterministic writes its
// golden on the first iteration and reports the scenario as flaky, so no
// surviving result carries the write at all.
func TestSnapshotsUpdated_CountsAGoldenARedRunWrote(t *testing.T) {
	t.Parallel()
	// The scenario needs output that differs between iterations AND survives
	// snapshot normalization, which scrubs the workdir path by design. A POSIX
	// nanosecond timestamp is that value; Windows has no equivalent in the shell
	// atago runs there.
	requirePOSIXShell(t)
	dir := t.TempDir()
	specPath := filepath.Join(dir, "s.atago.yaml")
	src := `
version: "1"
suite:
  name: repeat-snap
scenarios:
  - name: output differs between iterations
    steps:
      - run: {shell: true, command: "date +%s%N"}
      - assert:
          stdout:
            snapshot: snaps/now.txt
`
	if err := os.WriteFile(specPath, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	s, err := loader.LoadBytes(specPath, []byte(src))
	if err != nil {
		t.Fatalf("load: %v", err)
	}

	eng := New()
	eng.UpdateSnapshots = true
	eng.Repeat = 2
	eng.Run(context.Background(), s, specPath)
	if _, err := os.Stat(filepath.Join(dir, "snaps", "now.txt")); err != nil {
		t.Fatalf("golden was not written: %v", err)
	}
	if got := eng.SnapshotsUpdated(); got != 1 {
		t.Errorf("SnapshotsUpdated() = %d, want 1 (the golden reached disk even though the run went red)", got)
	}
}

// TestSnapshotsUpdated_CountsSharedGoldenOnce pins the other direction: the
// count names files, so matrix rows writing identical content to one path are
// one rewrite, not one per row.
func TestSnapshotsUpdated_CountsSharedGoldenOnce(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	specPath := filepath.Join(dir, "s.atago.yaml")
	src := `
version: "1"
suite:
  name: shared
scenarios:
  - name: row ${v}
    matrix:
      - { v: "a" }
      - { v: "b" }
      - { v: "c" }
    steps:
      - run: { shell: true, command: echo same }
      - assert:
          stdout:
            snapshot: snaps/shared.txt
`
	if err := os.WriteFile(specPath, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	s, err := loader.LoadBytes(specPath, []byte(src))
	if err != nil {
		t.Fatalf("load: %v", err)
	}

	eng := New()
	eng.UpdateSnapshots = true
	res := eng.Run(context.Background(), s, specPath)
	if res.Status != StatusPassed {
		t.Fatalf("status = %s, want passed: %+v", res.Status, res.Scenarios)
	}
	if got := eng.SnapshotsUpdated(); got != 1 {
		t.Errorf("SnapshotsUpdated() = %d, want 1 (three rows, one golden file)", got)
	}
}

// TestSnapshotClash_NamesTheAttemptNotASecondScenario is a regression: when a
// --retry-failed attempt clashed with the write its OWN first attempt made, the
// hint blamed "two scenarios", sending the reader after a second scenario that
// does not exist. The finding is that the scenario's snapshotted output changes
// between attempts.
func TestSnapshotClash_NamesTheAttemptNotASecondScenario(t *testing.T) {
	t.Parallel()
	requirePOSIXShell(t)
	dir := t.TempDir()
	specPath := filepath.Join(dir, "s.atago.yaml")
	src := `
version: "1"
suite:
  name: retry-snap
scenarios:
  - name: snapshots a value that changes every attempt
    steps:
      - run: {shell: true, command: "date +%s%N"}
      - assert:
          stdout:
            snapshot: snaps/now.txt
      - run: {shell: true, command: "exit 1"}
      - assert:
          exit_code: 0
`
	if err := os.WriteFile(specPath, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	s, err := loader.LoadBytes(specPath, []byte(src))
	if err != nil {
		t.Fatalf("load: %v", err)
	}

	eng := New()
	eng.UpdateSnapshots = true
	eng.RetryFailed = 1
	res := eng.Run(context.Background(), s, specPath)
	var hints []string
	for i := range res.Scenarios {
		for _, step := range res.Scenarios[i].Steps {
			for _, ck := range step.Checks {
				if ck != nil && !ck.OK {
					hints = append(hints, ck.Hint)
				}
			}
		}
	}
	joined := strings.Join(hints, "\n")
	if !strings.Contains(joined, "changed between attempts") {
		t.Errorf("hints = %q, want the clash attributed to this scenario's own earlier attempt", joined)
	}
	if strings.Contains(joined, "two scenarios cannot share") {
		t.Errorf("hints = %q, want no blame on a second scenario that does not exist", joined)
	}
}

// TestSnapshotClash_StillNamesASecondScenario guards the case the wording was
// written for: two DIFFERENT scenarios claiming one path with different content.
func TestSnapshotClash_StillNamesASecondScenario(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	specPath := filepath.Join(dir, "s.atago.yaml")
	src := `
version: "1"
suite:
  name: clash
scenarios:
  - name: alpha
    steps:
      - run: {shell: true, command: echo alpha}
      - assert:
          stdout:
            snapshot: snaps/shared.txt
  - name: beta
    steps:
      - run: {shell: true, command: echo beta}
      - assert:
          stdout:
            snapshot: snaps/shared.txt
`
	if err := os.WriteFile(specPath, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	s, err := loader.LoadBytes(specPath, []byte(src))
	if err != nil {
		t.Fatalf("load: %v", err)
	}

	eng := New()
	eng.UpdateSnapshots = true
	eng.Parallel = 1
	res := eng.Run(context.Background(), s, specPath)
	var joined string
	for i := range res.Scenarios {
		for _, step := range res.Scenarios[i].Steps {
			for _, ck := range step.Checks {
				if ck != nil && !ck.OK {
					joined += ck.Hint + "\n"
				}
			}
		}
	}
	if !strings.Contains(joined, "two scenarios cannot share") {
		t.Errorf("hints = %q, want the two-scenario wording for a genuine cross-scenario clash", joined)
	}
}

// Regression for issue #12: a failed service-readiness probe embeds the service's
// raw output in its error; a secret in that output must be masked before it
// reaches the report.
func TestEngine_ReadinessErrorMasksSecrets(t *testing.T) {
	const secret = "hunter2_super_secret"
	t.Setenv("ATAGO_TEST_SECRET", secret)

	src := `
version: "1"
suite:
  name: svc
secrets:
  - ATAGO_TEST_SECRET
scenarios:
  - name: service leaks a secret on a failed boot
    services:
      - name: leaky
        shell: true
        command: '` + echoThenIdle("connecting token="+envRef("ATAGO_TEST_SECRET"), 5) + `'
        ready:
          file: never-appears.txt
          timeout: 200ms
    steps:
      - run: {shell: true, command: "exit 0"}
`
	res := runSpec(t, src)
	if res.Scenarios[0].Status != StatusError {
		t.Fatalf("status = %s, want error (readiness should fail)", res.Scenarios[0].Status)
	}
	for _, st := range res.Scenarios[0].Steps {
		if strings.Contains(st.ErrMsg, secret) {
			t.Errorf("readiness error leaked the raw secret: %q", st.ErrMsg)
		}
	}
}

// TestEngine_MasksSecretsSuppliedThroughExpansion is the R13 regression: a
// secret-named env var whose value comes from ${name} expansion (a captured
// token) reached the command as the real value, while the masker had only
// collected the literal "${captured}" from the spec. Output, checks, service
// logs, and pty transcripts then carried the token verbatim. Every path that
// hands a secret-named env var to a process must register the resolved value.
func TestEngine_MasksSecretsSuppliedThroughExpansion(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX shell")
	}
	t.Parallel()
	const secret = "tok-captured-4f2a9c71"
	src := `
version: "1"
suite:
  name: s
  setup:
    - run: {shell: true, command: echo suite-` + secret + `}
    - store: {name: suite_captured, from: {stdout: {matches: "suite-tok-[a-z0-9-]+"}}}
    - run:
        shell: true
        command: echo "setup saw $API_TOKEN"
        env: {API_TOKEN: "${suite_captured}"}
secrets:
  - API_TOKEN
scenarios:
  - name: run step
    steps:
      - run: {shell: true, command: echo ` + secret + `}
      - store: {name: captured, from: {stdout: {matches: "tok-[a-z0-9-]+"}}}
      - run:
          shell: true
          command: echo "the token is $API_TOKEN"
          env: {API_TOKEN: "${captured}"}
      - assert:
          stdout: {equals: this-will-not-match}
  - name: scenario env
    env: {API_TOKEN: "${captured2}"}
    steps:
      - run: {shell: true, command: echo env-` + secret + `}
      - store: {name: captured2, from: {stdout: {matches: "env-tok-[a-z0-9-]+"}}}
      - run: {shell: true, command: echo "scenario env $API_TOKEN"}
      - assert:
          stdout: {equals: this-will-not-match}
`
	s, err := loader.LoadBytes("t.atago.yaml", []byte(src))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	res := New().Run(context.Background(), s, "t.atago.yaml")
	var blobs []string
	collect := func(steps []StepResult) {
		for _, sr := range steps {
			blobs = append(blobs, sr.ErrMsg)
			if sr.Run != nil {
				blobs = append(blobs, string(sr.Run.Stdout), string(sr.Run.Stderr), sr.Run.Command)
			}
			for _, cr := range sr.Checks {
				blobs = append(blobs, cr.Desc, cr.Expected, cr.Actual, cr.Hint)
			}
		}
	}
	collect(res.Setup)
	for _, sc := range res.Scenarios {
		// Only the steps after the store expose the value through API_TOKEN;
		// the step that printed the raw token is the source, not a leak via a
		// secret-named variable, so skip it.
		if len(sc.Steps) > 2 {
			collect(sc.Steps[2:])
		}
	}
	if len(res.Setup) > 2 {
		blobs = append(blobs, string(res.Setup[2].Run.Stdout))
	}
	sawSetup := false
	for _, b := range blobs {
		if strings.Contains(b, "setup saw") {
			sawSetup = true
		}
		for _, v := range []string{secret, "suite-" + secret, "env-" + secret} {
			if strings.Contains(b, "saw "+v) || strings.Contains(b, "is "+v) || strings.Contains(b, "env "+v) {
				t.Errorf("a secret supplied through expansion leaked: %q", b)
			}
		}
	}
	if !sawSetup {
		t.Fatalf("setup output not recorded; setup=%+v", res.Setup)
	}
}
