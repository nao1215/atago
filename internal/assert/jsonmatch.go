package assert

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/big"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/nao1215/atago/internal/plural"
	"github.com/nao1215/atago/internal/spec"
	"github.com/nao1215/atago/internal/yaml"
	"github.com/ohler55/ojg/jp"
	"github.com/ohler55/ojg/oj"
)

// checkJSONChecks applies every JSONPath check in the list to data (all must
// hold, #156), parsing it as JSON — or as YAML when isYAML is set. The payload
// is parsed ONCE and every check runs against the same decoded value. It
// returns the first failing check, or the last passing result when they all
// pass. A single-element list produces byte-identical output to the pre-list
// scalar form so the common case is unchanged.
//
// secrets, when set, masks the declared secret values; a failure that quotes
// the document masks it whole before cutting the excerpt, so a secret that
// straddles the cut cannot leave its first bytes behind.
func checkJSONChecks(desc, name string, data []byte, checks spec.JSONChecks, isYAML bool, secrets func([]byte) []byte) *CheckResult {
	parsed, cr := parseDoc(desc, name, data, isYAML)
	if cr != nil {
		return cr
	}
	var last *CheckResult
	for i := range checks {
		d := desc
		if len(checks) > 1 {
			d = fmt.Sprintf("%s[%d]", desc, i)
		}
		r := applyJSONMatch(d, parsed, &checks[i])
		if !r.OK {
			if r.Actual == noMatch {
				doc := data
				if secrets != nil {
					doc = secrets(doc)
				}
				r.Actual = noMatchIn(doc)
			}
			return r
		}
		last = r
	}
	return last
}

// noMatch is the Actual of a check whose path selected no value.
const noMatch = "no match"

// documentExcerptLimit bounds how much of the document a no-match failure
// shows: enough to see the shape the path missed (a key spelled differently, an
// array where an object was expected), small enough to keep a failure block
// readable. --artifacts-dir keeps the whole document.
const documentExcerptLimit = 500

// noMatchIn renders the Actual of a path that selected nothing, with the start
// of the document it looked in. A bare "no match" left the reader to rerun the
// command to see what it printed.
func noMatchIn(data []byte) string {
	doc := strings.TrimSpace(string(data))
	if len(doc) <= documentExcerptLimit {
		return noMatch + " in:\n" + doc
	}
	cut := documentExcerptLimit
	for cut > 0 && !utf8.RuneStart(doc[cut]) {
		cut--
	}
	return fmt.Sprintf("%s in (first %d of %d bytes):\n%s\n... (truncated)", noMatch, cut, len(doc), doc[:cut])
}

// parseDoc decodes data as JSON (or YAML when isYAML is set) into the generic
// value model the JSONPath engine walks, returning a failure CheckResult for
// empty or malformed input. It is the shared parse step behind checkJSON/
// checkYAML and the list form, so the payload is decoded once per assertion.
func parseDoc(desc, name string, data []byte, isYAML bool) (any, *CheckResult) {
	kind := "JSON"
	if isYAML {
		kind = "YAML"
	}
	// oj.Parse treats empty/whitespace input as a valid (nil) document, which
	// would otherwise yield a misleading "selected no value" instead of telling
	// the user the stream was empty. Surfaced by dogfooding `gup list --json`,
	// which prints nothing when no tools are installed.
	if strings.TrimSpace(string(data)) == "" {
		return nil, &CheckResult{
			Desc:     desc,
			Expected: "valid " + kind,
			Actual:   "(empty)",
			Hint:     fmt.Sprintf("%s was empty, so it is not valid %s", name, kind),
		}
	}
	var parsed any
	var err error
	if isYAML {
		err = yaml.Unmarshal(data, &parsed)
	} else {
		parsed, err = parseJSON(data)
	}
	if err != nil {
		return nil, &CheckResult{
			Desc:     desc,
			Expected: "valid " + kind,
			Actual:   excerpt(string(data)),
			Hint:     fmt.Sprintf("%s was not valid %s: %v", name, kind, err),
		}
	}
	return parsed, nil
}

