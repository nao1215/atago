package loader

import (
	"strings"
	"testing"
)

func TestGeometryAndSetValidation(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ step, hint string }{
		{`assert: {file: {path: x, json_lines: {path: $.id, ordered: {path: '[', direction: ascending, type: string}}}}`, "ordered.path"},
		{`assert: {file: {path: x, json_lines: {path: $.id, set: {relation: equals, values: [], json_lines: ['']}}}}`, "exactly one"},
		{`assert: {file: {path: x, json_lines: {path: $.id, set: {relation: equals, values: [], path: $.key}}}}`, "requires json_lines"},
		{`pty: {command: sh, session: [{expect_screen: {geometry: [{left: {matches: x, measure: bytes}, op: eq, right: {value: 2}}]}}]}`, "measure"},
		{`pty: {command: sh, session: [{expect_screen: {geometry: [{left: {matches: x, measure: width}, op: ne, right: {value: 2}}]}}]}`, "op"},
		{`pty: {command: sh, session: [{expect_screen: {geometry: [{left: {matches: '[', measure: width}, op: eq, right: {value: 2}}]}}]}`, "invalid regex"},
		{`pty: {command: sh, session: [{expect_screen: {geometry: [{left: {matches: x, measure: width, row: -1}, op: eq, right: {value: 2}}]}}]}`, "row"},
		{`pty: {command: sh, session: [{expect_screen: {geometry: [{left: {matches: x, value: 1}, op: eq, right: {value: 2}}]}}]}`, "cannot combine"},
		{`pty: {command: sh, session: [{expect_screen: {geometry: [{left: {matches: x, measure: width}, op: eq, right: {value: -1}}]}}]}`, "nonnegative"},
		{`pty: {command: sh, graphics: kitty, session: [{expect_screen: {images: {regions: [{after: x, min_count: 1}]}}}]}`, "before"},
		{`pty: {command: sh, graphics: kitty, session: [{expect_screen: {images: {regions: [{after: x, before: y, min_count: 0}]}}}]}`, "min_count"},
	} {
		t.Run(tc.step, func(t *testing.T) {
			t.Parallel()
			_, err := LoadBytes("geometry.atago.yaml", []byte(policySpec(tc.step)))
			if err == nil || !strings.Contains(err.Error(), tc.hint) {
				t.Fatalf("%v; want %s", err, tc.hint)
			}
		})
	}
}
