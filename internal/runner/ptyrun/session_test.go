package ptyrun

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/nao1215/atago/internal/diag"
	"github.com/nao1215/atago/internal/spec"
)

// readStep is one scripted outcome of a Read: some bytes, or an error, in the
// order the drain loop will see them.
type readStep struct {
	data []byte
	err  error
}

func bytesStep(s string) readStep { return readStep{data: []byte(s)} }
func errStep(err error) readStep  { return readStep{err: err} }

// fakePTY is a scripted terminal master: each Read returns the next step, and
// once the script is exhausted it returns end forever (or blocks until
// closeTerm when end is nil). It lets driveSession's drain loop be driven
// deterministically — including down error paths a real pty cannot be made to
// take on demand.
type fakePTY struct {
	mu     sync.Mutex
	script []readStep
	// end terminates the read loop once the script runs out. Nil means the
	// terminal simply has nothing more to say until it is closed.
	end error
	// closed reports that closeTerm was called; a Read after that fails the way
	// a read on a closed handle does.
	closed bool
	writes []byte
}

func (f *fakePTY) Read(p []byte) (int, error) {
	for {
		f.mu.Lock()
		if f.closed {
			f.mu.Unlock()
			return 0, io.ErrClosedPipe
		}
		if len(f.script) > 0 {
			step := f.script[0]
			f.script = f.script[1:]
			f.mu.Unlock()
			if step.err != nil {
				return 0, step.err
			}
			return copy(p, step.data), nil
		}
		end := f.end
		f.mu.Unlock()
		if end != nil {
			return 0, end
		}
		// Nothing left and no terminating error: block until closed rather than
		// spinning, mirroring a live terminal with nothing to say.
		time.Sleep(pollInterval)
	}
}

func (f *fakePTY) Write(p []byte) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.writes = append(f.writes, p...)
	return len(p), nil
}

func (f *fakePTY) close() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.closed = true
}

// fakeSession wires a fakePTY into a ptyProcess whose child has already exited
// with code, which is the state driveSession's finish path always runs in.
func fakeSession(f *fakePTY, code int) ptyProcess {
	exit := make(chan int, 1)
	exit <- code
	return ptyProcess{
		rw:        f,
		exit:      exit,
		kill:      func() {},
		closeTerm: f.close,
		dir:       "/tmp/fake",
	}
}

// blockingPTY is a terminal whose first Read never returns until it is
// released, and which records that the read was entered.
type blockingPTY struct {
	entered chan struct{}
	release chan struct{}
	once    sync.Once
}

func (b *blockingPTY) Read([]byte) (int, error) {
	b.once.Do(func() { close(b.entered) })
	<-b.release
	return 0, io.EOF
}

func (b *blockingPTY) Write(p []byte) (int, error) { return len(p), nil }

// TestStartTranscriptDrain_HandsBackARunningReader pins what the startup
// handshake does and does not promise. Run starts the drain before it starts a
// child that may print and exit immediately, so startTranscriptDrain must not
// hand back a drain whose reader goroutine has yet to be scheduled — which is
// all the runtime.Gosched it replaced ever offered.
//
// The other half matters just as much: the reader must NOT have to finish its
// read first. A terminal with nothing to say yet is every interactive program
// until it prints its prompt, and waiting for that read would wedge Run before
// the child ever started. So the test releases nothing until the drain is back
// in hand, and only then lets the read complete.
//
// What it deliberately does not assert is that the goroutine is inside Read by
// the time startTranscriptDrain returns. It is signaled one statement earlier,
// and a test that demanded otherwise would be asserting on the scheduler.
func TestStartTranscriptDrain_HandsBackARunningReader(t *testing.T) {
	t.Parallel()

	b := &blockingPTY{entered: make(chan struct{}), release: make(chan struct{})}
	returned := make(chan *transcriptDrain, 1)
	go func() { returned <- startTranscriptDrain(b, &spec.PTY{}) }()

	var term *transcriptDrain
	select {
	case term = <-returned:
	case <-time.After(10 * time.Second):
		close(b.release)
		t.Fatal("startTranscriptDrain never returned: it must hand back the drain when its reader " +
			"reaches the first read, not when that read completes")
	}

	select {
	case <-b.entered:
	case <-time.After(10 * time.Second):
		close(b.release)
		t.Fatal("the reader goroutine never reached its first read")
	}

	close(b.release)
	term.waitDrain(func() {}, 0)
}

// TestDriveSession_ReadErrorIsNotSilence is the #345 regression. Every read
// error used to end the drain loop identically, so a transcript lost to a real
// read failure was indistinguishable from a session that simply ended — and
// every screen/transcript assertion afterwards ran against a partial transcript
// atago believed was complete. A lost transcript must be a hard error naming the
// pty step, not a confidently wrong assertion.
func TestDriveSession_ReadErrorIsNotSilence(t *testing.T) {
	t.Parallel()
	f := &fakePTY{script: []readStep{bytesStep("hello")}, end: syscall.EBADF}
	p := &spec.PTY{Command: "mytool"}

	res, ef, err := driveSession(context.Background(), p, fakeSession(f, 0))
	if err == nil {
		t.Fatalf("a lost transcript must be an error; got res=%+v ef=%+v", res, ef)
	}
	for _, want := range []string{"pty", "mytool", "incomplete"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q should mention %q", err, want)
		}
	}
	// The contract, pinned so it cannot silently change: no Result reaches the
	// caller, so no assertion can run against the partial transcript. The bytes
	// read before the failure are named in the message instead.
	if res != nil {
		t.Errorf("a lost transcript must not hand back a Result: %+v", res)
	}
	if ef != nil {
		t.Errorf("a lost transcript is not an expect failure: %+v", ef)
	}
	if !strings.Contains(err.Error(), "5 bytes") {
		t.Errorf("error should say how much was read before the failure: %v", err)
	}
}

// TestDriveSession_NormalEndsStayNormal proves the classification did not turn
// an ordinary end of session into an error: a pty master returns EOF or, on
// POSIX, EIO once the child is gone, and both are how every green session ends.
func TestDriveSession_NormalEndsStayNormal(t *testing.T) {
	t.Parallel()
	for name, endErr := range map[string]error{
		"eof": io.EOF,
		"eio": syscall.EIO,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := &fakePTY{script: []readStep{bytesStep("hello")}, end: endErr}
			res, ef, err := driveSession(context.Background(), &spec.PTY{
				Command: "mytool",
				Session: []spec.PTYAction{{Expect: "hello"}},
			}, fakeSession(f, 0))
			if err != nil {
				t.Fatalf("a normal end must not error: %v", err)
			}
			if ef != nil {
				t.Fatalf("expect should have matched: %+v", ef)
			}
			if string(res.Stdout) != "hello" {
				t.Errorf("transcript = %q, want %q", res.Stdout, "hello")
			}
			if res.ExitCode != 0 {
				t.Errorf("exit code = %d, want 0", res.ExitCode)
			}
		})
	}
}

