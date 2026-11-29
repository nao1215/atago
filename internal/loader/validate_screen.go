package loader

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/nao1215/atago/internal/diag"
	"github.com/nao1215/atago/internal/spec"
)

// validateScreen checks a rendered-screen assertion: the stream matchers it
// shares with stdout/stderr, plus the attribute entries (#382).
func validateScreen(add addFunc, where string, sa *spec.ScreenAssert) {
	if sa == nil {
		return
	}
	// A screen assert may consist of attribute entries ALONE — "the error line is
	// red" is a complete claim — so the stream half is only checked when the
	// author wrote one.
	// A count bound also belongs to the stream half, so an attrs-only assert that
	// carries one must still be checked — otherwise the bound is silently
	// ignored, which is worse than rejecting it.
	if len(sa.SetMatchers()) > 0 || sa.HasCount() || (len(sa.Attrs) == 0 && sa.Images == nil && len(sa.Geometry) == 0) {
		validateStream(add, where, &sa.StreamAssert)
	}
	for i, g := range sa.Geometry {
		validateScreenGeometry(add, fmt.Sprintf("%s.geometry[%d]", where, i), g)
	}
	for i := range sa.Attrs {
		validateScreenAttr(add, fmt.Sprintf("%s.attrs[%d]", where, i), &sa.Attrs[i])
	}
	if sa.Images != nil {
		validateScreenImages(add, where+".images", sa.Images)
	}
}

func validateScreenImages(add addFunc, where string, si *spec.ScreenImages) {
	if si.Count == nil && si.MinCount == nil && len(si.Contains) == 0 && si.Within == nil && si.Where == nil && si.MinFrames == nil && si.MinFPS == nil && len(si.Regions) == 0 {
		add(diag.ChooseAtLeastOne, "%s needs at least one of count/min_count/contains", where)
	}
	validateImageRegion(add, where, si)
	for i, r := range si.Regions {
		rw := fmt.Sprintf("%s.regions[%d]", where, i)
		validateScreenPattern(add, rw+".after", r.After)
		validateScreenPattern(add, rw+".before", r.Before)
		if r.MinCount < 1 {
			add(diag.OutOfRange, "%s.min_count must be positive", rw)
		}
	}
	for _, c := range []struct {
		name string
		v    *int
	}{{"count", si.Count}, {"min_count", si.MinCount}} {
		if c.v != nil && *c.v < 0 {
			add(diag.NegativeValue, "%s.%s must be >= 0 (got %d)", where, c.name, *c.v)
		}
	}
	if si.Count != nil && si.MinCount != nil {
		add(diag.ExclusiveKeys, "%s: set count or min_count, not both", where)
	}
	for i := range si.Contains {
		ew := fmt.Sprintf("%s.contains[%d]", where, i)
		im := si.Contains[i].ImageAssert(ew)
		if im.Width == nil && im.Height == nil && im.MinWidth == nil && im.MaxWidth == nil &&
			im.MinHeight == nil && im.MaxHeight == nil && im.Alpha == nil && im.SimilarTo == "" {
			add(diag.ChooseAtLeastOne, "%s must set at least one of width/height/min_width/max_width/min_height/max_height/alpha/similar_to", ew)
			continue
		}
		validateImage(add, ew, im)
	}
}

func validateScreenAttr(add addFunc, where string, a *spec.ScreenAttr) {
	if a.Text == "" {
		add(diag.RequiredKey, "%s.text is required (the substring whose cells are checked)", where)
	}
	if !a.HasAttribute() {
		add(diag.ChooseAtLeastOne, "%s needs at least one of fg/bg/bold/italic/underline/reverse/blink; naming text alone asserts nothing", where)
	}
	if a.Row < 0 {
		add(diag.OutOfRange, "%s.row must be a 1-based screen row", where)
	}
	validateScreenColor(add, where+".fg", a.FG)
	validateScreenColor(add, where+".bg", a.BG)
}

// validateScreenColor accepts an ANSI name, a 256-palette index, or `default`.
func validateScreenColor(add addFunc, where, value string) {
	if value == "" {
		return
	}
	if spec.ValidScreenColor(value) {
		return
	}
	// A number outside the palette is the most likely mistake, so say so
	// specifically rather than listing every name.
	if n, err := strconv.Atoi(strings.TrimSpace(value)); err == nil {
		add(diag.OutOfRange, "%s %d is outside the 256-color palette (0-255)", where, n)
		return
	}
	add(diag.BadFormat, "%s %q is not a color (use %s)", where, value, spec.ScreenColorNames())
}

func validateImageRegion(add addFunc, where string, si *spec.ScreenImages) {
	if si.Where != nil && si.Within != nil {
		add(diag.ExclusiveKeys, "%s: set where or within, not both", where)
	}
	region := si.Within
	regionKey := "within"
	if si.Where != nil {
		region = si.Where
		regionKey = "where"
	}
	if r := region; r != nil {
		if r.Contains != "" {
			if r.Row != 0 || r.Col != 0 || r.Rows != 0 || r.Cols != 0 {
				add(diag.ExclusiveKeys, "%s.%s: contains cannot combine with row/col/rows/cols", where, regionKey)
			}
		} else if r.Row < 1 || r.Col < 1 || r.Rows < 1 || r.Cols < 1 {
			add(diag.OutOfRange, "%s.%s needs positive row, col, rows, and cols, or contains", where, regionKey)
		}
	}
	temporal := si.MinFrames != nil || si.MinFPS != nil
	if temporal && si.Window == "" {
		add(diag.RequiredKey, "%s.window is required with min_frames/min_fps", where)
	}
	if si.Window != "" && !temporal {
		add(diag.RequiredKey, "%s.window needs min_frames or min_fps", where)
	}
	if temporal && si.Within == nil && si.Where == nil {
		add(diag.RequiredKey, "%s.where or within is required with min_frames/min_fps", where)
	}
	positiveDuration(add, where+".window", si.Window, "", "")
	validateFrameBudget(add, where, si)
	if si.MinFrames != nil && (*si.MinFrames < 1 || *si.MinFrames > 1000000) {
		add(diag.OutOfRange, "%s.min_frames must be between 1 and 1000000", where)
	}
	if si.MinFPS != nil && (*si.MinFPS <= 0 || math.IsNaN(*si.MinFPS) || math.IsInf(*si.MinFPS, 0)) {
		add(diag.OutOfRange, "%s.min_fps must be positive and finite", where)
	}
}

func validateFrameBudget(add addFunc, where string, si *spec.ScreenImages) {
	if si.MinFPS == nil {
		return
	}
	window, err := time.ParseDuration(si.Window)
	if err == nil && *si.MinFPS*window.Seconds() > 1000000 {
		add(diag.OutOfRange, "%s.min_fps times window must not require more than 1000000 distinct frames", where)
	}
}
