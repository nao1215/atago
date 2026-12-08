package spec

import "testing"

// TestOutcomeAfter pins which asserts speak for a step: those after it and
// before the next step that produces a result, through fixtures and stores.
func TestOutcomeAfter(t *testing.T) {
	t.Parallel()
	yes, no := true, false
	run := Step{Run: &Run{Command: "x"}}
	exit := Step{Assert: &Assert{ExitCode: &ExitCode{Equals: new(int)}}}
	stdout := Step{Assert: &Assert{Stdout: &StreamAssert{Contains: StringList{"x"}}}}
	file := Step{Assert: &Assert{File: &FileAssert{Path: "f"}}}
	killed := Step{Assert: &Assert{TimedOut: &yes}}
	notKilled := Step{Assert: &Assert{TimedOut: &no}}
	store := Step{Store: &Store{Name: "v"}}
	for _, tc := range []struct {
		name  string
		steps []Step
		want  Outcome
	}{
		{"nothing after", []Step{run}, Outcome{}},
		{"exit_code", []Step{run, exit}, Outcome{Read: true, Exit: true}},
		{"stdout reads only", []Step{run, stdout}, Outcome{Read: true}},
		{"file reads nothing of the result", []Step{run, file}, Outcome{}},
		{"timed_out true states the outcome", []Step{run, killed}, Outcome{Read: true, Exit: true, TimedOut: true}},
		{"timed_out false judges a kill only", []Step{run, notKilled}, Outcome{Read: true, TimedOut: true}},
		{"through a store", []Step{run, store, exit}, Outcome{Read: true, Exit: true}},
		{"stops at the next run", []Step{run, run, exit}, Outcome{}},
	} {
		if got := OutcomeAfter(tc.steps, 0); got != tc.want {
			t.Errorf("%s: OutcomeAfter = %+v, want %+v", tc.name, got, tc.want)
		}
	}
}
