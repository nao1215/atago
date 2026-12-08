package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/nao1215/atago/internal/spec"
	"github.com/nao1215/atago/internal/spectest"
)

// deprecationProblems checks that schema marks every deprecated key the way
// an editor needs to see it: the old key is still a property of its
// definition (so a spec using it validates), it carries "deprecated": true (so
// the editor strikes it through), and its description names the replacement.
func deprecationProblems(schema map[string]any, keys []spec.DeprecatedKey) []string {
	var out []string
	defs, _ := schema["$defs"].(map[string]any)
	for _, d := range keys {
		def, _ := defs[d.Def].(map[string]any)
		props := schemaProperties(def, defs)
		prop, ok := props[d.Old].(map[string]any)
		if !ok {
			out = append(out, fmt.Sprintf("$defs/%s has no property %q; a deprecated key stays in the schema until it is removed", d.Def, d.Old))
			continue
		}
		if dep, _ := prop["deprecated"].(bool); !dep {
			out = append(out, fmt.Sprintf("$defs/%s/properties/%s is not marked \"deprecated\": true", d.Def, d.Old))
		}
		desc, _ := prop["description"].(string)
		if !strings.Contains(desc, "`"+d.New+"`") || !strings.Contains(strings.ToLower(desc), "deprecated") {
			out = append(out, fmt.Sprintf("$defs/%s/properties/%s's description has to say it is deprecated and name `%s`", d.Def, d.Old, d.New))
		}
		if _, ok := props[d.New]; !ok {
			out = append(out, fmt.Sprintf("$defs/%s has no property %q for the deprecated %q to point at", d.Def, d.New, d.Old))
		}
	}
	return out
}

