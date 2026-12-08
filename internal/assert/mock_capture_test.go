package assert

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/nao1215/atago/internal/runner/mock"
	"github.com/nao1215/atago/internal/spec"
)

// postLargeBody sends 8 MiB of "a" followed by FORBIDDEN, so the marker lies
// past the 8 MiB the mock keeps of a request body.
func postLargeBody(t *testing.T, url string) {
	t.Helper()
	body := append(bytes.Repeat([]byte("a"), 8<<20), []byte("FORBIDDEN")...)
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.Copy(io.Discard, res.Body)
	_ = res.Body.Close()
}

// TestCheckMock_TruncatedBodyIsNotComplete is the S4 regression. The mock
// keeps the first 8 MiB of a request body and nothing told an assertion the
// rest was missing, so not_contains on a marker past the cut passed, and a
// where filter for it counted 0 matching requests. An assertion that reads
// the body of an incomplete capture must fail instead of judging the prefix.
func TestCheckMock_TruncatedBodyIsNotComplete(t *testing.T) {
	t.Parallel()
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
	}))
	defer upstream.Close()
	for _, ms := range []*spec.MockServer{
		{Name: "api", Routes: []spec.MockRoute{{Method: "POST", Path: "/upload"}}},
		{Name: "api", Upstream: upstream.URL},
	} {
		srv, err := mock.Start(context.Background(), ms, t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(srv.Stop)
		if err := srv.ResolveUpstream(func(s string) string { return s }); err != nil {
			t.Fatal(err)
		}
		postLargeBody(t, srv.URL()+"/upload")
		env := Env{MockRecords: func(string) ([]mock.Record, bool) { return srv.Records(), true }}
		kind := "routes"
		if ms.Upstream != "" {
			kind = "proxy"
		}

		forbidden := spec.StringList{"FORBIDDEN"}
		absent := &spec.MockAssert{Name: "api", Path: "/upload", Body: &spec.StreamAssert{NotContains: forbidden}}
		if got := checkMock(absent, env); got.OK || !contains(got.Hint, "8 MiB") {
			t.Errorf("%s: not_contains on a truncated body = %+v, want a failure naming the capture limit", kind, got)
		}
		zero := 0
		filtered := &spec.MockAssert{Name: "api", Path: "/upload", Count: &zero, Where: &spec.MockWhere{Body: &spec.StreamAssert{Contains: forbidden}}}
		if got := checkMock(filtered, env); got.OK {
			t.Errorf("%s: a where filter over a truncated body let count: 0 pass: %+v", kind, got)
		}
		// Assertions that do not read the body still work on the request.
		one := 1
		if got := checkMock(&spec.MockAssert{Name: "api", Path: "/upload", Count: &one}, env); !got.OK {
			t.Errorf("%s: a count without body matchers = %+v, want pass", kind, got)
		}
	}
}
