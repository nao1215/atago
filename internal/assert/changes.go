package assert

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/bmatcuk/doublestar/v4"
	"github.com/nao1215/atago/internal/fsdelta"
	"github.com/nao1215/atago/internal/fskind"
	"github.com/nao1215/atago/internal/runner"
	cmdrunner "github.com/nao1215/atago/internal/runner/cmd"
	"github.com/nao1215/atago/internal/security"
	"github.com/nao1215/atago/internal/spec"
)

// checkChanges evaluates the workdir-delta assertion target (#70): the exact
// set of files the immediately preceding run/pty step created, modified, and
// deleted. Each set field is EXHAUSTIVE in both directions — every observed
// path must be matched by an entry, and every entry must match at least one
// observed path — so `modified: []` asserts "modified nothing". An omitted
// (nil) field is unconstrained. Paths are compared with forward slashes, so the
// same spec passes on Windows.
func checkChanges(c *spec.ChangesAssert, res *runner.Result, env Env) *CheckResult {
	desc := "assert changes"
	if res == nil || res.Changes == nil {
		return &CheckResult{
			Desc: desc,
			Hint: "no workdir delta was recorded; a changes assert must immediately follow a run/pty step",
		}
	}
	d := withoutInternalDirs(c, res.Changes)

	created, createdIgnored := ignorePaths(c.Ignore, d.Created)
	modified, modifiedIgnored := ignorePaths(c.Ignore, d.Modified)
	deleted, deletedIgnored := ignorePaths(c.Ignore, d.Deleted)

	var problems []string
	// A directory the scan could not list hides whatever the step did under
	// it, so no exhaustive claim about the delta can be checked. An ignore glob
	// that covers the directory takes it out of the assertion like any path.
	unscanned, _ := ignorePaths(c.Ignore, d.Unscanned)
	for _, dir := range unscanned {
		problems = append(problems, fmt.Sprintf("directory %q could not be read before or after the step, so what changed under it is unknown; give it read and search permission again before the step ends, or leave it out with ignore:", dir))
	}
	checkCategory("created", c.Created, created, &problems, env.Workdir)
	checkCategory("modified", c.Modified, modified, &problems, env.Workdir)
	checkCategory("deleted", c.Deleted, deleted, &problems, env.Workdir)

	if len(problems) == 0 {
		return pass(desc)
	}
	sort.Strings(problems)
	ignored := append(append(createdIgnored, modifiedIgnored...), deletedIgnored...)
	return &CheckResult{
		Desc:     desc,
		Expected: describeChangesExpected(c),
		Actual:   describeChangesActual(created, modified, deleted, ignored, unscanned),
		Hint:     strings.Join(problems, "; "),
	}
}

// internalDirs are the directories atago itself makes in the workdir for its
// own isolation, which a delta does not report unless an entry names them.
// .atago-runtime is the XDG_RUNTIME_DIR sandbox_home hands a child: the
// sockets and locks a program keeps there (a file manager's IPC socket) are
// a side effect of atago's sandbox, not something the step was asked to
// produce. .atago-home is not one of them: it is the child's home, and the
// config a CLI writes there is an effect of the step a spec can pin.
var internalDirs = []string{cmdrunner.SandboxRuntimeDirName}

// withoutInternalDirs drops the paths under an internal directory from the
// delta, unless an entry of created, modified, or deleted is written under
// that directory: a spec that names it is asking about it.
func withoutInternalDirs(c *spec.ChangesAssert, d *fsdelta.Delta) *fsdelta.Delta {
	var drop []string
	for _, dir := range internalDirs {
		if !entriesName(c, dir) {
			drop = append(drop, dir)
		}
	}
	if len(drop) == 0 {
		return d
	}
	keep := func(paths []string) []string {
		out := make([]string, 0, len(paths))
		for _, p := range paths {
			if !underAny(drop, p) {
				out = append(out, p)
			}
		}
		return out
	}
	out := *d
	out.Created, out.Modified, out.Deleted, out.Unscanned = keep(d.Created), keep(d.Modified), keep(d.Deleted), keep(d.Unscanned)
	return &out
}

