package ptyrun

import (
	"bytes"
	"fmt"
	"io"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/nao1215/atago/internal/runner"
	"github.com/nao1215/atago/internal/spec"
)

func TestVirtualPlacementIDs(t *testing.T) {
	p := &spec.PTY{Graphics: "kitty", Rows: 4, Cols: 10}
	q := newTerminalQueries(p, io.Discard)
	transcript := apc("a=T,U=1,p=11,f=24,s=1,v=1,c=1,r=1,i=42,q=2;AAAB") +
		apc("a=p,U=1,p=12,i=42,c=2,r=1") +
		"\x1b[38;5;42;58;5;11m\U0010eeee\x1b[2;1H\x1b[58;5;12m\U0010eeee\U0010eeee"
	q.consume([]byte(transcript))
	_, cells := renderScreenCells([]byte(transcript), p, nil)
	checkPlaceholderImages(t, q.graphics.snapshotScreen(cells), [][4]int{{1, 1, 1, 1}, {2, 1, 1, 2}})
	q.consume([]byte(apc("a=p,U=1,p=12,i=42,c=1,r=1")))
	checkPlaceholderImages(t, q.graphics.snapshotScreen(cells), [][4]int{{1, 1, 1, 1}, {2, 1, 1, 1}})
}

func TestVirtualTextOnlySpill(t *testing.T) {
	for _, erase := range []string{"\x1b[2J", "\x1b[2K", "\r ", "\b ", "\n\n\n\n"} {
		t.Run(fmt.Sprintf("%q", erase), func(t *testing.T) {
			p := &spec.PTY{Graphics: "kitty", Rows: 4, Cols: 10}
			q := newTerminalQueries(p, io.Discard)
			consume := func(s string) { q.consume([]byte(s)) }
			consume(apc("a=T,U=1,f=24,s=1,v=1,c=1,r=1,i=42,q=2;AAAB"))
			o := &frameObserver{region: spec.ImageRegion{Row: 1, Col: 1, Rows: 1, Cols: 2}, end: time.Now().Add(time.Second), seen: map[[32]byte]bool{}, limit: 10}
			q.graphics.observer = o
			consume("\x1b[3;1H\x1b[38;5;42m\U0010eeee\u0305\u0305" + erase)
			if o.spill == "" {
				t.Fatal("text-only erase hid a visible spill")
			}
		})
	}
}

func TestFrameBaselineUsesLiveScreen(t *testing.T) {
	p := &spec.PTY{Graphics: "kitty", Rows: 4, Cols: 10}
	f := &fakePTY{end: io.EOF}
	term := startTranscriptDrain(f, p)
	<-term.readDone
	// currentScreen returns a stale cached grid, while the screen sampled at
	// observer installation already contains the placeholder.
	term.screenLen = 0
	term.cellsCache = nil
	term.graphics.command([]byte("Ga=T,U=1,f=24,s=1,v=1,c=1,r=1,i=42,q=2;AAAB"))
	_, live := renderScreenCells([]byte("\x1b[38;5;42m\U0010eeee"), p, nil)
	term.graphics.screen = func() [][]runner.ScreenCell {
		if term.graphics.mu.TryLock() {
			term.graphics.mu.Unlock()
			t.Error("baseline screen was read without graphics.mu")
		}
		return live
	}
	proc := fakeSession(f, 0)
	d := &sessionDriver{p: p, term: term, proc: proc}
	done := make(chan *sessionOutcome, 1)
	n := 1
	go func() {
		done <- d.waitFrames(t.Context(), &spec.PTYExpectScreen{ScreenAssert: spec.ScreenAssert{Images: &spec.ScreenImages{MinFrames: &n, Window: "100ms", Within: &spec.ImageRegion{Row: 1, Col: 1, Rows: 4, Cols: 10}}}})
	}()
	// Sampling after installation must not turn the baseline into a new frame.
	deadline := time.After(time.Second)
	for {
		term.graphics.mu.Lock()
		installed := term.graphics.observer != nil
		if installed {
			term.graphics.observeVirtualFrames()
		}
		term.graphics.mu.Unlock()
		if installed {
			break
		}
		select {
		case <-deadline:
			t.Fatal("observer was not installed")
		default:
			time.Sleep(time.Millisecond)
		}
	}
	outcome := <-done
	if outcome == nil || outcome.ef == nil || !strings.Contains(outcome.ef.Check.Actual, "0 distinct frames") {
		t.Fatalf("pre-window image counted as a new frame: %+v", outcome)
	}
}

// Fixed input sizes and a fixed iteration count keep the before/after run
// bounded: go test -run '^$' -bench BenchmarkVirtualFrameInput -benchtime=1x.
func BenchmarkVirtualFrameInput(b *testing.B) {
	for _, kind := range []string{"text", "transfer"} {
		for _, size := range []int{64 << 10, 256 << 10} {
			b.Run(fmt.Sprintf("%s/%d", kind, size), func(b *testing.B) {
				chunk := bytes.Repeat([]byte("x"), 4096)
				if kind == "transfer" {
					chunk = []byte(apc("m=1,q=2;" + strings.Repeat("A", 4080)))
				}
				reads := size / 4096
				b.SetBytes(int64(reads * len(chunk)))
				b.ReportAllocs()
				for b.Loop() {
					p := &spec.PTY{Graphics: "kitty", Rows: 4, Cols: 10}
					q := newTerminalQueries(p, io.Discard)
					term := &transcriptDrain{p: p}
					prefix := apc("a=T,U=1,f=24,s=1,v=1,c=1,r=1,i=42,q=2;AAAB") + "\x1b[38;5;42m\U0010eeee\x1b[0m\x1b[?7l"
					if kind == "transfer" {
						prefix += apc("a=t,f=24,s=1,v=1,i=43,q=2,m=1;AAAA")
					}
					term.transcript = append(term.transcript, prefix...)
					q.consume([]byte(prefix))
					q.graphics.observer = &frameObserver{region: spec.ImageRegion{Row: 1, Col: 1, Rows: 4, Cols: 10}, end: time.Now().Add(time.Hour), seen: map[[32]byte]bool{}, limit: 1}
					for range reads {
						term.transcript = append(term.transcript, chunk...)
						q.consume(chunk)
					}
				}
			})
		}
	}
}

