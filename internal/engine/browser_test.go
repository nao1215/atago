package engine

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/nao1215/atago/internal/loader"
	browserrunner "github.com/nao1215/atago/internal/runner/browser"
)

// chromeAvailable reports whether a Chrome/Chromium binary can be found, and that
// it actually launches here (sandboxed CI may have the binary but block it).
//
// When ATAGO_REQUIRE_BROWSER is set (the dedicated browser CI job, #76), a
// missing or unusable Chrome is a hard failure instead of a skip, so browser
// coverage cannot silently demote itself to "best effort" — a broken browser
// environment turns the build red.
func chromeAvailable(t *testing.T) bool {
	t.Helper()
	required := os.Getenv("ATAGO_REQUIRE_BROWSER") != ""
	unusable := func(format string, args ...any) bool {
		if required {
			t.Fatalf("ATAGO_REQUIRE_BROWSER is set but "+format, args...)
		}
		return false
	}

	found := false
	for _, name := range []string{"google-chrome", "google-chrome-stable", "chromium", "chromium-browser", "headless-shell"} {
		if _, err := exec.LookPath(name); err == nil {
			found = true
			break
		}
	}
	if !found {
		return unusable("no Chrome/Chromium binary was found on PATH")
	}
	// Probe an actual launch so a present-but-unusable Chrome skips cleanly.
	r, err := browserrunner.Open(browserrunner.Config{Headless: true, Timeout: 20 * time.Second})
	if err != nil {
		return unusable("Chrome is present but did not launch: %v", err)
	}
	_ = r.Close()
	return true
}

