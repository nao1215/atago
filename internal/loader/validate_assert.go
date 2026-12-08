package loader

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/nao1215/atago/internal/diag"
	"github.com/nao1215/atago/internal/spec"
	"github.com/ohler55/ojg/jp"
)

func validateAssert(add addFunc, where string, a *spec.Assert, mockNames map[string]bool) {
	targets := a.SetTargets()
	if len(targets) == 0 {
		add(diag.ChooseAtLeastOne, "%s.assert: must set at least one assertion target (got none)", where)
		return
	}
	// Each set target is an independent check and all must hold, so validate every
	// one of them (an assert may combine, e.g., exit_code + stdout + file).
	for _, t := range targets {
		validateAssertTarget(add, where, a, t, mockNames)
	}
}

// validateAssertTarget checks the shape of a single assertion target family.
func validateAssertTarget(add addFunc, where string, a *spec.Assert, target spec.AssertTarget, mockNames map[string]bool) {
	switch target {
	case spec.AssertExitCode:
		// Scalar/mapping shape enforced by ExitCode.UnmarshalYAML; the one-of
		// rule and the `in` set contents are semantic checks (#19).
		validateExitCode(add, where+".assert.exit_code", a.ExitCode)
	case spec.AssertStdout:
		validateStream(add, where+".assert.stdout", a.Stdout)
	case spec.AssertStderr:
		validateStream(add, where+".assert.stderr", a.Stderr)
	case spec.AssertFile:
		validateFile(add, where+".assert.file", a.File)
	case spec.AssertBody:
		validateStream(add, where+".assert.body", a.Body)
	case spec.AssertHeader:
		validateHeaderMatch(add, where+".assert.header", a.Header)
	case spec.AssertRows:
		validateStream(add, where+".assert.rows", a.Rows)
	case spec.AssertMessage:
		validateStream(add, where+".assert.message", a.Message)
	case spec.AssertValue:
		validateStream(add, where+".assert.value", a.Value)
	case spec.AssertImage:
		validateImage(add, where+".assert.image", a.Image)
	case spec.AssertDir:
		validateDir(add, where+".assert.dir", a.Dir)
	case spec.AssertMock:
		validateMockAssert(add, where+".assert.mock", a.Mock, mockNames)
	case spec.AssertScreen:
		validateScreen(add, where+".assert.screen", a.Screen)
		if a.Screen.Images != nil && a.Screen.Images.Window != "" {
			add(diag.KeyNotHere, "%s.assert.screen.images.window is only valid in expect_screen", where)
		}
	case spec.AssertDuration:
		validateDuration(add, where+".assert.duration", a.Duration)
	case spec.AssertChanges:
		validateChanges(add, where+".assert.changes", a.Changes)
	case spec.AssertPDF:
		validatePDF(add, where+".assert.pdf", a.PDF)
	case spec.AssertStatus, spec.AssertGRPCStatus, spec.AssertTimedOut:
		// A bare *int or *bool; there is no shape to validate beyond the decode.
	}
}

// validateExitCode checks the exit_code assertion (#19): exactly one of the
// bare-int / {not} / {in} forms, and an `in` set that is non-empty with unique
// values — a duplicated code is authoring confusion, not a wider contract.
func validateExitCode(add addFunc, where string, e *spec.ExitCode) {
	set := 0
	if e.Equals != nil {
		set++
	}
	if e.Not != nil {
		set++
	}
	if e.In != nil {
		set++
	}
	if set == 0 {
		add(diag.ChooseExactlyOne, "%s must be an int, {not: int}, or {in: [int, ...]}", where)
		return
	}
	if set > 1 {
		add(diag.ChooseExactlyOne, "%s: set exactly one of a bare int, not, or in", where)
		return
	}
	if e.In != nil {
		if len(e.In) == 0 {
			add(diag.EmptyList, "%s.in must list at least one accepted exit code", where)
		}
		seen := make(map[int]bool, len(e.In))
		for _, n := range e.In {
			if seen[n] {
				add(diag.DuplicateEntry, "%s.in lists %d more than once", where, n)
			}
			seen[n] = true
		}
	}
}

