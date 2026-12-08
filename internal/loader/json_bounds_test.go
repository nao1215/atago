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