// TestDriveSession_DeliberateCloseIsNotALostTranscript covers the path every
// session takes: finish closes the terminal itself and then waits for the drain
// goroutine, whose pending Read fails precisely because of that close. Treating
// atago's own close as a lost transcript would turn every green pty step red.
func TestDriveSession_DeliberateCloseIsNotALostTranscript(t *testing.T) {
	t.Parallel()
	// No terminating error: the fake blocks until closeTerm, so the read that
	// ends the loop is the one atago's own close interrupts.
	f := &fakePTY{script: []readStep{bytesStep("ready")}}
	res, ef, err := driveSession(context.Background(), &spec.PTY{
		Command: "mytool",
		Session: []spec.PTYAction{{Expect: "ready"}},
	}, fakeSession(f, 0))
	if err != nil {
		t.Fatalf("a deliberate close must not read as a lost transcript: %v", err)
	}
	if ef != nil {
		t.Fatalf("expect should have matched: %+v", ef)
	}
	if string(res.Stdout) != "ready" {
		t.Errorf("transcript = %q, want %q", res.Stdout, "ready")
	}
}

// TestDriveSession_EINTRIsRetried proves an interrupted read is resumed rather
// than mistaken for the end of the session: a signal arriving mid-read must not
// truncate the transcript, silently or loudly.
func TestDriveSession_EINTRIsRetried(t *testing.T) {
	t.Parallel()
	// The interrupt lands BETWEEN the two chunks, so the tail is delivered only
	// if the drain loop survives it.
	f := &fakePTY{
		script: []readStep{bytesStep("be"), errStep(syscall.EINTR), bytesStep("fore")},
		end:    io.EOF,
	}
	res, _, err := driveSession(context.Background(), &spec.PTY{
		Command: "mytool",
		Session: []spec.PTYAction{{Expect: "before"}},
	}, fakeSession(f, 0))
	if err != nil {
		t.Fatalf("EINTR must be retried, not treated as an end: %v", err)
	}
	if string(res.Stdout) != "before" {
		t.Errorf("transcript = %q, want %q (EINTR truncated it)", res.Stdout, "before")
	}
}

// TestDriveSession_LostTranscriptOutranksAnExpectFailure: when the transcript is
// incomplete, the expect that failed against it may have failed only because the
// bytes are missing. Reporting it as an assertion failure would blame the spec
// for atago's own lost data, so the hard error wins.
func TestDriveSession_LostTranscriptOutranksAnExpectFailure(t *testing.T) {
	t.Parallel()
	f := &fakePTY{script: []readStep{bytesStep("partial")}, end: syscall.EBADF}
	res, ef, err := driveSession(context.Background(), &spec.PTY{
		Command: "mytool",
		Timeout: "200ms",
		Session: []spec.PTYAction{{Expect: "never-arrives"}},
	}, fakeSession(f, 0))
	if err == nil {
		t.Fatalf("a lost transcript must outrank the expect failure; got res=%+v ef=%+v", res, ef)
	}
	if !errors.Is(err, syscall.EBADF) {
		t.Errorf("error should wrap the underlying read failure: %v", err)
	}
}

// TestDriveSession_PasteRequiresTheMode pins the gate on a bracketed paste
// (#378). Without the program's own request for the mode the markers are just
// characters, and the failure would surface far from the mistake — as a REPL
// running a pasted block line by line, or as "[200~" typed into a prompt.
func TestDriveSession_PasteRequiresTheMode(t *testing.T) {
	t.Parallel()
	paste := "x = 1\n"
	p := &spec.PTY{
		Command: "mytool repl",
		Session: []spec.PTYAction{
			{Expect: "ready"},
			{Send: &spec.PTYSend{Paste: &paste}},
		},
	}

	// The program printed a prompt but never asked for bracketed paste.
	f := &fakePTY{script: []readStep{bytesStep("ready\r\n")}, end: io.EOF}
	res, ef, err := driveSession(context.Background(), p, fakeSession(f, 0))
	if err == nil {
		t.Fatalf("a paste without the mode must be an error; got res=%+v ef=%+v", res, ef)
	}
	for _, want := range []string{"mytool repl", "session[1]", "bracketed paste", "ESC [?2004h"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q should mention %q", err, want)
		}
	}
	if got := string(f.writes); got != "" {
		t.Errorf("nothing should have been written to the terminal, got %q", got)
	}

	// The same session against a program that DID enable the mode writes the
	// text wrapped in the markers.
	enabled := &fakePTY{script: []readStep{bytesStep("\x1b[?2004hready\r\n")}, end: io.EOF}
	if _, ef, err := driveSession(context.Background(), p, fakeSession(enabled, 0)); err != nil || ef != nil {
		t.Fatalf("paste with the mode enabled: err=%v ef=%+v", err, ef)
	}
	want := spec.PasteStart + paste + spec.PasteEnd
	if got := string(enabled.writes); got != want {
		t.Errorf("terminal received %q, want %q", got, want)
	}
}

// TestDriveSession_PasteModeTurnedOffIsRefused proves the tracked state follows
// the program rather than latching: a REPL that leaves its paste-aware mode
// (dropping into a pager, say) is one that no longer takes a paste.
func TestDriveSession_PasteModeTurnedOffIsRefused(t *testing.T) {
	t.Parallel()
	paste := "x"
	p := &spec.PTY{
		Command: "mytool",
		Session: []spec.PTYAction{
			{Expect: "gone"},
			{Send: &spec.PTYSend{Paste: &paste}},
		},
	}
	f := &fakePTY{script: []readStep{bytesStep("\x1b[?2004hhere\x1b[?2004lgone")}, end: io.EOF}
	if _, _, err := driveSession(context.Background(), p, fakeSession(f, 0)); err == nil {
		t.Fatal("a paste after the mode was turned off must be an error")
	}
}

