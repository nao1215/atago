package engine

import (
	"context"
	"fmt"
	"strings"

	"github.com/nao1215/atago/internal/assert"
	"github.com/nao1215/atago/internal/diag"
	"github.com/nao1215/atago/internal/runner"
	runnercmd "github.com/nao1215/atago/internal/runner/cmd"
	"github.com/nao1215/atago/internal/runner/ptyrun"
	"github.com/nao1215/atago/internal/security"
	"github.com/nao1215/atago/internal/spec"
	"github.com/nao1215/atago/internal/store"
)

// runPTY executes a pty step (#8): expand ${name} in the command and session,
// compose the process environment (scenario env layered under the step's own,
// both expanded), and drive the terminal session in the scenario workdir.
func (e *Engine) runPTY(ctx context.Context, p *spec.PTY, st *store.Store, scenarioEnv map[string]string, workdir, specDir string, masker *security.Masker) (*runner.Result, *ptyrun.ExpectFailure, error) {
	// Guard every session entry against a live unresolved ${name}/${env:NAME}
	// before any terminal I/O (#78): otherwise st.Expand leaves the reference
	// verbatim and it would be TYPED into the program (or matched literally by an
	// expect), so a typo'd store name or a forgotten env: wiring feeds garbage to
	// the program under test instead of failing at the mistake. Checking all
	// entries up front guarantees a half-typed secret placeholder never reaches
	// the child. Escaped $${...} literals are exempt (Unresolved skips them).
	if err := checkPTYSessionResolved(p.Session, st); err != nil {
		return nil, nil, err
	}
	// The command that STARTS the session gets the same guard a run step's
	// command gets. Without it the session entries were checked while the
	// program they talk to was launched from text carrying the reference
	// verbatim, so `command: "myapp ${env:PROFILE}"` with PROFILE unset started
	// a program with the literal `${env:PROFILE}` as an argument and the failure
	// arrived from the program instead of from the mistake in the spec.
	if msg := commandRefGuard(st, "pty", p.Command, p.Cwd, p.ShellEnabled()); msg != "" {
		return nil, nil, diag.VariableUnresolved.Errorf("%s", msg)
	}
	// The shared walker is the one list of what a pty step expands (command,
	// cwd, env values, and every session entry); the engine only composes the
	// runtime environment on top of it.
	c := *spec.WalkPTYStrings(p, st.Expand)
	merged := make(map[string]string, len(scenarioEnv)+len(c.Env))
	for k, v := range st.ExpandMap(scenarioEnv) {
		merged[k] = v
	}
	for k, v := range c.Env { // step env overrides scenario env
		merged[k] = v
	}
	// A pty step drives a REAL terminal, and full-screen TUIs (less, vim, htop —
	// anything ncurses/termios) consult $TERM to decide whether to draw at all:
	// an unset or "dumb" TERM makes them refuse full-screen mode ("terminal is
	// not fully functional") or fall back to line mode, so a pty/screen assertion
	// can never see the real UI. atago renders the transcript through an
	// xterm-compatible vt10x emulator, so default TERM to xterm-256color unless
	// the spec set it — giving deterministic behavior regardless of the host's
	// own TERM (unset in CI, tmux/screen locally).
	if _, ok := merged["TERM"]; !ok {
		merged["TERM"] = "xterm-256color"
	}
	c.Env = merged
	// Register a secret-named variable's expanded value before the session
	// starts, so the transcript and screen checks it produces are masked.
	masker.AddFromEnv(c.Env)
	// sandbox_home (#71) redirects the pty child's home under ${workdir}/.atago-home.
	var sandbox map[string]string
	if c.SandboxHomeEnabled() {
		s, err := runnercmd.EnsureSandboxHome(workdir)
		if err != nil {
			return nil, nil, err
		}
		sandbox = s
	}
	return ptyrun.Run(ctx, &c, workdir, runnercmd.BuildEnv(c.Env, c.ClearEnvEnabled(), c.PassEnv, sandbox), ptyrun.WithSpecDir(specDir))
}

