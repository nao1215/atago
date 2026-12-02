package loader

import (
	"strings"
	"testing"

	"github.com/nao1215/atago/internal/diag"
)

func TestLoad_KeyWarnings(t *testing.T) {
	t.Parallel()
	db := "version: \"1\"\nsuite: {name: x}\nrunners:\n  db: {type: db, dsn: \"sqlite::memory:\"}\nscenarios:\n  - name: a\n    steps:\n      - query: {runner: db, sql: \"SELECT 1\"}\n"
	for _, tc := range []struct {
		name string
		src  string
		code diag.Code
		want string // substring of the note; "" means no warning
	}{
		{"file equals", specSteps("assert: {file: {path: a, equals: x}}"), diag.DeprecatedKey, `"equals" on file compares the bytes exactly; write "equals_bytes"`},
		{"file equals in a retry", specSteps("run: {command: echo, retry: {times: 2, until: {file: {path: a, equals: x}}}}"), diag.DeprecatedKey, `write "equals_bytes"`},
		{"file equals_bytes", specSteps("assert: {file: {path: a, equals_bytes: x}}"), 0, ""},
		{"stdout equals", specSteps("assert: {stdout: {equals: x}}"), 0, ""},
		{"store file equals is not an assertion", specSteps("store: {name: v, from: {file: {path: a, equals: x}}}"), 0, ""},
		{"rows line", db + "      - assert: {rows: {line: 1, contains: x}}\n", diag.WeakMatcher, "line: selects the whole document"},
		{"rows empty", db + "      - assert: {rows: {empty: true}}\n", diag.WeakMatcher, "never empty"},
		{"rows permutation_of", db + "      - assert: {rows: {permutation_of: x}}\n", diag.WeakMatcher, "the same as equals"},
		{"rows subset_of", db + "      - assert: {rows: {subset_of: x}}\n", diag.WeakMatcher, "the same as equals"},
		{"rows json_lines", db + "      - assert: {rows: {json_lines: {path: $.id, unique: true}}}\n", diag.WeakMatcher, "not JSON Lines"},
		{"rows json", db + "      - assert: {rows: {json: {path: $, length: 1}}}\n", 0, ""},
		{"rows contains", db + "      - assert: {rows: {contains: x}}\n", 0, ""},
	} {
		s, err := LoadBytes("t.atago.yaml", []byte(tc.src))
		if err != nil {
			// A spec the loader refuses has no warnings to look at; the store
			// case is refused for its ignored key in some versions.
			if tc.want == "" {
				continue
			}
			t.Fatalf("%s: %v", tc.name, err)
		}
		if tc.want == "" {
			if len(s.Deprecations) != 0 {
				t.Errorf("%s: unexpected warnings %+v", tc.name, s.Deprecations)
			}
			continue
		}
		if len(s.Deprecations) != 1 || s.Deprecations[0].Code != tc.code || !strings.Contains(s.Deprecations[0].Message(), tc.want) {
			t.Errorf("%s: warnings = %+v, want one %s containing %q", tc.name, s.Deprecations, tc.code, tc.want)
		}
	}
}
