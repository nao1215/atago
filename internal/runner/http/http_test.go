package http

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/nao1215/atago/internal/security"
	"github.com/nao1215/atago/internal/security/securitytest"
	"github.com/nao1215/atago/internal/spec"
)

func TestRunner_Do_GET(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Trace", "abc123")
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, `{"hello":"world"}`)
	}))
	defer srv.Close()

	r := New(Config{BaseURL: srv.URL})
	res, err := r.Do(context.Background(), &spec.HTTP{Method: "GET", Path: "/greet"})
	if err != nil {
		t.Fatalf("Do() error = %v", err)
	}
	if !res.IsHTTP {
		t.Error("IsHTTP = false, want true")
	}
	if res.StatusCode != http.StatusOK {
		t.Errorf("status = %d, want 200", res.StatusCode)
	}
	if got := res.Header.Get("X-Trace"); got != "abc123" {
		t.Errorf("X-Trace = %q, want abc123", got)
	}
	if string(res.Body) != `{"hello":"world"}` {
		t.Errorf("body = %q", res.Body)
	}
}

func TestRunner_Do_POSTJSONBody(t *testing.T) {
	t.Parallel()
	var gotBody map[string]any
	var gotContentType string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotContentType = r.Header.Get("Content-Type")
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		w.WriteHeader(http.StatusCreated)
	}))
	defer srv.Close()

	r := New(Config{BaseURL: srv.URL})
	res, err := r.Do(context.Background(), &spec.HTTP{
		Method: "POST",
		Path:   "/users",
		JSON:   map[string]any{"name": "Alice"},
	})
	if err != nil {
		t.Fatalf("Do() error = %v", err)
	}
	if res.StatusCode != http.StatusCreated {
		t.Errorf("status = %d, want 201", res.StatusCode)
	}
	if gotContentType != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", gotContentType)
	}
	if gotBody["name"] != "Alice" {
		t.Errorf("server received body %v, want name=Alice", gotBody)
	}
}

// TestRunner_Do_RawStringBody: `body:` sends the string verbatim with a
// text/plain default Content-Type — the shape of text-first APIs (metrics
// exposition, message publishing, paste endpoints).
func TestRunner_Do_RawStringBody(t *testing.T) {
	t.Parallel()
	var gotBody, gotCT string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
		gotCT = r.Header.Get("Content-Type")
		w.WriteHeader(http.StatusAccepted)
	}))
	defer srv.Close()

	r := New(Config{BaseURL: srv.URL})
	res, err := r.Do(context.Background(), &spec.HTTP{
		Method: "POST",
		Path:   "/metrics/job/atago",
		Body:   "some_metric 3.14\n",
	})
	if err != nil {
		t.Fatalf("Do() error = %v", err)
	}
	if res.StatusCode != http.StatusAccepted {
		t.Errorf("status = %d, want 202", res.StatusCode)
	}
	if gotBody != "some_metric 3.14\n" {
		t.Errorf("server received body %q, want the raw string verbatim", gotBody)
	}
	if gotCT != "text/plain; charset=utf-8" {
		t.Errorf("Content-Type = %q, want the text/plain default", gotCT)
	}
}

// TestRunner_Do_RawBodyHeaderOverride: an explicit Content-Type header wins
// over the text/plain default, exactly like the json default.
func TestRunner_Do_RawBodyHeaderOverride(t *testing.T) {
	t.Parallel()
	var gotCT string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotCT = r.Header.Get("Content-Type")
	}))
	defer srv.Close()

	r := New(Config{BaseURL: srv.URL})
	if _, err := r.Do(context.Background(), &spec.HTTP{
		Method: "POST",
		Path:   "/upload",
		Header: map[string]string{"Content-Type": "application/x-ndjson"},
		Body:   `{"a":1}` + "\n" + `{"a":2}`,
	}); err != nil {
		t.Fatalf("Do() error = %v", err)
	}
	if gotCT != "application/x-ndjson" {
		t.Errorf("Content-Type = %q, explicit header should win", gotCT)
	}
}

