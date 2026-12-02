package main

import (
	"os"
	"strings"
	"testing"

	"github.com/nao1215/atago/internal/loader"
	"github.com/nao1215/atago/internal/yaml"
)

// deprecationCatalogue is the one spec allowed to write a deprecated key: the
// error-code catalogue proves ATG2109 with an inner spec that writes one.
const deprecationCatalogue = "test/e2e/atago/error_codes.atago.yaml"

// TestShippedSpecs_WriteNoDeprecatedKey keeps atago's own specs, and the inner
// specs they write as fixtures, on the current key names: a copy-pasted
// example should not teach a spelling that warns.
func TestShippedSpecs_WriteNoDeprecatedKey(t *testing.T) {
	t.Parallel()
	for _, p := range shippedSpecPaths(t) {
		s, err := loader.Load(p)
		if err == nil {
			for _, d := range s.Deprecations {
				t.Errorf("%s:%d:%d writes the deprecated %q; use %q", d.File, d.Line, d.Col, d.Old, d.New)
			}
		}
		if p == deprecationCatalogue {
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
				t.Errorf("%s: an inner spec writes the deprecated %q at its line %d; use %q", p, d.Old, d.Line, d.New)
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
