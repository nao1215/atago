package mock

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/nao1215/atago/internal/spec"
)

func TestProxyPreservesRequestAndResponse(t *testing.T) {
	t.Parallel()
	payload := bytes.Repeat([]byte{0, 1, 255, 42}, maxRecordedBody/4+17)
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got, err := io.ReadAll(r.Body)
		if err != nil || !bytes.Equal(got, payload) {
			t.Errorf("forwarded body: bytes=%d error=%v", len(got), err)
		}
		if r.Method != http.MethodPatch || r.RequestURI != "/a%2Fb?x=1&x=2&odd=a;b" || r.Host != "original.example" || r.Header.Get("X-Forwarded-For") != "original" || r.Header.Get("Authorization") != "Bearer test" || r.Header.Get("Accept-Encoding") != "" {
			t.Errorf("forwarded request: %+v", r)
		}
		w.Header().Add("Set-Cookie", "a=1")
		w.Header().Add("Set-Cookie", "b=2")
		w.Header().Set("Retry-After", "3")
		w.Header().Set("Content-Encoding", "custom")
		w.Header().Set("Trailer", "X-Checksum")
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte{0, 2, 255})
		w.Header().Set("X-Checksum", "complete")
	}))
	defer upstream.Close()
	s := startTest(t, &spec.MockServer{Name: "observe", Upstream: upstream.URL}, t.TempDir())
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPatch, s.URL()+"/a%2Fb?x=1&x=2&odd=a;b", bytes.NewReader(payload))
	if err != nil {
		t.Fatal(err)
	}
	req.Host = "original.example"
	req.Header.Set("Authorization", "Bearer test")
	req.Header.Set("X-Forwarded-For", "original")
	client := &http.Client{Transport: &http.Transport{DisableCompression: true}}
	defer client.CloseIdleConnections()
	res, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil || res.StatusCode != http.StatusTooManyRequests || !bytes.Equal(body, []byte{0, 2, 255}) || len(res.Header.Values("Set-Cookie")) != 2 || res.Header.Get("Retry-After") != "3" || res.Trailer.Get("X-Checksum") != "complete" {
		t.Fatalf("response=%+v body=%v error=%v", res, body, err)
	}
	records := s.Records()
	if len(records) != 1 || len(records[0].Body) != maxRecordedBody || records[0].Status != http.StatusTooManyRequests || records[0].Path != "/a/b" || records[0].Header.Get("Authorization") != "Bearer test" {
		t.Fatalf("records=%d", len(records))
	}
	if !bytes.Equal(records[0].Body, payload[:maxRecordedBody]) {
		t.Fatal("recorded body differs")
	}
}

func TestProxyRedirectAndConcurrentRecords(t *testing.T) {
	t.Parallel()
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Location", "http://203.0.113.1/never-follow")
		w.WriteHeader(http.StatusTemporaryRedirect)
	}))
	defer upstream.Close()
	s := startTest(t, &spec.MockServer{Name: "observe", Upstream: upstream.URL}, t.TempDir())
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	defer client.CloseIdleConnections()
	var wg sync.WaitGroup
	for i := range 16 {
		wg.Go(func() {
			req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, fmt.Sprintf("%s/%d", s.URL(), i), strings.NewReader("unchanged"))
			if err != nil {
				t.Error(err)
				return
			}
			res, err := client.Do(req)
			if err != nil {
				t.Error(err)
				return
			}
			_, _ = io.Copy(io.Discard, res.Body)
			_ = res.Body.Close()
			if res.StatusCode != http.StatusTemporaryRedirect || res.Header.Get("Location") != "http://203.0.113.1/never-follow" {
				t.Error("redirect was changed")
			}
		})
	}
	wg.Wait()
	records := s.Records()
	if len(records) != 16 {
		t.Fatalf("records=%d", len(records))
	}
	for _, r := range records {
		if r.Status != http.StatusTemporaryRedirect {
			t.Fatalf("record=%+v", r)
		}
	}
}