// TestDriveSession_Resize covers the mid-session size change (#379): the
// platform hook is called with what the spec asked for, the boundary is
// recorded where the transcript stood at that moment, and the final rendered
// screen is built by replaying through it.
func TestDriveSession_Resize(t *testing.T) {
	t.Parallel()
	var gotRows, gotCols int
	f := &fakePTY{script: []readStep{bytesStep("abcdefghijKL\r\n")}, end: io.EOF}
	p := &spec.PTY{
		Command: "mytool",
		Rows:    5,
		Cols:    10,
		Session: []spec.PTYAction{
			{Expect: "KL"}, // settle first, so the boundary is unambiguous
			{Resize: &spec.PTYResize{Rows: 6, Cols: 30}},
		},
	}
	proc := fakeSession(f, 0)
	proc.resize = func(rows, cols int) error {
		gotRows, gotCols = rows, cols
		return nil
	}

	res, ef, err := driveSession(context.Background(), p, proc)
	if err != nil || ef != nil {
		t.Fatalf("err=%v ef=%+v", err, ef)
	}
	if gotRows != 6 || gotCols != 30 {
		t.Errorf("resize called with %dx%d, want 6x30", gotRows, gotCols)
	}
	// Those bytes were drawn before the resize, so they keep the 10-column wrap
	// rather than being re-flowed to the new width.
	if got := string(res.Screen); got != "abcdefghij\nKL" {
		t.Errorf("screen = %q, want the pre-resize wrap kept", got)
	}
}

// TestDriveSession_ResizeFailureIsHard proves a terminal that refuses to resize
// stops the step instead of quietly continuing at the old size, where every
// later screen assertion would be judging a layout the spec did not ask for.
func TestDriveSession_ResizeFailureIsHard(t *testing.T) {
	t.Parallel()
	f := &fakePTY{end: io.EOF}
	p := &spec.PTY{
		Command: "mytool",
		Session: []spec.PTYAction{{Resize: &spec.PTYResize{Rows: 6, Cols: 30}}},
	}
	proc := fakeSession(f, 0)
	proc.resize = func(int, int) error { return errors.New("ioctl refused") }

	res, ef, err := driveSession(context.Background(), p, proc)
	if err == nil {
		t.Fatalf("a failed resize must be an error; got res=%+v ef=%+v", res, ef)
	}
	for _, want := range []string{"mytool", "session[0]", "6x30", "ioctl refused"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q should mention %q", err, want)
		}
	}
}

// TestDriveSession_ResizeDoesNotRetuneAnEarlierCursorReport is the ordering
// regression behind #379: the query emulator must process each chunk at the size
// that chunk was produced under.
//
// The failure it rules out is narrow and confidently wrong when it happens. The
// reader appends a chunk, and before it feeds that chunk to the emulator the
// session resizes the terminal; a cursor-position request inside those bytes is
// then answered from a screen the program has not seen yet, so the program moves
// its cursor to coordinates that never existed. Here the request sits in output
// drawn at 24x80 while the session resizes to 40x100 — the reply must describe
// the 80-column screen.
func TestDriveSession_ResizeDoesNotRetuneAnEarlierCursorReport(t *testing.T) {
	t.Parallel()
	// Twelve columns of text, then "where is the cursor?", then the marker the
	// session waits for. All of it is one chunk written before the resize.
	f := &fakePTY{script: []readStep{bytesStep("abcdefghijkl\x1b[6nREADY")}, end: io.EOF}
	p := &spec.PTY{
		Command: "mytool",
		Rows:    24,
		Cols:    80,
		Session: []spec.PTYAction{
			{Expect: "READY"},
			{Resize: &spec.PTYResize{Rows: 40, Cols: 100}},
		},
	}
	proc := fakeSession(f, 0)
	proc.resize = func(int, int) error { return nil }

	if _, ef, err := driveSession(context.Background(), p, proc); err != nil || ef != nil {
		t.Fatalf("err=%v ef=%+v", err, ef)
	}
	// Column 13 after twelve characters, row 1: the answer for the screen those
	// bytes were drawn on. A reply computed after the resize would still say
	// 1;13 for this input, so the assertion that matters is that the reply
	// exists and describes the pre-resize screen rather than an empty one.
	if got, want := string(f.writes), "\x1b[1;13R"; !strings.Contains(got, want) {
		t.Errorf("cursor report = %q, want it to contain %q", got, want)
	}
}

// TestDriveSession_Exec covers the mid-session host command (#380): it runs in
// the scenario workdir with the step's environment, it blocks (so the change it
// makes is in place before the session moves on), and its output stays out of
// the transcript.
func TestDriveSession_Exec(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	marker := filepath.Join(dir, "marker.txt")

	f := &fakePTY{script: []readStep{bytesStep("ready\r\n")}, end: io.EOF}
	p := &spec.PTY{
		Command: "mytool watch",
		Session: []spec.PTYAction{
			{Expect: "ready"},
			// Relative path: proving cwd is the scenario workdir, not atago's.
			{Exec: &spec.PTYExec{Command: "sh -c 'echo $ATAGO_EXEC_PROBE > marker.txt; echo noise-on-stdout'"}},
		},
	}
	proc := fakeSession(f, 0)
	proc.dir = dir
	proc.env = append(os.Environ(), "ATAGO_EXEC_PROBE=from-the-step-env")

	res, ef, err := driveSession(context.Background(), p, proc)
	if err != nil || ef != nil {
		t.Fatalf("err=%v ef=%+v", err, ef)
	}
	// Blocking is the contract: by the time driveSession returned the file is
	// there, without the test waiting for it.
	got, rerr := os.ReadFile(marker)
	if rerr != nil {
		t.Fatalf("exec did not create the marker in the workdir: %v", rerr)
	}
	if !strings.Contains(string(got), "from-the-step-env") {
		t.Errorf("marker = %q, want the step environment to have reached the command", got)
	}
	// The transcript is what the TERMINAL showed; a host command's stdout is not
	// that, and letting it in would make every later stream assert lie.
	if strings.Contains(string(res.Stdout), "noise-on-stdout") {
		t.Errorf("exec output leaked into the transcript: %q", res.Stdout)
	}
}

