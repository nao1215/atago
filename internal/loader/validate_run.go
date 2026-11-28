package loader

import (
	"encoding/base64"
	"slices"
	"strings"

	"github.com/nao1215/atago/internal/diag"
	"github.com/nao1215/atago/internal/spec"
)

// validateRunStep checks a run step wherever it appears. The suite.setup and
// scenario paths share the runner reference, timeout, required command,
// hermetic env, stdin, and retry checks in the same order; full adds the
// scenario-only shell-metacharacter hint (on the command) and the ssh-only
// field checks, so the two call sites stay a single source of truth (their
// only difference was those two additions).
func validateRunStep(add addFunc, where string, r *spec.Run, runners map[string]spec.Runner, full bool) {
	validateRunnerRef(add, where, "run", r.Runner, runners)
	if r.MaxRSS != nil {
		if *r.MaxRSS <= 0 {
			add(diag.OutOfRange, "%s.run.max_rss must be positive bytes", where)
		}
		if runnerIsSSH(r.Runner, runners) {
			add(diag.KeyNotHere, "%s.run.max_rss requires a local process", where)
		}
	}
	nonNegativeDuration(add, where+".run.timeout", r.Timeout, "30s")
	if r.Command == "" {
		add(diag.RequiredKey, "%s.run.command is required", where)
	} else if full && !r.ShellEnabled() && !runnerIsSSH(r.Runner, runners) {
		// Without shell, the command is tokenized into argv, so shell operators
		// (redirects, pipes, sequencing, substitution) are not honored. Rather
		// than silently pass them as literal argv, flag them with a fix-forward
		// hint (#: shell authoring UX). An ssh command is exempt: it travels
		// as one string and the REMOTE login shell always interprets it, so
		// metacharacters are honored there without any shell: opt-in.
		if tok := shellMetachar(r.Command); tok != "" {
			add(diag.KeyNeedsAnother, "%s.run.command contains the shell metacharacter %q but shell is not enabled; "+
				"set `shell: true` to run it through a shell, split it into multiple `run` steps, "+
				"or use `stdout_to` / `stderr_to` for redirection", where, tok)
		}
	}
	workdirRelativeDir(add, where+".run.cwd", r.Cwd)
	validateHermeticEnv(add, where+".run", r.ClearEnv, r.PassEnv)
	validateStdin(add, where+".run", r.Stdin)
	validateRetry(add, where+".run", r.Retry)
	validateDeterministic(add, where+".run", r)
	if full {
		validateSSHRunFields(add, where, r, runners)
	}
}

// validateStdin checks a run step's stdin source (#18): the mapping form must
// set exactly one of file/base64, and a base64 payload must decode — at load
// time, so a typo fails with a positioned message instead of mid-run.
func validateStdin(add addFunc, where string, s spec.Stdin) {
	if s.IsMapping() {
		set := 0
		if s.File != "" {
			set++
		}
		if s.Base64 != "" {
			set++
		}
		if set != 1 {
			add(diag.ChooseExactlyOne, "%s.stdin must set exactly one of file/base64 (or be a plain string for inline text)", where)
		}
	}
	if s.Base64 != "" {
		if _, err := base64.StdEncoding.DecodeString(s.Base64); err != nil {
			add(diag.BadFormat, "%s.stdin.base64 is not valid base64: %v", where, err)
		}
	}
}

// validateHermeticEnv checks the clear_env/pass_env pairing (#16): pass_env is
// only meaningful when clear_env starts the environment empty, so an
// allowlist without clear_env: true is authoring confusion and is rejected
// instead of silently ignored. Empty variable names are rejected too.
func validateHermeticEnv(add addFunc, where string, clearEnv *bool, passEnv []string) {
	if len(passEnv) == 0 {
		return
	}
	if clearEnv == nil || !*clearEnv {
		add(diag.KeyNeedsAnother, "%s.pass_env requires clear_env: true (pass_env selects host vars for a cleared environment)", where)
	}
	for i, name := range passEnv {
		if name == "" {
			add(diag.EmptyValue, "%s.pass_env[%d] must not be an empty variable name", where, i)
		}
	}
}

