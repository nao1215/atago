package loader

import (
	"fmt"
	"regexp"
	"time"

	"github.com/nao1215/atago/internal/diag"
	"github.com/nao1215/atago/internal/spec"
)

// validatePTY checks a pty step (#8): a command, sane duration/size values,
// and a session whose entries each set exactly one of expect/send/expect_screen.
func validatePTY(add addFunc, where string, p *spec.PTY) {
	if p.MaxRSS != nil && *p.MaxRSS <= 0 {
		add(diag.OutOfRange, "%s.pty.max_rss must be positive bytes", where)
	}
	if p.Command == "" {
		add(diag.RequiredKey, "%s.pty.command is required", where)
	}
	positiveDuration(add, where+".pty.timeout", p.Timeout, "30s", "30s")
	workdirRelativeDir(add, where+".pty.cwd", p.Cwd)
	validateHermeticEnv(add, where+".pty", p.ClearEnv, p.PassEnv)
	if p.Graphics != "" && p.Graphics != spec.PTYGraphicsKitty {
		add(diag.NotAllowedValue, "%s.pty.graphics %q is not supported (the only value is %q)", where, p.Graphics, spec.PTYGraphicsKitty)
	}
	// A pty size is a uint16 on the wire; reject values the terminal cannot
	// represent instead of silently truncating.
	if p.Rows < 0 || p.Cols < 0 || p.Rows > 65535 || p.Cols > 65535 {
		add(diag.OutOfRange, "%s.pty: rows/cols must be between 0 and 65535", where)
	}
	validatePTYActions(add, where+".pty.session", p.Session, sessionBudget{where: where + ".pty.timeout", value: p.Timeout})
}

func validatePTYActions(add addFunc, where string, actions []spec.PTYAction, budget sessionBudget) {
	for i, a := range actions {
		aw := fmt.Sprintf("%s[%d]", where, i)
		hasExpect := a.Expect != ""
		hasSend := a.Send != nil
		hasExpectScreen := a.ExpectScreen != nil
		hasResize := a.Resize != nil
		hasExec := a.Exec != nil
		hasRepeat := a.Repeat != nil
		switch {
		case countBools(hasExpect, hasSend, hasExpectScreen, hasResize, hasExec, hasRepeat) > 1:
			add(diag.ChooseExactlyOne, "%s: set exactly one of expect/send/expect_screen/resize/exec/repeat (got more than one)", aw)
		case !hasExpect && !hasSend && !hasExpectScreen && !hasResize && !hasExec && !hasRepeat:
			add(diag.ChooseExactlyOne, "%s: set exactly one of expect/send/expect_screen/resize/exec/repeat (an empty send: \"\" transmits EOF)", aw)
		case hasRepeat:
			validatePTYRepeat(add, aw+".repeat", a.Repeat, budget)
		case hasExpect:
			if _, err := regexp.Compile(a.Expect); err != nil {
				add(diag.BadRegexp, "%s.expect %q is not a valid regexp: %v", aw, a.Expect, err)
			}
		case hasSend:
			// A named key must be in the vocabulary (#26); a typo'd key would
			// otherwise silently send nothing.
			if a.Send.Key != "" && !spec.ValidPTYKey(a.Send.Key) {
				add(diag.NotAllowedValue, "%s.send.key %q is not a supported key (supported: %s)", aw, a.Send.Key, spec.PTYKeyNames())
			}
			if a.Send.Mouse != nil {
				validatePTYMouse(add, aw+".send.mouse", a.Send.Mouse)
			}
		case hasExpectScreen:
			validatePTYExpectScreen(add, aw+".expect_screen", a.ExpectScreen, budget)
		case hasResize:
			// Both dimensions are required: a resize that names one side would
			// have to invent the other, and a terminal has no natural "keep".
			if a.Resize.Rows < 1 || a.Resize.Cols < 1 {
				add(diag.RequiredKey, "%s.resize: rows and cols are both required and must be at least 1", aw)
			} else if a.Resize.Rows > 65535 || a.Resize.Cols > 65535 {
				add(diag.OutOfRange, "%s.resize: rows/cols must be between 1 and 65535", aw)
			}
		case hasExec:
			if a.Exec.Command == "" {
				add(diag.RequiredKey, "%s.exec.command is required", aw)
			}
			positiveDuration(add, aw+".exec.timeout", a.Exec.Timeout, "10s", "10s")
		}
	}
}

// validatePTYMouse checks a mouse event (#381). Row and column are 1-based
// screen cells with no upper bound checked here: a mid-session resize can change
// the screen size, so the only honest claim at load time is that they name a
// cell at all.
func validatePTYMouse(add addFunc, where string, m *spec.PTYMouse) {
	if m.Row < 1 || m.Col < 1 {
		add(diag.OutOfRange, "%s: row and col are required 1-based screen cells (got row %d, col %d)", where, m.Row, m.Col)
	}
	if m.Button != "" && !spec.ValidPTYMouseButton(m.Button) {
		add(diag.NotAllowedValue, "%s.button %q is not a supported button (supported: %s)", where, m.Button, spec.PTYMouseButtonNames())
	}
	if m.Action != "" && !spec.ValidPTYMouseAction(m.Action) {
		add(diag.NotAllowedValue, "%s.action %q is not a supported action (supported: %s)", where, m.Action, spec.PTYMouseActionNames())
	}
	// A wheel notch is a single event in the SGR encoding — there is nothing to
	// release — so asking for one is a mistake worth naming rather than a no-op.
	if m.IsWheel() && m.Action == "release" {
		add(diag.ExclusiveKeys, "%s: a wheel button has no release event; use action: press (the default click sends one notch)", where)
	}
	seen := map[string]bool{}
	for _, mod := range m.Mods {
		if !spec.ValidPTYMouseMod(mod) {
			add(diag.NotAllowedValue, "%s.mods %q is not a supported modifier (supported: %s)", where, mod, spec.PTYMouseModNames())
			continue
		}
		// A modifier is a bit, so naming it twice says nothing new — and a spec
		// that repeats one is far more likely to have meant two different ones.
		if seen[mod] {
			add(diag.DuplicateEntry, "%s.mods lists %q twice", where, mod)
		}
		seen[mod] = true
	}
}

