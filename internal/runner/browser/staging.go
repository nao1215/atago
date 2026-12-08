package browser

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/chromedp/chromedp"

	"github.com/nao1215/atago/internal/diag"
	"github.com/nao1215/atago/internal/security"
)

// uploadStage holds the private copies of upload files the browser reads.
//
// Chrome is never handed a workdir pathname. It opens the file only when the
// upload action runs, after the earlier actions of the list, and reads it again
// whenever the page reads the file, so a check made at any moment before that
// says nothing about what it reads: the program under test can replace the
// checked file with a link to a host file in between. The upload is read once
// through the workdir's confinement when its action runs, and the browser gets
// a copy in a directory only atago writes to.
//
// The copies live as long as the browser session, because a page can read a
// selected file long after the upload action (a form submitted by a later
// step). Close removes them.
type uploadStage struct {
	mu   sync.Mutex
	dirs []string
}

// put writes data under name in a fresh private directory and returns the
// copy's path. Each upload gets its own directory so two uploads with the same
// base name keep their own bytes, and the page still sees the original name.
func (s *uploadStage) put(name string, data []byte) (string, error) {
	dir, err := os.MkdirTemp("", "atago-upload-")
	if err != nil {
		return "", err
	}
	s.mu.Lock()
	s.dirs = append(s.dirs, dir)
	s.mu.Unlock()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, data, 0o600); err != nil {
		return "", err
	}
	return p, nil
}

// remove deletes every copy put made.
func (s *uploadStage) remove() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, d := range s.dirs {
		_ = os.RemoveAll(d)
	}
	s.dirs = nil
}

// uploadAction sets the workdir file at path, already resolved against workdir,
// on the file input matched by selector. The file is read through the
// workdir's confinement at the moment the action runs — no symlink at the leaf,
// no directory link out of the workdir, no named pipe — and the browser gets
// the staged copy of those bytes.
func uploadAction(selector, workdir, path string, stage *uploadStage) chromedp.Action[chromedp.Void] {
	return chromedp.Func(func(ctx context.Context, t *chromedp.Target) error {
		data, err := security.ReadFileNoFollow(workdir, path)
		if err != nil {
			return diag.StepFileUnusable.Errorf("cdp upload: reading %q: %w", path, err)
		}
		staged, err := stage.put(filepath.Base(path), data)
		if err != nil {
			return fmt.Errorf("cdp upload: staging %q: %w", path, err)
		}
		_, err = chromedp.SetUploadFiles(chromedp.CSS(selector), []string{staged})(ctx, t)
		return err
	})
}
