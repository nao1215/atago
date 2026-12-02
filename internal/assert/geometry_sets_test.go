package assert

import (
	"strings"
	"testing"

	"github.com/nao1215/atago/internal/runner"
	"github.com/nao1215/atago/internal/spec"
)

func TestJSONLinesAcrossCaptures(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name                     string
		pages                    []string
		orderPath, referencePath string
		reference                []string
		relation, hint           string
	}{
		{"different identity and time", []string{"{\"id\":1,\"at\":3}\r\n", "{\"id\":2,\"at\":2}"}, "$.at", "", []string{"{\"id\":2}\n{\"id\":1}"}, "equals", ""},
		{"duplicate across boundary", []string{"{\"id\":1}\n", "{\"id\":1.0}"}, "", "", nil, "", "lines 1 and 2"},
		{"order across boundary", []string{"{\"id\":2,\"at\":1}", "{\"id\":1,\"at\":2}"}, "$.at", "", nil, "", "out-of-order pair"},
		{"missing sort key", []string{"{\"id\":1}"}, "$.at", "", nil, "", "ordering: path"},
		{"many sort values", []string{"{\"id\":1,\"at\":[1,2]}"}, "$.at[*]", "", nil, "", "selected 2 values"},
		{"blank page line", []string{"{\"id\":1}\n\n", ""}, "", "", nil, "", "line 2 is not valid"},
		{"empty page", []string{"", "{\"id\":1}", ""}, "", "", nil, "", ""},
		{"empty reference", []string{"{\"id\":1}"}, "", "", []string{""}, "equals", "extra members"},
		{"different reference key", []string{"{\"id\":1}"}, "", "$.key", []string{"{\"key\":1.0}\n{\"key\":2}"}, "subset_of", ""},
		{"malformed reference", []string{"{\"id\":1}"}, "", "", []string{"{} {}"}, "equals", "reference set: line 1"},
		{"missing reference key", []string{"{\"id\":1}"}, "", "", []string{"{}"}, "equals", "selected 0 values"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			j := spec.JSONLinesAssert{From: tc.pages, Path: "$.id", Unique: true, Ordered: &spec.JSONLinesOrder{Path: tc.orderPath, Direction: "descending", Type: "number"}}
			if tc.reference != nil {
				j.Set = &spec.JSONLinesSet{JSONLines: tc.reference, Path: tc.referencePath, Relation: tc.relation}
			}
			got := checkJSONLines("stdout", []byte("ignored"), &j, Env{})
			if !got.OK && string(got.ArtifactActual) != joinJSONLines(tc.pages) {
				t.Fatalf("artifact is not the compared pages: %q", got.ArtifactActual)
			}
			if got.OK != (tc.hint == "") || !strings.Contains(got.Hint, tc.hint) {
				t.Fatalf("%+v", got)
			}
		})
	}
}

