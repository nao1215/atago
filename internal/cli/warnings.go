package cli

import (
	"fmt"
	"io"

	"github.com/nao1215/atago/internal/engine"
	"github.com/nao1215/atago/internal/report"
	"github.com/nao1215/atago/internal/spec"
)

// specWarnings prints the warnings of the specs a read-only command loads
// (explain, doc, list, manifest) on standard error, each place once across the
// whole command: a directory manifest's deprecated key is carried by every spec
// under it. They never change the exit status, and stdout stays exactly what
// it is without them.
type specWarnings struct {
	stderr io.Writer
	seen   map[string]bool
}

func newSpecWarnings(stderr io.Writer) *specWarnings {
	return &specWarnings{stderr: stderr, seen: map[string]bool{}}
}

func (w *specWarnings) report(s *spec.Spec) {
	for _, wn := range report.Warnings([]*engine.SuiteResult{{Deprecations: s.Deprecations}}) {
		key := fmt.Sprintf("%s:%d:%d", wn.File, wn.Line, wn.Col)
		if w.seen[key] {
			continue
		}
		w.seen[key] = true
		fmt.Fprintln(w.stderr, wn.Text())
	}
}
