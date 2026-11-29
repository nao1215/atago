package ptyrun

import (
	"fmt"
	"unicode/utf8"

	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/vt"
)

// liveScreen keeps the frame observer's screen incremental. It uses the same
// grapheme and right-margin corrections as the final transcript renderer.
// Only an incomplete UTF-8 rune and the last cell's cluster survive a feed;
// neither storage nor replay work grows with the transcript.
type liveScreen struct {
	strings  screenStrings
	sanitize streamSanitizer
	writer   *screenWriter
	utf8     []byte
	last     []byte
	lastAt   uv.Position
	before   [2]uv.Cell
}

func newLiveScreen(term *vt.Emulator) *liveScreen {
	return &liveScreen{writer: newScreenWriter(term)}
}

func (s *liveScreen) write(b []byte) {
	if len(s.utf8) > 0 {
		b = append(append([]byte(nil), s.utf8...), b...)
		s.utf8 = nil
	}
	for len(b) > 0 {
		if !utf8.FullRune(b) {
			s.utf8 = append(s.utf8[:0], b...)
			break
		}
		if b[0] < 0x20 || b[0] == 0x7f {
			n := 1
			if b[0] == 0x1b {
				if end, ok := escapeEnd(b, 0); ok {
					n = end
				}
			}
			s.writer.write(b[:n], nil)
			s.last = nil
			b = b[n:]
			continue
		}
		b = s.asciiPrefix(b)
		cluster, _ := ansi.FirstGraphemeCluster(b, ansi.GraphemeWidth)
		// Do not let an incomplete trailing rune contaminate a complete cluster.
		if !utf8.Valid(cluster) {
			_, n := utf8.DecodeRune(b)
			if n == 1 && b[0] >= 0x80 {
				b = b[1:]
				continue
			}
			cluster = b[:n]
		}
		if s.extend(cluster) {
			b = b[len(cluster):]
			continue
		}
		s.print(cluster)
		b = b[len(cluster):]
	}
}

// print remembers the cells a width-changing extension may have to restore.
func (s *liveScreen) print(cluster []byte) {
	term := s.writer.term
	origin := term.CursorPosition()
	old, next := liveCells(term, origin), liveCells(term, uv.Position{Y: origin.Y + 1})
	s.writer.write(cluster, nil)
	pos := term.CursorPosition()
	_, width := ansi.FirstGraphemeCluster(cluster, ansi.GraphemeWidth)
	if needsMarkRepair(cluster) {
		width = 1
	}
	s.last = nil
	candidates := []int{pos.X - width, pos.X - width + 1, pos.X}
	// At the right margin the cursor remains on the cell just written. Prefer
	// its known origin over an identical character immediately to its left.
	if pos.Y == origin.Y && pos.X >= origin.X {
		candidates = append([]int{origin.X}, candidates...)
	}
	for _, x := range candidates {
		if cell := term.CellAt(x, pos.Y); cell != nil && cell.Content == string(cluster) {
			s.lastAt = uv.Position{X: x, Y: pos.Y}
			s.before = old
			if s.lastAt != origin {
				s.before = next
			}
			if len(cluster) <= maxQueryCarry {
				s.last = append(s.last[:0], cluster...)
			}
			break
		}
	}
}

func liveCells(term *vt.Emulator, at uv.Position) (cells [2]uv.Cell) {
	for i := range cells {
		cells[i] = uv.Cell{Content: " ", Width: 1}
		if cell := term.CellAt(at.X+i, at.Y); cell != nil {
			cells[i] = *cell
		}
	}
	return cells
}

// extend joins a cluster split by a read without advancing the cursor again.
func (s *liveScreen) extend(cluster []byte) bool {
	if len(s.last) == 0 || len(s.last)+len(cluster) > maxQueryCarry {
		return false
	}
	joined := append(append([]byte(nil), s.last...), cluster...)
	first, width := ansi.FirstGraphemeCluster(joined, ansi.GraphemeWidth)
	cell := s.writer.term.CellAt(s.lastAt.X, s.lastAt.Y)
	if len(first) != len(joined) || cell == nil {
		return false
	}
	if needsMarkRepair(joined) {
		width = 1
	}
	if width != cell.Width {
		// A variation selector can change a previously printed cluster's
		// width. Repaint only that cluster, including right-margin wrapping.
		for i := range s.before {
			s.writer.term.SetCell(s.lastAt.X+i, s.lastAt.Y, &s.before[i])
		}
		s.writer.write([]byte(fmt.Sprintf("\x1b[%dG", s.lastAt.X+1)), nil)
		s.print(joined)
		return true
	}
	copyCell := *cell
	copyCell.Content = string(joined)
	s.writer.term.SetCell(s.lastAt.X, s.lastAt.Y, &copyCell)
	s.last = joined
	return true
}

// asciiPrefix batches complete ASCII bases, retaining the last one so a
// following combining mark can still join it.
func (s *liveScreen) asciiPrefix(b []byte) []byte {
	if len(s.last) > 0 && (len(s.last) != 1 || !isASCIIPrintable(s.last[0])) {
		return b
	}
	n := 0
	for n < len(b) && isASCIIPrintable(b[n]) {
		n++
	}
	if n <= 1 {
		return b
	}
	s.writer.write(b[:n-1], nil)
	s.last = nil
	return b[n-1:]
}

// screenStrings removes non-printing control-string payloads without buffering
// them. Graphics transfers can span megabytes; the query sanitizer's bounded
// escape carry is deliberately too small for those. None of these strings
// changes the cell content, placement IDs or cursor used by frame observation.
type screenStrings struct {
	inside bool
	escape bool
}

func (s *screenStrings) feed(b []byte) []byte {
	out := make([]byte, 0, len(b))
	for _, c := range b {
		if s.inside {
			if !s.escape {
				switch c {
				case 0x1b:
					s.escape = true
				case 0x07:
					s.inside = false
				}
				continue
			}
			s.inside = false
			if c == '\\' {
				s.escape = false
				continue
			}
			// A different escape aborts the string and starts a new sequence.
		}
		if s.escape {
			s.escape = false
			switch c {
			case '_', 'P', ']', 'X', '^':
				s.inside = true
				// Preserve a grapheme boundary even though the string paints no cells.
				out = append(out, 0)
			case 0x1b:
				out = append(out, 0x1b)
				s.escape = true
			default:
				out = append(out, 0x1b, c)
			}
			continue
		}
		if c == 0x1b {
			s.escape = true
		} else {
			out = append(out, c)
		}
	}
	return out
}

func (s *liveScreen) feed(b []byte) {
	s.write(s.sanitize.feed(s.strings.feed(b)))
}
