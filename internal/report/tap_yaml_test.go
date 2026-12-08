package report

import (
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/nao1215/atago/internal/assert"
	"github.com/nao1215/atago/internal/engine"
)

// tapDiagnostics returns the YAML documents between each "  ---" and "  ..."
// of a TAP stream, with the two-space block indentation removed.
func tapDiagnostics(t *testing.T, out string) []string {
	t.Helper()
	var docs []string
	var cur []string
	in := false
	for _, line := range strings.Split(out, "\n") {
		switch {
		case line == "  ---":
			in, cur = true, nil
		case line == "  ..." && in:
			docs = append(docs, strings.Join(cur, "\n")+"\n")
			in = false
		case in:
			cur = append(cur, strings.TrimPrefix(line, "  "))
		}
	}
	return docs
}

// TestTAPDiagnostic_IsValidYAML is the S10 regression: a diagnostic was
// written by hand as a literal block, so a noncharacter (U+FFFE, U+FFFF) that
// YAML forbids made it unparseable, a Unicode line or paragraph separator
// (U+2028, U+2029), which a YAML 1.1 reader takes as a line break, produced an
// unindented continuation, and a body whose first line was indented further
// than the next set an indentation the next line then broke.
func TestTAPDiagnostic_IsValidYAML(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, message, body string
		wantInData          []string
	}{
		{"noncharacters", "msg \uFFFE x \uFFFF", "a\uFFFEb\nc\uFFFFd", []string{"a", "b", "c", "d"}},
		{"line separators", "m\u2028n", "x\u2028y\u2029z\nnext", []string{"x", "y", "z", "next"}},
		{"indented first line", "m", "    indented\nnot indented\n  half", []string{"    indented", "not indented", "  half"}},
		{"looks like a terminator", "m", "...\n---\n  ...", []string{"..."}},
		{"bom and nel", "m\uFEFF", "a\u0085b\uFEFFc", []string{"a", "b", "c"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var b strings.Builder
			writeTAPDiagnostic(&b, tc.message, tc.body)
			docs := tapDiagnostics(t, b.String())
			if len(docs) != 1 {
				t.Fatalf("diagnostic blocks = %d, want 1:\n%s", len(docs), b.String())
			}
			var got struct {
				Message string `yaml:"message"`
				Data    string `yaml:"data"`
			}
			if err := yaml.Unmarshal([]byte(docs[0]), &got); err != nil {
				t.Fatalf("diagnostic is not valid YAML: %v\n%s", err, b.String())
			}
			for _, want := range tc.wantInData {
				if !strings.Contains(got.Data, want) {
					t.Errorf("data = %q, want it to keep %q", got.Data, want)
				}
			}
		})
	}
}

// TestTAP_FailureWithNoncharacterParses runs the S10 scenario end to end
// through Render: a failing stdout check whose actual output carries U+FFFE.
func TestTAP_FailureWithNoncharacterParses(t *testing.T) {
	t.Parallel()
	res := []*engine.SuiteResult{{Suite: "s", Status: engine.StatusFailed, Scenarios: []engine.ScenarioResult{{
		Name: "n", Status: engine.StatusFailed,
		Steps: []engine.StepResult{{Kind: "assert", Checks: []*assert.CheckResult{{
			Desc: "assert stdout equals x", Expected: "x", Actual: "a\uFFFEb\u2028c",
		}}}},
	}}}}
	out := render(t, FormatTAP, res[0])
	for _, doc := range tapDiagnostics(t, out) {
		var v map[string]any
		if err := yaml.Unmarshal([]byte(doc), &v); err != nil {
			t.Fatalf("diagnostic is not valid YAML: %v\n%s", err, out)
		}
	}
}
