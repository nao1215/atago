package ptyrun

import (
	"bytes"
	"io"
	"testing"
	"time"

	"github.com/nao1215/atago/internal/assert"
	"github.com/nao1215/atago/internal/runner"
	"github.com/nao1215/atago/internal/spec"
)

func TestKittyPlaceholderFootprints(t *testing.T) {
	t.Parallel()
	const upload = "\x1b_Ga=T,U=1,f=24,s=1,v=1,c=3,r=2,i=42,q=2;AAAB\x1b\\"
	for _, tc := range []struct {
		name, transcript string
		want             [][4]int
	}{
		{"invisible prototype", upload, nil},
		{"explicit coordinates", upload + "\x1b[4;5H\x1b[38;5;42m\U0010eeee\u0305\u0305\U0010eeee\u0305\u030d\x1b[5;5H\U0010eeee\u030d\u0305\U0010eeee\u030d\u030d", [][4]int{{4, 5, 2, 2}}},
		{"row only", upload + "\x1b[4;5H\x1b[38;5;42m\U0010eeee\u0305\U0010eeee\U0010eeee\x1b[5;5H\U0010eeee\u030d\U0010eeee\U0010eeee", [][4]int{{4, 5, 2, 3}}},
		{"contiguous without marks", upload + "\x1b[4;5H\x1b[38;5;42m\U0010eeee\U0010eeee\x1b[5;5H\U0010eeee\U0010eeee", [][4]int{{4, 5, 2, 2}}},
		{"two copies of one image", upload + "\x1b[2;3H\x1b[38;5;42m\U0010eeee\u0305\u0305\U0010eeee\u0305\u030d\x1b[6;3H\U0010eeee\u0305\u0305\U0010eeee\u0305\u030d", [][4]int{{2, 3, 1, 2}, {6, 3, 1, 2}}},
		{"adjacent copies reset coordinates", upload + "\x1b[2;3H\x1b[38;5;42m\U0010eeee\u0305\u0305\U0010eeee\u0305\u0305", [][4]int{{2, 3, 1, 1}, {2, 4, 1, 1}}},
		{"cropped coordinates", upload + "\x1b[4;5H\x1b[38;5;42m\U0010eeee\u030d\u030d\U0010eeee\u030d\u030e", [][4]int{{4, 5, 1, 2}}},
		{"outside prototype", upload + "\x1b[38;5;42m\U0010eeee\u030e\u0305", nil},
		{"unknown id", upload + "\x1b[38;5;43m\U0010eeee", nil},
		{"default foreground", upload + "\U0010eeee", nil},
		{"ordinary colored text", upload + "\x1b[38;5;42mX\u0305\u0305", nil},
		{"overwrite", upload + "\x1b[38;5;42m\U0010eeee\x1b[H ", nil},
		{"erase", upload + "\x1b[38;5;42m\U0010eeee\x1b[2J", nil},
		{"scroll", upload + "\x1b[2;3H\x1b[38;5;42m\U0010eeee\x1b[1S", [][4]int{{1, 3, 1, 1}}},
		{"delete id", upload + "\x1b[38;5;42m\U0010eeee\x1b_Ga=d,d=i,i=42\x1b\\", nil},
		{"delete all preserves virtual", upload + "\x1b[38;5;42m\U0010eeee\x1b_Ga=d,d=a\x1b\\", [][4]int{{1, 1, 1, 1}}},
		{"truecolor id", "\x1b_Ga=T,U=1,f=24,s=1,v=1,c=2,r=1,i=66051,q=2;AAAB\x1b\\\x1b[3;4H\x1b[38;2;1;2;3m\U0010eeee\U0010eeee", [][4]int{{3, 4, 1, 2}}},
		{"high id byte inherited", "\x1b_Ga=T,U=1,f=24,s=1,v=1,c=3,r=1,i=33554474,q=2;AAAB\x1b\\\x1b[3;4H\x1b[38;5;42m\U0010eeee\u0305\u0305\u030e\U0010eeee\u0305\u030d\U0010eeee", [][4]int{{3, 4, 1, 3}}},
		{"transmit then virtual placement", "\x1b_Ga=t,f=24,s=1,v=1,i=42,q=2;AAAB\x1b\\\x1b_Ga=p,U=1,i=42,c=2,r=1\x1b\\\x1b[3;4H\x1b[38;5;42m\U0010eeee\U0010eeee", [][4]int{{3, 4, 1, 2}}},
		{"underline placement id", "\x1b_Ga=T,U=1,p=66051,f=24,s=1,v=1,c=2,r=1,i=42,q=2;AAAB\x1b\\\x1b[38;5;42;58;2;1;2;3m\U0010eeee\U0010eeee", [][4]int{{1, 1, 1, 2}}},
		{"wrong placement id", upload + "\x1b[38;5;42;58;5;99m\U0010eeee", nil},
		{"invalid diacritic", upload + "\x1b[38;5;42m\U0010eeee\u0301", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var replies bytes.Buffer
			p := &spec.PTY{Graphics: "kitty", Rows: 10, Cols: 20}
			q := newTerminalQueries(p, &replies)
			// Real protocol bytes, fragmented inside UTF-8 and combining marks.
			for _, b := range []byte(tc.transcript) {
				q.consume([]byte{b})
			}
			_, cells := renderScreenCells([]byte(tc.transcript), p, nil)
			images := q.graphics.snapshotScreen(cells)
			checkPlaceholderImages(t, images, tc.want)
		})
	}
}

