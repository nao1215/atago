package assert

import (
	"testing"

	"github.com/nao1215/atago/internal/spec"
)

// A json check may set a lower and an upper bound together. It describes the
// whole range and, when it fails, names the one bound that did not hold, the
// way a duration assertion does.
func TestCheckJSON_Range(t *testing.T) {
	t.Parallel()
	data := []byte(`{"n": 7, "s": "x"}`)
	tests := []struct {
		name                   string
		j                      spec.JSONAssert
		wantOK                 bool
		wantDesc, wantExpect   string
		wantActual, wantInHint string
	}{
		{name: "inside", j: spec.JSONAssert{Path: "$.n", Gte: f64p(5), Lt: f64p(10)}, wantOK: true, wantDesc: "d < 10 and >= 5"},
		{name: "on the inclusive edges", j: spec.JSONAssert{Path: "$.n", Gte: f64p(7), Lte: f64p(7)}, wantOK: true, wantDesc: "d <= 7 and >= 7"},
		{
			name: "above the upper bound", j: spec.JSONAssert{Path: "$.n", Gt: f64p(1), Lt: f64p(7)},
			wantDesc: "d < 7 and > 1", wantExpect: "$.n < 7", wantActual: "$.n = 7", wantInHint: "is not lt 7",
		},
		{
			name: "below the lower bound", j: spec.JSONAssert{Path: "$.n", Gt: f64p(7), Lte: f64p(9)},
			wantDesc: "d <= 9 and > 7", wantExpect: "$.n > 7", wantActual: "$.n = 7", wantInHint: "is not gt 7",
		},
		{
			name: "not numeric", j: spec.JSONAssert{Path: "$.s", Gt: f64p(1), Lt: f64p(9)},
			wantExpect: "$.s is a number < 9", wantInHint: "not numeric",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := checkJSON("d", "stdout", data, &tt.j)
			if got.OK != tt.wantOK {
				t.Fatalf("OK = %v, want %v (%+v)", got.OK, tt.wantOK, got)
			}
			if tt.wantDesc != "" && got.Desc != tt.wantDesc {
				t.Errorf("Desc = %q, want %q", got.Desc, tt.wantDesc)
			}
			if tt.wantExpect != "" && got.Expected != tt.wantExpect {
				t.Errorf("Expected = %q, want %q", got.Expected, tt.wantExpect)
			}
			if tt.wantActual != "" && got.Actual != tt.wantActual {
				t.Errorf("Actual = %q, want %q", got.Actual, tt.wantActual)
			}
			if tt.wantInHint != "" && !contains(got.Hint, tt.wantInHint) {
				t.Errorf("Hint = %q, want it to contain %q", got.Hint, tt.wantInHint)
			}
		})
	}
}
