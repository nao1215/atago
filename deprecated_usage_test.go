package main

import (
	"os"
	"strings"
	"testing"

	"github.com/nao1215/atago/internal/loader"
	"github.com/nao1215/atago/internal/yaml"
)

// warningFixtures are the specs allowed to write a deprecated key in an inner
// spec: the error-code catalog proves ATG2109 with one, and the run-feedback
// spec shows how a run prints, counts, and routes the warning.
var warningFixtures = map[string]bool{
	"test/e2e/atago/error_codes.atago.yaml":  true,
	"test/e2e/atago/run_feedback.atago.yaml": true,
}

// TestShippedSpecs_WriteNoDeprecatedKey keeps atago's own specs, and the inner
// specs they write as fixtures, on the current key names: a copy-pasted
// example should not teach a spelling that warns.
func TestShippedSpecs_WriteNoDeprecatedKey(t *testing.T) {
	t.Parallel()
	for _, p := range shippedSpecPaths(t) {
		s, err := loader.Load(p)
		if err == nil {
			for _, d := range s.Deprecations {
				t.Errorf("%s:%d:%d: %s: %s", d.File, d.Line, d.Col, d.Code, d.Message())
			}
		}
		if warningFixtures[p] {
			continue
		}
		var doc any
		raw, rerr := os.ReadFile(p)
		if rerr != nil || yaml.Unmarshal(raw, &doc) != nil {
			continue
		}
		forEachInnerSpec(doc, func(body string) {
			inner, err := loader.LoadBytes(p+" (inner spec)", []byte(body))
			if err != nil {
				return
			}
			for _, d := range inner.Deprecations {
				t.Errorf("%s: an inner spec warns at its line %d: %s: %s", p, d.Line, d.Code, d.Message())
			}
		})
	}
}

// forEachInnerSpec calls fn with every string in doc that is itself a spec.
func forEachInnerSpec(v any, fn func(string)) {
	switch n := v.(type) {
	case map[string]any:
		for _, x := range n {
			forEachInnerSpec(x, fn)
		}
	case []any:
		for _, x := range n {
			forEachInnerSpec(x, fn)
		}
	case string:
		if strings.Contains(n, "scenarios:") && strings.Contains(n, "version:") {
			fn(n)
			var doc any
			if yaml.Unmarshal([]byte(n), &doc) == nil {
				forEachInnerSpec(doc, fn)
			}
		}
	}
}
