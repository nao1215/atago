package assert

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"runtime"
	"strconv"
	"strings"

	"github.com/nao1215/atago/internal/plural"

	"github.com/nao1215/atago/internal/security"
	"github.com/nao1215/atago/internal/spec"
)

// checkFile evaluates a file assertion. Relative paths resolve
// against the scenario workdir and may not escape it.
func checkFile(f *spec.FileAssert, env Env) (out *CheckResult) {
	path, err := security.ResolveWorkdirPath("assert.file.path", env.Workdir, f.Path)
	if err != nil {
		return &CheckResult{Desc: fmt.Sprintf("assert file %q", f.Path), Hint: err.Error()}
	}

	// Attach the compared file bytes to any failing result that did not shape its
	// own artifact, so --artifacts-dir can persist it (#48). This mirrors
	// checkStream's single deferred hook, so a new file matcher inherits the
	// attachment instead of each branch remembering it by hand (#247). A branch
	// that reads the file records its bytes via read(); exists/executable never
	// read and leave fileData nil (they attach nothing); checkSnapshot shapes its
	// own artifact and is left untouched (it reads via readFile, not read).
	var fileData []byte
	defer func() {
		if out != nil && !out.OK && out.ArtifactKind == "" && fileData != nil {
			out.ArtifactKind = "file"
			if out.ArtifactActual == nil {
				out.ArtifactActual = fileData
			}
		}
	}()
	read := func(label, p string) ([]byte, *CheckResult) {
		data, cr := readFile(label, env.Workdir, p)
		if cr == nil {
			fileData = data
		}
		return data, cr
	}

	// Size bounds compose with the content matchers instead of being one of them
	// (#397): they answer a different question, and a spec routinely wants both
	// ("the export parses as JSON AND stays under a megabyte"). They are checked
	// first because a wrong size explains a content mismatch better than the
	// other way round, and when nothing else is set they are the whole assertion.
	if f.HasSize() {
		if cr := checkFileSize(f, env.Workdir, path); !cr.OK || !f.HasContentMatcher() {
			return cr
		}
	}

	// Every set matcher is its own claim and all of them have to hold, so they
	// run in turn and the first failure is the result; exists, executable, and
	// equals_file before the content, which is read once.
	last, done := checkFileMetadata(f, env.Workdir, path)
	if done {
		return last
	}
	if f.EqualsFile != nil {
		data, cr := read(f.Path, path)
		if cr != nil {
			return cr
		}
		if cr := checkFileEqualsFile(f, data, env); !cr.OK || !f.HasStreamMatcher() {
			return cr
		}
	}
	if !f.HasStreamMatcher() {
		if last != nil {
			return last
		}
		return &CheckResult{Desc: "assert file", Hint: "file assertion must set a matcher"}
	}

	// A snapshot shapes its own (normalized) artifact, so it is read plainly
	// and fileData stays nil for the deferred hook.
	if f.Snapshot != "" {
		data, cr := readFile(f.Path, env.Workdir, path)
		if cr != nil {
			return cr
		}
		return checkSnapshot(fmt.Sprintf("assert file %q snapshot", f.Path), f.Path, f.Snapshot, data, env)
	}
	data, cr := read(f.Path, path)
	if cr != nil {
		return cr
	}
	return checkFileContent(f, data, env)
}

// checkFileMetadata checks exists and executable, the matchers that never
// read the file. done is set when that decides the result: one of them
// failed, or the file is rightly absent, which leaves nothing else to check
// (the loader refuses exists: false next to anything but size). last is the
// latest passing result otherwise.
func checkFileMetadata(f *spec.FileAssert, workdir, path string) (last *CheckResult, done bool) {
	if f.Exists != nil {
		cr := checkFileExists(f, workdir, path)
		if !cr.OK || !*f.Exists {
			return cr, true
		}
		last = cr
	}
	if f.Executable != nil {
		cr := checkFileExecutable(f, workdir, path)
		if !cr.OK {
			return cr, true
		}
		last = cr
	}
	if f.Mode != nil {
		cr := checkFileMode(f, workdir, path)
		if !cr.OK {
			return cr, true
		}
		last = cr
	}
	return last, false
}