// entriesName reports whether an entry of the assertion is written under dir.
func entriesName(c *spec.ChangesAssert, dir string) bool {
	for _, list := range []*spec.StringList{c.Created, c.Modified, c.Deleted} {
		if list == nil {
			continue
		}
		for _, e := range *list {
			if underAny([]string{dir}, strings.TrimPrefix(e, "./")) {
				return true
			}
		}
	}
	return false
}

// underAny reports whether p is one of dirs or a path below one of them.
func underAny(dirs []string, p string) bool {
	for _, dir := range dirs {
		if p == dir || strings.HasPrefix(p, dir+"/") {
			return true
		}
	}
	return false
}

// ignorePaths splits the observed paths into those the assertion is about and
// those an ignore glob drops (#327). The filtering happens before the
// categories are compared, so an ignored path is neither an unexpected
// observation nor something that can satisfy an entry: it is simply not part
// of the delta the assertion is about. The dropped paths are returned too,
// because a failure block that renders the delta must render the judged one —
// and then say what ignore removed, or the evidence contradicts the verdict.
func ignorePaths(ignore spec.StringList, observed []string) (kept, dropped []string) {
	if len(ignore) == 0 {
		return observed, nil
	}
	pats := make([]string, len(ignore))
	for i, p := range ignore {
		pats[i] = strings.TrimPrefix(p, "./")
	}
	kept = make([]string, 0, len(observed))
	for _, obs := range observed {
		if matchesAny(pats, obs) {
			dropped = append(dropped, obs)
		} else {
			kept = append(kept, obs)
		}
	}
	return kept, dropped
}

// checkCategory enforces the exhaustive-set semantics for one category. A nil
// entries pointer leaves the category unconstrained; a non-nil (possibly empty)
// list requires an exact, bidirectional cover.
func checkCategory(name string, entries *spec.StringList, observed []string, problems *[]string, workdir string) {
	if entries == nil {
		return
	}
	// Normalize a single leading "./": observed paths are workdir-relative
	// without it, so "./out.txt" must match the observed "out.txt". Safe for
	// globs like "site/**".
	pats := make([]string, len(*entries))
	for i, p := range *entries {
		pats[i] = strings.TrimPrefix(p, "./")
	}
	for _, obs := range observed {
		if !matchesAny(pats, obs) {
			*problems = append(*problems, fmt.Sprintf("unexpected %s file %q (no entry matches it)", name, obs))
		}
	}
	for _, pat := range pats {
		if !patternMatchesAny(pat, observed) {
			msg := fmt.Sprintf("%s entry %q matched no file the step %s", name, pat, name)
			if note := globMetaNote(pat); note != "" {
				msg += "; " + note
			} else if note := untrackedKindNote(workdir, pat); note != "" {
				msg += "; " + note
			}
			*problems = append(*problems, msg)
		}
	}
}

// untrackedKindNote explains the other baffling case: the named path IS in the
// workdir, but as something a delta does not track. fsdelta scans regular files
// and symlinks, so a directory a generator created — or a named pipe or socket a
// program left behind — is invisible to created/modified/deleted, and the failure
// otherwise reads as "the tool never made it" while the author can see it right
// there. Returns "" when the path is absent, is tracked, or the entry is a glob
// (globMetaNote covers that case).
func untrackedKindNote(workdir, pat string) string {
	if workdir == "" {
		return ""
	}
	// Through the shared resolver, not a bare join: a `changes:` entry is
	// author-written, and probing it unconfined let the hint answer "does this
	// exist, and what is it" about a path outside the scenario workdir.
	full, err := security.ResolveWorkdirPath("assert.changes", workdir, pat)
	if err != nil {
		return ""
	}
	info, err := os.Lstat(full)
	if err != nil {
		return ""
	}
	mode := info.Mode()
	if mode.IsRegular() || mode&os.ModeSymlink != 0 {
		return ""
	}
	note := fmt.Sprintf("note: %q exists as a %s, and a workdir delta tracks only regular files and symlinks", pat, fskind.Name(mode))
	if mode.IsDir() {
		note += "; name the files inside it, or assert it with dir:"
	}
	return note
}

