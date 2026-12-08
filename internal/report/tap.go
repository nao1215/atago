package report

import (
	"fmt"
	"io"
	"strings"

	"github.com/nao1215/atago/internal/engine"
)

// writeTAP emits a Test Anything Protocol (TAP version 13) stream, the format
// several CI ecosystems and TAP consumers expect. One
// `ok`/`not ok` line per scenario across every suite, numbered from 1; failures
// and errors carry a YAML diagnostic block, and skips use the `# SKIP` directive.
// Rendered by Render (FormatTAP).
func writeTAP(w io.Writer, results []*engine.SuiteResult, allowFlaky bool, loadFailures []LoadFailure, snapsUpdated int, emptySelection string) error {
	var b strings.Builder
	total := len(loadFailures)
	if emptySelection != "" {
		total++
	}
	for _, res := range results {
		total += len(res.Scenarios)
		if res.SecurityViolation {
			total++
		}
		// A suite that errored before any scenario ran (#7) still contributes a
		// failing point, so the plan is never a bare "1..0" for a non-zero exit.
		if suiteErroredWithoutScenarios(res) {
			total += len(suiteFailurePoints(res))
		}
	}
	b.WriteString("TAP version 13\n")
	fmt.Fprintf(&b, "1..%d\n", total)

	n := 0
	// A refused selection is a failing point of its own, so a run --ci exits 3
	// for never reads as a clean "1..0".
	if emptySelection != "" {
		n++
		fmt.Fprintf(&b, "not ok %d - selection\n", n)
		writeTAPDiagnostic(&b, "the selection matched nothing", emptySelection)
	}
	// The unreadable specs lead the stream: they are what the run could not even
	// begin.
	for _, lf := range loadFailures {
		n++
		fmt.Fprintf(&b, "not ok %d - %s\n", n, tapInline(lf.SpecPath))
		writeTAPDiagnostic(&b, "spec failed to load", lf.Message)
	}
	for _, res := range results {
		for i := range res.Scenarios {
			sc := &res.Scenarios[i]
			n++
			name := tapDescription(res.Suite, sc.Name)
			switch sc.Status {
			case engine.StatusPassed:
				fmt.Fprintf(&b, "ok %d - %s\n", n, name)
			case engine.StatusSkipped:
				fmt.Fprintf(&b, "ok %d - %s # SKIP %s\n", n, name, tapInline(sc.SkipReason))
			case engine.StatusFlaky:
				writeTAPFlaky(&b, n, name, sc, allowFlaky)
			case engine.StatusXFail:
				// This is what TAP's TODO directive is for: a point that is
				// allowed to fail because the work is known to be outstanding.
				// A harness reading TAP will not count it against the run.
				fmt.Fprintf(&b, "not ok %d - %s # TODO %s\n", n, name, tapInline(expectFailSummary(sc)))
				writeTAPDiagnostic(&b, firstFailureMessage(sc), detailText(sc))
			case engine.StatusXPass:
				// A TODO point that PASSED is the "unexpectedly succeeded" case
				// TAP consumers already know how to surface, so it stays a TODO
				// directive on a passing point rather than a bare failure.
				fmt.Fprintf(&b, "ok %d - %s # TODO %s\n", n, name, tapInline(expectFailSummary(sc)))
				writeTAPDiagnostic(&b, xpassMessage(sc), "")
			case engine.StatusFailed:
				fmt.Fprintf(&b, "not ok %d - %s\n", n, name)
				writeTAPDiagnostic(&b, firstFailureMessage(sc), detailText(sc))
			case engine.StatusError:
				fmt.Fprintf(&b, "not ok %d - %s\n", n, name)
				writeTAPDiagnostic(&b, firstErrorMessage(sc), detailText(sc))
			default:
				fmt.Fprintf(&b, "not ok %d - %s\n", n, name)
			}
			// A failed teardown never changes the point's verdict — the steps
			// decide it — but a TAP consumer used to see a bare passing point
			// with zero trace that cleanup failed. A comment is TAP's slot for
			// exactly that: legal after any point, ignored by the count.
			if msg := firstStepFailureMessage(sc.Teardown); msg != "" {
				fmt.Fprintf(&b, "# teardown failed: %s\n", tapFlatten(msg))
			}
		}
		if suiteErroredWithoutScenarios(res) {
			for _, p := range suiteFailurePoints(res) {
				n++
				fmt.Fprintf(&b, "not ok %d - %s\n", n, tapDescription(res.Suite, p.name))
				writeTAPDiagnostic(&b, p.message, p.body)
			}
		}
		// The suite-level twin: suite.teardown outcomes never change the suite
		// status, so they surface as a comment rather than a point.
		if msg := firstStepFailureMessage(res.Teardown); msg != "" {
			fmt.Fprintf(&b, "# suite teardown failed: %s\n", tapFlatten(msg))
		}
		if res.SecurityViolation {
			n++
			fmt.Fprintf(&b, "not ok %d - %s\n", n, tapDescription(res.Suite, "security policy"))
			writeTAPDiagnostic(&b, "security policy violated", "")
		}
	}
	// A snapshot rewrite is not a test point — nothing was verified — so it is a
	// comment, the slot TAP has for a fact a consumer should see without it
	// counting toward the plan.
	if n := snapsUpdated; n > 0 {
		fmt.Fprintf(&b, "# %s\n", snapshotsUpdatedText(n))
	}
	// Warnings are not written here: TAP consumers often drop comments, so the
	// warning a human has to see is the stderr line the run prints for it.
	_, err := io.WriteString(w, b.String())
	return err
}