// streamExclusiveMatchers pin the whole stream, so each is used on its own. The
// text matchers (contains/not_contains/matches/not_matches) may be combined —
// they all have to hold — which is the common "output has X but not Y" shape.
var streamExclusiveMatchers = map[string]bool{
	"empty": true, "equals": true, "equals_bytes": true, "not_equals": true, "not_equals_bytes": true,
	"permutation_of": true, "subset_of": true,
	"json_lines": true, "json": true, "yaml": true, "snapshot": true,
}

// streamMatcherList names every matcher a stream assertion may set, in the
// order the diagnostic reads them out. TestStreamAssert_EveryMatcherIsNamedInTheDiagnostic
// walks the struct against it, so a matcher added later cannot fall out of the
// message that tells an author what they may write.
const streamMatcherList = "empty/contains/not_contains/matches/not_matches/equals/equals_bytes/not_equals/not_equals_bytes/permutation_of/subset_of/json_lines/json/yaml/snapshot"

func validateStream(add addFunc, where string, s *spec.StreamAssert) {
	// trim is a store-only selector (#158), not an assertion matcher.
	if s.Trim != nil {
		add(diag.KeyNotHere, "%s: trim is only valid in a store source, not an assertion", where)
	}
	matchers := s.SetMatchers()
	if len(matchers) == 0 {
		add(diag.ChooseAtLeastOne, "%s: must set at least one matcher (%s)", where, streamMatcherList)
	}
	// A whole-stream matcher cannot be combined with anything else; only the
	// text matchers compose.
	var exclusive []string
	for _, m := range matchers {
		if streamExclusiveMatchers[m] {
			exclusive = append(exclusive, m)
		}
	}
	if len(exclusive) > 0 && len(matchers) > 1 {
		add(diag.ExclusiveKeys, "%s: %v cannot be combined with another matcher (only contains/not_contains/matches/not_matches may be combined)", where, exclusive)
	}
	validateJSONLines(add, where+".json_lines", s.JSONLines)
	validateJSONChecks(add, where+".json", s.JSON)
	validateJSONChecks(add, where+".yaml", s.YAML)
	if s.Matches != nil {
		validateRegexp(add, where, "matches", *s.Matches)
	}
	if s.NotMatches != nil {
		validateRegexp(add, where, "not_matches", *s.NotMatches)
	}
	validateLineRelation(add, where, "permutation_of", s.PermutationOf)
	validateLineRelation(add, where, "subset_of", s.SubsetOf)
	validateStringList(add, where, "contains", s.Contains)
	validateStringList(add, where, "not_contains", s.NotContains)
	validateContainsOverlap(add, where, s.Contains, s.NotContains, spec.FoldCRLF)
	if s.Matches != nil && s.NotMatches != nil && *s.Matches == *s.NotMatches {
		add(diag.ExclusiveKeys, "%s: matches and not_matches are the same pattern %q, so no output can satisfy both", where, *s.Matches)
	}

	if s.HasCount() {
		validateStreamCount(add, where, s, matchers)
	}

	if s.Line != nil {
		if *s.Line < 1 {
			add(diag.OutOfRange, "%s.line must be >= 1 (got %d)", where, *s.Line)
		}
		// line narrows the stream to one line, so it only composes with the
		// text matchers — json/snapshot operate on the whole document.
		if s.JSONLines != nil || len(s.JSON) > 0 || len(s.YAML) > 0 || s.Snapshot != "" {
			add(diag.ExclusiveKeys, "%s.line cannot be combined with json/yaml/snapshot (use contains/matches/equals/empty)", where)
		}
	}
}

// validateLineRelation refuses an empty reference for a line relation (#658).
// An empty one compares against no lines at all: `permutation_of: ""` is
// `empty: true` written obscurely, and `subset_of: ""` can then only pass for
// output that is itself empty — both are claims the author has a plainer way to
// state, and neither is what someone writing a relation meant.
func validateLineRelation(add addFunc, where, key string, ref *string) {
	if ref != nil && *ref == "" {
		add(diag.VacuousMatcher, "%s.%s compares against no lines; use empty: true to assert that %s is empty", where, key, where)
	}
}

