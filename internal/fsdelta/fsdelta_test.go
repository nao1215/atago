package fsdelta

import (
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"sort"
	"testing"
	"time"
)

func write(t *testing.T, root, rel, content string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// TestDiff_CreatedModifiedDeletedUntouched exercises every category plus nested
// directories, and proves an untouched file appears in none of them (#70).
func TestDiff_CreatedModifiedDeletedUntouched(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	write(t, root, "keep.txt", "same")
	write(t, root, "change.txt", "before")
	write(t, root, "gone.txt", "bye")
	write(t, root, "nested/old.txt", "old")

	pre, err := Scan(root)
	if err != nil {
		t.Fatalf("pre scan: %v", err)
	}

	// keep.txt untouched; change.txt modified; gone.txt & nested/old.txt deleted;
	// nested/new.css created.
	write(t, root, "change.txt", "after")
	if err := os.Remove(filepath.Join(root, "gone.txt")); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(root, "nested", "old.txt")); err != nil {
		t.Fatal(err)
	}
	write(t, root, "nested/new.css", "body{}")

	post, err := Scan(root)
	if err != nil {
		t.Fatalf("post scan: %v", err)
	}

	got := Diff(pre, post)
	want := Delta{
		Created:  []string{"nested/new.css"},
		Modified: []string{"change.txt"},
		Deleted:  []string{"gone.txt", "nested/old.txt"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Diff() = %+v, want %+v", got, want)
	}
}

// TestScan_ForwardSlashKeys proves nested paths are keyed with forward slashes
// on every OS, so a spec's globs compare in one space (#70).
func TestScan_ForwardSlashKeys(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	write(t, root, "a/b/c.txt", "x")
	snap, err := Scan(root)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if _, ok := snap["a/b/c.txt"]; !ok {
		t.Errorf("key = %v, want a/b/c.txt (forward slashes)", keys(snap))
	}
}

// TestScan_SkipsDirectoriesOnly proves directories are not tracked as files: an
// empty directory produces no snapshot entry (a rename is delete+create) (#70).
func TestScan_SkipsDirectoriesOnly(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "emptydir"), 0o755); err != nil {
		t.Fatal(err)
	}
	snap, err := Scan(root)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if len(snap) != 0 {
		t.Errorf("snapshot = %v, want empty (directories are not files)", keys(snap))
	}
}

func keys(m Snapshot) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

// TestScan_MissingRootReturnsEmpty covers the os.IsNotExist branch: scanning a
// root that does not exist yields an empty snapshot and no error, so a step that
// never created its workdir does not turn a `changes:` assertion into an engine
// error.
func TestScan_MissingRootReturnsEmpty(t *testing.T) {
	t.Parallel()
	snap, err := Scan(filepath.Join(t.TempDir(), "does-not-exist"))
	if err != nil {
		t.Fatalf("Scan(missing) error = %v, want nil", err)
	}
	if len(snap) != 0 {
		t.Errorf("Scan(missing) = %v, want empty snapshot", snap)
	}
}

// TestScan_TracksSymlinksByTarget proves a symlink is tracked by the target it
// names, not by the content behind it: a step that plants a link has to show up
// in `created:` instead of slipping past an exhaustive assertion, and the
// fingerprint must not be the target file's digest (that would report the link
// and its target as the same content, and would follow a link out of the
// workdir).
func TestScan_TracksSymlinksByTarget(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("symlink creation is restricted on Windows")
	}
	root := t.TempDir()
	target := filepath.Join(root, "regular.txt")
	if err := os.WriteFile(target, []byte("data"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(root, "link.txt")); err != nil {
		t.Fatal(err)
	}
	snap, err := Scan(root)
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	got, ok := snap["link.txt"]
	if !ok {
		t.Fatalf("symlink should be tracked, snapshot = %v", snap)
	}
	if want := "symlink:" + filepath.ToSlash(target); got != want {
		t.Errorf("symlink fingerprint = %q, want %q", got, want)
	}
	regular, ok := snap["regular.txt"]
	if !ok {
		t.Fatalf("regular file should be tracked, snapshot = %v", snap)
	}
	if regular == got {
		t.Errorf("symlink and its target share a fingerprint %q", got)
	}
}