func TestKittyPlaceholderScreenAssertions(t *testing.T) {
	t.Parallel()
	const transcript = "Post one\x1b[4;1HPost two\x1b[7;1HFooter" +
		"\x1b_Ga=T,U=1,f=24,s=1,v=1,c=2,r=1,i=42,q=2;AAAB\x1b\\" +
		"\x1b[2;1H\x1b[38;5;42m\U0010eeee\u0305\u0305\U0010eeee\u0305\u030d" +
		"\x1b[5;1H\U0010eeee\U0010eeee\x1b[0m"
	f := &fakePTY{script: []readStep{bytesStep(transcript)}, end: io.EOF}
	count, minCount := 2, 1
	si := &spec.ScreenImages{Count: &count, Regions: []spec.ScreenImageRegion{{After: "^Post ", Before: "^Footer", MinCount: minCount}}}
	es := &spec.PTYExpectScreen{ScreenAssert: spec.ScreenAssert{Images: si}}
	p := &spec.PTY{Command: "fake", Graphics: "kitty", Rows: 10, Cols: 30, Timeout: "1s", Session: []spec.PTYAction{{ExpectScreen: es}}}
	res, ef, err := driveSession(t.Context(), p, fakeSession(f, 0))
	if err != nil || ef != nil {
		t.Fatalf("live wait: %v %+v", err, ef)
	}
	checks := assert.Check(&spec.Assert{Screen: &spec.ScreenAssert{Images: si}}, res, assert.Env{})
	if !checks.OK {
		t.Fatalf("final assertion: %+v", checks)
	}
	si.Regions[0].MinCount = 2
	if cr := checkRenderedScreen(es, res.Screen, res.ScreenCells, res.Images); cr.OK {
		t.Fatal("each post incorrectly counted the other post's image")
	}
}

func checkPlaceholderImages(t *testing.T, images []runner.TerminalImage, want [][4]int) {
	t.Helper()
	if len(images) != len(want) {
		t.Fatalf("got %d images, want %d: %+v", len(images), len(want), images)
	}
	for i, im := range images {
		if !im.Placed || [4]int{im.Row, im.Col, im.Rows, im.Cols} != want[i] || im.Width != 1 || im.Height != 1 || len(im.PNG) == 0 {
			t.Fatalf("image %d = %+v, want footprint %v and decoded pixels", i, im, want[i])
		}
	}
}

func TestKittyPlaceholderFrames(t *testing.T) {
	t.Parallel()
	for _, fragmented := range []bool{false, true} {
		t.Run(map[bool]string{false: "one read", true: "byte reads"}[fragmented], func(t *testing.T) {
			t.Parallel()
			var replies bytes.Buffer
			p := &spec.PTY{Graphics: "kitty", Rows: 10, Cols: 20}
			q := newTerminalQueries(p, &replies)
			var transcript []byte
			q.screenAt = func(n int) [][]runner.ScreenCell {
				_, cells := renderScreenCells(transcript[:n], p, nil)
				return cells
			}
			consume := func(s string) {
				transcript = append(transcript, s...)
				if fragmented {
					for _, b := range []byte(s) {
						q.consume([]byte{b})
					}
				} else {
					q.consume([]byte(s))
				}
			}
			consume(apc("a=T,U=1,f=24,s=1,v=1,c=2,r=1,i=42,q=2;AAAA") + "\x1b[3;4H\x1b[38;5;42m\U0010eeee\u0305\u0305\U0010eeee\u0305\u030d\x1b[0m")
			g := q.graphics
			o := &frameObserver{region: spec.ImageRegion{Row: 3, Col: 4, Rows: 1, Cols: 2}, end: time.Now().Add(time.Second), seen: map[[32]byte]bool{}, limit: 10, virtual: map[virtualFrame]bool{}}
			for key := range g.virtualFrames(q.screenAt(len(transcript))) {
				o.virtual[key] = true
			}
			g.observer = o
			consume("\x1b[HUnrelated text")
			if len(o.seen) != 0 || o.spill != "" {
				t.Fatalf("existing image was counted: %+v", o)
			}
			consume(apc("a=T,U=1,f=24,s=1,v=1,c=2,r=1,i=42,q=2;AAAB") + apc("a=T,U=1,f=24,s=1,v=1,c=2,r=1,i=42,q=2;AAAC"))
			if len(o.seen) != 2 || o.spill != "" {
				t.Fatalf("virtual replacements: %+v", o)
			}
			// A later erase must not hide a spill earlier in the same read.
			consume("\x1b[6;4H\x1b[38;5;42m\U0010eeee\u0305\u0305\x1b[0m" + apc("a=T,U=1,f=24,s=1,v=1,c=2,r=1,i=42,q=2;AAAD") + "\x1b[6;1H\x1b[2K")
			if o.spill == "" {
				t.Fatal("virtual placement spill was forgotten")
			}
		})
	}
}
