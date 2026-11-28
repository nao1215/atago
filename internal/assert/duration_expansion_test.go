package assert

import (
	"strings"
	"testing"
	"time"

	"github.com/nao1215/atago/internal/runner"
	"github.com/nao1215/atago/internal/spec"
)

func TestExpandedDurationValidation(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		value string
		ok    bool
	}{{"2s", true}, {"1s", true}, {"", false}, {"bad", false}, {"-1s", false}, {"${missing}", false}, {"1", false}} {
		input := &spec.Assert{Duration: &spec.DurationAssert{LTE: "${bound}", Sources: map[string]string{"lte": "test.yaml:4:7"}}}
		expanded := spec.WalkAssertStrings(input, func(s string) string { return strings.ReplaceAll(s, "${bound}", tc.value) })
		got := checkDuration(expanded.Duration, &runner.Result{Duration: time.Second})
		if got.OK != tc.ok || (!got.OK && !strings.Contains(got.Hint, "test.yaml:4:7")) {
			t.Fatalf("value=%q check=%+v", tc.value, got)
		}
		if input.Duration.LTE != "${bound}" {
			t.Fatal("authored bound mutated")
		}
	}
	d := &spec.DurationAssert{GT: "2s", LT: "1s"}
	if got := checkDuration(d, &runner.Result{Duration: time.Second}); got.OK || !strings.Contains(got.Hint, "empty interval") {
		t.Fatal(got)
	}
}
