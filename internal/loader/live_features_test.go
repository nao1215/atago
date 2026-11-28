package loader

import (
	"strings"
	"testing"
)

func TestLiveFeatureValidation(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ step, field string }{
		{`assert: {stdout: {json_lines: {unique: true}}}`, "path"},
		{`assert: {stdout: {json_lines: {path: "$.id", ordered: {direction: up, type: number}}}}`, "direction"},
		{`assert: {stdout: {json_lines: {path: "$.id", set: {relation: equals, values: [], from: "[]"}}}}`, "exactly one"},
		{`pty: {command: cat, session: [{repeat: {count: 0, steps: [{send: x}]}}]}`, "count"},
		{`pty: {command: cat, session: [{repeat: {until: {contains: end}, steps: [{send: x}]}}]}`, "max_count"},
		{`pty: {command: cat, session: [{repeat: {count: 2, steps: [{send: x, expect_screen: {contains: x}}]}}]}`, "exactly one"},
		{`pty: {command: cat, session: [{expect_screen: {images: {within: {row: 0}, min_count: 1}}}]}`, "within"},
		{`pty: {command: cat, session: [{expect_screen: {images: {min_frames: 2}}}]}`, "window"},
		{`run: {command: echo, max_rss: -1}`, "max_rss"},
	} {
		t.Run(tc.field+tc.step, func(t *testing.T) {
			t.Parallel()
			_, err := Load(writeTemp(t, policySpec(tc.step)))
			if err == nil || !strings.Contains(err.Error(), tc.field) || !strings.Contains(err.Error(), ".yaml:") || !strings.Contains(err.Error(), "line 7, column ") {
				t.Fatalf("error=%v", err)
			}
		})
	}
}
