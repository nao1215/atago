package report

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/nao1215/atago/internal/assert"
	"github.com/nao1215/atago/internal/diag"
	"github.com/nao1215/atago/internal/engine"
	"github.com/nao1215/atago/internal/runner"
	"github.com/nao1215/atago/internal/spec"
)

func TestWarningSummary(t *testing.T) {
	t.Parallel()
	if got := WarningSummary(nil); got != "" {
		t.Errorf("no warnings: got %q, want nothing", got)
	}
	ws := []Warning{
		{Code: diag.WeakMatcher}, {Code: diag.DeprecatedKey}, {Code: diag.DeprecatedKey},
	}
	want := fmt.Sprintf("warnings: 3 (%s: 2, %s: 1)", diag.DeprecatedKey, diag.WeakMatcher)
	if got := WarningSummary(ws); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// The gha annotation titles each warning by its own code: a weak matcher is
// not a deprecated key, and calling it one sends the author looking for a
// rename that does not exist.
func TestGHAWarning_TitleFollowsTheCode(t *testing.T) {
	t.Parallel()
	tests := []struct {
		wn   Warning
		want string
	}{
		{
			Warning{Code: diag.DeprecatedKey, File: "a.atago.yaml", Line: 6, Col: 19, Message: `"file" is deprecated; use "path" instead`},
			"::warning file=a.atago.yaml,line=6,col=19,title=ATG2109 deprecated key::\"file\" is deprecated; use \"path\" instead\n",
		},
		{
			Warning{Code: diag.WeakMatcher, File: "b.atago.yaml", Line: 9, Col: 25, Message: "rows is never empty (nothing returned reads as [])"},
			"::warning file=b.atago.yaml,line=9,col=25,title=ATG2110 weak matcher::rows is never empty (nothing returned reads as [])\n",
		},
	}
	for _, tt := range tests {
		if got := GHAWarning(tt.wn); got != tt.want {
			t.Errorf("%s:\n got %q\nwant %q", tt.wn.Code, got, tt.want)
		}
	}
	// Every warning code gets a title of its own, never another code's label.
	for _, e := range diag.All() {
		if !e.Warning {
			continue
		}
		got := GHAWarning(Warning{Code: e.Code, File: "x", Line: 1, Col: 1, Message: "m"})
		if want := ",title=" + e.Code.String() + " " + e.Label + "::"; !strings.Contains(got, want) {
			t.Errorf("%s: got %q, want the title %q", e.Code, got, want)
		}
	}
}

func TestWarningsOnStderr_OnlyGHAKeepsThemInTheReport(t *testing.T) {
	t.Parallel()
	for _, f := range AllFormats() {
		if got, want := WarningsOnStderr(f), f != FormatGHA; got != want {
			t.Errorf("%s: WarningsOnStderr = %v, want %v", f, got, want)
		}
	}
}

func warnedResults() []*engine.SuiteResult {
	res := failedExitResults("w.atago.yaml", nil, nil)
	res[0].Deprecations = []spec.DeprecatedUse{{Code: diag.DeprecatedKey, File: "w.atago.yaml", Line: 3, Col: 5, Old: "file", New: "path"}}
	return res
}

func TestWarnings_EachFormatCarriesThemOnce(t *testing.T) {
	t.Parallel()
	var b bytes.Buffer
	if err := Render(&b, FormatTAP, warnedResults()); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(b.String(), "ATG2109") {
		t.Errorf("tap carries the warning as a comment; the stderr line is its one copy:\n%s", b.String())
	}
	b.Reset()
	if err := Render(&b, FormatGHA, warnedResults()); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(b.String(), "::notice title=atago warnings::warnings: 1 (ATG2109: 1)\n") {
		t.Errorf("gha has no warning summary notice:\n%s", b.String())
	}
	b.Reset()
	if err := Render(&b, FormatGHA, failedExitResults("w.atago.yaml", nil, nil)); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(b.String(), "atago warnings") {
		t.Errorf("gha printed a warning summary for a run without warnings:\n%s", b.String())
	}
}

// twoChecksResults is one failed scenario with two failing checks.
func twoChecksResults() []*engine.SuiteResult {
	res := failedExitResults("", nil, nil)
	steps := res[0].Scenarios[0].Steps
	steps[1].Checks = append(steps[1].Checks, &assert.CheckResult{OK: false, Target: "stdout", Desc: "assert stdout contains x"})
	return res
}

func TestConsole_SummaryCountsFailedChecks(t *testing.T) {
	t.Parallel()
	var b bytes.Buffer
	if err := Render(&b, FormatConsole, twoChecksResults()); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(b.String(), "FAILED  1 scenario (2 failed checks): 0 passed, 1 failed,") {
		t.Errorf("summary does not count the failed checks:\n%s", b.String())
	}
	// One check per failed scenario repeats the count, so the line keeps its
	// usual shape.
	b.Reset()
	if err := Render(&b, FormatConsole, failedExitResults("", nil, nil)); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(b.String(), "failed check") {
		t.Errorf("summary names a check count equal to the failed scenarios:\n%s", b.String())
	}
	// The machine summaries stay as they were.
	b.Reset()
	if err := Render(&b, FormatGHA, twoChecksResults()); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(b.String(), "failed check") {
		t.Errorf("gha summary changed:\n%s", b.String())
	}
}

// earlierExitResults: step 1 builds and exits 2 with nobody checking, step 2
// runs the result, and step 3 asserts on its stdout and fails.
func earlierExitResults(stderr []byte) []*engine.SuiteResult {
	return []*engine.SuiteResult{{
		Suite: "s", Status: engine.StatusFailed, Duration: time.Millisecond,
		Scenarios: []engine.ScenarioResult{{Name: "uses the build", Status: engine.StatusFailed, Steps: []engine.StepResult{
			{Index: 1, Kind: "run", Run: &runner.Result{Command: "make build", ExitCode: 2, Stderr: stderr}},
			{Index: 2, Kind: "run", Run: &runner.Result{Command: "./bin/tool", ExitCode: 0, Stdout: []byte("nothing\n")}},
			{Index: 3, Kind: "assert", Checks: []*assert.CheckResult{{OK: false, Target: "stdout", Desc: `assert stdout contains "ok"`, Expected: "ok", Actual: "nothing"}}},
		}}},
	}}
}

func TestEarlierExit_ConsoleNamesTheStepAndItsStderr(t *testing.T) {
	t.Parallel()
	var b bytes.Buffer
	if err := Render(&b, FormatConsole, earlierExitResults([]byte("cc: error: no input files\n"))); err != nil {
		t.Fatal(err)
	}
	out := b.String()
	for _, want := range []string{
		"\nEarlier step:\n  step 1 (run) exited with code 2, and no exit_code assertion checks it\n",
		"  Command: make build\n",
		"  Stderr:\n    cc: error: no input files\n",
		"  Run with --verbose to see the output of every step.\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("console lacks %q:\n%s", want, out)
		}
	}
}

