package assert

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/nao1215/atago/internal/plural"
	"github.com/nao1215/atago/internal/spec"
)

// checkStream evaluates a stdout/stderr/body matcher against captured bytes.
// hasData reports whether a command actually ran (to distinguish "no output"
// from "no command").
func checkStream(name string, s *spec.StreamAssert, data []byte, hasData bool, env Env) (out *CheckResult) {
	if len(s.SetMatchers()) == 0 {
		return &CheckResult{Desc: "assert " + name, Hint: "stream assertion must set at least one matcher"}
	}
	if !hasData {
		return &CheckResult{Desc: "assert " + name, Hint: "no command has run in this scenario yet"}
	}
	got := string(data)

	// Attach the full compared payload to any failing result so --artifacts-dir
	// can persist it as a durable sidecar (#48). The snapshot matcher shapes its
	// own artifact (normalized actual + committed expected) via checkSnapshot.
	kind := name
	defer func() {
		if out != nil && !out.OK && out.ArtifactKind == "" {
			out.ArtifactKind = kind
			if out.ArtifactActual == nil {
				out.ArtifactActual = data
			}
		}
	}()

	// A line selector narrows the stream to a single 1-based line before the
	// matcher runs. json/snapshot are excluded by the loader.
	if s.Line != nil {
		line, ok := selectLine(got, *s.Line)
		if !ok {
			return &CheckResult{
				Desc:     fmt.Sprintf("assert %s line %d", name, *s.Line),
				Expected: fmt.Sprintf("%s to have a line %d", name, *s.Line),
				Actual:   excerpt(got),
				Hint:     fmt.Sprintf("%s has only %s; line %d is out of range", name, plural.Count(countLines(got), "line", "lines"), *s.Line),
			}
		}
		got = line
		name = fmt.Sprintf("%s line %d", name, *s.Line)
	}

	// Whole-stream matchers pin the entire output, so each is used on its own
	// (the loader rejects combining them). Handle them first and return.
	switch {
	case s.Empty != nil:
		want := *s.Empty
		isEmpty := len(strings.TrimSpace(got)) == 0
		desc := fmt.Sprintf("assert %s empty: %t", name, want)
		if isEmpty == want {
			return pass(desc)
		}
		return &CheckResult{
			Desc:     desc,
			Expected: fmt.Sprintf("%s empty=%t", name, want),
			Actual:   excerpt(got),
			Hint:     fmt.Sprintf("expected %s to be %s", name, emptiness(want)),
		}

	case s.Equals != nil:
		desc := fmt.Sprintf("assert %s equals exact text", name)
		if equalsNormalized(got, *s.Equals) {
			return pass(desc)
		}
		return &CheckResult{
			Desc:             desc,
			Expected:         excerpt(*s.Equals),
			Actual:           excerpt(got),
			Hint:             fmt.Sprintf("%s did not equal the expected text", name),
			ArtifactExpected: []byte(*s.Equals),
		}

	case s.EqualsBytes != nil:
		desc := fmt.Sprintf("assert %s equals exact bytes", name)
		if got == *s.EqualsBytes {
			return pass(desc)
		}
		return &CheckResult{
			Desc:             desc,
			Expected:         excerpt(*s.EqualsBytes),
			Actual:           excerpt(got),
			Hint:             fmt.Sprintf("%s did not equal the expected bytes exactly (no CRLF/newline normalization)", name),
			ArtifactExpected: []byte(*s.EqualsBytes),
		}

	case s.NotEqualsBytes != nil:
		return checkNotEqualsBytes(name, *s.NotEqualsBytes, got)

	case s.NotEquals != nil:
		desc := fmt.Sprintf("assert %s does not equal exact text", name)
		if !equalsNormalized(got, *s.NotEquals) {
			return pass(desc)
		}
		return &CheckResult{
			Desc:     desc,
			Expected: fmt.Sprintf("%s different from the given text", name),
			Actual:   excerpt(got),
			Hint:     fmt.Sprintf("%s unexpectedly equaled the given text", name),
		}

	case s.PermutationOf != nil:
		return checkLineRelation(name, got, *s.PermutationOf, true)

	case s.SubsetOf != nil:
		return checkLineRelation(name, got, *s.SubsetOf, false)

	case s.JSONLines != nil:
		return checkJSONLines(name, []byte(got), s.JSONLines, env)
	case len(s.JSON) > 0:
		return checkJSONChecks("assert "+name+" json", name, data, s.JSON, false, env.Secrets)

	case len(s.YAML) > 0:
		return checkJSONChecks("assert "+name+" yaml", name, data, s.YAML, true, env.Secrets)

	case s.Snapshot != "":
		return checkSnapshot("assert "+name+" snapshot", name, s.Snapshot, data, env)
	}

	// The text matchers compose: every one that is set must hold (AND). Return
	// the first failure; if all pass, return the last passing result.
	//
	// They run on a CRLF-folded copy so line endings are an OS artifact here too,
	// matching the equals matcher: a multi-line contains or a (?m)-anchored regex
	// authored with LF matches cmd.exe's CRLF output on Windows exactly as it
	// matches POSIX LF output. Byte-exact comparison (including CRLF) is the file
	// matchers' domain (equals_file / sha256), not the stream text matchers'.
	folded := foldCRLF(got)

	// A count bound turns the single countable matcher next to it into an
	// occurrence check, which subsumes presence: `contains: X, count: 0` is how a
	// spec says "not there", and `count: 1` is how it says "exactly once". The
	// loader guarantees exactly one countable matcher is set here. The count
	// stands in for that matcher's presence check only: the negative matchers
	// beside it still have to hold, as they do on a file.
	if s.HasCount() {
		counted := checkOccurrences(name, folded, countTarget(s), countBounds{
			Count: s.Count, Min: s.MinCount, Max: s.MaxCount,
		})
		return firstFailure(counted,
			streamNotContains(name, folded, s.NotContains),
			streamNotMatches(name, folded, s.NotMatches))
	}

	var last *CheckResult
	for _, r := range []*CheckResult{
		streamContains(name, folded, s.Contains),
		streamNotContains(name, folded, s.NotContains),
		streamMatches(name, folded, s.Matches),
		streamNotMatches(name, folded, s.NotMatches),
	} {
		if r == nil {
			continue
		}
		if !r.OK {
			return r
		}
		last = r
	}
	if last != nil {
		return last
	}
	return &CheckResult{Desc: "assert " + name, Hint: "matcher not supported yet"}
}

