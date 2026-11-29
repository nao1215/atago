package ptyrun

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"image"
	_ "image/gif"  // Decode iTerm2 inline GIF images.
	_ "image/jpeg" // Decode iTerm2 inline JPEG images.
	"image/png"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/charmbracelet/x/ansi/sixel"
	"github.com/nao1215/atago/internal/assert"
	"github.com/nao1215/atago/internal/runner"
	"github.com/nao1215/atago/internal/spec"
)

func (g *kittyGraphics) dispatch() {
	switch g.protocol {
	case 'P':
		g.sixelCommand(g.buf)
	case ']':
		g.itermCommand(g.buf)
	default:
		g.command(g.buf)
	}
}

func (g *kittyGraphics) setPlacement(im *runner.TerminalImage, keys map[string]string) {
	im.Row, im.Col = g.row, g.col
	if n, err := strconv.Atoi(keys["atago_row"]); err == nil {
		im.Row = n
	}
	if n, err := strconv.Atoi(keys["atago_col"]); err == nil {
		im.Col = n
	}
	im.Row, im.Col = max(1, im.Row), max(1, im.Col)
	im.Cols, _ = strconv.Atoi(keys["c"])
	im.Rows, _ = strconv.Atoi(keys["r"])
	if im.Cols <= 0 {
		im.Cols = (im.Width + graphicsCellWidth - 1) / graphicsCellWidth
	}
	if im.Rows <= 0 {
		im.Rows = (im.Height + graphicsCellHeight - 1) / graphicsCellHeight
	}
	im.Placed = keys["U"] != "1" && keys["X"] == "" && keys["Y"] == "" && keys["x"] == "" && keys["y"] == ""
}

func (g *kittyGraphics) addInline(img image.Image, keys map[string]string) {
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		return
	}
	im := runner.TerminalImage{Width: img.Bounds().Dx(), Height: img.Bounds().Dy(), PNG: b.Bytes()}
	g.setPlacement(&im, keys)
	g.mu.Lock()
	defer g.mu.Unlock()
	g.observeFrame(im)
	g.recorded.inline(im)
	// Inline redraws at the same origin replace the previous picture there.
	for i := range g.images {
		if g.images[i].id == "" && g.images[i].img.Row == im.Row && g.images[i].img.Col == im.Col {
			g.images[i] = kittyImage{img: im, hasPlacement: true}
			return
		}
	}
	if len(g.images) < maxGraphicsImages {
		g.images = append(g.images, kittyImage{img: im, hasPlacement: true})
	}
}