// runnerIsSSH reports whether name references a declared ssh-type runner.
func runnerIsSSH(name string, runners map[string]spec.Runner) bool {
	if name == "" {
		return false
	}
	rdef, ok := runners[name]
	return ok && rdef.Type == "ssh"
}

// validateSSHRunFields rejects run-step fields that only shape LOCAL execution
// when the step names an ssh runner: the command runs on the remote host, so
// env/clear_env/pass_env/sandbox_home/stdin/stdout_to/stderr_to/cwd are silently
// dropped by the engine's remote path (it forwards only the command). Rejecting
// them at load time turns a silent no-op into a clear error. timeout and retry
// are honored remotely and are intentionally absent here.
func validateSSHRunFields(add addFunc, where string, r *spec.Run, runners map[string]spec.Runner) {
	if !runnerIsSSH(r.Runner, runners) {
		return
	}
	// shell gets its own message: it is not merely ignored — the remote login
	// shell ALWAYS interprets the command string, so the knob has nothing to
	// switch and an authored value only misleads.
	if r.Shell != nil {
		add(diag.KeyNotHere, "%s.run.shell has no effect on an ssh runner (the remote login shell always interprets the command)", where)
	}
	fields := []struct {
		set   bool
		field string
	}{
		{r.SandboxHome != nil, "sandbox_home"},
		{r.ClearEnv != nil, "clear_env"},
		{len(r.PassEnv) > 0, "pass_env"},
		{len(r.Env) > 0, "env"},
		{!r.Stdin.IsZero(), "stdin"},
		{r.StdoutTo != "", "stdout_to"},
		{r.StderrTo != "", "stderr_to"},
		{r.Cwd != "", "cwd"},
	}
	for _, f := range fields {
		if f.set {
			add(diag.KeyNotHere, "%s.run.%s has no effect on an ssh runner (the command runs remotely; only command/runner/timeout apply)", where, f.field)
		}
	}
}

// shellMetachar returns the first shell metacharacter found outside quotes in a
// command, or "" if none. It backs the `shell: false` guard: with shell off the
// command is tokenized into argv, so operators like `>` or `|` would be passed
// as literal arguments instead of doing what the author expects. Single- and
// double-quoted regions are skipped so a quoted `">"` argument is not flagged,
// and a backslash escapes the next byte (outside single quotes) so an escaped
// `\>` — or the `\'` that a posix-quoted literal apostrophe produces — is not
// read as an operator and does not desync the quote tracking. This mirrors the
// tokenizer the no-shell path actually uses, so a command `atago record` emits
// for a literal argument containing `<` round-trips instead of being rejected.
func shellMetachar(cmd string) string {
	var quote rune // 0, '\'' or '"' when inside a quoted region
	runes := []rune(cmd)
	for i := 0; i < len(runes); i++ {
		c := runes[i]
		if quote == '\'' {
			// Single quotes are literal: only a closing quote ends the region,
			// and a backslash carries no special meaning inside it.
			if c == '\'' {
				quote = 0
			}
			continue
		}
		if c == '\\' {
			// Outside single quotes a backslash escapes the next byte, so it is
			// a literal argument character, never a shell operator. Skip both.
			i++
			continue
		}
		if quote == '"' {
			if c == '"' {
				quote = 0
			}
			continue
		}
		if c == '\'' || c == '"' {
			quote = c
			continue
		}
		if op := metacharAt(runes, i); op != "" {
			return op
		}
	}
	return ""
}

// metacharAt reports the guarded shell operator starting at runes[i], or ""
// when the rune is ordinary. A lone `&` (background) is not in the guarded set.
func metacharAt(runes []rune, i int) string {
	next := func(r rune) bool { return i+1 < len(runes) && runes[i+1] == r }
	switch runes[i] {
	case '`':
		return "`"
	case '|':
		if next('|') {
			return "||"
		}
		return "|"
	case '&':
		if next('&') {
			return "&&"
		}
	case ';':
		return ";"
	case '<':
		return "<"
	case '>':
		if next('>') {
			return ">>"
		}
		return ">"
	case '$':
		if next('(') {
			return "$("
		}
	}
	return ""
}