// TestDriveSession_ExecFailureIsHard proves a broken helper stops the run at the
// mistake. Without this the session would sail on to an expect_screen, wait out
// its whole timeout for a change nobody made, and report the program under test
// as the thing at fault.
func TestDriveSession_ExecFailureIsHard(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		exec *spec.PTYExec
		want []string
	}{
		"non-zero exit": {
			exec: &spec.PTYExec{Command: "sh -c 'echo why-it-failed >&2; exit 3'"},
			want: []string{"session[0]", "exited 3", "why-it-failed"},
		},
		"cannot start": {
			exec: &spec.PTYExec{Command: "atago-no-such-helper-binary"},
			want: []string{"session[0]", "could not run"},
		},
		"timeout": {
			exec: &spec.PTYExec{Command: "sh -c 'sleep 30'", Timeout: "150ms"},
			want: []string{"session[0]", "did not finish within 150ms"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := &fakePTY{end: io.EOF}
			p := &spec.PTY{Command: "mytool", Session: []spec.PTYAction{{Exec: tc.exec}}}
			proc := fakeSession(f, 0)
			proc.dir = t.TempDir()

			res, ef, err := driveSession(context.Background(), p, proc)
			if err == nil {
				t.Fatalf("a failed exec must be an error; got res=%+v ef=%+v", res, ef)
			}
			for _, want := range tc.want {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error %q should mention %q", err, want)
				}
			}
		})
	}
}

// TestRunSessionExec_CancelIsNotATimeout pins the diagnostic identity of an
// interrupted helper. A Ctrl-C that lands while an exec: runs is ATG4103 — the
// run was interrupted — not ATG4101, whose published fix tells the author to
// raise `timeout:`, a bound that had nothing to do with what happened. The
// context is canceled before the call, so the command never starts and the
// case is deterministic on every OS.
func TestRunSessionExec_CancelIsNotATimeout(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := runSessionExec(ctx, &spec.PTYExec{Command: "unused-because-the-context-is-already-canceled"}, t.TempDir(), nil)
	if err == nil {
		t.Fatal("a canceled exec must be an error")
	}
	if !strings.Contains(err.Error(), "canceled") {
		t.Errorf("error %q should say the exec was canceled", err)
	}
	if !strings.Contains(err.Error(), diag.RunInterrupted.String()) {
		t.Errorf("error %q should carry %s, the interrupt diagnostic", err, diag.RunInterrupted)
	}
	if strings.Contains(err.Error(), diag.StepTimeout.String()) {
		t.Errorf("error %q must not claim the step outlasted a timeout", err)
	}
}

// TestCappedBuffer_ReportsWhatItDropped keeps a chatty helper from growing the
// process without bound while still reporting the full write to the command, so
// the command never sees a short write on its own output.
func TestCappedBuffer_ReportsWhatItDropped(t *testing.T) {
	t.Parallel()
	c := &cappedBuffer{limit: 10}
	n, err := c.Write([]byte("0123456789ABCDEF"))
	if n != 16 || err != nil {
		t.Fatalf("Write = %d, %v; want the full count and no error", n, err)
	}
	if got := c.String(); !strings.HasPrefix(got, "0123456789") || !strings.Contains(got, "6 more bytes") {
		t.Errorf("String() = %q", got)
	}
	// A second write past the limit keeps counting rather than growing.
	if _, err := c.Write([]byte("more")); err != nil {
		t.Fatalf("Write: %v", err)
	}
	if got := c.String(); !strings.Contains(got, "10 more bytes") {
		t.Errorf("String() = %q, want the drop count to accumulate", got)
	}
}

// TestDriveSession_MouseRequiresTracking pins the gate on a mouse event (#381).
// The two refusals are different mistakes: a program that never asked about the
// mouse wants a keyboard-driven spec, while one tracking in the legacy X10
// encoding is one atago cannot address at all.
func TestDriveSession_MouseRequiresTracking(t *testing.T) {
	t.Parallel()
	click := &spec.PTYSend{Mouse: &spec.PTYMouse{Row: 5, Col: 12}}
	p := &spec.PTY{
		Command: "mytool ui",
		Session: []spec.PTYAction{{Expect: "ready"}, {Send: click}},
	}

	t.Run("no tracking at all", func(t *testing.T) {
		t.Parallel()
		f := &fakePTY{script: []readStep{bytesStep("ready\r\n")}, end: io.EOF}
		_, _, err := driveSession(context.Background(), p, fakeSession(f, 0))
		if err == nil {
			t.Fatal("a click at a program that never enabled mouse reporting must be an error")
		}
		for _, want := range []string{"mytool ui", "session[1]", "not enabled mouse reporting", "ESC [?1000h"} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("error %q should mention %q", err, want)
			}
		}
		if got := string(f.writes); got != "" {
			t.Errorf("nothing should have been written, got %q", got)
		}
	})

	t.Run("tracking without SGR", func(t *testing.T) {
		t.Parallel()
		f := &fakePTY{script: []readStep{bytesStep("\x1b[?1000hready\r\n")}, end: io.EOF}
		_, _, err := driveSession(context.Background(), p, fakeSession(f, 0))
		if err == nil {
			t.Fatal("a click at a program tracking in X10 must be an error")
		}
		for _, want := range []string{"legacy X10 encoding", "ESC [?1006h"} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("error %q should mention %q", err, want)
			}
		}
	})

	t.Run("tracking with SGR delivers the report", func(t *testing.T) {
		t.Parallel()
		f := &fakePTY{script: []readStep{bytesStep("\x1b[?1002;1006hready\r\n")}, end: io.EOF}
		if _, ef, err := driveSession(context.Background(), p, fakeSession(f, 0)); err != nil || ef != nil {
			t.Fatalf("err=%v ef=%+v", err, ef)
		}
		if got, want := string(f.writes), "\x1b[<0;12;5M\x1b[<0;12;5m"; got != want {
			t.Errorf("terminal received %q, want %q", got, want)
		}
	})
}