// parseJSON decodes JSON, converting a panic from the third-party parser into an
// error. ojg's oj.Parse can panic ("assignment to entry in nil map") on some
// malformed input; the payload is the untrusted output of the program under
// test, so atago must report invalid JSON rather than crash. Found by
// FuzzValuesEqual.
func parseJSON(data []byte) (v any, err error) {
	defer func() {
		if r := recover(); r != nil {
			v, err = nil, errors.New("the parser could not decode it")
		}
	}()
	return oj.Parse(data)
}

// applyJSONMatch selects nodes from an already-decoded generic value with a
// JSONPath and applies the configured matcher. Callers parse with parseDoc
// first, choosing JSON or YAML.
func applyJSONMatch(desc string, parsed any, j *spec.JSONAssert) *CheckResult {
	expr, err := jp.ParseString(j.Path)
	if err != nil {
		return &CheckResult{Desc: desc, Hint: fmt.Sprintf("invalid JSON path %q: %v", j.Path, err)}
	}
	nodes := expr.Get(parsed)

	switch {
	case j.Length != nil:
		return jsonLength(desc, j.Path, nodes, *j.Length)
	case j.Matches != nil:
		return jsonMatches(desc, j.Path, nodes, *j.Matches)
	case len(j.Bounds()) > 0:
		return jsonCompare(desc, j.Path, nodes, j.Bounds())
	case j.HasEquals():
		return jsonEquals(desc, j.Path, nodes, j.Equals)
	case j.Exists != nil:
		return jsonExists(desc, j.Path, nodes, *j.Exists)
	default:
		return &CheckResult{Desc: desc, Hint: "json matcher must set equals/matches/length/gt/gte/lt/lte/exists"}
	}
}

// jsonCompare asserts a numeric ordering (gt/gte/lt/lte) on the single selected
// node. The node must be a number or a numeric string; anything else is a clear
// failure rather than a silent pass.
func jsonCompare(desc, path string, nodes []any, bounds []spec.JSONBound) *CheckResult {
	node, cr := single(desc, path, nodes)
	if cr != nil {
		return cr
	}
	// The description names the whole range and a failure names the one bound
	// that did not hold, as a duration assertion does.
	labels := make([]string, len(bounds))
	for i, b := range bounds {
		labels[i] = fmt.Sprintf("%s %s", b.Symbol, b)
	}
	d := fmt.Sprintf("%s %s", desc, strings.Join(labels, " and "))
	for i, b := range bounds {
		want, ok := b.Rat()
		if !ok {
			// The loader refuses a non-finite bound; this is a check built in
			// Go. Fail it rather than compare against NaN, which used to panic.
			return &CheckResult{
				Desc: desc,
				Hint: fmt.Sprintf("the %s bound %v is not a finite number, so nothing can be compared with it", b.Op, b.Value),
			}
		}
		cmp, ok := numericCmp(node, want)
		if !ok {
			return &CheckResult{
				Desc:     desc,
				Expected: fmt.Sprintf("%s is a number %s", path, labels[i]),
				Actual:   fmt.Sprintf("%s = %s", path, displayValue(node)),
				Hint:     fmt.Sprintf("value at %s is not numeric, so it cannot be compared with %s", path, b.Op),
			}
		}
		var holds bool
		switch b.Op {
		case "gt":
			holds = cmp > 0
		case "gte":
			holds = cmp >= 0
		case "lt":
			holds = cmp < 0
		case "lte":
			holds = cmp <= 0
		}
		if !holds {
			return &CheckResult{
				Desc:     d,
				Expected: fmt.Sprintf("%s %s", path, labels[i]),
				Actual:   fmt.Sprintf("%s = %s", path, displayValue(node)),
				Hint:     fmt.Sprintf("value at %s (%s) is not %s %s", path, displayValue(node), b.Op, b),
			}
		}
	}
	return pass(d)
}

