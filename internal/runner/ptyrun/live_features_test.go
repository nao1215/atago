package ptyrun

import (
	"bytes"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/nao1215/atago/internal/spec"
)

func TestRepeatAndWaitTiming(t *testing.T) {
	t.Parallel()
	n := 3
	text := "next"
	f := &fakePTY{script: []readStep{bytesStep("ready")}, end: io.EOF}
	p := &spec.PTY{Command: "fake", Timeout: "1s", Session: []spec.PTYAction{
		{ExpectScreen: &spec.PTYExpectScreen{ScreenAssert: spec.ScreenAssert{StreamAssert: spec.StreamAssert{Contains: spec.StringList{"ready"}}}}},
		{Repeat: &spec.PTYRepeat{Count: &n, Steps: []spec.PTYRepeatStep{{Send: &spec.PTYSend{Text: &text}}, {ExpectScreen: &spec.PTYExpectScreen{Record: "redraw", ScreenAssert: spec.ScreenAssert{StreamAssert: spec.StreamAssert{Contains: spec.StringList{"ready"}}}}}}}},
	}}
	res, ef, err := driveSession(t.Context(), p, fakeSession(f, 0))
	if err != nil || ef != nil {
		t.Fatalf("%v %+v", err, ef)
	}
	if string(f.writes) != "nextnextnext" || len(res.ScreenWaits) != 4 {
		t.Fatalf("writes=%q waits=%+v", f.writes, res.ScreenWaits)
	}
	for _, w := range res.ScreenWaits {
		if !w.Matched || w.Duration < 0 {
			t.Fatalf("wait=%+v", w)
		}
	}
	if !strings.Contains(res.ScreenWaits[3].Action, "iteration 3") {
		t.Fatal(res.ScreenWaits)
	}
}

func TestRepeatUntilBound(t *testing.T) {
	t.Parallel()
	n := 2
	text := "next"
	f := &fakePTY{script: []readStep{bytesStep("ready")}, end: io.EOF}
	p := &spec.PTY{Command: "fake", Timeout: "1s", Session: []spec.PTYAction{{Repeat: &spec.PTYRepeat{MaxCount: &n, Until: &spec.ScreenAssert{StreamAssert: spec.StreamAssert{Contains: spec.StringList{"end"}}}, Steps: []spec.PTYRepeatStep{{Send: &spec.PTYSend{Text: &text}}}}}}}
	_, ef, err := driveSession(t.Context(), p, fakeSession(f, 0))
	if err != nil || ef == nil || !strings.Contains(ef.Check.Desc, "iteration 2") {
		t.Fatalf("%v %+v", err, ef)
	}
	if string(f.writes) != "nextnext" {
		t.Fatalf("writes=%q", f.writes)
	}
}

func TestGraphicsPlacementProtocols(t *testing.T) {
	t.Parallel()
	raw := fourByTwo()
	for name, payload := range map[string]string{
		"kitty":  apc("a=T,f=32,s=4,v=2,c=3,r=2;" + b64(raw)),
		"iterm2": "\x1b]1337;File=inline=1;width=3;height=2;preserveAspectRatio=0:" + b64(pngOf(t, raw, 4, 2)) + "\a",
		"sixel":  "\x1bPq\"1;1;30;40#1;2;100;0;0!30~-!30~\x1b\\",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var replies bytes.Buffer
			q := newTerminalQueries(&spec.PTY{Graphics: "kitty"}, &replies)
			// Split every byte, including cursor movement and graphic terminators.
			for _, b := range []byte("\x1b[4;5H" + payload) {
				q.consume([]byte{b})
			}
			images := q.graphics.snapshot()
			if len(images) != 1 {
				t.Fatalf("images=%+v", images)
			}
			im := images[0]
			if !im.Placed || im.Row != 4 || im.Col != 5 || im.Rows != 2 || im.Cols != 3 {
				t.Fatalf("placement=%+v", im)
			}
		})
	}
}

func TestDistinctFramesObserveEveryTransfer(t *testing.T) {
	t.Parallel()
	g := newKittyGraphics()
	g.observer = &frameObserver{region: spec.ImageRegion{Row: 1, Col: 1, Rows: 2, Cols: 2}, end: time.Now().Add(time.Second), seen: map[[32]byte]bool{}, limit: 10}
	g.consume([]byte(apc("a=T,f=24,s=1,v=1,i=1;AAAB") + apc("a=T,f=24,s=1,v=1,i=1;AAAC") + apc("a=T,f=24,s=1,v=1,i=1;AAAB")))
	if len(g.observer.seen) != 2 {
		t.Fatalf("distinct frames=%d", len(g.observer.seen))
	}
	g.consume([]byte(apc("a=T,f=24,s=1,v=1,c=3;AAAD")))
	if g.observer.spill == "" {
		t.Fatal("overflow was not recorded")
	}
}

func TestFramesRejectUnsupportedPresentation(t *testing.T) {
	t.Parallel()
	g := newKittyGraphics()
	g.observer = &frameObserver{region: spec.ImageRegion{Row: 1, Col: 1, Rows: 2, Cols: 2}, end: time.Now().Add(time.Second), seen: map[[32]byte]bool{}, limit: 10}
	g.consume([]byte(apc("a=t,f=24,s=1,v=1,i=1;AAAB")))
	if len(g.observer.seen) != 0 || g.observer.spill != "" {
		t.Fatal("transmission without presentation counted as a frame")
	}
	g.consume([]byte(apc("a=T,U=1,f=24,s=1,v=1,i=1;AAAB")))
	if len(g.observer.seen) != 0 || g.observer.spill != "" {
		t.Fatal("invisible virtual prototype counted as a frame")
	}
	g.consume([]byte(apc("a=T,X=1,f=24,s=1,v=1,i=1;AAAB") + apc("a=T,f=24,s=1,v=1,i=1;AAAC")))
	if !strings.Contains(g.observer.spill, "unsupported") && !strings.Contains(g.observer.spill, "no supported") {
		t.Fatal("unsupported presentation was forgotten after replacement")
	}
}
