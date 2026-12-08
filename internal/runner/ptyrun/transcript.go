package ptyrun

import (
	"bytes"
	"context"
	"errors"
	"io"
	"sync"
	"syscall"
	"time"

	"github.com/nao1215/atago/internal/runner"
	"github.com/nao1215/atago/internal/spec"
)

// transcriptDrain owns the live terminal reader and the accumulated transcript.
// Starting it before the child starts closes the fast-exit window where a real
// command can print and exit before atago posts its first Read on the master.
type transcriptDrain struct {
	p  *spec.PTY
	rw io.ReadWriter

	writeMu sync.Mutex

	mu         sync.Mutex
	transcript []byte
	// grew is closed, and replaced, whenever the transcript grows, so a wait
	// for output wakes when the output arrives instead of at its next poll.
	grew chan struct{}
	// settled is how much of the transcript the terminal has finished
	// acting on: answered its probes and applied its graphics commands. It
	// trails the transcript by the chunk being processed, and a check of the
	// screen's images keys on it, since the images reflect only what has
	// settled.
	settled     int
	readErr     error
	readDone    chan struct{}
	screenLen   int
	screenCache []byte
	cellsCache  [][]runner.ScreenCell
	// modes records the DEC private modes the program has requested, read off
	// its own output (#378). A terminal feature the program never asked for is
	// one whose input atago must not fabricate.
	modes map[int]bool
	// resizes records where in the transcript each mid-session size change took
	// effect (#379), so the replay that renders the screen applies the same
	// sizes at the same points the live terminal did.
	resizes []screenResize
	// graphics records the images a `graphics: kitty` session draws; nil
	// otherwise.
	graphics *kittyGraphics
	// encodeInput, when set, rewrites what a send types before it is written
	// (#678): the Windows console host that forwards graphics parses raw input
	// as a terminal's, holding a lone ESC and dropping characters outside the
	// BMP, so there a send goes out as key presses.
	encodeInput func([]byte) []byte
}

func startTranscriptDrain(rw io.ReadWriter, p *spec.PTY) *transcriptDrain {
	t := &transcriptDrain{
		p:         p,
		rw:        rw,
		readDone:  make(chan struct{}),
		grew:      make(chan struct{}),
		screenLen: -1,
		modes:     map[int]bool{},
	}
	queries := newTerminalQueries(p, writerFunc(t.write))
	if e, ok := rw.(replyEncoder); ok {
		queries.encodeGraphicsReply = e.EncodeReply
	}
	if e, ok := rw.(inputEncoder); ok {
		t.encodeInput = e.EncodeInput
	}
	t.graphics = queries.graphics
	var modeScan decsetScanner
	// reading is closed by the reader goroutine when it has nothing left to do
	// but read, and startTranscriptDrain waits for it. What that buys is modest
	// and worth stating exactly: the goroutine has been scheduled and has run
	// its setup, so the only thing left between it and the terminal is the read
	// call itself. It is NOT a proof that the read is posted — the goroutine can
	// still be preempted between this close and entering the syscall, and no
	// handshake in user space can close that gap.
	//
	// It replaces a runtime.Gosched, which promised the same thing and delivered
	// less: yielding does not guarantee the new goroutine ran at all. Nothing
	// depends on the stronger reading; the fast-exit transcript loss that made
	// this look load-bearing was a mispaired terminal (#385), fixed elsewhere.
	reading := make(chan struct{})
	go func() {
		defer close(t.readDone)
		buf := make([]byte, 4096)
		// applied counts the size changes already handed to the query emulator.
		// The emulator is resized HERE rather than in markResize so that a chunk
		// is always fed to the emulator at the size that chunk was produced
		// under: a resize recorded while this chunk was in flight belongs after
		// it, and one recorded before it is applied below, before consume (#379).
		applied := 0
		close(reading)
		for {
			n, rerr := t.rw.Read(buf)
			if n > 0 {
				// Scan before taking the lock: the scanner is owned by this
				// goroutine, so only the resulting transitions need guarding.
				transitions := modeScan.consume(buf[:n])
				t.mu.Lock()
				// Read the pending resizes BEFORE appending: each was recorded
				// at a transcript offset at or before this chunk's start, so it
				// takes effect ahead of these bytes.
				pending := append([]screenResize(nil), t.resizes[applied:]...)
				t.transcript = append(t.transcript, buf[:n]...)
				for _, m := range transitions {
					t.modes[m.Param] = m.Enabled
				}
				close(t.grew)
				t.grew = make(chan struct{})
				t.mu.Unlock()
				for _, r := range pending {
					queries.resize(r.rows, r.cols)
				}
				applied += len(pending)
				queries.consume(buf[:n])
				t.mu.Lock()
				t.settled += n
				t.mu.Unlock()
			}
			if rerr == nil {
				continue
			}
			// An interrupted read is not an end: resume it, or a signal arriving
			// mid-read truncates the transcript.
			if errors.Is(rerr, syscall.EINTR) {
				continue
			}
			if !isSessionEnd(rerr) {
				t.mu.Lock()
				t.readErr = rerr
				t.mu.Unlock()
			}
			return
		}
	}()
	<-reading
	return t
}