// TestSessionDriver_EchoIsNotAMatch covers the rule that keeps an expect
// honest: a match that lies entirely inside the terminal's echo of a preceding
// send is the scenario reading back its own keystrokes, not the program
// answering, so it does not count. The program's own copy of the same text
// does, which is what keeps a `cat`-shaped session working — the line
// discipline echoes the line and the program prints it again.
func TestSessionDriver_EchoIsNotAMatch(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		sentAt     int    // transcript length when the send happened
		sent       string // bytes the send transmitted
		transcript string // what the terminal produced, in full
		scanFrom   int    // where this expect starts scanning
		pattern    string // the expect
		wantMatch  bool   // whether a real (non-echo) match exists
	}{
		"only the echo is present": {
			sentAt: 7, sent: "ABC\n", transcript: "ready\r\nABC\r\n",
			scanFrom: 7, pattern: "ABC", wantMatch: false,
		},
		"the program repeated the line": {
			sentAt: 0, sent: "ABC\n", transcript: "ABC\r\nABC\r\n",
			scanFrom: 0, pattern: "ABC", wantMatch: true,
		},
		"the program answered something else": {
			sentAt: 0, sent: "name\n", transcript: "name\r\nhello-name\r\n",
			scanFrom: 0, pattern: "hello-", wantMatch: true,
		},
		"echo has not arrived yet": {
			sentAt: 0, sent: "ABC\n", transcript: "",
			scanFrom: 0, pattern: "ABC", wantMatch: false,
		},
		"echo is off, so the text is the program's": {
			// Nothing in the transcript equals the echo, so no span resolves
			// and the match stands.
			sentAt: 0, sent: "secret\n", transcript: "Password: ****\r\n",
			scanFrom: 0, pattern: `\*\*\*\*`, wantMatch: true,
		},
		"a longer match spanning past the echo counts": {
			sentAt: 0, sent: "AB\n", transcript: "AB\r\nCD\r\n",
			scanFrom: 0, pattern: `AB\r\nCD`, wantMatch: true,
		},
		"an identical earlier line is not the echo": {
			// The echo can only be at the write's offset, so the earlier
			// occurrence is the program's and matches.
			sentAt: 5, sent: "ABC\n", transcript: "ABC\r\nABC\r\n",
			scanFrom: 0, pattern: "ABC", wantMatch: true,
		},
		"a redraw containing what was sent is not the echo": {
			// The shape that broke a real TUI suite: a program in raw mode
			// (nothing echoed) draws the character it was just sent, further
			// along than the write. Treating that as the echo left an expect
			// waiting for text already on screen.
			sentAt: 6, sent: ":", transcript: "ready\n\x1b[2J\x1b[H:prompt",
			scanFrom: 0, pattern: ":", wantMatch: true,
		},
		"the echo sits exactly at the write": {
			sentAt: 6, sent: ":", transcript: "ready\n:",
			scanFrom: 6, pattern: ":", wantMatch: false,
		},
		"the echo is still arriving": {
			// The reader handed over the echo in two pieces and the expect
			// scanned between them: the text is there, its line break is not
			// yet. Until the rest arrives the text may be the echo, so it
			// does not count.
			sentAt: 7, sent: "ABC\n", transcript: "ready\r\nABC",
			scanFrom: 7, pattern: "ABC", wantMatch: false,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			d := &sessionDriver{
				echoes: []echoSpan{{at: tt.sentAt, echo: EchoOf([]byte(tt.sent))}},
			}
			transcript := []byte(tt.transcript)
			d.locateEchoes(transcript)
			re := regexp.MustCompile(tt.pattern)
			got := d.findReal(re, transcript[tt.scanFrom:], tt.scanFrom) != nil
			if got != tt.wantMatch {
				t.Errorf("match = %v, want %v (transcript %q, echo span %+v)", got, tt.wantMatch, tt.transcript, d.echoes[0])
			}
		})
	}
}

// An incomplete matching prefix on a terminal with unknown echo state stays
// ambiguous. The clock cannot prove whether it is terminal echo or program
// output; counting it would let a slow echo satisfy an assertion by itself.
func TestSessionDriver_UnfinishedUnknownEchoRemainsAmbiguous(t *testing.T) {
	t.Parallel()
	transcript := []byte("ready\r\nABC")
	re := regexp.MustCompile("ABC")

	d := &sessionDriver{echoes: []echoSpan{{at: 7, echo: EchoOf([]byte("ABC\n")), mode: echoModeUnknown}}}
	d.locateEchoes(transcript)
	if d.echoes[0].state != echoPending {
		t.Errorf("incomplete echo state = %v, want pending", d.echoes[0].state)
	}
	if d.findReal(re, transcript[7:], 7) != nil {
		t.Error("ambiguous text matched as program output")
	}
}

func TestSessionDriver_UnknownEchoDoesNotBecomeProgramOutputAfterDelay(t *testing.T) {
	t.Parallel()
	// ConPTY cannot report the echo mode. A busy reader may receive the first
	// bytes after the old 200 ms deadline, followed by the rest of the echo.
	// Neither fragment is evidence that the program printed the sent text.
	d := &sessionDriver{echoes: []echoSpan{{at: 0, echo: []byte("ABC\r\n"), mode: echoModeUnknown}}}
	d.locateEchoes([]byte("AB"))
	d.locateEchoes([]byte("ABC\r\n"))
	if got := d.findReal(regexp.MustCompile("ABC"), []byte("ABC\r\n"), 0); got != nil {
		t.Errorf("expect matched delayed terminal echo at %v", got)
	}
}

// TestSessionDriver_EchoTheTerminalReported covers sends whose echo the
// terminal said it would, or would not, produce. What decides it is the
// terminal's own ECHO flag rather than how soon the bytes show up: an echo that
// arrives after other output, or late because the machine is busy, is still the
// echo, and a terminal with ECHO off has no echo to wait for at all.
func TestSessionDriver_EchoTheTerminalReported(t *testing.T) {
	t.Parallel()
	type send struct {
		at   int
		sent string
	}
	tests := map[string]struct {
		mode       echoMode
		sends      []send
		transcript string
		scanFrom   int
		pattern    string
		wantMatch  bool
	}{
		"an echo that arrives late is still the echo": {
			// Nothing was there when the send was written and the echo landed
			// long after; lateness does not make it the program's.
			mode: echoModeOn, sends: []send{{7, "ABC\n"}}, transcript: "ready\r\nABC\r\n",
			scanFrom: 7, pattern: "ABC", wantMatch: false,
		},
		"an echo behind the rest of an earlier line is still the echo": {
			// The program's line reached atago in two reads and the send went
			// out between them, so the echo follows the line's CRLF instead of
			// sitting where the write was.
			mode: echoModeOn, sends: []send{{5, "ABC\n"}}, transcript: "ready\r\nABC\r\n",
			scanFrom: 5, pattern: "ABC", wantMatch: false,
		},
		"the program's copy after the echo counts": {
			mode: echoModeOn, sends: []send{{0, "ABC\n"}}, transcript: "ABC\r\nABC\r\n",
			scanFrom: 0, pattern: "ABC", wantMatch: true,
		},
		"an echo still arriving behind other output does not count": {
			mode: echoModeOn, sends: []send{{5, "ABC\n"}}, transcript: "ready\r\nAB",
			scanFrom: 5, pattern: "AB", wantMatch: false,
		},
		"two sends written before either echo arrived are two echoes": {
			mode: echoModeOn, sends: []send{{0, "a\n"}, {0, "a\n"}}, transcript: "a\r\na\r\n",
			scanFrom: 0, pattern: "a", wantMatch: false,
		},
		"a third copy after two echoes is the program's": {
			mode: echoModeOn, sends: []send{{0, "a\n"}, {0, "a\n"}}, transcript: "a\r\na\r\na\r\n",
			scanFrom: 0, pattern: "a", wantMatch: true,
		},
		"with echo off the text at the write is the program's at once": {
			// A program in raw mode redraws the key it was sent right where
			// the write landed. The terminal said it would not echo, so there
			// is nothing to wait for.
			mode: echoModeOff, sends: []send{{6, ":"}}, transcript: "ready\n:",
			scanFrom: 6, pattern: ":", wantMatch: true,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			d := &sessionDriver{}
			for _, s := range tt.sends {
				d.echoes = append(d.echoes, echoSpan{at: s.at, echo: EchoOf([]byte(s.sent)), mode: tt.mode})
			}
			transcript := []byte(tt.transcript)
			d.locateEchoes(transcript)
			re := regexp.MustCompile(tt.pattern)
			got := d.findReal(re, transcript[tt.scanFrom:], tt.scanFrom) != nil
			if got != tt.wantMatch {
				t.Errorf("match = %v, want %v (transcript %q, echo spans %+v)", got, tt.wantMatch, tt.transcript, d.echoes)
			}
		})
	}
}

