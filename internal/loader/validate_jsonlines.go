package loader

import (
	"github.com/nao1215/atago/internal/diag"
	"github.com/nao1215/atago/internal/spec"
	"github.com/ohler55/ojg/jp"
)

func validateJSONLines(add addFunc, where string, j *spec.JSONLinesAssert) {
	if j == nil {
		return
	}
	if j.From != nil && len(j.From) == 0 {
		add(diag.ChooseAtLeastOne, "%s.from must contain at least one stream", where)
	}
	if j.Path != "" {
		if _, err := jp.ParseString(j.Path); err != nil {
			add(diag.BadFormat, "%s.path: invalid JSON path: %v", where, err)
		}
	} else if j.Unique || j.Ordered != nil || j.Set != nil {
		add(diag.RequiredKey, "%s.path is required for unique/ordered/set", where)
	}
	if o := j.Ordered; o != nil {
		validateLinePath(add, where+".ordered.path", o.Path)
		if o.Direction != "ascending" && o.Direction != "descending" {
			add(diag.NotAllowedValue, "%s.ordered.direction must be ascending or descending", where)
		}
		if o.Type != "number" && o.Type != "string" && o.Type != "time" {
			add(diag.NotAllowedValue, "%s.ordered.type must be number, string, or time (RFC 3339)", where)
		}
	}
	if s := j.Set; s != nil {
		validateLinePath(add, where+".set.path", s.Path)
		if s.Path != "" && s.JSONLines == nil {
			add(diag.KeyNotHere, "%s.set.path requires json_lines", where)
		}
		if s.JSONLines != nil && len(s.JSONLines) == 0 {
			add(diag.ChooseAtLeastOne, "%s.set.json_lines must contain at least one stream", where)
		}
		if s.Relation != "equals" && s.Relation != "contains" && s.Relation != "subset_of" {
			add(diag.NotAllowedValue, "%s.set.relation must be equals, contains, or subset_of", where)
		}
		if countBools(s.Values != nil, s.File != "", s.From != "", s.JSONLines != nil) != 1 {
			add(diag.ChooseExactlyOne, "%s.set needs exactly one of values/file/from/json_lines", where)
		}
	}
}

func validateLinePath(add addFunc, where, path string) {
	if path != "" {
		if _, err := jp.ParseString(path); err != nil {
			add(diag.BadFormat, "%s: invalid JSON path: %v", where, err)
		}
	}
}