// validateRetry validates a retry block; where already names the owning step
// action (".run" or ".http") so messages read e.g. "steps[0].http.retry.times".
func validateRetry(add addFunc, where string, r *spec.Retry) {
	if r == nil {
		return
	}
	if r.Times < 1 {
		add(diag.OutOfRange, "%s.retry.times must be >= 1 (got %d)", where, r.Times)
	}
	nonNegativeDuration(add, where+".retry.interval", r.Interval, "500ms")
	if r.Until == nil {
		add(diag.RequiredKey, "%s.retry.until is required", where)
		return
	}
	validateAssert(add, where+".retry.until", r.Until, nil)
	// A retry's until is evaluated against the raw exec result of each attempt.
	// changes (the workdir delta) is computed only for a top-level assert
	// directly after the step, and screen renders a pty step's terminal — a
	// run/http result is never a pty. Neither can ever hold here, so the step
	// would only ever exhaust its budget: reject them at load time instead.
	if r.Until.Changes != nil {
		add(diag.KeyNotHere, "%s.retry.until.changes cannot be satisfied in a retry condition (the workdir delta is computed only for a top-level assert directly after the step, never for the exec result a retry polls); move it to an assert after the step", where)
	}
	if r.Until.Screen != nil {
		add(diag.KeyNotHere, "%s.retry.until.screen cannot be satisfied in a retry condition (screen renders a pty step's terminal, and a run/http result is never a pty); move it to an assert after a pty step", where)
	}
}

// validateDeterministic checks the same-input-same-output claim (#398): a
// satisfiable run count, observables atago knows how to compare, and no
// combination whose meaning would be self-contradictory.
func validateDeterministic(add addFunc, where string, r *spec.Run) {
	d := r.Deterministic
	if d == nil {
		return
	}
	if d.Runs != 0 && d.Runs < 2 {
		add(diag.OutOfRange, "%s.deterministic.runs must be at least 2 — comparing one run against itself proves nothing (got %d)", where, d.Runs)
	}
	if d.Runs > spec.MaxDeterministicRuns {
		add(diag.OutOfRange, "%s.deterministic.runs is capped at %d; a larger number is a benchmark, not a test (got %d)",
			where, spec.MaxDeterministicRuns, d.Runs)
	}
	// An explicitly empty list is not "compare nothing": Comparables falls back
	// to the default pair, so the spec silently compares stdout and exit_code
	// after asking for neither — and a deliberately nondeterministic command
	// fails a comparison the author thought they had disabled. Absent stays the
	// unset case the default exists for.
	if d.Compare != nil && len(d.Compare) == 0 {
		add(diag.EmptyList, "%s.deterministic.compare must not be empty — an empty list is not \"compare nothing\"; remove the deterministic block to compare nothing, or name the observables to compare", where)
	}
	seen := map[string]bool{}
	for _, name := range d.Compare {
		if !slices.Contains(spec.DeterministicObservables, name) {
			add(diag.NotAllowedValue, "%s.deterministic.compare has unknown observable %q; use one of %s",
				where, name, strings.Join(spec.DeterministicObservables, "/"))
			continue
		}
		if seen[name] {
			add(diag.DuplicateEntry, "%s.deterministic.compare lists %q more than once", where, name)
		}
		seen[name] = true
	}
	// Retrying a determinism probe is self-contradictory: retry exists to let a
	// command converge on a different answer, which is the very thing this
	// claims will not happen.
	if r.Retry != nil {
		add(diag.ExclusiveKeys, "%s: deterministic cannot be combined with retry — retry re-runs until the answer CHANGES, deterministic asserts it does not", where)
	}
}
