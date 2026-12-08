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
				// A scenario that was unstable (a retry recovery or a partial
				// --repeat) fails the run unless --allow-flaky accepts it, so
				// the point follows the exit code: ok only when accepted. The
				// instability stays in the diagnostic either way.
				if allowFlaky {
					fmt.Fprintf(&b, "ok %d - %s\n", n, name)
					writeTAPDiagnostic(&b, flakyMessage(sc), detailText(sc))
					break
				}
				fmt.Fprintf(&b, "not ok %d - %s\n", n, name)
				writeTAPDiagnostic(&b, flakyMessage(sc)+flakyRejectedSuffix, detailText(sc))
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

// writeTAPDiagnostic emits the YAML block a TAP 13 consumer reads for a failed
// point. The message and body are indented and any `...` terminator inside the
// body is defanged so it cannot close the block early.
func writeTAPDiagnostic(b *strings.Builder, message, body string) {
	b.WriteString("  ---\n")
	// The message is a double-quoted YAML scalar, where `#` is an ordinary
	// character — so flatten and fold control bytes, but do NOT apply tapInline's
	// `#`→`\#` directive escaping (that is only for the bare ok/not-ok line).
	// Running it here and then %q would inject a spurious backslash the consumer
	// decodes back into the message.
	fmt.Fprintf(b, "  message: %q\n", tapFlatten(message))
	if body != "" {
		b.WriteString("  data: |\n")
		for _, line := range strings.Split(body, "\n") {
			// The literal block is copied verbatim into the reader's YAML, so a
			// raw control byte from captured output (an ANSI escape, a bell)
			// would make the diagnostic unparseable. Tab survives; the rest
			// becomes U+FFFD.
			fmt.Fprintf(b, "    %s\n", sanitizeControlBytes(line))
		}
	}
	b.WriteString("  ...\n")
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
