package engine

import (
	"context"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"github.com/nao1215/atago/internal/generator"
	"github.com/nao1215/atago/internal/loader"
)

// runForall loads src and runs it, returning the failed scenario results.
func runForall(t *testing.T, src string) []ScenarioResult {
	t.Helper()
	s, err := loader.LoadBytes("shrink.atago.yaml", []byte(src))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	res := New().Run(context.Background(), s, "shrink.atago.yaml")
	var failed []ScenarioResult
	for _, sc := range res.Scenarios {
		if sc.Status == StatusFailed {
			failed = append(failed, sc)
		}
	}
	if len(failed) == 0 {
		t.Fatal("no instance failed; the spec has to fail for some generated inputs")
	}
	return failed
}

// TestShrink_IntShrinksToTheBoundary: a CLI that breaks for every n >= 37
// shrinks each failing instance to exactly 37, whatever value the generator
// drew, and keeps the drawn value in the instance name.
func TestShrink_IntShrinksToTheBoundary(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("uses a POSIX shell test")
	}
	failed := runForall(t, `
version: "1"
suite: {name: shrink}
scenarios:
  - name: small numbers only
    forall:
      vars: {n: {type: int, min: 0, max: 1000}}
      runs: 6
    steps:
      - run: {shell: true, command: "test ${n} -lt 37"}
      - assert: {exit_code: 0}
`)
	for _, sc := range failed {
		if sc.Shrink == nil {
			t.Fatalf("%s: no shrink recorded", sc.Name)
		}
		if got := sc.Shrink.Smallest["n"]; got != "37" {
			t.Errorf("%s: smallest n = %q, want 37", sc.Name, got)
		}
		if want := "small numbers only [n=" + sc.Shrink.Original["n"] + "]"; sc.Name != want {
			t.Errorf("name = %q, want the original value kept: %q", sc.Name, want)
		}
		if sc.Shrink.Capped {
			t.Errorf("%s: capped after %d runs; halving should reach 37 well inside the budget", sc.Name, sc.Shrink.Runs)
		}
	}
}

// TestShrink_StringShrinksToTheShortestFailingLength: a CLI that rejects input
// of three or more characters shrinks to a three-character string.
func TestShrink_StringShrinksToTheShortestFailingLength(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("uses a POSIX shell test")
	}
	failed := runForall(t, `
version: "1"
suite: {name: shrink}
scenarios:
  - name: short words only
    forall:
      vars: {w: {type: alpha, min: 0, max: 20}}
      runs: 5
    steps:
      - run: {shell: true, command: "w='${w}'; test ${#w} -lt 3"}
      - assert: {exit_code: 0}
`)
	for _, sc := range failed {
		if got := sc.Shrink.Smallest["w"]; len(got) != 3 {
			t.Errorf("%s: smallest w = %q, want 3 characters", sc.Name, got)
		}
	}
}

// TestShrink_OnlyTheSameFailureCounts: a smaller input that fails an earlier
// assertion is a different bug and must not be accepted, so the shrink stops at
// the smallest input that still fails the ORIGINAL assertion.
func TestShrink_OnlyTheSameFailureCounts(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("uses a POSIX shell test")
	}
	failed := runForall(t, `
version: "1"
suite: {name: shrink}
scenarios:
  - name: two limits
    forall:
      vars: {n: {type: int, min: 0, max: 1000}}
      runs: 6
    steps:
      - run: {shell: true, command: "test ${n} -ge 10"}
      - assert: {exit_code: 0}
      - run: {shell: true, command: "test ${n} -lt 50"}
      - assert: {exit_code: 0}
`)
	for _, sc := range failed {
		site, _ := firstFailure(&sc)
		if site.step != 3 {
			continue // an instance below 10 fails the first assertion; nothing smaller exists there
		}
		if got := sc.Shrink.Smallest["n"]; got != "50" {
			t.Errorf("%s: smallest n = %q, want 50 (0..9 fail the other assertion)", sc.Name, got)
		}
	}
}

