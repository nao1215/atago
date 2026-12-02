package assert

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/nao1215/atago/internal/runner"
	"github.com/nao1215/atago/internal/spec"
)

// screenMatch stores byte boundaries and actual cell coordinates together:
// regex offsets alone cannot distinguish one wide grapheme from several cells.
type screenMatch struct{ start, end int }

func measureScreen(m spec.ScreenMeasure, cells [][]runner.ScreenCell) (int, error) {
	if m.Value != nil {
		return *m.Value, nil
	}
	re, err := regexp.Compile(m.Matches)
	if err != nil {
		return 0, err
	}
	var matches []screenMatch
	for y, row := range cells {
		if m.Row > 0 && y+1 != m.Row {
			continue
		}
		text, starts, ends := screenRowCoordinates(row)
		for _, loc := range re.FindAllStringIndex(text, -1) {
			start, ok1 := starts[loc[0]]
			end, ok2 := ends[loc[1]]
			if loc[0] == loc[1] || !ok1 || !ok2 {
				return 0, fmt.Errorf("/%s/ on row %d must match complete, nonempty graphemes", m.Matches, y+1)
			}
			matches = append(matches, screenMatch{start, end})
		}
	}
	n := m.Occurrence
	if n == 0 {
		if len(matches) != 1 {
			return 0, fmt.Errorf("/%s/ matched %d times; require one match or set occurrence", m.Matches, len(matches))
		}
		n = 1
	}
	if n < 1 || n > len(matches) {
		return 0, fmt.Errorf("/%s/ occurrence %d missing (%d matches)", m.Matches, n, len(matches))
	}
	found := matches[n-1]
	switch m.Measure {
	case "column":
		return found.start, nil
	case "end_column":
		return found.end, nil
	case "width":
		return found.end - found.start, nil
	default:
		return 0, fmt.Errorf("unknown screen measurement %q", m.Measure)
	}
}

func screenRowCoordinates(row []runner.ScreenCell) (string, map[int]int, map[int]int) {
	var text strings.Builder
	starts, ends := map[int]int{}, map[int]int{}
	col := 1
	for _, c := range row {
		if c.Col > 0 {
			col = c.Col
		}
		width := c.Width
		if width == 0 {
			width = displayWidth(c.Content)
		}
		if c.Content == "" {
			col += width
			continue
		}
		starts[text.Len()] = col
		text.WriteString(c.Content)
		col += width
		ends[text.Len()] = col
	}
	return text.String(), starts, ends
}

func checkScreenGeometry(checks []spec.ScreenGeometry, cells [][]runner.ScreenCell) *CheckResult {
	for _, g := range checks {
		left, err := measureScreen(g.Left, cells)
		if err != nil {
			return &CheckResult{Desc: "assert screen geometry", Hint: "left: " + err.Error()}
		}
		right, err := measureScreen(g.Right, cells)
		if err != nil {
			return &CheckResult{Desc: "assert screen geometry", Hint: "right: " + err.Error()}
		}
		ok := false
		switch g.Op {
		case "eq":
			ok = left == right
		case "lt":
			ok = left < right
		case "lte":
			ok = left <= right
		case "gt":
			ok = left > right
		case "gte":
			ok = left >= right
		}
		if !ok {
			return &CheckResult{Desc: "assert screen " + g.Describe(), Expected: g.Describe(), Hint: fmt.Sprintf("observed %d %s %d is false", left, g.Op, right)}
		}
	}
	return pass("assert screen geometry")
}

func checkScreenImageRegions(regions []spec.ScreenImageRegion, cells [][]runner.ScreenCell, images []runner.TerminalImage) *CheckResult {
	for _, region := range regions {
		if err := checkScreenImageBlocks(region, cells, images); err != nil {
			return &CheckResult{Desc: "assert screen image regions", Hint: err.Error()}
		}
	}
	return pass("assert screen image regions")
}

func checkScreenImageBlocks(r spec.ScreenImageRegion, cells [][]runner.ScreenCell, images []runner.TerminalImage) error {
	after, err := regexp.Compile(r.After)
	if err != nil {
		return err
	}
	before, err := regexp.Compile(r.Before)
	if err != nil {
		return err
	}
	rows := make([]string, len(cells))
	for y, row := range cells {
		var b strings.Builder
		for _, c := range row {
			b.WriteString(c.Content)
		}
		rows[y] = b.String()
	}
	starts := 0
	for top, row := range rows {
		if !after.MatchString(row) {
			continue
		}
		starts++
		bottom := top + 1
		for bottom < len(rows) && !before.MatchString(rows[bottom]) && !after.MatchString(rows[bottom]) {
			bottom++
		}
		if bottom == len(rows) {
			return fmt.Errorf("after /%s/ on row %d: no following /%s/ boundary", r.After, top+1, r.Before)
		}
		count, err := imagesInBlock(cells[top], top, bottom, images)
		if err != nil {
			return err
		}
		if count < r.MinCount {
			return fmt.Errorf("rows %d..%d after /%s/: got %d images, need at least %d", top+2, bottom, r.After, count, r.MinCount)
		}
		if r.MaxCount != nil && count > *r.MaxCount {
			return fmt.Errorf("rows %d..%d after /%s/: got %d images, allow at most %d", top+2, bottom, r.After, count, *r.MaxCount)
		}
	}
	if starts == 0 {
		return fmt.Errorf("no region starts matching /%s/", r.After)
	}
	return nil
}

// imagesInBlock counts the pictures wholly inside the block between the
// boundary rows top and bottom (0-based top, 1-based bottom), within the
// columns the top row spans.
func imagesInBlock(topRow []runner.ScreenCell, top, bottom int, images []runner.TerminalImage) (int, error) {
	_, _, ends := screenRowCoordinates(topRow)
	cols := 0
	for _, end := range ends {
		cols = max(cols, end-1)
	}
	count := 0
	for _, im := range images {
		if !im.Placed || im.Rows <= 0 || im.Cols <= 0 {
			return 0, errors.New("image has no supported placement in text-delimited region")
		}
		// Both boundary rows are excluded. A picture crossing either boundary
		// belongs to neither block, preventing reuse of one picture for two posts.
		if im.Col >= 1 && im.Col <= cols && im.Cols <= cols+1-im.Col && im.Row > top+1 && im.Row <= bottom && im.Rows <= bottom+1-im.Row {
			count++
		}
	}
	return count, nil
}
