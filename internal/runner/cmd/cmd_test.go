package cmd

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	shellwords "github.com/mattn/go-shellwords"

	"github.com/nao1215/atago/internal/security/securitytest"
	"github.com/nao1215/atago/internal/spec"
	"pgregory.net/rapid"
)

// customShell is a path that exists on neither platform, used to prove the
// ATAGO_SHELL override is read rather than that some real shell was found.
var customShell = argvCommand("/custom/shell", `C:\custom\shell.exe`)

// argvCommand returns a command string for the no-shell (argv-tokenized) path
// that works on every OS: POSIX gets the bare utility, Windows spells out the
// cmd.exe invocation explicitly (echo/exit are cmd builtins, not executables).
func argvCommand(posix, windows string) string {
	if runtime.GOOS == "windows" {
		return windows
	}
	return posix
}

func TestRun_BasicCapture(t *testing.T) {
	t.Parallel()
	r := New()
	res, err := r.Run(context.Background(), &spec.Run{Command: argvCommand("echo hello", "cmd /c echo hello")}, t.TempDir())
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if res.ExitCode != 0 {
		t.Errorf("exit code = %d, want 0", res.ExitCode)
	}
	if strings.TrimSpace(string(res.Stdout)) != "hello" {
		t.Errorf("stdout = %q, want hello", res.Stdout)
	}
}

// TestRun_StdoutToStderrTo proves stdout_to / stderr_to write the captured
// streams to workdir-relative files (no shell needed) while the streams remain
// captured for assertions on the same step.
func TestRun_StdoutToStderrTo(t *testing.T) {
	t.Parallel()
	wd := t.TempDir()
	r := New()
	res, err := r.Run(context.Background(), &spec.Run{
		Command:  argvCommand("sh -c 'echo out; echo err 1>&2'", "echo out& echo err 1>&2"),
		Shell:    spec.Bool(true),
		StdoutTo: "out.txt",
		StderrTo: "err.txt",
	}, wd)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	// Files are written with the captured stream contents.
	if got := readTrim(t, filepath.Join(wd, "out.txt")); got != "out" {
		t.Errorf("out.txt = %q, want out", got)
	}
	if got := readTrim(t, filepath.Join(wd, "err.txt")); got != "err" {
		t.Errorf("err.txt = %q, want err", got)
	}
	// The streams are still captured internally for assertions.
	if strings.TrimSpace(string(res.Stdout)) != "out" {
		t.Errorf("captured stdout = %q, want out", res.Stdout)
	}
}

// TestRun_StdoutToCreatesParentDir proves a redirect to a nested path creates
// the parent directory, mirroring the fixture writer, so a spec can declare
// stdout_to: logs/out.txt without a prior mkdir step. Without this the write
// failed with a raw "no such file or directory" on every OS.
func TestRun_StdoutToCreatesParentDir(t *testing.T) {
	t.Parallel()
	wd := t.TempDir()
	r := New()
	res, err := r.Run(context.Background(), &spec.Run{
		Command:  argvCommand("echo produced", "cmd /c echo produced"),
		StdoutTo: "logs/deep/out.txt",
		StderrTo: "errs/err.txt",
	}, wd)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if res.ExitCode != 0 {
		t.Fatalf("exit code = %d, want 0", res.ExitCode)
	}
	if got := readTrim(t, filepath.Join(wd, "logs", "deep", "out.txt")); got != "produced" {
		t.Errorf("nested stdout_to = %q, want produced", got)
	}
	if _, err := os.Stat(filepath.Join(wd, "errs", "err.txt")); err != nil {
		t.Errorf("nested stderr_to file missing: %v", err)
	}
}

// TestRun_StdoutToFileMode pins the mode of a redirect file. stdout_to/stderr_to
// used to write 0o644 while every other workdir-confined write (http.body_to,
// fixtures, snapshots) used 0o600, undocumented and untested — which is what a
// divergence looks like right before someone asserts on it. They all share one
// helper and one mode now (#349); this keeps it from drifting back silently.
func TestRun_StdoutToFileMode(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows does not honor POSIX permission bits")
	}
	t.Parallel()
	wd := t.TempDir()
	r := New()
	if _, err := r.Run(context.Background(), &spec.Run{
		Command:  argvCommand("echo produced", "cmd /c echo produced"),
		StdoutTo: "out.txt",
	}, wd); err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	fi, err := os.Stat(filepath.Join(wd, "out.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if got := fi.Mode().Perm(); got != 0o600 {
		t.Errorf("stdout_to mode = %04o, want 0600", got)
	}
}

// TestRun_StdoutToConfinedToWorkdir proves a redirect path may not escape the
// scenario workdir.
func TestRun_StdoutToConfinedToWorkdir(t *testing.T) {
	t.Parallel()
	r := New()
	_, err := r.Run(context.Background(), &spec.Run{
		Command:  argvCommand("echo hi", "cmd /c echo hi"),
		StdoutTo: "../escape.txt",
	}, t.TempDir())
	if err == nil {
		t.Fatal("expected a workdir-confinement error, got nil")
	}
}

func readTrim(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile(%s) error = %v", path, err)
	}
	return strings.TrimSpace(string(b))
}

func TestRun_NonZeroExit(t *testing.T) {
	t.Parallel()
	r := New()
	res, err := r.Run(context.Background(), &spec.Run{Command: argvCommand("false", "cmd /c exit 1")}, t.TempDir())
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if res.ExitCode != 1 {
		t.Errorf("exit code = %d, want 1", res.ExitCode)
	}
}

func TestRun_ShellAndEnvAndCwd(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	sub := filepath.Join(dir, "sub")
	if err := os.Mkdir(sub, 0o750); err != nil {
		t.Fatal(err)
	}
	r := New()
	res, err := r.Run(context.Background(), &spec.Run{
		Shell: spec.Bool(true),
		// Both print "<env value> in <cwd>"; POSIX prints the basename, cmd.exe
		// the absolute path, so the assertion checks prefix and suffix.
		Command: argvCommand("echo $GREETING in $(basename $PWD)", "echo %GREETING% in %CD%"),
		Cwd:     "sub",
		Env:     map[string]string{"GREETING": "hi"},
	}, dir)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	got := strings.TrimSpace(string(res.Stdout))
	if !strings.HasPrefix(got, "hi in ") || !strings.HasSuffix(got, "sub") {
		t.Errorf("stdout = %q, want %q", got, "hi in .../sub")
	}
}

// envMap converts an exec-style env slice into a map for assertions (last
// entry wins, matching exec.Cmd's dedup semantics).
func envMap(env []string) map[string]string {
	m := make(map[string]string, len(env))
	for _, kv := range env {
		k, v, _ := strings.Cut(kv, "=")
		m[k] = v
	}
	return m
}

