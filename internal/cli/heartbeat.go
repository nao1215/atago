package cli

import (
	"fmt"
	"io"
	"os"
	"sync"
	"time"

	"golang.org/x/term"

	"github.com/nao1215/atago/internal/engine"
)

// heartbeatQuiet is how long a run may go without writing anything before it
// prints a progress line. A CI log that stays silent for minutes reads as a
// hang; a short run never reaches this and prints nothing extra.
const heartbeatQuiet = 30 * time.Second

// heartbeatPoll is how often the heartbeat checks whether the run went quiet.
const heartbeatPoll = time.Second

// heartbeat prints "atago: 37/120 scenarios done, running: <name>, 1m30s
// elapsed" on standard error when a run has written nothing for quiet. It
// exists for logs: on a terminal the progress dots or the verbose trace are
// already moving, so the caller only starts one when stderr is not a TTY. It
// never writes to stdout, which may carry a machine report.
type heartbeat struct {
	mu    sync.Mutex
	out   io.Writer
	label string
	now   func() time.Time
	quiet time.Duration
	start time.Time
	last  time.Time
	total int
	done  int
	// running holds the scenarios in flight in the order they started, so the
	// line names the one that has been running longest.
	running   []runningScenario
	stop      chan struct{}
	stopped   chan struct{}
	closeOnce sync.Once
}

// runningScenario is one scenario in flight. The suite is kept beside the
// name because two suites can run scenarios of the same name at once.
type runningScenario struct{ suite, name string }

func newHeartbeat(out io.Writer, label string, total int, now func() time.Time, quiet time.Duration) *heartbeat {
	t := now()
	return &heartbeat{out: out, label: label, now: now, quiet: quiet, start: t, last: t, total: total}
}

// started records a scenario that began running.
func (h *heartbeat) started(suite, name string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.running = append(h.running, runningScenario{suite, name})
}

// finished records a scenario that finished. wrote says the run printed
// something for it (a progress dot, a verbose trace), which restarts the
// quiet period.
func (h *heartbeat) finished(suite, name string, wrote bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.done++
	for i, r := range h.running {
		if r == (runningScenario{suite, name}) {
			h.running = append(h.running[:i], h.running[i+1:]...)
			break
		}
	}
	if wrote {
		h.last = h.now()
	}
}

// tick prints the progress line when the run has been quiet for the whole
// period, and reports whether it did. The line itself is output, so the next
// one comes a full period later.
func (h *heartbeat) tick() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	now := h.now()
	if now.Sub(h.last) < h.quiet {
		return false
	}
	h.last = now
	line := fmt.Sprintf("%s: %d/%d scenarios done", h.label, h.done, h.total)
	if len(h.running) > 0 {
		line += ", running: " + h.running[0].name
		if more := len(h.running) - 1; more > 0 {
			line += fmt.Sprintf(" (+%d more)", more)
		}
	}
	line += fmt.Sprintf(", %s elapsed", now.Sub(h.start).Round(time.Second))
	fmt.Fprintln(h.out, line)
	return true
}

// run polls tick until close is called.
func (h *heartbeat) run(poll time.Duration) {
	h.stop = make(chan struct{})
	h.stopped = make(chan struct{})
	go func() {
		defer close(h.stopped)
		t := time.NewTicker(poll)
		defer t.Stop()
		for {
			select {
			case <-t.C:
				h.tick()
			case <-h.stop:
				return
			}
		}
	}()
}

// close stops the polling and waits for it, so no progress line can land in
// the middle of the report that follows. Closing twice is harmless.
func (h *heartbeat) close() {
	if h == nil || h.stop == nil {
		return
	}
	h.closeOnce.Do(func() {
		close(h.stop)
		<-h.stopped
	})
}

// attach wires the heartbeat into the engine's scenario hooks, keeping
// whatever OnScenario already does (the progress dots or the verbose trace).
func (h *heartbeat) attach(eng *engine.Engine) {
	prev := eng.OnScenario
	eng.OnScenarioStart = h.started
	eng.OnScenario = func(sc engine.ScenarioResult) {
		if prev != nil {
			prev(sc)
		}
		h.finished(sc.Suite, sc.Name, prev != nil)
	}
}

// isTerminal reports whether w is a terminal. Anything that is not an
// *os.File (a pipe a test reads, a buffer) is not.
func isTerminal(w io.Writer) bool {
	f, ok := w.(*os.File)
	return ok && term.IsTerminal(int(f.Fd()))
}