func TestProxyActivationAndPolicy(t *testing.T) {
	t.Parallel()
	s := startTest(t, &spec.MockServer{Name: "observe", Upstream: "${server}", UpstreamSource: "test.yaml:8:9"}, t.TempDir())
	status, _, _ := do(t, http.MethodGet, s.URL(), nil)
	if status != http.StatusServiceUnavailable {
		t.Fatalf("pending status=%d", status)
	}
	if err := s.ResolveUpstream(func(string) string { return "http://203.0.113.1" }); err == nil || !strings.Contains(err.Error(), "test.yaml:8:9") {
		t.Fatalf("error=%v", err)
	}
	if _, err := StartWithPolicy(context.Background(), &spec.MockServer{Name: "observe", Upstream: "http://127.0.0.1:1"}, t.TempDir(), []string{"example.invalid"}); err == nil {
		t.Fatal("network allowlist bypassed")
	}
}

func TestProxyStreamsAndCancels(t *testing.T) {
	t.Parallel()
	release := make(chan struct{})
	canceled := make(chan struct{})
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, "first\n")
		if err := http.NewResponseController(w).Flush(); err != nil {
			t.Error(err)
			return
		}
		select {
		case <-r.Context().Done():
			close(canceled)
		case <-release:
		}
	}))
	defer upstream.Close()
	defer close(release)
	s := startTest(t, &spec.MockServer{Name: "stream", Upstream: upstream.URL}, t.TempDir())
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.URL(), nil)
	if err != nil {
		t.Fatal(err)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 6)
	_, err = io.ReadFull(res.Body, buf)
	_ = res.Body.Close()
	if err != nil || string(buf) != "first\n" {
		t.Fatalf("first frame=%q error=%v", buf, err)
	}
	select {
	case <-canceled:
	case <-ctx.Done():
		t.Fatal("client disconnect did not cancel upstream")
	}
}

func TestProxyRecordsUpstreamFailure(t *testing.T) {
	t.Parallel()
	upstream := httptest.NewServer(http.NotFoundHandler())
	target := upstream.URL
	upstream.Close()
	s := startTest(t, &spec.MockServer{Name: "unavailable", Upstream: target}, t.TempDir())
	status, _, _ := do(t, http.MethodGet, s.URL()+"/missing", nil)
	records := s.Records()
	if status != http.StatusBadGateway || len(records) != 1 || records[0].Status != http.StatusBadGateway || records[0].Path != "/missing" {
		t.Fatalf("status=%d records=%+v", status, records)
	}
}

func TestProxyPreservesUpgrade(t *testing.T) {
	t.Parallel()
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, rw, err := http.NewResponseController(w).Hijack()
		if err != nil {
			t.Error(err)
			return
		}
		defer conn.Close()
		if _, err := rw.WriteString("HTTP/1.1 101 Switching Protocols\r\nConnection: Upgrade\r\nUpgrade: websocket\r\n\r\n"); err != nil {
			t.Error(err)
			return
		}
		if err := rw.Flush(); err != nil {
			t.Error(err)
			return
		}
		frame := make([]byte, 4)
		if _, err := io.ReadFull(rw, frame); err != nil {
			t.Error(err)
			return
		}
		_, _ = conn.Write(frame)
	}))
	defer upstream.Close()
	s := startTest(t, &spec.MockServer{Name: "upgrade", Upstream: upstream.URL}, t.TempDir())
	conn, err := (&net.Dialer{}).DialContext(t.Context(), "tcp", "127.0.0.1:"+s.Port())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(3 * time.Second)); err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(conn, "GET /stream HTTP/1.1\r\nHost: original.example\r\nConnection: Upgrade\r\nUpgrade: websocket\r\n\r\n"); err != nil {
		t.Fatal(err)
	}
	reader := bufio.NewReader(conn)
	res, err := http.ReadResponse(reader, &http.Request{Method: http.MethodGet})
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusSwitchingProtocols {
		t.Fatalf("status=%d", res.StatusCode)
	}
	if _, err := io.WriteString(conn, "ping"); err != nil {
		t.Fatal(err)
	}
	frame := make([]byte, 4)
	if _, err := io.ReadFull(reader, frame); err != nil || string(frame) != "ping" {
		t.Fatalf("frame=%q error=%v", frame, err)
	}
	records := s.Records()
	if len(records) != 1 || records[0].Status != http.StatusSwitchingProtocols {
		t.Fatalf("records=%+v", records)
	}
}