// TestBuildEnv_ClearEnvDropsHostEnv proves clear_env: true starts from an
// empty environment: a canary host var must not reach the child (#16).
func TestBuildEnv_ClearEnvDropsHostEnv(t *testing.T) {
	t.Setenv("ATAGO_TEST_CANARY", "leaked")
	env := BuildEnv(nil, true, nil, nil)
	if env == nil {
		t.Fatal("BuildEnv(clear) = nil, want a non-nil slice (nil inherits os.Environ)")
	}
	if _, ok := envMap(env)["ATAGO_TEST_CANARY"]; ok {
		t.Errorf("canary host var leaked into cleared env: %v", env)
	}
}

// TestBuildEnv_PassEnvCopiesListedVars proves pass_env copies exactly the
// listed host vars and skips unset ones (#16).
func TestBuildEnv_PassEnvCopiesListedVars(t *testing.T) {
	t.Setenv("ATAGO_TEST_KEEP", "kept")
	t.Setenv("ATAGO_TEST_DROP", "dropped")
	env := envMap(BuildEnv(nil, true, []string{"ATAGO_TEST_KEEP", "ATAGO_TEST_UNSET"}, nil))
	if got := env["ATAGO_TEST_KEEP"]; got != "kept" {
		t.Errorf("passed var = %q, want kept", got)
	}
	if _, ok := env["ATAGO_TEST_DROP"]; ok {
		t.Error("unlisted host var leaked into cleared env")
	}
	if _, ok := env["ATAGO_TEST_UNSET"]; ok {
		t.Error("unset host var should be skipped, not set")
	}
}

// TestBuildEnv_OverridesLayerOnTop proves explicit env overrides win over
// passed-through host vars, preserving the existing layering order (#16).
func TestBuildEnv_OverridesLayerOnTop(t *testing.T) {
	t.Setenv("ATAGO_TEST_LAYER", "host")
	env := envMap(BuildEnv(map[string]string{"ATAGO_TEST_LAYER": "step"}, true, []string{"ATAGO_TEST_LAYER"}, nil))
	if got := env["ATAGO_TEST_LAYER"]; got != "step" {
		t.Errorf("override = %q, want step (explicit env wins over pass_env)", got)
	}
}

// TestBuildEnv_NoClearKeepsInheritance proves the pre-#16 behavior is
// untouched when clear_env is off.
func TestBuildEnv_NoClearKeepsInheritance(t *testing.T) {
	if env := BuildEnv(nil, false, nil, nil); env != nil {
		t.Errorf("BuildEnv(no overrides) = %v, want nil (inherit os.Environ)", env)
	}
	t.Setenv("ATAGO_TEST_INHERIT", "here")
	env := envMap(BuildEnv(map[string]string{"EXTRA": "1"}, false, nil, nil))
	if got := env["ATAGO_TEST_INHERIT"]; got != "here" {
		t.Errorf("inherited var = %q, want here", got)
	}
	if got := env["EXTRA"]; got != "1" {
		t.Errorf("override = %q, want 1", got)
	}
}

// TestBuildEnv_WindowsKeepsSystemCriticalVars proves the documented
// system-critical set survives clear_env on Windows so processes can start.
func TestBuildEnv_WindowsKeepsSystemCriticalVars(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("windows-only behavior")
	}
	env := envMap(BuildEnv(nil, true, nil, nil))
	for _, name := range []string{"SystemRoot", "SystemDrive", "PATHEXT"} {
		if _, ok := env[name]; !ok {
			t.Errorf("system-critical var %s missing from cleared env", name)
		}
	}
}

// TestRun_ClearEnvEndToEnd proves a run step with clear_env does not see a
// canary host var, and sees it again without clear_env (#16).
func TestRun_ClearEnvEndToEnd(t *testing.T) {
	t.Setenv("ATAGO_E2E_CANARY", "leaky")
	r := New()
	cmdLine := argvCommand("env", "cmd /c set")
	hermetic, err := r.Run(context.Background(), &spec.Run{
		Command:  cmdLine,
		ClearEnv: spec.Bool(true),
		PassEnv:  []string{"PATH"},
	}, t.TempDir())
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if strings.Contains(string(hermetic.Stdout), "ATAGO_E2E_CANARY") {
		t.Errorf("clear_env child saw the canary var:\n%s", hermetic.Stdout)
	}
	plain, err := r.Run(context.Background(), &spec.Run{Command: cmdLine}, t.TempDir())
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if !strings.Contains(string(plain.Stdout), "ATAGO_E2E_CANARY") {
		t.Errorf("non-hermetic child should inherit the canary var:\n%s", plain.Stdout)
	}
}

