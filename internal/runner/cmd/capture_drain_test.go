package cmd

import (
	"strings"
	"testing"

	"github.com/nao1215/atago/internal/runner/procgroup"
)

// TestCaptureFailure_DrainWording pins what each way of giving up on a drain
// claims. Only the cases where a process of the step may hold the pipe carry
// the `service:` advice; the no-holder case states what atago checked and no
// more.
func TestCaptureFailure_DrainWording(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name     string
		err      error
		want     []string
		wantHint bool
	}{
		{"unknown holder", errDrainDeadline, []string{"still open 2s after the command exited"}, true},
		{
			"named holders",
			drainHeld([]procgroup.Proc{{PID: 42, Image: "sleeper.exe"}, {PID: 7}}),
			[]string{"created since the step began: pid 42 (sleeper.exe), pid 7"},
			true,
		},
		{"no holder", errDrainNoHolder, []string{"still open 10s after the command exited", "no process created in the scenario's job since the step began was still running"}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			msg := captureFailure("x", 0, tc.err).Error()
			if !strings.HasPrefix(msg, "ATG4403: ") {
				t.Errorf("message %q does not start with the code", msg)
			}
			for _, w := range tc.want {
				if !strings.Contains(msg, w) {
					t.Errorf("message %q does not contain %q", msg, w)
				}
			}
			if got := strings.Contains(msg, "outlived it"); got != tc.wantHint {
				t.Errorf("message %q: carries the outlived hint = %v, want %v", msg, got, tc.wantHint)
			}
		})
	}
}
