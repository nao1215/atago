package spec

import "fmt"

// JSONLinesAssert parses each physical line and optionally compares one value per line.
type JSONLinesAssert struct {
	// From concatenates captured JSON Lines streams in order, so page boundaries
	// participate in uniqueness and ordering checks without a shell pipeline.
	From    []string        `yaml:"from,omitempty"`
	Path    string          `yaml:"path,omitempty"`
	Unique  bool            `yaml:"unique,omitempty"`
	Ordered *JSONLinesOrder `yaml:"ordered,omitempty"`
	Set     *JSONLinesSet   `yaml:"set,omitempty"`
}

// JSONLinesOrder selects a non-strict ordering and its value type.
type JSONLinesOrder struct {
	// Path separates the sort key from the identity selected by the outer path.
	Path      string `yaml:"path,omitempty"`
	Direction string `yaml:"direction"`
	Type      string `yaml:"type"`
}

// JSONLinesSet compares distinct selected values with an array or captured JSON Lines.
type JSONLinesSet struct {
	// JSONLines compares captured exports directly instead of requiring an array conversion.
	JSONLines []string `yaml:"json_lines,omitempty"`
	// Path defaults to the outer path and selects the reference identity.
	Path     string `yaml:"path,omitempty"`
	Relation string `yaml:"relation"`
	Values   *[]any `yaml:"values,omitempty"`
	File     string `yaml:"file,omitempty"`
	// From holds a JSON array string, usually expanded from a stored variable.
	From string `yaml:"from,omitempty"`
}

func walkJSONLines(j *JSONLinesAssert, visit func(string) string) *JSONLinesAssert {
	if j == nil {
		return nil
	}
	c := *j
	c.Path = visit(j.Path)
	c.From = walkStrings(j.From, visit)
	if j.Ordered != nil {
		o := *j.Ordered
		o.Path = visit(o.Path)
		c.Ordered = &o
	}
	if j.Set != nil {
		s := *j.Set
		s.File, s.From = visit(s.File), visit(s.From)
		s.Path = visit(s.Path)
		s.JSONLines = walkStrings(s.JSONLines, visit)
		if s.Values != nil {
			v := make([]any, len(*s.Values))
			for i, value := range *s.Values {
				v[i] = WalkJSONValueStrings(value, visit)
			}
			s.Values = &v
		}
		c.Set = &s
	}
	return &c
}

// Describe renders a JSON Lines contract for generated documentation.
func (j *JSONLinesAssert) Describe() string {
	text := "has valid JSON on every line"
	if j.From != nil {
		text += fmt.Sprintf(" across %d captured streams", len(j.From))
	}
	if j.Path != "" {
		text += fmt.Sprintf(" with one value at %q per line", j.Path)
	}
	if j.Unique {
		text += ", all unique"
	}
	if j.Ordered != nil {
		text += ", ordered " + j.Ordered.Direction + " as " + j.Ordered.Type
		if j.Ordered.Path != "" {
			text += " by " + j.Ordered.Path
		}
	}
	if j.Set != nil {
		text += ", whose set " + j.Set.Relation + " the reference set"
	}
	return text
}
