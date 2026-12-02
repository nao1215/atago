package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/nao1215/atago/internal/yaml"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

// The spec schema shares the stream matchers, json_lines, and the pty
// expect_screen block through mixins: definitions whose $comment starts with
// "mixin:", which the definitions that use them list under allOf, with
// unevaluatedProperties: false in place of additionalProperties: false.
// Written out, each of them was a copy, and copies drift apart.
//
// The tests below hold the mixins to two promises. A mixin only ever moves
// keys: folding every mixin back into the definitions that list it gives a
// schema that judges every document the same way. And a mixin is only ever
// reached through allOf, which is the one place the walkers over the schema
// (this package's parity tests, website/tools/gen-spec-keys.py, and the
// site's spec-reference shortcode) look for one.

// flattenSchemaMixins folds every mixin into the nodes that list it, the way
// the schema was written before the mixins existed, and drops the mixin
// definitions.
func flattenSchemaMixins(t *testing.T, schema map[string]any) map[string]any {
	t.Helper()
	defs, _ := schema["$defs"].(map[string]any)
	var flatten func(v any) any
	flatten = func(v any) any {
		switch n := v.(type) {
		case []any:
			out := make([]any, len(n))
			for i, x := range n {
				out[i] = flatten(x)
			}
			return out
		case map[string]any:
			mixins := schemaMixins(n, defs)
			out := map[string]any{}
			for k, x := range n {
				out[k] = flatten(x)
			}
			if len(mixins) == 0 {
				return out
			}
			props := schemaProperties(n, defs)
			var rest []any
			all, _ := n["allOf"].([]any)
			for _, a := range all {
				am, _ := a.(map[string]any)
				ref, _ := am["$ref"].(string)
				name, _ := strings.CutPrefix(ref, "#/$defs/")
				if def, ok := defs[name]; !ok || !isSchemaMixin(def) {
					rest = append(rest, flatten(a))
				}
			}
			for _, m := range mixins {
				flat, _ := flatten(m).(map[string]any)
				for k, x := range flat {
					switch k {
					case "$comment", "properties":
					case "allOf":
						more, _ := x.([]any)
						rest = append(rest, more...)
					default:
						if _, own := out[k]; !own {
							out[k] = x
						}
					}
				}
			}
			out["properties"] = flatten(props)
			delete(out, "allOf")
			if len(rest) > 0 {
				out["allOf"] = rest
			}
			if ue, ok := out["unevaluatedProperties"].(bool); ok && !ue {
				delete(out, "unevaluatedProperties")
				out["additionalProperties"] = false
			}
			return out
		}
		return v
	}
	flat, _ := flatten(schema).(map[string]any)
	flatDefs, _ := flat["$defs"].(map[string]any)
	for name, def := range defs {
		if isSchemaMixin(def) {
			delete(flatDefs, name)
		}
	}
	raw, err := json.Marshal(flat)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "unevaluatedProperties") {
		t.Fatal("a node outside the mixins uses unevaluatedProperties; flattening would change its meaning")
	}
	return flat
}

// compileSchemaDoc compiles doc and returns the schema at each pointer, ""
// being the whole document.
func compileSchemaDoc(t *testing.T, doc map[string]any, pointers ...string) []*jsonschema.Schema {
	t.Helper()
	raw, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	c := jsonschema.NewCompiler()
	if err := c.AddResource("atago.schema.json", parsed); err != nil {
		t.Fatal(err)
	}
	out := make([]*jsonschema.Schema, len(pointers))
	for i, p := range pointers {
		if out[i], err = c.Compile("atago.schema.json#" + p); err != nil {
			t.Fatal(err)
		}
	}
	return out
}

