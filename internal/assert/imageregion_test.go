package assert

import (
	"strings"
	"testing"

	"github.com/nao1215/atago/internal/runner"
	"github.com/nao1215/atago/internal/spec"
)

func TestImageRegionBorder(t *testing.T) {
	t.Parallel()
	var cells [][]runner.ScreenCell
	for _, s := range []string{"+-------+", "|Photos |", "|       |", "+-------+"} {
		var row []runner.ScreenCell
		for _, r := range s {
			row = append(row, runner.ScreenCell{Content: string(r)})
		}
		cells = append(cells, row)
	}
	region := &spec.ImageRegion{Contains: "Photos"}
	r, err := ResolveImageRegion(region, cells)
	if err != nil || r.Row != 2 || r.Col != 2 || r.Rows != 2 || r.Cols != 7 {
		t.Fatalf("%+v %v", r, err)
	}
	im := runner.TerminalImage{Placed: true, Row: 3, Col: 2, Rows: 1, Cols: 7}
	if cr := CheckImageRegion(region, cells, []runner.TerminalImage{im}); !cr.OK {
		t.Fatal(cr)
	}
	im.Cols++
	if cr := CheckImageRegion(region, cells, []runner.TerminalImage{im}); cr.OK || !strings.Contains(cr.Hint, "spills") {
		t.Fatal(cr)
	}
	cells[2][1].Content = "Photos"
	if _, err := ResolveImageRegion(region, cells); err == nil {
		t.Fatal("ambiguous label passed")
	}
}

func TestImageRegionWideCharacters(t *testing.T) {
	t.Parallel()
	var cells [][]runner.ScreenCell
	for _, line := range []string{"+------+", "|写真  |", "|      |", "+------+"} {
		var row []runner.ScreenCell
		for _, r := range line {
			row = append(row, runner.ScreenCell{Content: string(r)})
		}
		cells = append(cells, row)
	}
	r, err := ResolveImageRegion(&spec.ImageRegion{Contains: "写真"}, cells)
	if err != nil || r.Row != 2 || r.Col != 2 || r.Rows != 2 || r.Cols != 6 {
		t.Fatalf("region=%+v error=%v", r, err)
	}
}