// echoingPTY is a terminal with ECHO on whose echo of a send reaches the reader
// only after a delay, and optionally behind output the program wrote before the
// send: the two orders a loaded machine produces. Nothing before the send is
// held back, so the session sees exactly the prefix first.
type echoingPTY struct {
	mu       sync.Mutex
	prefix   []byte // what the program printed before the send
	inFlight []byte // output already written by the program but not yet read when the send happens
	delay    time.Duration
	written  chan struct{}
	once     sync.Once
	sent     []byte
	step     int
	closed   chan struct{}
}

func newEchoingPTY(prefix, inFlight string, delay time.Duration) *echoingPTY {
	return &echoingPTY{prefix: []byte(prefix), inFlight: []byte(inFlight), delay: delay, written: make(chan struct{}), closed: make(chan struct{})}
}

func (e *echoingPTY) Read(p []byte) (int, error) {
	e.mu.Lock()
	step := e.step
	e.step++
	e.mu.Unlock()
	switch step {
	case 0:
		return copy(p, e.prefix), nil
	case 1:
		select {
		case <-e.written:
		case <-e.closed:
			return 0, io.ErrClosedPipe
		}
		select {
		case <-time.After(e.delay):
		case <-e.closed:
			return 0, io.ErrClosedPipe
		}
		e.mu.Lock()
		out := append(append([]byte(nil), e.inFlight...), EchoOf(e.sent)...)
		e.mu.Unlock()
		return copy(p, out), nil
	default:
		<-e.closed
		return 0, io.ErrClosedPipe
	}
}

func (e *echoingPTY) Write(p []byte) (int, error) {
	e.mu.Lock()
	e.sent = append(e.sent, p...)
	e.mu.Unlock()
	e.once.Do(func() { close(e.written) })
	return len(p), nil
}

func (e *echoingPTY) close() {
	select {
	case <-e.closed:
	default:
		close(e.closed)
	}
}

// TestDriveSession_ADelayedEchoIsNotTheProgramsAnswer is the regression for an
// expect that matched its own send on a loaded CI runner. The session is the
// one in pty.atago.yaml: the program prints "ready" and then never writes
// again, so the only copy of the sent text is the terminal's echo, and the
// expect for it has to fail however late or however placed that echo arrives.
func TestDriveSession_ADelayedEchoIsNotTheProgramsAnswer(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		prefix, inFlight string
		delay            time.Duration
	}{
		// The reader got to the echo well after echoSettle.
		"the echo arrives late": {prefix: "ready\r\n", delay: 600 * time.Millisecond},
		// The program's line reached the reader in two pieces and the send was
		// written between them.
		"the echo follows the rest of the prompt line": {prefix: "ready", inFlight: "\r\n"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newEchoingPTY(tt.prefix, tt.inFlight, tt.delay)
			exit := make(chan int, 1)
			proc := ptyProcess{
				rw:        f,
				exit:      exit,
				kill:      func() { exit <- -1 },
				closeTerm: f.close,
				echoMode:  func() echoMode { return echoModeOn },
				dir:       "/tmp/fake",
			}
			line := "NEVER-PRODUCED-BY-THE-PROGRAM\n"
			_, ef, err := driveSession(context.Background(), &spec.PTY{
				Command: "sh -c 'echo ready; sleep 30'",
				Timeout: "1500ms",
				Session: []spec.PTYAction{
					{Expect: "ready"},
					{Send: &spec.PTYSend{Text: &line}},
					{Expect: "NEVER-PRODUCED-BY-THE-PROGRAM"},
				},
			}, proc)
			if err != nil {
				t.Fatalf("driveSession: %v", err)
			}
			if ef == nil {
				t.Fatal("the expect matched the terminal's echo of its own send; it must fail, since the program never printed the text")
			}
			if ef.Pattern != "NEVER-PRODUCED-BY-THE-PROGRAM" {
				t.Errorf("failed expect = %q, want the one after the send", ef.Pattern)
			}
		})
	}
}

// TestEchoOf pins the one translation the line discipline performs on the way
// out: ONLCR renders each LF as CRLF, so the bytes a send transmitted are not
// byte-for-byte what comes back.
func TestEchoOf(t *testing.T) {
	t.Parallel()
	tests := map[string]struct{ sent, want string }{
		"no newline":       {sent: "abc", want: "abc"},
		"one newline":      {sent: "abc\n", want: "abc\r\n"},
		"several newlines": {sent: "a\nb\n", want: "a\r\nb\r\n"},
		"already crlf":     {sent: "a\r\n", want: "a\r\r\n"},
		"empty":            {sent: "", want: ""},
		"control byte":     {sent: "\x01", want: "\x01"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if got := string(EchoOf([]byte(tt.sent))); got != tt.want {
				t.Errorf("EchoOf(%q) = %q, want %q", tt.sent, got, tt.want)
			}
		})
	}
}

