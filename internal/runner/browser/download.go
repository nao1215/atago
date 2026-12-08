package browser

import (
	"context"
	"errors"
	"fmt"
	"iter"
	"os"
	"path/filepath"
	"time"

	"github.com/chromedp/cdproto/browser"
	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/chromedp"
	"github.com/nao1215/atago/internal/diag"
	"github.com/nao1215/atago/internal/fsread"
	"github.com/nao1215/atago/internal/security"
)

// willBeginGrace bounds how long a completed download waits for the
// will-begin event that carries its suggested filename. Chrome sends that event
// before the completion event, but the two arrive on separate subscriptions, so
// the completion can be read first; the bound only matters when the browser sent
// none, and then the GUID is used as the name.
const willBeginGrace = time.Second

// errDownloadCanceled is how the browser reports a download that will not
// complete: the connection failed, the server ended the body early, or the
// browser refused the file.
var errDownloadCanceled = errors.New("the browser canceled the download")

// errEventsEnded is a download event subscription that stopped while the
// download was still pending, which happens when the browser session closes.
var errEventsEnded = errors.New("the browser stopped sending download events")

// downloadAction returns a chromedp action that captures a click-triggered
// download into destDir, which lies in workdir, with a deterministic name
// (#75). It enables Chrome's download events into a private staging directory,
// clicks the trigger selector, waits for the download to complete, and writes
// the bytes to the server-suggested filename in destDir. The final base name is
// written to *name so it can be captured as the cdp step's value for
// file/dir/pdf/image assertions.
//
// Chrome never writes into the workdir itself. destDir is checked only up to
// its parent when the action is built, and the program under test can make
// destDir a link to a host directory; Chrome would save there and the rename
// that named the file could replace a host file. The download lands in a
// directory only atago writes to, and the one write into the workdir goes
// through its confinement, which refuses a directory link out of it and a
// symlink at the file.
//
// The action keeps the browser surface intentionally narrow: no scripted dialogs
// or conditional state, just "click this, save what comes down, here".
func downloadAction(clickSelector, workdir, destDir string, name *string) chromedp.Action[chromedp.Void] {
	return chromedp.Func(func(ctx context.Context, t *chromedp.Target) error {
		// Create the destination first, through the workdir's confinement, so a
		// destination out of the workdir is refused before anything downloads.
		if err := security.MkdirConfined(workdir, destDir); err != nil {
			return diag.StepFileUnusable.Errorf("cdp download: %w", err)
		}
		staging, err := os.MkdirTemp("", "atago-download-")
		if err != nil {
			return fmt.Errorf("cdp download: %w", err)
		}
		defer func() { _ = os.RemoveAll(staging) }()

		// The subscriptions end with the action, not with the browser session.
		listenCtx, stopListening := context.WithCancel(ctx)
		defer stopListening()
		result := watchDownload(listenCtx,
			cdp.Events(listenCtx, t, browser.DownloadWillBegin),
			cdp.Events(listenCtx, t, browser.DownloadProgress))

		// AllowAndName saves each download under its GUID in destDir and emits the
		// progress events we listen for.
		eventsEnabled := true
		if _, err := cdp.Call(ctx, t, browser.SetDownloadBehavior, browser.SetDownloadBehaviorParams{
			Behavior:      browser.SetDownloadBehaviorBehaviorAllowAndName,
			DownloadPath:  staging,
			EventsEnabled: &eventsEnabled,
		}); err != nil {
			return diag.BrowserActionFailed.Errorf("cdp download: enabling downloads: %w", err)
		}

		if _, err := chromedp.Click(chromedp.CSS(clickSelector))(ctx, t); err != nil {
			return diag.BrowserActionFailed.Errorf("cdp download: clicking %q: %w", clickSelector, err)
		}

		var out downloadOutcome
		select {
		case out = <-result:
		case <-ctx.Done():
			return diag.StepTimeout.Errorf("cdp download: timed out waiting for the download to finish: %w", ctx.Err())
		}
		switch {
		case out.err == nil:
		case ctx.Err() != nil:
			return diag.StepTimeout.Errorf("cdp download: timed out waiting for the download to finish: %w", ctx.Err())
		case errors.Is(out.err, errDownloadCanceled):
			return diag.BrowserActionFailed.Errorf("cdp download: clicking %q started a download that did not finish: %w (the connection failed, the server ended the body early, or the browser refused the file)", clickSelector, out.err)
		default:
			return diag.BrowserActionFailed.Errorf("cdp download: waiting for the download: %w", out.err)
		}

		final := downloadFinalName(out.guid, out.suggested)
		data, err := fsread.ReadFile(filepath.Join(staging, out.guid))
		if err != nil {
			return diag.StepFileUnusable.Errorf("cdp download: reading the downloaded file: %w", err)
		}
		if err := security.WriteConfinedFile(workdir, filepath.Join(destDir, final), data); err != nil {
			return diag.StepFileUnusable.Errorf("cdp download: writing %q: %w", filepath.Join(destDir, final), err)
		}
		*name = final
		return nil
	})
}

