package security_test

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// rootArgNames are the identifiers that name a confinement root. A path built by
// joining one of these to an author-written value has to go through
// security.ResolveWorkdirPath / ResolveSpecPath instead, or the resulting path is
// whatever the spec asked for — including `../` out of the tree, or through a
// symlinked ancestor the program under test planted.
var rootArgNames = map[string]bool{
	"workdir": true,
	"specDir": true,
}

// allowedJoins lists the joins that legitimately bypass the resolver, by
// "<package dir>:<function>". Each entry is a claim that the second argument is
// NOT author-written, and it has to stay small: this list is the whole reason a
// reviewer can trust the rule.
var allowedJoins = map[string]string{
	"internal/runner/cmd:EnsureSandboxHome": "joins a package constant (SandboxHomeDirName), not spec input",
	"internal/runner/cmd:resolveDir":        "run.cwd is deliberately unconfined -- an absolute cwd is a documented capability, so confining the relative form would only be inconsistent",
	"internal/fixture:Write":                "fixture.from READS the author's own tree, which is the point of fixtures_dir pointing above the spec directory; absolute sources are documented",
	"internal/assert:readBaselineImage":     "a similar_to baseline is first looked up beside the spec, the author's own committed golden; the workdir fallback goes through ReadWorkdirFile",
}