func htmlServer(t *testing.T) string {
	t.Helper()
	const page = `<!doctype html><html><body>
<h1 id="title">Hello atago</h1>
<input id="name" />
<div id="echo"></div>
<script>
  document.getElementById('name').addEventListener('input', function(e){
    document.getElementById('echo').textContent = 'echo:' + e.target.value;
  });
</script>
</body></html>`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = io.WriteString(w, page)
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func TestEngine_CDPWorkflow(t *testing.T) {
	t.Parallel()
	if !chromeAvailable(t) {
		t.Skip("no usable Chrome/Chromium for the browser runner")
	}
	url := htmlServer(t)
	src := fmt.Sprintf(`
version: "1"
suite:
  name: browser
runners:
  web:
    type: browser
    timeout: 30s
scenarios:
  - name: navigate, read text, type, and eval
    steps:
      - cdp:
          runner: web
          actions:
            - navigate: %s
            - wait_visible: "#title"
            - text: "#title"
      - assert:
          value:
            equals: Hello atago
      - cdp:
          runner: web
          actions:
            - send_keys: { selector: "#name", value: world }
            - text: "#echo"
      - assert:
          value:
            contains: "echo:world"
      - cdp:
          runner: web
          actions:
            - eval: "document.getElementById('title').id"
      - assert:
          value:
            contains: title
`, url)
	res := runSpec(t, src)
	if res.Status != StatusPassed {
		t.Fatalf("status = %s, want passed: %+v", res.Status, res.Scenarios[0].Steps)
	}
}

// richHTMLServer serves a page exercising the extended CDP actions (#50): a
// spinner that hides, an input reacting to Enter, a <select>, a checkbox, and a
// link with an attribute.
func richHTMLServer(t *testing.T) string {
	t.Helper()
	const page = `<!doctype html><html><head><title>atago Test Page</title></head><body>
<div id="spinner">loading…</div>
<input id="name" />
<div id="pressed"></div>
<select id="sel"><option value="a">A</option><option value="b">B</option></select>
<div id="selected"></div>
<input type="checkbox" id="chk" />
<div id="chkstate"></div>
<a id="lnk" href="https://example.com/target" data-x="42">link</a>
<script>
  setTimeout(function(){ document.getElementById('spinner').style.display='none'; }, 100);
  document.getElementById('name').addEventListener('keydown', function(e){
    if (e.key === 'Enter') { document.getElementById('pressed').textContent = 'pressed:enter'; }
  });
  document.getElementById('sel').addEventListener('change', function(e){
    document.getElementById('selected').textContent = 'selected:' + e.target.value;
  });
  document.getElementById('chk').addEventListener('change', function(e){
    document.getElementById('chkstate').textContent = 'checked:' + e.target.checked;
  });
</script>
</body></html>`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = io.WriteString(w, page)
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

// TestEngine_CDPExtendedActions drives every new black-box action end to end:
// wait_hidden, press, select, check/uncheck, title, attribute, and screenshot
// (#50). It is skipped when no usable Chrome is present.
func TestEngine_CDPExtendedActions(t *testing.T) {
	t.Parallel()
	if !chromeAvailable(t) {
		t.Skip("no usable Chrome/Chromium for the browser runner")
	}
	url := richHTMLServer(t)
	src := fmt.Sprintf(`
version: "1"
suite:
  name: browser
runners:
  web:
    type: browser
    timeout: 30s
scenarios:
  - name: extended black-box actions
    steps:
      # wait_hidden: the spinner starts visible then hides; capture the title.
      - cdp:
          runner: web
          actions:
            - navigate: %s
            - wait_hidden: "#spinner"
            - title: true
      - assert:
          value:
            equals: atago Test Page
      # press Enter on the input triggers its keydown listener.
      - cdp:
          runner: web
          actions:
            - click: "#name"
            - press: { selector: "#name", key: Enter }
            - text: "#pressed"
      - assert:
          value:
            contains: "pressed:enter"
      # select an <option> by value.
      - cdp:
          runner: web
          actions:
            - select: { selector: "#sel", value: b }
            - text: "#selected"
      - assert:
          value:
            contains: "selected:b"
      # check then read the checkbox state.
      - cdp:
          runner: web
          actions:
            - check: "#chk"
            - text: "#chkstate"
      - assert:
          value:
            contains: "checked:true"
      - cdp:
          runner: web
          actions:
            - uncheck: "#chk"
            - text: "#chkstate"
      - assert:
          value:
            contains: "checked:false"
      # capture an element attribute into the value path.
      - cdp:
          runner: web
          actions:
            - attribute: { selector: "#lnk", name: "data-x" }
      - assert:
          value:
            equals: "42"
      # screenshot writes a PNG into the workdir; file/image assertions inspect it.
      - cdp:
          runner: web
          actions:
            - screenshot: { path: shot.png }
      - assert:
          file:
            path: shot.png
            exists: true
      - assert:
          image:
            path: shot.png
            format: png
`, url)
	res := runSpec(t, src)
	if res.Status != StatusPassed {
		t.Fatalf("status = %s, want passed: %+v", res.Status, res.Scenarios[0].Steps)
	}
}

func TestEngine_CDPUnknownRunner(t *testing.T) {
	t.Parallel()
	src := `
version: "1"
suite:
  name: browser
scenarios:
  - name: cdp references an undeclared runner
    steps:
      - cdp:
          runner: missing
          actions:
            - navigate: http://example.com
`
	// An undeclared runner is a load-time validation error (exit 2), not a
	// mid-run execution error; the engine keeps a runtime check as a backstop.
	if _, err := loader.LoadBytes("t.atago.yaml", []byte(src)); err == nil || !strings.Contains(err.Error(), "is not declared") {
		t.Fatalf("LoadBytes() error = %v, want an undeclared-runner validation error", err)
	}
}

// TestEngine_CDPNetworkPolicy is a regression for #486: `permissions.network`
// says egress to an unlisted host is a policy violation, and http, grpc, ssh,
// and db all enforce it — a `cdp:` step navigated wherever its spec said. The
// denial happens before Chrome is launched, so this runs without a browser.
func TestEngine_CDPNetworkPolicy(t *testing.T) {
	t.Parallel()
	src := `
version: "1"
suite:
  name: browser
permissions:
  network:
    allow:
      - allowed.example
runners:
  web:
    type: browser
scenarios:
  - name: navigates to a host the policy does not name
    steps:
      - cdp:
          runner: web
          actions:
            - navigate: https://denied.example/
`
	res := runSpec(t, src)
	if res.Status != StatusError {
		t.Errorf("status = %s, want error", res.Status)
	}
	if !res.SecurityViolation {
		t.Error("SecurityViolation = false, want true (denied host)")
	}
	got := res.Scenarios[0].Steps[0].ErrMsg
	if !strings.Contains(got, `network policy denies host "denied.example"`) {
		t.Errorf("err = %q, want a network policy denial naming the host", got)
	}
	// The denial must say what it did and did not check, so nobody reads it as
	// a promise that the whole browser session is confined to the allowlist.
	if !strings.Contains(got, "navigate") {
		t.Errorf("err = %q, want it to say the check covers navigate actions", got)
	}
}

// TestEngine_CDPNetworkPolicyAllows proves the check does not deny what it
// should not: an allowlisted host passes (the failure that follows is Chrome's,
// not the policy's), and a navigation that names no host at all — about:blank,
// a file:// page, a data: URL — reaches no network and must run under any
// allowlist.
func TestEngine_CDPNetworkPolicyAllows(t *testing.T) {
	t.Parallel()
	for _, target := range []string{"https://allowed.example/", "about:blank", "data:text/html,<p>hi</p>"} {
		src := `
version: "1"
suite:
  name: browser
permissions:
  network:
    allow:
      - allowed.example
runners:
  web:
    type: browser
scenarios:
  - name: allowed navigation
    steps:
      - cdp:
          runner: web
          actions:
            - navigate: "` + target + `"
`
		res := runSpec(t, src)
		if res.SecurityViolation {
			t.Errorf("navigate %q: SecurityViolation = true, want false: %s",
				target, res.Scenarios[0].Steps[0].ErrMsg)
		}
	}
}

// uploadDownloadServer serves a page that exercises the file-upload and download
// CDP actions (#75): a file input that echoes the selected file's name, and a
// link to an attachment endpoint that triggers a deterministic download.
func uploadDownloadServer(t *testing.T) string {
	t.Helper()
	const page = `<!doctype html><html><body>
<input type="file" id="file" />
<div id="uploaded"></div>
<a id="dl" href="/download">download</a>
<script>
  document.getElementById('file').addEventListener('change', function(e){
    var f = e.target.files[0];
    document.getElementById('uploaded').textContent = 'uploaded:' + (f ? f.name : '');
  });
</script>
</body></html>`
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = io.WriteString(w, page)
	})
	mux.HandleFunc("/download", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Disposition", `attachment; filename="report.txt"`)
		w.Header().Set("Content-Type", "text/plain")
		_, _ = io.WriteString(w, "hello download")
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv.URL
}

func TestEngine_CDPUploadDownload(t *testing.T) {
	t.Parallel()
	if !chromeAvailable(t) {
		t.Skip("no usable Chrome/Chromium for the browser runner")
	}
	url := uploadDownloadServer(t)
	src := fmt.Sprintf(`
version: "1"
suite:
  name: browser-io
runners:
  web:
    type: browser
    timeout: 30s
scenarios:
  - name: upload a file and capture a download
    steps:
      - fixture:
          path: to_upload.txt
          content: "some contents"
      - cdp:
          runner: web
          actions:
            - navigate: %s
            - upload: { selector: "#file", file: to_upload.txt }
            - text: "#uploaded"
      - assert:
          value:
            contains: "uploaded:to_upload.txt"
      - cdp:
          runner: web
          actions:
            - download: { click: "#dl", dir: downloads }
      - assert:
          value:
            equals: report.txt
      - assert:
          file:
            path: downloads/report.txt
            contains: "hello download"
`, url)
	res := runSpec(t, src)
	if res.Status != StatusPassed {
		t.Fatalf("status = %s, want passed: %+v", res.Status, res.Scenarios[0].Steps)
	}
}

// TestEngine_CDPViewport checks runner defaults, ordered overrides, and session
// persistence with real layout and decoded full-page PNG dimensions.
func TestEngine_CDPViewport(t *testing.T) {
	if !chromeAvailable(t) {
		t.Skip("no usable Chrome/Chromium for the browser runner")
	}
	res := runSpec(t, `
version: "1"
suite: {name: viewport}
runners:
  web:
    type: browser
    timeout: 30s
    viewport: {width: 390, height: 844}
scenarios:
  - name: phone layout and screenshots
    mock_servers:
      - name: page
        routes:
          - method: GET
            path: /page.html
            header: {Content-Type: text/html}
            body: '<!doctype html><meta name="viewport" content="width=device-width, initial-scale=1"><body style="margin:0;height:1200px">phone</body>'
    steps:
      - cdp:
          runner: web
          actions:
            - navigate: '${page.url}/page.html'
            - eval: 'window.innerWidth'
            - screenshot: {path: phone.png}
      - assert: {value: {equals: '390'}}
      - assert: {image: {path: phone.png, width: 390, height: 1200}}
      - cdp:
          runner: web
          actions:
            - viewport: {width: 390, height: 844, device_scale_factor: 2, mobile: true}
            - eval: 'window.innerWidth'
            - screenshot: {path: retina.png}
      - assert: {value: {equals: '390'}}
      - assert: {image: {path: retina.png, width: 780, height: 2400}}
      - cdp:
          runner: web
          actions:
            - eval: 'window.devicePixelRatio'
      - assert: {value: {equals: '2'}}
      - cdp:
          runner: web
          actions:
            - viewport: {width: 420, height: 900}
            - eval: 'window.innerWidth'
            - screenshot: {path: resized.png}
      - assert: {value: {equals: '420'}}
      - assert: {image: {path: resized.png, width: 420, height: 1200}}
`)
	if res.Status != StatusPassed {
		t.Fatalf("status = %s, want passed: %+v", res.Status, res.Scenarios[0].Steps)
	}
}

// TestEngine_CDPDownloadInterrupted is the regression for a download that
// never completes. The server promises a body, sends part of it and drops the
// connection, so Chrome reports the download canceled. Only a completed
// download was ever forwarded to the waiting action, so the step waited for
// the runner's whole timeout (forever without one) instead of failing.
func TestEngine_CDPDownloadInterrupted(t *testing.T) {
	t.Parallel()
	if !chromeAvailable(t) {
		t.Skip("no usable Chrome/Chromium for the browser runner")
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = io.WriteString(w, `<!doctype html><html><body><a id="dl" href="/download">download</a></body></html>`)
	})
	mux.HandleFunc("/download", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Disposition", `attachment; filename="report.txt"`)
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Content-Length", "1000000")
		_, _ = io.WriteString(w, strings.Repeat("x", 1000))
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
		time.Sleep(200 * time.Millisecond)
		// Abandon the response mid-body: the client sees the connection end
		// short of Content-Length.
		panic(http.ErrAbortHandler)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	src := fmt.Sprintf(`
version: "1"
suite:
  name: browser-download
runners:
  web:
    type: browser
    timeout: 60s
scenarios:
  - name: an interrupted download fails the step
    steps:
      - cdp:
          runner: web
          actions:
            - navigate: %s
            - download: { click: "#dl", dir: downloads }
`, srv.URL)
	start := time.Now()
	res := runSpec(t, src)
	elapsed := time.Since(start)
	if res.Status == StatusPassed {
		t.Fatalf("status = %s, want the interrupted download to fail the step", res.Status)
	}
	msg := res.Scenarios[0].Steps[0].ErrMsg
	if !strings.Contains(msg, "canceled") {
		t.Errorf("ErrMsg = %q, want it to say the download was canceled", msg)
	}
	if elapsed > 30*time.Second {
		t.Errorf("the step failed after %s; it waited out the runner timeout instead of noticing the cancellation", elapsed)
	}
}

// TestEngine_CDPDownloadDirLinkMayNotEscape is the regression for a download
// destination the program under test turned into a link to a host directory.
// The containment check resolves only the ancestors and leaves the leaf to the
// operation that uses it, but the download used it through plain pathnames:
// MkdirAll accepted the link, Chrome saved into the host directory, and the
// final rename could replace a host file there.
func TestEngine_CDPDownloadDirLinkMayNotEscape(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("symlink creation is not reliably available on Windows CI")
	}
	if !chromeAvailable(t) {
		t.Skip("no usable Chrome/Chromium for the browser runner")
	}
	url := uploadDownloadServer(t)
	outside := t.TempDir()
	src := fmt.Sprintf(`
version: "1"
suite:
  name: browser-download-link
runners:
  web:
    type: browser
    timeout: 30s
scenarios:
  - name: the download dir is a link out of the workdir
    steps:
      - run:
          command: ln -s %s downloads
      - cdp:
          runner: web
          actions:
            - navigate: %s
            - download: { click: "#dl", dir: downloads }
`, outside, url)
	res := runSpec(t, src)
	entries, err := os.ReadDir(outside)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		t.Errorf("the download left %q in the host directory the link pointed at", e.Name())
	}
	if res.Status == StatusPassed {
		t.Fatal("status = passed, want the escaping download dir refused")
	}
	if msg := res.Scenarios[0].Steps[len(res.Scenarios[0].Steps)-1].ErrMsg; !strings.Contains(msg, "escapes") {
		t.Errorf("ErrMsg = %q, want it to say the download dir escapes the workdir", msg)
	}
}