// TestDiff_SymlinkLifecycle drives a symlink through create, retarget, and
// delete. Retargeting is a modification because the observable thing a symlink
// carries is where it points.
func TestDiff_SymlinkLifecycle(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("symlink creation is restricted on Windows")
	}
	root := t.TempDir()
	write(t, root, "v1.txt", "one")
	write(t, root, "v2.txt", "two")
	link := filepath.Join(root, "current")

	empty, err := Scan(root)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if err := os.Symlink("v1.txt", link); err != nil {
		t.Fatal(err)
	}
	created, err := Scan(root)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if d := Diff(empty, created); !reflect.DeepEqual(d.Created, []string{"current"}) {
		t.Errorf("creating a symlink: Created = %v, want [current]", d.Created)
	}

	if err := os.Remove(link); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("v2.txt", link); err != nil {
		t.Fatal(err)
	}
	retargeted, err := Scan(root)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	d := Diff(created, retargeted)
	if !reflect.DeepEqual(d.Modified, []string{"current"}) {
		t.Errorf("retargeting a symlink: Modified = %v, want [current]", d.Modified)
	}
	if len(d.Created) != 0 || len(d.Deleted) != 0 {
		t.Errorf("retargeting a symlink: Created = %v, Deleted = %v, want both empty", d.Created, d.Deleted)
	}

	if err := os.Remove(link); err != nil {
		t.Fatal(err)
	}
	removed, err := Scan(root)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if d := Diff(retargeted, removed); !reflect.DeepEqual(d.Deleted, []string{"current"}) {
		t.Errorf("removing a symlink: Deleted = %v, want [current]", d.Deleted)
	}
}

// TestDiff_SymlinkContentChangeIsNotALinkChange pins that writing through a
// symlink is a modification of the target file, not of the link: the link still
// points where it did.
func TestDiff_SymlinkContentChangeIsNotALinkChange(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("symlink creation is restricted on Windows")
	}
	root := t.TempDir()
	write(t, root, "real.txt", "before")
	if err := os.Symlink("real.txt", filepath.Join(root, "link")); err != nil {
		t.Fatal(err)
	}
	pre, err := Scan(root)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	write(t, root, "real.txt", "after")
	post, err := Scan(root)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	d := Diff(pre, post)
	if !reflect.DeepEqual(d.Modified, []string{"real.txt"}) {
		t.Errorf("Modified = %v, want [real.txt]", d.Modified)
	}
}

// TestDiff_Antisymmetry is a metamorphic law: swapping the two snapshots turns
// every Created into a Deleted and vice versa, while the Modified set is
// unchanged (only its membership flips direction, not the paths). A break here
// would mean the delta reports the wrong verb for a change.
func TestDiff_Antisymmetry(t *testing.T) {
	t.Parallel()
	pre := Snapshot{"keep": "h", "changed": "old", "onlypre": "x"}
	post := Snapshot{"keep": "h", "changed": "new", "onlypost": "y"}

	fwd := Diff(pre, post)
	rev := Diff(post, pre)

	if !reflect.DeepEqual(fwd.Created, rev.Deleted) {
		t.Errorf("forward Created %v != reverse Deleted %v", fwd.Created, rev.Deleted)
	}
	if !reflect.DeepEqual(fwd.Deleted, rev.Created) {
		t.Errorf("forward Deleted %v != reverse Created %v", fwd.Deleted, rev.Created)
	}
	fm, rm := append([]string(nil), fwd.Modified...), append([]string(nil), rev.Modified...)
	sort.Strings(fm)
	sort.Strings(rm)
	if !reflect.DeepEqual(fm, rm) {
		t.Errorf("Modified set differs by direction: %v vs %v", fm, rm)
	}
	if len(fwd.Modified) != 1 || fwd.Modified[0] != "changed" {
		t.Errorf("Modified = %v, want [changed]", fwd.Modified)
	}
}