// validateStreamCount checks a stream assert's occurrence bounds (#396). A
// count bound needs exactly one countable matcher to count; contains and
// matches both compose freely without it, so the ambiguity only appears once a
// bound is written, and it has to be refused there rather than resolved by a
// precedence rule nobody would remember.
func validateStreamCount(add addFunc, where string, s *spec.StreamAssert, matchers []string) {
	validateCountBounds(add, where, s.Count, s.MinCount, s.MaxCount)
	countable := 0
	if s.Contains != nil {
		countable++
		if len(s.Contains) > 1 {
			add(diag.ExclusiveKeys, "%s: count applies to one substring; contains lists %d (write one assert per substring)", where, len(s.Contains))
		}
	}
	if s.Matches != nil {
		countable++
		// Zero-width matches are counted, so an empty-matching pattern under a
		// bound reports len(input)+1 occurrences of nothing: `max_count: 0` — the
		// documented way to say "never" — can then never pass, and the reported
		// count is about the length of the stream rather than about the pattern.
		// The pattern is legitimate without a bound, which is why the refusal
		// lives here rather than in validateRegexp.
		if matchesEmpty(*s.Matches) {
			add(diag.VacuousMatcher, "%s.matches %q matches the empty string, so a count bound counts one zero-width match per position rather than real occurrences; require at least one character (e.g. \"q+\")", where, *s.Matches)
		}
	}
	switch {
	case countable == 0:
		add(diag.KeyNeedsAnother, "%s: count/min_count/max_count need a contains or matches matcher to count", where)
	case countable > 1:
		add(diag.ChooseExactlyOne, "%s: count/min_count/max_count need exactly one countable matcher, but both contains and matches are set", where)
	}
	// The other text matchers stay meaningful next to a count, but the
	// whole-stream ones do not: `equals` already pins every byte.
	for _, m := range matchers {
		if streamExclusiveMatchers[m] {
			add(diag.ExclusiveKeys, "%s: count/min_count/max_count cannot be combined with %s", where, m)
		}
	}
}

// validateCountBounds checks the shape shared by every occurrence bound (#396):
// counts are non-negative, the exact form excludes the range form, and a range
// has to be satisfiable. An unsatisfiable range (min above max) is an authoring
// mistake that would otherwise fail at runtime with a message about the output
// rather than about the spec.
func validateCountBounds(add addFunc, where string, exact, minCount, maxCount *int) {
	for name, v := range map[string]*int{"count": exact, "min_count": minCount, "max_count": maxCount} {
		if v != nil && *v < 0 {
			add(diag.NegativeValue, "%s.%s must be >= 0 (got %d)", where, name, *v)
		}
	}
	if exact != nil && (minCount != nil || maxCount != nil) {
		add(diag.ExclusiveKeys, "%s: count is the exact form; use min_count/max_count for a range, not both", where)
	}
	if minCount != nil && maxCount != nil && *minCount > *maxCount {
		add(diag.EmptyInterval, "%s: min_count %d is greater than max_count %d, so nothing can satisfy it", where, *minCount, *maxCount)
	}
}

// validateSizeBounds is validateCountBounds for the byte-size family (#397).
func validateSizeBounds(add addFunc, where string, exact, minSize, maxSize *int64) {
	for name, v := range map[string]*int64{"size": exact, "min_size": minSize, "max_size": maxSize} {
		if v != nil && *v < 0 {
			add(diag.NegativeValue, "%s.%s must be >= 0 (got %d)", where, name, *v)
		}
	}
	if exact != nil && (minSize != nil || maxSize != nil) {
		add(diag.ExclusiveKeys, "%s: size is the exact form; use min_size/max_size for a range, not both", where)
	}
	if minSize != nil && maxSize != nil && *minSize > *maxSize {
		add(diag.EmptyInterval, "%s: min_size %d is greater than max_size %d, so nothing can satisfy it", where, *minSize, *maxSize)
	}
}

// requireExactlyOne reports a matcher block that set none or several of its
// alternatives. The list of alternatives is written once here per call site:
// spelling it twice — for "none" and for "several" — is how the two messages
// drift apart when a matcher is added.
func requireExactlyOne(add addFunc, where, alternatives string, n int) {
	requireOneOf(add, where, alternatives, alternatives, n)
}

