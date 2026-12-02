package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/nao1215/atago/internal/assertdesc"
	"github.com/nao1215/atago/internal/spec"
)

// fileEqualsBoundary is the phrase every place that describes `equals` on a
// `file:` uses: it compares the bytes exactly until v1.0.0 (ATG2109) and
// normalizes CRLF and one trailing newline from then on, as on stdout.
const fileEqualsBoundary = "until v1.0.0"

// fileEqualsNormalizesToday lists claims that `equals` on a file already
// normalizes. matchers.md once said both pairs "work on every stream and on a
// file" next to the normalization rule, while the warning said the opposite.
var fileEqualsNormalizesToday = []string{
	"on every stream and on a file",
	"Both pairs work on every stream",
}

// TestDocs_FileEqualsStatesTheV1Boundary keeps the skill references, the Pages
// reference, the cookbook, the schema, and `atago explain` saying the same
// thing about `equals`/`not_equals` on a file: byte-exact until v1.0.0.
func TestDocs_FileEqualsStatesTheV1Boundary(t *testing.T) {
	t.Parallel()
	for _, path := range []string{
		"skills/atago/references/matchers.md",
		"skills/atago/references/failures.md",
		"website/content/reference.md",
		"doc/cookbook.md",
	} {
		// Wrapped prose breaks a phrase across lines; compare it unwrapped.
		doc := strings.Join(strings.Fields(readDoc(t, path)), " ")
		if !strings.Contains(doc, fileEqualsBoundary) {
			t.Errorf("%s does not say file equals compares bytes %q", path, fileEqualsBoundary)
		}
		for _, claim := range fileEqualsNormalizesToday {
			if strings.Contains(doc, claim) {
				t.Errorf("%s claims file equals already normalizes: %q", path, claim)
			}
		}
	}

	data, err := os.ReadFile("schema/atago.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	var schema map[string]any
	if err := json.Unmarshal(data, &schema); err != nil {
		t.Fatal(err)
	}
	defs, _ := schema["$defs"].(map[string]any)
	defOf := func(name string) map[string]any {
		def, _ := defs[name].(map[string]any)
		return def
	}
	propDesc := func(def, key string) string {
		props, _ := defOf(def)["properties"].(map[string]any)
		prop, _ := props[key].(map[string]any)
		desc, _ := prop["description"].(string)
		return desc
	}
	fileDesc, _ := defOf("file")["description"].(string)
	descs := map[string]string{
		"$defs/file":                          fileDesc,
		"$defs/streamMatchers/.../equals":     propDesc("streamMatchers", "equals"),
		"$defs/streamMatchers/.../not_equals": propDesc("streamMatchers", "not_equals"),
	}
	for _, m := range spec.DeprecatedMeanings() {
		descs["$defs/"+m.Def+"/.../"+m.Key] = propDesc(m.Def, m.Key)
	}
	for where, desc := range descs {
		if !strings.Contains(desc, fileEqualsBoundary) && !strings.Contains(desc, "From v1.0.0") {
			t.Errorf("schema %s does not name the v1.0.0 boundary for file equals: %q", where, desc)
		}
	}

	for _, key := range []string{"equals", "not_equals"} {
		f := &spec.FileAssert{Path: "out.txt"}
		v := "x"
		if key == "equals" {
			f.Equals = &v
		} else {
			f.NotEquals = &v
		}
		got := strings.Join(assertdesc.Describe(&spec.Assert{File: f}), "\n")
		if !strings.Contains(got, fileEqualsBoundary) {
			t.Errorf("atago explain describes file %s as %q, without %q", key, got, fileEqualsBoundary)
		}
	}
}
