package ptyrun

import (
	"context"
	"fmt"
	"time"

	"github.com/nao1215/atago/internal/assert"
	"github.com/nao1215/atago/internal/runner"
	"github.com/nao1215/atago/internal/spec"
)

func (d *sessionDriver) timedScreen(ctx context.Context, action string, es *spec.PTYExpectScreen) *sessionOutcome {
	start := time.Now()
	out := d.waitExpectScreen(ctx, es)
	d.waits = append(d.waits, runner.ScreenWait{Action: action, Record: es.Record, Duration: time.Since(start), Matched: out == nil})
	if out != nil {
		if out.res == nil {
			out.res = &runner.Result{Command: d.p.Command, IsPTY: true, Duration: time.Since(d.start)}
		}
		out.res.ScreenWaits = d.waits
	}
	return out
}

func (d *sessionDriver) repeat(ctx context.Context, index int, r *spec.PTYRepeat) *sessionOutcome {
	limit := 0
	if r.Count != nil {
		limit = *r.Count
	} else if r.MaxCount != nil {
		limit = *r.MaxCount
	}
	for iteration := 1; iteration <= limit; iteration++ {
		if r.Until != nil && d.checkScreen(&spec.PTYExpectScreen{ScreenAssert: *r.Until}).OK {
			return nil
		}
		if out := d.repeatBody(ctx, index, iteration, r.Steps); out != nil {
			return out
		}
	}
	if r.Until != nil {
		cr := d.checkScreen(&spec.PTYExpectScreen{ScreenAssert: *r.Until})
		if !cr.OK {
			cr.Desc = fmt.Sprintf("session[%d] repeat iteration %d: until condition not reached", index, limit)
			return d.abort(&ExpectFailure{Check: cr})
		}
	}
	return nil
}

func (d *sessionDriver) repeatBody(ctx context.Context, index, iteration int, steps []spec.PTYRepeatStep) *sessionOutcome {
	for i, a := range steps {
		label := fmt.Sprintf("session[%d] repeat iteration %d steps[%d]", index, iteration, i)
		var out *sessionOutcome
		if ctx.Err() != nil {
			if ctx.Err() == context.Canceled {
				return d.canceled(ctx)
			}
			return d.abort(&ExpectFailure{Check: &assert.CheckResult{Desc: label, Hint: "session timeout during repeat"}})
		}
		if a.Send != nil {
			out = d.send(ctx, i, a.Send)
		} else if a.ExpectScreen != nil {
			out = d.timedScreen(ctx, label, a.ExpectScreen)
		}
		if out != nil {
			if out.ef != nil && out.ef.Check != nil {
				out.ef.Check.Desc = label + ": " + out.ef.Check.Desc
			}
			if out.err != nil {
				out.err = fmt.Errorf("%s: %w", label, out.err)
			}
			return out
		}
	}
	return nil
}
