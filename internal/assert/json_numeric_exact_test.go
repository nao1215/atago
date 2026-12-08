package assert

import (
	"math"
	"testing"

	"github.com/nao1215/atago/internal/loader"
	"github.com/nao1215/atago/internal/spec"
)

// TestCheckJSON_NaN is the S1 regression. A NaN bound built in Go (the loader
// refuses one in a spec) used to panic in big.NewFloat, and an observed "NaN"
// string parsed as a float that compares false both ways, so numericCmp
// reported equality and gte: 0 and lte: 0 both passed.
func TestCheckJSON_NaN(t *testing.T) {
	t.Parallel()
	nan := math.NaN()
	for _, tc := range []struct {
		name string
		data string
		j    spec.JSONAssert
	}{
		{"nan bound", `{"n":1}`, spec.JSONAssert{Path: "$.n", Gte: &nan}},
		{"nan string gte", `{"n":"NaN"}`, spec.JSONAssert{Path: "$.n", Gte: f64p(0)}},
		{"nan string lte", `{"n":"NaN"}`, spec.JSONAssert{Path: "$.n", Lte: f64p(0)}},
		{"nan string range", `{"n":"nan"}`, spec.JSONAssert{Path: "$.n", Gte: f64p(-1), Lte: f64p(1)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var got *CheckResult
			func() {
				defer func() {
					if r := recover(); r != nil {
						t.Fatalf("panicked: %v", r)
					}
				}()
				got = checkJSON("d", "stdout", []byte(tc.data), &tc.j)
			}()
			if got.OK {
				t.Fatalf("NaN satisfied a numeric bound: %+v", got)
			}
		})
	}
}

// TestCheckJSON_BoundsKeepAuthoredDigits is the S3 regression: a bound was
// stored as float64, so `gte: 9007199254740993` became 9007199254740992 before
// the exact integer comparison ever saw it, and the value one below the bound
// passed. Decimal bounds keep their digits the same way.
func TestCheckJSON_BoundsKeepAuthoredDigits(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, check, data string
		want              bool
	}{
		{"one below a 2^53+1 bound", `gte: 9007199254740993`, `{"n":9007199254740992}`, false},
		{"exactly a 2^53+1 bound", `gte: 9007199254740993`, `{"n":9007199254740993}`, true},
		{"lt a 2^53+1 bound", `lt: 9007199254740993`, `{"n":9007199254740993}`, false},
		{"max int64 is not lt itself", `lt: 9223372036854775807`, `{"n":"9223372036854775807"}`, false},
		{"decimal equal is not gt", `gt: 0.1`, `{"n":0.1}`, false},
		{"decimal equal is gte", `gte: 0.1`, `{"n":0.1}`, true},
		{"decimal equal is lte", `lte: 0.3`, `{"n":0.3}`, true},
		{"fraction above", `gt: 2.5`, `{"n":2.50000000000000001}`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			src := "version: \"1\"\nsuite: {name: x}\nscenarios:\n  - name: a\n    steps:\n      - run: {command: x}\n      - assert: {stdout: {json: {path: \"$.n\", " + tc.check + "}}}\n"
			s, err := loader.LoadBytes("t.atago.yaml", []byte(src))
			if err != nil {
				t.Fatalf("load: %v", err)
			}
			j := s.Scenarios[0].Steps[1].Assert.Stdout.JSON[0]
			got := checkJSON("d", "stdout", []byte(tc.data), &j)
			if got.OK != tc.want {
				t.Fatalf("OK = %v, want %v: %+v", got.OK, tc.want, got)
			}
		})
	}
}
