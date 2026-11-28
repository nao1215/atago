package assert

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nao1215/atago/internal/spec"
)

func TestJSONLines(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, data string
		rule       spec.JSONLinesAssert
		hint       string
	}{
		{"valid", "{}\r\nnull\n3", spec.JSONLinesAssert{}, ""},
		{"empty", "", spec.JSONLinesAssert{}, ""},
		{"blank", "{}\n\n", spec.JSONLinesAssert{}, "line 2"},
		{"trailing", "{} {}", spec.JSONLinesAssert{}, "line 1"},
		{"duplicate", "{\"id\":1}\n{\"id\":1.0}\n", spec.JSONLinesAssert{Path: "$.id", Unique: true}, "lines 1 and 2"},
		{"missing path", "{}", spec.JSONLinesAssert{Path: "$.id", Unique: true}, "selected 0 values"},
		{"multiple path", "[1,2]", spec.JSONLinesAssert{Path: "$[*]", Unique: true}, "selected 2 values"},
		{"large numbers", "9007199254740993\n9007199254740992", spec.JSONLinesAssert{Path: "$", Ordered: &spec.JSONLinesOrder{Direction: "ascending", Type: "number"}}, "lines 1 and 2"},
		{"descending", "2\n1\n1", spec.JSONLinesAssert{Path: "$", Ordered: &spec.JSONLinesOrder{Direction: "descending", Type: "number"}}, ""},
		{"numeric string refused", "\"2\"", spec.JSONLinesAssert{Path: "$", Ordered: &spec.JSONLinesOrder{Direction: "ascending", Type: "number"}}, "requires JSON numbers"},
		{"string order", "\"a\"\n\"b\"", spec.JSONLinesAssert{Path: "$", Ordered: &spec.JSONLinesOrder{Direction: "ascending", Type: "string"}}, ""},
		{"time zones", "\"2026-01-01T01:00:00+01:00\"\n\"2026-01-01T00:00:01Z\"", spec.JSONLinesAssert{Path: "$", Ordered: &spec.JSONLinesOrder{Direction: "ascending", Type: "time"}}, ""},
		{"bad time", "\"yesterday\"", spec.JSONLinesAssert{Path: "$", Ordered: &spec.JSONLinesOrder{Direction: "ascending", Type: "time"}}, "line 1"},
		{"set diagnostic", "1\n3", spec.JSONLinesAssert{Path: "$", Set: &spec.JSONLinesSet{Relation: "equals", From: "[1,2]"}}, "missing members [2]; extra members [3 (line 2)]"},
		{"subset", "1\n1", spec.JSONLinesAssert{Path: "$", Set: &spec.JSONLinesSet{Relation: "subset_of", From: "[1,2]"}}, ""},
		{"superset", "1\n2", spec.JSONLinesAssert{Path: "$", Set: &spec.JSONLinesSet{Relation: "contains", From: "[1]"}}, ""},
		{"invalid reference", "1", spec.JSONLinesAssert{Path: "$", Set: &spec.JSONLinesSet{Relation: "equals", From: "null"}}, "JSON array"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			cr := checkJSONLines("stdout", []byte(tc.data), &tc.rule, Env{})
			if cr.OK != (tc.hint == "") || !strings.Contains(cr.Hint, tc.hint) {
				t.Fatalf("%+v", cr)
			}
		})
	}
}

func TestJSONLinesReferenceFileAndInline(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "ids.json"), []byte(`[2,1]`), 0600); err != nil {
		t.Fatal(err)
	}
	vals := []any{1, 2}
	for _, s := range []*spec.JSONLinesSet{{Relation: "equals", File: "ids.json"}, {Relation: "equals", Values: &vals}} {
		cr := checkJSONLines("stdout", []byte("1\n2"), &spec.JSONLinesAssert{Path: "$", Set: s}, Env{Workdir: dir})
		if !cr.OK {
			t.Fatalf("%+v", cr)
		}
	}
}
