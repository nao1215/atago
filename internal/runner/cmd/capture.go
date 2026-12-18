package cmd

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/nao1215/atago/internal/diag"
	"github.com/nao1215/atago/internal/runner/procgroup"
)

// captureDrainGrace bounds how long Run waits for a capture pipe to reach EOF
// after the command has exited.
//
// It exists because owning the pipes means owning what os/exec was doing for us:
// Cmd.WaitDelay's force-close applies only to pipes os/exec created itself, so
// with atago's own pipes a lingering grandchild would block the drain forever.
// The value mirrors the WaitDelay ConfigureCancellation sets, so a run step that
// backgrounds a long-running program fails the same way and after the same wait
// as it did before (#343, #344).
const captureDrainGrace = 2 * time.Second

// earlyEOFMargin is how far ahead of the command's exit a stream's EOF must be
// before atago calls it early.
//
// EOF and process exit are observed by two different goroutines — the drain's
// io.Copy returning, and Wait returning — so on a loaded CI runner they can land
// a few milliseconds apart in either order for a perfectly ordinary command. 50ms
// is comfortably above that scheduling jitter and far below the gap the case this
// exists for produces (a daemonizing tool holds its stdout closed for the rest of
// its run). A smaller margin would put a phantom note on ordinary failures, which
// is worse than saying nothing.
const earlyEOFMargin = 50 * time.Millisecond

// captureIdleGrace bounds the longer wait for EOF when the job shows that no
// process of the step is alive any more (Windows only; see awaitDrains).
//
// With nothing left to hold the pipe, it closes as soon as the last process
// exits, so a drain still running at captureDrainGrace is a drain goroutine
// that has not been scheduled yet: on a loaded runner a process exit and the
// read that observes it can land seconds apart. Failing there reported a
// lingering process that did not exist. 10s is far past any scheduling delay
// seen on CI, and still bounded, so a pipe that truly never closes is reported
// rather than waited on forever.
const captureIdleGrace = 10 * time.Second

// drainError is a capture pipe that was still open after the command exited.
type drainError struct {
	msg string
	// held is true when a process the command started may still be holding the
	// pipe, which is what the `service:` advice in captureFailure is about.
	held bool
}

func (e *drainError) Error() string { return diag.CaptureFailed.Annotate(e.msg) }

// errDrainDeadline reports that a capture pipe was still open captureDrainGrace
// after the command exited, where atago cannot look for what holds it (POSIX,
// or no job). The usual cause is something the command started that inherited
// the pipe and outlived it. It stands in for exec.ErrWaitDelay, which os/exec no
// longer produces for these streams now that atago owns them: the condition and
// the advice are identical, so captureFailure treats them alike and the message
// a user sees is unchanged.
var errDrainDeadline error = &drainError{msg: "the capture pipe was still open 2s after the command exited", held: true}

// errDrainNoHolder reports a pipe that stayed open through captureIdleGrace
// while the job held no process of the step. atago verified only those two
// facts, so the message claims nothing about what kept the pipe open.
var errDrainNoHolder error = &drainError{msg: fmt.Sprintf("the capture pipe was still open %s after the command exited, although no process created in the scenario's job since the step began was still running", captureIdleGrace)}

// drainHeld reports a pipe still open captureDrainGrace after the command
// exited, naming the processes created in the job since the step began that
// are still running. Creation time does not prove the step started them.
func drainHeld(procs []procgroup.Proc) error {
	names := make([]string, len(procs))
	for i, p := range procs {
		names[i] = fmt.Sprintf("pid %d", p.PID)
		if p.Image != "" {
			names[i] += " (" + p.Image + ")"
		}
	}
	return &drainError{
		msg:  "the capture pipe was still open 2s after the command exited; still running in the scenario's job, created since the step began: " + strings.Join(names, ", "),
		held: true,
	}
}

// awaitDrains waits for every stream to reach EOF after the command exited at
// exitedAt, and returns nil once they have, or the error describing why one did
// not. since is when the step started: what the job holds from before that
// belongs to earlier steps.
//
// It waits captureDrainGrace first. On Windows the scenario's job then tells
// whether a process of the step is still running: if one is, it is the likely
// holder and is named; if none is, the pipe has nothing left to hold it and the
// drain is only late, so it waits up to captureIdleGrace. Where the job cannot
// be read it fails at captureDrainGrace, as it always has.
func awaitDrains(ctx context.Context, since, exitedAt time.Time, streams ...*capture) error {
	if allDrained(nil, exitedAt.Add(captureDrainGrace), streams) {
		return nil
	}
	procs, known := procgroup.LeftRunning(ctx, since)
	switch {
	case !known:
		return errDrainDeadline
	case len(procs) > 0:
		return drainHeld(procs)
	}
	if allDrained(ctx.Done(), exitedAt.Add(captureIdleGrace), streams) {
		return nil
	}
	if ctx.Err() != nil {
		// Canceled while waiting: the caller reports the cancel, not this.
		return errDrainDeadline
	}
	return errDrainNoHolder
}

// allDrained reports whether every stream finished before deadline. A receive
// on stop ends the wait early with false.
func allDrained(stop <-chan struct{}, deadline time.Time, streams []*capture) bool {
	for _, c := range streams {
		if !c.waitUntil(stop, deadline) {
			return false
		}
	}
	return true
}