// TestSchema_DeprecatedKeysAreMarked holds the published schema to the
// registry in internal/spec/deprecated.go.
func TestSchema_DeprecatedKeysAreMarked(t *testing.T) {
	data, err := os.ReadFile("schema/atago.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	var schema map[string]any
	if err := json.Unmarshal(data, &schema); err != nil {
		t.Fatal(err)
	}
	for _, p := range deprecationProblems(schema, spec.DeprecatedKeys()) {
		t.Error(p)
	}
}

// TestSchema_DeprecationCheckCatchesAnUnmarkedKey proves the check above is
// not vacuous while atago deprecates nothing, using the test-only rename.
func TestSchema_DeprecationCheckCatchesAnUnmarkedKey(t *testing.T) {
	keys := []spec.DeprecatedKey{spectest.FixtureDeprecatedKey}
	marked := map[string]any{"$defs": map[string]any{"stream": map[string]any{"properties": map[string]any{
		"contains": map[string]any{},
		"legacy_contains": map[string]any{
			"deprecated":  true,
			"description": "Deprecated: use `contains`.",
		},
	}}}}
	if p := deprecationProblems(marked, keys); len(p) != 0 {
		t.Errorf("a correctly marked key was refused: %v", p)
	}
	for name, prop := range map[string]any{
		"not marked":            map[string]any{"description": "Deprecated: use `contains`."},
		"replacement not named": map[string]any{"deprecated": true, "description": "Deprecated."},
	} {
		schema := map[string]any{"$defs": map[string]any{"stream": map[string]any{"properties": map[string]any{
			"contains": map[string]any{}, "legacy_contains": prop,
		}}}}
		if len(deprecationProblems(schema, keys)) == 0 {
			t.Errorf("%s: the check accepted it", name)
		}
	}
	missing := map[string]any{"$defs": map[string]any{"stream": map[string]any{"properties": map[string]any{"contains": map[string]any{}}}}}
	if len(deprecationProblems(missing, keys)) == 0 {
		t.Error("a deprecated key missing from the schema was accepted")
	}
}

// TestDocs_DeprecationPolicyIsPublished keeps the reference page's promise in
// the words the registry uses, and its list of deprecated keys in step with
// the registry: a rename that lands without the page saying so would leave a
// warning pointing at documentation that does not mention the key.
func TestDocs_DeprecationPolicyIsPublished(t *testing.T) {
	ref := readDoc(t, "website/content/reference.md")
	if !strings.Contains(ref, spec.DeprecationPolicy) {
		t.Errorf("website/content/reference.md does not state the deprecation policy as written in spec.DeprecationPolicy:\n%s", spec.DeprecationPolicy)
	}
	keys := spec.DeprecatedKeys()
	const none = "No key is deprecated at present."
	if got := strings.Contains(ref, none); got != (len(keys) == 0) {
		t.Errorf("website/content/reference.md says %q = %t, but %d keys are deprecated", none, got, len(keys))
	}
	for _, d := range keys {
		row := fmt.Sprintf("`%s.%s` → `%s`", d.Def, d.Old, d.New)
		if !strings.Contains(ref, row) {
			t.Errorf("website/content/reference.md does not list the deprecated key as %s", row)
		}
	}
	for _, m := range spec.DeprecatedMeanings() {
		row := fmt.Sprintf("`%s.%s` → `%s`", m.Def, m.Key, m.Use)
		if !strings.Contains(ref, row) {
			t.Errorf("website/content/reference.md does not list the key whose meaning moves as %s", row)
		}
	}
}

// TestSchema_DeprecatedMeaningsAreMarked holds the schema to the keys whose
// meaning moves at v1.0.0: the key is marked deprecated, and its description
// names the key that keeps today's meaning.
func TestSchema_DeprecatedMeaningsAreMarked(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile("schema/atago.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	var schema map[string]any
	if err := json.Unmarshal(data, &schema); err != nil {
		t.Fatal(err)
	}
	defs, _ := schema["$defs"].(map[string]any)
	for _, m := range spec.DeprecatedMeanings() {
		def, _ := defs[m.Def].(map[string]any)
		props := schemaProperties(def, defs)
		prop, _ := props[m.Key].(map[string]any)
		if dep, _ := prop["deprecated"].(bool); !dep {
			t.Errorf("$defs/%s/properties/%s is not marked \"deprecated\": true", m.Def, m.Key)
		}
		if desc, _ := prop["description"].(string); !strings.Contains(desc, "`"+m.Use+"`") || !strings.Contains(desc, "v1.0.0") {
			t.Errorf("$defs/%s/properties/%s's description has to name `%s` and say what changes at v1.0.0", m.Def, m.Key, m.Use)
		}
		if _, ok := props[m.Use]; !ok {
			t.Errorf("$defs/%s has no property %q", m.Def, m.Use)
		}
	}
}

// TestDeprecatedValues_AreDocumented holds the schema and the reference page
// to the deprecated values: every place the schema describes the key says the
// value is deprecated and names the form to write, and the reference page
// lists it, so the warning never points at documentation that still teaches
// the old form.
func TestDeprecatedValues_AreDocumented(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile("schema/atago.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	var schema map[string]any
	if err := json.Unmarshal(data, &schema); err != nil {
		t.Fatal(err)
	}
	defs, _ := schema["$defs"].(map[string]any)
	ref := readDoc(t, "website/content/reference.md")
	for _, v := range spec.DeprecatedValues() {
		found := 0
		forEachProperty(defs[v.Def], v.Key, func(prop map[string]any) {
			found++
			desc, _ := prop["description"].(string)
			if !strings.Contains(desc, "`"+v.Use+"`") || !strings.Contains(desc, "deprecated") {
				t.Errorf("$defs/%s: a %q description has to say %s is deprecated and name `%s`: %s", v.Def, v.Key, v.Value, v.Use, desc)
			}
		})
		if found == 0 {
			t.Errorf("$defs/%s has no property %q", v.Def, v.Key)
		}
		row := fmt.Sprintf("`%s.%s: %s` → `%s`", v.Def, v.Key, v.Value, v.Use)
		if !strings.Contains(ref, row) {
			t.Errorf("website/content/reference.md does not list the deprecated value as %s", row)
		}
	}
}

// forEachProperty calls fn with every schema property named key under node.
func forEachProperty(node any, key string, fn func(map[string]any)) {
	switch n := node.(type) {
	case map[string]any:
		if props, ok := n["properties"].(map[string]any); ok {
			if p, ok := props[key].(map[string]any); ok {
				fn(p)
			}
		}
		for _, v := range n {
			forEachProperty(v, key, fn)
		}
	case []any:
		for _, v := range n {
			forEachProperty(v, key, fn)
		}
	}
}
