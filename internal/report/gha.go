package report

import (
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/nao1215/atago/internal/diag"
	"github.com/nao1215/atago/internal/engine"
	"github.com/nao1215/atago/internal/plural"
)

// writeGHA emits GitHub Actions workflow-command annotations, so
// failures surface inline in the Actions UI. One `::error::` line per failed or
// errored scenario, plus a final `::notice::` summary. Rendered by Render
// (FormatGHA).
func writeGHA(w io.Writer, results []*engine.SuiteResult, allowFlaky, allowXPass bool, loadFailures []LoadFailure, snapsUpdated int, emptySelection string, warningsAnnounced bool) error {
	var b strings.Builder
	if emptySelection != "" {
		fmt.Fprintf(&b, "::error title=atago::%s\n", ghaEscapeData(oneLine(emptySelection)))
	}
	var agg engine.Counts
	var total int
	// A spec that never parsed produced no scenario to annotate, so annotate the
	// file itself, as an error matching the non-zero exit.
	for _, lf := range loadFailures {
		// The one annotation that has a file to point at: `file=` puts it on the
		// spec in the Actions UI, where a scenario failure has only a title.
		fmt.Fprintf(&b, "::error file=%s,title=%s::%s\n",
			ghaEscapeProp(lf.SpecPath), ghaEscapeProp(lf.SpecPath),
			ghaEscapeData("spec failed to load: "+oneLine(lf.Message)))
	}
	for _, res := range results {
		if res.SecurityViolation {
			fmt.Fprintf(&b, "::error title=%s::security policy violated\n", ghaEscapeProp(res.Suite+" / security policy"))
			agg.Errored++
			total++
		}
		for i := range res.Scenarios {
			sc := &res.Scenarios[i]
			switch sc.Status {
			case engine.StatusFailed:
				fmt.Fprintf(&b, "::error title=%s::%s\n",
					ghaEscapeProp(res.Suite+" / "+sc.Name), ghaEscapeData(firstFailureMessage(sc)+" — "+oneLine(detailText(sc))))
			case engine.StatusError:
				writeGHAError(&b, res.Suite, sc)
			case engine.StatusFlaky:
				b.WriteString(ghaFlakyAnnotation(res.Suite, sc, allowFlaky))
			case engine.StatusXPass:
				// An error annotation, matching the exit code: the fix landed and
				// the scenario has to be promoted, which nobody does for a notice.
				// Under --allow-xpass the exit code is 0, so the annotation drops
				// to a warning rather than failing a job that passed.
				kind := "error"
				if allowXPass {
					kind = "warning"
				}
				fmt.Fprintf(&b, "::%s title=%s::%s\n",
					kind, ghaEscapeProp(res.Suite+" / "+sc.Name), ghaEscapeData(xpassMessage(sc)))
			case engine.StatusXFail:
				// A notice, not a warning: a known bug that is still broken is the
				// expected outcome, and a warning per known bug would train
				// reviewers to ignore the annotation channel.
				fmt.Fprintf(&b, "::notice title=%s::%s\n",
					ghaEscapeProp(res.Suite+" / "+sc.Name), ghaEscapeData("xfail: "+expectFailSummary(sc)))
			case engine.StatusPassed, engine.StatusSkipped:
				// No annotation. Annotating every green or gated scenario would
				// bury the ones a reviewer has to act on, which is the only
				// thing the annotation channel is good for.
			}
			// A failed teardown never changes the verdict or the exit code, so
			// it is a warning — the flaky pattern: green for the job, loud in
			// the annotations. Silence here meant a green Actions run with no
			// trace that cleanup of external resources failed.
			if msg := firstStepFailureMessage(sc.Teardown); msg != "" {
				fmt.Fprintf(&b, "::warning title=%s::%s\n",
					ghaEscapeProp(res.Suite+" / "+sc.Name),
					ghaEscapeData("teardown failed: "+msg+" — "+oneLine(stepsDetailText(sc.Teardown))))
			}
		}
		if msg := firstStepFailureMessage(res.Teardown); msg != "" {
			fmt.Fprintf(&b, "::warning title=%s::%s\n",
				ghaEscapeProp(res.Suite),
				ghaEscapeData("suite teardown failed: "+msg+" — "+oneLine(stepsDetailText(res.Teardown))))
		}
		// A suite that errored before any scenario ran (#7) surfaces its cause as
		// an error annotation, so the Actions UI is never silent for a non-zero
		// exit that produced no scenario rows.
		if suiteErroredWithoutScenarios(res) {
			pts := suiteFailurePoints(res)
			for _, p := range pts {
				fmt.Fprintf(&b, "::error title=%s::%s\n",
					ghaEscapeProp(res.Suite+" / "+p.name), ghaEscapeData(p.message))
			}
			// res.Counts() and len(res.Scenarios) are both zero here (no scenario
			// rows), so the synthesized points are the suite's only failure rows.
			// Count them as errored — matching the testcases junit emits and the
			// not-ok points tap emits for the same run — so the ::notice:: summary
			// agrees with the ::error:: annotations just written above instead of
			// reading an all-zero, all-green line.
			agg = agg.Add(engine.Counts{Errored: len(pts)})
			total += len(pts)
		}
		agg = agg.Add(res.Counts())
		total += len(res.Scenarios)
	}
	// A snapshot rewrite is loud in the annotations and green for the job, the
	// flaky pattern: --update-snapshots replaced committed expected results, and
	// a job that did so must not read like an ordinary green run.
	if snapsUpdated > 0 {
		fmt.Fprintf(&b, "::warning title=atago::%s\n", ghaEscapeData(snapshotsUpdatedText(snapsUpdated)))
	}
	// A warning (a deprecated key, a weak matcher) points at a line of a spec,
	// so the annotation lands on it in the Actions UI. A warning, matching the exit code it never changes.
	// A run that wrote them when it loaded the specs (WithWarningsAnnounced)
	// leaves them out here, so each one is annotated once.
	if !warningsAnnounced {
		for _, wn := range Warnings(results) {
			b.WriteString(GHAWarning(wn))
		}
	}
	// The count of those warnings is a notice of its own, the annotation
	// standing in for the stderr summary line other formats print: under gha
	// the annotations are where a human reads warnings, once each.
	if line := WarningSummary(Warnings(results)); line != "" {
		fmt.Fprintf(&b, "::notice title=atago warnings::%s\n", ghaEscapeData(line))
	}
	fmt.Fprintf(&b, "::notice title=atago::%s\n", ghaEscapeData(fmt.Sprintf(
		"%s: %d passed, %d failed, %d errored, %d skipped%s%s%s",
		plural.Count(total, "scenario", "scenarios"), agg.Passed, agg.Failed, agg.Errored, agg.Skipped,
		flakySuffix(agg)+expectFailSuffix(agg), loadFailureSuffix(len(loadFailures))+emptySelectionSuffix(emptySelection),
		snapshotSuffix(snapsUpdated))))
	_, err := io.WriteString(w, b.String())
	return err
}

