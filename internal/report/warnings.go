package report

import (
	"fmt"
	"path/filepath"

	"github.com/nao1215/atago/internal/diag"
	"github.com/nao1215/atago/internal/engine"
)

// Warning is something a run reports without it changing any result or the
// exit status: today, a spec that writes a deprecated key (ATG2109).
type Warning struct {
	Code diag.Code
	// File, Line, and Col locate what the warning is about, the line and
	// column counted from 1.
	File      string
	Line, Col int
	// Message says what is wrong and what to do, without the position.
	Message string
}

// Text renders the warning the way atago prints it on standard error, in the
// "file:line:col: warning: CODE: message" shape editors and CI log matchers
// recognize. The path is written with forward slashes on every OS, as the
// reports write spec paths.
func (w Warning) Text() string {
	return fmt.Sprintf("%s:%d:%d: %s", filepath.ToSlash(w.File), w.Line, w.Col, w.Code.Warn(w.Message))
}

// Warnings collects the warnings of a run, in result order and each place once:
// a directory manifest writing a deprecated key is carried by every spec under
// it, and is still one thing for the author to fix.
func Warnings(results []*engine.SuiteResult) []Warning {
	var out []Warning
	seen := map[string]bool{}
	for _, res := range results {
		if res == nil {
			continue
		}
		for _, d := range res.Deprecations {
			key := fmt.Sprintf("%s:%d:%d", d.File, d.Line, d.Col)
			if seen[key] {
				continue
			}
			seen[key] = true
			out = append(out, Warning{Code: d.Code, File: d.File, Line: d.Line, Col: d.Col, Message: d.Message()})
		}
	}
	return out
}