func (t *transcriptDrain) write(b []byte) (int, error) {
	t.writeMu.Lock()
	defer t.writeMu.Unlock()
	return t.rw.Write(b)
}

// inputEncoder is implemented by a terminal whose host needs typed input
// rewritten to reach the program the way a terminal's keys do (the Windows
// pseudo console).
type inputEncoder interface {
	EncodeInput(p []byte) []byte
}

// typeInput writes a send's bytes the way the terminal's host needs them.
// times > 1 repeats one key: each repeat is encoded on its own, so pressing Esc
// three times is three Esc presses rather than one sequence of three ESC bytes,
// and all of them still go out in one write, as a held key does.
//
// The write gives up when ctx ends and returns ctx's error. A program that
// stopped reading its input lets the terminal's input buffer fill, and a write
// to the master then blocks until something reads or the terminal is closed;
// the wait for writeMu blocks the same way behind a query answer stuck on that
// buffer.
//
// Where the terminal supports write deadlines (a master the runtime poller
// owns, as on Linux), the write stays on the caller's goroutine and an ended
// ctx moves the deadline into the past, which wakes it and a query answer
// blocked the same way. Staying on this goroutine matters: consecutive sends
// go out back to back, as they always have, instead of yielding to the reader,
// whose answers to the program's terminal queries would otherwise slip in
// between a typed line and its Enter. A line editor that reads an answer and
// the Enter in one chunk can drop the Enter. Elsewhere the write runs on its
// own goroutine; the caller ends the session when ctx ends, and closing the
// terminal releases that goroutine.
func (t *transcriptDrain) typeInput(ctx context.Context, b []byte, times int) error {
	if t.encodeInput != nil {
		b = t.encodeInput(b)
	}
	if times > 1 {
		b = bytes.Repeat(b, times)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if dl, ok := t.rw.(writeDeadliner); ok && dl.SetWriteDeadline(time.Time{}) == nil {
		stop := context.AfterFunc(ctx, func() { _ = dl.SetWriteDeadline(time.Unix(1, 0)) })
		_, err := t.write(b)
		stop()
		if cerr := ctx.Err(); cerr != nil {
			return cerr
		}
		return err
	}
	done := make(chan error, 1)
	go func() {
		_, err := t.write(b)
		done <- err
	}()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

// writeDeadliner is a terminal whose writes can be given a deadline. An
// *os.File reports os.ErrNoDeadline from SetWriteDeadline when the runtime
// poller does not own it, which typeInput reads as "no".
type writeDeadliner interface {
	SetWriteDeadline(t time.Time) error
}

// growth returns a channel that is closed when the transcript next grows. Take
// it before reading the transcript, so output that lands in between still
// wakes the wait.
func (t *transcriptDrain) growth() <-chan struct{} {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.grew
}

func (t *transcriptDrain) snapshot() []byte {
	t.mu.Lock()
	defer t.mu.Unlock()
	return append([]byte(nil), t.transcript...)
}

// settledLen returns how much of the transcript the terminal has acted on; see
// settled.
func (t *transcriptDrain) settledLen() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.settled
}

func (t *transcriptDrain) curLen() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return len(t.transcript)
}