// ghaFlakyAnnotation is the annotation for a flaky scenario: an error,
// matching the exit code, since a flaky scenario fails the run; under
// --allow-flaky the job is green, so a warning — loud, but not failing (#29,
// #138).
func ghaFlakyAnnotation(suite string, sc *engine.ScenarioResult, allowFlaky bool) string {
	kind, msg := "error", flakyMessage(sc)+flakyRejectedSuffix
	if allowFlaky {
		kind, msg = "warning", flakyMessage(sc)
	}
	return fmt.Sprintf("::%s title=%s::%s\n", kind, ghaEscapeProp(suite+" / "+sc.Name), ghaEscapeData(msg))
}

func oneLine(s string) string {
	return strings.ReplaceAll(strings.TrimSpace(s), "\n", "; ")
}

// ghaEscapeData escapes a workflow-command message body per the GitHub spec.
// Beyond the required %/CR/LF encoding it folds any other raw control byte from
// captured output (an ANSI escape, a bell) to U+FFFD, so an annotation never
// carries a byte the Actions UI would mangle.
func ghaEscapeData(s string) string {
	s = strings.ReplaceAll(s, "%", "%25")
	s = strings.ReplaceAll(s, "\r", "%0D")
	s = strings.ReplaceAll(s, "\n", "%0A")
	return sanitizeControlBytes(s)
}

// ghaEscapeProp escapes a workflow-command property value (stricter than data).
func ghaEscapeProp(s string) string {
	s = ghaEscapeData(s)
	s = strings.ReplaceAll(s, ":", "%3A")
	s = strings.ReplaceAll(s, ",", "%2C")
	return s
}

// writeGHAError preserves all step evidence while keeping the diagnostic code
// in the annotation title.
func writeGHAError(b *strings.Builder, suite string, sc *engine.ScenarioResult) {
	// The code goes in the title, which is what GitHub renders in the
	// annotations list; buried in the body it would only be visible to
	// someone who already opened the annotation.
	msg := firstErrorMessage(sc)
	title := suite + " / " + sc.Name
	if codes := diag.Codes(msg); len(codes) > 0 {
		title = codes[0].String() + " " + title
	}
	body := detailText(sc)
	if body == "" {
		body = msg
	}
	fmt.Fprintf(b, "::error title=%s::%s\n",
		ghaEscapeProp(title), ghaEscapeData(oneLine(body)))
}

// GHAWarning renders one warning as the `::warning` workflow command that
// puts an annotation on the line it is about, newline included. The title is
// the code and the label its diagnostic entry gives it ("ATG2110 weak
// matcher"), so each kind of warning is named for what it is.
func GHAWarning(wn Warning) string {
	return fmt.Sprintf("::warning file=%s,line=%d,col=%d,title=%s::%s\n",
		ghaEscapeProp(filepath.ToSlash(wn.File)), wn.Line, wn.Col,
		ghaEscapeProp(strings.TrimSpace(wn.Code.String()+" "+wn.Code.Label())), ghaEscapeData(wn.Message))
}
