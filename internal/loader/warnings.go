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
// positions, so this reads the document.
func keyWarnings(path string, doc *yaml.Node) []spec.DeprecatedUse {
	w := &warner{path: path, seen: map[*yaml.Node]bool{}}
	w.walk(doc, "")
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

// walk visits n, whose own key is parent.
func (w *warner) walk(n *yaml.Node, parent string) {
	if n == nil {
		return
	}
	for _, item := range n.Items {
		w.walk(item, parent)
	}
	for _, p := range n.Pairs {
		if p.Key == nil || p.Value == nil {
			continue
		}
		key := p.Key.Value
		if p.Value.Kind == yaml.MappingNode {
			// Only an assertion's blocks: a store's file: reads no matcher.
			if parent == "assert" || parent == "until" {
				w.meanings(key, p.Value)
			}
			// assert: and a retry's until: are assertion blocks.
			if key == "assert" || (key == "until" && parent == "retry") {
				w.weakMatchers(p.Value)
			}
		}
		w.walk(p.Value, key)
	}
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
