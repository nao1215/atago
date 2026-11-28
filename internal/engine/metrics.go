package engine

import (
	"context"
	"fmt"
	"runtime"
	"time"

	"github.com/nao1215/atago/internal/assert"
	"github.com/nao1215/atago/internal/spec"
)

func stepRSS(step *spec.Step) *int64 {
	if step.Run != nil {
		return step.Run.MaxRSS
	}
	if step.PTY != nil {
		return step.PTY.MaxRSS
	}
	return nil
}

func (x *scenarioRun) execStep(ctx context.Context, steps []spec.Step, i int, step *spec.Step, beforeAttempt func()) (StepResult, Status, bool) {
	start := time.Now()
	sr, status, violation := x.execStepBody(ctx, steps, i, step, beforeAttempt)
	sr.Duration = time.Since(start)
	if !checkStepRSS(step, &sr) && status == StatusPassed {
		status = StatusFailed
	}
	return sr, status, violation
}

func checkStepRSS(step *spec.Step, sr *StepResult) bool {
	if bound := stepRSS(step); bound != nil && sr.Run != nil {
		if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
			sr.SkipReason = "max_rss skipped: kernel peak RSS collection is implemented only on Linux and macOS"
		} else {
			ck := &assert.CheckResult{OK: sr.Run.PeakRSS > 0 && sr.Run.PeakRSS <= *bound, Desc: "assert peak RSS", Expected: fmt.Sprintf("at most %d bytes", *bound), Actual: fmt.Sprintf("%d bytes", sr.Run.PeakRSS)}
			if sr.Run.PeakRSS == 0 {
				ck.Hint = "the OS did not provide peak RSS for this process"
			}
			sr.Checks = append(sr.Checks, ck)
			return ck.OK
		}
	}
	return true
}
