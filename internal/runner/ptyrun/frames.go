package ptyrun

import (
	"context"
	"fmt"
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
	least, most := si.FrameBounds(window)
	// The observer stops recording once it has seen enough to decide: the
	// minimum, or one frame past the maximum.
	limit := max(least, most+1)
	// One deadline ends both the recording and the wait, so a frame cannot
	// arrive after the recorder stopped but before the wait gave up.
	deadline := time.Now().Add(window)
	o := &frameObserver{selective: si.Where != nil, region: region, end: deadline, seen: map[[32]byte]bool{}, limit: limit}
	g.mu.Lock()
	o.virtual = make(map[virtualFrame]bool)
	if g.screen != nil {
		for key := range g.virtualFrames(g.screen()) {
			o.virtual[key] = true
		}
	}
	g.observer = o
	g.mu.Unlock()
	timer := time.NewTimer(time.Until(deadline))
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
	if !completed || spill != "" || frames < least || most >= 0 && frames > most {
		cr := &assert.CheckResult{Desc: "pty image frames", Expected: frameBoundsLabel(least, most, window), Actual: framesActual(frames, limit, window), Hint: spill}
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

// frameBoundsLabel names the distinct-frame count a window has to produce.
func frameBoundsLabel(least, most int, window time.Duration) string {
	switch {
	case most < 0:
		return fmt.Sprintf("at least %d distinct frames over %s", least, window)
	case least == 0:
		return fmt.Sprintf("at most %d distinct frames over %s", most, window)
	default:
		return fmt.Sprintf("%d to %d distinct frames over %s", least, most, window)
	}
}

// framesActual describes the frames seen. The observer stops recording at
// limit, so a count that reached it is only a lower bound.
func framesActual(frames, limit int, window time.Duration) string {
	if frames >= limit {
		return fmt.Sprintf("at least %d distinct frames (recording stops there)", frames)
	}
	return fmt.Sprintf("%d distinct frames (%.3f fps)", frames, float64(frames)/window.Seconds())
}