// requireOneOf is requireExactlyOne for a block whose two rules cover different
// key sets: satisfied names every key that satisfies the at-least-one rule, and
// exclusive names only the keys that may not appear together. They differ where
// a family composes instead of competing — a file assert is satisfied by a size
// bound alone, which no content matcher excludes — and naming the exclusive set
// in the "none" message sends the author looking for a matcher they may not
// need.
func requireOneOf(add addFunc, where, satisfied, exclusive string, n int) {
	switch {
	case n == 0:
		add(diag.ChooseExactlyOne, "%s: must set one of %s", where, satisfied)
	case n > 1:
		add(diag.ChooseExactlyOne, "%s: must set exactly one of %s", where, exclusive)
	}
}

// fileMatchers names every matcher a file assert may set, in the order the
// diagnostic reads them out: the attributes, the content matchers it shares with
// a stream, its own equals_file, and the size bounds.
const fileMatchers = "exists/executable/mode/" + streamMatcherList + "/equals_file/size/min_size/max_size"

// fileWholeContent are the content matchers that pin the whole file, so each
// is used on its own; the stream's whole-stream matchers plus equals_file.
func fileWholeContent(m string) bool {
	return streamExclusiveMatchers[m] || m == "equals_file"
}

// fileModePattern is an octal permission mode: three digits, or four with the
// setuid/setgid/sticky digit in front, as fixture.mode takes it.
var fileModePattern = regexp.MustCompile(`^[0-7]{3,4}$`)

func validateFile(add addFunc, where string, f *spec.FileAssert) {
	if f.Path == "" {
		add(diag.RequiredKey, "%s.path is required", where)
	}
	// text is a store-only selector (#158), not an assertion matcher.
	if f.Text != nil {
		add(diag.KeyNotHere, "%s: text is only valid in a store source, not an assertion", where)
	}
	s := f.Stream()
	content := s.SetMatchers()
	if f.EqualsFile != nil {
		content = append(content, "equals_file")
		if *f.EqualsFile == "" {
			add(diag.EmptyValue, "%s.equals_file must not be empty", where)
		}
	}

	// Something has to be checked. The size family composes with the rest and
	// can also stand alone (#397): "the failed run left a zero-byte file" is a
	// complete claim.
	if len(content) == 0 && f.Exists == nil && f.Executable == nil && f.Mode == nil && !f.HasSize() {
		add(diag.ChooseExactlyOne, "%s: must set one of %s", where, fileMatchers)
	}
	// As on a stream, the text matchers combine and a matcher that pins the
	// whole content stands alone.
	var whole []string
	for _, m := range content {
		if fileWholeContent(m) {
			whole = append(whole, m)
		}
	}
	if len(whole) > 0 && len(content) > 1 {
		add(diag.ChooseExactlyOne, "%s: %s cannot be combined with another content matcher (only contains/not_contains/matches/not_matches may be combined)", where, strings.Join(whole, "/"))
	}
	// An absent file has no content, no mode, and no size to check.
	if f.Mode != nil && !fileModePattern.MatchString(*f.Mode) {
		add(diag.BadFormat, "%s.mode %q is not an octal file mode (e.g. \"0644\")", where, *f.Mode)
	}
	if f.Exists != nil && !*f.Exists && (len(content) > 0 || f.Executable != nil || f.Mode != nil) {
		add(diag.ChooseExactlyOne, "%s: exists: false cannot be combined with another matcher — an absent file has nothing else to check", where)
	}

	validateFileMatcherValues(add, where, f)

	if f.HasSize() {
		validateSizeBounds(add, where, f.Size, f.MinSize, f.MaxSize)
		// A size bound has to stat a regular file; `exists: false` demands there
		// be nothing to stat. Nothing can satisfy both, so it is an authoring
		// mistake rather than a contract.
		if f.Exists != nil && !*f.Exists {
			add(diag.ExclusiveKeys, "%s: size/min_size/max_size cannot be combined with exists: false — an absent file has no size", where)
		}
		if f.Snapshot != "" {
			add(diag.ExclusiveKeys, "%s: size/min_size/max_size cannot be combined with snapshot — a snapshot already pins every byte", where)
		}
	}

	// A count bound counts the single `contains` substring or `matches`
	// pattern (#396), with the stream's rules.
	if f.HasCount() {
		validateStreamCount(add, where, s, content)
	}

	if f.Line != nil {
		validateFileLine(add, where, f, len(content) > 0)
	}
}