// TestWorkdirJoinsGoThroughTheResolver is the structural half of the confinement
// rule. Every path-taking feature -- assert.file, fixtures, redirects, snapshots,
// screenshots, changes -- resolves author-written paths through one helper, and
// the reason is that they each grew their own join once and each inherited the
// same hole: an ancestor component that is a symlink out of the tree (#430).
//
// forbidigo cannot express this, because its patterns match the function name
// and never the arguments. So the rule is checked here, where the arguments are
// visible: a filepath.Join whose first argument is a confinement root is a
// finding unless it is listed above with a reason.
func TestWorkdirJoinsGoThroughTheResolver(t *testing.T) {
	t.Parallel()
	root := repoRootDir(t)
	fset := token.NewFileSet()

	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			// .claude can hold git worktrees checked out inside the repo, which
			// would scan a second copy of every package.
			case ".git", ".claude", "dist", "node_modules", "public", "testdata", "website", "site":
				return fs.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		f, perr := parser.ParseFile(fset, path, nil, 0)
		if perr != nil {
			return perr
		}
		rel, rerr := filepath.Rel(root, filepath.Dir(path))
		if rerr != nil {
			return rerr
		}
		pkgDir := filepath.ToSlash(rel)

		var fn string
		ast.Inspect(f, func(n ast.Node) bool {
			if decl, ok := n.(*ast.FuncDecl); ok {
				fn = decl.Name.Name
			}
			call, ok := n.(*ast.CallExpr)
			if !ok || !isFilepathJoin(call.Fun) || len(call.Args) < 2 {
				return true
			}
			first, ok := rootArg(call.Args[0])
			if !ok {
				return true
			}
			key := pkgDir + ":" + fn
			if _, allowed := allowedJoins[key]; allowed {
				return true
			}
			pos := fset.Position(call.Pos())
			t.Errorf("%s:%d: %s joins %q directly.\n"+
				"Author-written paths must resolve through security.ResolveWorkdirPath or ResolveSpecPath, "+
				"which reject `../` and an ancestor symlinked out of the tree.\n"+
				"If this second argument is not author-written, add %q to allowedJoins with the reason.",
				filepath.ToSlash(pos.Filename), pos.Line, fn, first, key)
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatalf("walk: %v", err)
	}
}

// TestAllowedJoinsAreAllStillReal keeps the escape list honest: an entry whose
// join has been rewritten or deleted must not linger, or the list slowly stops
// describing the code and starts excusing whatever lands on the same name.
func TestAllowedJoinsAreAllStillReal(t *testing.T) {
	t.Parallel()
	root := repoRootDir(t)
	fset := token.NewFileSet()
	seen := map[string]bool{}

	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", ".claude", "dist", "node_modules", "public", "testdata", "website", "site":
				return fs.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		f, perr := parser.ParseFile(fset, path, nil, 0)
		if perr != nil {
			return perr
		}
		rel, rerr := filepath.Rel(root, filepath.Dir(path))
		if rerr != nil {
			return rerr
		}
		pkgDir := filepath.ToSlash(rel)
		var fn string
		ast.Inspect(f, func(n ast.Node) bool {
			if decl, ok := n.(*ast.FuncDecl); ok {
				fn = decl.Name.Name
			}
			call, ok := n.(*ast.CallExpr)
			if !ok || !isFilepathJoin(call.Fun) || len(call.Args) < 2 {
				return true
			}
			if _, ok := rootArg(call.Args[0]); ok {
				seen[pkgDir+":"+fn] = true
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatalf("walk: %v", err)
	}
	for key, why := range allowedJoins {
		if !seen[key] {
			t.Errorf("allowedJoins lists %q (%s) but no such join exists any more; remove the entry", key, why)
		}
	}
}

// rootArg reports whether expr names a confinement root: a bare `workdir` or
// `specDir`, or a field spelled the same way, such as env.Workdir. The field
// form is how assert.image joined its path onto the workdir unchecked, which a
// bare-identifier match never saw.
func rootArg(expr ast.Expr) (string, bool) {
	switch e := expr.(type) {
	case *ast.Ident:
		return e.Name, rootArgNames[e.Name]
	case *ast.SelectorExpr:
		name := e.Sel.Name
		lower := strings.ToLower(name[:1]) + name[1:]
		return name, rootArgNames[lower]
	}
	return "", false
}

// isFilepathJoin reports whether fun is the filepath.Join selector.
func isFilepathJoin(fun ast.Expr) bool {
	sel, ok := fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Join" {
		return false
	}
	pkg, ok := sel.X.(*ast.Ident)
	return ok && pkg.Name == "filepath"
}

// repoRootDir walks up to the directory holding go.mod.
func repoRootDir(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("working directory: %v", err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found above the security package")
		}
		dir = parent
	}
}

// directReadFuncs are the functions that open a file by name, keyed by import
// path. Reading a path a spec names through any of them skips the two rules
// every such read needs: never block on a named pipe or device (fsread), and,
// for a file the program under test produced, stay inside the workdir without
// following a symlink at the leaf (security.ReadWorkdirFile). Each field that
// called one of these itself — image, pdf, store, stdin, http bodies, ready
// files — hung on a pipe and read through a planted link while the file
// assertion refused both.
//
// The os functions are the direct form. The others open the file inside a
// dependency, which hides the read from a search for os calls: ssh.known_hosts
// went through knownhosts.New and hung on a named pipe that way. A library
// that takes a filename belongs here when atago starts calling it.
var directReadFuncs = map[string]map[string]bool{
	"os":                                 {"ReadFile": true, "Open": true, "OpenFile": true},
	"io/ioutil":                          {"ReadFile": true},
	"crypto/tls":                         {"LoadX509KeyPair": true},
	"text/template":                      {"ParseFiles": true, "ParseGlob": true},
	"html/template":                      {"ParseFiles": true, "ParseGlob": true},
	"golang.org/x/crypto/ssh/knownhosts": {"New": true},
}

// readGatePackages hold the one implementation of the read rules and are the
// only places allowed to open a file by name.
var readGatePackages = map[string]bool{
	"internal/fsread": true,
}

// allowedDirectReads lists the opens that are not reads of a spec-named path,
// by "<package dir>:<function>", each with the reason. Like allowedJoins, it has
// to stay small to mean anything.
var allowedDirectReads = map[string]string{
	"internal/runner/ptyrun:openTerminalPair":     "opens /dev/ptmx and the /dev/pts device the kernel just allocated; a terminal device is the point",
	"internal/conpty:installFile":                 "compares atago's own OpenConsole cache file, which no spec names",
	"internal/runner/procgroup:memberRunning":     "reads /proc/<pid>/stat to tell a live process group member from a zombie; procfs, which no spec names",
	"internal/runner/procgroup:scanLeftAfterExit": "reads /proc/sys/kernel/ns_last_pid, the last pid the kernel handed out; procfs, which no spec names",
	"internal/runner/ssh:knownHostsCallback":      "knownhosts.New reads atago's own staging copy of ssh.known_hosts, made from bytes fsread already read",
}

// TestSpecFileReadsGoThroughTheReadGate is the structural half of the read rule:
// a call to os.ReadFile, os.Open, os.OpenFile or another directReadFuncs entry
// outside internal/fsread is a finding unless allowedDirectReads explains why
// the path is not one a spec names. A new field that reads a file has to use fsread.ReadFile (the author's
// own file) or security.ReadWorkdirFile (a file the run produced).
func TestSpecFileReadsGoThroughTheReadGate(t *testing.T) {
	t.Parallel()
	for _, f := range directReadsInRepo(t) {
		if _, allowed := allowedDirectReads[f.key]; allowed {
			continue
		}
		t.Errorf("%s: %s calls %s directly.\n"+
			"A path a spec names must be read with fsread.ReadFile (the author's own file) or "+
			"security.ReadWorkdirFile (a file the run produced), which refuse a named pipe without "+
			"blocking and, for the workdir, a symlink out of it.\n"+
			"If the path is not one a spec names, add %q to allowedDirectReads with the reason.",
			f.pos, f.fn, f.call, f.key)
	}
}

// TestAllowedDirectReadsAreAllStillReal keeps allowedDirectReads describing the
// code: an entry whose open was removed must go too.
func TestAllowedDirectReadsAreAllStillReal(t *testing.T) {
	t.Parallel()
	seen := map[string]bool{}
	for _, f := range directReadsInRepo(t) {
		seen[f.key] = true
	}
	for key, why := range allowedDirectReads {
		if !seen[key] {
			t.Errorf("allowedDirectReads lists %q (%s) but no such open exists any more; remove the entry", key, why)
		}
	}
}

// TestDirectReadsFindsAViolation proves the scanner sees the shape it guards:
// a direct os.ReadFile in a non-gate package is reported with its function, and
// the same call inside the gate package is not.
func TestDirectReadsFindsAViolation(t *testing.T) {
	t.Parallel()
	const src = `package assert

import "os"

func checkThing(path string) ([]byte, error) { return os.ReadFile(path) }
func openThing(path string) (*os.File, error) { return os.OpenFile(path, os.O_RDONLY, 0) }
func statThing(path string) (os.FileInfo, error) { return os.Stat(path) }
`
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "thing.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	got := directReads(fset, f, "internal/assert")
	if len(got) != 2 || got[0].key != "internal/assert:checkThing" || got[0].call != "os.ReadFile" ||
		got[1].key != "internal/assert:openThing" || got[1].call != "os.OpenFile" {
		t.Errorf("directReads = %+v, want checkThing's os.ReadFile and openThing's os.OpenFile", got)
	}
	if inGate := directReads(fset, f, "internal/fsread"); len(inGate) != 0 {
		t.Errorf("directReads inside the gate package = %+v, want none", inGate)
	}
}

// TestDirectReadsFindsADependencyMediatedOpen proves the scanner also sees a
// library call that opens a file by name, and an os call under another import
// name. knownhosts.New opened ssh.known_hosts itself, so a named pipe there
// hung the dial although every os call in the repository went through the
// gate.
func TestDirectReadsFindsADependencyMediatedOpen(t *testing.T) {
	t.Parallel()
	const src = `package ssh

import (
	goos "os"

	"golang.org/x/crypto/ssh/knownhosts"
)

func hostKeys(path string) (any, error) { return knownhosts.New(path) }
func readAliased(path string) ([]byte, error) { return goos.ReadFile(path) }
`
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "ssh.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	got := directReads(fset, f, "internal/runner/ssh")
	if len(got) != 2 || got[0].key != "internal/runner/ssh:hostKeys" || got[0].call != "knownhosts.New" ||
		got[1].key != "internal/runner/ssh:readAliased" || got[1].call != "os.ReadFile" {
		t.Errorf("directReads = %+v, want hostKeys's knownhosts.New and readAliased's os.ReadFile", got)
	}
}

// directRead is one call to an open-by-name function.
type directRead struct {
	key  string // "<package dir>:<function>"
	fn   string
	call string
	pos  string
}

// directReadsInRepo scans every non-test Go file of the module.
func directReadsInRepo(t *testing.T) []directRead {
	t.Helper()
	root := repoRootDir(t)
	fset := token.NewFileSet()
	var out []directRead
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", ".claude", "dist", "node_modules", "public", "testdata", "website", "site":
				return fs.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		f, perr := parser.ParseFile(fset, path, nil, 0)
		if perr != nil {
			return perr
		}
		rel, rerr := filepath.Rel(root, filepath.Dir(path))
		if rerr != nil {
			return rerr
		}
		out = append(out, directReads(fset, f, filepath.ToSlash(rel))...)
		return nil
	})
	if err != nil {
		t.Fatalf("walk: %v", err)
	}
	return out
}