// TestDiff_RenameIsDeletePlusCreate pins the documented v1 semantics: a
// content-preserving rename is reported as a delete of the old path and a
// create of the new one, never as a single move.
func TestDiff_RenameIsDeletePlusCreate(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	write(t, root, "a.txt", "same-bytes")
	pre, err := Scan(root)
	if err != nil {
		t.Fatalf("pre scan: %v", err)
	}
	if err := os.Rename(filepath.Join(root, "a.txt"), filepath.Join(root, "b.txt")); err != nil {
		t.Fatal(err)
	}
	post, err := Scan(root)
	if err != nil {
		t.Fatalf("post scan: %v", err)
	}
	got := Diff(pre, post)
	want := Delta{Created: []string{"b.txt"}, Deleted: []string{"a.txt"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("rename Diff() = %+v, want %+v", got, want)
	}
}

// TestDiff_DeleteRecreateIdenticalIsNoChange proves the delta is content-based,
// not timestamp-based: deleting a file and recreating it with identical bytes
// reports no change, so a step that rewrites a file to the same content does not
// churn a `changes:` assertion.
func TestDiff_DeleteRecreateIdenticalIsNoChange(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	write(t, root, "f.txt", "content")
	pre, err := Scan(root)
	if err != nil {
		t.Fatalf("pre scan: %v", err)
	}
	if err := os.Remove(filepath.Join(root, "f.txt")); err != nil {
		t.Fatal(err)
	}
	write(t, root, "f.txt", "content")
	post, err := Scan(root)
	if err != nil {
		t.Fatalf("post scan: %v", err)
	}
	if d := Diff(pre, post); len(d.Created)+len(d.Modified)+len(d.Deleted) != 0 {
		t.Errorf("delete+recreate identical Diff() = %+v, want all empty", d)
	}
}

// TestScan_EmptyFileAndTruncation covers the zero-byte boundary: an empty file
// is a tracked create (distinct from a deleted file, which is absent), and
// truncating a file to empty is a modification.
func TestScan_EmptyFileAndTruncation(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	write(t, root, "shrink.txt", "not empty yet")
	pre, err := Scan(root)
	if err != nil {
		t.Fatalf("pre scan: %v", err)
	}
	write(t, root, "empty.txt", "")
	write(t, root, "shrink.txt", "")
	post, err := Scan(root)
	if err != nil {
		t.Fatalf("post scan: %v", err)
	}
	got := Diff(pre, post)
	want := Delta{Created: []string{"empty.txt"}, Modified: []string{"shrink.txt"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("empty-file Diff() = %+v, want %+v", got, want)
	}
}

// TestScan_UnreadableFileStillTracked proves a created regular file that cannot
// be read (mode 000) is not silently dropped: it is recorded so `created: []`
// cannot pass for a step that planted an unreadable file, and its deletion is
// reported too. An unreadable file present in both snapshots is unchanged.
func TestScan_UnreadableFileStillTracked(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("Unix file modes; chmod 000 does not deny reads the same way on Windows")
	}
	if os.Geteuid() == 0 {
		t.Skip("root bypasses mode 000 read permission")
	}
	root := t.TempDir()
	pre, err := Scan(root)
	if err != nil {
		t.Fatalf("pre scan: %v", err)
	}
	locked := filepath.Join(root, "locked.txt")
	if err := os.WriteFile(locked, []byte("secret"), 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o600) })
	post, err := Scan(root)
	if err != nil {
		t.Fatalf("post scan: %v", err)
	}
	got := Diff(pre, post)
	if want := []string{"locked.txt"}; !reflect.DeepEqual(got.Created, want) {
		t.Errorf("created = %v, want %v (an unreadable created file must be reported)", got.Created, want)
	}
	// Deletion of an unreadable file is reported as the mirror.
	if rev := Diff(post, pre); !reflect.DeepEqual(rev.Deleted, []string{"locked.txt"}) {
		t.Errorf("deleted = %v, want [locked.txt]", rev.Deleted)
	}
	// Unreadable in both snapshots: unchanged, reported nowhere.
	if stable := Diff(post, post); len(stable.Created)+len(stable.Modified)+len(stable.Deleted) != 0 {
		t.Errorf("unreadable-in-both should be unchanged, got %+v", stable)
	}
}