func TestRunner_Do_ExplicitHeaderOverridesContentType(t *testing.T) {
	t.Parallel()
	var gotCT, gotAuth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotCT = r.Header.Get("Content-Type")
		gotAuth = r.Header.Get("Authorization")
	}))
	defer srv.Close()

	r := New(Config{BaseURL: srv.URL})
	_, err := r.Do(context.Background(), &spec.HTTP{
		Method: "POST",
		Path:   "/x",
		Header: map[string]string{"Content-Type": "application/vnd.api+json", "Authorization": "Bearer t"},
		JSON:   map[string]any{"a": 1},
	})
	if err != nil {
		t.Fatalf("Do() error = %v", err)
	}
	if gotCT != "application/vnd.api+json" {
		t.Errorf("Content-Type = %q, explicit header should win", gotCT)
	}
	if gotAuth != "Bearer t" {
		t.Errorf("Authorization = %q, want Bearer t", gotAuth)
	}
}

func TestRunner_Do_AbsolutePathIgnoresBaseURL(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusTeapot)
	}))
	defer srv.Close()

	r := New(Config{BaseURL: "http://unused.example.com"})
	res, err := r.Do(context.Background(), &spec.HTTP{Method: "GET", Path: srv.URL + "/abs"})
	if err != nil {
		t.Fatalf("Do() error = %v", err)
	}
	if res.StatusCode != http.StatusTeapot {
		t.Errorf("status = %d, want 418 (absolute path should hit the test server)", res.StatusCode)
	}
}

func TestRunner_Do_RelativePathWithoutBaseURL(t *testing.T) {
	t.Parallel()
	r := New(Config{})
	_, err := r.Do(context.Background(), &spec.HTTP{Method: "GET", Path: "/x"})
	if err == nil {
		t.Fatal("Do() error = nil, want error for relative path with no base_url")
	}
}

func TestRunner_Do_NetworkPolicyDenies(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	r := New(Config{BaseURL: srv.URL, Allow: []string{"api.allowed.example"}})
	_, err := r.Do(context.Background(), &spec.HTTP{Method: "GET", Path: "/x"})
	if err == nil {
		t.Fatal("Do() error = nil, want PolicyError")
	}
	var pe *security.PolicyError
	if !errors.As(err, &pe) {
		t.Fatalf("error = %T (%v), want *security.PolicyError", err, err)
	}
}

// TestNew_DoesNotShareTheDefaultTransport pins that the runner keeps its own
// connection pool. httptest.Server.Close closes the idle connections of
// http.DefaultTransport, and so can any library in the process, which broke a
// request another scenario was about to send on a reused connection
// ("CloseIdleConnections called").
func TestNew_DoesNotShareTheDefaultTransport(t *testing.T) {
	t.Parallel()
	r := New(Config{})
	if r.client.Transport == nil || r.client.Transport == http.DefaultTransport {
		t.Fatal("the runner uses http.DefaultTransport, whose idle connections anything in the process may close")
	}
	if r.client.Transport != New(Config{}).client.Transport {
		t.Error("each runner has its own transport; they should share one pool so connections are reused across steps")
	}
}

func TestRunner_Do_NetworkPolicyAllowsListedHost(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	// 127.0.0.1 is the httptest host; allow both the bare host and host:port form.
	r := New(Config{BaseURL: srv.URL, Allow: []string{"127.0.0.1"}})
	res, err := r.Do(context.Background(), &spec.HTTP{Method: "GET", Path: "/x"})
	if err != nil {
		t.Fatalf("Do() error = %v, want allowed", err)
	}
	if res.StatusCode != http.StatusOK {
		t.Errorf("status = %d, want 200", res.StatusCode)
	}
}