func TestScreenGeometryObservedCells(t *testing.T) {
	t.Parallel()
	cells := [][]runner.ScreenCell{{{Content: "│", Col: 1, Width: 1}, {Content: "👨‍👩‍👧", Col: 2, Width: 2}, {Content: "漢", Col: 4, Width: 2}, {Content: "│", Col: 6, Width: 1}}, {{Content: "│", Col: 6, Width: 1}}}
	for _, tc := range []struct {
		name, pattern, measure string
		row, occurrence, want  int
		hint                   string
	}{
		{"wide column", "漢", "column", 0, 0, 4, ""},
		{"cluster width", "👨‍👩‍👧", "width", 0, 0, 2, ""},
		{"span width", "👨‍👩‍👧漢", "width", 0, 0, 4, ""},
		{"exclusive end", "漢", "end_column", 0, 0, 6, ""},
		{"row selection", "│", "column", 2, 0, 6, ""},
		{"occurrence", "│", "column", 1, 2, 6, ""},
		{"ambiguous", "│", "column", 0, 0, 0, "matched 3 times"},
		{"missing", "missing", "width", 0, 0, 0, "matched 0 times"},
		{"missing occurrence", "漢", "width", 0, 2, 0, "occurrence 2 missing"},
		{"partial emoji", "👨", "width", 0, 0, 0, "complete, nonempty graphemes"},
		{"zero width match", "^", "width", 0, 0, 0, "complete, nonempty graphemes"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := measureScreen(spec.ScreenMeasure{Matches: tc.pattern, Measure: tc.measure, Row: tc.row, Occurrence: tc.occurrence}, cells)
			if tc.hint != "" {
				if err == nil || !strings.Contains(err.Error(), tc.hint) {
					t.Fatalf("got %d, %v", got, err)
				}
				return
			}
			if err != nil || got != tc.want {
				t.Fatalf("got %d, %v; want %d", got, err, tc.want)
			}
		})
	}
	// This deliberately differs from the Unicode width: the predicate must use
	// the emulator's observation, not silently recalculate the expected answer.
	observed := [][]runner.ScreenCell{{{Content: "漢", Col: 8, Width: 1}}}
	got, err := measureScreen(spec.ScreenMeasure{Matches: "漢", Measure: "width"}, observed)
	if err != nil || got != 1 {
		t.Fatalf("observed width: %d %v", got, err)
	}
	for _, op := range []string{"eq", "lt", "lte", "gt", "gte"} {
		g := spec.ScreenGeometry{Left: spec.ScreenMeasure{Matches: "漢", Measure: "end_column"}, Op: op, Right: spec.ScreenMeasure{Matches: "│", Row: 2, Measure: "column"}}
		result := checkScreenGeometry([]spec.ScreenGeometry{g}, cells)
		want := op == "eq" || op == "lte" || op == "gte"
		if result.OK != want {
			t.Fatalf("%s: %+v", op, result)
		}
	}
}

func TestScreenImagesPerBlock(t *testing.T) {
	t.Parallel()
	cells := [][]runner.ScreenCell{{{Content: "post 1"}}, {{Content: " "}}, {{Content: "post 2"}}, {{Content: " "}}, {{Content: "footer"}}}
	first := runner.TerminalImage{Placed: true, Row: 2, Col: 1, Rows: 1, Cols: 1}
	second := first
	second.Row = 4
	rule := spec.ScreenImageRegion{After: "^post", Before: "^footer", MinCount: 1}
	for _, tc := range []struct {
		name   string
		images []runner.TerminalImage
		rule   spec.ScreenImageRegion
		hint   string
	}{
		{"both blocks", []runner.TerminalImage{first, second}, rule, ""},
		{"one post missing", []runner.TerminalImage{first, first}, rule, "got 0 images"},
		{"no starts", []runner.TerminalImage{first, second}, spec.ScreenImageRegion{After: "absent", Before: "footer", MinCount: 1}, "no region starts"},
		{"missing end", []runner.TerminalImage{first, second}, spec.ScreenImageRegion{After: "post", Before: "absent", MinCount: 1}, "no following"},
		{"unknown placement", []runner.TerminalImage{{}}, rule, "no supported placement"},
		{"image on header", []runner.TerminalImage{{Placed: true, Row: 1, Col: 1, Rows: 1, Cols: 1}, second}, rule, "got 0 images"},
		{"offscreen image", []runner.TerminalImage{{Placed: true, Row: 2, Col: 100, Rows: 1, Cols: 1}, second}, rule, "got 0 images"},
		{"crosses boundary", []runner.TerminalImage{{Placed: true, Row: 2, Col: 1, Rows: 2, Cols: 1}, second}, rule, "got 0 images"},
		{"within max_count", []runner.TerminalImage{first, second}, spec.ScreenImageRegion{After: "^post", Before: "^footer", MinCount: 1, MaxCount: intp(1)}, ""},
		{"a block over max_count", []runner.TerminalImage{first, first, second}, spec.ScreenImageRegion{After: "^post", Before: "^footer", MinCount: 1, MaxCount: intp(1)}, "got 2 images, allow at most 1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := checkScreenImageBlocks(tc.rule, cells, tc.images)
			if tc.hint == "" {
				if err != nil {
					t.Fatal(err)
				}
			} else if err == nil || !strings.Contains(err.Error(), tc.hint) {
				t.Fatalf("%v", err)
			}
		})
	}
}