func (g *kittyGraphics) itermCommand(body []byte) {
	const prefix = "1337;File="
	if !bytes.HasPrefix(body, []byte(prefix)) {
		return
	}
	control, payload, ok := bytes.Cut(body[len(prefix):], []byte{':'})
	if !ok {
		return
	}
	keys := parseKittyKeys(strings.ReplaceAll(string(control), ";", ","))
	if keys["inline"] != "1" {
		return
	}
	data, err := decodeBase64Lenient(payload)
	if err != nil {
		return
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > maxGraphicsPayload/4/cfg.Height {
		return
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return
	}
	placement, ok := itermPlacement(keys, cfg.Width, cfg.Height)
	if !ok {
		return
	}
	g.addInline(img, placement)
}

func (g *kittyGraphics) sixelCommand(body []byte) {
	at := bytes.IndexByte(body, 'q')
	if at < 0 {
		return
	}
	for _, b := range body[:at] {
		if (b < '0' || b > '9') && b != ';' {
			return
		}
	}
	data := body[at+1:]
	// Bound both dimensions and repeat counts before the decoder allocates pixels.
	if !boundedSixel(data) {
		return
	}
	decoder := sixel.Decoder{}
	img, err := decoder.Decode(bytes.NewReader(data))
	if err != nil {
		return
	}
	g.addInline(img, nil)
}

func boundedSixel(data []byte) bool {
	x, y := 0, 6
	for i := 0; i < len(data); i++ {
		switch b := data[i]; {
		case b == '-':
			y += 6
			x = 0
		case b == '$':
			x = 0
		case b == '!':
			j := i + 1
			for j < len(data) && data[j] >= '0' && data[j] <= '9' {
				j++
			}
			n, err := strconv.Atoi(string(data[i+1 : j]))
			if err != nil || n > 4096 {
				return false
			}
			x += n
			i = j
		case b == '"':
			j := i + 1
			for j < len(data) && ((data[j] >= '0' && data[j] <= '9') || data[j] == ';') {
				j++
			}
			parts := strings.Split(string(data[i+1:j]), ";")
			for _, p := range parts {
				n, err := strconv.Atoi(p)
				if err != nil || n > 4096 {
					return false
				}
			}
			i = j - 1
		case b >= '?' && b <= '~':
			x++
		}
		if x > 4096 || y > 4096 {
			return false
		}
	}
	return true
}

type frameObserver struct {
	selective bool
	region    spec.ImageRegion
	end       time.Time
	seen      map[[32]byte]bool
	limit     int
	spill     string
	virtual   map[virtualFrame]bool
}

type virtualFrame struct {
	pixels               [32]byte
	row, col, rows, cols int
}

// virtualFrames returns visible virtual copies. The caller holds g.mu.
func (g *kittyGraphics) virtualFrames(cells [][]runner.ScreenCell) map[virtualFrame]runner.TerminalImage {
	frames := make(map[virtualFrame]runner.TerminalImage)
	footprints := g.resolvePlaceholders(cells)
	for _, im := range g.images {
		if !im.virtual || im.hidden {
			continue
		}
		for _, visible := range im.placeholderImages(footprints) {
			key := virtualFrame{sha256.Sum256(visible.PNG), visible.Row, visible.Col, visible.Rows, visible.Cols}
			frames[key] = visible
		}
	}
	return frames
}

// observeVirtualFrames tracks new pixel contents or newly drawn copies, not
// invisible U=1 prototypes or unrelated output beside an unchanged image.
// It is called at transfer and text boundaries with g.mu held.
func (g *kittyGraphics) observeVirtualFrames() {
	o := g.observer
	if o == nil || g.screen == nil || time.Now().After(o.end) {
		return
	}
	if !slices.ContainsFunc(g.images, func(im kittyImage) bool { return im.virtual && !im.hidden }) {
		o.virtual = nil
		return
	}
	frames := g.virtualFrames(g.screen())
	current := make(map[virtualFrame]bool, len(frames))
	for key, im := range frames {
		current[key] = true
		if !o.virtual[key] {
			g.observeFrame(im)
		}
	}
	o.virtual = current
}

func (g *kittyGraphics) observeFrame(im runner.TerminalImage) {
	o := g.observer
	if o == nil || time.Now().After(o.end) {
		return
	}
	if !im.Placed {
		o.spill = "frame has no supported placement"
		return
	}
	if o.selective && !assert.ImageOverlaps(o.region, im) {
		return
	}
	if !assert.ImageInside(o.region, im) {
		o.spill = fmt.Sprintf("frame at row %d col %d rows %d cols %d spills outside the region", im.Row, im.Col, im.Rows, im.Cols)
		return
	}
	if len(o.seen) < o.limit {
		o.seen[sha256.Sum256(im.PNG)] = true
	}
}

func itermPlacement(keys map[string]string, width, height int) (map[string]string, bool) {
	w, ok := itermDimension(keys["width"], graphicsCellWidth)
	if !ok {
		return nil, false
	}
	h, ok := itermDimension(keys["height"], graphicsCellHeight)
	if !ok {
		return nil, false
	}
	if keys["preserveAspectRatio"] != "0" {
		scale := 1.0
		switch {
		case w > 0 && h > 0:
			scale = min(float64(w)/float64(width), float64(h)/float64(height))
		case w > 0:
			scale = float64(w) / float64(width)
		case h > 0:
			scale = float64(h) / float64(height)
		}
		w, h = int(math.Ceil(float64(width)*scale)), int(math.Ceil(float64(height)*scale))
	}
	if w == 0 {
		w = width
	}
	if h == 0 {
		h = height
	}
	return map[string]string{"c": strconv.Itoa((w + graphicsCellWidth - 1) / graphicsCellWidth), "r": strconv.Itoa((h + graphicsCellHeight - 1) / graphicsCellHeight)}, true
}

func itermDimension(value string, cell int) (int, bool) {
	if value == "" || value == "auto" {
		return 0, true
	}
	n, err := strconv.Atoi(strings.TrimSuffix(value, "px"))
	if err != nil || n < 1 || n > 1000000 {
		return 0, false
	}
	if !strings.HasSuffix(value, "px") {
		n *= cell
	}
	return n, true
}