// TestRun_StdinFromFile proves stdin: {file: ...} feeds a workdir file's bytes
// to the child (#18).
func TestRun_StdinFromFile(t *testing.T) {
	t.Parallel()
	wd := t.TempDir()
	if err := os.WriteFile(filepath.Join(wd, "in.txt"), []byte("piped\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	r := New()
	res, err := r.Run(context.Background(), &spec.Run{
		Command: argvCommand("cat", "findstr piped"),
		Stdin:   spec.Stdin{File: "in.txt"},
	}, wd)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if got := strings.TrimSpace(string(res.Stdout)); got != "piped" {
		t.Errorf("stdout = %q, want piped", got)
	}
}

// TestRun_StdinFileConfinedToWorkdir proves the stdin file path may not escape
// the scenario workdir (#18).
func TestRun_StdinFileConfinedToWorkdir(t *testing.T) {
	t.Parallel()
	r := New()
	_, err := r.Run(context.Background(), &spec.Run{
		Command: argvCommand("cat", "findstr x"),
		Stdin:   spec.Stdin{File: "../escape.txt"},
	}, t.TempDir())
	if err == nil {
		t.Fatal("expected a workdir-confinement error, got nil")
	}
}

// TestRun_StdinFileNamedPipeFailsFast is the hang regression: the stdin file was
// read with os.ReadFile before the command started, so a named pipe left at the
// path blocked the open forever, and run.timeout could not help because the
// timer only starts with the command.
func TestRun_StdinFileNamedPipeFailsFast(t *testing.T) {
	t.Parallel()
	wd := t.TempDir()
	securitytest.Mkfifo(t, filepath.Join(wd, "in.txt"))
	r := New()
	err := securitytest.Bounded(t, 5*time.Second, "run.stdin.file on a named pipe", func() error {
		_, err := r.Run(context.Background(), &spec.Run{
			Command: argvCommand("cat", "findstr x"),
			Stdin:   spec.Stdin{File: "in.txt"},
			Timeout: "2s",
		}, wd)
		return err
	})
	if err == nil || !strings.Contains(err.Error(), "named pipe") {
		t.Fatalf("Run() error = %v, want a refusal naming the named pipe", err)
	}
}

// TestRun_StdinFileLeafSymlinkRefused pins that a symlink planted at the stdin
// path is not followed: the host file it points at would be streamed into the
// command under test.
func TestRun_StdinFileLeafSymlinkRefused(t *testing.T) {
	t.Parallel()
	wd := t.TempDir()
	secret := filepath.Join(t.TempDir(), "secret.txt")
	if err := os.WriteFile(secret, []byte("HOST-SECRET\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	securitytest.Symlink(t, secret, filepath.Join(wd, "in.txt"))
	r := New()
	res, err := r.Run(context.Background(), &spec.Run{
		Command: argvCommand("cat", "findstr x"),
		Stdin:   spec.Stdin{File: "in.txt"},
	}, wd)
	if err == nil {
		t.Fatalf("Run() followed the leaf symlink; stdout = %q", res.Stdout)
	}
	if !strings.Contains(err.Error(), "symlink") {
		t.Errorf("error %q should name the refused symlink", err)
	}
}

// TestRun_StdinFileMissing proves a missing stdin file is a named execution
// error instead of a silent empty stdin (#18).
func TestRun_StdinFileMissing(t *testing.T) {
	t.Parallel()
	r := New()
	_, err := r.Run(context.Background(), &spec.Run{
		Command: argvCommand("cat", "findstr x"),
		Stdin:   spec.Stdin{File: "nope.txt"},
	}, t.TempDir())
	if err == nil || !strings.Contains(err.Error(), "run.stdin.file") {
		t.Fatalf("error = %v, want it to name run.stdin.file", err)
	}
}

// TestRun_StdinBase64Binary proves base64 stdin delivers the decoded bytes
// exactly, including NUL and non-UTF8 bytes (#18).
func TestRun_StdinBase64Binary(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("cat-based byte-exact check is POSIX-only; loader/schema cover Windows")
	}
	want := []byte{0x00, 0x01, 0x02, 0xff}
	r := New()
	res, err := r.Run(context.Background(), &spec.Run{
		Command: "cat",
		Stdin:   spec.Stdin{Base64: base64.StdEncoding.EncodeToString(want)},
	}, t.TempDir())
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if !bytes.Equal(res.Stdout, want) {
		t.Errorf("stdout = %x, want %x (byte-exact binary delivery)", res.Stdout, want)
	}
}

func TestRun_Stdin(t *testing.T) {
	t.Parallel()
	r := New()
	// cat / findstr both copy the matching stdin lines to stdout.
	res, err := r.Run(context.Background(), &spec.Run{
		Command: argvCommand("cat", "findstr piped"),
		Stdin:   spec.Stdin{Inline: "piped\n"},
	}, t.TempDir())
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if got := strings.TrimSpace(string(res.Stdout)); got != "piped" {
		t.Errorf("stdout = %q, want %q", got, "piped")
	}
}

func TestRun_Timeout(t *testing.T) {
	t.Parallel()
	r := New()
	// ping -n 6 pauses ~5s between its echoes — the portable stand-in for sleep.
	res, err := r.Run(context.Background(), &spec.Run{
		Command: argvCommand("sleep 5", "ping -n 6 127.0.0.1"),
		Timeout: "50ms",
	}, t.TempDir())
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if !res.TimedOut {
		t.Errorf("TimedOut = false, want true")
	}
}

// Regression for issue #30: a parent-context cancellation (Ctrl-C / suite cancel)
// killed the process but was reported as a normal exit (ExitCode -1, nil error).
// It must now surface as an error and NOT be flagged as a step timeout.
func TestRun_ParentCancelIsNotNormalExit(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(50 * time.Millisecond)
		cancel()
	}()
	res, err := New().Run(ctx, &spec.Run{Command: argvCommand("sleep 5", "ping -n 6 127.0.0.1")}, t.TempDir())
	if err == nil {
		t.Fatal("Run() error = nil; a parent-cancel kill must be reported as an error, not a normal exit")
	}
	if res != nil && res.TimedOut {
		t.Error("TimedOut = true; a parent cancel is not a step-timeout deadline")
	}
}

// TestRun_ShellCancelKillsChildPromptly is the regression for the pipe-orphan
// hang: a cancelled `sh -c "sleep 30"` used to block cmd.Wait for the full 30s
// because the orphaned sleep kept the captured stdout pipe open. Killing the
// whole tree — the process group on POSIX, `taskkill /T` on Windows — must let
// Run return in well under the sleep duration.
func TestRun_ShellCancelKillsChildPromptly(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(50 * time.Millisecond)
		cancel()
	}()
	// Not t.TempDir(): a child that outlives the kill holds the workdir open, and
	// TempDir's cleanup would then fail the test on that instead of on the
	// elapsed-time assertion below. Best-effort cleanup.
	//nolint:usetesting // Deliberate, for the reason above: TempDir's cleanup is fatal.
	wd, err := os.MkdirTemp("", "atago-cancel-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(wd) })
	start := time.Now()
	_, err = New().Run(ctx, &spec.Run{Shell: spec.Bool(true), Command: argvCommand("sleep 30", "ping -n 31 127.0.0.1")}, wd)
	elapsed := time.Since(start)
	if err == nil {
		t.Fatal("Run() error = nil; a parent-cancel kill must be reported as an error")
	}
	if elapsed > 5*time.Second {
		t.Fatalf("Run() took %v; the orphaned child kept the pipe open — process group was not killed", elapsed)
	}
}

// TestRun_ShellEmbeddedQuotes: a shell command carrying double quotes must
// reach the shell verbatim. On Windows, Go's MSVCRT-style argv escaping used to
// turn the quotes into literal \" because cmd.exe never unescapes them; the raw
// command line (ConfigureShell) fixes that.
func TestRun_ShellEmbeddedQuotes(t *testing.T) {
	t.Parallel()
	res, err := New().Run(context.Background(), &spec.Run{
		Shell:   spec.Bool(true),
		Command: `echo {"id":7}`,
	}, t.TempDir())
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	got := strings.TrimSpace(string(res.Stdout))
	// Each shell's own quote handling applies — sh strips the quotes, cmd.exe
	// echoes them verbatim — but neither may see injected backslashes.
	want := "{id:7}"
	if runtime.GOOS == "windows" {
		want = `{"id":7}`
	}
	if got != want {
		t.Errorf("stdout = %q, want %q (argv escaping must not alter the shell command)", got, want)
	}
}

// TestWindowsFields pins the Windows argv tokenizer: backslashes are literal
// (they are path separators, not escapes) and both single and double quotes
// group fields.
func TestWindowsFields(t *testing.T) {
	t.Parallel()
	tests := []struct {
		in   string
		want []string
	}{
		{`C:\bin\atago.exe run spec.yaml`, []string{`C:\bin\atago.exe`, "run", "spec.yaml"}},
		{`tool "a b" c`, []string{"tool", "a b", "c"}},
		{`tool --path "C:\Program Files\x"`, []string{"tool", "--path", `C:\Program Files\x`}},
		{"  spaced   out  ", []string{"spaced", "out"}},
		{`empty ""`, []string{"empty", ""}},
		// A single-quoted group strips like a double-quoted one, and a double
		// quote inside it is literal — so inline JSON survives (#154).
		{`a '{"k":"v"}' b`, []string{"a", `{"k":"v"}`, "b"}},
		{`x 'has space' y`, []string{"x", "has space", "y"}},
		{`empty ''`, []string{"empty", ""}},
		// A single quote inside a double-quoted group is literal (and vice versa).
		{`tool "it's" x`, []string{"tool", "it's", "x"}},
		// Newline and carriage return separate fields exactly like space/tab, so a
		// command authored as a YAML block scalar (a trailing newline from `>`, or
		// interior newlines from `|`) tokenizes to the same argv on every OS (#154).
		{"tool --flag value\n", []string{"tool", "--flag", "value"}},
		{"tool\n--flag value", []string{"tool", "--flag", "value"}},
		{"a\r\nb", []string{"a", "b"}},
		// A newline inside a quoted group stays literal, as it does under go-shellwords.
		{"\"a\nb\" c", []string{"a\nb", "c"}},
		// Inside a double-quoted group, `\"` is a literal quote that does not end
		// the group — the one escape POSIX and Windows must agree on, because it
		// is what a spec author writes to put a quote inside an argument (#651).
		{"e r \"a = \\\"s\\\"\" x", []string{"e", "r", `a = "s"`, "x"}},
		{`tool "say \"hi\" now"`, []string{"tool", `say "hi" now`}},
		// Every other backslash stays literal: they are path separators here, not
		// escapes, so a drive path, a UNC path, and a doubled backslash survive.
		{`tool "C:\dir\x" "\\server\share" "a\\b"`, []string{"tool", `C:\dir\x`, `\\server\share`, `a\\b`}},
		// Outside double quotes `\"` is not an escape: the backslash stays and the
		// quote opens a group, so a bare path ending in a backslash still works.
		{`tool C:\dir\"x y"`, []string{"tool", `C:\dir\x y`}},
		// Inside single quotes nothing is an escape.
		{`tool '\"'`, []string{"tool", `\"`}},
	}
	for _, tt := range tests {
		got, err := windowsFields(tt.in)
		if err != nil {
			t.Errorf("windowsFields(%q) error = %v", tt.in, err)
			continue
		}
		if len(got) != len(tt.want) {
			t.Errorf("windowsFields(%q) = %#v, want %#v", tt.in, got, tt.want)
			continue
		}
		for i := range got {
			if got[i] != tt.want[i] {
				t.Errorf("windowsFields(%q)[%d] = %q, want %q", tt.in, i, got[i], tt.want[i])
			}
		}
	}
	if _, err := windowsFields(`broken "quote`); err == nil {
		t.Error("windowsFields with an unclosed double quote should error")
	}
	// A path ending in a backslash right before the closing quote reads that
	// quote as a literal one, so the group never closes. That is an error naming
	// the escape, not a silently wrong argv (#651).
	if _, err := windowsFields(`tool "C:\dir\"`); err == nil {
		t.Error(`windowsFields("tool \"C:\\dir\\\"") should error: the escaped quote leaves the group unclosed`)
	} else if !strings.Contains(err.Error(), "unclosed double quote") || !strings.Contains(err.Error(), `\"`) {
		t.Errorf("windowsFields error = %v; must say \"unclosed double quote\" and mention the \\\" escape", err)
	}
	if _, err := windowsFields(`broken 'quote`); err == nil {
		t.Error("windowsFields with an unclosed single quote should error")
	}
}

// TestWindowsFields_MatchesShellwords is the #154 cross-platform guard: for a
// no-shell command, windowsFields must tokenize to the SAME argv that
// go-shellwords (the POSIX tokenizer) produces, so a single spec cannot silently
// diverge on Windows. The one deliberate exception is a bare backslash path,
// which windowsFields keeps literal while shellwords treats as a C-style escape;
// that case is asserted separately as a regression guard, not for parity.
func TestWindowsFields_MatchesShellwords(t *testing.T) {
	t.Parallel()
	// Quote handling must be identical on both OSes.
	parity := []string{
		`a '{"k":"v"}' b`,
		`x 'has space' y`,
		`tool "a b" c`,
		`plain args here`,
		// Block-scalar commands: a trailing newline (`>`), interior newlines (`|`),
		// and a CRLF-authored spec must all tokenize identically on Windows and POSIX.
		"tool --flag value\n",
		"tool\n--flag value",
		"a\r\nb c",
		"\"a\nb\" c",
		// `\"` inside double quotes is a literal quote on every OS (#651).
		"e r \"a = \\\"s\\\"\" x",
		`tool "say \"hi\" now"`,
		`tool "it's" x`,
	}
	for _, in := range parity {
		win, werr := windowsFields(in)
		posix, perr := shellwords.Parse(in)
		if werr != nil || perr != nil {
			t.Errorf("tokenize(%q): windows err=%v, posix err=%v", in, werr, perr)
			continue
		}
		if !reflect.DeepEqual(win, posix) {
			t.Errorf("tokenize(%q): windows=%#v, posix=%#v (must be identical)", in, win, posix)
		}
	}
	// Regression guard for the deliberate divergence: a bare Windows path stays
	// literal under windowsFields (shellwords would mangle the backslashes).
	if got, err := windowsFields(`run C:\tmp\x`); err != nil || !reflect.DeepEqual(got, []string{"run", `C:\tmp\x`}) {
		t.Errorf(`windowsFields("run C:\tmp\x") = %#v, %v; want ["run" "C:\\tmp\\x"]`, got, err)
	}
	// An unmatched single quote is an error on both, mirroring the unmatched
	// double-quote error.
	if _, err := windowsFields(`bad 'quote`); err == nil {
		t.Error("windowsFields: unmatched single quote should error")
	}
	if _, err := shellwords.Parse(`bad 'quote`); err == nil {
		t.Error("shellwords: unmatched single quote should error")
	}
}

// TestRun_SignalExitCode proves a process terminated by a signal reports the
// POSIX 128+signal convention (SIGKILL→137, SIGTERM→143, SIGINT→130) rather than
// Go's raw -1, so a spec can assert a CLI's signal-handling contract. atago's own
// timeout/cancel is handled earlier and stays -1; a signal reaching here is the
// program's own termination.
func TestRun_SignalExitCode(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("POSIX signals only; Windows has no 128+signal convention")
	}
	cases := []struct {
		name   string
		signal string
		want   int
	}{
		{"SIGKILL", "KILL", 137},
		{"SIGTERM", "TERM", 143},
		{"SIGINT", "INT", 130},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			res, err := New().Run(context.Background(), &spec.Run{
				Shell:   spec.Bool(true),
				Command: "kill -" + c.signal + " $$",
			}, t.TempDir())
			if err != nil {
				t.Fatalf("Run() error = %v", err)
			}
			if res.ExitCode != c.want {
				t.Errorf("exit code = %d, want %d (128+signal)", res.ExitCode, c.want)
			}
			if res.TimedOut {
				t.Error("TimedOut = true; a self-delivered signal is not an atago timeout")
			}
		})
	}
}

