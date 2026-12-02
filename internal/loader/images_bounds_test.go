package loader

import (
	"strings"
	"testing"
)

// The images checks take a maximum beside each minimum that has a meaningful
// one: the image count, the pictures in each region, and the frames and frame
// rate over a window.
func TestScreenImages_MaximumBounds(t *testing.T) {
	t.Parallel()
	const win = `within: {row: 1, col: 1, rows: 2, cols: 2}, window: 1s`
	screen := func(images string) string {
		return specSteps("pty: {command: cat, graphics: kitty, session: [{expect_screen: {images: " + images + "}}]}")
	}
	accepted := []string{
		`{max_count: 2}`,
		`{max_count: 0}`,
		`{min_count: 1, max_count: 1}`,
		`{regions: [{after: a, before: b, min_count: 1, max_count: 1}]}`,
		`{` + win + `, max_frames: 0}`,
		`{` + win + `, min_frames: 2, max_frames: 5}`,
		`{` + win + `, max_fps: 30}`,
		`{` + win + `, min_fps: 1, max_fps: 30}`,
	}
	for _, images := range accepted {
		t.Run("accepts "+images, func(t *testing.T) {
			t.Parallel()
			if _, err := LoadBytes("t.atago.yaml", []byte(screen(images))); err != nil {
				t.Errorf("load: %v", err)
			}
		})
	}
	refused := []struct{ images, want string }{
		{`{max_count: -1}`, "max_count must be >= 0"},
		{`{count: 1, max_count: 2}`, "set count or max_count, not both"},
		{`{min_count: 3, max_count: 2}`, "min_count 3 exceeds max_count 2"},
		{`{regions: [{after: a, before: b, min_count: 2, max_count: 1}]}`, "min_count 2 exceeds max_count 1"},
		{`{max_frames: 2}`, "window is required"},
		{`{` + win + `, max_frames: -1}`, "max_frames must be between 0"},
		{`{` + win + `, max_fps: -1}`, "max_fps must be >= 0"},
		{`{` + win + `, min_frames: 5, max_frames: 2}`, "min_frames 5 exceeds max_frames 2"},
		{`{` + win + `, min_fps: 9, max_fps: 2}`, "min_fps 9 exceeds max_fps 2"},
		{`{` + win + `, min_fps: 5, max_frames: 2}`, "at least 5 and at most 2 distinct frames"},
	}
	for _, tt := range refused {
		t.Run("refuses "+tt.images, func(t *testing.T) {
			t.Parallel()
			_, err := LoadBytes("t.atago.yaml", []byte(screen(tt.images)))
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("err = %v, want %q", err, tt.want)
			}
		})
	}
}
