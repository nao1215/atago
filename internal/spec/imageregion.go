package spec

// ImageRegion names a cell rectangle or the interior of a bordered text panel.
type ImageRegion struct {
	Row      int    `yaml:"row,omitempty"`
	Col      int    `yaml:"col,omitempty"`
	Rows     int    `yaml:"rows,omitempty"`
	Cols     int    `yaml:"cols,omitempty"`
	Contains string `yaml:"contains,omitempty"`
}