// TestRunner_Do_RedirectToDeniedHostBlocked is a security regression: an allowed
// host must not be able to 3xx-redirect the client onto a denied host. The
// network allowlist has to be re-enforced on every redirect hop, or the egress
// restriction is silently bypassed.
func TestRunner_Do_RedirectToDeniedHostBlocked(t *testing.T) {
	t.Parallel()
	reachedDenied := false
	denied := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		reachedDenied = true
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("secret from denied host"))
	}))
	defer denied.Close()

	allowed := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, denied.URL, http.StatusFound)
	}))
	defer allowed.Close()

	// Allow only the allowed server's exact host:port; the denied server binds a
	// different loopback port, so it is not on the list.
	r := New(Config{BaseURL: allowed.URL, Allow: []string{strings.TrimPrefix(allowed.URL, "http://")}})
	_, err := r.Do(context.Background(), &spec.HTTP{Method: "GET", Path: "/"})
	if err == nil {
		t.Fatal("Do() error = nil, want the redirect to a denied host to be blocked")
	}
	var pe *security.PolicyError
	if !errors.As(err, &pe) {
		t.Fatalf("error = %T (%v), want *security.PolicyError", err, err)
	}
	if reachedDenied {
		t.Error("the denied host was reached: the network policy was bypassed via redirect")
	}
}

// TestRunner_Do_RedirectToAllowedHostFollowed proves the hop check does not
// break a legitimate redirect between two allowed endpoints.
func TestRunner_Do_RedirectToAllowedHostFollowed(t *testing.T) {
	t.Parallel()
	final := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/from" {
			http.Redirect(w, r, "/to", http.StatusFound)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("landed"))
	}))
	defer final.Close()

	r := New(Config{BaseURL: final.URL, Allow: []string{strings.TrimPrefix(final.URL, "http://")}})
	res, err := r.Do(context.Background(), &spec.HTTP{Method: "GET", Path: "/from"})
	if err != nil {
		t.Fatalf("Do() error = %v, want the same-host redirect to be followed", err)
	}
	if res.StatusCode != http.StatusOK || string(res.Body) != "landed" {
		t.Errorf("status=%d body=%q, want 200/landed", res.StatusCode, string(res.Body))
	}
}

func TestRunner_Do_TimeoutErrors(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		time.Sleep(200 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	r := New(Config{BaseURL: srv.URL, Timeout: 10 * time.Millisecond})
	if _, err := r.Do(context.Background(), &spec.HTTP{Method: "GET", Path: "/slow"}); err == nil {
		t.Fatal("Do() error = nil, want timeout error")
	}
}

// TestRunner_Do_DurationCoversTheBody is a regression: the duration stopped
// when the headers arrived, so a server that answered at once and streamed its
// body for seconds passed a short `duration: {lt: ...}`. The step lasts until
// the whole response is read.
func TestRunner_Do_DurationCoversTheBody(t *testing.T) {
	t.Parallel()
	const bodyDelay = 300 * time.Millisecond
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, "head ")
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
		time.Sleep(bodyDelay)
		_, _ = io.WriteString(w, "tail")
	}))
	defer srv.Close()

	r := New(Config{BaseURL: srv.URL})
	res, err := r.Do(context.Background(), &spec.HTTP{Method: "GET", Path: "/stream"})
	if err != nil {
		t.Fatalf("Do() error = %v", err)
	}
	if string(res.Body) != "head tail" {
		t.Fatalf("body = %q, want the whole stream", res.Body)
	}
	if res.Duration < bodyDelay {
		t.Errorf("Duration = %v, want at least %v: the body was still arriving", res.Duration, bodyDelay)
	}
}

func boolPtr(b bool) *bool { return &b }