// TestDiff_UnreadableDirectoryIsUnscanned is a regression: a directory the scan
// could not list was skipped in silence, so a step that created a file in a new
// directory and then removed the directory's read permission reported no change
// at all, and `changes: {created: []}` passed. The directory is reported as
// unscanned, in both directions, and what was under it is not invented as
// created or deleted.
func TestDiff_UnreadableDirectoryIsUnscanned(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("Unix file modes; chmod 000 does not deny listing on Windows")
	}
	if os.Geteuid() == 0 {
		t.Skip("root bypasses mode 000 read permission")
	}
	root := t.TempDir()
	write(t, root, "keep.txt", "k")
	pre, err := Scan(root)
	if err != nil {
		t.Fatalf("pre scan: %v", err)
	}
	write(t, root, "hidden/new.txt", "planted")
	hidden := filepath.Join(root, "hidden")
	if err := os.Chmod(hidden, 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(hidden, 0o755) })
	post, err := Scan(root)
	if err != nil {
		t.Fatalf("post scan: %v", err)
	}
	got := Diff(pre, post)
	if !reflect.DeepEqual(got.Unscanned, []string{"hidden"}) {
		t.Errorf("unscanned = %v, want [hidden]: an unlisted directory must not read as no change", got.Unscanned)
	}
	if len(got.Created)+len(got.Modified)+len(got.Deleted) != 0 {
		t.Errorf("delta = %+v, want nothing invented under the unscanned directory", got)
	}
	// Readable before, unreadable after: the files under it are unknown, not deleted.
	if err := os.Chmod(hidden, 0o755); err != nil {
		t.Fatal(err)
	}
	open, err := Scan(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(hidden, 0o000); err != nil {
		t.Fatal(err)
	}
	if rev := Diff(open, post); len(rev.Deleted) != 0 || !reflect.DeepEqual(rev.Unscanned, []string{"hidden"}) {
		t.Errorf("readable→unreadable delta = %+v, want hidden unscanned and nothing deleted", rev)
	}
	// Unreadable in both: still unscanned, since its contents may have changed.
	if stable := Diff(post, post); !reflect.DeepEqual(stable.Unscanned, []string{"hidden"}) {
		t.Errorf("unreadable-in-both unscanned = %v, want [hidden]", stable.Unscanned)
	}
}

// TestDiff_FileReplacedByDirectoryAndReverse covers a name changing kind: a file
// replaced by a directory of the same name deletes the file and creates the
// directory's contents, and the reverse deletes the contents and creates the
// file. Directories themselves are never tracked, only the regular files.
func TestDiff_FileReplacedByDirectoryAndReverse(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	write(t, root, "foo", "i am a file")
	pre, err := Scan(root)
	if err != nil {
		t.Fatalf("pre scan: %v", err)
	}
	if err := os.Remove(filepath.Join(root, "foo")); err != nil {
		t.Fatal(err)
	}
	write(t, root, "foo/bar.txt", "now a dir")
	post, err := Scan(root)
	if err != nil {
		t.Fatalf("post scan: %v", err)
	}
	got := Diff(pre, post)
	want := Delta{Created: []string{"foo/bar.txt"}, Deleted: []string{"foo"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("file->dir Diff() = %+v, want %+v", got, want)
	}
	// The reverse must be the mirror image.
	rev := Diff(post, pre)
	wantRev := Delta{Created: []string{"foo"}, Deleted: []string{"foo/bar.txt"}}
	if !reflect.DeepEqual(rev, wantRev) {
		t.Errorf("dir->file Diff() = %+v, want %+v", rev, wantRev)
	}
}

// TestScan_BrokenAndCyclicSymlinksNoCrash proves Scan never follows a symlink
// into a crash or infinite loop: a dangling link and a self-referential cyclic
// link are both recorded by the target they name, which is exactly why they are
// safe to track — the target is read, never resolved.
func TestScan_BrokenAndCyclicSymlinksNoCrash(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("symlink creation is restricted on Windows")
	}
	root := t.TempDir()
	write(t, root, "real.txt", "data")
	if err := os.Symlink(filepath.Join(root, "missing-target"), filepath.Join(root, "broken")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(root, "loop"), filepath.Join(root, "loop")); err != nil {
		t.Fatal(err)
	}
	snap, err := Scan(root)
	if err != nil {
		t.Fatalf("Scan with broken/cyclic symlinks: %v", err)
	}
	if _, ok := snap["real.txt"]; !ok {
		t.Errorf("regular file should be tracked, snapshot = %v", keys(snap))
	}
	for _, link := range []string{"broken", "loop"} {
		if _, ok := snap[link]; !ok {
			t.Errorf("symlink %q should be tracked, snapshot = %v", link, keys(snap))
		}
	}
}