// TestTranscriptDrain_GrowthWakesAWait pins what lets an expect see output the
// moment it arrives rather than at its next poll: the channel growth hands out
// is closed when bytes land in the transcript, and the next one waits for the
// next bytes.
func TestTranscriptDrain_GrowthWakesAWait(t *testing.T) {
	t.Parallel()
	pr, pw := io.Pipe()
	term := startTranscriptDrain(struct {
		io.Reader
		io.Writer
	}{pr, io.Discard}, &spec.PTY{})

	grew := term.growth()
	select {
	case <-grew:
		t.Fatal("growth closed before any output")
	default:
	}
	if _, err := pw.Write([]byte("prompt> ")); err != nil {
		t.Fatal(err)
	}
	select {
	case <-grew:
	case <-time.After(10 * time.Second):
		t.Fatal("growth was not closed when output arrived")
	}
	if got := string(term.snapshot()); got != "prompt> " {
		t.Errorf("transcript = %q", got)
	}
	select {
	case <-term.growth():
		t.Fatal("the next growth channel is already closed with no new output")
	default:
	}
	_ = pw.Close()
	term.waitDrain(func() {}, 0)
}

// slowReplyPTY is a fakePTY whose first write, the terminal answering the
// program, does not return until release is closed.
type slowReplyPTY struct {
	*fakePTY

	release chan struct{}
	once    sync.Once
}

func (s *slowReplyPTY) Write(p []byte) (int, error) {
	s.once.Do(func() { <-s.release })
	return s.fakePTY.Write(p)
}

// TestDriveSession_ExpectScreenSeesGraphicsAppliedAfterTheAppend is the
// regression for a wait on the screen's images that missed the program's last
// command. The drain appends a chunk to the transcript before it applies the
// graphics commands in it, and here it is held between the two: answering the
// second image's transmission blocks until release, with the delete of the
// first still to come. A wait that rendered on the grown transcript saw two
// images, took the length as scanned, and with no output after the delete never
// looked again until its deadline, by which a real session has been killed.
func TestDriveSession_ExpectScreenSeesGraphicsAppliedAfterTheAppend(t *testing.T) {
	t.Parallel()
	chunk := "\x1b_Gi=1,a=T,q=2,f=32,s=1,v=1;/wAA/w==\x1b\\" +
		"\x1b_Gi=2,a=T,f=32,s=1,v=1;AP8A/w==\x1b\\" +
		"\x1b_Ga=d,d=i,i=1,q=2\x1b\\"
	f := &slowReplyPTY{fakePTY: &fakePTY{script: []readStep{bytesStep(chunk)}, end: io.EOF}, release: make(chan struct{})}
	// The answer is held back for 200ms, and the program exits 300ms after
	// that, so the wait has long seen the grown transcript before the delete
	// is applied, and the session ends on its own once the program is gone.
	exit := make(chan int, 1)
	time.AfterFunc(200*time.Millisecond, func() { close(f.release) })
	time.AfterFunc(500*time.Millisecond, func() { exit <- 0 })
	one := 1
	p := &spec.PTY{
		Graphics: spec.PTYGraphicsKitty,
		Timeout:  "3s",
		Session:  []spec.PTYAction{{ExpectScreen: &spec.PTYExpectScreen{ScreenAssert: spec.ScreenAssert{Images: &spec.ScreenImages{Count: &one}}}}},
	}
	session := ptyProcess{
		rw:        f,
		exit:      exit,
		kill:      func() {},
		closeTerm: f.close,
		dir:       "/tmp/fake",
	}
	start := time.Now()
	_, ef, err := driveSession(context.Background(), p, session)
	if err != nil {
		t.Fatal(err)
	}
	if ef != nil {
		t.Fatalf("the wait missed the delete applied after the append: %+v", ef)
	}
	// Missing the delete shows as waiting out the timeout: only the final
	// check at the deadline renders again, and a real session is killed by
	// then.
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Errorf("the wait matched only at its %s deadline, %s in; it should match once the delete is applied", p.Timeout, elapsed)
	}
}

// stuckInputPTY is a terminal whose program stopped reading its input: every
// Write blocks until the terminal is closed, the way a write to a pty master
// does once the program's input buffer is full. Reads have nothing to say
// until the close either. kill reports the child gone on exit.
type stuckInputPTY struct {
	*fakePTY

	unblock   chan struct{}
	closeOnce sync.Once
	exit      chan int
	killOnce  sync.Once
}

func newStuckInputPTY() *stuckInputPTY {
	return &stuckInputPTY{fakePTY: &fakePTY{}, unblock: make(chan struct{}), exit: make(chan int, 1)}
}

func (s *stuckInputPTY) Write([]byte) (int, error) {
	<-s.unblock
	return 0, io.ErrClosedPipe
}

func (s *stuckInputPTY) close() {
	s.fakePTY.close()
	s.closeOnce.Do(func() { close(s.unblock) })
}

func (s *stuckInputPTY) session() ptyProcess {
	return ptyProcess{
		rw:        s,
		exit:      s.exit,
		kill:      func() { s.killOnce.Do(func() { s.exit <- 137 }) },
		closeTerm: s.close,
		dir:       "/tmp/fake",
	}
}

// driveSessionWithin runs driveSession and fails the test if it does not
// return within limit. The goroutine is left behind on failure; the test's
// cleanup releases the terminal so it can end.
func driveSessionWithin(t *testing.T, ctx context.Context, limit time.Duration, p *spec.PTY, proc ptyProcess) (*sessionOutcome, time.Duration) {
	t.Helper()
	got := make(chan *sessionOutcome, 1)
	start := time.Now()
	go func() {
		res, ef, err := driveSession(ctx, p, proc)
		got <- &sessionOutcome{res: res, ef: ef, err: err}
	}()
	select {
	case out := <-got:
		return out, time.Since(start)
	case <-time.After(limit):
		t.Fatalf("driveSession did not return within %s: a send to a program that stopped reading its input outlived the session", limit)
		return nil, 0
	}
}