// TestRunner_Do_MultipartUpload proves form fields and a workdir file arrive as
// one multipart/form-data request — the browser-style upload most self-hosted
// web apps expect.
func TestRunner_Do_MultipartUpload(t *testing.T) {
	t.Parallel()
	workdir := t.TempDir()
	if err := os.WriteFile(filepath.Join(workdir, "avatar.png"), []byte("\x89PNG-fake-bytes"), 0o600); err != nil {
		t.Fatal(err)
	}

	var gotField, gotFileName, gotFileBody, gotPartType string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Errorf("ParseMultipartForm: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		gotField = r.FormValue("title")
		f, hdr, err := r.FormFile("upload")
		if err != nil {
			t.Errorf("FormFile: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		defer func() { _ = f.Close() }()
		data, _ := io.ReadAll(f)
		gotFileName, gotFileBody = hdr.Filename, string(data)
		gotPartType = hdr.Header.Get("Content-Type")
		w.WriteHeader(http.StatusCreated)
	}))
	defer srv.Close()

	r := New(Config{BaseURL: srv.URL, Workdir: workdir})
	res, err := r.Do(context.Background(), &spec.HTTP{
		Method: "POST",
		Path:   "/upload",
		Form:   map[string]string{"title": "profile picture"},
		Files:  []spec.FilePart{{Field: "upload", Path: "avatar.png", ContentType: "image/png"}},
	})
	if err != nil {
		t.Fatalf("Do() error = %v", err)
	}
	if res.StatusCode != http.StatusCreated {
		t.Errorf("status = %d, want 201", res.StatusCode)
	}
	if gotField != "profile picture" {
		t.Errorf("form field = %q, want 'profile picture'", gotField)
	}
	if gotFileName != "avatar.png" {
		t.Errorf("file name = %q, want avatar.png", gotFileName)
	}
	if gotFileBody != "\x89PNG-fake-bytes" {
		t.Errorf("file body = %q", gotFileBody)
	}
	if gotPartType != "image/png" {
		t.Errorf("part Content-Type = %q, want image/png", gotPartType)
	}
}

// TestRunner_Do_FormURLEncoded proves form fields without files are sent as
// application/x-www-form-urlencoded.
func TestRunner_Do_FormURLEncoded(t *testing.T) {
	t.Parallel()
	var gotContentType, gotUser string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotContentType = r.Header.Get("Content-Type")
		_ = r.ParseForm()
		gotUser = r.PostFormValue("user")
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	r := New(Config{BaseURL: srv.URL, Workdir: t.TempDir()})
	if _, err := r.Do(context.Background(), &spec.HTTP{
		Method: "POST",
		Path:   "/login",
		Form:   map[string]string{"user": "alice"},
	}); err != nil {
		t.Fatalf("Do() error = %v", err)
	}
	if gotContentType != "application/x-www-form-urlencoded" {
		t.Errorf("Content-Type = %q, want urlencoded", gotContentType)
	}
	if gotUser != "alice" {
		t.Errorf("user = %q, want alice", gotUser)
	}
}

// TestRunner_Do_BodyFile streams a binary workdir file as the raw request body.
func TestRunner_Do_BodyFile(t *testing.T) {
	t.Parallel()
	workdir := t.TempDir()
	raw := []byte{0x00, 0x01, 0xFF, 0xFE, 'a', 't', 'a', 'g', 'o'}
	if err := os.WriteFile(filepath.Join(workdir, "blob.bin"), raw, 0o600); err != nil {
		t.Fatal(err)
	}

	var gotBody []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotBody, _ = io.ReadAll(r.Body)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	r := New(Config{BaseURL: srv.URL, Workdir: workdir})
	if _, err := r.Do(context.Background(), &spec.HTTP{Method: "PUT", Path: "/blob", BodyFile: "blob.bin"}); err != nil {
		t.Fatalf("Do() error = %v", err)
	}
	if !bytes.Equal(gotBody, raw) {
		t.Errorf("body = %v, want %v (binary must survive verbatim)", gotBody, raw)
	}
}