// TestDiff_MetadataOnlyChangeNotDetected pins that the delta is purely
// content-based: a chmod-only or mtime-only change leaves the hash unchanged and
// is reported nowhere, so `changes:` does not flag a file whose bytes are equal.
// TestDiff_TimestampOnlyChangeNotDetected pins what stays outside the delta: a
// file whose mtime moved but whose content and permissions did not is untouched.
// Timestamps are not behavior a spec can assert anywhere else in atago, and a
// step that merely reads a file would otherwise show up as modifying it.
// Permission bits are the opposite case — atago already treats the execute bit
// as observable in file: {executable: ...} — and are covered by the specimen
// table below.
func TestDiff_TimestampOnlyChangeNotDetected(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	write(t, root, "time.txt", "bytes")
	pre, err := Scan(root)
	if err != nil {
		t.Fatalf("pre scan: %v", err)
	}
	old := time.Now().Add(-48 * time.Hour)
	if err := os.Chtimes(filepath.Join(root, "time.txt"), old, old); err != nil {
		t.Fatal(err)
	}
	post, err := Scan(root)
	if err != nil {
		t.Fatalf("post scan: %v", err)
	}
	if d := Diff(pre, post); len(d.Created)+len(d.Modified)+len(d.Deleted) != 0 {
		t.Errorf("timestamp-only Diff() = %+v, want all empty", d)
	}
}

// entrySpecimen is one kind of filesystem entry the workdir delta has to have a
// decision about. Every kind states whether a delta tracks it and, when it does
// not, why — a kind nobody decided about fails the table below instead of
// falling silently through the walk's kind filter, which is how a permission
// change and a FIFO came to pass an exhaustive `modified: []`.
type entrySpecimen struct {
	name string
	// plant creates the entry at path.
	plant func(t *testing.T, path string)
	// mutate makes the smallest observable change to an existing entry. nil
	// means the kind has no in-place change to make, which is itself a decision.
	mutate func(t *testing.T, path string)
	// tracked says whether Scan records the entry at all. An untracked kind must
	// say why in reason.
	tracked bool
	reason  string
	// skip reports that this host cannot carry the specimen (a kind Windows has
	// no equivalent of, a node only root can create).
	skip func() string
	// root, when set, supplies the scanned directory instead of t.TempDir(). A
	// unix socket needs one: its path must fit in sockaddr_un.sun_path (~104
	// bytes), and macOS puts t.TempDir() under a long /var/folders path that
	// already spends most of the budget before the test name is appended.
	root func(t *testing.T) string
}

// specimenRoot is the directory a specimen's entry is planted in.
func (sp entrySpecimen) specimenRoot(t *testing.T) string {
	t.Helper()
	if sp.root != nil {
		return sp.root(t)
	}
	return t.TempDir()
}

