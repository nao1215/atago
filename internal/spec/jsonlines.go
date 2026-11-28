package spec

import "fmt"

// JSONLinesAssert parses each physical line and optionally compares one value per line.
type JSONLinesAssert struct {
	Path    string          `yaml:"path,omitempty"`
	Unique  bool            `yaml:"unique,omitempty"`
	Ordered *JSONLinesOrder `yaml:"ordered,omitempty"`
	Set     *JSONLinesSet   `yaml:"set,omitempty"`
}

// JSONLinesOrder selects a non-strict ordering and its value type.
type JSONLinesOrder struct {
	Direction string `yaml:"direction"`
	Type      string `yaml:"type"`
}

// JSONLinesSet compares distinct selected values with a JSON array.
type JSONLinesSet struct {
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
	if j.Set != nil {
		s := *j.Set
		s.File, s.From = visit(s.File), visit(s.From)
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
	if j.Path != "" {
		text += fmt.Sprintf(" with one value at %q per line", j.Path)
	}
	if j.Unique {
		text += ", all unique"
	}
	if j.Ordered != nil {
		text += ", ordered " + j.Ordered.Direction + " as " + j.Ordered.Type
	}
	if j.Set != nil {
		text += ", whose set " + j.Set.Relation + " the reference set"
	}
	return text
}