func TestRun_CommandNotFound(t *testing.T) {
	t.Parallel()
	r := New()
	_, err := r.Run(context.Background(), &spec.Run{Command: "definitely-not-a-real-binary-xyz"}, t.TempDir())
	if err == nil {
		t.Fatal("Run() error = nil, want execution error")
	}
}

// TestRun_ShellNotShadowedByPath verifies that a shell placed first on PATH does
// not hijack the harness shell — atago prepends the program-under-test's own
// directory to PATH, so a CLI that ships an `sh` applet (mimixbox) or anything
// Windows resolves for the name `cmd` would otherwise change redirect semantics
// and exit codes for every `shell: true` step in the suite.
//
// The sabotaged shell always prints HIJACKED and exits 0. On Windows the
// fixture is a `cmd.bat`, because PATHEXT makes that a hit for a bare `cmd`
// lookup — which is exactly what the runner used to do there.
func TestRun_ShellNotShadowedByPath(t *testing.T) {
	dir := t.TempDir()
	name, body := "sh", "#!/bin/sh\necho HIJACKED\nexit 0\n"
	if runtime.GOOS == "windows" {
		name, body = "cmd.bat", "@echo HIJACKED\r\n"
	}
	if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	t.Setenv("ATAGO_SHELL", "") // ensure no override interferes
	r := New()
	res, err := r.Run(context.Background(), &spec.Run{Shell: spec.Bool(true), Command: "echo real"}, dir)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if got := strings.TrimSpace(string(res.Stdout)); got != "real" {
		t.Errorf("stdout = %q, want %q (the PATH-resident shell hijacked the harness shell)", got, "real")
	}
}