// streamContains runs the contains matcher, or returns nil when it is unset. The
// needles are CRLF-folded to match the folded stream, so a needle authored with
// CRLF (a spec written in a CRLF editor) still compares equal to LF output.
func streamContains(name, got string, subs spec.StringList) *CheckResult {
	if subs == nil {
		return nil
	}
	return checkContainsAll(name, got, foldCRLFList(subs))
}

// streamNotContains runs the not_contains matcher, or returns nil when unset.
func streamNotContains(name, got string, subs spec.StringList) *CheckResult {
	if subs == nil {
		return nil
	}
	return checkNotContainsAll(name, got, foldCRLFList(subs))
}

// streamMatches runs the matches matcher, or returns nil when it is unset.
func streamMatches(name, got string, pat *string) *CheckResult {
	if pat == nil {
		return nil
	}
	re, err := regexp.Compile(*pat)
	if err != nil {
		return &CheckResult{Desc: "assert " + name, Hint: fmt.Sprintf("invalid regexp %q: %v", *pat, err)}
	}
	desc := fmt.Sprintf("assert %s matches %q", name, *pat)
	if re.MatchString(got) {
		return pass(desc)
	}
	return &CheckResult{
		Desc:     desc,
		Expected: fmt.Sprintf("%s matches /%s/", name, *pat),
		Actual:   excerpt(got),
		Hint:     fmt.Sprintf("regexp /%s/ did not match %s", *pat, name),
	}
}

// streamNotMatches runs the not_matches matcher, or returns nil when unset.
func streamNotMatches(name, got string, pat *string) *CheckResult {
	if pat == nil {
		return nil
	}
	re, err := regexp.Compile(*pat)
	if err != nil {
		return &CheckResult{Desc: "assert " + name, Hint: fmt.Sprintf("invalid regexp %q: %v", *pat, err)}
	}
	desc := fmt.Sprintf("assert %s does not match %q", name, *pat)
	if loc := re.FindString(got); re.MatchString(got) {
		return &CheckResult{
			Desc:     desc,
			Expected: fmt.Sprintf("%s without a match for /%s/", name, *pat),
			Actual:   excerpt(got),
			Hint:     fmt.Sprintf("regexp /%s/ unexpectedly matched %q in %s", *pat, loc, name),
		}
	}
	return pass(desc)
}

// checkContainsAll verifies every substring in subs is present in got. The whole
// list counts as one matcher; on the first missing element it fails, naming that
// element. A single-element list produces failure text identical to the scalar
// `contains` form.
func checkContainsAll(name, got string, subs spec.StringList) *CheckResult {
	desc := containsDesc(name, subs, true)
	if sub, idx, missing := firstMissing(got, subs); missing {
		return &CheckResult{
			Desc:     desc,
			Expected: fmt.Sprintf("%s contains %q", name, sub),
			Actual:   excerpt(got),
			Hint:     fmt.Sprintf("the substring %q%s was not present in %s", sub, elementLabel(idx, len(subs)), name),
		}
	}
	return pass(desc)
}

// checkNotContainsAll verifies every substring in subs is absent from got.
func checkNotContainsAll(name, got string, subs spec.StringList) *CheckResult {
	desc := containsDesc(name, subs, false)
	if sub, idx, present := firstPresent(got, subs); present {
		return &CheckResult{
			Desc:     desc,
			Expected: fmt.Sprintf("%s without %q", name, sub),
			Actual:   excerpt(got),
			Hint:     fmt.Sprintf("the substring %q%s was unexpectedly present in %s", sub, elementLabel(idx, len(subs)), name),
		}
	}
	return pass(desc)
}

