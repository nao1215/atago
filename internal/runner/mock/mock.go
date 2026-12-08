// Package mock implements the declarative stub HTTP server behind
// `mock_servers:` (#24): canned routes served on an ephemeral loopback port,
// with every incoming request recorded for the `mock:` assertion target — so
// API-client CLIs (gh-style tools, cloud CLIs, webhook senders) are testable
// fully offline.
package mock

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/nao1215/atago/internal/diag"
	"github.com/nao1215/atago/internal/fsread"
	"github.com/nao1215/atago/internal/security"
	"github.com/nao1215/atago/internal/spec"
)

// maxRecordedBody caps a recorded request body so a runaway client cannot
// exhaust memory; the response is unaffected.
const maxRecordedBody = 8 << 20 // 8 MiB

// Record is one incoming request as the mock server observed it.
type Record struct {
	Method string
	Path   string
	// Query is the parsed query string; Path excludes it.
	Query  url.Values
	Header http.Header
	Body   []byte
	// Status is the response status the mock answered with (404 for an
	// unmatched request — recorded so asserts can catch typo'd paths).
	Status int
	// BodyIncomplete says why Body is not the whole request body — the
	// capture limit cut it, reading it failed, or the proxy upstream did not
	// read it to the end — or is "" when Body is all of it. An assertion
	// that reads the body must not judge a prefix as if it were the request.
	BodyIncomplete string
}

// bodyCapped is the BodyIncomplete reason for a body longer than the limit.
const bodyCapped = "the body is larger than the 8 MiB atago keeps of a request body, so only its first 8 MiB were recorded"

// readRecordedBody reads up to maxRecordedBody bytes of a request body and
// says whether that was all of it.
func readRecordedBody(r io.Reader) ([]byte, string) {
	body, err := io.ReadAll(io.LimitReader(r, maxRecordedBody+1))
	if err != nil {
		return body, "reading the body failed after " + strconv.Itoa(len(body)) + " bytes: " + err.Error()
	}
	if len(body) > maxRecordedBody {
		return body[:maxRecordedBody], bodyCapped
	}
	return body, ""
}

// Server is a running mock server.
type Server struct {
	allow          []string
	upstream       string
	allowRemote    bool
	upstreamSource string
	proxy          *httputil.ReverseProxy
	transport      *http.Transport
	name           string
	specDir        string
	workdir        string // the scenario's, when the server belongs to one
	routes         []spec.MockRoute
	lis            net.Listener
	srv            *http.Server

	mu      sync.Mutex
	records []Record
}

// ExpandRoutes applies ${name} substitution to the payloads the routes answer
// with: every string in `json:`, the `body:` text, and header values. It runs
// once, after the server is listening, so a route can name the server's own
// ${<name>.url} — an API whose responses carry links back to itself (a
// download URL, a next-page cursor, an image) cannot be stubbed otherwise.
// A `body_file:` is served verbatim: it may be binary, and a file is where a
// payload goes precisely when it must not be rewritten.
func (s *Server) ExpandRoutes(expand func(string) string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	routes := make([]spec.MockRoute, len(s.routes))
	for i, rt := range s.routes {
		rt.JSON = spec.WalkJSONValueStrings(rt.JSON, expand)
		rt.Body = expand(rt.Body)
		if len(rt.Header) > 0 {
			h := make(map[string]string, len(rt.Header))
			for k, v := range rt.Header {
				h[k] = expand(v)
			}
			rt.Header = h
		}
		routes[i] = rt
	}
	s.routes = routes
}

// Start launches the mock server on an ephemeral 127.0.0.1 port. The returned
// server is ready to accept connections when Start returns (the listener
// binds synchronously); ctx only scopes the bind itself. A variable upstream
// remains pending until ResolveUpstream activates it after service readiness.
func Start(ctx context.Context, ms *spec.MockServer, specDir string) (*Server, error) {
	return StartWithPolicy(ctx, ms, specDir, nil)
}

// StartWithPolicy also applies the suite network allowlist to the proxy upstream.
func StartWithPolicy(ctx context.Context, ms *spec.MockServer, specDir string, allow []string) (*Server, error) {
	s := &Server{allow: allow, name: ms.Name, specDir: specDir, routes: ms.Routes, upstream: ms.Upstream, allowRemote: ms.AllowRemote, upstreamSource: ms.UpstreamSource}
	if len(spec.VarRefs(ms.Upstream)) == 0 {
		if err := s.ResolveUpstream(func(v string) string { return v }); err != nil {
			return nil, err
		}
	}
	lis, err := (&net.ListenConfig{}).Listen(ctx, "tcp", "127.0.0.1:0")
	if err != nil {
		return nil, diag.MockServerFailed.Errorf("mock server %q: listen: %w", ms.Name, err)
	}
	s.lis = lis
	s.srv = &http.Server{Handler: s, ReadHeaderTimeout: 10 * time.Second}
	go func() { _ = s.srv.Serve(lis) }()
	return s, nil
}

// Name identifies the server in diagnostics and asserts.
func (s *Server) Name() string { return s.name }