// globMetaNote explains a common footgun: a changes entry is a doublestar glob,
// so an unescaped `[ ] * ?` is a metacharacter, not a literal filename byte. When
// such an entry matches nothing the failure is otherwise baffling (the Expected
// and Actual read identically), so we point at the first metacharacter and show
// the escaped spelling that would match a literal filename. It returns "" when
// the entry has no unescaped metacharacter.
func globMetaNote(pat string) string {
	meta := firstUnescapedGlobMeta(pat)
	if meta == 0 {
		return ""
	}
	return fmt.Sprintf(`note: %q is a glob metacharacter — write "%s" to match a literal filename`, string(meta), escapeGlobMeta(pat))
}

// firstUnescapedGlobMeta returns the first unescaped glob metacharacter in pat,
// or 0 when there is none. A backslash escapes the following byte, so an entry
// the author already escaped correctly (e.g. `a\{1\}.txt`) reports none and gets
// no note. The set matches doublestar's metacharacters: the `{ }` brace
// alternation must be here too, or a literal file named `{1}.txt` can never be
// matched by its own name and the failure stays baffling with no note.
func firstUnescapedGlobMeta(pat string) byte {
	for i := 0; i < len(pat); i++ {
		if pat[i] == '\\' {
			i++ // skip the escaped byte
			continue
		}
		switch pat[i] {
		case '[', ']', '*', '?', '{', '}':
			return pat[i]
		}
	}
	return 0
}

// escapeGlobMeta returns a doublestar pattern that matches pat as a literal
// filename by backslash-escaping every byte doublestar treats specially —
// including the backslash itself. Escaping the backslash matters: without it a
// pat that already contains one (e.g. `\0*`) would produce `\0\*`, which matches
// the 2-byte name `0*`, not the literal `\0*` the author typed. A suggestion
// that fails to match the very name it was derived from is worse than none.
func escapeGlobMeta(pat string) string {
	var b strings.Builder
	for i := 0; i < len(pat); i++ {
		switch pat[i] {
		case '\\', '[', ']', '*', '?', '{', '}':
			b.WriteByte('\\')
		}
		b.WriteByte(pat[i])
	}
	return b.String()
}

// matchesAny reports whether p matches at least one pattern (exact path, a
// single-level `*` glob, or a `**` doublestar that crosses `/`), always
// /-separated. A backslash escapes a literal metacharacter (`\[`, `\?`, `\*`).
func matchesAny(pats []string, p string) bool {
	for _, pat := range pats {
		if ok, _ := doublestar.Match(pat, p); ok {
			return true
		}
	}
	return false
}

// patternMatchesAny reports whether pat matches at least one observed path.
func patternMatchesAny(pat string, paths []string) bool {
	for _, p := range paths {
		if ok, _ := doublestar.Match(pat, p); ok {
			return true
		}
	}
	return false
}

// describeChangesExpected renders the asserted delta for the failure block.
func describeChangesExpected(c *spec.ChangesAssert) string {
	var parts []string
	if c.Created != nil {
		parts = append(parts, "created "+bracket(*c.Created))
	}
	if c.Modified != nil {
		parts = append(parts, "modified "+bracket(*c.Modified))
	}
	if c.Deleted != nil {
		parts = append(parts, "deleted "+bracket(*c.Deleted))
	}
	return strings.Join(parts, ", ")
}

// describeChangesActual renders the delta the assertion judged — the ignore
// globs already applied — and names what they dropped. Rendering the raw delta
// put an ignored path inside "created [...]" as evidence while the exhaustive
// entry list that omits it raised no problem, leaving the reader a claim and
// an observation that could not both be true.
func describeChangesActual(created, modified, deleted, ignored, unscanned []string) string {
	s := fmt.Sprintf("created %s, modified %s, deleted %s",
		bracket(created), bracket(modified), bracket(deleted))
	if len(ignored) > 0 {
		sort.Strings(ignored)
		s += ", ignored " + bracket(ignored)
	}
	if len(unscanned) > 0 {
		s += ", unreadable directories " + bracket(unscanned)
	}
	return s
}

// bracket renders a path list as "[a, b]" (or "[]" when empty).
func bracket(items []string) string {
	return "[" + strings.Join(items, ", ") + "]"
}