// checkFileContent applies the content matchers a file shares with a stream to
// the file's bytes. The file is compared as written: equals and not_equals are
// byte-exact, and the text matchers see CRLF as it is.
func checkFileContent(f *spec.FileAssert, data []byte, env Env) *CheckResult {
	where := strconv.Quote(f.Path)
	text := string(data)
	if f.Line != nil {
		line, ok := selectFileLine(text, *f.Line)
		if !ok {
			return &CheckResult{
				Desc:     fmt.Sprintf("assert file %s line %d", where, *f.Line),
				Expected: fmt.Sprintf("file %s to have a line %d", where, *f.Line),
				Actual:   excerpt(text),
				Hint:     fmt.Sprintf("file %s has only %s; line %d is out of range", where, plural.Count(len(fileLines(text)), "line", "lines"), *f.Line),
			}
		}
		text = line
		where = fmt.Sprintf("%s line %d", where, *f.Line)
	}
	name := "file " + where

	// A count bound turns `contains` or `matches` into an occurrence check
	// (#396), which subsumes presence. The loader has already required a
	// single countable matcher next to it.
	if f.HasCount() {
		target := occurrenceTarget{}
		if f.Matches != nil {
			target.Pattern = *f.Matches
		} else {
			target.Literal = f.Contains[0]
		}
		counted := checkOccurrences(name, text, target, countBounds{Count: f.Count, Min: f.MinCount, Max: f.MaxCount})
		if !counted.OK {
			return counted
		}
		// The count stands in for its own matcher's presence check, not for
		// the negative matchers set beside it, which still have to hold.
		// Presence is not checked again, so count: 0 stays meaningful.
		for _, r := range []*CheckResult{
			checkFileNotContains(where, f.NotContains, text),
			streamNotMatches(name, text, f.NotMatches),
		} {
			if r != nil && !r.OK {
				return r
			}
		}
		return counted
	}

	switch {
	case f.Empty != nil:
		want := *f.Empty
		desc := fmt.Sprintf("assert %s empty: %t", name, want)
		if (len(strings.TrimSpace(text)) == 0) == want {
			return pass(desc)
		}
		return &CheckResult{
			Desc:     desc,
			Expected: fmt.Sprintf("%s empty=%t", name, want),
			Actual:   excerpt(text),
			Hint:     fmt.Sprintf("expected %s to be %s", name, emptiness(want)),
		}
	case f.Equals != nil:
		return checkFileEquals(where, *f.Equals, text)
	case f.EqualsBytes != nil:
		return checkFileEquals(where, *f.EqualsBytes, text)
	case f.NotEquals != nil:
		return checkNotEqualsBytes(name, *f.NotEquals, text)
	case f.NotEqualsBytes != nil:
		return checkNotEqualsBytes(name, *f.NotEqualsBytes, text)
	case f.PermutationOf != nil:
		return checkLineRelation(name, text, *f.PermutationOf, true)
	case f.SubsetOf != nil:
		return checkLineRelation(name, text, *f.SubsetOf, false)
	case len(f.JSON) > 0 || f.JSONLines != nil:
		// A failing json check inherits the "file" artifact from the deferred
		// hook unless checkJSONChecks shaped its own.
		return checkFileJSON(f, data, env)
	case len(f.YAML) > 0:
		return checkJSONChecks(fmt.Sprintf("assert file %q yaml", f.Path), f.Path, data, f.YAML, true, env.Secrets)
	}

	// The text matchers compose: every one that is set must hold.
	var last *CheckResult
	for _, r := range []*CheckResult{
		checkFileContains(where, f.Contains, text),
		checkFileNotContains(where, f.NotContains, text),
		streamMatches(name, text, f.Matches),
		streamNotMatches(name, text, f.NotMatches),
	} {
		if r == nil {
			continue
		}
		if !r.OK {
			return r
		}
		last = r
	}
	return last
}

