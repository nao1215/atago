package assert

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/ohler55/ojg/jp"

	"github.com/nao1215/atago/internal/plural"
	"github.com/nao1215/atago/internal/runner/mock"
	"github.com/nao1215/atago/internal/spec"
)

// checkMock evaluates a `mock:` assertion (#24) against the requests a mock
// server recorded: filter by the optional path/method and `where` matchers,
// bound the number of matches with count/min_count/max_count (or require at
// least one match without them), then apply the header/query/body matchers
// to the LAST matching request.
func checkMock(m *spec.MockAssert, env Env) *CheckResult {
	desc := fmt.Sprintf("assert mock %q", m.Name)
	if env.MockRecords == nil {
		return &CheckResult{Desc: desc, Hint: "mock assertions are not available in this context"}
	}
	records, ok := env.MockRecords(m.Name)
	if !ok {
		return &CheckResult{Desc: desc, Hint: fmt.Sprintf("no mock server named %q is running", m.Name)}
	}
	// A predicate that cannot be evaluated is a broken spec, not a request
	// that does not match. Filtering with it excluded every request, so
	// count: 0 passed whatever the CLI sent. Checked before filtering, so it
	// fails with no request recorded too.
	if problem := mockWhereProblem(m.Where); problem != "" {
		return &CheckResult{Desc: desc, Hint: "the where filter cannot be evaluated: " + problem}
	}

	var matched []mock.Record
	selected := make([]bool, len(records))
	for i, r := range records {
		if m.Path != "" && r.Path != m.Path {
			continue
		}
		if m.Method != "" && !strings.EqualFold(r.Method, m.Method) {
			continue
		}
		// A body filter over a partial capture cannot say whether the request
		// matches: the part it would match on may be the part not recorded.
		if m.Where != nil && m.Where.Body != nil && r.BodyIncomplete != "" {
			return incompleteBodyCheck(desc, fmt.Sprintf("request %d", i+1), r, "the where body filter cannot decide whether it matches")
		}
		if m.Where != nil && !mockWhereHolds(m.Where, r, env) {
			continue
		}
		selected[i] = true
		matched = append(matched, r)
	}
	// Without `where`, every request on the route matches and the route is
	// already on each line, so the summary stays unmarked.
	if m.Where == nil {
		selected = nil
	}

	filter := mockFilterLabel(m)
	if m.HasCount() {
		want := mockCountPhrase(m)
		desc := fmt.Sprintf("assert mock %q received %s", m.Name, want)
		if !mockCountHolds(m, len(matched)) {
			return &CheckResult{
				Desc:     desc,
				Expected: fmt.Sprintf("%s %s", want, filter),
				Actual:   fmt.Sprintf("%d matching of %d recorded:\n%s", len(matched), len(records), summarizeRecords(records, selected)),
				Hint:     "the CLI under test did not send the expected number of matching requests",
			}
		}
	} else if len(matched) == 0 {
		return &CheckResult{
			Desc:     desc,
			Expected: "at least one request " + filter,
			Actual:   fmt.Sprintf("0 matching of %d recorded:\n%s", len(records), summarizeRecords(records, selected)),
			Hint:     "the CLI under test never sent a matching request",
		}
	}

	if cr := checkMockRequestMatchers(m, desc, matched, env); cr != nil {
		return cr
	}
	if m.HasCount() {
		return pass(fmt.Sprintf("assert mock %q received %s", m.Name, mockCountPhrase(m)))
	}
	return pass(desc + " received a matching request")
}

// mockWhereHolds reports whether a recorded request satisfies every matcher
// of a `where` filter. The matchers are the assertion's own, evaluated as a
// predicate: a request that fails one is not counted.
func mockWhereHolds(w *spec.MockWhere, r mock.Record, env Env) bool {
	if w.Header != nil && !checkHeaderValue(w.Header, r.Header.Get(w.Header.Name), "recorded request").OK {
		return false
	}
	if w.Query != nil && !checkNamedValue(w.Query, r.Query.Get(w.Query.Name), "recorded request", "query parameter").OK {
		return false
	}
	if w.Body != nil && !checkStream("mock request body", w.Body, r.Body, true, env).OK {
		return false
	}
	return true
}

// mockWhereProblem returns why a `where` filter cannot be evaluated — an
// invalid regexp or JSONPath, which the loader cannot see when the text comes
// from ${name} expansion — or "" when every matcher in it is well formed.
func mockWhereProblem(w *spec.MockWhere) string {
	if w == nil {
		return ""
	}
	for _, hm := range []struct {
		label string
		m     *spec.HeaderMatch
	}{{"header", w.Header}, {"query", w.Query}} {
		if hm.m != nil && hm.m.Matches != nil {
			if _, err := regexp.Compile(*hm.m.Matches); err != nil {
				return fmt.Sprintf("%s %s matches: invalid regexp %q: %v", hm.label, hm.m.Name, *hm.m.Matches, err)
			}
		}
	}
	b := w.Body
	if b == nil {
		return ""
	}
	for _, re := range []struct {
		key string
		v   *string
	}{{"matches", b.Matches}, {"not_matches", b.NotMatches}} {
		if re.v != nil {
			if _, err := regexp.Compile(*re.v); err != nil {
				return fmt.Sprintf("body %s: invalid regexp %q: %v", re.key, *re.v, err)
			}
		}
	}
	for _, checks := range []struct {
		key  string
		list spec.JSONChecks
	}{{"json", b.JSON}, {"yaml", b.YAML}} {
		for _, j := range checks.list {
			if _, err := jp.ParseString(j.Path); err != nil {
				return fmt.Sprintf("body %s path %q is not a valid JSON path: %v", checks.key, j.Path, err)
			}
			if j.Matches != nil {
				if _, err := regexp.Compile(*j.Matches); err != nil {
					return fmt.Sprintf("body %s matches: invalid regexp %q: %v", checks.key, *j.Matches, err)
				}
			}
		}
	}
	return ""
}

