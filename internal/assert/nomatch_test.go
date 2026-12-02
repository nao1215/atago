package assert

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/nao1215/atago/internal/spec"
)

// A path that selects nothing shows the start of the document it looked in,
// so the reader sees the shape the path missed without rerunning the command.
func TestJSONNoMatch_ShowsTheDocument(t *testing.T) {
	t.Parallel()
	checks := spec.JSONChecks{{Path: "$.user.nmae", Exists: ptrBool(true)}}
	r := checkJSONChecks("assert stdout json", "stdout", []byte(`{"user": {"name": "alice"}}`+"\n"), checks, false, nil)
	if r.OK {
		t.Fatal("a path that selects nothing passed")
	}
	if want := "no match in:\n{\"user\": {\"name\": \"alice\"}}"; r.Actual != want {
		t.Errorf("Actual = %q, want %q", r.Actual, want)
	}

	// YAML goes through the same path.
	r = checkJSONChecks("assert stdout yaml", "stdout", []byte("user:\n  name: alice\n"), spec.JSONChecks{{Path: "$.id", Equals: "x"}}, true, nil)
	if !strings.HasPrefix(r.Actual, "no match in:\nuser:") {
		t.Errorf("yaml Actual = %q", r.Actual)
	}
}

func TestJSONNoMatch_LongDocumentIsTruncated(t *testing.T) {
	t.Parallel()
	doc := `{"items": "` + strings.Repeat("é", 400) + `"}`
	r := checkJSONChecks("assert stdout json", "stdout", []byte(doc), spec.JSONChecks{{Path: "$.missing", Exists: ptrBool(true)}}, false, nil)
	if !strings.HasPrefix(r.Actual, "no match in (first ") || !strings.HasSuffix(r.Actual, "\n... (truncated)") {
		t.Fatalf("Actual = %q", r.Actual)
	}
	body := strings.TrimSuffix(r.Actual[strings.Index(r.Actual, "\n")+1:], "\n... (truncated)")
	if len(body) > documentExcerptLimit || !utf8.ValidString(body) {
		t.Errorf("excerpt is %d bytes, valid UTF-8 %v", len(body), utf8.ValidString(body))
	}
}

// A secret that straddles the excerpt's cut is masked whole before the cut,
// so none of its bytes reach the failure.
func TestJSONNoMatch_MasksBeforeCutting(t *testing.T) {
	t.Parallel()
	secret := strings.Repeat("S", 32)
	doc := `{"pad": "` + strings.Repeat("x", documentExcerptLimit-40) + `", "token": "` + secret + `"}`
	mask := func(b []byte) []byte { return []byte(strings.ReplaceAll(string(b), secret, "***")) }
	r := checkJSONChecks("assert stdout json", "stdout", []byte(doc), spec.JSONChecks{{Path: "$.missing", Exists: ptrBool(true)}}, false, mask)
	if strings.Contains(r.Actual, "SSS") {
		t.Errorf("part of the secret reached the excerpt: %q", r.Actual[len(r.Actual)-80:])
	}
}