func readSpecSchema(t *testing.T) map[string]any {
	t.Helper()
	data, err := os.ReadFile("schema/atago.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	var schema map[string]any
	if err := json.Unmarshal(data, &schema); err != nil {
		t.Fatal(err)
	}
	return schema
}

// schemaCorpus is every spec document the repository holds: the shipped
// specs, the inner specs they write as fixtures (many of them deliberately
// invalid), and the cookbook recipes.
func schemaCorpus(t *testing.T) map[string]any {
	t.Helper()
	corpus := map[string]any{}
	var inner func(name string, v any)
	inner = func(name string, v any) {
		switch n := v.(type) {
		case map[string]any:
			for k, x := range n {
				inner(name+"."+k, x)
			}
		case []any:
			for _, x := range n {
				inner(name+"[]", x)
			}
		case string:
			if !strings.Contains(n, "scenarios:") {
				return
			}
			var doc any
			if yaml.Unmarshal([]byte(n), &doc) == nil {
				if m, ok := doc.(map[string]any); ok {
					corpus[name+"#"+strconv.Itoa(len(corpus))] = m
					inner(name+">", m)
				}
			}
		}
	}
	for _, p := range shippedSpecPaths(t) {
		data, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		var doc any
		if err := yaml.Unmarshal(data, &doc); err != nil {
			continue
		}
		corpus[p] = doc
		inner(p, doc)
	}
	cookbook := readDoc(t, "doc/cookbook.md")
	for i, m := range regexp.MustCompile("(?s)```yaml\n(.*?)```").FindAllStringSubmatch(cookbook, -1) {
		var doc any
		if yaml.Unmarshal([]byte(m[1]), &doc) == nil {
			corpus["doc/cookbook.md#"+strconv.Itoa(i)] = doc
		}
	}
	return corpus
}

// mutations calls try with each one-step change to doc that a schema should
// have an opinion on: an unknown key added to a mapping, and a matcher's value
// replaced with the wrong shape. Each change is undone before the next.
func mutations(doc any, try func(desc string)) {
	shared := map[string]bool{}
	for _, k := range []string{
		"line", "empty", "contains", "not_contains", "matches", "not_matches", "equals", "not_equals",
		"permutation_of", "subset_of", "json", "yaml", "count", "min_count", "max_count", "json_lines",
		"snapshot", "trim", "text", "expect_screen", "images", "attrs", "timeout", "stable_for", "path",
	} {
		shared[k] = true
	}
	var walk func(v any, at string)
	walk = func(v any, at string) {
		switch n := v.(type) {
		case map[string]any:
			n["zz_unknown"] = true
			try(at + " +zz_unknown")
			delete(n, "zz_unknown")
			for _, k := range slices.Sorted(maps.Keys(n)) {
				if shared[k] {
					old := n[k]
					for _, wrong := range []any{map[string]any{"zz_unknown": 1}, []any{}, -1} {
						n[k] = wrong
						try(at + "." + k + " wrong shape")
					}
					n[k] = old
				}
				walk(n[k], at+"."+k)
			}
		case []any:
			for i := range n {
				walk(n[i], at+"[]")
			}
		}
	}
	walk(doc, "")
}

// TestSchema_MixinsOnlyMoveKeys proves the schema with mixins judges every
// document of the corpus, and every one-step mutation of it, the same way as
// the same schema with the mixins written out in place.
func TestSchema_MixinsOnlyMoveKeys(t *testing.T) {
	t.Parallel()
	schema := readSpecSchema(t)
	withMixins := compileSchemaDoc(t, schema, "", "/$defs/scenario")
	flat := compileSchemaDoc(t, flattenSchemaMixins(t, schema), "", "/$defs/scenario")
	corpus := schemaCorpus(t)
	if len(corpus) < 500 {
		t.Fatalf("the corpus has %d documents; the comparison needs the shipped specs and their inner specs", len(corpus))
	}
	var compared, rejected atomic.Int64
	// The subtests run in parallel, so the totals are checked once they are
	// all done.
	t.Cleanup(func() {
		if r := rejected.Load(); r == 0 || r == compared.Load() {
			t.Errorf("%d of %d documents rejected; the comparison needs both verdicts to mean anything", r, compared.Load())
		}
		t.Logf("%d documents compared, %d rejected by both schemas", compared.Load(), rejected.Load())
	})
	for _, name := range slices.Sorted(maps.Keys(corpus)) {
		doc := corpus[name]
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			// The document as written is judged whole; a mutation is judged
			// on the scenario it is made in, which is where every mixin
			// lives and keeps a large spec from costing seconds.
			judge := func(which int, v any, desc string) {
				compared.Add(1)
				a, b := withMixins[which].Validate(v) == nil, flat[which].Validate(v) == nil
				if !a {
					rejected.Add(1)
				}
				if a != b {
					t.Errorf("%s: valid=%v with the mixins, %v written out", desc, a, b)
				}
			}
			judge(0, doc, "as written")
			m, _ := doc.(map[string]any)
			scenarios, _ := m["scenarios"].([]any)
			for i, sc := range scenarios {
				judge(1, sc, fmt.Sprintf("scenarios[%d]", i))
				mutations(sc, func(desc string) { judge(1, sc, fmt.Sprintf("scenarios[%d]%s", i, desc)) })
			}
		})
	}
}