// mockCountHolds reports whether n matching requests satisfy the count bounds.
func mockCountHolds(m *spec.MockAssert, n int) bool {
	if m.Count != nil && n != *m.Count {
		return false
	}
	if m.MinCount != nil && n < *m.MinCount {
		return false
	}
	if m.MaxCount != nil && n > *m.MaxCount {
		return false
	}
	return true
}

// mockCountPhrase renders the count bounds as the number of requests the
// assertion expects: "2 requests", "at least 1 request", "between 1 and 3
// requests".
func mockCountPhrase(m *spec.MockAssert) string {
	switch {
	case m.Count != nil:
		return plural.Count(*m.Count, "request", "requests")
	case m.MinCount != nil && m.MaxCount != nil:
		return fmt.Sprintf("between %d and %s", *m.MinCount, plural.Count(*m.MaxCount, "request", "requests"))
	case m.MinCount != nil:
		return "at least " + plural.Count(*m.MinCount, "request", "requests")
	default:
		return "at most " + plural.Count(*m.MaxCount, "request", "requests")
	}
}

// checkMockRequestMatchers applies the header/query/body matchers to the LAST
// matching recorded request. It returns nil when they hold (or none are set).
func checkMockRequestMatchers(m *spec.MockAssert, desc string, matched []mock.Record, env Env) *CheckResult {
	if m.Header == nil && m.Query == nil && m.Body == nil {
		return nil
	}
	if len(matched) == 0 {
		// A zero count bound with matchers is contradictory and the validator
		// rejects it; min_count: 0 can still leave nothing to match here.
		return &CheckResult{Desc: desc, Hint: "header/query/body matchers need at least one matching request"}
	}
	last := matched[len(matched)-1]
	if m.Header != nil {
		if cr := checkHeaderValue(m.Header, last.Header.Get(m.Header.Name), "recorded request"); !cr.OK {
			return cr
		}
	}
	if m.Query != nil {
		if cr := checkNamedValue(m.Query, last.Query.Get(m.Query.Name), "recorded request", "query parameter"); !cr.OK {
			return cr
		}
	}
	if m.Body != nil {
		if last.BodyIncomplete != "" {
			return incompleteBodyCheck(desc, "the last matching request", last, "the body matchers cannot judge it")
		}
		if cr := checkStream("mock request body", m.Body, last.Body, true, env); !cr.OK {
			return cr
		}
	}
	return nil
}

// incompleteBodyCheck fails a body check on a request whose body was not
// recorded whole. Judging the prefix would pass not_contains and equals-style
// checks on bytes the request never ended with, and exclude it from a where
// filter it matches.
func incompleteBodyCheck(desc, which string, r mock.Record, consequence string) *CheckResult {
	return &CheckResult{
		Desc:     desc,
		Expected: "the complete request body",
		Actual:   fmt.Sprintf("%s %s with %d recorded body bytes", r.Method, r.Path, len(r.Body)),
		Hint:     fmt.Sprintf("%s: %s; %s", which, r.BodyIncomplete, consequence),
	}
}

// mockFilterLabel names the path/method filter, and which `where` matchers
// narrow it, for Expected lines.
func mockFilterLabel(m *spec.MockAssert) string {
	var label string
	switch {
	case m.Method != "" && m.Path != "":
		label = fmt.Sprintf("for %s %s", strings.ToUpper(m.Method), m.Path)
	case m.Path != "":
		label = "for " + m.Path
	case m.Method != "":
		label = "for " + strings.ToUpper(m.Method)
	default:
		label = "(any route)"
	}
	if w := m.Where.Label(); w != "" {
		label += " where " + w
	}
	return label
}

// summarizeRecords renders the recorded requests one per line so a failing
// count shows what the CLI actually sent. When selected is non-nil, the
// requests the filter kept are marked, so a `where` that rejected a request
// on the right route is visible.
func summarizeRecords(records []mock.Record, selected []bool) string {
	if len(records) == 0 {
		return "  (no requests recorded)"
	}
	var b strings.Builder
	for i, r := range records {
		fmt.Fprintf(&b, "  %d: %s %s -> %d", i+1, r.Method, r.Path, r.Status)
		if selected != nil && selected[i] {
			b.WriteString(" (matched)")
		}
		b.WriteByte('\n')
	}
	return strings.TrimRight(b.String(), "\n")
}