func TestLiveFrameScreenMatchesReplay(t *testing.T) {
	for _, text := range []string{"e\u0301", "日本", "\U0001f469\u200d\U0001f4bb", "\u2764\ufe0f", "1\ufe0f\u20e3", "\U0001f1ef\U0001f1f5"} {
		for _, prefix := range []string{"", "12345678", "123456789", "1234567890123456789", "\x1b[38;5;42m" + strings.Repeat("\U0010eeee", 9)} {
			t.Run(fmt.Sprintf("%q/%q", text, prefix), func(t *testing.T) {
				p := &spec.PTY{Graphics: "kitty", Rows: 2, Cols: 10}
				q := newTerminalQueries(p, io.Discard)
				transcript := prefix + text + "\x1b[38;5;42m\U0010eeee\u0305\u0305"
				for _, b := range []byte(transcript) {
					q.consume([]byte{b})
				}
				_, want := renderScreenCells([]byte(transcript), p, nil)
				got := q.graphics.screen()
				if !reflect.DeepEqual(got, want) {
					t.Fatalf("stream screen differs from replay:\ngot %#v\nwant %#v", got, want)
				}
			})
		}
	}
}

func TestVirtualPlacementLifecycle(t *testing.T) {
	p := &spec.PTY{Graphics: "kitty", Rows: 4, Cols: 10}
	q := newTerminalQueries(p, io.Discard)
	q.consume([]byte(apc("a=T,U=1,p=11,f=24,s=1,v=1,c=1,r=1,i=42,q=2;AAAB") + apc("a=p,U=1,p=12,i=42,c=1,r=1")))
	_, cells := renderScreenCells([]byte("\x1b[38;5;42m\U0010eeee"), p, nil)
	checkPlaceholderImages(t, q.graphics.snapshotScreen(cells), [][4]int{{1, 1, 1, 1}})
	// Retransmitting data invalidates every old placement, including p=12.
	q.consume([]byte(apc("a=T,U=1,p=11,f=24,s=1,v=1,c=1,r=1,i=42,q=2;AAAC")))
	_, cells = renderScreenCells([]byte("\x1b[38;5;42;58;5;12m\U0010eeee"), p, nil)
	checkPlaceholderImages(t, q.graphics.snapshotScreen(cells), nil)
	if len(q.graphics.images) != 1 {
		t.Fatal("retransmission left stale placements")
	}
}

func TestVirtualPlacementDeletionAndBound(t *testing.T) {
	p := &spec.PTY{Graphics: "kitty", Rows: 4, Cols: 10}
	q := newTerminalQueries(p, io.Discard)
	q.consume([]byte(apc("a=T,U=1,p=11,f=24,s=1,v=1,c=1,r=1,i=42,q=2;AAAB") + apc("a=p,U=1,p=12,i=42,c=1,r=1")))
	_, cells := renderScreenCells([]byte("\x1b[38;5;42;58;5;11m\U0010eeee\x1b[2;1H\x1b[58;5;12m\U0010eeee"), p, nil)
	q.consume([]byte(apc("a=d,d=i,i=42,p=11")))
	checkPlaceholderImages(t, q.graphics.snapshotScreen(cells), [][4]int{{2, 1, 1, 1}})
	q.consume([]byte(apc("a=p,U=1,p=11,i=42,c=1,r=1")))
	checkPlaceholderImages(t, q.graphics.snapshotScreen(cells), [][4]int{{1, 1, 1, 1}, {2, 1, 1, 1}})
	for n := 1; n <= maxGraphicsImages+1; n++ {
		q.consume([]byte(apc(fmt.Sprintf("a=p,U=1,p=%d,i=42,c=1,r=1", n))))
	}
	if len(q.graphics.images) != maxGraphicsImages {
		t.Fatalf("placement storage = %d", len(q.graphics.images))
	}
}

func TestLiveFrameScreenIgnoresLargeControlStrings(t *testing.T) {
	for _, intro := range []string{"\x1b_", "\x1bP", "\x1b]"} {
		t.Run(fmt.Sprintf("%q", intro), func(t *testing.T) {
			p := &spec.PTY{Graphics: "kitty", Rows: 4, Cols: 10}
			q := newTerminalQueries(p, io.Discard)
			q.consume([]byte("\x1b[38;5;42m\U0010eeee\u0305\u0305\x1b[0m"))
			want := q.graphics.screen()
			input := []byte(intro + strings.Repeat("A", 4*maxQueryCarry) + "\x1b\\")
			for len(input) > 0 {
				n := min(1024, len(input))
				q.consume(input[:n])
				input = input[n:]
			}
			if !reflect.DeepEqual(q.graphics.screen(), want) {
				t.Fatal("control-string payload was rendered as text")
			}
		})
	}
}
