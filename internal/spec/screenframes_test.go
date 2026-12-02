package spec

import (
	"testing"
	"time"
)

func TestScreenImages_FrameBounds(t *testing.T) {
	t.Parallel()
	i, f := func(n int) *int { return &n }, func(x float64) *float64 { return &x }
	for _, tc := range []struct {
		name        string
		si          ScreenImages
		least, most int
	}{
		{"min_frames", ScreenImages{MinFrames: i(3)}, 3, -1},
		{"min_fps rounds up", ScreenImages{MinFPS: f(2.5)}, 3, -1},
		{"the larger minimum wins", ScreenImages{MinFrames: i(4), MinFPS: f(2)}, 4, -1},
		{"max_frames", ScreenImages{MaxFrames: i(0)}, 0, 0},
		{"max_fps rounds down", ScreenImages{MaxFPS: f(2.5)}, 0, 2},
		{"the smaller maximum wins", ScreenImages{MaxFrames: i(5), MaxFPS: f(3)}, 0, 3},
		{"a range", ScreenImages{MinFrames: i(1), MaxFPS: f(10)}, 1, 10},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			least, most := tc.si.FrameBounds(time.Second)
			if least != tc.least || most != tc.most {
				t.Errorf("FrameBounds = %d, %d; want %d, %d", least, most, tc.least, tc.most)
			}
			if !tc.si.Temporal() {
				t.Error("Temporal() = false for a frame bound")
			}
		})
	}
}
