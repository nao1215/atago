package report

import (
	"strings"
	"testing"
	"time"

	"github.com/nao1215/atago/internal/engine"
	"github.com/nao1215/atago/internal/runner"
	"github.com/nao1215/atago/internal/spec"
)

func TestStepTimingsPreserveWaits(t *testing.T) {
	t.Parallel()
	steps := []engine.StepResult{{Index: 2, Kind: spec.StepPTY, Duration: 1500 * time.Microsecond, Run: &runner.Result{ScreenWaits: []runner.ScreenWait{{Action: "session[0]", Record: "ready", Duration: 250 * time.Microsecond, Matched: true}}}}}
	res := &engine.SuiteResult{Suite: "timings", Status: engine.StatusPassed, Scenarios: []engine.ScenarioResult{{Name: "s", Status: engine.StatusPassed, Steps: steps}}}
	report := buildJSON(res, false, false)
	if report.Scenarios[0].Steps[0].DurationMS != 1.5 || report.Scenarios[0].Steps[0].Waits[0].DurationMS != 0.25 {
		t.Fatalf("%+v", report)
	}
	junit := buildJUnit([]*engine.SuiteResult{res}, false, false, nil, "")
	if !strings.Contains(junit.Suites[0].Testcases[0].SystemOut, `"record":"ready"`) {
		t.Fatal(junit)
	}
}