// checkFileExists evaluates exists:true/false against a stat of path.
func checkFileExists(f *spec.FileAssert, root, path string) *CheckResult {
	desc := fmt.Sprintf("assert file %q exists: %t", f.Path, *f.Exists)
	// StatNoFollow, not os.Stat: a program under test can plant a symlink at the
	// assertion target, and following it would report whether a host file OUTSIDE
	// the workdir exists — the metadata twin of the disclosure ReadFileNoFollow
	// refuses on the read path (issue #16), and the same rule checkFileSize
	// already applies. Binding it to the workdir refuses an ancestor swapped for
	// a link too (issue #430).
	info, err := security.StatNoFollow(root, path)
	// Only a genuine "not exist" result participates in exists:true/false.
	// Permission, I/O, symlink-refusal, and other stat failures are surfaced as
	// an error so users do not debug a "missing file" that is really unreadable (#39).
	if err != nil && !os.IsNotExist(err) {
		return &CheckResult{
			Desc:     desc,
			Expected: fmt.Sprintf("stat-able file %q", f.Path),
			Actual:   err.Error(),
			Hint:     fmt.Sprintf("could not stat file %q: %v", f.Path, err),
		}
	}
	// A directory is not the file this assertion is about. Counting it as one
	// made `exists: true` pass for a tool that produced a directory where a
	// file was expected — the assertion's whole job is to catch that.
	if err == nil && info.IsDir() {
		return &CheckResult{
			Desc:     desc,
			Expected: fmt.Sprintf("file %q exists=%t", f.Path, *f.Exists),
			Actual:   fmt.Sprintf("%q is a directory", f.Path),
			Hint:     fmt.Sprintf("%q exists but is a directory, not a file; use a dir: assertion for it", f.Path),
		}
	}
	exists := err == nil
	if exists == *f.Exists {
		return pass(desc)
	}
	return &CheckResult{
		Desc:     desc,
		Expected: fmt.Sprintf("file %q exists=%t", f.Path, *f.Exists),
		Actual:   fmt.Sprintf("exists=%t", exists),
		Hint:     fmt.Sprintf("expected file %q to %s", f.Path, existence(*f.Exists)),
	}
}

// checkFileContains requires every listed substring to appear in text, or
// returns nil when the matcher is unset. where is the quoted path, with the
// line when one is selected.
func checkFileContains(where string, subs spec.StringList, text string) *CheckResult {
	if subs == nil {
		return nil
	}
	desc := fileContainsDesc(where, subs, true)
	if sub, idx, missing := firstMissing(text, subs); missing {
		return &CheckResult{
			Desc:     desc,
			Expected: fmt.Sprintf("file %s contains %q", where, sub),
			Actual:   excerpt(text),
			Hint:     fmt.Sprintf("the substring %q%s was not present in %s", sub, elementLabel(idx, len(subs)), where),
		}
	}
	return pass(desc)
}

// checkFileNotContains requires every listed substring to be absent from
// text, or returns nil when the matcher is unset.
func checkFileNotContains(where string, subs spec.StringList, text string) *CheckResult {
	if subs == nil {
		return nil
	}
	desc := fileContainsDesc(where, subs, false)
	if sub, idx, present := firstPresent(text, subs); present {
		return &CheckResult{
			Desc:     desc,
			Expected: fmt.Sprintf("file %s without %q", where, sub),
			Actual:   excerpt(text),
			Hint:     fmt.Sprintf("the substring %q%s was unexpectedly present in %s", sub, elementLabel(idx, len(subs)), where),
		}
	}
	return pass(desc)
}