// TestSchema_MixinsAreReachedOnlyThroughAllOf holds every reference to a
// mixin to allOf, where the walkers look for one, and every allOf reference
// into $defs from a definition's keys to a mixin.
func TestSchema_MixinsAreReachedOnlyThroughAllOf(t *testing.T) {
	t.Parallel()
	schema := readSpecSchema(t)
	defs, _ := schema["$defs"].(map[string]any)
	used := map[string]bool{}
	var walk func(v any, inAllOf bool, at string)
	walk = func(v any, inAllOf bool, at string) {
		switch n := v.(type) {
		case map[string]any:
			if ref, ok := n["$ref"].(string); ok {
				if name, ok := strings.CutPrefix(ref, "#/$defs/"); ok {
					switch mixin := isSchemaMixin(defs[name]); {
					case mixin && !inAllOf:
						t.Errorf("%s: $ref to the mixin %s outside allOf; list it under allOf", at, name)
					case !mixin && inAllOf:
						t.Errorf("%s: allOf $ref to %s, which is not a mixin; the walkers would not see its keys", at, name)
					case mixin:
						used[name] = true
					}
				}
			}
			for k, x := range n {
				walk(x, k == "allOf", at+"/"+k)
			}
		case []any:
			for _, x := range n {
				walk(x, inAllOf, at)
			}
		}
	}
	walk(schema, false, "")
	for name, def := range defs {
		if isSchemaMixin(def) && !used[name] {
			t.Errorf("$defs/%s is a mixin no definition lists", name)
		}
	}
}

// TestSchema_MixinComparisonIsNotVacuous shows the comparison above tells the
// classic mixin mistake apart: a definition that keeps additionalProperties:
// false while listing a mixin refuses the mixin's own keys, where the same
// keys written out are accepted.
func TestSchema_MixinComparisonIsNotVacuous(t *testing.T) {
	t.Parallel()
	schema := map[string]any{
		"$ref": "#/$defs/stream",
		"$defs": map[string]any{
			"shared": map[string]any{"$comment": "mixin: test", "properties": map[string]any{"line": map[string]any{"type": "integer"}}},
			"stream": map[string]any{
				"type":                 "object",
				"allOf":                []any{map[string]any{"$ref": "#/$defs/shared"}},
				"properties":           map[string]any{"trim": map[string]any{"type": "boolean"}},
				"additionalProperties": false,
			},
		},
	}
	doc := map[string]any{"line": 1}
	withMixins := compileSchemaDoc(t, schema, "")[0]
	flat := compileSchemaDoc(t, flattenSchemaMixins(t, schema), "")[0]
	if (withMixins.Validate(doc) == nil) == (flat.Validate(doc) == nil) {
		t.Fatal("additionalProperties: false beside a mixin judged the same as written out; the comparison would miss it")
	}
}