// validateFileMatcherValues checks the value each content matcher of a file
// assertion is given, as validateStream does for a stream.
func validateFileMatcherValues(add addFunc, where string, f *spec.FileAssert) {
	validateJSONLines(add, where+".json_lines", f.JSONLines)
	validateJSONChecks(add, where+".json", f.JSON)
	validateJSONChecks(add, where+".yaml", f.YAML)
	if f.Matches != nil {
		validateRegexp(add, where, "matches", *f.Matches)
	}
	if f.NotMatches != nil {
		validateRegexp(add, where, "not_matches", *f.NotMatches)
	}
	validateLineRelation(add, where, "permutation_of", f.PermutationOf)
	validateLineRelation(add, where, "subset_of", f.SubsetOf)
	validateStringList(add, where, "contains", f.Contains)
	validateStringList(add, where, "not_contains", f.NotContains)
	validateContainsOverlap(add, where, f.Contains, f.NotContains, literal)
	if f.Matches != nil && f.NotMatches != nil && *f.Matches == *f.NotMatches {
		add(diag.ExclusiveKeys, "%s: matches and not_matches are the same pattern %q, so no content can satisfy both", where, *f.Matches)
	}
}

// validateFileLine checks a file assertion's line selector.
func validateFileLine(add addFunc, where string, f *spec.FileAssert, hasContent bool) {
	if *f.Line < 1 {
		add(diag.OutOfRange, "%s.line must be >= 1 (got %d)", where, *f.Line)
	}
	// line narrows the content to one line, so it only composes with the
	// matchers that read text — json/yaml/snapshot and a whole-file
	// comparison read the whole document.
	if f.JSONLines != nil || len(f.JSON) > 0 || len(f.YAML) > 0 || f.Snapshot != "" || f.EqualsFile != nil {
		add(diag.ExclusiveKeys, "%s.line cannot be combined with json/yaml/snapshot/equals_file (use contains/matches/equals/empty)", where)
	}
	if !hasContent {
		add(diag.KeyNeedsAnother, "%s.line selects a line for a content matcher, but none is set", where)
	}
}

func validateHeaderMatch(add addFunc, where string, h *spec.HeaderMatch) {
	if h.Name == "" {
		add(diag.RequiredKey, "%s.name is required", where)
	}
	n := 0
	if h.Contains != nil {
		n++
	}
	if h.Equals != nil {
		n++
	}
	if h.Matches != nil {
		n++
		validateRegexp(add, where, "matches", *h.Matches)
	}
	requireExactlyOne(add, where, "contains/equals/matches", n)
}

// validateJSONChecks validates each check in a json/yaml matcher list (#156).
// The empty-list case is already rejected by JSONChecks.UnmarshalYAML; a nil
// list (the matcher is absent) is a no-op. Each entry names its index in the
// error location so a spec author can find the failing check.
func validateJSONChecks(add addFunc, where string, list spec.JSONChecks) {
	if len(list) == 1 {
		validateJSON(add, where, &list[0])
		return
	}
	for i := range list {
		validateJSON(add, fmt.Sprintf("%s[%d]", where, i), &list[i])
	}
}

