package assert

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/nao1215/atago/internal/spec"
)

// TestCheck_File_StreamMatchers covers the matchers a file shares with a
// stream, on the file as written, and every set matcher having to hold.
func TestCheck_File_StreamMatchers(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	for name, body := range map[string]string{
		"out.txt":   "alpha\nbeta 42\n",
		"crlf.txt":  "alpha\r\nbeta\r\n",
		"blank.txt": " \n",
		"conf.yaml": "name: demo\nreplicas: 3\n",
		"list.txt":  "b\na\n",
		"log.txt":   "warn a\nwarn b\ninfo c\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	tests := []struct {
		name     string
		f        *spec.FileAssert
		wantOK   bool
		wantHint string
	}{
		{"text matchers all hold", &spec.FileAssert{Path: "out.txt", Contains: spec.StringList{"alpha"}, NotContains: spec.StringList{"gamma"}, Matches: strp(`beta \d+`), NotMatches: strp(`^gamma`)}, true, ""},
		{"the first failing matcher is the result", &spec.FileAssert{Path: "out.txt", Contains: spec.StringList{"alpha"}, Matches: strp(`^beta`)}, false, `regexp /^beta/ did not match file "out.txt"`},
		{"exists combines with contains", &spec.FileAssert{Path: "out.txt", Exists: boolp(true), Contains: spec.StringList{"beta"}}, true, ""},
		{"exists failure comes first", &spec.FileAssert{Path: "none.txt", Exists: boolp(true), Contains: spec.StringList{"beta"}}, false, "to exist"},
		{"line selects one line", &spec.FileAssert{Path: "out.txt", Line: intp(2), Equals: strp("beta 42")}, true, ""},
		{"line out of range", &spec.FileAssert{Path: "out.txt", Line: intp(9), Contains: spec.StringList{"x"}}, false, "line 9 is out of range"},
		{"line names itself in a contains failure", &spec.FileAssert{Path: "out.txt", Line: intp(1), Contains: spec.StringList{"beta"}}, false, `not present in "out.txt" line 1`},
		{"matches sees CRLF as written", &spec.FileAssert{Path: "crlf.txt", Matches: strp(`(?m)^alpha$`)}, false, ""},
		{"matches can name the CR", &spec.FileAssert{Path: "crlf.txt", Matches: strp(`(?m)^alpha\r$`)}, true, ""},
		{"not_equals is byte-exact", &spec.FileAssert{Path: "out.txt", NotEquals: strp("alpha\nbeta 42")}, true, ""},
		{"not_equals of the exact bytes fails", &spec.FileAssert{Path: "out.txt", NotEquals: strp("alpha\nbeta 42\n")}, false, "unexpectedly equaled"},
		{"empty counts whitespace as empty", &spec.FileAssert{Path: "blank.txt", Empty: boolp(true)}, true, ""},
		{"empty false on content", &spec.FileAssert{Path: "out.txt", Empty: boolp(false)}, true, ""},
		{"permutation_of", &spec.FileAssert{Path: "list.txt", PermutationOf: strp("a\nb\n")}, true, ""},
		{"subset_of extra line fails", &spec.FileAssert{Path: "list.txt", SubsetOf: strp("a\n")}, false, ""},
		{"yaml", &spec.FileAssert{Path: "conf.yaml", YAML: spec.JSONChecks{{Path: "$.name", Equals: "demo"}}}, true, ""},
		{"matches with a count", &spec.FileAssert{Path: "log.txt", Matches: strp(`warn `), Count: intp(2)}, true, ""},
		{"matches with a wrong count", &spec.FileAssert{Path: "log.txt", Matches: strp(`warn `), Count: intp(3)}, false, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := Check(&spec.Assert{File: tt.f}, nil, Env{Workdir: dir})
			if got.OK != tt.wantOK {
				t.Fatalf("OK = %v, want %v (%s)", got.OK, tt.wantOK, got.Hint)
			}
			if tt.wantHint != "" && !strings.Contains(got.Hint, tt.wantHint) {
				t.Errorf("hint %q does not contain %q", got.Hint, tt.wantHint)
			}
		})
	}
}