// currentScreen renders the live screen, returning both the plain text and the
// cells behind it (#382) so a mid-session wait can ask about styling too.
func (t *transcriptDrain) currentScreen() ([]byte, [][]runner.ScreenCell) {
	t.mu.Lock()
	n := len(t.transcript)
	if n == t.screenLen {
		screen := append([]byte(nil), t.screenCache...)
		cells := t.cellsCache
		t.mu.Unlock()
		return screen, cells
	}
	snap := append([]byte(nil), t.transcript...)
	sizes := append([]screenResize(nil), t.resizes...)
	t.mu.Unlock()

	text, cells := renderScreenCells(snap, t.p, sizes)
	rendered := []byte(text)

	t.mu.Lock()
	// Re-check the resize count as well as the length: markResize invalidates
	// the cache by clearing screenLen, and a resize with no new bytes after it
	// would otherwise let this stale render be cached back in.
	if len(t.transcript) == n && len(t.resizes) == len(sizes) {
		t.screenCache = append(t.screenCache[:0], rendered...)
		t.cellsCache = cells
		t.screenLen = n
	}
	t.mu.Unlock()
	return rendered, cells
}

// snapshotResizes copies the recorded size changes for a final render.
func (t *transcriptDrain) snapshotResizes() []screenResize {
	t.mu.Lock()
	defer t.mu.Unlock()
	return append([]screenResize(nil), t.resizes...)
}

// markResize records that the terminal is about to become rows×cols, anchored
// at the transcript length right now (#379). Taking the length under the same
// lock the reader appends under is what makes the anchor meaningful: everything
// already read is attributed to the old size, and everything read afterwards to
// the new one. Output the program had already emitted but that has not been
// read yet lands after the anchor — which is exactly what a real terminal does
// with bytes still in flight when the window changes, and why the documented
// authoring rule is to settle the screen before resizing.
func (t *transcriptDrain) markResize(rows, cols int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.resizes = append(t.resizes, screenResize{offset: len(t.transcript), rows: rows, cols: cols})
	// The cached screen was rendered under the old sizes.
	t.screenLen = -1
	// The live query emulator is NOT resized here. Resizing it from this
	// goroutine could land between the reader appending a chunk and feeding that
	// same chunk to the emulator, so bytes produced at the old size would be
	// replayed at the new one — and a cursor-position request inside them would
	// be answered with coordinates from a screen the program has not seen yet.
	// The reader applies the change instead, in order with the chunks.
}

// modeEnabled reports whether the program currently has a DEC private mode on,
// as of every byte read so far (#378).
func (t *transcriptDrain) modeEnabled(param int) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.modes[param]
}

func (t *transcriptDrain) readError() error {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.readErr
}

// closeGrace bounds the join after the terminal is closed. Closing it is what
// ends the pending read, so this is a backstop rather than the normal path: a
// reader that stays blocked anyway must not wedge the whole run — a pty drain
// blocked past a close is how two packages once died on the 5m test timeout.
const closeGrace = 10 * time.Second

func (t *transcriptDrain) waitDrain(closeTerm func(), grace time.Duration) {
	if grace > 0 {
		select {
		case <-t.readDone:
		case <-time.After(grace):
		}
	}
	closeTerm()
	select {
	case <-t.readDone:
	case <-time.After(closeGrace):
	}
}
