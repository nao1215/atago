package cli

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/nao1215/atago/internal/report"
	"github.com/nao1215/atago/internal/spectest"
)

// The fixture pair under testdata/deprecated differs only in spelling:
// old.yaml writes the fixture's deprecated `legacy_contains` where new.yaml
// writes `contains`. Everything a run decides must come out the same, and the
// only difference anywhere is the warning. These tests declare a process-wide
// rename, so none of them runs in parallel.

const (
	deprecatedOld = "testdata/deprecated/old.yaml"
	deprecatedNew = "testdata/deprecated/new.yaml"
	// The fixture's two uses of the deprecated key.
	deprecatedUse1 = deprecatedOld + `:14:20: warning: ATG2109: "legacy_contains" is deprecated; use "contains" instead (the old key keeps working until at least v1.0.0)`
	deprecatedUse2 = deprecatedOld + `:20:13: warning: ATG2109: "legacy_contains" is deprecated; use "contains" instead (the old key keeps working until at least v1.0.0)`
	// The line a run closes stderr with when it warned.
	deprecatedSummary = "atago run: warnings: 2 (ATG2109: 2)\n"
)

var progressLine = regexp.MustCompile(`(?m)^[.FESXfx]+\n`)

var durations = regexp.MustCompile(`(duration_ms|peak_rss|time|elapsed)(&#34;|")?(: ?|=")[0-9.]+|[0-9.]+(ns|µs|ms|s)\b`)

// normalizeRun makes the reports of the two fixtures comparable: the spec
// path and timings are the only things allowed to differ.
func normalizeRun(s, path string) string {
	// The progress line's order follows which scenario finished first.
	s = progressLine.ReplaceAllString(s, "PROGRESS\n")
	s = strings.ReplaceAll(s, filepath.ToSlash(path), "SPEC")
	s = strings.ReplaceAll(s, path, "SPEC")
	return durations.ReplaceAllString(s, "TIME")
}

func runFixture(t *testing.T, args ...string) (stdout, stderr string, code int) {
	t.Helper()
	var out, errb bytes.Buffer
	code = Main(args, &out, &errb)
	return out.String(), errb.String(), code
}

func TestDeprecatedKey_RunsExactlyLikeItsReplacement(t *testing.T) {
	spectest.DeprecateFixtureKey(t)

	for _, format := range report.FormatNames() {
		for _, ci := range []bool{false, true} {
			args := []string{"run", "--report", format}
			if ci {
				args = append(args, "--ci")
			}
			oldOut, oldErr, oldCode := runFixture(t, append(args, deprecatedOld)...)
			newOut, newErr, newCode := runFixture(t, append(args, deprecatedNew)...)
			if oldCode != newCode {
				t.Errorf("%v: exit %d with the deprecated key, %d without", args, oldCode, newCode)
			}
			if oldCode != ExitFailures {
				t.Errorf("%v: exit %d, want %d (one scenario fails under either spelling)", args, oldCode, ExitFailures)
			}
			if strings.Contains(newErr, "ATG2109") || strings.Contains(newOut, "ATG2109") {
				t.Errorf("%v: the current spelling warned:\n%s%s", args, newErr, newOut)
			}
			// Each warning reaches a human once: under gha as the annotation
			// alone, everywhere else as the stderr line.
			wantOnStderr := 1
			if format == "gha" {
				wantOnStderr = 0
			}
			for _, want := range []string{deprecatedUse1, deprecatedUse2} {
				if got := strings.Count(oldErr, want); got != wantOnStderr {
					t.Errorf("%v: stderr carries %q %d times, want %d:\n%s", args, want, got, wantOnStderr, oldErr)
				}
			}
			if got := strings.Count(oldErr, deprecatedSummary); got != wantOnStderr {
				t.Errorf("%v: stderr carries the warning summary %d times, want %d:\n%s", args, got, wantOnStderr, oldErr)
			}
			if strings.Contains(newErr, "warnings:") || strings.Contains(newOut, "warnings:") {
				t.Errorf("%v: a run without warnings printed a warning summary:\n%s%s", args, newErr, newOut)
			}
			// The report may add the warnings and nothing else.
			gotOut := normalizeRun(dropWarnings(format, oldOut), deprecatedOld)
			wantOut := normalizeRun(dropWarnings(format, newOut), deprecatedNew)
			if gotOut != wantOut {
				t.Errorf("%v: report differs beyond the warnings:\n--- deprecated\n%s\n--- current\n%s", args, gotOut, wantOut)
			}
		}
	}
}

// dropWarnings removes what each format adds for a warning, so the rest of
// the report can be compared byte for byte.
func dropWarnings(format, out string) string {
	switch format {
	case "json":
		var doc map[string]any
		if err := json.Unmarshal([]byte(out), &doc); err != nil {
			return out
		}
		delete(doc, "warnings")
		b, err := json.MarshalIndent(doc, "", "  ")
		if err != nil {
			return out
		}
		return string(b) + "\n"
	case "gha", "tap", "junit":
		var keep []string
		for _, line := range strings.SplitAfter(out, "\n") {
			if strings.Contains(line, "ATG2109") || strings.HasPrefix(line, "::notice title=atago warnings::") {
				continue
			}
			keep = append(keep, line)
		}
		return strings.Join(keep, "")
	}
	return out
}

