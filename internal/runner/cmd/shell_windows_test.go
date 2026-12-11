//go:build windows

package cmd

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestIsCmdExe pins which names select cmd.exe's calling convention. Windows
// paths are case-insensitive and the extension is optional, so both spellings
// count in any case; anything else is treated as a shell that takes -c.
func TestIsCmdExe(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		path string
		want bool
	}{
		{`C:\Windows\System32\cmd.exe`, true},
		{`C:\Windows\System32\CMD.EXE`, true},
		{"cmd", true},
		{"cmd.exe", true},
		{`C:\Program Files\Git\bin\bash.exe`, false},
		{"bash", false},
		{"pwsh.exe", false},
		{`C:\tools\cmd.bat`, false}, // PATHEXT would resolve a bare `cmd` to this
	} {
		if got := isCmdExe(tt.path); got != tt.want {
			t.Errorf("isCmdExe(%q) = %v, want %v", tt.path, got, tt.want)
		}
	}
}

// TestShellArgs_PerInterpreter covers the calling conventions: cmd.exe takes
// the command after /c, a POSIX shell evaluates ATAGO_SHELL_COMMAND after -c,
// and any other shell takes the command after -c.
func TestShellArgs_PerInterpreter(t *testing.T) {
	t.Parallel()
	if got := shellArgs(`C:\Windows\System32\cmd.exe`, "echo hi"); len(got) != 2 || got[0] != "/c" || got[1] != "echo hi" {
		t.Errorf("shellArgs(cmd.exe) = %v, want [/c echo hi]", got)
	}
	if got := shellArgs(`C:\Program Files\Git\bin\bash.exe`, "echo hi"); len(got) != 2 || got[0] != "-c" || got[1] != `eval "$ATAGO_SHELL_COMMAND"` {
		t.Errorf("shellArgs(bash.exe) = %v, want [-c eval \"$ATAGO_SHELL_COMMAND\"]", got)
	}
	if got := shellArgs(`C:\Program Files\PowerShell\7\pwsh.exe`, "echo hi"); len(got) != 2 || got[0] != "-c" || got[1] != "echo hi" {
		t.Errorf("shellArgs(pwsh.exe) = %v, want [-c echo hi]", got)
	}
}

// TestShellCmdLine_QuotesTheInterpreter is the ConPTY half. The command line
// CreateProcess receives has to name the interpreter with its own quoting —
// %SystemRoot% under "Program Files" is not hypothetical on a customized host —
// while cmd.exe's `/S /C "<command>"` contract still passes the command through
// verbatim, so an embedded double quote survives.
func TestShellCmdLine_QuotesTheInterpreter(t *testing.T) {
	t.Parallel()
	got := shellCmdLine(`C:\Program Files\cmd.exe`, `echo {"id":7}`)
	want := `"C:\Program Files\cmd.exe" /S /C "echo {"id":7}"`
	if got != want {
		t.Errorf("shellCmdLine(cmd.exe) = %q, want %q", got, want)
	}
	// A POSIX shell evaluates ATAGO_SHELL_COMMAND, so its command line holds
	// nothing of the command; another shell parses MSVCRT quoting, so the
	// command is escaped as one argument rather than handed over raw.
	got = shellCmdLine(`C:\Git\bash.exe`, `echo "hi there"`)
	if want := `C:\Git\bash.exe -c "eval \"$ATAGO_SHELL_COMMAND\""`; got != want {
		t.Errorf("shellCmdLine(bash.exe) = %q, want %q", got, want)
	}
	got = shellCmdLine(`C:\pwsh.exe`, `echo "hi there"`)
	if !strings.HasPrefix(got, `C:\pwsh.exe -c `) || strings.Contains(got, `/S /C`) {
		t.Errorf("shellCmdLine(pwsh.exe) = %q, want the interpreter, -c and no cmd.exe switches", got)
	}
}

// TestShellPath_ResolvesAbsolutely is the Windows half of the anti-hijack
// contract: with no override the interpreter comes from %SystemRoot%, never
// from a bare name os/exec would look up on the PATH that atago has already
// prepended the program under test to.
func TestShellPath_ResolvesAbsolutely(t *testing.T) {
	t.Setenv("ATAGO_SHELL", "")
	got := shellPath()
	if !filepath.IsAbs(got) {
		t.Fatalf("shellPath() = %q, want an absolute path", got)
	}
	if strings.ToLower(filepath.Base(got)) != "cmd.exe" {
		t.Errorf("shellPath() = %q, want cmd.exe", got)
	}
	if _, err := os.Stat(got); err != nil {
		t.Errorf("shellPath() = %q, which does not exist: %v", got, err)
	}
}

// TestShellPath_SystemRootWinsOverComspec pins the precedence: COMSPEC is an
// ordinary inherited variable, %SystemRoot%\System32\cmd.exe is where Windows
// itself installs the interpreter, so the fixed location is preferred.
func TestShellPath_SystemRootWinsOverComspec(t *testing.T) {
	t.Setenv("ATAGO_SHELL", "")
	t.Setenv("COMSPEC", `C:\definitely\not\here\cmd.exe`)
	got := shellPath()
	if strings.EqualFold(got, `C:\definitely\not\here\cmd.exe`) {
		t.Fatal("shellPath() took a COMSPEC that does not exist")
	}
	root := os.Getenv("SystemRoot")
	if root == "" {
		t.Skip("no SystemRoot on this host to compare against")
	}
	if want := filepath.Join(root, "System32", "cmd.exe"); !strings.EqualFold(got, want) {
		t.Errorf("shellPath() = %q, want %q", got, want)
	}
}

// TestPOSIXShellKeepsBackslashes runs a shell: true command with a wildcard
// character and backslashes through the bash ATAGO_SHELL names, as the
// Windows E2E job does. Git for Windows' bash globs an argument holding ?
// or * and takes a backslash pair in it for one, so a command passed as its
// -c argument lost backslashes (kago met it with printf '\\\\?\\%s').
func TestPOSIXShellKeepsBackslashes(t *testing.T) {
	const bash = `C:\Program Files\Git\bin\bash.exe`
	if _, err := os.Stat(bash); err != nil {
		if os.Getenv("GITHUB_ACTIONS") == "true" {
			t.Fatalf("no Git for Windows bash on the runner: %v", err)
		}
		t.Skipf("no Git for Windows bash: %v", err)
	}
	t.Setenv("ATAGO_SHELL", bash)
	const want = `\\?\C:\a b\*.txt`
	command := `printf '%s' '` + want + `'`
	name, args, err := CommandLine(command, true)
	if err != nil {
		t.Fatal(err)
	}
	c := exec.CommandContext(t.Context(), name, args...)
	ConfigureShell(c, command)
	output, err := c.Output()
	if err != nil || string(output) != want {
		t.Fatalf("%s %q: %q %v, want %q", name, args, output, err, want)
	}
}