// TestShellPath pins the resolution contract that holds on every platform: the
// ATAGO_SHELL override wins, and with no override the answer is an absolute
// path rather than a bare name os/exec would resolve through PATH.
func TestShellPath(t *testing.T) {
	t.Run("honors ATAGO_SHELL override", func(t *testing.T) {
		t.Setenv("ATAGO_SHELL", customShell)
		if got := shellPath(); got != customShell {
			t.Errorf("shellPath() = %q, want %q", got, customShell)
		}
	})
	t.Run("defaults to an absolute path", func(t *testing.T) {
		t.Setenv("ATAGO_SHELL", "")
		if got := shellPath(); !filepath.IsAbs(got) {
			t.Errorf("shellPath() = %q, want an absolute path", got)
		}
	})
}

// TestCommandLine_ShellAndArgv covers CommandLine for the shell path, the
// argv-tokenized path, the empty-command error, and the unparseable-command
// error (unclosed quote on POSIX).
func TestCommandLine_ShellAndArgv(t *testing.T) {
	t.Parallel()
	// Shell form: POSIX returns the shell with -c; the exact shell binary depends
	// on the host, so assert on the -c flag and command argument.
	name, args, err := CommandLine("echo hi | wc -l", true)
	if err != nil {
		t.Fatalf("shell CommandLine error: %v", err)
	}
	// The interpreter is an ABSOLUTE path on both platforms — that is what keeps
	// the program under test, whose directory atago puts on PATH, from supplying
	// the harness shell. Only the flag that carries the command differs.
	if !filepath.IsAbs(name) {
		t.Errorf("shell program = %q, want an absolute path", name)
	}
	wantFlag := argvCommand("-c", "/c")
	if len(args) != 2 || args[0] != wantFlag || args[1] != "echo hi | wc -l" {
		t.Errorf("shell argv = %q %v, want <shell> %s <command>", name, args, wantFlag)
	}

	// Argv form: the first field is the program, the rest are arguments.
	name, args, err = CommandLine(argvCommand("echo a b c", "cmd /c echo a b c"), false)
	if err != nil {
		t.Fatalf("argv CommandLine error: %v", err)
	}
	if name == "" || len(args) == 0 {
		t.Errorf("argv CommandLine returned name=%q args=%v", name, args)
	}

	// Empty command is an error, not a silent empty argv.
	if _, _, err := CommandLine("   ", false); err == nil {
		t.Error("empty command should be rejected")
	}

	// A syntactically broken command (unclosed quote) is a parse error on both
	// POSIX (go-shellwords) and Windows (windowsFields).
	if _, _, err := CommandLine(`echo "unclosed`, false); err == nil {
		t.Error("unclosed quote should be a parse error")
	}
}

// TestShellPath_EnvOverride covers shellPath's ATAGO_SHELL override branch and
// its default. It cannot be parallel because it mutates process env.
func TestShellPath_EnvOverride(t *testing.T) {
	t.Setenv("ATAGO_SHELL", customShell)
	if got := shellPath(); got != customShell {
		t.Errorf("shellPath with ATAGO_SHELL = %q, want %q", got, customShell)
	}
	t.Setenv("ATAGO_SHELL", "")
	// With no override, the default is an absolute path (never empty); on POSIX
	// hosts /bin/sh normally exists.
	if got := shellPath(); got == "" {
		t.Error("shellPath default must not be empty")
	}
}

// TestParseTimeout covers the empty (zero), valid, and invalid branches.
func TestParseTimeout(t *testing.T) {
	t.Parallel()
	if d, err := parseTimeout(""); err != nil || d != 0 {
		t.Errorf("parseTimeout(\"\") = %v, %v; want 0, nil", d, err)
	}
	if d, err := parseTimeout("250ms"); err != nil || d.Milliseconds() != 250 {
		t.Errorf("parseTimeout(250ms) = %v, %v", d, err)
	}
	if _, err := parseTimeout("soon"); err == nil {
		t.Error("parseTimeout(soon) should error")
	}
}

// TestResolveDir covers every branch of resolveDir: empty and "." collapse to the
// workdir, an absolute cwd is used verbatim, and a relative cwd joins onto workdir
// (via filepath.Join, so the separator matches the host — backslash on Windows).
func TestResolveDir(t *testing.T) {
	t.Parallel()
	const wd = "/work/dir"
	cases := []struct {
		cwd, want string
	}{
		{"", wd},
		{".", wd},
		{"sub", filepath.Join(wd, "sub")},
		{"a/b", filepath.Join(wd, "a", "b")},
	}
	for _, c := range cases {
		if got := resolveDir(wd, c.cwd); got != c.want {
			t.Errorf("resolveDir(%q, %q) = %q, want %q", wd, c.cwd, got, c.want)
		}
	}
	if runtime.GOOS != "windows" {
		if got := resolveDir(wd, "/abs/path"); got != "/abs/path" {
			t.Errorf("resolveDir with absolute cwd = %q, want /abs/path", got)
		}
	}
}

// TestBuildEnv_Precedence pins the documented precedence step env > sandbox >
// pass_env > host (#16, #71). os/exec keeps the LAST value for a duplicated key,
// so the contract is expressed as "the winning source appears last in the slice".
// An inverted append order here would silently leak the host home past an enabled
// sandbox, so this is a security-relevant invariant, not cosmetics.
func TestBuildEnv_Precedence(t *testing.T) {
	// clear_env inherits nothing except the pass_env allowlist, so set a host var
	// we can pass through. Not parallel: mutates process env.
	t.Setenv("LEAKY", "host-value")

	env := BuildEnv(
		map[string]string{"SHARED": "from-override"},
		true, // clearEnv
		[]string{"LEAKY"},
		map[string]string{"SHARED": "from-sandbox", "LEAKY": "from-sandbox"},
	)

	// SHARED is set by both sandbox and override; override must win (appear last).
	if last := lastValue(env, "SHARED"); last != "from-override" {
		t.Errorf("SHARED effective value = %q, want from-override (step env wins)", last)
	}
	// LEAKY is passed from host AND overlaid by sandbox; sandbox must win so the
	// host value cannot leak past the isolated home.
	if last := lastValue(env, "LEAKY"); last != "from-sandbox" {
		t.Errorf("LEAKY effective value = %q, want from-sandbox (sandbox beats pass_env host)", last)
	}

	// Without clear_env and without overrides/sandbox, buildEnv returns nil so
	// exec inherits os.Environ() directly.
	if got := BuildEnv(nil, false, nil, nil); got != nil {
		t.Errorf("BuildEnv(nil,false,nil,nil) = %v, want nil (inherit host)", got)
	}
}

