package ptyrun

import (
	"image/color"
	"slices"
	"strconv"
	"strings"

	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"

	"github.com/nao1215/atago/internal/runner"
)

const kittyPlaceholderRune = '\U0010eeee'

func kittyPlaceholder(c *uv.Cell) *runner.KittyPlaceholder {
	if !strings.HasPrefix(c.Content, string(kittyPlaceholderRune)) || c.Style.Fg == nil {
		return nil
	}
	p := &runner.KittyPlaceholder{
		ID: kittyColorID(c.Style.Fg), PlacementID: kittyColorID(c.Style.UnderlineColor),
		Row: -1, Col: -1, HighByte: -1,
	}
	values := []*int{&p.Row, &p.Col, &p.HighByte}
	for i, r := range []rune(strings.TrimPrefix(c.Content, string(kittyPlaceholderRune))) {
		if i >= len(values) {
			break
		}
		v := slices.Index(kittyDiacritics[:], r)
		if v < 0 || (i == 2 && v > 255) {
			return nil
		}
		*values[i] = v
	}
	return p
}

// Palette indices encode IDs directly; RGB channels encode the low 24 bits.
// Quantizing RGB to a text palette here would silently select another image.
func kittyColorID(c color.Color) uint32 {
	switch v := c.(type) {
	case nil:
		return 0
	case ansi.BasicColor:
		return uint32(v)
	case ansi.IndexedColor:
		return uint32(v)
	default:
		r, g, b, _ := c.RGBA()
		return (r>>8)<<16 | (g>>8)<<8 | b>>8
	}
}

func kittyPlacementID(keys map[string]string) uint32 {
	n, _ := strconv.ParseUint(keys["p"], 10, 32)
	return uint32(n)
}

type placeholderPoint struct {
	row, col int // visible screen coordinates, one-based
	source   runner.KittyPlaceholder
}

type placeholderKey struct {
	id, placement uint32
	row, col      int // source origin, which can be outside the visible screen
}

type placeholderFootprint struct {
	key    placeholderKey
	points []placeholderPoint
}

// Resolve omissions left-to-right, then group cells by their inferred origin.
// When a whole run omits coordinates, continue the aligned run above it. This
// fallback also handles clients that draw rectangular blocks without marks.
func placeholderFootprints(cells [][]runner.ScreenCell) []placeholderFootprint {
	var out []placeholderFootprint
	indices := make(map[placeholderKey]int)
	above := make(map[int]placeholderPoint)
	for y, row := range cells {
		current := make(map[int]placeholderPoint)
		for _, c := range row {
			if c.Kitty == nil {
				continue
			}
			p := placeholderPoint{row: y + 1, col: c.Col, source: *c.Kitty}
			left, hasLeft := current[c.Col-1]
			up, hasUp := above[c.Col]
			p.resolve(left, hasLeft, up, hasUp)
			if p.source.HighByte < 0 || p.source.HighByte > 255 {
				continue
			}
			current[c.Col] = p
			key := placeholderKey{
				id:        p.source.ID | uint32(p.source.HighByte)<<24,
				placement: p.source.PlacementID,
				row:       p.row - p.source.Row, col: p.col - p.source.Col,
			}
			idx, ok := indices[key]
			if !ok {
				idx = len(out)
				indices[key] = idx
				out = append(out, placeholderFootprint{key: key})
			}
			out[idx].points = append(out[idx].points, p)
		}
		above = current
	}
	return out
}

func (p *placeholderPoint) resolve(left placeholderPoint, hasLeft bool, up placeholderPoint, hasUp bool) {
	s := &p.source
	sameLeft := hasLeft && s.ID == left.source.ID && s.PlacementID == left.source.PlacementID
	if s.Row < 0 {
		switch {
		case sameLeft:
			s.Row = left.source.Row
		case hasUp && s.ID == up.source.ID && s.PlacementID == up.source.PlacementID:
			s.Row, s.Col = up.source.Row+1, up.source.Col
			s.HighByte = up.source.HighByte
		default:
			s.Row = 0
		}
	}
	if s.Col < 0 {
		s.Col = 0
		if sameLeft && s.Row == left.source.Row {
			s.Col = left.source.Col + 1
		}
	}
	if s.HighByte < 0 {
		s.HighByte = 0
		if sameLeft && s.Row == left.source.Row && s.Col == left.source.Col+1 {
			s.HighByte = left.source.HighByte
		}
	}
}

func (im kittyImage) placeholderImages(footprints []placeholderFootprint) []runner.TerminalImage {
	id, err := strconv.ParseUint(im.id, 10, 32)
	if err != nil {
		return nil
	}
	var out []runner.TerminalImage
	for _, f := range footprints {
		if f.key.id != uint32(id) || f.key.placement != im.placementID {
			continue
		}
		copyImage := im.img
		copyImage.Placed = false
		bottom, right := 0, 0
		for _, p := range f.points {
			if p.source.Row >= im.img.Rows || p.source.Col >= im.img.Cols {
				continue
			}
			if !copyImage.Placed {
				copyImage.Row, copyImage.Col = p.row, p.col
			}
			copyImage.Placed = true
			copyImage.Row, copyImage.Col = min(copyImage.Row, p.row), min(copyImage.Col, p.col)
			bottom, right = max(bottom, p.row), max(right, p.col)
		}
		if copyImage.Placed {
			copyImage.Rows, copyImage.Cols = bottom-copyImage.Row+1, right-copyImage.Col+1
			out = append(out, copyImage)
		}
	}
	return out
}

// resolvePlaceholders chooses one prototype when an underline color omits the
// placement ID. Without resolving that wildcard once, multiple prototypes of
// one image would count the same visible copy more than once.
// The caller holds g.mu.
func (g *kittyGraphics) resolvePlaceholders(cells [][]runner.ScreenCell) []placeholderFootprint {
	footprints := placeholderFootprints(cells)
	for i := range footprints {
		f := &footprints[i]
		if f.key.placement != 0 {
			continue
		}
		id := strconv.FormatUint(uint64(f.key.id), 10)
		for _, im := range g.images {
			if im.id == id && im.virtual && !im.hidden {
				f.key.placement = im.placementID
				break
			}
		}
	}
	return footprints
}
