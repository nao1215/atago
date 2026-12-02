package loader

import (
	"reflect"
	"strings"
	"testing"

	"github.com/nao1215/atago/internal/spec"
)

// A store source reads into its own selector types, but it accepts exactly
// the YAML it accepted when it reused the assertion structs: every stream key
// on a stream source, the old file-assertion keys on a file source.
func TestStoreSelector_AcceptsTheKeysItAlwaysDid(t *testing.T) {
	t.Parallel()
	accepted := []struct {
		name, step string
		check      func(*spec.StoreFrom) bool
	}{
		{"stdout json", `store: {name: v, from: {stdout: {json: {path: $.a}}}}`,
			func(f *spec.StoreFrom) bool { return len(f.Stdout.JSON) == 1 && f.Stdout.JSON[0].Path == "$.a" }},
		{"stdout matches", `store: {name: v, from: {stdout: {matches: 'id=(\d+)'}}}`,
			func(f *spec.StoreFrom) bool { return f.Stdout.Matches != nil && *f.Stdout.Matches == `id=(\d+)` }},
		{"stdout trim", `store: {name: v, from: {stdout: {trim: false}}}`,
			func(f *spec.StoreFrom) bool { return f.Stdout.Trim != nil && !*f.Stdout.Trim }},
		{"an assertion matcher next to the selector is read and ignored", `store: {name: v, from: {stdout: {matches: 'x', contains: y, line: 1}}}`,
			func(f *spec.StoreFrom) bool { return reflect.DeepEqual(f.Stdout.Ignored, []string{"contains", "line"}) }},
		{"file json", `store: {name: v, from: {file: {path: o.json, json: {path: $.a}}}}`,
			func(f *spec.StoreFrom) bool { return f.File.Path == "o.json" && len(f.File.JSON) == 1 }},
		{"file text with an old assertion key", `store: {name: v, from: {file: {path: o.txt, text: true, exists: true}}}`,
			func(f *spec.StoreFrom) bool {
				return f.File.Text != nil && reflect.DeepEqual(f.File.Ignored, []string{"exists"})
			}},
	}
	for _, tt := range accepted {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s, err := LoadBytes("t.atago.yaml", []byte(specSteps("run: {command: echo}", tt.step)))
			if err != nil {
				t.Fatalf("load: %v", err)
			}
			if from := s.Scenarios[0].Steps[1].Store.From; !tt.check(from) {
				t.Errorf("decoded %+v", from)
			}
		})
	}

	refused := []struct{ name, step, want string }{
		// A file assertion gained the stream matchers; a store file source did
		// not, so they stay unknown keys there.
		{"file source has no matches", `store: {name: v, from: {file: {path: o.txt, matches: x}}}`, "ATG2005"},
		{"stdout source has no equals_file", `store: {name: v, from: {stdout: {equals_file: x}}}`, "ATG2005"},
		{"json_lines is an assertion", `store: {name: v, from: {stdout: {json_lines: {unique: true}}}}`, "json_lines is an assertion"},
		{"file json_lines is an assertion", `store: {name: v, from: {file: {path: o, json_lines: {unique: true}}}}`, "json_lines is an assertion"},
		{"two selectors", `store: {name: v, from: {stdout: {matches: x, trim: true}}}`, "exactly one selector"},
		{"no selector", `store: {name: v, from: {stdout: {contains: x}}}`, "must set a json path"},
	}
	for _, tt := range refused {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, err := LoadBytes("t.atago.yaml", []byte(specSteps("run: {command: echo}", tt.step)))
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("err = %v, want %q", err, tt.want)
			}
		})
	}
}