// TestShrinkRow_Budget pins the cap: the loop stops after budget candidate
// runs and says so.
func TestShrinkRow_Budget(t *testing.T) {
	t.Parallel()
	vars := []generator.Var{{Name: "n", Kind: generator.Int, Min: 0, Max: 1 << 30}}
	row := map[string]string{"n": strconv.Itoa(1 << 30)}
	// Everything above 12345 fails, so shrinking needs many halvings.
	fails := func(r map[string]string) (bool, bool) {
		n, _ := strconv.Atoi(r["n"])
		return n > 12345, true
	}
	_, runs, capped := shrinkRow(vars, row, 5, fails)
	if runs != 5 || !capped {
		t.Errorf("runs = %d, capped = %v; want 5 and true", runs, capped)
	}
	smallest, _, capped := shrinkRow(vars, row, 10000, fails)
	if capped || smallest["n"] != "12346" {
		t.Errorf("unbounded shrink = %v (capped %v), want n=12346", smallest, capped)
	}
}

// TestShrinkRow_OneVariableAtATime: with two variables only the one that
// matters shrinks past its target; the other still shrinks to its own minimum
// because it does not affect the failure.
func TestShrinkRow_OneVariableAtATime(t *testing.T) {
	t.Parallel()
	vars := []generator.Var{
		{Name: "a", Kind: generator.Alpha, Min: 0, Max: 10},
		{Name: "b", Kind: generator.Int, Min: 0, Max: 100},
	}
	row := map[string]string{"a": "hello", "b": "80"}
	fails := func(r map[string]string) (bool, bool) {
		n, _ := strconv.Atoi(r["b"])
		return n >= 20, true
	}
	smallest, _, _ := shrinkRow(vars, row, maxShrinkRuns, fails)
	want := map[string]string{"a": "", "b": "20"}
	if !maps.Equal(smallest, want) {
		t.Errorf("smallest = %v, want %v", smallest, want)
	}
	if row["a"] != "hello" {
		t.Error("shrinkRow modified the caller's row")
	}
}

// TestShrinkRow_StopsWhenACandidateCannotRun: a canceled run ends the loop at
// the current row instead of counting every remaining candidate.
func TestShrinkRow_StopsWhenACandidateCannotRun(t *testing.T) {
	t.Parallel()
	vars := []generator.Var{{Name: "n", Kind: generator.Int, Min: 0, Max: 100}}
	row := map[string]string{"n": "90"}
	smallest, runs, capped := shrinkRow(vars, row, maxShrinkRuns, func(map[string]string) (bool, bool) { return false, false })
	if runs != 1 || capped || smallest["n"] != "90" {
		t.Errorf("got %v after %d runs (capped %v), want the original after 1", smallest, runs, capped)
	}
}

// TestShrink_CandidateRunsAreNamedAfterTheirRow: ${scenario} in a candidate run
// names the row it runs with, not the generated instance it is shrinking, so
// per-scenario outputs keyed on the name are not overwritten by candidates.
func TestShrink_CandidateRunsAreNamedAfterTheirRow(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("uses a POSIX shell test")
	}
	dir := t.TempDir()
	failed := runForall(t, `
version: "1"
suite: {name: shrink}
scenarios:
  - name: logs its name
    forall:
      vars: {n: {type: int, min: 0, max: 1000}}
      runs: 3
    steps:
      - run: {shell: true, command: "echo '${scenario}' >> `+dir+`/names.txt; test ${n} -lt 37"}
      - assert: {exit_code: 0}
`)
	data, err := os.ReadFile(filepath.Join(dir, "names.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "logs its name [n=37]") {
		t.Errorf("candidate runs did not use their own row in ${scenario}:\n%s", data)
	}
	for _, sc := range failed {
		if strings.Count(string(data), sc.Name+"\n") != 1 {
			t.Errorf("%q ran more than once under its own name:\n%s", sc.Name, data)
		}
	}
}