// URL is the base URL clients hit, seeded as ${<name>.url}.
func (s *Server) URL() string { return "http://" + s.lis.Addr().String() }

// Port is the bound port, seeded as ${<name>.port}.
func (s *Server) Port() string {
	_, port, _ := net.SplitHostPort(s.lis.Addr().String())
	return port
}

// Stop shuts the listener down. Recorded requests remain readable.
func (s *Server) Stop() {
	if s == nil || s.srv == nil {
		return
	}
	_ = s.srv.Close()
	if s.transport != nil {
		s.transport.CloseIdleConnections()
	}
}

// Records returns a snapshot of every request observed so far, in arrival
// order.
func (s *Server) Records() []Record {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Record, len(s.records))
	copy(out, s.records)
	for i := range out {
		out[i].Body = append([]byte(nil), out[i].Body...)
	}
	return out
}

// RequestLog renders the recorded requests as one line each — the durable
// artifact written next to service logs when a scenario fails.
func (s *Server) RequestLog() string {
	var b strings.Builder
	for i, r := range s.Records() {
		incomplete := ""
		if r.BodyIncomplete != "" {
			incomplete = ", incomplete: " + r.BodyIncomplete
		}
		fmt.Fprintf(&b, "%d: %s %s -> %d (%d body bytes%s)\n", i+1, r.Method, r.Path, r.Status, len(r.Body), incomplete)
	}
	return b.String()
}

// ServeHTTP matches the request against the routes (exact method+path, query
// string excluded), answers the canned response, and records the request —
// an unmatched request answers 404 and is still recorded.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if s.upstream != "" {
		s.serveProxy(w, r)
		return
	}
	body, incomplete := readRecordedBody(r.Body)
	rec := Record{Method: r.Method, Path: r.URL.Path, Query: r.URL.Query(), Header: recordedHeader(r), Body: body, BodyIncomplete: incomplete}

	route := s.match(r.Method, r.URL.Path)
	if route == nil {
		rec.Status = http.StatusNotFound
		s.record(rec)
		http.Error(w, fmt.Sprintf("mock server %q has no route for %s %s", s.name, r.Method, r.URL.Path), http.StatusNotFound)
		return
	}

	if route.Delay != "" {
		if d, err := time.ParseDuration(route.Delay); err == nil { // validated at load time
			time.Sleep(d)
		}
	}

	status := route.Status
	if status == 0 {
		status = http.StatusOK
	}
	payload, contentType, err := routePayload(route, s.specDir)
	if err != nil {
		err = security.LookInOtherBase(err, s.workdir, s.specDir)
		rec.Status = http.StatusInternalServerError
		s.record(rec)
		http.Error(w, fmt.Sprintf("mock server %q: %v", s.name, err), http.StatusInternalServerError)
		return
	}
	rec.Status = status
	s.record(rec)

	if contentType != "" {
		w.Header().Set("Content-Type", contentType)
	}
	for k, v := range route.Header {
		w.Header().Set(k, v)
	}
	w.WriteHeader(status)
	_, _ = w.Write(payload)
}

// recordedHeader returns the request's headers as the client sent them. Go
// moves Host out of the header map into Request.Host, so it is put back: a
// mock assertion on Host would otherwise never see it.
func recordedHeader(r *http.Request) http.Header {
	h := r.Header.Clone()
	if h == nil {
		h = http.Header{}
	}
	if r.Host != "" {
		h.Set("Host", r.Host)
	}
	return h
}

// match returns a copy of the first route with the request's exact method and
// path.
func (s *Server) match(method, path string) *spec.MockRoute {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.routes {
		if rt := s.routes[i]; strings.EqualFold(rt.Method, method) && rt.Path == path {
			return &rt
		}
	}
	return nil
}

// routePayload builds the response body: inline JSON (marshaled), inline
// text, or a spec-relative file read at request time (confined to the spec
// directory like snapshot goldens).
func routePayload(rt *spec.MockRoute, specDir string) (body []byte, contentType string, err error) {
	switch {
	case rt.HasJSON():
		b, err := json.Marshal(rt.JSON)
		if err != nil {
			return nil, "", diag.MockServerFailed.Errorf("route %s %s: marshal json: %w", rt.Method, rt.Path, err)
		}
		return b, "application/json", nil
	case rt.BodyFile != "":
		abs, err := security.ResolveSpecPath("mock route body_file", specDir, rt.BodyFile)
		if err != nil {
			return nil, "", err
		}
		b, err := fsread.ReadFile(abs)
		if err != nil {
			return nil, "", diag.MockServerFailed.Errorf("route %s %s: %w", rt.Method, rt.Path, security.Missing("mock route body_file", rt.BodyFile, security.SpecDirBase, abs, err))
		}
		return b, "", nil
	default:
		return []byte(rt.Body), "", nil
	}
}

// SetWorkdir tells a scenario's mock server the scenario workdir, so a
// body_file that is missing beside the spec but present in the workdir is
// named in the error.
func (s *Server) SetWorkdir(dir string) { s.workdir = dir }

func (s *Server) record(r Record) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.records = append(s.records, r)
}
