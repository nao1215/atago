// Package http implements the HTTP runner: it issues a request described by an
// `http:` step and captures the response (status, headers, body) as a
// runner.Result. It is the atago counterpart to runn's HTTP
// runner, kept declarative — there is no expression language, only the `${name}`
// substitution the engine applies before a step reaches this package.
package http

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/nao1215/atago/internal/diag"
	"github.com/nao1215/atago/internal/runner"
	"github.com/nao1215/atago/internal/security"
	"github.com/nao1215/atago/internal/spec"
)

// Config is the resolved configuration for an HTTP runner, derived from a named
// `runners:` entry and the spec's network policy.
type Config struct {
	// BaseURL is prepended to a relative request path; an absolute request path
	// (starting with http:// or https://) ignores it.
	BaseURL string
	// Timeout bounds the whole request/response exchange; zero means no timeout.
	Timeout time.Duration
	// Allow lists permitted hostnames (optionally host:port). Empty means no
	// network restriction is enforced at run time.
	Allow []string
	// Workdir is the scenario's isolated directory; body_file/files payloads
	// are read from it and body_to responses are written into it, all
	// workdir-confined like fixture and assertion paths.
	Workdir string
}

// Runner issues HTTP requests for `http:` steps.
type Runner struct {
	client  *http.Client
	baseURL string
	allow   []string
	workdir string
}

// transport is the connection pool every HTTP step shares. It is a copy of
// http.DefaultTransport rather than that value itself, because anything in the
// process may close the default transport's idle connections (httptest does on
// every Server.Close), and a request about to reuse one then fails with
// "CloseIdleConnections called" in a scenario that did nothing wrong.
var transport = newTransport()

// It keeps up to maxIdlePerHost idle connections to each host instead of the
// default two. Scenarios run concurrently and usually all call one API, so with
// two kept every other request closed its connection and the next one dialed
// again: 2000 plain-HTTP requests from 500 concurrent scenarios opened about 950
// connections, and a server that speaks only HTTP/1.1 over TLS would pay a
// handshake for each. (HTTP/2 multiplexes, so an h2 server saw four either way.)
func newTransport() http.RoundTripper {
	t, ok := http.DefaultTransport.(*http.Transport)
	if !ok {
		return &http.Transport{Proxy: http.ProxyFromEnvironment, MaxIdleConns: maxIdle, MaxIdleConnsPerHost: maxIdlePerHost}
	}
	t = t.Clone()
	t.MaxIdleConns = maxIdle
	t.MaxIdleConnsPerHost = maxIdlePerHost
	return t
}

// maxIdlePerHost and maxIdle bound the idle connections the shared transport
// keeps, per host and in all.
const (
	maxIdlePerHost = 256
	maxIdle        = 1024
)

// New returns an HTTP runner for the given configuration.
func New(cfg Config) *Runner {
	return &Runner{
		client:  &http.Client{Timeout: cfg.Timeout, Transport: transport},
		baseURL: cfg.BaseURL,
		allow:   cfg.Allow,
		workdir: cfg.Workdir,
	}
}