// downloadOutcome is how the download a click started ended: completed under
// guid, with the server-suggested filename when the browser sent one, or err.
type downloadOutcome struct {
	guid      string
	suggested string
	err       error
}

// watchDownload follows the first download the browser reports and delivers
// exactly one outcome on the returned channel: its completion, its
// cancellation, or the failure of an event subscription while it was pending.
// Events of any other download are ignored. Both subscriptions are taken by the
// caller before the click, so no event the click causes is lost, and they end
// with ctx.
func watchDownload(ctx context.Context, begins iter.Seq2[browser.EventDownloadWillBegin, error], progress iter.Seq2[browser.EventDownloadProgress, error]) <-chan downloadOutcome {
	beginCh := make(chan browser.EventDownloadWillBegin)
	progressCh := make(chan browser.EventDownloadProgress)
	errs := make(chan error, 2) // one per forwarder, so neither blocks on it
	go forwardEvents(ctx, begins, beginCh, errs)
	go forwardEvents(ctx, progress, progressCh, errs)
	result := make(chan downloadOutcome, 1)
	go func() { result <- matchDownload(ctx, beginCh, progressCh, errs) }()
	return result
}

// forwardEvents copies one subscription into out until it ends, then reports
// why on errs: the subscription's error, or errEventsEnded when it simply
// stopped.
func forwardEvents[E any](ctx context.Context, events iter.Seq2[E, error], out chan<- E, errs chan<- error) {
	for e, err := range events {
		if err != nil {
			errs <- err
			return
		}
		select {
		case out <- e:
		case <-ctx.Done():
			errs <- ctx.Err()
			return
		}
	}
	errs <- errEventsEnded
}

// matchDownload settles the outcome of the first download seen on either
// subscription, identified by its GUID.
func matchDownload(ctx context.Context, begins <-chan browser.EventDownloadWillBegin, progress <-chan browser.EventDownloadProgress, errs <-chan error) downloadOutcome {
	var m downloadMatch
	// grace starts once the download completed without its name.
	var grace <-chan time.Time
	var graceTimer *time.Timer
	defer func() {
		if graceTimer != nil {
			graceTimer.Stop()
		}
	}()
	for {
		select {
		case e := <-begins:
			if m.begin(e) {
				return m.out
			}
		case e := <-progress:
			settled, awaitName := m.progress(e)
			if settled {
				return m.out
			}
			if awaitName && graceTimer == nil {
				graceTimer = time.NewTimer(willBeginGrace)
				grace = graceTimer.C
			}
		case <-grace:
			return m.out
		case err := <-errs:
			if !m.completed {
				m.out.err = err
			}
			return m.out
		case <-ctx.Done():
			m.out.err = ctx.Err()
			return m.out
		}
	}
}

// downloadMatch is what matchDownload knows so far about the download it
// follows: the first GUID either subscription reported.
type downloadMatch struct {
	out       downloadOutcome
	named     bool // the will-begin event for out.guid arrived
	completed bool // the download finished; only its name may be missing
}

// follows reports whether guid is the followed download, adopting it when
// none is followed yet.
func (m *downloadMatch) follows(guid string) bool {
	if m.out.guid == "" {
		m.out.guid = guid
	}
	return guid == m.out.guid
}

// begin records a will-begin event and reports whether the outcome is
// settled: the download had already completed and only lacked its name.
func (m *downloadMatch) begin(e browser.EventDownloadWillBegin) bool {
	if !m.follows(e.GUID) || m.named {
		return false
	}
	m.out.suggested, m.named = e.SuggestedFilename, true
	return m.completed
}

// progress records a progress event. settled means the outcome is final;
// awaitName means the download completed before its name arrived.
func (m *downloadMatch) progress(e browser.EventDownloadProgress) (settled, awaitName bool) {
	if !m.follows(e.GUID) {
		return false, false
	}
	switch e.State {
	case browser.DownloadProgressStateCompleted:
		m.completed = true
		return m.named, !m.named
	case browser.DownloadProgressStateCanceled:
		m.out.err = errDownloadCanceled
		return true, false
	case browser.DownloadProgressStateInProgress:
	}
	return false, false
}

// downloadFinalName picks the deterministic base name for a completed
// download: the suggested filename from the will-begin event, falling back to
// the GUID when the browser did not provide one. filepath.Base defends against
// a server-suggested name containing path separators.
func downloadFinalName(guid, suggested string) string {
	if suggested == "" {
		suggested = guid
	}
	final := filepath.Base(suggested)
	if final == "." || final == string(filepath.Separator) || final == "" {
		final = guid
	}
	return final
}
