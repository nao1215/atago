package engine

import (
	"context"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/nao1215/atago/internal/loader"
)

// TestEngine_SignalGracefulShutdown proves the full #23 flow: a trap-based
// service receives SIGTERM from a signal step, the wait observes its exit,
// and the marker file it wrote is assertable — all race-free under the
// default parallelism because the target is atago's own service handle.
func TestEngine_SignalGracefulShutdown(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("signal steps are POSIX-only")
	}
	res := runSpec(t, `
version: "1"
suite:
  name: s
scenarios:
  - name: graceful shutdown on SIGTERM
    services:
      - name: server
        shell: true
        command: "trap 'echo graceful shutdown complete > server.log; exit 0' TERM; echo ready; while true; do sleep 0.1; done"
        ready: {log: ready, timeout: 5s}
    steps:
      - signal:
          service: server
          signal: TERM
          wait:
            timeout: 5s
      - assert:
          file:
            path: server.log
            contains: "graceful shutdown complete"
`)
	if res.Status != StatusPassed {
		t.Fatalf("status = %s, want passed: %+v", res.Status, res.Scenarios)
	}
}

// TestEngine_SignalWaitTimeoutFails proves a TERM-ignoring service fails the
// step with the documented message when wait elapses (#23).
func TestEngine_SignalWaitTimeoutFails(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("signal steps are POSIX-only")
	}
	res := runSpec(t, `
version: "1"
suite:
  name: s
scenarios:
  - name: stubborn service outlives the wait
    services:
      - name: stubborn
        shell: true
        command: "trap '' TERM; echo ready; while true; do sleep 0.2; done"
        ready: {log: ready, timeout: 5s}
    steps:
      - signal:
          service: stubborn
          signal: TERM
          wait:
            timeout: 300ms
`)
	if res.Status != StatusError {
		t.Fatalf("status = %s, want error: %+v", res.Status, res.Scenarios)
	}
	var msg string
	for _, sc := range res.Scenarios {
		for _, st := range sc.Steps {
			if st.ErrMsg != "" {
				msg = st.ErrMsg
			}
		}
	}
	if !strings.Contains(msg, `service "stubborn" did not exit within 300ms after SIGTERM`) {
		t.Errorf("ErrMsg = %q, want the documented did-not-exit message", msg)
	}
}

// TestEngine_SignalSuiteService proves a scenario's signal step can target a
// suite-wide service started by suite.setup (#23).
func TestEngine_SignalSuiteService(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("signal steps are POSIX-only")
	}
	res := runSpec(t, `
version: "1"
suite:
  name: s
  setup:
    - service:
        name: shared
        shell: true
        command: "trap 'exit 0' TERM; echo ready; while true; do sleep 0.1; done"
        ready: {log: ready, timeout: 5s}
scenarios:
  - name: signal the suite service
    steps:
      - signal:
          service: shared
          signal: TERM
          wait:
            timeout: 5s
      - run: {shell: true, command: echo done}
      - assert:
          exit_code: 0
`)
	if res.Status != StatusPassed {
		t.Fatalf("status = %s, want passed: %+v", res.Status, res.Scenarios)
	}
}

// TestEngine_SignalWaitEndsWithTheRun is the regression for a signal wait that
// ignored cancellation. The service's worker ignores TERM, so the wait would
// run for its whole timeout; Ctrl-C must cut it short and let teardown stop
// the service, instead of holding the run until the wait's hour is up.
func TestEngine_SignalWaitEndsWithTheRun(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("signal steps are POSIX-only")
	}
	s, err := loader.LoadBytes("t.atago.yaml", []byte(`
version: "1"
suite:
  name: s
scenarios:
  - name: a long wait on a worker that ignores TERM
    services:
      - name: stubborn
        shell: true
        command: "sh -c 'trap \"\" TERM; while :; do sleep 0.1; done' & echo ready; wait"
        ready: {log: ready, timeout: 5s}
    steps:
      - signal:
          service: stubborn
          signal: TERM
          wait:
            timeout: 1h
`))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	time.AfterFunc(500*time.Millisecond, cancel)
	done := make(chan *SuiteResult, 1)
	start := time.Now()
	go func() { done <- New().Run(ctx, s, "t.atago.yaml") }()
	select {
	case res := <-done:
		if res.Status == StatusPassed {
			t.Fatalf("status = %s, want the canceled run not to pass", res.Status)
		}
		if elapsed := time.Since(start); elapsed > 8*time.Second {
			t.Errorf("the canceled run took %s", elapsed)
		}
	case <-time.After(15 * time.Second):
		t.Fatal("the run did not end within 15s of starting although it was canceled at 500ms: the signal wait ignores cancellation")
	}
}