// TestLookupHostEnv covers the present and absent branches.
func TestLookupHostEnv(t *testing.T) {
	t.Setenv("ATAGO_TEST_PRESENT", "yes")
	if v, ok := lookupHostEnv("ATAGO_TEST_PRESENT"); !ok || v != "yes" {
		t.Errorf("lookupHostEnv(present) = %q, %v", v, ok)
	}
	if _, ok := lookupHostEnv("ATAGO_TEST_DEFINITELY_ABSENT_XYZ"); ok {
		t.Error("lookupHostEnv(absent) should report not found")
	}
}

// lastValue returns the value of the last "KEY=VALUE" entry for key, mirroring
// how os/exec resolves a duplicated environment key.
func lastValue(env []string, key string) string {
	val := ""
	for _, kv := range env {
		if strings.HasPrefix(kv, key+"=") {
			val = kv[len(key)+1:]
		}
	}
	return val
}

// TestConfigureShell_NoopOnPOSIX covers the POSIX ConfigureShell, which is a
// deliberate no-op (the sh -c argv from CommandLine needs no re-quoting). It must
// not panic or mutate the command.
func TestConfigureShell_NoopOnPOSIX(t *testing.T) {
	t.Parallel()
	c := exec.CommandContext(context.Background(), "sh", "-c", "echo hi")
	before := append([]string(nil), c.Args...)
	ConfigureShell(c, "echo hi")
	if len(c.Args) != len(before) {
		t.Errorf("ConfigureShell mutated argv: %v -> %v", before, c.Args)
	}
}

// helperCommand runs the test binary as the command under test. The path is
// double-quoted so a space in it survives the runner's argv tokenizer on both
// platforms.
func helperCommand() string {
	return `"` + os.Args[0] + `" -test.run=TestHelperProcess`
}

// TestHelperProcess is not a real test: it lets a test spawn a REAL process tree
// on every OS. With no ATAGO_CMD_HELPER set (a normal `go test` run) it is an
// instant no-op. Mode "lingering-writer" writes a line to stdout, hands the same
// stdout to a detached grandchild, and exits 0 — so the command itself succeeds
// while the capture pipe stays open behind it. Mode "holder" just idles, holding
// that pipe; it self-terminates so no process survives the test.
func TestHelperProcess(t *testing.T) {
	switch os.Getenv("ATAGO_CMD_HELPER") {
	case "holder":
		time.Sleep(10 * time.Second)
	case "lingering-writer-pid":
		// lingering-writer whose grandchild's pid is written to
		// ATAGO_CMD_HELPER_PIDFILE, so a test can check the diagnostic names it.
		// The grandchild is a "holder": it outlasts the 2s drain grace however
		// slowly this process exits, and the test's job teardown ends it.
		fmt.Println("produced")
		child := exec.CommandContext(context.Background(), os.Args[0], "-test.run=TestHelperProcess")
		child.Env = append(os.Environ(), "ATAGO_CMD_HELPER=holder")
		child.Dir = os.TempDir()
		child.Stdout = os.Stdout
		child.Stderr = os.Stderr
		if err := child.Start(); err != nil {
			t.Fatalf("helper could not start its grandchild: %v", err)
		}
		if err := os.WriteFile(os.Getenv("ATAGO_CMD_HELPER_PIDFILE"), []byte(strconv.Itoa(child.Process.Pid)), 0o600); err != nil {
			t.Fatalf("helper could not write the grandchild pid: %v", err)
		}
	case "close-stdout-early":
		// Legal behavior a daemonizing tool exhibits: close stdout, keep
		// running, exit 0. The read side then sees EOF a full beat before the
		// process exits — the one signal that tells a lost stream apart from a
		// silent one (#344). Nothing is printed, so the captured stdout is
		// empty for the same reason #339's was.
		//
		// os.Exit rather than returning: with stdout closed, the testing
		// package's own shutdown (its result line, and the coverage writer
		// under `go test -cover`) has nowhere to write and fails the binary
		// with exit 2, which has nothing to do with what is under test.
		_ = os.Stdout.Close()
		time.Sleep(300 * time.Millisecond)
		os.Exit(0)
	case "write-then-close-stdout-early":
		fmt.Println("produced")
		_ = os.Stdout.Close()
		time.Sleep(300 * time.Millisecond)
		os.Exit(0)
	case "lingering-writer":
		fmt.Println("produced")
		child := exec.CommandContext(context.Background(), os.Args[0], "-test.run=TestHelperProcess")
		child.Env = append(os.Environ(), "ATAGO_CMD_HELPER=holder")
		// The grandchild inherits this process's stdout: that is the whole point —
		// the pipe outlives the command that wrote to it. It must NOT inherit the
		// working directory too: on Windows a live process holding the step's
		// workdir as its cwd makes the directory unremovable, which would fail the
		// test's cleanup for a reason that has nothing to do with the capture.
		child.Dir = os.TempDir()
		child.Stdout = os.Stdout
		child.Stderr = os.Stderr
		if err := child.Start(); err != nil {
			t.Fatalf("helper could not start its grandchild: %v", err)
		}
	}
}

