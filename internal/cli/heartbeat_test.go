package cli

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/nao1215/atago/internal/engine"
)

// fakeClock is a clock a test moves by hand.
type fakeClock struct{ t time.Time }

func (c *fakeClock) now() time.Time { return c.t }

func newTestHeartbeat(total int) (*heartbeat, *fakeClock, *bytes.Buffer) {
	clk := &fakeClock{t: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	var out bytes.Buffer
	return newHeartbeat(&out, "atago", total, clk.now, heartbeatQuiet), clk, &out
}

func TestHeartbeat_QuietRunPrintsProgress(t *testing.T) {
	t.Parallel()
	hb, clk, out := newTestHeartbeat(3)
	hb.started("s", "first")
	hb.finished("first", false)
	hb.started("s", "slow one")
	hb.started("s", "second slow")

	clk.t = clk.t.Add(29 * time.Second)
	if hb.tick() || out.Len() != 0 {
		t.Fatalf("printed before the quiet period ended: %q", out.String())
	}
	clk.t = clk.t.Add(61 * time.Second)
	if !hb.tick() {
		t.Fatal("no progress line after 90s of quiet")
	}
	if want := "atago: 1/3 scenarios done, running: slow one (+1 more), 1m30s elapsed\n"; out.String() != want {
		t.Errorf("got %q, want %q", out.String(), want)
	}
	// The line is output too: the next one waits a full period.
	out.Reset()
	clk.t = clk.t.Add(10 * time.Second)
	if hb.tick() {
		t.Errorf("printed again after 10s: %q", out.String())
	}
}

func TestHeartbeat_OutputRestartsTheQuietPeriod(t *testing.T) {
	t.Parallel()
	hb, clk, out := newTestHeartbeat(2)
	hb.started("s", "a")
	clk.t = clk.t.Add(25 * time.Second)
	hb.finished("a", true) // a progress dot was written
	clk.t = clk.t.Add(25 * time.Second)
	if hb.tick() {
		t.Errorf("printed although output was written 25s ago: %q", out.String())
	}
	// Without output, a finished scenario does not count as activity.
	hb2, clk2, out2 := newTestHeartbeat(2)
	hb2.started("s", "a")
	clk2.t = clk2.t.Add(25 * time.Second)
	hb2.finished("a", false)
	clk2.t = clk2.t.Add(5 * time.Second)
	if !hb2.tick() || !strings.HasPrefix(out2.String(), "atago: 1/2 scenarios done, 30s elapsed") {
		t.Errorf("got %q", out2.String())
	}
}

func TestHeartbeat_AttachKeepsTheExistingHook(t *testing.T) {
	t.Parallel()
	hb, _, _ := newTestHeartbeat(1)
	eng := engine.New()
	called := 0
	eng.OnScenario = func(engine.ScenarioResult) { called++ }
	hb.attach(eng)
	eng.OnScenarioStart("s", "x")
	eng.OnScenario(engine.ScenarioResult{Name: "x"})
	if called != 1 || hb.done != 1 || len(hb.running) != 0 {
		t.Errorf("called=%d done=%d running=%v", called, hb.done, hb.running)
	}
}

func TestHeartbeat_RunAndCloseStopPolling(t *testing.T) {
	t.Parallel()
	hb, _, _ := newTestHeartbeat(1)
	hb.run(time.Millisecond)
	time.Sleep(5 * time.Millisecond)
	hb.close()
	var nilHB *heartbeat
	nilHB.close() // a run on a terminal has none
}

func TestIsTerminal_ABufferIsNot(t *testing.T) {
	t.Parallel()
	if isTerminal(&bytes.Buffer{}) {
		t.Error("a buffer counted as a terminal")
	}
}