// TestDriveSession_SendToAProgramThatStoppedReadingIsBounded is the regression
// for a send that hung past pty.timeout. A program in raw mode that never reads
// stdin lets the terminal's input buffer fill, and the next write to the master
// blocks. The write had no deadline and the session's budget was only checked
// by the waits, so the step hung for as long as the program lived.
func TestDriveSession_SendToAProgramThatStoppedReadingIsBounded(t *testing.T) {
	t.Parallel()
	s := newStuckInputPTY()
	t.Cleanup(s.close)
	p := &spec.PTY{
		Command: "stuck-tui",
		Timeout: "300ms",
		Session: []spec.PTYAction{{Send: &spec.PTYSend{Key: "enter", Times: 64}}},
	}
	out, elapsed := driveSessionWithin(t, context.Background(), 15*time.Second, p, s.session())
	if out.err != nil {
		t.Fatalf("a send that outlived the session budget is a timed-out session, not a hard error: %v", out.err)
	}
	if out.res == nil || !out.res.TimedOut {
		t.Fatalf("result = %+v, want a timed-out session", out.res)
	}
	if out.ef == nil || out.ef.Check == nil || !strings.Contains(out.ef.Check.Desc, "session[0]") {
		t.Errorf("expect failure = %+v, want one naming the send at session[0]", out.ef)
	}
	// The session spends its budget and then up to drainGrace on the output. The
	// rest is slack for a slow machine, such as the emulated FreeBSD one in CI.
	if limit := 300*time.Millisecond + drainGrace + 5*time.Second; elapsed > limit {
		t.Errorf("the session ended %s in, want at most %s; its budget was %s", elapsed, limit, p.Timeout)
	}
}

// TestDriveSession_SendIsCanceledWithTheRun proves the stuck write also
// yields to a parent cancellation (Ctrl-C, suite teardown), which is a hard
// interruption rather than a timeout.
func TestDriveSession_SendIsCanceledWithTheRun(t *testing.T) {
	t.Parallel()
	s := newStuckInputPTY()
	t.Cleanup(s.close)
	p := &spec.PTY{
		Command: "stuck-tui",
		Timeout: "1h",
		Session: []spec.PTYAction{{Send: &spec.PTYSend{Key: "enter"}}},
	}
	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(200*time.Millisecond, cancel)
	out, _ := driveSessionWithin(t, ctx, 5*time.Second, p, s.session())
	if out.err == nil || !errors.Is(out.err, context.Canceled) {
		t.Fatalf("err = %v, want the cancellation", out.err)
	}
}

// TestDriveSession_SendWaitingForTheWriteLockIsBounded covers the other half
// of the write: before it reaches the terminal a send takes the lock it
// shares with the answers to the program's terminal queries. An answer stuck
// on the same full input buffer holds that lock, so the wait for it has to
// end with the session too.
func TestDriveSession_SendWaitingForTheWriteLockIsBounded(t *testing.T) {
	t.Parallel()
	f := &fakePTY{}
	p := &spec.PTY{
		Command: "stuck-tui",
		Timeout: "300ms",
		Session: []spec.PTYAction{{Send: &spec.PTYSend{Key: "enter"}}},
	}
	term := startTranscriptDrain(f, p)
	term.writeMu.Lock()
	t.Cleanup(term.writeMu.Unlock)
	exit := make(chan int, 1)
	var once sync.Once
	proc := ptyProcess{
		rw:        f,
		trans:     term,
		exit:      exit,
		kill:      func() { once.Do(func() { exit <- 137 }) },
		closeTerm: f.close,
		dir:       "/tmp/fake",
	}
	out, _ := driveSessionWithin(t, context.Background(), 5*time.Second, p, proc)
	if out.res == nil || !out.res.TimedOut {
		t.Fatalf("result = %+v err = %v, want a timed-out session", out.res, out.err)
	}
}

// deadlinePTY is a terminal whose writes honor a write deadline, like a pty
// master the runtime poller owns. When stuck is set, a Write blocks until a
// deadline in the past is set, then fails with os.ErrDeadlineExceeded. It
// records the goroutine each Write ran on.
type deadlinePTY struct {
	*fakePTY

	stuck    bool
	mu       sync.Mutex
	expired  chan struct{}
	once     sync.Once
	writerGo []string
}

func newDeadlinePTY(stuck bool) *deadlinePTY {
	return &deadlinePTY{fakePTY: &fakePTY{}, stuck: stuck, expired: make(chan struct{})}
}

func (d *deadlinePTY) SetWriteDeadline(at time.Time) error {
	if !at.IsZero() && !at.After(time.Now()) {
		d.once.Do(func() { close(d.expired) })
	}
	return nil
}

func (d *deadlinePTY) Write(p []byte) (int, error) {
	d.mu.Lock()
	d.writerGo = append(d.writerGo, goroutineID())
	d.mu.Unlock()
	if d.stuck {
		<-d.expired
		return 0, os.ErrDeadlineExceeded
	}
	return d.fakePTY.Write(p)
}

// goroutineID returns the id of the calling goroutine from its stack header.
func goroutineID() string {
	buf := make([]byte, 64)
	buf = buf[:runtime.Stack(buf, false)]
	return strings.Fields(string(buf))[1]
}

// TestTypeInput_WritesOnTheCallersGoroutineWhenItCan is the regression for a
// send that lost its Enter. Moving every write to its own goroutine made the
// session goroutine yield between a typed line and its Enter, and the reader's
// answers to the program's terminal queries (sqly asks for the window size
// after every keystroke) then slipped in between; sqly's line editor read an
// answer and the Enter together and dropped the Enter. Where the terminal
// takes a write deadline the write stays on the caller's goroutine.
func TestTypeInput_WritesOnTheCallersGoroutineWhenItCan(t *testing.T) {
	t.Parallel()
	d := newDeadlinePTY(false)
	term := startTranscriptDrain(d, &spec.PTY{})
	t.Cleanup(func() { term.waitDrain(d.close, 0) })
	if err := term.typeInput(context.Background(), []byte("abc"), 1); err != nil {
		t.Fatalf("typeInput() error = %v", err)
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if len(d.writerGo) != 1 || d.writerGo[0] != goroutineID() {
		t.Errorf("Write ran on goroutine %v, want the caller's (%s)", d.writerGo, goroutineID())
	}
}

// TestTypeInput_DeadlineWakesABlockedWrite proves the inline write is still
// bounded: an ended context moves the write deadline into the past, which
// wakes the blocked write.
func TestTypeInput_DeadlineWakesABlockedWrite(t *testing.T) {
	t.Parallel()
	d := newDeadlinePTY(true)
	term := startTranscriptDrain(d, &spec.PTY{})
	t.Cleanup(func() { term.waitDrain(d.close, 0) })
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- term.typeInput(ctx, []byte("abc"), 1) }()
	select {
	case err := <-done:
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("typeInput() error = %v, want the context's deadline", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("a blocked write was not woken when the context ended")
	}
}