// numericCmp returns the sign of node−want (−1, 0, +1) for a numeric ordering.
// Both sides are exact rationals: a JSON integer beyond 2^53 and the authored
// bound keep every digit, and a decimal such as 0.1 is the decimal, not the
// binary float nearest it. ok is false when node is not numeric (nor a numeric
// string), and for NaN, which is unordered: comparing it used to report
// equality, so "NaN" passed both gte: 0 and lte: 0.
func numericCmp(node any, want *big.Rat) (int, bool) {
	if ni, ok := toBigInt(node); ok {
		return new(big.Rat).SetInt(ni).Cmp(want), true
	}
	if s, ok := numericText(node); ok {
		if r, ok := spec.ExactDecimal(s); ok {
			return r.Cmp(want), true
		}
	}
	nf, ok := toFloat(node)
	if !ok || math.IsNaN(nf) {
		return 0, false
	}
	// An infinity (a numeric string such as "Inf", or a number too large for a
	// float64) lies beyond every bound, which the loader keeps finite.
	if math.IsInf(nf, 0) {
		if nf > 0 {
			return 1, true
		}
		return -1, true
	}
	r, ok := spec.ExactDecimal(strconv.FormatFloat(nf, 'g', -1, 64))
	if !ok {
		return 0, false
	}
	return r.Cmp(want), true
}

// numericText returns the decimal text a numeric node carries: the digits of
// a json.Number or a numeric string as written, and the shortest form of a
// float (so a 0.1 in the document compares as 0.1). ok is false for anything
// else; the caller then falls back to the float conversion.
func numericText(node any) (string, bool) {
	switch t := node.(type) {
	case json.Number:
		return strings.TrimSpace(string(t)), true
	case string:
		return strings.TrimSpace(t), true
	case float64:
		if math.IsNaN(t) || math.IsInf(t, 0) {
			return "", false
		}
		return strconv.FormatFloat(t, 'g', -1, 64), true
	case float32:
		f := float64(t)
		if math.IsNaN(f) || math.IsInf(f, 0) {
			return "", false
		}
		return strconv.FormatFloat(f, 'g', -1, 32), true
	}
	return "", false
}

func opSymbol(op string) string {
	switch op {
	case "gt":
		return ">"
	case "gte":
		return ">="
	case "lt":
		return "<"
	case "lte":
		return "<="
	}
	return op
}

// formatNum prints an integral float without a trailing ".0" so failure messages
// read naturally (e.g. "3" not "3.000000").
func formatNum(f float64) string {
	if f == float64(int64(f)) {
		return fmt.Sprintf("%d", int64(f))
	}
	return fmt.Sprintf("%g", f)
}

func jsonEquals(desc, path string, nodes []any, want any) *CheckResult {
	node, cr := single(desc, path, nodes)
	if cr != nil {
		return cr
	}
	d := fmt.Sprintf("%s == %s", desc, displayValue(want))
	if valuesEqual(node, want) {
		return pass(d)
	}
	return &CheckResult{
		Desc:     d,
		Expected: fmt.Sprintf("%s == %s", path, displayValue(want)),
		Actual:   fmt.Sprintf("%s = %s", path, displayValue(node)),
		Hint:     fmt.Sprintf("value at %s did not equal %s", path, displayValue(want)),
	}
}

// displayValue renders a JSON value for a failure message so two values that
// differ only in type or in surrounding whitespace do not print identically.
// The string "true" shows as `"true"` next to the boolean true, and " x " keeps
// its spaces visible — without quoting, a mismatch report read as "expected x,
// got x". Numbers, booleans, and null stay bare so the common case reads as the
// JSON the tool emitted.
func displayValue(v any) string {
	switch t := v.(type) {
	case string:
		return strconv.Quote(t)
	default:
		return renderNode(v)
	}
}