// shortTempDir is a temp directory whose path stays short: no test name, so a
// unix socket bound inside it fits in sun_path on macOS as well as Linux.
func shortTempDir(t *testing.T) string {
	t.Helper()
	//nolint:usetesting // t.TempDir() embeds the test name, and a unix socket bound
	// inside the result would overflow sun_path on macOS. The short prefix is the point.
	dir, err := os.MkdirTemp("", "atg")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	return dir
}

func entrySpecimens() []entrySpecimen {
	posixOnly := func(what string) func() string {
		return func() string {
			if runtime.GOOS == "windows" {
				return "no " + what + " on Windows"
			}
			return ""
		}
	}
	chmodTo := func(mode os.FileMode) func(*testing.T, string) {
		return func(t *testing.T, path string) {
			t.Helper()
			if err := os.Chmod(path, mode); err != nil {
				t.Fatal(err)
			}
		}
	}
	return []entrySpecimen{
		{
			name:    "regular file content",
			plant:   func(t *testing.T, path string) { t.Helper(); writeFileAt(t, path, "before", 0o644) },
			mutate:  func(t *testing.T, path string) { t.Helper(); writeFileAt(t, path, "after", 0o644) },
			tracked: true,
		},
		{
			name:    "regular file permissions",
			plant:   func(t *testing.T, path string) { t.Helper(); writeFileAt(t, path, "same", 0o644) },
			mutate:  chmodTo(0o777),
			tracked: true,
			skip:    posixOnly("meaningful POSIX mode bits"),
		},
		{
			name:    "unreadable regular file",
			plant:   func(t *testing.T, path string) { t.Helper(); writeFileAt(t, path, "secret", 0o000) },
			mutate:  chmodTo(0o644),
			tracked: true,
			skip: func() string {
				if runtime.GOOS == "windows" {
					return "chmod 000 does not deny reads on Windows"
				}
				if os.Geteuid() == 0 {
					return "root bypasses mode 000"
				}
				return ""
			},
		},
		{
			name:    "symlink",
			plant:   func(t *testing.T, path string) { t.Helper(); symlinkAt(t, "target-a", path) },
			mutate:  func(t *testing.T, path string) { t.Helper(); relinkAt(t, "target-b", path) },
			tracked: true,
			skip:    posixOnly("unprivileged symlinks"),
		},
		{
			name:    "named pipe",
			plant:   func(t *testing.T, path string) { t.Helper(); mkfifoAt(t, path, 0o644) },
			mutate:  chmodTo(0o600),
			tracked: true,
			skip:    posixOnly("named pipes"),
		},
		{
			name:    "unix socket",
			plant:   func(t *testing.T, path string) { t.Helper(); socketAt(t, path) },
			mutate:  chmodTo(0o600),
			tracked: true,
			skip:    posixOnly("unix sockets"),
			root:    shortTempDir,
		},
		{
			name:  "directory",
			plant: func(t *testing.T, path string) { t.Helper(); mkdirAt(t, path, 0o755) },
			// A directory is not a file the assertion reasons about: an empty one
			// is not a change anybody writes `created:` for, and every file inside
			// it is reported on its own. A rename stays delete+create of the files.
			tracked: false,
			reason:  "directories are deliberately out of scope; their contents are tracked individually",
		},
	}
}

