package ptyrun

import (
	"slices"
	"strconv"
	"strings"

	"github.com/nao1215/atago/internal/runner"
)

// imageRecords preserves the v0.28 image lifecycle independently of screen
// placements: one record per transmitted ID, replaced by retransmission and
// removed only by supported explicit deletes. PNG storage is shared with the
// placement tracker. All access is protected by kittyGraphics.mu.
type imageRecords struct{ images []kittyImage }

func (g *imageRecords) record(im kittyImage) {
	if i := g.indexByID(im.id); i >= 0 {
		g.images[i] = im
	} else if len(g.images) < maxGraphicsImages {
		g.images = append(g.images, im)
	}
}

// indexByID returns the index of the image with the given id, or -1. The
// caller holds kittyGraphics.mu.
func (g *imageRecords) indexByID(id string) int {
	if id == "" {
		return -1
	}
	return slices.IndexFunc(g.images, func(im kittyImage) bool { return im.id == id })
}

// indexByNumber returns the index of the newest image with the given number,
// or -1. Numbers, unlike ids, may repeat, and kitty resolves one to the newest
// image that carries it. The caller holds kittyGraphics.mu.
func (g *imageRecords) indexByNumber(number string) int {
	if number == "" {
		return -1
	}
	for i := len(g.images) - 1; i >= 0; i-- {
		if g.images[i].number == number {
			return i
		}
	}
	return -1
}

// delete handles a=d: the images the target names leave the screen.
func (g *imageRecords) delete(keys map[string]string) {
	target := keys["d"]
	if target == "" {
		target = "a"
	}
	free := target != strings.ToLower(target)
	if strings.ToLower(target) == "n" {
		// A number names one image, the newest with it.
		i := g.indexByNumber(namedID(keys, "I"))
		switch {
		case i < 0:
		case free:
			g.images = slices.Delete(g.images, i, i+1)
		default:
			g.images[i].hidden = true
		}
		return
	}
	match := recordDeleteMatcher(strings.ToLower(target), keys)
	if match == nil {
		return
	}
	if free {
		g.images = slices.DeleteFunc(g.images, match)
		return
	}
	for i := range g.images {
		if match(g.images[i]) {
			g.images[i].hidden = true
		}
	}
}

// recordDeleteMatcher returns which images a lower-cased delete target names, or nil
// for a target a transcript cannot follow. The number target (n) names a
// single image and is resolved by delete itself.
func recordDeleteMatcher(target string, keys map[string]string) func(kittyImage) bool {
	switch target {
	case "a":
		return func(kittyImage) bool { return true }
	case "i":
		id := namedID(keys, "i")
		return func(im kittyImage) bool { return id != "" && im.id == id }
	case "r":
		lo, loErr := strconv.Atoi(keys["x"])
		hi, hiErr := strconv.Atoi(keys["y"])
		if loErr != nil || hiErr != nil {
			return nil
		}
		return func(im kittyImage) bool {
			id, err := strconv.Atoi(im.id)
			return err == nil && id >= lo && id <= hi
		}
	}
	return nil
}

// place handles a=p: an image hidden by a lower-case delete is shown again.
// It sends no reply, as before placements were followed: an image atago could
// not record (a file medium, say) is one a real terminal would place, so an
// ENOENT here would change what the program under test sees.
func (g *imageRecords) place(keys map[string]string, graphics *kittyGraphics) {
	i := g.indexByID(namedID(keys, "i"))
	if i < 0 {
		i = g.indexByNumber(namedID(keys, "I"))
	}
	if i >= 0 {
		g.images[i].hidden = false
		graphics.setPlacement(&g.images[i].img, keys)
	}
}

// inline retains the existing sixel/iTerm2 replacement-by-origin semantics.
func (g *imageRecords) inline(im runner.TerminalImage) {
	for i := range g.images {
		if g.images[i].id == "" && g.images[i].img.Row == im.Row && g.images[i].img.Col == im.Col {
			g.images[i] = kittyImage{img: im}
			return
		}
	}
	g.record(kittyImage{img: im})
}