// TestRecordsSayWhetherTheBodyIsComplete pins BodyIncomplete (S4) for both
// recording paths: a body within the limit, or none at all, is complete; one
// over the limit is capped; a proxied body the upstream never read is not.
func TestRecordsSayWhetherTheBodyIsComplete(t *testing.T) {
	t.Parallel()
	big := bytes.Repeat([]byte("a"), maxRecordedBody+1)
	routes := startTest(t, &spec.MockServer{Name: "r", Routes: []spec.MockRoute{{Method: "POST", Path: "/p"}, {Method: "GET", Path: "/p"}}}, t.TempDir())
	do(t, http.MethodPost, routes.URL()+"/p", strings.NewReader("small"))
	do(t, http.MethodPost, routes.URL()+"/p", bytes.NewReader(big))
	do(t, http.MethodGet, routes.URL()+"/p", nil)
	got := routes.Records()
	if len(got) != 3 || got[0].BodyIncomplete != "" || got[1].BodyIncomplete != bodyCapped || got[2].BodyIncomplete != "" {
		t.Fatalf("routes records = %+v", incompleteReasons(got))
	}

	ignoring := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/read" {
			_, _ = io.Copy(io.Discard, r.Body)
		}
	}))
	defer ignoring.Close()
	proxy := startTest(t, &spec.MockServer{Name: "p", Upstream: ignoring.URL}, t.TempDir())
	if err := proxy.ResolveUpstream(func(s string) string { return s }); err != nil {
		t.Fatal(err)
	}
	do(t, http.MethodPost, proxy.URL()+"/read", strings.NewReader("small"))
	do(t, http.MethodPost, proxy.URL()+"/read", bytes.NewReader(big))
	do(t, http.MethodGet, proxy.URL()+"/read", nil)
	got = proxy.Records()
	if len(got) != 3 || got[0].BodyIncomplete != "" || got[1].BodyIncomplete != bodyCapped || got[2].BodyIncomplete != "" {
		t.Fatalf("proxy records = %+v", incompleteReasons(got))
	}
}

func incompleteReasons(recs []Record) []string {
	out := make([]string, len(recs))
	for i, r := range recs {
		out[i] = fmt.Sprintf("%s %d bytes: %q", r.Method, len(r.Body), r.BodyIncomplete)
	}
	return out
}

// closedAfter is a request body that yields data and then fails the next read
// the way net/http does once the server closed the body behind a finished
// handler.
type closedAfter struct {
	data []byte
	done bool
}

func (c *closedAfter) Read(p []byte) (int, error) {
	if c.done {
		return 0, errors.New("http: invalid Read on closed Body")
	}
	c.done = true
	return copy(p, c.data), nil
}

func (c *closedAfter) Close() error { return nil }

// TestObservedBody_CompleteAtContentLength is the race behind a flaky
// observing_proxy E2E. With a known Content-Length, the transport copies
// exactly that many bytes upstream and then reads once more to check nothing
// follows. The upstream can answer before that extra read, the proxy handler
// returns, and the server closes the incoming body, so the extra read fails
// with "invalid Read on closed Body" instead of EOF. Every byte the request
// declared had been read, yet the record said the read failed and a where
// body filter refused to judge it. A read that reached Content-Length has the
// whole body, whatever the read after it returns.
func TestObservedBody_CompleteAtContentLength(t *testing.T) {
	t.Parallel()
	payload := []byte(`{"channel":"foreground"}`)
	for _, tt := range []struct {
		name   string
		length int64
		want   string
	}{
		{name: "declared length reached", length: int64(len(payload)), want: ""},
		{name: "declared length not reached", length: int64(len(payload)) + 1, want: "reading the body failed after 24 bytes: http: invalid Read on closed Body"},
		{name: "unknown length", length: -1, want: "reading the body failed after 24 bytes: http: invalid Read on closed Body"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := &Server{records: []Record{{BodyIncomplete: bodyNotDrained}}}
			b := &observedBody{ReadCloser: &closedAfter{data: payload}, server: s, index: 0, length: tt.length}
			buf := make([]byte, 64)
			for {
				if _, err := b.Read(buf); err != nil {
					break
				}
			}
			if got := s.records[0].BodyIncomplete; got != tt.want {
				t.Errorf("BodyIncomplete = %q, want %q", got, tt.want)
			}
		})
	}
}