// containsDesc renders the assertion label. A single element keeps the original
// phrasing (`assert stdout contains "x"`); a list reads `... contains all of` /
// `... contains none of` followed by the quoted elements.
func containsDesc(name string, subs spec.StringList, want bool) string {
	if len(subs) == 1 {
		if want {
			return fmt.Sprintf("assert %s contains %q", name, subs[0])
		}
		return fmt.Sprintf("assert %s does not contain %q", name, subs[0])
	}
	if want {
		return fmt.Sprintf("assert %s contains all of %s", name, subs.Quoted())
	}
	return fmt.Sprintf("assert %s contains none of %s", name, subs.Quoted())
}

// equalsNormalized compares ignoring at most one trailing newline per side — the
// single phantom final newline most commands emit, which a YAML block scalar
// also carries — not an arbitrary run of trailing blank lines. Trimming EVERY
// trailing newline (strings.TrimRight) made `equals "x"` pass against "x\n\n\n"
// and `not_equals` report a false "equal"; it also disagreed with the line:
// matcher, whose splitLines drops exactly one trailing newline so a deliberate
// trailing blank line stays addressable. CRLF is folded to LF first so a spec
// written with `equals:` passes against cmd.exe output on Windows exactly as it
// does against POSIX output — line endings are an OS artifact, not observable
// CLI behavior.
func equalsNormalized(got, want string) bool {
	return strings.TrimSuffix(foldCRLF(got), "\n") == strings.TrimSuffix(foldCRLF(want), "\n")
}

// foldCRLF collapses Windows CRLF line endings to LF so text comparison treats
// line endings as an OS artifact. The rule itself lives in spec.FoldCRLF,
// because the loader folds the same text when it decides whether two matchers
// of one assert contradict each other.
func foldCRLF(s string) string { return spec.FoldCRLF(s) }

// foldCRLFList folds CRLF in every element so a needle authored with CRLF
// compares equal to LF-folded output.
func foldCRLFList(list spec.StringList) spec.StringList {
	out := make(spec.StringList, len(list))
	for i, s := range list {
		out[i] = foldCRLF(s)
	}
	return out
}

// selectLine returns the n-th (1-based) line of s, ignoring a single trailing
// newline so a normal command's final "\n" does not introduce a phantom empty
// line. A trailing "\r" (CRLF) is stripped from the returned line.
func selectLine(s string, n int) (string, bool) {
	lines := splitLines(s)
	if n < 1 || n > len(lines) {
		return "", false
	}
	return lines[n-1], true
}

// countLines reports how many lines selectLine can address.
func countLines(s string) int {
	return len(splitLines(s))
}

func splitLines(s string) []string {
	// Truly empty output (no command wrote anything) has zero lines; check that
	// on the ORIGINAL string, before trimming, so a bare "\n" — one deliberate
	// blank line — is not collapsed to zero.
	if s == "" {
		return nil
	}
	// Strip exactly ONE trailing newline (the phantom final "\n" a normal command
	// emits), not every trailing newline: output that deliberately ends in a blank
	// line must keep that line addressable, or `line: N` / countLines silently
	// under-count and a spec pinning a trailing blank line can never pass.
	s = strings.TrimSuffix(s, "\n")
	lines := strings.Split(s, "\n")
	for i, ln := range lines {
		lines[i] = strings.TrimRight(ln, "\r")
	}
	return lines
}

func emptiness(want bool) string {
	if want {
		return "empty"
	}
	return "non-empty"
}

const excerptLimit = 2000

// EmptyExcerpt is what an observed-but-empty payload renders as. The console
// block prints an Expected:/Actual: section only for a non-empty string, so an
// empty observation used to render as no section at all — a report that looks
// like it never recorded what it saw, when in fact it saw nothing. A reader then
// has to know that omission means "empty" to read the failure, which is how a
// Windows flake (#339) had to be diagnosed. Naming it keeps every excerpt-based
// comparison self-describing, and matches the wording parseDoc already uses for
// an empty JSON/YAML payload.
//
// It is exported because internal/report states the same thing in its own
// surfaces — the exit_code failure block and the verbose trace (#346) — and one
// spelling of "there was nothing here" must serve the whole report.
const EmptyExcerpt = "(empty)"

func excerpt(s string) string {
	switch {
	case s == "":
		return EmptyExcerpt
	case strings.TrimSpace(s) == "":
		// A whitespace-only payload prints as a blank block — MORE
		// empty-looking than the "(empty)" a truly empty one gets — exactly
		// where the difference decides a verdict: `empty: false` fails on
		// "  \n\n" because whitespace counts as empty, and the evidence has to
		// show the bytes that made it so. Quote to reveal them; the truncation
		// below never applies, because the quoted form only grows.
		if len(s) > excerptLimit {
			s = s[:excerptLimit]
		}
		return strconv.Quote(s)
	case len(s) <= excerptLimit:
		return s
	default:
		return s[:excerptLimit] + "\n... (truncated)"
	}
}