// writeTAPFlaky writes the point for a scenario that was unstable (a retry
// recovery or a partial --repeat). It fails the run unless --allow-flaky
// accepts it, so the point follows the exit code: ok only when accepted. The
// instability stays in the diagnostic either way.
func writeTAPFlaky(b *strings.Builder, n int, name string, sc *engine.ScenarioResult, allowFlaky bool) {
	if allowFlaky {
		fmt.Fprintf(b, "ok %d - %s\n", n, name)
		writeTAPDiagnostic(b, flakyMessage(sc), detailText(sc))
		return
	}
	fmt.Fprintf(b, "not ok %d - %s\n", n, name)
	writeTAPDiagnostic(b, flakyMessage(sc)+flakyRejectedSuffix, detailText(sc))
}

// writeTAPDiagnostic emits the YAML block a TAP 13 consumer reads for a failed
// point. The message and body are indented one level deeper than the `---`
// and `...` markers, so a `...` line inside the body cannot close the block.
func writeTAPDiagnostic(b *strings.Builder, message, body string) {
	b.WriteString("  ---\n")
	// The message is a double-quoted YAML scalar, where `#` is an ordinary
	// character — so flatten and fold control bytes, but do NOT apply tapInline's
	// `#`→`\#` directive escaping (that is only for the bare ok/not-ok line).
	// Running it here and then %q would inject a spurious backslash the consumer
	// decodes back into the message. Go's quoting escapes are all YAML
	// double-quoted escapes too (\n, \t, \x, \u, \U).
	fmt.Fprintf(b, "  message: %q\n", yamlSafe(tapFlatten(message)))
	if body != "" {
		body = yamlSafe(body)
		if strings.ContainsAny(body, "\u2028\u2029") {
			// A YAML 1.1 reader takes U+2028/U+2029 as line breaks, so inside a
			// literal block they start an unindented line that ends the block.
			// A double-quoted scalar carries them as \u escapes instead.
			fmt.Fprintf(b, "  data: %q\n", body)
		} else {
			// The explicit indentation indicator (2, relative to `data:`) keeps
			// a body whose first line starts with spaces from setting a deeper
			// indentation that the next, shallower line would then break.
			b.WriteString("  data: |2\n")
			for _, line := range strings.Split(body, "\n") {
				fmt.Fprintf(b, "    %s\n", line)
			}
		}
	}
	b.WriteString("  ...\n")
}

// yamlSafe makes text safe to place in a YAML scalar. A raw control byte from
// captured output (an ANSI escape, a bell) and the noncharacters U+FFFE and
// U+FFFF are outside YAML's printable set and make the whole diagnostic
// unparseable; they become U+FFFD. Tab and newline survive.
func yamlSafe(s string) string {
	return strings.Map(func(r rune) rune {
		if r == 0xFFFE || r == 0xFFFF {
			return '\uFFFD'
		}
		return r
	}, sanitizeControlBytes(s))
}

// tapDescription builds a test point description, escaping the `#` that would
// otherwise start a TAP directive.
func tapDescription(suite, name string) string {
	return tapInline(suite + " / " + name)
}

// tapInline flattens a string to a single line and escapes it the way TAP 14
// asks a producer to: `\` becomes `\\` and `#` becomes `\#`. Escaping the
// backslash too matters, because a harness reads `\\` as a literal backslash;
// with only the hash escaped, a name ending in a backslash before `#` would
// leave that `#` unescaped and start a directive.
var tapEscaper = strings.NewReplacer(`\`, `\\`, "#", `\#`)

func tapInline(s string) string {
	return strings.TrimSpace(tapEscaper.Replace(tapFlatten(s)))
}

// tapFlatten collapses a string onto one clean line — newlines and CRs become
// spaces and any captured control byte (ANSI escape, bell, DEL) is folded — but
// applies no TAP-directive escaping. It backs a quoted YAML diagnostic message,
// where `#` is an ordinary character; tapInline adds the `#` escaping the bare
// ok/not-ok line needs.
func tapFlatten(s string) string {
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "\r", " ")
	s = sanitizeControlBytes(s)
	return strings.TrimSpace(s)
}
