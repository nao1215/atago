package browser

import (
	"context"
	"errors"
	"iter"
	"testing"
	"time"

	"github.com/chromedp/cdproto/browser"
)

// scripted yields the given events in order, then an optional error, then
// blocks until ctx ends, which is how a live subscription with nothing more
// to say behaves.
func scripted[E any](ctx context.Context, events []E, end error) iter.Seq2[E, error] {
	return func(yield func(E, error) bool) {
		var zero E
		for _, e := range events {
			if !yield(e, nil) {
				return
			}
		}
		if end != nil {
			yield(zero, end)
			return
		}
		<-ctx.Done()
		yield(zero, ctx.Err())
	}
}

// outcomeWithin reads the one outcome watchDownload delivers, failing the test
// when none arrives in time: a pending download nobody reports on is the
// hang this guards against.
func outcomeWithin(t *testing.T, ch <-chan downloadOutcome) downloadOutcome {
	t.Helper()
	select {
	case out := <-ch:
		return out
	case <-time.After(5 * time.Second):
		t.Fatal("watchDownload delivered no outcome within 5s")
		return downloadOutcome{}
	}
}

func TestWatchDownload(t *testing.T) {
	t.Parallel()
	begin := func(guid, name string) browser.EventDownloadWillBegin {
		return browser.EventDownloadWillBegin{GUID: guid, SuggestedFilename: name}
	}
	state := func(guid string, s browser.DownloadProgressState) browser.EventDownloadProgress {
		return browser.EventDownloadProgress{GUID: guid, State: s}
	}
	broken := errors.New("decoding Browser.downloadProgress: bad payload")
	tests := []struct {
		name      string
		begins    []browser.EventDownloadWillBegin
		progress  []browser.EventDownloadProgress
		endProg   error
		wantGUID  string
		wantName  string
		wantError error
	}{
		{
			name:     "completed with its suggested name",
			begins:   []browser.EventDownloadWillBegin{begin("g1", "report.txt")},
			progress: []browser.EventDownloadProgress{state("g1", browser.DownloadProgressStateInProgress), state("g1", browser.DownloadProgressStateCompleted)},
			wantGUID: "g1", wantName: "report.txt",
		},
		{
			name:      "canceled is an error, not a wait",
			begins:    []browser.EventDownloadWillBegin{begin("g1", "report.txt")},
			progress:  []browser.EventDownloadProgress{state("g1", browser.DownloadProgressStateInProgress), state("g1", browser.DownloadProgressStateCanceled)},
			wantGUID:  "g1",
			wantError: errDownloadCanceled,
		},
		{
			name:      "a failed subscription ends the wait",
			begins:    []browser.EventDownloadWillBegin{begin("g1", "report.txt")},
			progress:  []browser.EventDownloadProgress{state("g1", browser.DownloadProgressStateInProgress)},
			endProg:   broken,
			wantGUID:  "g1",
			wantError: broken,
		},
		{
			name:      "a subscription that stops ends the wait",
			begins:    []browser.EventDownloadWillBegin{begin("g1", "report.txt")},
			progress:  []browser.EventDownloadProgress{state("g1", browser.DownloadProgressStateInProgress)},
			endProg:   errEventsEnded,
			wantGUID:  "g1",
			wantError: errEventsEnded,
		},
		{
			name:     "another download's events do not settle this one",
			begins:   []browser.EventDownloadWillBegin{begin("g1", "report.txt")},
			progress: []browser.EventDownloadProgress{state("g1", browser.DownloadProgressStateInProgress), state("g2", browser.DownloadProgressStateCanceled), state("g1", browser.DownloadProgressStateCompleted)},
			wantGUID: "g1", wantName: "report.txt",
		},
		{
			name:     "no will-begin falls back to the GUID after the grace",
			progress: []browser.EventDownloadProgress{state("g1", browser.DownloadProgressStateCompleted)},
			wantGUID: "g1",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			out := outcomeWithin(t, watchDownload(ctx, scripted(ctx, tt.begins, nil), scripted(ctx, tt.progress, tt.endProg)))
			if tt.wantError != nil {
				if !errors.Is(out.err, tt.wantError) {
					t.Fatalf("outcome = %+v, want error %v", out, tt.wantError)
				}
				return
			}
			if out.err != nil || out.guid != tt.wantGUID || out.suggested != tt.wantName {
				t.Errorf("outcome = %+v, want guid %q name %q", out, tt.wantGUID, tt.wantName)
			}
		})
	}
}

// TestWatchDownload_EndsWithItsContext proves the wait also gives up when the
// step's context ends, with nothing reported by the browser at all.
func TestWatchDownload_EndsWithItsContext(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(context.Background())
	ch := watchDownload(ctx,
		scripted[browser.EventDownloadWillBegin](ctx, nil, nil),
		scripted[browser.EventDownloadProgress](ctx, nil, nil))
	cancel()
	if out := outcomeWithin(t, ch); !errors.Is(out.err, context.Canceled) {
		t.Errorf("outcome = %+v, want the cancellation", out)
	}
}

func TestDownloadFinalName(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct{ guid, suggested, want string }{
		{"g1", "report.txt", "report.txt"},
		{"g1", "", "g1"},
		{"g1", "../../etc/passwd", "passwd"},
		{"g1", "/", "g1"},
	} {
		if got := downloadFinalName(tt.guid, tt.suggested); got != tt.want {
			t.Errorf("downloadFinalName(%q, %q) = %q, want %q", tt.guid, tt.suggested, got, tt.want)
		}
	}
}