// directReads reports the open-by-name calls in f, which lives in pkgDir. A
// call is matched through the file's imports, so an aliased import is still
// seen. The read gate package itself reports none.
func directReads(fset *token.FileSet, f *ast.File, pkgDir string) []directRead {
	if readGatePackages[pkgDir] {
		return nil
	}
	imported := map[string]string{} // name in the file -> import path
	for _, imp := range f.Imports {
		p, err := strconv.Unquote(imp.Path.Value)
		if err != nil || directReadFuncs[p] == nil {
			continue
		}
		name := path.Base(p)
		if imp.Name != nil {
			name = imp.Name.Name
		}
		imported[name] = p
	}
	var out []directRead
	var fn string
	ast.Inspect(f, func(n ast.Node) bool {
		if decl, ok := n.(*ast.FuncDecl); ok {
			fn = decl.Name.Name
		}
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		pkg, ok := sel.X.(*ast.Ident)
		if !ok {
			return true
		}
		p, ok := imported[pkg.Name]
		if !ok || !directReadFuncs[p][sel.Sel.Name] {
			return true
		}
		pos := fset.Position(call.Pos())
		out = append(out, directRead{
			key:  pkgDir + ":" + fn,
			fn:   fn,
			call: path.Base(p) + "." + sel.Sel.Name,
			pos:  fmt.Sprintf("%s:%d", filepath.ToSlash(pos.Filename), pos.Line),
		})
		return true
	})
	return out
}
