package loader

import (
	"maps"

	"github.com/nao1215/atago/internal/spec"
	"github.com/nao1215/atago/internal/yaml"
)

// applyDefaults expands the top-level `defaults:` block into the concrete
// scenario model. It runs after matrix expansion and before
// validation, so the merged result is validated and the engine only ever sees
// fully-resolved scenarios — `defaults` is pure authoring sugar with no runtime
// model of its own.
//
// Merge rules: an explicitly-authored value always wins; maps shallow-merge (the
// authored key wins per key); a nil pointer or a key left out counts as "unset"
// and takes the default — so an authored `shell: false` beats a defaulted
// `shell: true` (Shell is a *bool precisely to keep unset and false distinct),
// and an authored `runner: ""` or `cwd: ""` beats a defaulted one (the loader
// marks which keys the document writes, see markAuthoredKeys). Other strings
// still read "" as unset: timeout documents "" as unset and "0" as no limit.
func applyDefaults(s *spec.Spec) {
	d := s.Defaults
	if d == nil {
		return
	}
	for i := range s.Scenarios {
		sc := &s.Scenarios[i]
		if d.Scenario != nil {
			sc.Env = mergeStringMap(d.Scenario.Env, sc.Env)
			// A gate is taken whole rather than merged: a scenario that states
			// its own condition means that one, and silently ANDing a
			// file-level condition onto it would make the scenario's own line
			// no longer describe when it runs.
			if sc.Only == nil {
				sc.Only = d.Scenario.Only
			}
			if sc.Skip == nil {
				sc.Skip = d.Scenario.Skip
			}
		}
		if d.Service != nil {
			for j := range sc.Services {
				mergeServiceDefaults(d.Service, &sc.Services[j])
			}
		}
		if d.Run != nil {
			mergeStepRunDefaults(d.Run, sc.Steps, s.Runners)
			// Teardown steps are steps too: shared run defaults (shell, env, ...)
			// apply so cleanup does not need to re-declare them.
			mergeStepRunDefaults(d.Run, sc.Teardown, s.Runners)
		}
	}
}

// mergeStepRunDefaults layers defaults.run beneath every run and pty step in
// one step list. A pty step carries the same environment surface as a run step
// (env/clear_env/pass_env/sandbox_home), so defaults.run layers that shared
// subset onto it too (#77) — without it, a shared sandbox_home would leave pty
// children on the host home.
func mergeStepRunDefaults(def *spec.Run, steps []spec.Step, runners map[string]spec.Runner) {
	for j := range steps {
		if steps[j].Run != nil {
			mergeRunDefaults(def, steps[j].Run, runners)
		}
		if steps[j].PTY != nil {
			mergePTYDefaults(def, steps[j].PTY)
		}
	}
}

// mergeStringMap returns a shallow merge of def under own: every default key is
// present unless own overrides it. It returns own unchanged when there is nothing
// to add, and never mutates either input.
func mergeStringMap(def, own map[string]string) map[string]string {
	if len(def) == 0 {
		return own
	}
	out := make(map[string]string, len(def)+len(own))
	maps.Copy(out, def)
	maps.Copy(out, own)
	return out
}

// runnerHasCwd reports whether name references a declared command runner that
// carries its own cwd — the one runner knob defaults.run also owns, and so the
// one place where a load-time fill could hide a more specific value (#498).
// Only cmd runners run local commands; any other type on a run step is an error
// the engine reports, and none of them relocate a working directory.
func runnerHasCwd(name string, runners map[string]spec.Runner) bool {
	if name == "" {
		return false
	}
	rdef, ok := runners[name]
	return ok && rdef.Cwd != "" && (rdef.Type == "cmd" || rdef.Type == "")
}

// mergeRunDefaults layers def beneath an authored run step. Command and Retry are
// intentionally not merged (they are per-step; the validator rejects them on
// defaults.run so a stray value is never silently ignored).
func mergeRunDefaults(def, r *spec.Run, runners map[string]spec.Runner) {
	// An authored runner, even "", is the step's own decision: "" means a local
	// command, not "take the default". A value an earlier (stronger) defaults
	// layer filled is kept too; applyProject keeps a manifest default out where
	// the file's own defaults wrote the key, even as "".
	if !r.RunnerSet && r.Runner == "" {
		r.Runner = def.Runner
	}
	// An ssh step runs its command on a remote host, where none of the
	// environment-shaping or shell/cwd defaults have any effect —
	// validateSSHRunFields rejects them. Layering defaults.run onto such a step
	// would turn a shared `defaults.run.env` (or shell/cwd/…) into a load error
	// for an ssh step the author left bare, so only the runner default (resolved
	// above) crosses over to ssh steps.
	if runnerIsSSH(r.Runner, runners) {
		return
	}
	if r.Shell == nil {
		r.Shell = def.Shell
	}
	// A runner names a directory more specifically than a suite-wide default
	// does, so a step whose cmd runner declares its own cwd must not take
	// defaults.run.cwd: the engine layers the runner's value beneath the step's
	// at exec time, and a string-fill here would leave that layering nothing to
	// do, inverting the documented step > runner > defaults.run order (#498).
	// CwdSet stays the step's own mark: an empty default is not the step
	// asking for the workdir, so a runner's cwd still applies beneath it.
	if !r.CwdSet && r.Cwd == "" && !runnerHasCwd(r.Runner, runners) {
		r.Cwd = def.Cwd
	}
	// Timeout is deliberately NOT merged here: the engine resolves the full
	// precedence chain (step > runner > defaults.run > suite > built-in, #17)
	// itself, and merging at load time would erase which level supplied the
	// value — the timeout-kill hint names that level, and a runner-common
	// timeout must beat defaults.run.timeout, which a string-fill here would
	// invert.
	// Stdin is deliberately NOT merged: like command it is per-step input
	// data, and the validator rejects it on defaults.run (#18).
	r.Env = mergeStringMap(def.Env, r.Env)
	if r.ClearEnv == nil {
		r.ClearEnv = def.ClearEnv
	}
	if r.SandboxHome == nil {
		r.SandboxHome = def.SandboxHome
	}
	// pass_env is meaningless without clear_env, so a step that authored
	// `clear_env: false` does not inherit the default allowlist (#16).
	if r.PassEnv == nil && r.ClearEnvEnabled() {
		r.PassEnv = def.PassEnv
	}
}