// TestRun_CaptureFailureIsNotSilentEmptyOutput pins the promise a stream
// assertion depends on: what a Result carries is what the command produced. When
// a grandchild keeps the stdout pipe open past the command's own exit, os/exec
// force-closes the pipes after WaitDelay and reports it — the captured bytes are
// then whatever arrived before the cut, which may be nothing at all. Presenting
// that as the observed stream would make "the capture failed" indistinguishable
// from "the command printed nothing", the ambiguity behind #339. Run must say
// what happened, and must never hand back a Result built from a partial capture.
func TestRun_CaptureFailureIsNotSilentEmptyOutput(t *testing.T) {
	t.Parallel()
	// Not t.TempDir(): the grandchild deliberately outlives the step, and on
	// Windows a process that still exists can keep a directory from being
	// removed. TempDir's cleanup would fail the test on that, so clean up
	// best-effort like TestRun_ShellCancelKillsChildPromptly does.
	//nolint:usetesting // Deliberate, for the reason above: TempDir's cleanup is fatal.
	wd, err := os.MkdirTemp("", "atago-capture-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(wd) })
	res, err := New().Run(context.Background(), &spec.Run{
		Command:  helperCommand(),
		Env:      map[string]string{"ATAGO_CMD_HELPER": "lingering-writer"},
		StdoutTo: "out.txt",
	}, wd)
	if err == nil {
		t.Fatalf("Run() error = nil; a capture cut short must be reported, got Stdout %q", res.Stdout)
	}
	if res != nil {
		t.Errorf("Run() returned a Result alongside the capture error: %+v", res)
	}
	// stdout_to is the same claim written to a file: a later step reading it
	// would see a truncated stream with nothing marking it as truncated.
	if _, err := os.Stat(filepath.Join(wd, "out.txt")); !os.IsNotExist(err) {
		t.Errorf("stdout_to file exists after a failed capture (stat err = %v); a partial stream must not be persisted either", err)
	}
	for _, want := range []string{"could not be captured", "exited with code 0", "service:"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error = %q, want it to mention %q", err, want)
		}
	}
	// "failed to execute" is the message for a command that never ran; this one
	// ran fine, and saying otherwise sends the reader after the wrong problem.
	if strings.Contains(err.Error(), "failed to execute") {
		t.Errorf("error = %q, want it to distinguish a capture failure from a command that could not start", err)
	}
}

// TestRun_EarlyEOFIsObserved is the evidence #339 lacked (#344). os/exec closes
// the parent's copy of the write end right after Start, so from that moment the
// child is its only holder: EOF on the read end cannot arrive before the child
// exits unless the child closed its own stdout, or never had atago's pipe at
// all. atago used to throw that distance away — cmd.Stdout was a strings.Builder
// and os/exec did the reading — so "the command printed nothing" and "the
// command's output went somewhere else" produced the identical observation.
func TestRun_EarlyEOFIsObserved(t *testing.T) {
	t.Parallel()
	res, err := New().Run(context.Background(), &spec.Run{
		Command: helperCommand(),
		Env:     map[string]string{"ATAGO_CMD_HELPER": "close-stdout-early"},
	}, t.TempDir())
	if err != nil {
		t.Fatalf("Run() error = %v; closing stdout early is legal, not a failure", err)
	}
	if res.ExitCode != 0 {
		t.Errorf("exit code = %d, want 0", res.ExitCode)
	}
	d, ok := res.EarlyEOF["stdout"]
	if !ok {
		t.Fatalf("stdout's early EOF was not observed: %+v", res.EarlyEOF)
	}
	// The helper sleeps 300ms after closing; allow generous slack for a loaded
	// CI box, but the gap must be real, not noise.
	if d < 100*time.Millisecond {
		t.Errorf("observed gap = %s, want at least ~300ms", d)
	}
}

// TestRun_NormalCommandHasNoEarlyEOF is the other half of the contract: a
// command whose stdout simply closes when it exits must carry no observation, or
// every ordinary failure would grow a phantom note.
func TestRun_NormalCommandHasNoEarlyEOF(t *testing.T) {
	t.Parallel()
	res, err := New().Run(context.Background(), &spec.Run{
		Command: argvCommand("echo hello", "cmd /c echo hello"),
	}, t.TempDir())
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if strings.TrimSpace(string(res.Stdout)) != "hello" {
		t.Errorf("stdout = %q, want hello", res.Stdout)
	}
	if len(res.EarlyEOF) != 0 {
		t.Errorf("a normal command must carry no early-EOF observation: %+v", res.EarlyEOF)
	}
}

// TestRun_EarlyEOFKeepsWhatWasWritten: closing stdout early does not discard
// what the command managed to print first. The bytes and the observation are
// both real and must both survive.
func TestRun_EarlyEOFKeepsWhatWasWritten(t *testing.T) {
	t.Parallel()
	res, err := New().Run(context.Background(), &spec.Run{
		Command: helperCommand(),
		Env:     map[string]string{"ATAGO_CMD_HELPER": "write-then-close-stdout-early"},
	}, t.TempDir())
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if !strings.Contains(string(res.Stdout), "produced") {
		t.Errorf("stdout = %q, want it to keep the bytes written before the close", res.Stdout)
	}
	if _, ok := res.EarlyEOF["stdout"]; !ok {
		t.Errorf("the observation was lost when bytes were written: %+v", res.EarlyEOF)
	}
}

// TestRun_OwnedPipesDoNotLeak: atago creates the capture pipes itself now, so it
// owns closing them and joining their drain goroutines. A leak here would be
// invisible per-run and fatal over a 400-scenario suite.
func TestRun_OwnedPipesDoNotLeak(t *testing.T) {
	t.Parallel()
	wd := t.TempDir()
	r := New()
	cmdStr := argvCommand("echo hi", "cmd /c echo hi")
	// Warm up first: the first exec pulls in goroutines that are not per-run.
	for range 5 {
		if _, err := r.Run(context.Background(), &spec.Run{Command: cmdStr}, wd); err != nil {
			t.Fatal(err)
		}
	}
	before := runtime.NumGoroutine()
	for range 60 {
		if _, err := r.Run(context.Background(), &spec.Run{Command: cmdStr}, wd); err != nil {
			t.Fatal(err)
		}
	}
	// Give any goroutine that ended on the last run a moment to be reaped.
	time.Sleep(100 * time.Millisecond)
	if after := runtime.NumGoroutine(); after > before+10 {
		t.Errorf("goroutines grew from %d to %d over 60 runs; a drain goroutine is leaking", before, after)
	}
}

// TestRun_ConcurrentCapturesNeverComeBackEmpty is the standing guard #339 asks
// for: "a run step whose child writes to stdout and exits 0 must never report
// empty output".
//
// #339 is a Windows-only anomaly where a nested `atago run` exited 0 while its
// stdout came back empty — output the child certainly produced. It reproduced
// once in fourteen runs of a parallel batch and has never been reproduced on
// demand, so this does not claim to fix it. What it does is run the exact
// invariant under the condition the flake appeared in: many captured children at
// once, each printing a payload only it could have printed.
//
// The payload is per-child, so this catches more than an empty capture. Two
// concurrent runs whose pipes got crossed would each come back with the other's
// text and both would be non-empty, which a "not empty" check alone would pass.
//
// It is deliberately not Windows-guarded. The unit-test matrix runs
// windows-latest on every push — far more Windows executions than the E2E leg
// where the flake was seen — and on POSIX it costs a few hundred milliseconds
// while pinning the same contract.
func TestRun_ConcurrentCapturesNeverComeBackEmpty(t *testing.T) {
	t.Parallel()
	const workers = 24
	type outcome struct {
		id     int
		stdout string
		exit   int
		err    error
	}
	results := make(chan outcome, workers)
	for i := range workers {
		go func() {
			// A payload no other child in this test prints, so a capture that came
			// from the wrong pipe is as visible as one that came back empty.
			want := fmt.Sprintf("atago-capture-%d", i)
			res, err := New().Run(
				context.Background(),
				&spec.Run{Command: argvCommand("echo "+want, "cmd /c echo "+want)},
				t.TempDir(),
			)
			out := outcome{id: i, err: err}
			if err == nil {
				out.stdout = string(res.Stdout)
				out.exit = res.ExitCode
			}
			results <- out
		}()
	}
	for range workers {
		got := <-results
		want := fmt.Sprintf("atago-capture-%d", got.id)
		switch {
		case got.err != nil:
			// A capture failure is a legitimate outcome (it is what #344 added), and
			// it is NOT this failure: it says so instead of presenting an empty
			// string as the observed value. Report it, since `echo` has no reason to
			// produce one.
			t.Errorf("child %d: Run() error = %v", got.id, got.err)
		case got.exit != 0:
			t.Errorf("child %d: exit code = %d, want 0", got.id, got.exit)
		case strings.TrimSpace(got.stdout) == "":
			t.Errorf("child %d: exited 0 with empty stdout; it printed %q", got.id, want)
		// Exact equality, not a substring: a capture that merged two children's
		// output contains its own payload and would pass a Contains check while
		// being precisely the crossed-pipe outcome this test exists to catch.
		// TrimSpace absorbs the line ending echo appends (CRLF under cmd.exe).
		case strings.TrimSpace(got.stdout) != want:
			t.Errorf("child %d: stdout = %q, want exactly %q", got.id, got.stdout, want)
		}
	}
}