func validateJSON(add addFunc, where string, j *spec.JSONAssert) {
	if j.Path == "" {
		add(diag.RequiredKey, "%s.path is required", where)
	} else if !strings.Contains(j.Path, "${") {
		// Parsed here as store and json_lines paths are: an invalid path used
		// to reach the matcher, and inside a mock where filter it excluded
		// every request and let count: 0 pass. A path built from ${name} is
		// only known when the step runs, where the matcher reports it.
		if _, err := jp.ParseString(j.Path); err != nil {
			add(diag.BadFormat, "%s.path %q is not a valid JSON path: %v", where, j.Path, err)
		}
	}
	n := 0
	if j.HasEquals() {
		n++
	}
	if j.Matches != nil {
		n++
		validateRegexp(add, where, "matches", *j.Matches)
	}
	if j.Length != nil {
		n++
		if *j.Length < 0 {
			add(diag.NegativeValue, "%s.length must be >= 0 (got %d); no array, object, or string has a negative length", where, *j.Length)
		}
	}
	// A lower and an upper bound together are one matcher, a range; two lower
	// or two upper bounds are not.
	lower, upper := countBools(j.Gt != nil, j.Gte != nil), countBools(j.Lt != nil, j.Lte != nil)
	switch {
	case lower > 1:
		add(diag.ChooseExactlyOne, "%s: gt and gte cannot be combined; set one lower bound", where)
	case upper > 1:
		add(diag.ChooseExactlyOne, "%s: lt and lte cannot be combined; set one upper bound", where)
	}
	if lower > 0 || upper > 0 {
		n++
	}
	if j.Exists != nil {
		n++
	}
	requireExactlyOne(add, where, "equals/matches/length/gt/gte/lt/lte/exists (a lower and an upper bound may be combined)", n)
	// YAML reads .nan and .inf as floats. NaN is unordered, so no value can
	// satisfy or fail a bound against it (comparing with one used to panic),
	// and an infinite bound states nothing a finite one cannot.
	finite := true
	for _, b := range j.Bounds() {
		if _, ok := b.Rat(); !ok {
			add(diag.OutOfRange, "%s.%s must be a finite number (got %v)", where, b.Op, b.Value)
			finite = false
		}
	}
	if finite && emptyJSONInterval(j.Bounds()) {
		add(diag.EmptyInterval, "%s: the bounds %s leave no value, so nothing can satisfy them", where, boundsText(j))
	}
}

// emptyJSONInterval reports whether a lower and an upper bound leave no value
// between them. It compares the exact bounds, not their floats: two integers
// beyond 2^53 that share a float64 still bound a non-empty range.
func emptyJSONInterval(bounds []spec.JSONBound) bool {
	var lower, upper *spec.JSONBound
	for i := range bounds {
		switch bounds[i].Op {
		case "gt", "gte":
			lower = &bounds[i]
		case "lt", "lte":
			upper = &bounds[i]
		}
	}
	if lower == nil || upper == nil {
		return false
	}
	lo, ok1 := lower.Rat()
	hi, ok2 := upper.Rat()
	if !ok1 || !ok2 {
		return false
	}
	c := lo.Cmp(hi)
	if lower.Op == "gte" && upper.Op == "lte" {
		return c > 0
	}
	return c >= 0
}

// boundsText renders a json check's bounds for a message.
func boundsText(j *spec.JSONAssert) string {
	parts := []string{}
	for _, b := range j.Bounds() {
		parts = append(parts, fmt.Sprintf("%s %s", b.Symbol, b))
	}
	return strings.Join(parts, " and ")
}

// validateStringList rejects an explicitly-empty contains/not_contains list
// (`contains: []`), which would otherwise decode to a present-but-empty matcher
// that trivially passes, and rejects any empty-string element: `contains: ""`
// is an always-true no-op and `not_contains: ""` can never pass (every string
// contains the empty substring), so either is an authoring mistake — caught at
// load time like the empty-list case and like validateChanges' empty entries.
func validateStringList(add addFunc, where, key string, l spec.StringList) {
	if l != nil && len(l) == 0 {
		add(diag.EmptyValue, "%s.%s must not be empty", where, key)
	}
	for i, s := range l {
		if s == "" {
			add(diag.VacuousMatcher, "%s.%s[%d] is an empty string, which matches everything (contains) or nothing (not_contains); remove it or give a real substring", where, key, i)
		}
	}
}

// validateContainsOverlap refuses a contains/not_contains pair of one assert
// that shares an entry: no output can both hold and not hold the same
// substring, so the assertion runs and then fails with a message about the
// program under test ("the substring %q was unexpectedly present"), which sends
// a reviewer to the CLI instead of to the spec. Which half reports depends on
// the observed output, so the same broken spec accuses different things on
// different days.
//
// The comparison is literal apart from CRLF folding, which is what the engine
// does to a needle before matching: comparing raw here would give the loader
// and the engine different answers for a spec authored in a CRLF editor.
// `contains: [abc]` against `not_contains: [abcd]` is satisfiable and keeps
// loading.
//
// norm is how the matchers compare: spec.FoldCRLF where the target's line
// endings are normalized, literal for a file, which is compared as written
// (there "\n" and "\r\n" are different needles and can both hold).
func validateContainsOverlap(add addFunc, where string, contains, notContains []string, norm func(string) string) {
	if len(contains) == 0 || len(notContains) == 0 {
		return
	}
	forbidden := make(map[string]bool, len(notContains))
	for _, s := range notContains {
		forbidden[norm(s)] = true
	}
	reported := map[string]bool{}
	for _, s := range contains {
		folded := norm(s)
		if forbidden[folded] && !reported[folded] {
			reported[folded] = true
			add(diag.ExclusiveKeys, "%s: contains and not_contains both list %q, so nothing can satisfy the assertion", where, s)
		}
	}
}

