package mock

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httputil"
	"slices"
	"time"

	"github.com/nao1215/atago/internal/diag"
	"github.com/nao1215/atago/internal/security"
	"github.com/nao1215/atago/internal/security/proxyguard"
)

type observationKey struct{}

type observedBody struct {
	io.ReadCloser

	server *Server
	index  int
	// length is the request's declared Content-Length, -1 when unknown, and
	// read is how many bytes the upstream has read so far.
	length int64
	read   int64
}

// bodyNotDrained is the BodyIncomplete reason a proxied request starts with:
// the body is recorded as the upstream reads it, so it is complete only once
// the read reaches the end.
const bodyNotDrained = "the upstream did not read the whole body, so only the part it read was recorded"

func (b *observedBody) Read(p []byte) (int, error) {
	n, err := b.ReadCloser.Read(p)
	b.server.mu.Lock()
	rec := &b.server.records[b.index]
	keep := min(n, maxRecordedBody-len(rec.Body))
	rec.Body = append(rec.Body, p[:keep]...)
	b.read += int64(n)
	// Reaching the declared Content-Length is the end of the body. The
	// transport reads once more after it to check nothing follows, and that
	// read can fail rather than return EOF: the upstream may answer first, the
	// handler returns, and the server closes the body. Judged by that read, a
	// body read to its last byte was recorded as a failed read.
	whole := b.length >= 0 && b.read >= b.length
	switch {
	case keep < n:
		rec.BodyIncomplete = bodyCapped
	case whole || errors.Is(err, io.EOF):
		if rec.BodyIncomplete == bodyNotDrained {
			rec.BodyIncomplete = ""
		}
	case err != nil && rec.BodyIncomplete != bodyCapped:
		rec.BodyIncomplete = fmt.Sprintf("reading the body failed after %d bytes: %v", len(rec.Body), err)
	}
	b.server.mu.Unlock()
	return n, err
}

// ResolveUpstream activates a proxy after service readiness has populated variables.
func (s *Server) ResolveUpstream(expand func(string) string) error {
	if s.upstream == "" {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.proxy != nil {
		return nil
	}
	target, err := proxyguard.ProxyURL(expand(s.upstream), s.allowRemote)
	if err != nil {
		return diag.MockServerFailed.Errorf("%smock server %q upstream: %w", s.sourcePrefix(), s.name, err)
	}
	if err := security.CheckHost(s.allow, target.Host); err != nil {
		return diag.MockServerFailed.Errorf("%smock server %q upstream: %w", s.sourcePrefix(), s.name, err)
	}
	transport := &http.Transport{
		Proxy: nil,
		DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
			return proxyguard.DialProxy(ctx, network, address, s.allowRemote)
		},
		DisableCompression:  true,
		TLSHandshakeTimeout: 10 * time.Second,
		IdleConnTimeout:     90 * time.Second,
	}
	s.transport = transport
	s.proxy = &httputil.ReverseProxy{
		Transport:     transport,
		FlushInterval: -1,
		Rewrite: func(pr *httputil.ProxyRequest) {
			pr.Out.URL.Scheme, pr.Out.URL.Host = target.Scheme, target.Host
			pr.Out.URL.RawQuery = pr.In.URL.RawQuery
			pr.Out.Host = pr.In.Host
			// ReverseProxy removes forwarding headers before Rewrite; preserve authored values without adding any.
			for _, key := range []string{"Forwarded", "X-Forwarded-For", "X-Forwarded-Host", "X-Forwarded-Proto"} {
				if values, ok := pr.In.Header[key]; ok {
					pr.Out.Header[key] = slices.Clone(values)
				}
			}
		},
		ModifyResponse: func(response *http.Response) error {
			s.proxyStatus(response.Request, response.StatusCode)
			return nil
		},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			s.proxyStatus(r, http.StatusBadGateway)
			http.Error(w, fmt.Sprintf("mock proxy %q: %v", s.name, err), http.StatusBadGateway)
		},
	}
	return nil
}

func (s *Server) sourcePrefix() string {
	if s.upstreamSource != "" {
		return s.upstreamSource + ": "
	}
	return ""
}

func (s *Server) proxyStatus(r *http.Request, status int) {
	index, ok := r.Context().Value(observationKey{}).(int)
	if !ok {
		return
	}
	s.mu.Lock()
	s.records[index].Status = status
	s.mu.Unlock()
}

func (s *Server) serveProxy(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	index := len(s.records)
	rec := Record{Method: r.Method, Path: r.URL.Path, Query: r.URL.Query(), Header: recordedHeader(r)}
	if r.Body != nil && r.Body != http.NoBody && r.ContentLength != 0 {
		rec.BodyIncomplete = bodyNotDrained
	}
	s.records = append(s.records, rec)
	proxy := s.proxy
	s.mu.Unlock()
	r = r.WithContext(context.WithValue(r.Context(), observationKey{}, index))
	if proxy == nil {
		s.proxyStatus(r, http.StatusServiceUnavailable)
		http.Error(w, "proxy upstream is not ready", http.StatusServiceUnavailable)
		return
	}
	if r.Body != nil {
		r.Body = &observedBody{ReadCloser: r.Body, server: s, index: index, length: r.ContentLength}
	}
	proxy.ServeHTTP(w, r)
}