// renderNode renders a selected JSON value for a matcher subject or a failure
// message. Floating-point numbers print without scientific notation — a whole
// number like 1000000.0 reads as "1000000", not "1e+06" — so `matches` sees the
// digits a spec author wrote and a failure message stays readable. Everything
// else falls back to the default Go rendering (json.Number already carries its
// exact digits as a string).
func renderNode(v any) string {
	switch t := v.(type) {
	case float64:
		return formatNum(t)
	case float32:
		return formatNum(float64(t))
	case nil:
		// A JSON null is nil in Go, and fmt prints that as "<nil>" — a Go-ism in
		// a message about someone else's JSON, and a subject the `matches`
		// matcher could never be written against. The store path already refuses
		// to leak it; the matchers now spell it the way the document does.
		return "null"
	default:
		return fmt.Sprintf("%v", v)
	}
}

func jsonMatches(desc, path string, nodes []any, pattern string) *CheckResult {
	node, cr := single(desc, path, nodes)
	if cr != nil {
		return cr
	}
	re, err := regexp.Compile(pattern)
	if err != nil {
		return &CheckResult{Desc: desc, Hint: fmt.Sprintf("invalid regexp %q: %v", pattern, err)}
	}
	got := renderNode(node)
	if re.MatchString(got) {
		return pass(desc)
	}
	return &CheckResult{
		Desc:     desc,
		Expected: fmt.Sprintf("%s matches /%s/", path, pattern),
		Actual:   fmt.Sprintf("%s = %q", path, got),
		Hint:     fmt.Sprintf("value at %s did not match /%s/", path, pattern),
	}
}

func jsonLength(desc, path string, nodes []any, want int) *CheckResult {
	node, cr := single(desc, path, nodes)
	if cr != nil {
		return cr
	}
	got, ok := lengthOf(node)
	if !ok {
		return &CheckResult{
			Desc: desc,
			Hint: fmt.Sprintf("value at %s is not an array, object, or string and has no length", path),
		}
	}
	if got == want {
		return pass(fmt.Sprintf("%s length == %d", desc, want))
	}
	return &CheckResult{
		Desc:     desc,
		Expected: fmt.Sprintf("%s length == %d", path, want),
		Actual:   fmt.Sprintf("%s length == %d", path, got),
		Hint:     fmt.Sprintf("length at %s was %d, expected %d", path, got, want),
	}
}

// jsonExists asserts whether the path selects anything. Unlike the value
// matchers it does not go through single: a wildcard path that selects several
// values exists, and a path that selects none is the passing case of
// exists: false rather than a failure.
func jsonExists(desc, path string, nodes []any, want bool) *CheckResult {
	if want {
		if len(nodes) > 0 {
			return pass(desc + " exists")
		}
		return &CheckResult{
			Desc:     desc + " exists",
			Expected: fmt.Sprintf("a value at %s", path),
			Actual:   noMatch,
			Hint:     fmt.Sprintf("JSON path %s selected no value", path),
		}
	}
	d := desc + " does not exist"
	switch len(nodes) {
	case 0:
		return pass(d)
	case 1:
		return &CheckResult{
			Desc:     d,
			Expected: fmt.Sprintf("no value at %s", path),
			Actual:   fmt.Sprintf("%s = %s", path, displayValue(nodes[0])),
			Hint:     fmt.Sprintf("JSON path %s selected a value, expected none", path),
		}
	default:
		return &CheckResult{
			Desc:     d,
			Expected: fmt.Sprintf("no value at %s", path),
			Actual:   plural.Count(len(nodes), "match", "matches"),
			Hint:     fmt.Sprintf("JSON path %s selected %s, expected none", path, plural.Count(len(nodes), "value", "values")),
		}
	}
}

// single requires exactly one matched node and returns a failure CheckResult
// otherwise.
func single(desc, path string, nodes []any) (any, *CheckResult) {
	switch len(nodes) {
	case 1:
		return nodes[0], nil
	case 0:
		return nil, &CheckResult{
			Desc:     desc,
			Expected: fmt.Sprintf("a value at %s", path),
			Actual:   noMatch,
			Hint:     fmt.Sprintf("JSON path %s selected no value", path),
		}
	default:
		return nil, &CheckResult{
			Desc:     desc,
			Expected: fmt.Sprintf("a single value at %s", path),
			Actual:   plural.Count(len(nodes), "match", "matches"),
			Hint:     fmt.Sprintf("JSON path %s selected %s; use a more specific path", path, plural.Count(len(nodes), "value", "values")),
		}
	}
}