// literal compares a matcher value as written.
func literal(s string) string { return s }

// validateRegexp rejects an empty pattern and an uncompilable one for a
// matches/not_matches matcher. An empty regexp matches everything, so `matches:
// ""` is an always-true no-op and `not_matches: ""` can never pass — either is
// an authoring mistake, caught at load time like the empty-string contains/
// not_contains case in validateStringList.
func validateRegexp(add addFunc, where, key, pattern string) {
	if pattern == "" {
		add(diag.VacuousMatcher, "%s.%s must not be an empty regexp, which matches everything (matches) or nothing (not_matches); remove it or give a real pattern", where, key)
		return
	}
	if _, err := regexp.Compile(pattern); err != nil {
		add(diag.BadRegexp, "%s.%s %q is not a valid regexp: %v", where, key, pattern, err)
		return
	}
	// A not_matches pattern that matches the empty string (e.g. "z*", "a?",
	// "(foo)?", "x{0,3}") matches at position 0 of every input, so not_matches
	// can never pass — the same trap as the empty pattern above. Caught at load
	// time rather than failing at runtime with a confusing "unexpectedly matched"
	// hint. An empty-matching pattern under a bare matches is legitimate (it
	// matches everything, which the author may intend); the places where it is
	// not are refused by their own callers through matchesEmpty.
	if key == "not_matches" && matchesEmpty(pattern) {
		add(diag.VacuousMatcher, "%s.%s %q matches the empty string, so not_matches can never pass; anchor it or require at least one character (e.g. \"z+\")", where, key, pattern)
	}
}

// matchesEmpty reports whether a pattern matches the empty string — the
// `*`-where-`+`-was-meant shape ("q*", "[0-9]*", "(foo)?", "x{0,3}"). It is the
// one predicate every caller asks, so the rules cannot drift: a pattern that
// matches nothing at all still matches at position 0 of every input, which
// makes an occurrence count meaningless (one zero-width match per byte plus
// one), shreds a scrub placeholder between every byte, and captures the empty
// string from a stream that plainly contains the value.
//
// A pattern that does not compile answers false; its own diagnostic says so.
func matchesEmpty(pattern string) bool {
	re, err := regexp.Compile(pattern)
	return err == nil && re.MatchString("")
}

