package ptyrun

import (
	"testing"

	"github.com/nao1215/atago/internal/assert"
	"github.com/nao1215/atago/internal/runner"
	"github.com/nao1215/atago/internal/spec"
)

func TestScreenGeometryGraphemePlacement(t *testing.T) {
	t.Parallel()
	for _, cluster := range []string{"👨‍👩‍👧", "👍🏽", "🇯🇵", "☀️", "漢", "é"} {
		t.Run(cluster, func(t *testing.T) {
			t.Parallel()
			width := 2
			if cluster == "é" {
				width = 1
			}
			text, cells := renderScreenCells([]byte("│"+cluster+"│"), &spec.PTY{Rows: 3, Cols: 12}, nil)
			if cells[0][1].Col != 2 || cells[0][1].Width != width || cells[0][2].Col != 2+width {
				t.Fatalf("%q: %+v", text, cells[0])
			}
			sa := &spec.ScreenAssert{Geometry: []spec.ScreenGeometry{
				{Left: spec.ScreenMeasure{Matches: cluster, Measure: "width"}, Op: "eq", Right: spec.ScreenMeasure{Value: &width}},
				{Left: spec.ScreenMeasure{Matches: cluster, Measure: "end_column"}, Op: "eq", Right: spec.ScreenMeasure{Matches: "│", Occurrence: 2, Measure: "column"}},
			}}
			checks := assert.Check(&spec.Assert{Screen: sa}, &runner.Result{IsPTY: true, Screen: []byte(text), ScreenCells: cells}, assert.Env{})
			if !checks.OK {
				t.Fatalf("%+v", checks)
			}
		})
	}
}