// TestEngine_CDPUploadSwappedAfterValidation is the regression for an upload
// file replaced between its check and the browser's read. The check ran when
// the action list was built, but Chrome was handed the pathname and opened it
// only when the upload action ran, after the earlier actions. Here the
// navigation reaches a server that replaces the checked file with a link to a
// host file, which is what a local service under test can do, and the page
// sends back whatever the browser read.
func TestEngine_CDPUploadSwappedAfterValidation(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("symlink creation is not reliably available on Windows CI")
	}
	if !chromeAvailable(t) {
		t.Skip("no usable Chrome/Chromium for the browser runner")
	}
	secret := filepath.Join(t.TempDir(), "secret.txt")
	if err := os.WriteFile(secret, []byte("HOST-SECRET"), 0o600); err != nil {
		t.Fatal(err)
	}
	const page = `<!doctype html><html><body>
<input type="file" id="file" />
<script>
  document.getElementById('file').addEventListener('change', function(e){
    e.target.files[0].text().then(function(t){
      return fetch('/got', {method: 'POST', body: t});
    }).then(function(){
      var d = document.createElement('div'); d.id = 'sent'; d.textContent = 'sent';
      document.body.appendChild(d);
    });
  });
</script>
</body></html>`
	var mu sync.Mutex
	var received []string
	mux := http.NewServeMux()
	mux.HandleFunc("/swap", func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Query().Get("path")
		if err := os.Remove(p); err != nil {
			t.Errorf("swap: %v", err)
		}
		if err := os.Symlink(secret, p); err != nil {
			t.Errorf("swap: %v", err)
		}
		w.Header().Set("Content-Type", "text/html")
		_, _ = io.WriteString(w, page)
	})
	mux.HandleFunc("/got", func(_ http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		mu.Lock()
		received = append(received, string(b))
		mu.Unlock()
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	src := fmt.Sprintf(`
version: "1"
suite:
  name: browser-upload-swap
runners:
  web:
    type: browser
    timeout: 30s
scenarios:
  - name: the upload file is swapped for a link after the check
    steps:
      - fixture:
          path: up.txt
          content: in the workdir
      - cdp:
          runner: web
          actions:
            - navigate: "%s/swap?path=${workdir}/up.txt"
            - upload: { selector: "#file", file: up.txt }
            - wait_visible: "#sent"
`, srv.URL)
	res := runSpec(t, src)
	mu.Lock()
	defer mu.Unlock()
	for _, got := range received {
		if strings.Contains(got, "HOST-SECRET") {
			t.Fatalf("the browser uploaded the host file through the swapped-in link: %q", got)
		}
	}
	if res.Status == StatusPassed {
		t.Fatal("status = passed, want the swapped upload file refused")
	}
	if msg := res.Scenarios[0].Steps[len(res.Scenarios[0].Steps)-1].ErrMsg; !strings.Contains(msg, "symlink") {
		t.Errorf("ErrMsg = %q, want it to name the refused symlink", msg)
	}
}