// TestScan_EveryEntryKindIsDecided crosses each entry kind with the four things
// a step can do to it, so no kind can reach the delta without a stated
// expectation. The permission and non-regular rows are the ones that used to
// pass an exhaustive `modified: []` while the step plainly changed the workdir.
func TestScan_EveryEntryKindIsDecided(t *testing.T) {
	t.Parallel()
	for _, sp := range entrySpecimens() {
		t.Run(sp.name, func(t *testing.T) {
			t.Parallel()
			if sp.skip != nil {
				if why := sp.skip(); why != "" {
					t.Skip(why)
				}
			}
			if !sp.tracked && sp.reason == "" {
				t.Fatalf("specimen %q is untracked without a stated reason", sp.name)
			}

			t.Run("created", func(t *testing.T) {
				t.Parallel()
				root := sp.specimenRoot(t)
				pre := scanOrFail(t, root)
				sp.plant(t, filepath.Join(root, "entry"))
				post := scanOrFail(t, root)
				wantDelta(t, Diff(pre, post), Delta{Created: trackedList(sp, "entry")}, sp)
			})
			t.Run("deleted", func(t *testing.T) {
				t.Parallel()
				root := sp.specimenRoot(t)
				sp.plant(t, filepath.Join(root, "entry"))
				pre := scanOrFail(t, root)
				if err := os.RemoveAll(filepath.Join(root, "entry")); err != nil {
					t.Fatal(err)
				}
				post := scanOrFail(t, root)
				wantDelta(t, Diff(pre, post), Delta{Deleted: trackedList(sp, "entry")}, sp)
			})
			t.Run("untouched", func(t *testing.T) {
				t.Parallel()
				root := sp.specimenRoot(t)
				sp.plant(t, filepath.Join(root, "entry"))
				pre := scanOrFail(t, root)
				post := scanOrFail(t, root)
				wantDelta(t, Diff(pre, post), Delta{}, sp)
			})
			if sp.mutate == nil {
				return
			}
			t.Run("modified", func(t *testing.T) {
				t.Parallel()
				root := sp.specimenRoot(t)
				sp.plant(t, filepath.Join(root, "entry"))
				pre := scanOrFail(t, root)
				sp.mutate(t, filepath.Join(root, "entry"))
				post := scanOrFail(t, root)
				wantDelta(t, Diff(pre, post), Delta{Modified: trackedList(sp, "entry")}, sp)
			})
		})
	}
}

// trackedList is the expected path list for a tracked kind, and empty for a kind
// the delta deliberately ignores.
func trackedList(sp entrySpecimen, name string) []string {
	if !sp.tracked {
		return nil
	}
	return []string{name}
}

func wantDelta(t *testing.T, got, want Delta, sp entrySpecimen) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		if !sp.tracked {
			t.Errorf("Diff() = %+v, want %+v (%s: %s)", got, want, sp.name, sp.reason)
			return
		}
		t.Errorf("Diff() = %+v, want %+v", got, want)
	}
}

func scanOrFail(t *testing.T, root string) Snapshot {
	t.Helper()
	snap, err := Scan(root)
	if err != nil {
		t.Fatalf("scan %s: %v", root, err)
	}
	return snap
}

func writeFileAt(t *testing.T, path, content string, mode os.FileMode) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), mode); err != nil {
		t.Fatal(err)
	}
	// WriteFile applies the umask to a file it creates and leaves an existing
	// file's mode alone, so state the mode explicitly.
	if err := os.Chmod(path, mode); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(path, 0o600) })
}

func mkdirAt(t *testing.T, path string, mode os.FileMode) {
	t.Helper()
	if err := os.Mkdir(path, mode); err != nil {
		t.Fatal(err)
	}
}

func symlinkAt(t *testing.T, target, path string) {
	t.Helper()
	if err := os.Symlink(target, path); err != nil {
		t.Fatal(err)
	}
}

func relinkAt(t *testing.T, target, path string) {
	t.Helper()
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	symlinkAt(t, target, path)
}

// TestDiff_EmptySnapshots covers the trivial edges: two empty snapshots produce
// an all-empty delta, and a scan-against-nothing reports everything created.
func TestDiff_EmptySnapshots(t *testing.T) {
	t.Parallel()
	empty := Snapshot{}
	if d := Diff(empty, empty); len(d.Created)+len(d.Modified)+len(d.Deleted) != 0 {
		t.Errorf("Diff(empty,empty) = %+v, want all empty", d)
	}
	post := Snapshot{"a": "1", "b": "2"}
	d := Diff(empty, post)
	want := []string{"a", "b"}
	if !reflect.DeepEqual(d.Created, want) || len(d.Modified) != 0 || len(d.Deleted) != 0 {
		t.Errorf("Diff(empty, post) = %+v, want Created %v", d, want)
	}
}
