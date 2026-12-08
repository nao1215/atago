package report

import (
	"strings"
	"testing"

	"github.com/nao1215/atago/internal/diag"
	"github.com/nao1215/atago/internal/engine"
	"github.com/nao1215/atago/internal/spec"
)

// A directory manifest's deprecated key reaches every suite under it, and
// junit reports it once, like the other formats.
func TestJUnit_AManifestWarningIsReportedOnce(t *testing.T) {
	t.Parallel()
	use := spec.DeprecatedUse{Code: diag.DeprecatedKey, File: "atago.project.yaml", Line: 3, Col: 5, Old: "file", New: "path"}
	own := spec.DeprecatedUse{Code: diag.DeprecatedKey, File: "b.atago.yaml", Line: 7, Col: 9, Old: "file", New: "path"}
	results := []*engine.SuiteResult{
		{Suite: "a", Deprecations: []spec.DeprecatedUse{use}},
		{Suite: "b", Deprecations: []spec.DeprecatedUse{use, own}},
	}
	root := buildJUnit(results, false, false, nil, "")
	var all strings.Builder
	for _, ts := range root.Suites {
		all.WriteString(ts.SystemErr + "\n")
	}
	if n := strings.Count(all.String(), "atago.project.yaml:3:5:"); n != 1 {
		t.Errorf("the manifest warning appears %d times:\n%s", n, all.String())
	}
	if !strings.Contains(all.String(), "b.atago.yaml:7:9:") {
		t.Errorf("the second suite's own warning is missing:\n%s", all.String())
	}
}
