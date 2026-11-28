package engine

import (
	"context"
	"runtime"
	"testing"

	"github.com/nao1215/atago/internal/loader"
	"github.com/nao1215/atago/internal/runner"
	"github.com/nao1215/atago/internal/spec"
)

type memorySequenceRunner struct{ calls int }

func (r *memorySequenceRunner) Run(context.Context, *spec.Run, string) (*runner.Result, error) {
	peak := []int64{10, 100, 20}[r.calls]
	r.calls++
	return &runner.Result{PeakRSS: peak, Stdout: []byte("same")}, nil
}

func TestPeakRSSIncludesAllAttempts(t *testing.T) {
	t.Parallel()
	for _, policy := range []string{"deterministic: {runs: 3}", "retry: {times: 3, until: {stdout: {equals: never}}}"} {
		s, err := loader.LoadBytes("memory.atago.yaml", []byte(`version: "1"
suite: {name: memory}
scenarios:
  - name: attempts
    steps:
      - run:
          command: fake
          `+policy+`
`))
		if err != nil {
			t.Fatal(err)
		}
		e := New()
		sequence := &memorySequenceRunner{}
		e.cmd = sequence
		res := e.Run(context.Background(), s, "memory.atago.yaml")
		got := res.Scenarios[0].Steps[0].Run
		if got == nil || got.PeakRSS != 100 || sequence.calls != 3 {
			t.Fatalf("policy=%s result=%+v calls=%d", policy, got, sequence.calls)
		}
	}
}

func TestPeakRSSBoundAndTiming(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		bound  string
		failed bool
	}{{"1073741824", false}, {"1", true}} {
		res := runSpec(t, `version: "1"
suite: {name: memory}
scenarios:
  - name: memory
    steps:
      - run: {command: echo memory, shell: true, max_rss: `+tc.bound+`}
`)
		step := res.Scenarios[0].Steps[0]
		if step.Duration < 0 {
			t.Fatal("negative step duration")
		}
		if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
			if step.SkipReason == "" {
				t.Fatal("missing skip reason")
			}
			continue
		}
		if step.Run == nil || step.Run.PeakRSS <= 0 {
			t.Fatalf("result=%+v", step)
		}
		if (res.Status == StatusFailed) != tc.failed {
			t.Fatalf("result=%+v", res)
		}
	}
}