// Do builds and executes the request described by h and returns the captured
// response. A non-nil error means the request could not be made or completed; a
// response with any status code (including 4xx/5xx) is a successful Do with the
// status recorded on the Result. A *PolicyError means the host was denied.
func (r *Runner) Do(ctx context.Context, h *spec.HTTP) (*runner.Result, error) {
	target, err := r.resolveURL(h.Path)
	if err != nil {
		return nil, err
	}
	if err := r.checkPolicy(target); err != nil {
		return nil, err
	}

	body, contentType, err := r.encodeBody(h)
	if err != nil {
		return nil, err
	}

	method := strings.ToUpper(strings.TrimSpace(h.Method))
	req, err := http.NewRequestWithContext(ctx, method, target.String(), body)
	if err != nil {
		return nil, diag.BadEndpoint.Errorf("building %s %s: %w", method, target, err)
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	for k, v := range h.Header { // explicit headers win over the default content-type
		// Go sends Request.Host and ignores a Host entry in the header map,
		// so an authored Host would otherwise never reach the server.
		if http.CanonicalHeaderKey(k) == "Host" {
			req.Host = v
			continue
		}
		req.Header.Set(k, v)
	}

	// follow_redirects defaults to true, matching every HTTP client a user
	// knows. `follow_redirects: false` surfaces the 3xx itself so a spec can
	// assert the redirect status and Location header (e.g. "/" -> "/login").
	//
	// When a network allowlist is configured, the policy must be re-checked on
	// every redirect hop: otherwise an allowed host could 3xx-redirect the client
	// to a denied host and the default client would follow it, silently defeating
	// the egress restriction. The returned *PolicyError propagates out of
	// client.Do (wrapped in a *url.Error) and is still recognized by the engine's
	// errors.As mapping to exit code 6.
	stopRedirects := h.FollowRedirects != nil && !*h.FollowRedirects
	client := r.client
	if stopRedirects || len(r.allow) > 0 {
		c := *r.client
		c.CheckRedirect = func(req *http.Request, via []*http.Request) error {
			if stopRedirects {
				return http.ErrUseLastResponse
			}
			if err := r.checkPolicy(req.URL); err != nil {
				return err
			}
			if len(via) >= 10 { // preserve net/http's default hop limit
				return diag.RemoteRejected.Errorf("stopped after 10 redirects")
			}
			return nil
		}
		client = &c
	}

	start := time.Now()
	resp, err := client.Do(req)
	if err != nil {
		return nil, diag.ConnectFailed.Errorf("http %s %s: %w", method, target, err)
	}
	defer func() { _ = resp.Body.Close() }()

	// The duration runs until the last byte of the body: a server that sends
	// its headers at once and streams the body for seconds took seconds.
	data, err := io.ReadAll(resp.Body)
	elapsed := time.Since(start)
	if err != nil {
		return nil, diag.ResponseUnreadable.Errorf("reading response body from %s %s: %w", method, target, err)
	}

	// body_to persists the response for the file/image/pdf assertion targets —
	// the http analogue of run's stdout_to (workdir-confined, create/truncate).
	if h.BodyTo != "" {
		if _, perr := security.WriteWorkdirFile("http.body_to", r.workdir, h.BodyTo, data); perr != nil {
			return nil, perr
		}
	}

	return &runner.Result{
		Command:    method + " " + target.String(),
		IsHTTP:     true,
		StatusCode: resp.StatusCode,
		Header:     resp.Header,
		Body:       data,
		Duration:   elapsed,
	}, nil
}

// resolveURL joins a request path with the runner's base_url. An absolute path
// (http:// or https://) is used verbatim and ignores base_url.
func (r *Runner) resolveURL(path string) (*url.URL, error) {
	raw := path
	if !isAbsURL(path) {
		if r.baseURL == "" {
			return nil, diag.BadEndpoint.Errorf("http path %q is relative but the runner has no base_url", path)
		}
		raw = strings.TrimRight(r.baseURL, "/") + "/" + strings.TrimLeft(path, "/")
	}
	u, err := url.Parse(raw)
	if err != nil {
		return nil, diag.BadEndpoint.Errorf("invalid URL %q: %w", raw, err)
	}
	if u.Host == "" {
		return nil, diag.BadEndpoint.Errorf("resolved URL %q has no host", raw)
	}
	return u, nil
}

// checkPolicy enforces the network allowlist when one is configured. The rule
// itself lives in security.CheckHost, which the gRPC and SSH runners also call:
// one allowlist declared in one place has to mean one thing, and two copies of
// the comparison would be free to drift into disagreeing about what "the same
// host" is.
func (r *Runner) checkPolicy(u *url.URL) error {
	return security.CheckHost(r.allow, u.Host)
}

func isAbsURL(p string) bool {
	return strings.HasPrefix(p, "http://") || strings.HasPrefix(p, "https://")
}

// encodeBody serializes the request payload. Exactly one payload family may be
// set (the loader enforces it): `json:` marshals a structured value, `body:`
// sends a string verbatim, `body_file:` streams a workdir file binary-safe,
// and `form:`/`files:` send form fields — urlencoded on their own, multipart
// once a file part is involved. With none set, the request has no payload.
func (r *Runner) encodeBody(h *spec.HTTP) (io.Reader, string, error) {
	switch {
	case len(h.Files) > 0:
		return r.encodeMultipart(h.Form, h.Files)
	case len(h.Form) > 0:
		v := url.Values{}
		for k, val := range h.Form {
			v.Set(k, val)
		}
		return strings.NewReader(v.Encode()), "application/x-www-form-urlencoded", nil
	case h.BodyFile != "":
		data, path, err := security.ReadWorkdirFile("http.body_file", r.workdir, h.BodyFile)
		if path == "" {
			return nil, "", err
		}
		if err != nil {
			return nil, "", diag.StepFileUnusable.Errorf("reading http.body_file: %w", security.Missing("http.body_file", h.BodyFile, security.WorkdirBase, path, err))
		}
		return bytes.NewReader(data), detectContentType(data), nil
	case h.Body != "":
		return strings.NewReader(h.Body), "text/plain; charset=utf-8", nil
	case h.HasJSON():
		b, err := json.Marshal(h.JSON)
		if err != nil {
			return nil, "", diag.PayloadFailed.Errorf("encoding json body: %w", err)
		}
		return bytes.NewReader(b), "application/json", nil
	default:
		return nil, "", nil
	}
}

// encodeMultipart builds a multipart/form-data payload: every form field
// becomes a regular part and every file entry a file part read from the
// workdir. Fields are written in sorted order so the payload is deterministic.
func (r *Runner) encodeMultipart(form map[string]string, files []spec.FilePart) (io.Reader, string, error) {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)

	keys := make([]string, 0, len(form))
	for k := range form {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if err := w.WriteField(k, form[k]); err != nil {
			return nil, "", diag.PayloadFailed.Errorf("writing form field %q: %w", k, err)
		}
	}

	for _, f := range files {
		data, path, err := security.ReadWorkdirFile("http.files.path", r.workdir, f.Path)
		if path == "" {
			return nil, "", err
		}
		if err != nil {
			return nil, "", diag.StepFileUnusable.Errorf("reading http.files %q: %w", f.Path, err)
		}
		ct := f.ContentType
		if ct == "" {
			ct = detectContentType(data)
		}
		hdr := make(map[string][]string)
		hdr["Content-Disposition"] = []string{fmt.Sprintf(`form-data; name=%q; filename=%q`, f.Field, filepath.Base(f.Path))}
		hdr["Content-Type"] = []string{ct}
		part, err := w.CreatePart(hdr)
		if err != nil {
			return nil, "", diag.PayloadFailed.Errorf("creating multipart part %q: %w", f.Field, err)
		}
		if _, err := part.Write(data); err != nil {
			return nil, "", diag.PayloadFailed.Errorf("writing multipart part %q: %w", f.Field, err)
		}
	}

	if err := w.Close(); err != nil {
		return nil, "", diag.PayloadFailed.Errorf("finalizing multipart body: %w", err)
	}
	return &buf, w.FormDataContentType(), nil
}

// detectContentType sniffs the payload's media type, falling back to
// application/octet-stream for content the standard library cannot classify.
func detectContentType(data []byte) string {
	return http.DetectContentType(data)
}
