//go:build !windows

package ptyrun

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/nao1215/atago/internal/assert"
	"github.com/nao1215/atago/internal/spec"
)

// These are the small protocol equivalents of social-terminal-clients' cached
// browser previews, shared emoji/thumbnail copies, and alternating video IDs.
// Counts and pixels are pinned to v0.28.0, including after leaving the alt screen.
func TestImageRecordCompatibility(t *testing.T) {
	t.Parallel()
	direct := apc("a=T,f=24,s=1,v=1,i=42,q=2;AAAB")
	virtual := apc("a=T,U=1,f=24,s=1,v=1,c=1,r=1,i=42,q=2;AAAB")
	second := apc("a=T,U=1,f=24,s=1,v=1,c=1,r=1,i=43,q=2;AAAB")
	copy42 := "\x1b[38;5;42m\U0010eeee\u0305\u0305\x1b[0m"
	for _, tc := range []struct {
		name, draw string
		count      int
	}{
		{"direct after exit", direct, 1},
		{"placeholder after exit", virtual + copy42, 1},
		{"cached browser previews", virtual + copy42 + second + "\x1b[2J", 2},
		{"shared thumbnail and emoji", virtual + copy42 + "\x1b[3;1H" + copy42, 1},
		{"independent virtual placements", virtual + apc("a=p,U=1,i=42,p=2,c=1,r=1") + copy42, 1},
		{"alternating video ids", virtual + second + apc("a=T,U=1,f=24,s=1,v=1,c=1,r=1,i=42,q=2;AAAB"), 2},
		{"explicit delete", virtual + second + apc("a=d,d=i,i=43"), 1},
		{"delete all includes prototypes", virtual + apc("a=d,d=a"), 0},
		{"delete placement retains legacy image semantics", virtual + apc("a=d,d=i,i=42,p=999"), 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			baseline := pngOf(t, []byte{0, 0, 1, 255}, 1, 1)
			if err := os.WriteFile(filepath.Join(dir, "baseline.png"), baseline, 0o600); err != nil {
				t.Fatal(err)
			}
			script := fmt.Sprintf("printf '%%s' '\033[?1049h%sREADY'\nread -r answer\nprintf '\\033[?1049l'\n", tc.draw)
			if err := os.WriteFile(filepath.Join(dir, "draw.sh"), []byte(script), 0o600); err != nil {
				t.Fatal(err)
			}
			si := &spec.ScreenImages{Count: &tc.count}
			if tc.count > 0 {
				si.Contains = []spec.ScreenImage{{SimilarTo: filepath.Join(dir, "baseline.png")}}
			}
			// Live count must have the same meaning as the final count.
			live := &spec.ScreenImages{Count: &tc.count}
			done := "done\n"
			p := &spec.PTY{Command: "sh draw.sh", Graphics: "kitty", Rows: 10, Cols: 30, Timeout: "3s", Session: []spec.PTYAction{
				{Expect: "READY"}, {ExpectScreen: &spec.PTYExpectScreen{ScreenAssert: spec.ScreenAssert{Images: live}}}, {Send: &spec.PTYSend{Text: &done}},
			}}
			res, ef, err := Run(t.Context(), p, dir, os.Environ())
			if err != nil || ef != nil {
				t.Fatalf("live: %v %+v", err, ef)
			}
			if res.ExitCode != 0 {
				t.Fatalf("exit = %d", res.ExitCode)
			}
			if cr := assert.Check(&spec.Assert{Screen: &spec.ScreenAssert{Images: si}}, res, assert.Env{}); !cr.OK {
				t.Fatalf("final: %+v", cr)
			}
		})
	}
}

func TestLiveImageBaselines(t *testing.T) {
	t.Parallel()
	blue := pngOf(t, []byte{0, 0, 255, 255}, 1, 1)
	red := pngOf(t, []byte{255, 0, 0, 255}, 1, 1)
	for _, tc := range []struct {
		name                 string
		committed, generated []byte
		wantMatch            bool
	}{
		{"spec directory wins", blue, red, true},
		{"workdir fallback", nil, blue, true},
		{"pixel mismatch", red, blue, false},
		{"missing baseline", nil, nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			specDir, workdir := t.TempDir(), t.TempDir()
			for dir, data := range map[string][]byte{specDir: tc.committed, workdir: tc.generated} {
				if data != nil {
					if err := os.WriteFile(filepath.Join(dir, "baseline.png"), data, 0o600); err != nil {
						t.Fatal(err)
					}
				}
			}
			script := "stty -echo\nprintf '\\033_Ga=T,f=24,s=1,v=1,q=2;AAD/\\033\\\\READY'\nread -r answer\n"
			if err := os.WriteFile(filepath.Join(workdir, "draw.sh"), []byte(script), 0o600); err != nil {
				t.Fatal(err)
			}
			// A match ends the wait early, so only the cases without one spend it all.
			wait := "100ms"
			if tc.wantMatch {
				wait = "5s"
			}
			done := "done\n"
			p := &spec.PTY{Command: "sh draw.sh", Graphics: "kitty", Timeout: "10s", Session: []spec.PTYAction{
				{Expect: "READY"},
				{ExpectScreen: &spec.PTYExpectScreen{Timeout: wait, ScreenAssert: spec.ScreenAssert{Images: &spec.ScreenImages{Contains: []spec.ScreenImage{{SimilarTo: "baseline.png"}}}}}},
				{Send: &spec.PTYSend{Text: &done}},
			}}
			_, ef, err := Run(t.Context(), p, workdir, os.Environ(), WithSpecDir(specDir))
			if err != nil {
				t.Fatal(err)
			}
			if (ef == nil) != tc.wantMatch {
				t.Fatalf("match = %v, want %v (%+v)", ef == nil, tc.wantMatch, ef)
			}
		})
	}
}
