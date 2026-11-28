package report

import (
	"encoding/json"

	"github.com/nao1215/atago/internal/engine"
	"github.com/nao1215/atago/internal/spec"
)

type jsonStep struct {
	Index      int              `json:"index"`
	Kind       string           `json:"kind"`
	DurationMS float64          `json:"duration_ms"`
	PeakRSS    int64            `json:"peak_rss,omitempty"`
	SkipReason string           `json:"skip_reason,omitempty"`
	Waits      []jsonScreenWait `json:"waits,omitempty"`
}

type jsonScreenWait struct {
	Action     string  `json:"action"`
	Record     string  `json:"record,omitempty"`
	DurationMS float64 `json:"duration_ms"`
	Matched    bool    `json:"matched"`
}

func stepTimings(steps []engine.StepResult) []jsonStep {
	var out []jsonStep
	for _, s := range steps {
		if s.Kind != spec.StepRun && s.Kind != spec.StepHTTP && s.Kind != spec.StepPTY {
			continue
		}
		item := jsonStep{Index: s.Index, Kind: string(s.Kind), DurationMS: float64(s.Duration) / 1e6, SkipReason: s.SkipReason}
		if s.Run != nil {
			item.PeakRSS = s.Run.PeakRSS
			for _, w := range s.Run.ScreenWaits {
				item.Waits = append(item.Waits, jsonScreenWait{Action: w.Action, Record: w.Record, DurationMS: float64(w.Duration) / 1e6, Matched: w.Matched})
			}
		}
		out = append(out, item)
	}
	return out
}

type junitTimings struct {
	Steps         []jsonStep `json:"steps,omitempty"`
	SetupSteps    []jsonStep `json:"setup_steps,omitempty"`
	TeardownSteps []jsonStep `json:"teardown_steps,omitempty"`
}

func timingText(steps, teardown []engine.StepResult, setup bool) string {
	out := junitTimings{Steps: stepTimings(steps), TeardownSteps: stepTimings(teardown)}
	if len(out.Steps) == 0 && len(out.TeardownSteps) == 0 {
		return ""
	}
	if setup {
		out.SetupSteps, out.Steps = out.Steps, nil
	}
	b, err := json.Marshal(out)
	if err != nil {
		return ""
	}
	return string(b)
}