// checkFileExecutable evaluates executable:true/false against path's mode bits.
func checkFileExecutable(f *spec.FileAssert, root, path string) *CheckResult {
	desc := fmt.Sprintf("assert file %q executable: %t", f.Path, *f.Executable)
	// StatNoFollow for the same reason as checkFileExists: the execute bit of a
	// host file outside the workdir is not this assertion's to report.
	info, statErr := security.StatNoFollow(root, path)
	if statErr != nil {
		return &CheckResult{
			Desc:     desc,
			Expected: fmt.Sprintf("readable file %q", f.Path),
			Actual:   statErr.Error(),
			Hint:     fmt.Sprintf("could not stat file %q", f.Path),
		}
	}
	// Every directory carries the execute bit, so reading it as "this is an
	// executable" turned a tool that produced a directory into a passing
	// executable check.
	if info.IsDir() {
		return &CheckResult{
			Desc:     desc,
			Expected: fmt.Sprintf("file %q executable=%t", f.Path, *f.Executable),
			Actual:   fmt.Sprintf("%q is a directory", f.Path),
			Hint:     fmt.Sprintf("%q is a directory, not an executable file; a directory's execute bit means it can be entered", f.Path),
		}
	}
	// What makes a file runnable is per-OS: the mode bits on POSIX, the file
	// extension on Windows, where there is no execute bit to read at all. See
	// executable_unix.go / executable_windows.go.
	if isExecutable(info, path) == *f.Executable {
		return pass(desc)
	}
	hint := fmt.Sprintf("expected file %q to %s executable", f.Path, executability(*f.Executable))
	if extra := executableHint(path); extra != "" {
		hint += "; " + extra
	}
	return &CheckResult{
		Desc:     desc,
		Expected: fmt.Sprintf("file %q executable=%t", f.Path, *f.Executable),
		Actual:   executableActual(info, path),
		Hint:     hint,
	}
}

// checkFileEquals compares text to the expected literal byte-exactly: no CRLF
// or trailing-newline normalization, unlike the stdout equals matcher. A
// round-trip test needs to prove the bytes are identical.
func checkFileEquals(where, want, text string) *CheckResult {
	desc := fmt.Sprintf("assert file %s equals exact bytes", where)
	if text == want {
		return pass(desc)
	}
	return &CheckResult{
		Desc:             desc,
		Expected:         excerpt(want),
		Actual:           excerpt(text),
		Hint:             fmt.Sprintf("file %s did not equal the expected bytes exactly (no CRLF/newline normalization)", where),
		ArtifactExpected: []byte(want),
	}
}

// checkFileEqualsFile compares data byte-exactly to another workdir file.
func checkFileEqualsFile(f *spec.FileAssert, data []byte, env Env) *CheckResult {
	otherPath, err := security.ResolveWorkdirPath("assert.file.equals_file", env.Workdir, *f.EqualsFile)
	if err != nil {
		return &CheckResult{Desc: fmt.Sprintf("assert file %q equals_file %q", f.Path, *f.EqualsFile), Hint: err.Error()}
	}
	// The comparison file is read plainly (not via checkFile's read): the failure
	// artifact is the file under test, and the other file is carried as
	// ArtifactExpected.
	if _, statErr := os.Lstat(otherPath); errors.Is(statErr, fs.ErrNotExist) {
		missing := security.LookInOtherBase(security.Missing("assert.file.equals_file", *f.EqualsFile, security.WorkdirBase, otherPath, statErr), env.Workdir, env.SpecDir)
		return &CheckResult{
			Desc:     fmt.Sprintf("assert file %q equals file %q", f.Path, *f.EqualsFile),
			Expected: fmt.Sprintf("readable file %q", *f.EqualsFile),
			Actual:   "missing",
			Hint:     missing.Error(),
		}
	}
	other, cr := readFile(*f.EqualsFile, env.Workdir, otherPath)
	if cr != nil {
		return cr
	}
	desc := fmt.Sprintf("assert file %q equals file %q", f.Path, *f.EqualsFile)
	if bytes.Equal(data, other) {
		return pass(desc)
	}
	return &CheckResult{
		Desc:             desc,
		Expected:         fmt.Sprintf("bytes identical to %q", *f.EqualsFile),
		Actual:           excerpt(string(data)),
		Hint:             fmt.Sprintf("file %q is not byte-identical to %q (no CRLF/newline normalization)", f.Path, *f.EqualsFile),
		ArtifactExpected: other,
	}
}

func readFile(label, root, path string) ([]byte, *CheckResult) {
	// The program under test may have planted a symlink at the assertion target
	// pointing outside the workdir; reading through it would disclose an arbitrary
	// host file into the report/artifacts, so refuse to follow it (issue #16), and
	// bind the read to the workdir so an ancestor swapped for a link cannot
	// redirect it either (issue #430).
	data, err := security.ReadFileNoFollow(root, path)
	if err != nil {
		return nil, &CheckResult{
			Desc:     fmt.Sprintf("assert file %q", label),
			Expected: fmt.Sprintf("readable file %q", label),
			Actual:   err.Error(),
			Hint:     fmt.Sprintf("could not read file %q", label),
		}
	}
	return data, nil
}