// drainStartHook, when set, runs at the start of every drain goroutine. Tests
// use it to hold a drain back the way a loaded scheduler can; it is nil in
// production.
var drainStartHook func()

// capture owns one of the command's output streams end to end: the pipe handed
// to the child, the goroutine draining it, and the bytes it collected.
//
// Owning the pipe (rather than assigning a strings.Builder and letting os/exec
// create the pipe and copier internally) is what makes EOF observable at all.
// os/exec would only ever hand back the final byte count, so a child that wrote
// to a handle that was not our pipe and a child that printed nothing produced the
// identical observation: EOF, zero bytes, nil error (#344).
type capture struct {
	r, w *os.File
	buf  strings.Builder
	done chan struct{}

	// endedAt is when the drain loop finished, eof reports whether it finished at
	// a real end-of-file, and err holds a read failure. They are written by the
	// drain goroutine and are safe to read only after done is closed.
	endedAt time.Time
	eof     bool
	err     error
}

// newCapture allocates the pipe for one stream.
func newCapture() (*capture, error) {
	r, w, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	return &capture{r: r, w: w, done: make(chan struct{})}, nil
}

// writer is the end handed to the child as its stdout or stderr.
func (c *capture) writer() *os.File { return c.w }

// releaseWriter closes the parent's copy of the write end. It MUST be called
// right after Start: until it is, atago itself holds the write end open and the
// read side would never see EOF at all.
func (c *capture) releaseWriter() {
	if c.w != nil {
		_ = c.w.Close()
		c.w = nil
	}
}

// drain reads the stream to EOF in the background.
func (c *capture) drain() {
	go func() {
		defer close(c.done)
		if drainStartHook != nil {
			drainStartHook()
		}
		err := c.readAll()
		c.endedAt = time.Now()
		// io.Copy reports EOF as a nil error. Anything else means the loop ended
		// for a reason other than the stream ending — including forceClose below,
		// which is how Run stops a drain that would otherwise never finish.
		c.eof = err == nil
		c.err = err
	}()
}

// copyBufPool holds the read buffers of the drains. io.Copy into a
// strings.Builder goes through os.File.WriteTo, which allocates a fresh 32KB
// buffer for every stream, two per step; on a suite of a thousand steps that
// was a quarter of everything atago allocated.
var copyBufPool = sync.Pool{New: func() any { b := make([]byte, 32*1024); return &b }}

// readAll copies the stream into c.buf until EOF, which it reports as a nil
// error the way io.Copy does.
func (c *capture) readAll() error {
	bp, _ := copyBufPool.Get().(*[]byte)
	defer copyBufPool.Put(bp)
	buf := *bp
	for {
		n, err := c.r.Read(buf)
		if n > 0 {
			c.buf.Write(buf[:n])
		}
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
	}
}

// waitUntil reports whether the drain finished before deadline. A receive on
// stop (nil never fires) ends the wait early.
func (c *capture) waitUntil(stop <-chan struct{}, deadline time.Time) bool {
	t := time.NewTimer(time.Until(deadline))
	defer t.Stop()
	select {
	case <-c.done:
		return true
	case <-t.C:
	case <-stop:
	}
	// A drain that finished as the wait ended still counts.
	select {
	case <-c.done:
		return true
	default:
		return false
	}
}

// forceClose ends a drain that will not finish on its own, by closing the read
// end under it. The blocked read returns immediately, so the goroutine exits and
// its buffer becomes safe to read — which is why Run always joins after this
// rather than reading the buffer out from under a live goroutine.
func (c *capture) forceClose() { _ = c.r.Close() }

// join blocks until the drain goroutine has returned.
func (c *capture) join() { <-c.done }

// close releases both ends. Safe to call more than once and after forceClose.
func (c *capture) close() {
	c.releaseWriter()
	_ = c.r.Close()
}

// String returns the captured bytes. Only valid once the drain has been joined.
func (c *capture) String() string { return c.buf.String() }

// earlyBy reports how far ahead of exitedAt this stream reached EOF, and whether
// that gap is large enough to be meaningful. A drain that did not end at a real
// EOF (a forced close, a read error) reports nothing: the stream did not end, it
// was cut off, and that is a different fact already reported as a capture
// failure.
func (c *capture) earlyBy(exitedAt time.Time) (time.Duration, bool) {
	if !c.eof || c.endedAt.IsZero() {
		return 0, false
	}
	d := exitedAt.Sub(c.endedAt)
	if d < earlyEOFMargin {
		return 0, false
	}
	return d, true
}

// earlyEOF builds the Result's per-stream observation: which streams ended
// meaningfully before the command did. It returns nil when neither did, so an
// ordinary command carries no map at all and a failing assertion on it grows no
// note.
func earlyEOF(stdout, stderr *capture, exitedAt time.Time) map[string]time.Duration {
	var out map[string]time.Duration
	for name, c := range map[string]*capture{"stdout": stdout, "stderr": stderr} {
		if d, ok := c.earlyBy(exitedAt); ok {
			if out == nil {
				out = make(map[string]time.Duration, 2)
			}
			out[name] = d
		}
	}
	return out
}