func lengthOf(v any) (int, bool) {
	switch t := v.(type) {
	case []any:
		return len(t), true
	case map[string]any:
		return len(t), true
	case string:
		// Count characters, not bytes: a spec author asking for the length of a
		// string means "how many characters", so a multi-byte value like "café"
		// is length 4, not 5. Array/object length is element count either way.
		return utf8.RuneCountInString(t), true
	default:
		return 0, false
	}
}

// valuesEqual compares a selected JSON node with a YAML-decoded expected value.
// It normalizes numeric types (int/float and numeric/string-number) and, for
// objects and arrays, recurses so nested structures compare by value rather
// than by fmt.Sprintf output. Map comparison is key-order independent (#40).
func valuesEqual(node, want any) bool {
	// Numeric normalization (int 2 == 2.0, and a numeric string vs a number) is
	// intended, but only when at least ONE side is a genuine number: two DIFFERENT
	// strings that merely parse to the same float ("2" vs "2.0", "1e3" vs "1000")
	// must not be reported equal by an exact `equals`. Gating on a real numeric
	// operand keeps number/numeric-string equality while making string-vs-string
	// byte-exact.
	if isNumericKind(node) || isNumericKind(want) {
		if eq, ok := numericEqual(node, want); ok {
			return eq
		}
	}
	switch n := node.(type) {
	case map[string]any:
		return mapValuesEqual(n, want)
	case []any:
		return sliceValuesEqual(n, want)
	case string:
		// A non-numeric node vs a string is a string match (the string-vs-number
		// case was already handled by the numeric branch above). Comparing by
		// fmt.Sprintf would let a JSON string equal a like-printed non-string.
		w, ok := want.(string)
		return ok && n == w
	case bool:
		// A JSON boolean equals only a boolean: `true` must not equal the string
		// "true", which the old fmt.Sprintf fallback reported as a false pass.
		w, ok := want.(bool)
		return ok && n == w
	case nil:
		return want == nil
	}
	return fmt.Sprintf("%v", node) == fmt.Sprintf("%v", want)
}

// numericEqual compares two values numerically. ok is false when neither the
// exact-integer nor the float comparison applied (one side is not a number in
// any usable shape), telling valuesEqual to fall through to the structural
// rules. Exact integer comparison is preferred: two distinct integers beyond
// 2^53 (a JSON id, or a value beyond int64 that decodes as json.Number) round
// to the same float64, so a float compare would report them equal. big.Int
// keeps every digit.
func numericEqual(node, want any) (eq, ok bool) {
	if ni, o := toBigInt(node); o {
		if wi, o := toBigInt(want); o {
			return ni.Cmp(wi) == 0, true
		}
	}
	if nf, o := toFloat(node); o {
		if wf, o := toFloat(want); o {
			return nf == wf, true
		}
	}
	return false, false
}

// mapValuesEqual compares a JSON object with the expected value, key-order
// independent (#40): want must be an object with the same keys, every value
// equal.
func mapValuesEqual(n map[string]any, want any) bool {
	w, ok := want.(map[string]any)
	if !ok || len(n) != len(w) {
		return false
	}
	for k, nv := range n {
		wv, present := w[k]
		if !present || !valuesEqual(nv, wv) {
			return false
		}
	}
	return true
}

// sliceValuesEqual compares a JSON array with the expected value elementwise,
// in order.
func sliceValuesEqual(n []any, want any) bool {
	w, ok := want.([]any)
	if !ok || len(n) != len(w) {
		return false
	}
	for i := range n {
		if !valuesEqual(n[i], w[i]) {
			return false
		}
	}
	return true
}