func TestDeprecatedKey_EachFormatCarriesTheWarning(t *testing.T) {
	spectest.DeprecateFixtureKey(t)

	out, _, _ := runFixture(t, "run", "--report", "json", deprecatedOld)
	var doc struct {
		Warnings []struct {
			Code    string `json:"code"`
			Path    string `json:"path"`
			Line    int    `json:"line"`
			Column  int    `json:"column"`
			Message string `json:"message"`
		} `json:"warnings"`
	}
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		t.Fatalf("json report: %v\n%s", err, out)
	}
	if len(doc.Warnings) != 2 || doc.Warnings[0].Code != "ATG2109" || doc.Warnings[0].Path != deprecatedOld ||
		doc.Warnings[0].Line != 14 || doc.Warnings[0].Column != 20 || doc.Warnings[1].Line != 20 {
		t.Errorf("json warnings = %+v", doc.Warnings)
	}

	out, _, _ = runFixture(t, "run", "--report", "gha", deprecatedOld)
	if !strings.Contains(out, "::warning file="+deprecatedOld+",line=14,col=20,title=ATG2109 deprecated key::") {
		t.Errorf("gha has no warning annotation on the key:\n%s", out)
	}

	// Written once, when the specs load, and not again by the report.
	if n := strings.Count(out, "::warning file="+deprecatedOld+",line=14,col=20,"); n != 1 {
		t.Errorf("gha annotates the key %d times, want 1:\n%s", n, out)
	}
	if strings.Index(out, "::warning file=") > strings.Index(out, "::notice title=atago::") {
		t.Errorf("gha annotations come after the report:\n%s", out)
	}
	if !strings.Contains(out, "::notice title=atago warnings::warnings: 2 (ATG2109: 2)\n") {
		t.Errorf("gha has no warning summary notice:\n%s", out)
	}

	// TAP consumers often drop comments, so the stderr line is the one copy.
	out, errOut, _ := runFixture(t, "run", "--report", "tap", deprecatedOld)
	if strings.Contains(out, "ATG2109") || strings.Contains(out, "warnings:") {
		t.Errorf("tap carries the warning in the stream as well as on stderr:\n%s", out)
	}
	if !strings.Contains(errOut, deprecatedUse1+"\n") {
		t.Errorf("tap run has no warning on stderr:\n%s", errOut)
	}

	out, _, _ = runFixture(t, "run", "--report", "junit", deprecatedOld)
	if !strings.Contains(out, "<system-err>"+strings.ReplaceAll(deprecatedUse1, `"`, "&#34;")) {
		t.Errorf("junit has no warning in the suite's system-err:\n%s", out)
	}
}

// The warnings are printed when the specs load, before the first scenario
// reports anything, so a long suite cannot bury them; the summary comes last.
func TestDeprecatedKey_WarnsBeforeTheRunAndSummarizesAfter(t *testing.T) {
	spectest.DeprecateFixtureKey(t)

	var both bytes.Buffer
	code := Main([]string{"run", "--parallel", "1", deprecatedOld}, &both, &both)
	if code != ExitFailures {
		t.Fatalf("exit %d, want %d:\n%s", code, ExitFailures, both.String())
	}
	out := both.String()
	warn := strings.Index(out, deprecatedUse1)
	first := progressLine.FindStringIndex(out)
	verdict := strings.Index(out, "FAILED:")
	summary := strings.Index(out, deprecatedSummary)
	if warn < 0 || first == nil || verdict < 0 || summary < 0 {
		t.Fatalf("missing a part (warning %d, progress %v, failure %d, summary %d):\n%s", warn, first, verdict, summary, out)
	}
	if warn > first[0] || warn > verdict {
		t.Errorf("the warning came after the run's output:\n%s", out)
	}
	if summary < verdict {
		t.Errorf("the warning summary came before the report:\n%s", out)
	}
}

func TestDeprecatedKey_ReadOnlyCommandsWarnAndDescribe(t *testing.T) {
	spectest.DeprecateFixtureKey(t)

	for _, cmd := range []string{"explain", "doc", "list", "manifest"} {
		out, errOut, code := runFixture(t, cmd, deprecatedOld, deprecatedOld)
		if code != ExitOK {
			t.Errorf("%s: exit %d\n%s", cmd, code, errOut)
		}
		// Given the same file twice, each place is still reported once.
		if strings.Count(errOut, deprecatedUse1) != 1 || strings.Count(errOut, deprecatedUse2) != 1 {
			t.Errorf("%s: stderr does not carry each warning once:\n%s", cmd, errOut)
		}
		if strings.Contains(out, "warning:") {
			t.Errorf("%s: a warning reached stdout:\n%s", cmd, out)
		}
	}

	out, _, _ := runFixture(t, "explain", deprecatedOld)
	if !strings.Contains(out, "  - "+deprecatedOld+":14:20: legacy_contains -> contains\n") {
		t.Errorf("explain does not name the deprecated key:\n%s", out)
	}
	out, _, _ = runFixture(t, "doc", deprecatedOld)
	if !strings.Contains(out, "Deprecated key: `legacy_contains` (line 14 of `"+deprecatedOld+"`) is deprecated; use `contains`.") {
		t.Errorf("doc does not name the deprecated key:\n%s", out)
	}
}

func TestDeprecatedKey_WithoutTheDeclarationItIsAnUnknownKey(t *testing.T) {
	_, errOut, code := runFixture(t, "run", deprecatedOld)
	if code != ExitParse || !strings.Contains(errOut, "ATG2005") {
		t.Errorf("exit %d, stderr:\n%s", code, errOut)
	}
}
