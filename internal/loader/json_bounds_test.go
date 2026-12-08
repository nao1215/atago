package loader

import "testing"

// TestJSONBounds_NonFiniteRejected is the load-time half of S1: `.nan` and
// `.inf` decode as floats, and a NaN bound reached big.NewFloat in the
// matcher, which panics. No value can be compared with NaN, and an infinite
// bound states nothing a finite bound could not, so both are refused when the
// spec loads.
func TestJSONBounds_NonFiniteRejected(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, bound string }{
		{"nan gte", "gte: .nan"},
		{"nan lt", "lt: .NaN"},
		{"inf lte", "lte: .inf"},
		{"neg inf gt", "gt: -.inf"},
	} {
		mustReject(t, tc.name, specSteps("run: {command: x}", `assert: {stdout: {json: {path: "$.n", `+tc.bound+`}}}`), "must be a finite number")
	}
}

// TestJSONBounds_IntervalUsesAuthoredDigits is the load-time half of S3: the
// interval check compared the float64 bounds, so two integers beyond 2^53 that
// collapse to one float made a non-empty interval look empty.
func TestJSONBounds_IntervalUsesAuthoredDigits(t *testing.T) {
	t.Parallel()
	mustLoadSpec(t, "t.atago.yaml", specSteps("run: {command: x}", `assert: {stdout: {json: {path: "$.n", gt: 9007199254740992, lt: 9007199254740993}}}`))
	mustLoadSpec(t, "t.atago.yaml", specSteps("run: {command: x}", `assert: {stdout: {json: {path: "$.n", gte: 9007199254740992, lte: 9007199254740993}}}`))
	mustReject(t, "exact empty", specSteps("run: {command: x}", `assert: {stdout: {json: {path: "$.n", gte: 9007199254740993, lte: 9007199254740992}}}`), "leave no value")
}

// TestJSONPath_SyntaxCheckedAtLoad is the load-time half of S2: a json check's
// path was checked for emptiness only, so "$[" reached the matcher, and inside
// a mock assertion's where filter it excluded every request and let count: 0
// pass. store and json_lines paths were already parsed at load; json and yaml
// checks now are too. A path built from ${name} is checked when it runs.
func TestJSONPath_SyntaxCheckedAtLoad(t *testing.T) {
	t.Parallel()
	mustReject(t, "stdout json", specSteps("run: {command: x}", `assert: {stdout: {json: {path: "$[", equals: 7}}}`), "is not a valid JSON path")
	mustReject(t, "stdout yaml list", specSteps("run: {command: x}", `assert: {stdout: {yaml: [{path: "$.a", equals: 1}, {path: "$[", equals: 7}]}}`), "is not a valid JSON path")
	mockSpec := "version: \"1\"\nsuite: {name: x}\nscenarios:\n  - name: a\n    steps:\n      - mock_server: {name: api, routes: [{path: /x, status: 200}]}\n" +
		"      - assert: {mock: {name: api, count: 0, where: {body: {json: {path: \"$[\", equals: 7}}}}}\n"
	mustReject(t, "mock where", mockSpec, "is not a valid JSON path")
	mustLoadSpec(t, "t.atago.yaml", specSteps("run: {command: x}", `store: {name: k, from: {stdout: {trim: true}}}`, `assert: {stdout: {json: {path: "$.${k}", exists: true}}}`))
}