// TestRunner_Do_BodyFileEscapesWorkdir proves body_file cannot read outside the
// scenario workdir.
func TestRunner_Do_BodyFileEscapesWorkdir(t *testing.T) {
	t.Parallel()
	r := New(Config{BaseURL: "http://127.0.0.1:1", Workdir: t.TempDir()})
	_, err := r.Do(context.Background(), &spec.HTTP{Method: "PUT", Path: "/x", BodyFile: "../../etc/passwd"})
	if err == nil {
		t.Fatal("Do() error = nil, want a workdir-confinement error")
	}
}

// TestRunner_Do_UploadSourcesRefuseNamedPipeAndLeafSymlink pins body_file and
// files to the read rule of the file assertion. Both read with os.ReadFile, so a
// named pipe at the path blocked the run forever, and a symlink the program
// under test planted sent the host file it points at to the server.
func TestRunner_Do_UploadSourcesRefuseNamedPipeAndLeafSymlink(t *testing.T) {
	t.Parallel()
	secret := filepath.Join(t.TempDir(), "secret.txt")
	if err := os.WriteFile(secret, []byte("HOST-SECRET"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name  string
		req   func(path string) *spec.HTTP
		plant func(t *testing.T, p string)
		want  string
	}{
		{
			name:  "body_file named pipe",
			req:   func(p string) *spec.HTTP { return &spec.HTTP{Method: "PUT", Path: "/x", BodyFile: p} },
			plant: securitytest.Mkfifo, want: "named pipe",
		},
		{
			name:  "body_file leaf symlink",
			req:   func(p string) *spec.HTTP { return &spec.HTTP{Method: "PUT", Path: "/x", BodyFile: p} },
			plant: func(t *testing.T, p string) { t.Helper(); securitytest.Symlink(t, secret, p) }, want: "symlink",
		},
		{
			name: "files named pipe",
			req: func(p string) *spec.HTTP {
				return &spec.HTTP{Method: "POST", Path: "/x", Files: []spec.FilePart{{Field: "f", Path: p}}}
			},
			plant: securitytest.Mkfifo, want: "named pipe",
		},
		{
			name: "files leaf symlink",
			req: func(p string) *spec.HTTP {
				return &spec.HTTP{Method: "POST", Path: "/x", Files: []spec.FilePart{{Field: "f", Path: p}}}
			},
			plant: func(t *testing.T, p string) { t.Helper(); securitytest.Symlink(t, secret, p) }, want: "symlink",
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var sent []byte
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				sent, _ = io.ReadAll(r.Body)
			}))
			defer srv.Close()
			workdir := t.TempDir()
			tt.plant(t, filepath.Join(workdir, "payload"))
			r := New(Config{BaseURL: srv.URL, Workdir: workdir})
			err := securitytest.Bounded(t, 5*time.Second, tt.name, func() error {
				_, err := r.Do(context.Background(), tt.req("payload"))
				return err
			})
			if err == nil {
				t.Fatalf("Do() sent %q; want a refusal", sent)
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error %q should say %q", err, tt.want)
			}
		})
	}
}

// TestRunner_Do_BodyTo writes the response body into the workdir for later
// file/image/pdf assertions.
func TestRunner_Do_BodyTo(t *testing.T) {
	t.Parallel()
	workdir := t.TempDir()
	payload := []byte("downloaded artifact \x00\x01")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(payload)
	}))
	defer srv.Close()

	r := New(Config{BaseURL: srv.URL, Workdir: workdir})
	res, err := r.Do(context.Background(), &spec.HTTP{Method: "GET", Path: "/file", BodyTo: "out/artifact.bin"})
	if err != nil {
		t.Fatalf("Do() error = %v", err)
	}
	if !bytes.Equal(res.Body, payload) {
		t.Errorf("in-memory body = %q, want %q (body_to must not consume it)", res.Body, payload)
	}
	got, err := os.ReadFile(filepath.Join(workdir, "out", "artifact.bin"))
	if err != nil {
		t.Fatalf("reading body_to file: %v", err)
	}
	if !bytes.Equal(got, payload) {
		t.Errorf("body_to file = %q, want %q", got, payload)
	}
}

