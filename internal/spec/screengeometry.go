package spec

import "fmt"

// ScreenGeometry compares observed cell coordinates so a layout contract can
// detect grapheme spill and alignment without relying on byte or rune counts.
type ScreenGeometry struct {
	Left  ScreenMeasure `yaml:"left"`
	Op    string        `yaml:"op"`
	Right ScreenMeasure `yaml:"right"`
}

// ScreenMeasure selects one complete match in a row or a literal cell number.
// Ambiguous matches require an explicit occurrence to avoid checking the wrong label.
type ScreenMeasure struct {
	Matches    string `yaml:"matches,omitempty"`
	Row        int    `yaml:"row,omitempty"`
	Occurrence int    `yaml:"occurrence,omitempty"`
	Measure    string `yaml:"measure,omitempty"`
	Value      *int   `yaml:"value,omitempty"`
}

// Describe preserves both operands in generated docs so alignment checks remain reviewable.
func (g ScreenGeometry) Describe() string {
	return fmt.Sprintf("geometry %s %s %s", g.Left.Describe(), g.Op, g.Right.Describe())
}

// Describe names the selected measurement rather than recomputing text widths.
func (m ScreenMeasure) Describe() string {
	if m.Value != nil {
		return fmt.Sprint(*m.Value)
	}
	s := fmt.Sprintf("%s of /%s/", m.Measure, m.Matches)
	if m.Row > 0 {
		s += fmt.Sprintf(" on row %d", m.Row)
	}
	if m.Occurrence > 0 {
		s += fmt.Sprintf(" occurrence %d", m.Occurrence)
	}
	return s
}

// ScreenImageRegion attributes pictures to each text-delimited block. Every
// matching start must have its own contained pictures, so a global image count
// cannot hide one post whose thumbnail failed to load.
type ScreenImageRegion struct {
	After    string `yaml:"after"`
	Before   string `yaml:"before"`
	MinCount int    `yaml:"min_count"`
	// MaxCount caps the pictures each block may hold, inclusively, so a block
	// that draws its thumbnail twice is caught as well as one that draws none.
	MaxCount *int `yaml:"max_count,omitempty"`
}