// checkPTYSessionResolved reports the first session entry whose send text or
// expect pattern carries a live unresolved ${name}/${env:NAME} reference (#78).
// It mirrors the run.command guard's message — naming the entry, the reference,
// and the $${...} literal escape — so the fix-forward path is identical. Named
// keys and the empty-string EOF send have no text to resolve and are skipped.
func checkPTYSessionResolved(session []spec.PTYAction, st *store.Store) error {
	for i, a := range session {
		if err := checkRepeatResolved(a.Repeat, st); err != nil {
			return err
		}
		if err := unresolvedRefError(i, "expect", a.Expect, st); err != nil {
			return err
		}
		if a.Send != nil && a.Send.Text != nil {
			if err := unresolvedRefError(i, "send", *a.Send.Text, st); err != nil {
				return err
			}
		}
		if a.Send != nil && a.Send.Paste != nil {
			if err := unresolvedRefError(i, "send", *a.Send.Paste, st); err != nil {
				return err
			}
		}
		// A typo'd reference in an exec would run a command nobody wrote, on the
		// host, with the step's environment — the one place in a session where
		// that is worth catching before anything starts (#380).
		if a.Exec != nil {
			if err := unresolvedRefError(i, "exec", a.Exec.Command, st); err != nil {
				return err
			}
		}
		var unresolved error
		spec.WalkPTYExpectScreenStrings(a.ExpectScreen, func(s string) string {
			if unresolved == nil {
				unresolved = unresolvedRefError(i, "expect_screen", s, st)
			}
			return s
		})
		if unresolved != nil {
			return unresolved
		}
	}
	return nil
}

// unresolvedRefError returns an explained error for the first unresolved
// reference in text, or nil when every reference resolves.
func unresolvedRefError(idx int, field, text string, st *store.Store) error {
	names := st.Unresolved(text)
	if len(names) == 0 {
		return nil
	}
	name := names[0]
	if envName, isEnv := strings.CutPrefix(name, "env:"); isEnv {
		return diag.VariableUnresolved.Errorf("pty session entry %[1]d (%[2]s) references ${env:%[3]s}, but the environment variable %[3]s is not set; set it or write $${env:%[3]s} for the literal text",
			idx, field, envName)
	}
	return diag.VariableUnresolved.Errorf("pty session entry %[1]d (%[2]s) references ${%[3]s}, but no variable with that name is defined (builtins, matrix vars, store, ready.store, env:); define the variable or write $${%[3]s} for the literal text",
		idx, field, name)
}

// ptyExpectCheck converts a never-matched session expect into the structured
// check shape every other failure uses, so the console block and JSON report
// need no new machinery.
func ptyExpectCheck(ef *ptyrun.ExpectFailure) *assert.CheckResult {
	if ef.Check != nil {
		return ef.Check
	}
	return &assert.CheckResult{
		Desc:           fmt.Sprintf("pty expect /%s/", ef.Pattern),
		Expected:       fmt.Sprintf("terminal transcript matches /%s/", ef.Pattern),
		Actual:         ef.Transcript,
		Hint:           "the expected pattern never appeared in the terminal transcript before the session timeout",
		ArtifactKind:   "pty",
		ArtifactActual: []byte(ef.Transcript),
	}
}

func checkRepeatResolved(r *spec.PTYRepeat, st *store.Store) error {
	if r == nil {
		return nil
	}
	actions := make([]spec.PTYAction, 0, len(r.Steps)+1)
	for _, a := range r.Steps {
		actions = append(actions, spec.PTYAction{Send: a.Send, ExpectScreen: a.ExpectScreen})
	}
	if r.Until != nil {
		actions = append(actions, spec.PTYAction{ExpectScreen: &spec.PTYExpectScreen{ScreenAssert: *r.Until}})
	}
	return checkPTYSessionResolved(actions, st)
}