// sessionBudget is the pty step's own timeout — the bound an expect_screen wait
// runs under when it sets no timeout of its own. It carries where the value was
// written so the diagnostic can name the knob the author has to change.
type sessionBudget struct {
	where string
	value string
}

func validatePTYExpectScreen(add addFunc, where string, es *spec.PTYExpectScreen, session sessionBudget) {
	// Share the screen validator so a mid-session wait accepts exactly what the
	// post-step assert does — including an attrs-only wait (#382).
	validateScreen(add, where, &es.ScreenAssert)
	if es.Snapshot != "" {
		add(diag.KeyNotHere, "%s.snapshot is not supported in expect_screen; use a post-step assert screen snapshot or text matchers here", where)
	}
	if es.Trim != nil {
		add(diag.KeyNotHere, "%s.trim is not supported in expect_screen", where)
	}
	if es.Images != nil {
		// A baseline resolves against the spec directory, which a mid-session
		// wait does not have; comparing pixels belongs to the post-step assert.
		for i := range es.Images.Contains {
			if es.Images.Contains[i].SimilarTo != "" {
				add(diag.KeyNotHere, "%s.images.contains[%d].similar_to is not supported in expect_screen; wait for the image by size or count here and compare pixels in a post-step assert screen", where, i)
			}
		}
	}
	if es.Images != nil && es.Images.Window != "" {
		window, _ := time.ParseDuration(es.Images.Window)
		bound := es.Timeout
		if bound == "" {
			bound = session.value
		}
		if bound == "" {
			bound = spec.DefaultPTYSessionTimeout.String()
		}
		limit, _ := time.ParseDuration(bound)
		if window > limit {
			add(diag.EmptyInterval, "%s.images.window must not exceed the wait timeout", where)
		}
		if es.StableFor != "" {
			add(diag.ExclusiveKeys, "%s: images.window cannot combine with stable_for", where)
		}
	}
	positiveDuration(add, where+".timeout", es.Timeout, "", "")
	positiveDuration(add, where+".stable_for", es.StableFor, "", "")
	// A stable_for above the budget that bounds the wait can never be satisfied.
	// The budget is the action's own timeout when it sets one, and otherwise the
	// enclosing session timeout (or its built-in default) — one comparison over
	// whichever applies, so the two contradictions cannot be reported by
	// different rules that drift apart.
	bound, boundWhere := es.Timeout, where+".timeout"
	if bound == "" {
		bound, boundWhere = session.value, session.where
	}
	if bound == "" {
		bound, boundWhere = spec.DefaultPTYSessionTimeout.String(), "the pty session timeout"
	}
	if es.StableFor == "" || bound == "" {
		return
	}
	limit, lerr := time.ParseDuration(bound)
	stable, serr := time.ParseDuration(es.StableFor)
	if lerr == nil && serr == nil && stable > limit {
		add(diag.EmptyInterval, "%s.stable_for %q must not exceed %s %q", where, es.StableFor, boundWhere, bound)
	}
}

func countBools(xs ...bool) int {
	n := 0
	for _, x := range xs {
		if x {
			n++
		}
	}
	return n
}

func validatePTYRepeat(add addFunc, where string, r *spec.PTYRepeat, budget sessionBudget) {
	if r.Count != nil && *r.Count < 1 {
		add(diag.OutOfRange, "%s.count must be positive", where)
	}
	if r.Count != nil {
		if r.Until != nil || r.MaxCount != nil {
			add(diag.ExclusiveKeys, "%s: count cannot combine with until/max_count", where)
		}
	} else {
		if r.Until == nil || r.MaxCount == nil {
			add(diag.RequiredKey, "%s needs count or both until and max_count", where)
		}
		if r.MaxCount != nil && *r.MaxCount < 1 {
			add(diag.OutOfRange, "%s.max_count must be positive", where)
		}
	}
	if len(r.Steps) == 0 {
		add(diag.EmptyList, "%s.steps must not be empty", where)
	}
	actions := make([]spec.PTYAction, len(r.Steps))
	for i, a := range r.Steps {
		actions[i] = spec.PTYAction{Send: a.Send, ExpectScreen: a.ExpectScreen}
	}
	validatePTYActions(add, where+".steps", actions, budget)
	if r.Until != nil {
		if r.Until.Images != nil && r.Until.Images.Window != "" {
			add(diag.KeyNotHere, "%s.until.images.window cannot be used in an instantaneous until condition", where)
		}
		validatePTYExpectScreen(add, where+".until", &spec.PTYExpectScreen{ScreenAssert: *r.Until}, budget)
	}
}
