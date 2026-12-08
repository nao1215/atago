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
		{"store file equals is not an assertion", specSteps("store: {name: v, from: {file: {path: a, text: true, equals: x}}}"), diag.IgnoredStoreKey, `"equals" selects nothing`},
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

// TestLoad_KeyWarningsSkipPayloads: a JSON body is data the step sends, so a key
// in it that happens to spell assert:, until:, or file: is not an assertion,
// and advice to rename it would change what the request sends.
func TestLoad_KeyWarningsSkipPayloads(t *testing.T) {
	t.Parallel()
	http := "version: \"1\"\nsuite: {name: x}\nrunners:\n  api: {type: http, base_url: \"http://127.0.0.1:1\"}\nscenarios:\n  - name: a\n    steps:\n"
	for _, tc := range []struct{ name, step string }{
		{"assert in a json body", "      - http: {runner: api, method: POST, path: /, json: {assert: {file: {path: a, equals: x}}}}\n"},
		{"until in a json body", "      - http: {runner: api, method: POST, path: /, json: {retry: {until: {file: {equals: x}}}}}\n"},
		{"weak matcher in a json body", "      - http: {runner: api, method: POST, path: /, json: {assert: {rows: {line: 1}}}}\n"},
		{"assert in an expected json value", "      - http: {runner: api, method: GET, path: /}\n      - assert: {body: {json: {path: $, equals: {assert: {file: {equals: x}}}}}}\n"},
	} {
		s, err := LoadBytes("t.atago.yaml", []byte(http+tc.step))
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if len(s.Deprecations) != 0 {
			t.Errorf("%s: payload read as an assertion: %+v", tc.name, s.Deprecations)
		}
	}
}

// TestLoad_StoreKeysThatSelectNothing: a store captures with its selector
// (json, matches, or trim on a stream; json or text on a file) and reads
// every other key without using it. `contains: REQUIRED, line: 2` next to a
// matches captured from the whole stream and required nothing, with no word
// from atago, so each such key warns where it is written.
func TestLoad_StoreKeysThatSelectNothing(t *testing.T) {
	t.Parallel()
	run := "run: {command: echo}"
	for _, tc := range []struct {
		name, store string
		want        []string // one warning per entry, in order
	}{
		{"stream matcher and line", `store: {name: v, from: {stdout: {matches: x, contains: REQUIRED, line: 2}}}`,
			[]string{`store.from.stdout: "contains" selects nothing`, `store.from.stdout: "line" selects nothing`}},
		{"stream count", `store: {name: v, from: {stdout: {json: {path: $.a}, count: 1}}}`,
			[]string{`store.from.stdout: "count" selects nothing`}},
		{"json comparison", `store: {name: v, from: {stdout: {json: {path: $.n, equals: 3}}}}`,
			[]string{`store.from.stdout.json: "equals" selects nothing`}},
		{"file assertion key", `store: {name: v, from: {file: {path: o, text: true, exists: true}}}`,
			[]string{`store.from.file: "exists" selects nothing`}},
		{"text false", `store: {name: v, from: {file: {path: o, text: false}}}`,
			[]string{`text: false still captures the whole file`}},
		{"selectors alone", `store: {name: v, from: {stdout: {matches: x}}}`, nil},
		{"trim false is a selector", `store: {name: v, from: {stdout: {trim: false}}}`, nil},
		{"file json", `store: {name: v, from: {file: {path: o, json: {path: $.a}}}}`, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s, err := LoadBytes("t.atago.yaml", []byte(specSteps(run, tc.store)))
			if err != nil {
				t.Fatalf("load: %v", err)
			}
			if len(s.Deprecations) != len(tc.want) {
				t.Fatalf("warnings = %+v, want %d", s.Deprecations, len(tc.want))
			}
			for i, want := range tc.want {
				d := s.Deprecations[i]
				if d.Code != diag.IgnoredStoreKey || !strings.Contains(d.Message(), want) || d.Line != 8 {
					t.Errorf("warning %d = %s at line %d: %s, want %s at line 8 containing %q", i, d.Code, d.Line, d.Message(), diag.IgnoredStoreKey, want)
				}
			}
		})
	}
}

// TestLoad_EmptySendIsDeprecated: `send: ""` transmits Ctrl-D, the absence of
// text standing for a control key. It keeps working and warns (ATG2109) at the
// key, wherever a session entry can be written.
func TestLoad_EmptySendIsDeprecated(t *testing.T) {
	t.Parallel()
	head := "version: \"1\"\nsuite: {name: x}\nscenarios:\n  - name: a\n    steps:\n"
	for _, tc := range []struct {
		name, src string
		line      int // 0 means no warning
	}{
		{"session entry", head + "      - pty: {command: cat, session: [{send: \"\"}]}\n", 6},
		{"block style", head + "      - pty:\n          command: cat\n          session:\n            - send: ''\n", 9},
		{"inside a repeat", head + "      - pty:\n          command: cat\n          session:\n            - repeat: {count: 1, steps: [{send: \"\"}]}\n", 9},
		{"in teardown", head + "      - run: {command: echo}\n    teardown:\n      - pty: {command: cat, session: [{send: \"\"}]}\n", 8},
		{"text", head + "      - pty: {command: cat, session: [{send: \"q\"}]}\n", 0},
		{"a variable that may be empty", head + "      - run: {command: echo}\n      - store: {name: v, from: {stdout: {trim: true}}}\n      - pty: {command: cat, session: [{send: \"${v}\"}]}\n", 0},
		{"the key form", head + "      - pty: {command: cat, session: [{send: {key: ctrl-d}}]}\n", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s, err := LoadBytes("t.atago.yaml", []byte(tc.src))
			if err != nil {
				t.Fatalf("load: %v", err)
			}
			if tc.line == 0 {
				if len(s.Deprecations) != 0 {
					t.Errorf("unexpected warnings %+v", s.Deprecations)
				}
				return
			}
			if len(s.Deprecations) != 1 {
				t.Fatalf("warnings = %+v, want one", s.Deprecations)
			}
			d := s.Deprecations[0]
			if d.Code != diag.DeprecatedKey || d.Line != tc.line || !strings.Contains(d.Message(), `write send: {key: ctrl-d}`) {
				t.Errorf("warning = %s at line %d: %s", d.Code, d.Line, d.Message())
			}
		})
	}
}
