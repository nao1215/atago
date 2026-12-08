package loader

import (
	"fmt"

	"github.com/nao1215/atago/internal/diag"
	"github.com/nao1215/atago/internal/spec"
	"github.com/nao1215/atago/internal/yaml"
)

// jsonTarget is an assertion target that always holds one JSON document on
// one line: what it reads when the step returned nothing, and what it is.
type jsonTarget struct {
	what, none string
}

// jsonTargets are the assertion targets that only ever hold compact JSON.
// value is not one of them: a cdp `text` action captures the element's text
// as it is.
var jsonTargets = map[string]jsonTarget{
	"rows":    {what: "the query result", none: "[]"},
	"message": {what: "the gRPC response", none: "{}"},
}

// weakJSONMatchers are the stream matchers that a one-line JSON document
// leaves with nothing to say, each with why and what to write instead.
var weakJSONMatchers = map[string]func(key string, t jsonTarget) string{
	"line": func(key string, t jsonTarget) string {
		return fmt.Sprintf("%s holds %s as JSON on one line, so line: selects the whole document or nothing; check a field with json: [{path: ...}]", key, t.what)
	},
	"empty": func(key string, t jsonTarget) string {
		return fmt.Sprintf("%s is never empty (nothing returned reads as %s), so empty: true cannot pass and empty: false always does; use json: [{path: $, length: 0}] or equals: %q", key, t.none, t.none)
	},
	"permutation_of": func(key string, t jsonTarget) string {
		return fmt.Sprintf("%s holds %s as JSON on one line, so permutation_of compares one line, the same as equals; compare fields with json", key, t.what)
	},
	"subset_of": func(key string, t jsonTarget) string {
		return fmt.Sprintf("%s holds %s as JSON on one line, so subset_of compares one line, the same as equals; compare fields with json", key, t.what)
	},
	"json_lines": func(key string, t jsonTarget) string {
		return fmt.Sprintf("%s holds %s as one JSON document, not JSON Lines, so json_lines sees a single record; use json", key, t.what)
	},
}

// keyWarnings finds what the spec writes that still runs but deserves a
// warning: a key whose meaning moves at v1.0.0 (ATG2109), and a matcher that
// cannot say much about a JSON-only target (ATG2110). The decoded spec has no
// positions, so this reads the document — but only where the schema puts an
// assertion: a step's assert: and a run or http retry's until:. A request body,
// a mock response, or an expected JSON value is data, and a key in it that
// spells assert: or file: is not one.
func keyWarnings(path string, doc *yaml.Node) []spec.DeprecatedUse {
	w := &warner{path: path, seen: map[*yaml.Node]bool{}}
	suite := doc.Get("suite")
	w.steps(suite.Get("setup"))
	w.steps(suite.Get("teardown"))
	if scenarios := doc.Get("scenarios"); scenarios != nil {
		for _, sc := range scenarios.Items {
			w.steps(sc.Get("steps"))
			w.steps(sc.Get("teardown"))
		}
	}
	return w.out
}

// warner collects the warnings keyWarnings finds, each key node once (an
// anchored block reached twice is still one place to fix).
type warner struct {
	path string
	seen map[*yaml.Node]bool
	out  []spec.DeprecatedUse
}

func (w *warner) warn(code diag.Code, k *yaml.Node, note string) {
	if w.seen[k] {
		return
	}
	w.seen[k] = true
	w.out = append(w.out, spec.DeprecatedUse{Code: code, File: w.path, Line: k.Line, Col: k.Col, Note: note})
}

// steps visits the assertion blocks of every step in a step list.
func (w *warner) steps(list *yaml.Node) {
	if list == nil {
		return
	}
	for _, step := range list.Items {
		w.assertion(step.Get("assert"))
		w.assertion(step.Get("run").Get("retry").Get("until"))
		w.assertion(step.Get("http").Get("retry").Get("until"))
		w.store(step.Get("store").Get("from"))
		w.session(step.Get("pty").Get("session"))
	}
}

// session warns about the deprecated values written in a pty session's
// entries, including the steps of a repeat.
func (w *warner) session(list *yaml.Node) {
	if list == nil {
		return
	}
	for _, entry := range list.Items {
		w.session(entry.Get("repeat").Get("steps"))
		if entry.Kind != yaml.MappingNode {
			continue
		}
		for _, v := range spec.DeprecatedValues() {
			if v.Def != "pty" {
				continue
			}
			k := mappingKey(entry, v.Key)
			if k == nil {
				continue
			}
			if val := entry.Get(v.Key); val != nil && val.Kind == yaml.ScalarNode && val.Value == v.Scalar {
				w.warn(diag.DeprecatedKey, k, v.Message())
			}
		}
	}
}

