package assert

import (
	"net/http"
	"testing"

	"github.com/nao1215/atago/internal/runner/mock"
	"github.com/nao1215/atago/internal/spec"
)

func mockRecordsEnv(records ...mock.Record) Env {
	return Env{MockRecords: func(string) ([]mock.Record, bool) { return records, true }}
}

// TestCheckMock_InvalidWhereFails is the S2 regression: mockWhereHolds treated
// every failing check — an invalid JSONPath or regexp included — as a request
// that does not match, so a broken predicate excluded every request and an
// absence assertion (count: 0) passed. A predicate that cannot be evaluated
// must fail the assertion, with or without recorded requests.
func TestCheckMock_InvalidWhereFails(t *testing.T) {
	t.Parallel()
	zero := 0
	bad := "("
	rec := mock.Record{Method: "POST", Path: "/x", Body: []byte(`{"id":7}`), Header: http.Header{"X-Id": {"7"}}, Status: 200}
	for _, tc := range []struct {
		name    string
		where   *spec.MockWhere
		records []mock.Record
	}{
		{"bad json path", &spec.MockWhere{Body: &spec.StreamAssert{JSON: spec.JSONChecks{{Path: "$[", Equals: int64(7)}}}}, []mock.Record{rec}},
		{"bad json path, nothing recorded", &spec.MockWhere{Body: &spec.StreamAssert{JSON: spec.JSONChecks{{Path: "$[", Equals: int64(7)}}}}, nil},
		{"bad body regexp", &spec.MockWhere{Body: &spec.StreamAssert{Matches: &bad}}, []mock.Record{rec}},
		{"bad json matches regexp", &spec.MockWhere{Body: &spec.StreamAssert{JSON: spec.JSONChecks{{Path: "$.id", Matches: &bad}}}}, []mock.Record{rec}},
		{"bad header regexp", &spec.MockWhere{Header: &spec.HeaderMatch{Name: "X-Id", Matches: &bad}}, []mock.Record{rec}},
		{"bad query regexp", &spec.MockWhere{Query: &spec.HeaderMatch{Name: "id", Matches: &bad}}, []mock.Record{rec}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			m := &spec.MockAssert{Name: "api", Count: &zero, Where: tc.where}
			got := checkMock(m, mockRecordsEnv(tc.records...))
			if got.OK {
				t.Fatalf("an invalid where filter let count: 0 pass: %+v", got)
			}
			if !contains(got.Hint, "where") {
				t.Errorf("Hint = %q, want it to name the where filter", got.Hint)
			}
		})
	}
}

// TestCheckMock_ValidWhereStillFilters keeps the predicate semantics: a valid
// matcher that does not hold, including a body that is not JSON, excludes the
// request instead of failing the assertion.
func TestCheckMock_ValidWhereStillFilters(t *testing.T) {
	t.Parallel()
	zero := 0
	m := &spec.MockAssert{Name: "api", Count: &zero, Where: &spec.MockWhere{Body: &spec.StreamAssert{JSON: spec.JSONChecks{{Path: "$.id", Equals: int64(8)}}}}}
	recs := []mock.Record{
		{Method: "POST", Path: "/x", Body: []byte(`{"id":7}`), Status: 200},
		{Method: "POST", Path: "/x", Body: []byte(`not json`), Status: 200},
	}
	if got := checkMock(m, mockRecordsEnv(recs...)); !got.OK {
		t.Fatalf("a valid non-matching filter should leave count 0: %+v", got)
	}
}
