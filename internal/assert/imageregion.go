package assert

import (
	"fmt"
	"strings"

	"github.com/nao1215/atago/internal/runner"
	"github.com/nao1215/atago/internal/spec"
)

// ResolveImageRegion resolves a unique text label to the smallest enclosing box interior.
func ResolveImageRegion(r *spec.ImageRegion, cells [][]runner.ScreenCell) (spec.ImageRegion, error) {
	if r.Contains == "" {
		return *r, nil
	}
	cells = physicalCells(cells)
	row, col, err := regionLabel(r.Contains, cells)
	if err != nil {
		return spec.ImageRegion{}, err
	}
	var best spec.ImageRegion
	for top := 0; top <= row; top++ {
		for left := 0; left < col; left++ {
			if !cellIs(cells, top, left, "+┌╭╔") {
				continue
			}
			for right := col + 1; right < len(cells[top]); right++ {
				if !cellIs(cells, top, right, "+┐╮╗") {
					continue
				}
				for bottom := row + 1; bottom < len(cells); bottom++ {
					if !boxEdges(cells, top, left, bottom, right) {
						continue
					}
					candidate := spec.ImageRegion{Row: top + 2, Col: left + 2, Rows: bottom - top - 1, Cols: right - left - 1}
					if smallerRegion(candidate, best) {
						best = candidate
					}
				}
			}
		}
	}
	if best.Rows == 0 {
		return best, fmt.Errorf("region text %q has no enclosing rectangular border", r.Contains)
	}
	return best, nil
}

func cellIs(cells [][]runner.ScreenCell, row, col int, allowed string) bool {
	return row >= 0 && row < len(cells) && col >= 0 && col < len(cells[row]) && cells[row][col].Content != "" && strings.Contains(allowed, cells[row][col].Content)
}

func boxEdges(cells [][]runner.ScreenCell, top, left, bottom, right int) bool {
	if !cellIs(cells, bottom, left, "+└╰╚") || !cellIs(cells, bottom, right, "+┘╯╝") {
		return false
	}
	for y := top + 1; y < bottom; y++ {
		if !cellIs(cells, y, left, "|│║") || !cellIs(cells, y, right, "|│║") {
			return false
		}
	}
	for x := left + 1; x < right; x++ {
		if !cellIs(cells, bottom, x, "-─═") {
			return false
		}
	}
	return true
}

// ImageInside tests the full cell footprint, including partial pixel cells.
func ImageInside(r spec.ImageRegion, im runner.TerminalImage) bool {
	return im.Placed && im.Rows > 0 && im.Cols > 0 && im.Row >= r.Row && im.Col >= r.Col && im.Row-r.Row <= r.Rows-im.Rows && im.Col-r.Col <= r.Cols-im.Cols
}

// CheckImageRegion checks every placement and refuses unknown geometry.
func CheckImageRegion(region *spec.ImageRegion, cells [][]runner.ScreenCell, images []runner.TerminalImage) *CheckResult {
	if region == nil {
		return pass("assert image placement")
	}
	r, err := ResolveImageRegion(region, cells)
	if err != nil {
		return &CheckResult{Desc: "assert image placement", Hint: err.Error()}
	}
	for i, im := range images {
		if !ImageInside(r, im) {
			return &CheckResult{Desc: "assert image placement", Expected: fmt.Sprintf("inside row %d col %d rows %d cols %d", r.Row, r.Col, r.Rows, r.Cols), Actual: fmt.Sprintf("image %d: row %d col %d rows %d cols %d (placed=%t)", i+1, im.Row, im.Col, im.Rows, im.Cols, im.Placed), Hint: "image spills outside the region or has no supported placement"}
		}
	}
	return pass("assert image placement")
}

func regionLabel(textLabel string, cells [][]runner.ScreenCell) (int, int, error) {
	row, col := -1, -1
	for y, line := range cells {
		var text strings.Builder
		offsets := make([]int, 0, len(line))
		for x, c := range line {
			for range len(c.Content) {
				offsets = append(offsets, x)
			}
			text.WriteString(c.Content)
		}
		s := text.String()
		if at := strings.Index(s, textLabel); at >= 0 {
			if row >= 0 || strings.Contains(s[at+len(textLabel):], textLabel) {
				return -1, -1, fmt.Errorf("region text %q is ambiguous", textLabel)
			}
			row, col = y, offsets[at]
		}
	}
	if row < 0 {
		return -1, -1, fmt.Errorf("region text %q was not found", textLabel)
	}
	return row, col, nil
}

func smallerRegion(candidate, best spec.ImageRegion) bool {
	return best.Rows == 0 || candidate.Rows*candidate.Cols < best.Rows*best.Cols
}

// ImageOverlaps tests whether any part of a placement reaches the region.
func ImageOverlaps(r spec.ImageRegion, im runner.TerminalImage) bool {
	return !im.Placed || (im.Row-r.Row < r.Rows && r.Row-im.Row < im.Rows && im.Col-r.Col < r.Cols && r.Col-im.Col < im.Cols)
}

// ImagesInRegion selects overlapping pictures, retaining unknown placements so they fail explicitly.
func ImagesInRegion(r spec.ImageRegion, images []runner.TerminalImage) []runner.TerminalImage {
	var out []runner.TerminalImage
	for _, im := range images {
		if ImageOverlaps(r, im) {
			out = append(out, im)
		}
	}
	return out
}

func physicalCells(cells [][]runner.ScreenCell) [][]runner.ScreenCell {
	out := make([][]runner.ScreenCell, len(cells))
	for y, row := range cells {
		for _, cell := range row {
			out[y] = append(out[y], cell)
			width := cell.Width
			if width == 0 {
				width = displayWidth(cell.Content)
			}
			for n := 1; n < width; n++ {
				out[y] = append(out[y], runner.ScreenCell{})
			}
		}
	}
	return out
}