func TestEarlierExit_MachineFormatsCarryTheNote(t *testing.T) {
	t.Parallel()
	for _, f := range []Format{FormatJUnit, FormatTAP, FormatGHA} {
		var b bytes.Buffer
		if err := Render(&b, f, earlierExitResults([]byte("cc: error: no input files\n"))); err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{"step 1 (run) exited with code 2", "cc: error: no input files", "--verbose"} {
			if !strings.Contains(b.String(), want) {
				t.Errorf("%s lacks %q:\n%s", f, want, b.String())
			}
		}
	}
	// The JSON report keeps its schema: the note is for human readers.
	var b bytes.Buffer
	if err := Render(&b, FormatJSON, earlierExitResults([]byte("x\n"))); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(b.String(), "Earlier step") {
		t.Errorf("json carries the note:\n%s", b.String())
	}
}

func TestEarlierExit_NotWhenTheExitIsChecked(t *testing.T) {
	t.Parallel()
	res := earlierExitResults([]byte("boom\n"))
	steps := res[0].Scenarios[0].Steps
	// An exit_code check on step 1, passing (exit_code: 2 was expected).
	checked := append([]engine.StepResult{steps[0], {Index: 2, Kind: "assert", Checks: []*assert.CheckResult{{OK: true, Target: "exit_code"}}}}, steps[1:]...)
	res[0].Scenarios[0].Steps = checked
	var b bytes.Buffer
	if err := Render(&b, FormatConsole, res); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(b.String(), "Earlier step") {
		t.Errorf("a checked exit got the note:\n%s", b.String())
	}
	// An exit_code check after a later run is about that run, not step 1.
	res = earlierExitResults([]byte("boom\n"))
	res[0].Scenarios[0].Steps[2].Checks = append(res[0].Scenarios[0].Steps[2].Checks, &assert.CheckResult{OK: true, Target: "exit_code"})
	b.Reset()
	if err := Render(&b, FormatConsole, res); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(b.String(), "Earlier step") {
		t.Errorf("an exit_code check on a later run hid step 1's exit:\n%s", b.String())
	}
}

func TestEarlierExit_TailIsBounded(t *testing.T) {
	t.Parallel()
	var long bytes.Buffer
	for i := 1; i <= 30; i++ {
		fmt.Fprintf(&long, "line %d\n", i)
	}
	var b bytes.Buffer
	if err := Render(&b, FormatConsole, earlierExitResults(long.Bytes())); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(b.String(), "Stderr (last 10 of 30 lines):") || strings.Contains(b.String(), "line 20\n") {
		t.Errorf("tail is not bounded to 10 lines:\n%s", b.String())
	}

	// Ten very long lines: the byte cap applies, on a rune boundary.
	wide := strings.Repeat(strings.Repeat("é", 300)+"\n", 10)
	tail, _, _, cut := boundedTail([]byte(wide))
	if !cut || len(tail) > earlierTailBytes || !utf8.ValidString(tail) {
		t.Errorf("byte cap: cut=%v len=%d valid=%v", cut, len(tail), utf8.ValidString(tail))
	}
}