// TestRunner_Do_FollowRedirects pins both redirect behaviors: the default
// follows a 302 to its target; follow_redirects false surfaces the 302 itself
// with its Location header intact.
func TestRunner_Do_FollowRedirects(t *testing.T) {
	t.Parallel()
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/login", http.StatusFound)
	})
	mux.HandleFunc("/login", func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "login page")
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	r := New(Config{BaseURL: srv.URL, Workdir: t.TempDir()})

	followed, err := r.Do(context.Background(), &spec.HTTP{Method: "GET", Path: "/"})
	if err != nil {
		t.Fatalf("Do() error = %v", err)
	}
	if followed.StatusCode != http.StatusOK || string(followed.Body) != "login page" {
		t.Errorf("default follow: status=%d body=%q, want the login page", followed.StatusCode, followed.Body)
	}

	raw, err := r.Do(context.Background(), &spec.HTTP{Method: "GET", Path: "/", FollowRedirects: boolPtr(false)})
	if err != nil {
		t.Fatalf("Do() error = %v", err)
	}
	if raw.StatusCode != http.StatusFound {
		t.Errorf("no-follow status = %d, want 302", raw.StatusCode)
	}
	if got := raw.Header.Get("Location"); got != "/login" {
		t.Errorf("Location = %q, want /login", got)
	}
}

// TestTransportKeepsIdleConnectionsPerHost pins the idle pool the shared
// transport keeps per host: with Go's default of two, concurrent scenarios
// calling one API closed and redialed most of their connections.
func TestTransportKeepsIdleConnectionsPerHost(t *testing.T) {
	t.Parallel()
	tr, ok := transport.(*http.Transport)
	if !ok {
		t.Fatalf("transport is %T, want *http.Transport", transport)
	}
	if tr.MaxIdleConnsPerHost != maxIdlePerHost || tr.MaxIdleConns != maxIdle {
		t.Errorf("idle pool = %d per host, %d in all; want %d and %d", tr.MaxIdleConnsPerHost, tr.MaxIdleConns, maxIdlePerHost, maxIdle)
	}
	if tr.Proxy == nil {
		t.Error("the clone lost the proxy-from-environment setting")
	}
}

// TestRunner_Do_HostHeaderIsSent is a regression: a `Host` entry under
// `header:` went into Request.Header, which Go ignores for Host, so the
// request reached the server's default virtual host.
func TestRunner_Do_HostHeaderIsSent(t *testing.T) {
	t.Parallel()
	gotHost := make(chan string, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotHost <- r.Host
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	r := New(Config{BaseURL: srv.URL})
	if _, err := r.Do(context.Background(), &spec.HTTP{Method: "GET", Path: "/", Header: map[string]string{"host": "tenant.example"}}); err != nil {
		t.Fatalf("Do() error = %v", err)
	}
	if got := <-gotHost; got != "tenant.example" {
		t.Errorf("server saw Host %q, want %q", got, "tenant.example")
	}
}

// TestRunner_Do_JSONNullIsSent is a regression: `json: null` decoded like an
// omitted key, so the request went out with an empty body and no JSON
// content type instead of the document null.
func TestRunner_Do_JSONNullIsSent(t *testing.T) {
	t.Parallel()
	type seen struct{ body, contentType string }
	got := make(chan seen, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		got <- seen{string(b), r.Header.Get("Content-Type")}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	r := New(Config{BaseURL: srv.URL})
	if _, err := r.Do(context.Background(), &spec.HTTP{Method: "POST", Path: "/", JSONSet: true}); err != nil {
		t.Fatalf("Do() error = %v", err)
	}
	if s := <-got; s.body != "null" || s.contentType != "application/json" {
		t.Errorf("server saw body %q with content type %q, want null as application/json", s.body, s.contentType)
	}
}
