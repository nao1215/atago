package loader

import (
	"regexp"
	"slices"
	"strings"

	"github.com/nao1215/atago/internal/diag"
	"github.com/nao1215/atago/internal/spec"
	"github.com/nao1215/atago/internal/store"
	"github.com/ohler55/ojg/jp"
)

// reservedVarName reports whether a user store or matrix variable would shadow
// a built-in the engine seeds. Shadowing one is silent — it points ${workdir}
// outside the isolated temp dir while cleanup still targets the real one, or
// ${specdir} away from the files a step meant to read — so the collision is
// rejected at load time. The names come from the store package rather than a
// copy here: the copy listed three of the five.
func reservedVarName(name string) bool { return store.IsBuiltin(name) }

// builtinList names every reserved variable for an error message.
func builtinList() string { return strings.Join(store.Builtins, "/") }

func validateStore(add addFunc, where string, s *spec.Store) {
	if s.Name == "" {
		add(diag.RequiredKey, "%s.store.name is required", where)
	}
	if reservedVarName(s.Name) {
		add(diag.ReservedName, "%s.store.name %q shadows a built-in variable (%s); choose another name", where, s.Name, builtinList())
	}
	if s.From == nil {
		add(diag.RequiredKey, "%s.store.from is required", where)
		return
	}
	n := 0
	if s.From.Stdout != nil {
		n++
	}
	if s.From.Body != nil {
		n++
	}
	if s.From.File != nil {
		n++
	}
	if s.From.Header != "" {
		n++
	}
	if s.From.Rows != nil {
		n++
	}
	if s.From.Message != nil {
		n++
	}
	if s.From.Value != nil {
		n++
	}
	switch n {
	case 0:
		add(diag.ChooseExactlyOne, "%s.store.from must set one of stdout/body/file/header/rows/message/value", where)
	case 1:
	default:
		add(diag.ChooseExactlyOne, "%s.store.from must set exactly one source", where)
	}

	// A store selector extracts a value via a json path or a matches regexp
	// (unlike a full assert). Validate the regexp/path at load time so a typo
	// fails with a positioned message instead of aborting mid-run, matching how
	// assert streams validate their regexp/path.
	for _, sel := range []struct {
		name string
		s    *spec.StoreStream
	}{
		{"stdout", s.From.Stdout},
		{"body", s.From.Body},
		{"rows", s.From.Rows},
		{"message", s.From.Message},
		{"value", s.From.Value},
	} {
		if sel.s != nil {
			validateStoreSelector(add, where+".store.from."+sel.name, sel.s)
		}
	}
	if s.From.File != nil {
		validateStoreFileSelector(add, where+".store.from.file", s.From.File)
	}
}

// validateStoreFileSelector checks a store.from.file selector: exactly one of a
// json path (extract a value) or text: true (capture the whole file verbatim,
// #158).
func validateStoreFileSelector(add addFunc, where string, f *spec.StoreFile) {
	if slices.Contains(f.Ignored, "json_lines") {
		add(diag.KeyNotHere, "%s.json_lines is an assertion, not a store selector", where)
	}
	n := 0
	if len(f.JSON) > 0 {
		n++
		validateStoreJSONSelector(add, where+".json", f.JSON)
	}
	if f.Text != nil {
		n++
	}
	switch n {
	case 0:
		add(diag.ChooseExactlyOne, "%s must set a json path or text: true to capture a value", where)
	case 1:
	default:
		add(diag.ChooseExactlyOne, "%s must set exactly one selector (json or text)", where)
	}
}

// validateStoreJSONSelector checks the json selector of a store source: it
// captures exactly one value, so a list of checks (#156) is rejected — a store
// needs a single JSONPath, not several assertions.
func validateStoreJSONSelector(add addFunc, where string, list spec.JSONChecks) {
	if len(list) > 1 {
		add(diag.ChooseExactlyOne, "%s must select a single value with one json path, not a list of checks", where)
		return
	}
	validateStoreJSONPath(add, where, list[0].Path)
}

// validateStoreSelector checks a store.from stream selector: it must carry
// exactly one of a json path, a matches regexp, or trim (capture the whole
// stream, #158) — the selectors the extractor understands — and whichever is
// present must be well-formed.
func validateStoreSelector(add addFunc, where string, s *spec.StoreStream) {
	if slices.Contains(s.Ignored, "json_lines") {
		add(diag.KeyNotHere, "%s.json_lines is an assertion, not a store selector", where)
	}
	n := 0
	if len(s.JSON) > 0 {
		n++
		validateStoreJSONSelector(add, where+".json", s.JSON)
	}
	if s.Matches != nil {
		n++
		if _, err := regexp.Compile(*s.Matches); err != nil {
			add(diag.BadRegexp, "%s.matches %q is not a valid regexp: %v", where, *s.Matches, err)
		} else if matchesEmpty(*s.Matches) {
			// The capture takes the first match, which for an empty-matching
			// pattern is the empty string at position 0 — so the store silently
			// holds "" for output that plainly contains the value, and the empty
			// value flows into later steps with no diagnostic at all. This is the
			// dangerous member of the family: a wrong value, not a wrong verdict.
			add(diag.VacuousMatcher, "%s.matches %q matches the empty string, so it captures \"\" from any output; require at least one character (e.g. \"[0-9]+\")", where, *s.Matches)
		}
	}
	if s.Trim != nil {
		n++
	}
	switch n {
	case 0:
		add(diag.ChooseExactlyOne, "%s must set a json path, a matches regexp, or trim to extract a value", where)
	case 1:
	default:
		add(diag.ChooseExactlyOne, "%s must set exactly one selector (json, matches, or trim)", where)
	}
}

// validateStoreJSONPath compile-checks a store selector's JSON path.
func validateStoreJSONPath(add addFunc, where, path string) {
	if path == "" {
		add(diag.RequiredKey, "%s.path is required", where)
		return
	}
	if _, err := jp.ParseString(path); err != nil {
		add(diag.BadFormat, "%s.path %q is not a valid JSON path: %v", where, path, err)
	}
}