// TestRun_TimeoutBeforeStartIsATimeout pins the outcome when a step's own
// `timeout:` expires before the process could be started at all.
//
// exec.CommandContext checks the context inside Start, so on a loaded machine a
// short timeout can fire in the window between building the command and the OS
// creating the process. That returned context.DeadlineExceeded from Start, and
// Run wrapped it in "failed to execute" — the message reserved for a command
// that could not be started (not found, permission). The result was a spec
// author being told their command was unrunnable when it had simply run out of
// time, with no TimedOut flag and no timeout source to point at the budget that
// killed it. It surfaced as a Windows CI failure of TestRun_Timeout, whose 50ms
// budget lost the race to Windows process creation.
//
// A one-nanosecond timeout makes the race deterministic: the deadline is always
// already past by the time Start runs.
func TestRun_TimeoutBeforeStartIsATimeout(t *testing.T) {
	t.Parallel()
	res, err := New().Run(context.Background(), &spec.Run{
		Command:       argvCommand("echo hi", "cmd /c echo hi"),
		Timeout:       "1ns",
		TimeoutSource: "step",
	}, t.TempDir())
	if err != nil {
		t.Fatalf("Run() error = %v; an expired step timeout is an observable outcome, not a start failure", err)
	}
	if !res.TimedOut {
		t.Error("TimedOut = false, want true")
	}
	if res.TimeoutSource != "step" {
		t.Errorf("TimeoutSource = %q, want %q — the failure hint names the budget that killed the step", res.TimeoutSource, "step")
	}
	if res.ExitCode != -1 {
		t.Errorf("ExitCode = %d, want -1 (no exit status exists for a process that never ran)", res.ExitCode)
	}
	if res.Command != argvCommand("echo hi", "cmd /c echo hi") {
		t.Errorf("Command = %q, want the command as authored", res.Command)
	}
}

// TestRun_ParentCancelBeforeStartIsNotAStartFailure is the same window for a
// parent-context cancellation (Ctrl-C / suite cancel). It must read as the
// cancellation it is — the wording issue #30 established for a cancel observed
// after Wait — rather than claiming the command could not be started.
func TestRun_ParentCancelBeforeStartIsNotAStartFailure(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := New().Run(ctx, &spec.Run{Command: argvCommand("echo hi", "cmd /c echo hi")}, t.TempDir())
	if err == nil {
		t.Fatal("Run() error = nil; a cancelled run must be reported as an error")
	}
	if !errors.Is(err, context.Canceled) {
		t.Errorf("Run() error = %v, want it to wrap context.Canceled", err)
	}
	if strings.Contains(err.Error(), "failed to execute") {
		t.Errorf("Run() error = %v; a cancel is not a start failure", err)
	}
}

// TestJoinWindowsArgv_RoundTrip is a regression: the encoder `atago record`
// uses on Windows was not the inverse of windowsFields, so a recorded command
// did not replay with the argv it was recorded with. An apostrophe opened an
// unclosed single-quoted group, a double-quoted path ending in a backslash read
// its closing quote as `\"`, and a carriage return was left bare and split the
// argument. TestWindowsJoin_Boundaries in internal/cli pinned the readable
// shapes; they are kept here.
func TestJoinWindowsArgv_RoundTrip(t *testing.T) {
	t.Parallel()
	cases := [][]string{
		{`C:\Users\runner\atago.exe`, "version"},
		{`C:\Program Files\tool.exe`, "run"},
		{"tool", "O'Reilly"},
		{"tool", `C:\Program Files\data\`},
		{"tool", `C:\data\`, "next"},
		{"tool", "a\rb"},
		{"tool", "a\nb", "c\td", "e f"},
		{"tool", ""},
		{"tool", "", ""},
		{"tool", `say "hi"`},
		{"tool", `it's "quoted"`},
		{"tool", `ends with quote and backslash "\`},
		{"tool", `a\"b`},
		{"tool", `'`, `"`, `\`, `\\`},
		{"tool", `''`, `""`},
		{"tool", `{"k":"v"}`},
	}
	for _, argv := range cases {
		joined := JoinWindowsArgv(argv)
		got, err := windowsFields(joined)
		if err != nil {
			t.Errorf("%q -> %q does not tokenize: %v", argv, joined, err)
			continue
		}
		if !reflect.DeepEqual(got, argv) {
			t.Errorf("round trip changed argv: %q -> %q -> %q", argv, joined, got)
		}
	}
	// The readable shapes: a plain path stays bare, a spaced one is
	// double-quoted with its backslashes as written.
	if got := JoinWindowsArgv([]string{`C:\Users\runner\atago.exe`, "version"}); got != `C:\Users\runner\atago.exe version` {
		t.Errorf("plain Windows path must pass through: %q", got)
	}
	if got := JoinWindowsArgv([]string{`C:\Program Files\tool.exe`, "run"}); got != `"C:\Program Files\tool.exe" run` {
		t.Errorf("spaced path must be double-quoted verbatim: %q", got)
	}
}

// TestJoinWindowsArgv_RoundTripProperty checks the same contract on generated
// argv drawn from the characters windowsFields treats specially.
func TestJoinWindowsArgv_RoundTripProperty(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(t *rapid.T) {
		argv := rapid.SliceOfN(rapid.StringOfN(rapid.SampledFrom([]rune{'a', 'Z', '\\', '"', '\'', ' ', '\t', '\r', '\n', ':', 'é'}), 0, 8, -1), 1, 5).Draw(t, "argv")
		joined := JoinWindowsArgv(argv)
		got, err := windowsFields(joined)
		if err != nil {
			t.Fatalf("%q -> %q does not tokenize: %v", argv, joined, err)
		}
		if !reflect.DeepEqual(got, argv) {
			t.Fatalf("round trip changed argv: %q -> %q -> %q", argv, joined, got)
		}
	})
}