func TestCheck_File_ExecutableCombinesWithContent(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("the execute bit is a POSIX mode bit")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "run.sh"), []byte("#!/bin/sh\necho ok\n"), 0o700); err != nil { // #nosec G306 -- the test needs an executable file
		t.Fatal(err)
	}
	f := &spec.FileAssert{Path: "run.sh", Executable: boolp(true), Line: intp(1), Equals: strp("#!/bin/sh")}
	if got := Check(&spec.Assert{File: f}, nil, Env{Workdir: dir}); !got.OK {
		t.Errorf("executable + line equals failed: %s", got.Hint)
	}
	f = &spec.FileAssert{Path: "run.sh", Executable: boolp(false), Contains: spec.StringList{"echo"}}
	if got := Check(&spec.Assert{File: f}, nil, Env{Workdir: dir}); got.OK {
		t.Error("executable: false passed for an executable file")
	}
}

func TestCheck_File_Mode(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	p := filepath.Join(dir, "conf")
	if err := os.WriteFile(p, []byte("k=v\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(p, 0o640); err != nil {
		t.Fatal(err)
	}
	check := func(f *spec.FileAssert) *CheckResult {
		return Check(&spec.Assert{File: f}, nil, Env{Workdir: dir})
	}
	if runtime.GOOS == "windows" {
		got := check(&spec.FileAssert{Path: "conf", Mode: strp("0640")})
		if got.OK || !strings.Contains(got.Hint, "Windows keeps no POSIX permission bits") {
			t.Fatalf("mode on Windows = %+v, want a failure that says why", got)
		}
		return
	}
	if got := check(&spec.FileAssert{Path: "conf", Mode: strp("0640")}); !got.OK {
		t.Errorf("exact mode failed: %s", got.Hint)
	}
	if got := check(&spec.FileAssert{Path: "conf", Mode: strp("640"), Contains: spec.StringList{"k=v"}}); !got.OK {
		t.Errorf("three-digit mode with contains failed: %s", got.Hint)
	}
	got := check(&spec.FileAssert{Path: "conf", Mode: strp("0644")})
	if got.OK || got.Expected != "mode 0644" || got.Actual != "mode 0640" {
		t.Errorf("wrong mode = %+v", got)
	}
	if got := check(&spec.FileAssert{Path: "none", Mode: strp("0644")}); got.OK {
		t.Error("mode passed for a missing file")
	}
}

func TestFileLines_KeepContentCarriageReturns(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		in   string
		want []string
	}{
		{"", nil},
		{"a\r\nb\r\n", []string{"a", "b"}},
		{"alpha\r\r\n", []string{"alpha\r"}},
		{"a\rb\n", []string{"a\rb"}},
		{"a\nb\r", []string{"a", "b\r"}},
		{"a\n\n", []string{"a", ""}},
	} {
		if got := fileLines(tc.in); !slices.Equal(got, tc.want) {
			t.Errorf("fileLines(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestCheck_File_CountKeepsTheNegativeMatchers(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "log.txt"), []byte("warn a\nwarn b\ninfo c\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	check := func(f *spec.FileAssert) bool { return Check(&spec.Assert{File: f}, nil, Env{Workdir: dir}).OK }
	if check(&spec.FileAssert{Path: "log.txt", Matches: strp(`warn `), Count: intp(2), NotContains: spec.StringList{"info"}}) {
		t.Error("not_contains beside a passing count was not checked")
	}
	if check(&spec.FileAssert{Path: "log.txt", Contains: spec.StringList{"warn"}, Count: intp(2), NotMatches: strp(`(?m)^info`)}) {
		t.Error("not_matches beside a passing count was not checked")
	}
	if !check(&spec.FileAssert{Path: "log.txt", Contains: spec.StringList{"error"}, Count: intp(0), NotContains: spec.StringList{"fatal"}}) {
		t.Error("count: 0 with an absent negative failed")
	}
}