// validateDuration checks a duration assert (#31): at least one bound, lt/lte
// and gt/gte mutually exclusive, every bound a valid Go duration, and any
// interval non-empty (lower < upper).
func validateDuration(add addFunc, where string, d *spec.DurationAssert) {
	parse := func(field, val string) (time.Duration, bool) {
		if val == "" || len(spec.VarRefs(val)) > 0 {
			return 0, false
		}
		dur, err := time.ParseDuration(val)
		if err != nil {
			add(diag.BadDuration, "%s.%s %q is not a valid duration (e.g. \"2s\", \"100ms\")", where, field, val)
			return 0, false
		}
		// A measured wall-clock duration is never negative, so a negative bound
		// is always an authoring mistake: gt/gte trivially hold and lt/lte can
		// never pass. Caught at load time like the empty-interval case below.
		if dur < 0 {
			add(diag.NegativeValue, "%s.%s must not be negative (got %q); a measured duration is never below zero", where, field, val)
			return 0, false
		}
		return dur, true
	}
	lt, ltOK := parse("lt", d.LT)
	lte, lteOK := parse("lte", d.LTE)
	gt, gtOK := parse("gt", d.GT)
	gte, gteOK := parse("gte", d.GTE)

	if d.LT == "" && d.LTE == "" && d.GT == "" && d.GTE == "" {
		add(diag.ChooseAtLeastOne, "%s: set at least one bound (lt/lte/gt/gte)", where)
		return
	}
	if d.LT != "" && d.LTE != "" {
		add(diag.ExclusiveKeys, "%s: set only one upper bound (lt or lte, not both)", where)
	}
	if d.GT != "" && d.GTE != "" {
		add(diag.ExclusiveKeys, "%s: set only one lower bound (gt or gte, not both)", where)
	}

	// The interval, when both ends are present, must be non-empty. lte/gte
	// endpoints may touch (lte == gte is the single-point interval); strict
	// bounds must leave room.
	upper, upOK := lt, ltOK
	upStrict := true
	if lteOK {
		upper, upOK, upStrict = lte, true, false
	}
	lower, lowOK := gt, gtOK
	lowStrict := true
	if gteOK {
		lower, lowOK, lowStrict = gte, true, false
	}
	if upOK && lowOK {
		if (upStrict || lowStrict) && lower >= upper {
			add(diag.EmptyInterval, "%s: the bounds form an empty interval (lower %s is not below upper %s)", where, lower, upper)
		} else if !upStrict && !lowStrict && lower > upper {
			add(diag.EmptyInterval, "%s: the bounds form an empty interval (lower %s exceeds upper %s)", where, lower, upper)
		}
	}
}

// validateMockAssert checks a `mock:` assertion (#24): a declared server
// name (listed on a miss, mirroring the unknown-runner message), a sane
// count, and well-formed header/query/body matchers. A nil mockNames (retry.until)
// skips the declared-name check.
func validateMockAssert(add addFunc, where string, m *spec.MockAssert, mockNames map[string]bool) {
	switch {
	case m.Name == "":
		add(diag.RequiredKey, "%s.name is required (the mock server whose recorded requests to check)", where)
	case mockNames != nil && !mockNames[m.Name]:
		declared := "none"
		if len(mockNames) > 0 {
			declared = strings.Join(slices.Sorted(maps.Keys(mockNames)), ", ")
		}
		add(diag.NameNotDeclared, "%s.name %q is not a declared mock server (declared: %s)", where, m.Name, declared)
	}
	validateCountBounds(add, where, m.Count, m.MinCount, m.MaxCount)
	if m.Header != nil || m.Query != nil || m.Body != nil {
		switch {
		case m.Count != nil && *m.Count == 0:
			add(diag.ExclusiveKeys, "%s: count: 0 cannot be combined with header/query/body matchers (there is no request to match)", where)
		case m.MaxCount != nil && *m.MaxCount == 0:
			add(diag.ExclusiveKeys, "%s: max_count: 0 cannot be combined with header/query/body matchers (there is no request to match)", where)
		}
	}
	if m.Where != nil {
		validateMockWhere(add, where+".where", m.Where)
	}
	if m.Header != nil {
		validateHeaderMatch(add, where+".header", m.Header)
	}
	if m.Query != nil {
		validateHeaderMatch(add, where+".query", m.Query)
	}
	if m.Body != nil {
		validateStream(add, where+".body", m.Body)
	}
}

// validateMockWhere checks a mock assertion's request filter: at least one
// matcher, each well formed. A snapshot is refused because the filter runs
// against every recorded request, and one golden file cannot be the body of
// each of them; under --update-snapshots it would be rewritten per request.
func validateMockWhere(add addFunc, where string, w *spec.MockWhere) {
	if w.Header == nil && w.Query == nil && w.Body == nil {
		add(diag.ChooseAtLeastOne, "%s must set at least one of header, query, or body (the matchers a request must satisfy to be counted)", where)
		return
	}
	if w.Header != nil {
		validateHeaderMatch(add, where+".header", w.Header)
	}
	if w.Query != nil {
		validateHeaderMatch(add, where+".query", w.Query)
	}
	if w.Body != nil {
		if w.Body.Snapshot != "" {
			add(diag.KeyNotHere, "%s.body.snapshot is not allowed in a request filter (it would compare every recorded request against one golden file); use it in the top-level body, which checks the last matching request", where)
			return
		}
		validateStream(add, where+".body", w.Body)
	}
}
