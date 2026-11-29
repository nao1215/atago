package ptyrun

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/nao1215/atago/internal/assert"
	"github.com/nao1215/atago/internal/spec"
)

func (d *sessionDriver) waitFrames(ctx context.Context, es *spec.PTYExpectScreen) *sessionOutcome {
	ctx, cancel := sessionWaitContext(ctx, es.Timeout)
	defer cancel()
	si := es.Images
	window := parsePositiveDuration(si.Window)
	g := d.term.graphics
	if g == nil {
		return d.abort(&ExpectFailure{Check: &assert.CheckResult{Desc: "pty image frames", Hint: "graphics must be enabled to observe frames"}})
	}
	_, cells := d.term.currentScreen()
	regionSpec := si.Within
	if si.Where != nil {
		regionSpec = si.Where
	}
	region, err := assert.ResolveImageRegion(regionSpec, cells)
	if err != nil {
		return d.abort(&ExpectFailure{Check: &assert.CheckResult{Desc: "pty image frames", Hint: err.Error()}})
	}
	limit := 1
	if si.MinFrames != nil {
		limit = *si.MinFrames
	}
	if si.MinFPS != nil {
		limit = max(limit, int(math.Ceil(*si.MinFPS*window.Seconds())))
	}
	o := &frameObserver{selective: si.Where != nil, region: region, end: time.Now().Add(window), seen: map[[32]byte]bool{}, limit: limit}
	g.mu.Lock()
	o.virtual = make(map[virtualFrame]bool)
	if g.screen != nil {
		for key := range g.virtualFrames(g.screen()) {
			o.virtual[key] = true
		}
	}
	g.observer = o
	g.mu.Unlock()
	timer := time.NewTimer(window)
	defer timer.Stop()
	completed := false
	select {
	case <-timer.C:
		completed = true
	case <-ctx.Done():
	}
	g.mu.Lock()
	g.observer = nil
	frames, spill := len(o.seen), o.spill
	g.mu.Unlock()
	if !completed || spill != "" || frames < limit {
		cr := &assert.CheckResult{Desc: "pty image frames", Expected: fmt.Sprintf("at least %d distinct frames over %s", limit, window), Actual: fmt.Sprintf("%d distinct frames (%.3f fps)", frames, float64(frames)/window.Seconds()), Hint: spill}
		if !completed {
			cr.Hint = "observation window interrupted before it completed"
		}
		if ctx.Err() == context.Canceled {
			return d.canceled(ctx)
		}
		return d.abort(&ExpectFailure{Check: cr})
	}
	cr := d.checkScreen(es)
	if !cr.OK {
		return d.abort(&ExpectFailure{Check: cr})
	}
	return nil
}
