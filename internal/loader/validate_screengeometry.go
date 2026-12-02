package loader

import (
	"regexp"

	"github.com/nao1215/atago/internal/diag"
	"github.com/nao1215/atago/internal/spec"
)

func validateScreenPattern(add addFunc, where, pattern string) {
	if pattern == "" {
		add(diag.RequiredKey, "%s is required", where)
		return
	}
	if _, err := regexp.Compile(pattern); err != nil {
		add(diag.BadFormat, "%s: invalid regex: %v", where, err)
	} else if matchesEmpty(pattern) {
		add(diag.BadFormat, "%s regex matches the empty string", where)
	}
}

func validateScreenGeometry(add addFunc, where string, g spec.ScreenGeometry) {
	switch g.Op {
	case "eq", "lt", "lte", "gt", "gte":
	default:
		add(diag.NotAllowedValue, "%s.op must be eq, lt, lte, gt, or gte", where)
	}
	validateScreenMeasure(add, where+".left", g.Left)
	validateScreenMeasure(add, where+".right", g.Right)
	if g.Left.Value != nil && g.Right.Value != nil {
		add(diag.ChooseAtLeastOne, "%s needs at least one screen match", where)
	}
}

func validateScreenMeasure(add addFunc, where string, m spec.ScreenMeasure) {
	if m.Value != nil {
		if *m.Value < 0 {
			add(diag.OutOfRange, "%s.value must be nonnegative", where)
		}
		if m.Matches != "" || m.Row != 0 || m.Occurrence != 0 || m.Measure != "" {
			add(diag.ExclusiveKeys, "%s.value cannot combine with a match selector", where)
		}
		return
	}
	validateScreenPattern(add, where+".matches", m.Matches)
	if m.Row < 0 || m.Occurrence < 0 {
		add(diag.OutOfRange, "%s.row and occurrence must be positive when set", where)
	}
	switch m.Measure {
	case "column", "end_column", "width":
	default:
		add(diag.NotAllowedValue, "%s.measure must be column, end_column, or width", where)
	}
}