func existence(want bool) string {
	if want {
		return "exist"
	}
	return "not exist"
}

func executability(want bool) string {
	if want {
		return "be"
	}
	return "not be"
}

func checkFileJSON(f *spec.FileAssert, data []byte, env Env) *CheckResult {
	if f.JSONLines != nil {
		return checkJSONLines(f.Path, data, f.JSONLines, env)
	}
	return checkJSONChecks(fmt.Sprintf("assert file %q json", f.Path), f.Path, data, f.JSON, false, env.Secrets)
}

// checkFileMode compares the file's permission bits, setuid/setgid/sticky
// included, with the octal mode the spec names. Like executable it reads the
// path itself, not what a symlink points to.
func checkFileMode(f *spec.FileAssert, root, path string) *CheckResult {
	desc := fmt.Sprintf("assert file %q mode %s", f.Path, *f.Mode)
	want, err := strconv.ParseUint(*f.Mode, 8, 32)
	if err != nil {
		return &CheckResult{Desc: desc, Hint: fmt.Sprintf("mode %q is not an octal file mode", *f.Mode)}
	}
	info, statErr := security.StatNoFollow(root, path)
	if statErr != nil {
		return &CheckResult{
			Desc:     desc,
			Expected: fmt.Sprintf("readable file %q", f.Path),
			Actual:   statErr.Error(),
			Hint:     fmt.Sprintf("could not stat file %q", f.Path),
		}
	}
	got := permBits(info.Mode())
	if runtime.GOOS == "windows" {
		return &CheckResult{
			Desc:     desc,
			Expected: fmt.Sprintf("mode %04o", want),
			Actual:   fmt.Sprintf("mode %04o as Windows reports it", got),
			Hint:     "Windows keeps no POSIX permission bits, so mode cannot be checked there; skip this step on Windows (skip: {os: windows})",
		}
	}
	if uint64(got) == want {
		return pass(desc)
	}
	return &CheckResult{
		Desc:     desc,
		Expected: fmt.Sprintf("mode %04o", want),
		Actual:   fmt.Sprintf("mode %04o", got),
		Hint:     fmt.Sprintf("file %q has mode %04o, not %04o", f.Path, got, want),
	}
}

// permBits returns the permission bits of m in the octal layout chmod uses:
// the setuid, setgid, and sticky bits as 04000, 02000, and 01000.
func permBits(m os.FileMode) uint32 {
	bits := uint32(m.Perm())
	if m&os.ModeSetuid != 0 {
		bits |= 0o4000
	}
	if m&os.ModeSetgid != 0 {
		bits |= 0o2000
	}
	if m&os.ModeSticky != 0 {
		bits |= 0o1000
	}
	return bits
}

// fileLines splits file content into the lines line: N addresses. A line ends
// at "\n", and a "\r" right before it is part of that line ending; any other
// carriage return is content and stays, so a file is still read as written.
// The last line needs no newline.
func fileLines(s string) []string {
	if s == "" {
		return nil
	}
	lines := strings.Split(strings.TrimSuffix(s, "\n"), "\n")
	for i := range lines {
		if i < len(lines)-1 || strings.HasSuffix(s, "\n") {
			lines[i] = strings.TrimSuffix(lines[i], "\r")
		}
	}
	return lines
}

// selectFileLine returns line n (1-based) of file content, by fileLines.
func selectFileLine(s string, n int) (string, bool) {
	lines := fileLines(s)
	if n < 1 || n > len(lines) {
		return "", false
	}
	return lines[n-1], true
}

// checkNotEqualsBytes passes when text differs from want in any byte.
func checkNotEqualsBytes(name, want, text string) *CheckResult {
	desc := fmt.Sprintf("assert %s does not equal exact bytes", name)
	if text != want {
		return pass(desc)
	}
	return &CheckResult{
		Desc:     desc,
		Expected: fmt.Sprintf("%s different from the given bytes", name),
		Actual:   excerpt(text),
		Hint:     fmt.Sprintf("%s unexpectedly equaled the given bytes exactly", name),
	}
}