// mergePTYDefaults layers defaults.run's environment-shaping subset beneath an
// authored pty step (#77). Only env/clear_env/pass_env/sandbox_home cross over —
// a pty step shares exactly that environment surface with a run step. Run-only
// fields (runner, shell, cwd, timeout, stdin, redirects, retry) do NOT leak:
// shell/cwd exist on pty with their own semantics and stay per-step until a
// future defaults.pty. The merge rules mirror mergeRunDefaults exactly.
func mergePTYDefaults(def *spec.Run, p *spec.PTY) {
	p.Env = mergeStringMap(def.Env, p.Env)
	if p.ClearEnv == nil {
		p.ClearEnv = def.ClearEnv
	}
	if p.SandboxHome == nil {
		p.SandboxHome = def.SandboxHome
	}
	// pass_env is meaningless without clear_env, so a pty step that authored
	// `clear_env: false` does not inherit the default allowlist (#16).
	if p.PassEnv == nil && p.ClearEnvEnabled() {
		p.PassEnv = def.PassEnv
	}
}

// mergeServiceDefaults layers def beneath an authored service. Name and Command
// identify a service and are never defaulted (the validator rejects them on
// defaults.service). A whole Ready probe is copied in when the service declares
// none, so shared readiness (e.g. `ready.store`/`ready.timeout`) need not repeat.
func mergeServiceDefaults(def, svc *spec.Service) {
	if svc.Shell == nil {
		svc.Shell = def.Shell
	}
	if !svc.CwdSet && svc.Cwd == "" {
		svc.Cwd = def.Cwd
	}
	svc.Env = mergeStringMap(def.Env, svc.Env)
	if svc.ClearEnv == nil {
		svc.ClearEnv = def.ClearEnv
	}
	if svc.SandboxHome == nil {
		svc.SandboxHome = def.SandboxHome
	}
	// Mirrors mergeRunDefaults: no allowlist inheritance without clear_env (#16).
	if svc.PassEnv == nil && svc.ClearEnvEnabled() {
		svc.PassEnv = def.PassEnv
	}
	if svc.Ready == nil && def.Ready != nil {
		ready := *def.Ready
		svc.Ready = &ready
	}
}

// markAuthoredKeys records which runner and cwd keys the document writes, so
// the merge can tell an authored "" from a key left out: the decoded string is
// empty either way. It runs on the decoded spec before matrix and forall
// expansion, while scenario i is still the document's scenario i; the copies
// expansion makes carry the marks along.
func markAuthoredKeys(doc *yaml.Node, s *spec.Spec) {
	if d := s.Defaults; d != nil {
		markRun(doc.Get("defaults").Get("run"), d.Run)
		markService(doc.Get("defaults").Get("service"), d.Service)
	}
	// Suite lifecycle steps take no defaults, but a cmd runner's cwd is layered
	// beneath them at exec time, so an authored cwd: "" has to be marked there too.
	suite := doc.Get("suite")
	markSteps(suite.Get("setup"), s.Suite.Setup)
	markSteps(suite.Get("teardown"), s.Suite.Teardown)
	scenarios := doc.Get("scenarios")
	for i := range s.Scenarios {
		sc := &s.Scenarios[i]
		node := scenarios.Index(i)
		markSteps(node.Get("steps"), sc.Steps)
		markSteps(node.Get("teardown"), sc.Teardown)
		for j := range sc.Services {
			markService(node.Get("services").Index(j), &sc.Services[j])
		}
	}
}

func markSteps(list *yaml.Node, steps []spec.Step) {
	for j := range steps {
		markRun(list.Index(j).Get("run"), steps[j].Run)
	}
}

func markRun(n *yaml.Node, r *spec.Run) {
	if n == nil || r == nil {
		return
	}
	r.RunnerSet = hasKey(n, "runner")
	r.CwdSet = hasKey(n, "cwd")
}

func markService(n *yaml.Node, svc *spec.Service) {
	if n == nil || svc == nil {
		return
	}
	svc.CwdSet = hasKey(n, "cwd")
}

// hasKey reports whether mapping n writes key, whatever its value.
func hasKey(n *yaml.Node, key string) bool {
	return mappingKey(n, key) != nil
}