// isNumericKind reports whether v is a genuine number (not an arbitrary numeric
// string). It gates valuesEqual's numeric coercion so string-vs-string equality
// stays byte-exact. Unsigned kinds are included because the YAML reader decodes
// a large integer that overflows int64 as uint64, and json.Number because oj
// decodes an integer beyond int64/uint64 as one — both are real numbers from a
// parsed document, so an `equals` against a numeric spec value must compare them
// numerically (via toBigInt/toFloat), not lexically.
func isNumericKind(v any) bool {
	switch v.(type) {
	case int, int8, int16, int32, int64,
		uint, uint8, uint16, uint32, uint64,
		float32, float64, json.Number:
		return true
	default:
		return false
	}
}

func toFloat(v any) (float64, bool) {
	switch t := v.(type) {
	case int:
		return float64(t), true
	case int8:
		return float64(t), true
	case int16:
		return float64(t), true
	case int32:
		return float64(t), true
	case int64:
		return float64(t), true
	case uint:
		return float64(t), true
	case uint8:
		return float64(t), true
	case uint16:
		return float64(t), true
	case uint32:
		return float64(t), true
	case uint64:
		return float64(t), true
	case float32:
		return float64(t), true
	case float64:
		return t, true
	case json.Number:
		// oj decodes a JSON integer beyond int64/uint64 range as json.Number
		// (a string carrying the exact digits). Without this case the numeric
		// matchers (gt/gte/lt/lte) reject a perfectly valid large number as
		// "not numeric".
		if f, err := strconv.ParseFloat(strings.TrimSpace(string(t)), 64); err == nil {
			return f, true
		}
	case string:
		// strconv.ParseFloat requires the WHOLE (trimmed) string to be a valid
		// float. fmt.Sscanf("%g") used to be used here, but it stops at the first
		// non-numeric byte and reports success on the prefix, so "1.2.3" parsed as
		// 1.2 and "3abc" as 3 — making version strings compare equal and string
		// fields silently pass numeric matchers. Requiring full consumption fixes
		// both.
		if f, err := strconv.ParseFloat(strings.TrimSpace(t), 64); err == nil {
			return f, true
		}
	}
	return 0, false
}

// toBigInt returns v as an exact arbitrary-precision integer when it is an
// integer value: a signed/unsigned integer kind, an integer-valued float, a
// json.Number, or a numeric string with no fractional part. It is the exact
// half of the numeric comparison — non-integers (2.5) return false so the
// caller falls back to float comparison. Using big.Int keeps large integers
// (JSON ids beyond 2^53, values beyond uint64) byte-exact where float64 would
// silently collapse distinct values.
func toBigInt(v any) (*big.Int, bool) {
	switch t := v.(type) {
	case int:
		return big.NewInt(int64(t)), true
	case int8:
		return big.NewInt(int64(t)), true
	case int16:
		return big.NewInt(int64(t)), true
	case int32:
		return big.NewInt(int64(t)), true
	case int64:
		return big.NewInt(t), true
	case uint:
		return new(big.Int).SetUint64(uint64(t)), true
	case uint8:
		return new(big.Int).SetUint64(uint64(t)), true
	case uint16:
		return new(big.Int).SetUint64(uint64(t)), true
	case uint32:
		return new(big.Int).SetUint64(uint64(t)), true
	case uint64:
		return new(big.Int).SetUint64(t), true
	case float32:
		return floatToBigInt(float64(t))
	case float64:
		return floatToBigInt(t)
	case json.Number:
		if i, ok := new(big.Int).SetString(strings.TrimSpace(string(t)), 10); ok {
			return i, true
		}
	case string:
		if i, ok := new(big.Int).SetString(strings.TrimSpace(t), 10); ok {
			return i, true
		}
	}
	return nil, false
}

// floatToBigInt returns a finite, integer-valued float as an exact integer.
// A fractional or non-finite value returns false so numeric equality falls back
// to float comparison.
func floatToBigInt(f float64) (*big.Int, bool) {
	if math.IsInf(f, 0) || math.IsNaN(f) || f != math.Trunc(f) {
		return nil, false
	}
	bi, _ := big.NewFloat(f).Int(nil)
	return bi, true
}
