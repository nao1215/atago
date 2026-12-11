//go:build windows

package cmd

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

// ShellCommandVariable is the environment variable that carries a `shell:
// true` command to a POSIX shell on Windows.
const ShellCommandVariable = "ATAGO_SHELL_COMMAND"

// posixArgument is what a POSIX shell on Windows receives after -c: it runs
// the command ShellCommandVariable carries. Git for Windows' and MSYS2's sh
// glob an argument that holds ? or * and take a pair of backslashes in it for
// one, so a command passed as the argument lost backslashes:
// printf '\\?\%s' printed \?\ instead of \\?\.
const posixArgument = `eval "$` + ShellCommandVariable + `"`

// ConfigureShell finishes a `shell: true` command after its environment is
// set. cmd.exe gets the raw command line: Go's default argv-to-command-line
// escaping follows the MSVCRT quoting rules, but cmd.exe never unescapes them,
// so an embedded double quote would reach the command as a literal \" (a spec
// printing JSON was the reproducer). `/S /C "<command>"` is cmd's documented
// contract: strip exactly the first and last quote and run everything between
// verbatim, as if typed at the prompt. A POSIX shell gets the command in
// ShellCommandVariable (see posixArgument). Any other shell, such as
// PowerShell, parses its command line with the MSVCRT rules Go already
// writes, and is left alone.
func ConfigureShell(c *exec.Cmd, command string) {
	switch {
	case isCmdExe(c.Path):
		c.SysProcAttr = &syscall.SysProcAttr{CmdLine: shellCmdLine(c.Path, command)}
	case isPOSIXShell(c.Path):
		c.Env = WithShellEnv(c.Env, command, true)
	}
}

// WithShellEnv returns env with the variables the shell of a `shell: true`
// command needs, for the callers that start the process themselves, such as
// the ConPTY path. A nil env stands for the parent's environment.
func WithShellEnv(env []string, command string, shell bool) []string {
	if !shell || !isPOSIXShell(shellPath()) {
		return env
	}
	if env == nil {
		env = os.Environ()
	}
	return append(append([]string(nil), env...), ShellCommandVariable+"="+command)
}

// ShellCmdLine returns the raw Windows command line that runs command through
// the shell, for the callers that must hand CreateProcess a single string
// rather than an argv — the ConPTY path used by `pty:` steps and
// `atago record --pty`, which add WithShellEnv to the environment. Keeping it
// here is what makes a pty session and a run step resolve the SAME shell.
func ShellCmdLine(command string) string { return shellCmdLine(shellPath(), command) }

// shellCmdLine composes the command line for an explicit shell binary.
func shellCmdLine(shell, command string) string {
	if isCmdExe(shell) {
		return syscall.EscapeArg(shell) + ` /S /C "` + command + `"`
	}
	args := shellArgs(shell, command)
	return syscall.EscapeArg(shell) + " " + args[0] + " " + syscall.EscapeArg(args[1])
}

// shellArgs returns the argv that hands command to shell. cmd.exe takes it
// after /c; a POSIX shell shipped by Git for Windows or MSYS2 runs
// posixArgument after -c; PowerShell, for which -c is an accepted
// abbreviation of -Command, takes the command after -c.
func shellArgs(shell, command string) []string {
	switch {
	case isCmdExe(shell):
		return []string{"/c", command}
	case isPOSIXShell(shell):
		return []string{"-c", posixArgument}
	}
	return []string{"-c", command}
}

// isPOSIXShell reports whether path names a POSIX shell: sh, bash, dash,
// zsh, ksh or ash, with or without .exe.
func isPOSIXShell(path string) bool {
	switch strings.TrimSuffix(strings.ToLower(filepath.Base(path)), ".exe") {
	case "sh", "bash", "dash", "zsh", "ksh", "ash":
		return true
	}
	return false
}

// isCmdExe reports whether path names the Windows command interpreter, which is
// what decides between the two calling conventions above. Windows paths are
// case-insensitive and the extension is optional, so both spellings count.
func isCmdExe(path string) bool {
	base := strings.ToLower(filepath.Base(path))
	return base == "cmd.exe" || base == "cmd"
}

// shellPath returns an absolute path to the shell used for `shell: true`.
//
// It deliberately does NOT trust PATH, for the same reason the POSIX build does
// not: atago prepends the *program under test*'s directory to its own PATH so a
// spec can invoke the binary by bare name, and a CLI that ships something named
// cmd.exe would then become the harness's shell — changing redirect semantics
// and exit codes for every `shell: true` step in the suite. Passing the bare
// name "cmd" to os/exec resolved exactly that way. So a fixed system location
// wins, mirroring the POSIX build's absolute /bin/sh, and ATAGO_SHELL is the
// documented override on both platforms rather than on POSIX alone.
//
// COMSPEC is consulted after %SystemRoot%\System32\cmd.exe because it is the
// weaker guarantee of the two: it is an ordinary inherited variable, whereas
// SystemRoot is the location Windows itself installs the interpreter at.
func shellPath() string {
	if s := os.Getenv("ATAGO_SHELL"); s != "" {
		return s
	}
	if root := os.Getenv("SystemRoot"); root != "" {
		if p := filepath.Join(root, "System32", "cmd.exe"); isRegularFile(p) {
			return p
		}
	}
	if c := os.Getenv("COMSPEC"); filepath.IsAbs(c) && isRegularFile(c) {
		return c
	}
	if p, err := exec.LookPath("cmd"); err == nil {
		return p
	}
	return "cmd"
}

// isRegularFile reports whether path exists and is a file, so a directory named
// cmd.exe cannot be selected as the interpreter.
func isRegularFile(path string) bool {
	// #nosec G703 -- the path is %SystemRoot%\System32\cmd.exe, COMSPEC, or the operator's own ATAGO_SHELL — machine configuration, not spec input — and Stat only reads metadata.
	fi, err := os.Stat(path)
	return err == nil && fi.Mode().IsRegular()
}