// storeSelectors are the keys a store source captures with, per source kind.
// Every other key the source accepts is read and not used.
var storeSelectors = map[string]map[string]bool{
	"stdout":  {"json": true, "matches": true, "trim": true},
	"body":    {"json": true, "matches": true, "trim": true},
	"rows":    {"json": true, "matches": true, "trim": true},
	"message": {"json": true, "matches": true, "trim": true},
	"value":   {"json": true, "matches": true, "trim": true},
	"file":    {"path": true, "json": true, "text": true},
}

// store warns about the keys of a store source that select nothing (ATG2112).
// json_lines is left out: the loader refuses it there with its own error.
func (w *warner) store(from *yaml.Node) {
	if from == nil || from.Kind != yaml.MappingNode {
		return
	}
	for _, src := range from.Pairs {
		selectors, ok := storeSelectors[src.Key.Value]
		if !ok || src.Value == nil || src.Value.Kind != yaml.MappingNode {
			continue
		}
		where := "store.from." + src.Key.Value
		for _, p := range src.Value.Pairs {
			key := p.Key.Value
			switch {
			case key == "json_lines":
			case !selectors[key]:
				w.warn(diag.IgnoredStoreKey, p.Key, fmt.Sprintf("%s: %q selects nothing; a store captures with %s and ignores it, so check it with an assert step before the store", where, key, selectorList(src.Key.Value)))
			case key == "json":
				w.storeJSON(where+".json", p.Value)
			case key == "text" && p.Value != nil && p.Value.Value == "false":
				w.warn(diag.IgnoredStoreKey, p.Key, where+": text: false still captures the whole file, as text: true does; write text: true, or a json path to capture one value")
			}
		}
	}
}

// storeJSON warns about the comparisons in a store's json selector: a store
// captures the value at path and compares nothing.
func (w *warner) storeJSON(where string, sel *yaml.Node) {
	if sel == nil || sel.Kind != yaml.MappingNode {
		return
	}
	for _, p := range sel.Pairs {
		if p.Key.Value != "path" {
			w.warn(diag.IgnoredStoreKey, p.Key, fmt.Sprintf("%s: %q selects nothing; a store captures the value at path and compares nothing, so check it with an assert step before the store", where, p.Key.Value))
		}
	}
}

// selectorList names the selectors of a store source kind for a warning.
func selectorList(source string) string {
	if source == "file" {
		return "json or text"
	}
	return "json, matches, or trim"
}

// assertion warns about the keys of one assertion block.
func (w *warner) assertion(block *yaml.Node) {
	if block == nil || block.Kind != yaml.MappingNode {
		return
	}
	for _, p := range block.Pairs {
		if p.Key != nil && p.Value != nil && p.Value.Kind == yaml.MappingNode {
			w.meanings(p.Key.Value, p.Value)
		}
	}
	w.weakMatchers(block)
}

// meanings warns about a key whose meaning moves, in the block written under
// key.
func (w *warner) meanings(key string, block *yaml.Node) {
	for _, m := range spec.DeprecatedMeanings() {
		if key != m.Parent {
			continue
		}
		if k := mappingKey(block, m.Key); k != nil {
			w.warn(diag.DeprecatedKey, k, m.Message())
		}
	}
}

// weakMatchers warns about the matchers a JSON-only target in the assertion
// block sets that have little to check there.
func (w *warner) weakMatchers(block *yaml.Node) {
	for _, tp := range block.Pairs {
		t, ok := jsonTargets[tp.Key.Value]
		if !ok || tp.Value == nil || tp.Value.Kind != yaml.MappingNode {
			continue
		}
		for _, mp := range tp.Value.Pairs {
			if why, weak := weakJSONMatchers[mp.Key.Value]; weak {
				w.warn(diag.WeakMatcher, mp.Key, why(tp.Key.Value, t))
			}
		}
	}
}

// mappingKey returns the key node named name in mapping n, or nil.
func mappingKey(n *yaml.Node, name string) *yaml.Node {
	for _, p := range n.Pairs {
		if p.Key != nil && p.Key.Value == name {
			return p.Key
		}
	}
	return nil
}
