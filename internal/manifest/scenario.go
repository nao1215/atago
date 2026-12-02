package manifest

import (
	"fmt"
	"strings"

	"github.com/nao1215/atago/internal/assertdesc"
	"github.com/nao1215/atago/internal/spec"
)

// buildScenario summarizes one (already matrix-expanded) scenario. Variable
// references, generated artifacts, and security notes are collected across the
// scenario's services and steps so tooling can see them without replaying the run.
func buildScenario(sc *spec.Scenario, src SourceLocator, runners map[string]spec.Runner) Scenario {
	// The row a matrix instance is expanded from is statically known, and `atago
	// doc` already substitutes it. Without the same substitution here a consumer
	// has to re-implement variable expansion (including the $${...} escape) to
	// learn what a row does, the two rows of one matrix carry identical step
	// text, and a security note names a command line nobody runs. `vars` below
	// still carries the binding, so the substitution stays visible.
	authored := sc
	sc = spec.ExpandScenarioRow(sc)
	out := Scenario{
		Name: sc.Name,
		Tags: append([]string(nil), sc.Tags...),
		Vars: copyMap(sc.Vars),
		Only: condition(sc.Only),
		Skip: condition(sc.Skip),
	}
	if sc.ExpectFail != nil {
		out.ExpectFail = &ExpectFail{Reason: sc.ExpectFail.Reason, Issue: sc.ExpectFail.Issue}
	}
	if src != nil {
		out.Source = sourceFrom(src.ScenarioPos(sc.SourceIndex))
	}

	// Variable references are collected from the AUTHORED scenario, before the
	// row is substituted: "which variables does this scenario use" is a question
	// about the spec, and a row binding that has just been resolved would
	// otherwise disappear from the list that reports it.
	vars := map[string]bool{}
	for i := range authored.MockServers {
		spec.CollectVars(vars, authored.MockServers[i].Upstream)
	}
	for i := range authored.Services {
		spec.CollectServiceVars(vars, &authored.Services[i])
	}
	for i := range authored.Steps {
		spec.CollectStepVars(vars, &authored.Steps[i], runners)
	}
	for i := range authored.Teardown {
		spec.CollectStepVars(vars, &authored.Teardown[i], runners)
	}

	for i := range sc.Services {
		svc := &sc.Services[i]
		out.Services = append(out.Services, buildService(svc))
		spec.CollectServiceVars(vars, svc)
	}
	for i := range sc.MockServers {
		out.MockServers = append(out.MockServers, MockServer{Name: sc.MockServers[i].Name, Routes: len(sc.MockServers[i].Routes), Upstream: sc.MockServers[i].Upstream, AllowRemote: sc.MockServers[i].AllowRemote})
	}

	for i := range sc.Steps {
		step := &sc.Steps[i]
		st := buildStep(i, step, vars, runners)
		if src != nil {
			st.Source = sourceFrom(src.StepPos(sc.SourceIndex, i))
		}
		out.Steps = append(out.Steps, st)
	}

	// Teardown steps share the step shape; their variable references count
	// toward the scenario's referenced-variable set like any other step's.
	for i := range sc.Teardown {
		out.Teardown = append(out.Teardown, buildStep(i, &sc.Teardown[i], vars, runners))
	}

	out.Variables = spec.SortedKeys(vars)
	// Generated artifacts and security notes come from the shared spec model, so
	// the manifest and the human-facing explain/doc summaries never drift (#56).
	out.Generates = spec.GeneratedArtifacts(sc)
	out.Security = spec.SecurityNotes(sc, runners)
	return out
}

func buildService(svc *spec.Service) Service {
	out := Service{Name: svc.Name, Command: svc.Command, Shell: svc.ShellEnabled(), ClearEnv: svc.ClearEnvEnabled(), PassEnv: svc.PassEnv}
	if svc.Ready != nil {
		switch {
		case svc.Ready.File != "":
			out.Ready = "file"
		case svc.Ready.Port != "":
			out.Ready = "port"
		case svc.Ready.Log != "":
			out.Ready = "log"
		case svc.Ready.Delay != "":
			out.Ready = "delay"
		}
		out.Store = svc.Ready.Store
	}
	return out
}

// buildStep reduces one step to its declarative fields and folds its variable
// references into the scenario-level var set. Generated artifacts and security
// notes are derived separately from the shared spec model (#56).
func buildStep(index int, step *spec.Step, vars map[string]bool, runners map[string]spec.Runner) Step {
	st := Step{Index: index, Kind: string(step.Kind())}
	spec.CollectStepVars(vars, step, runners)
	switch step.Kind() {
	case spec.StepFixture:
		st.File = step.Fixture.Path
		st.Action = "write fixture " + step.Fixture.Path

	case spec.StepService:
		svc := step.Service
		st.Command = svc.Command
		st.Shell = svc.ShellEnabled()
		st.ClearEnv = svc.ClearEnvEnabled()
		st.PassEnv = svc.PassEnv
		st.Target = svc.Name
		st.Action = "start suite service " + svc.Name

	case spec.StepRun:
		r := step.Run
		st.Command = r.Command
		st.Shell = r.ShellEnabled()
		st.ClearEnv = r.ClearEnvEnabled()
		st.PassEnv = r.PassEnv
		st.Runner = r.Runner
		st.Cwd = r.Cwd
		st.Timeout = r.Timeout
		st.StdoutTo = r.StdoutTo
		st.StderrTo = r.StderrTo
		st.Action = "run " + r.Command
		// The structured runner field already carries the name; the action line
		// is prose, and read as a local command without this.
		if host := spec.RunHost(r, runners); host != "" {
			st.Action = "run via " + host + ": " + r.Command
		}
		if r.Retry != nil {
			st.Retry = buildRetry(r.Retry)
		}
		if r.Deterministic != nil {
			st.Deterministic = &Deterministic{
				Runs:    r.Deterministic.DeterministicRuns(),
				Compare: r.Deterministic.Comparables(),
			}
		}

	case spec.StepHTTP:
		h := step.HTTP
		st.Method = h.Method
		st.Path = h.Path
		st.Runner = h.Runner
		st.BodyTo = h.BodyTo
		// The structured runner field carries the name; the action line is
		// prose, and read as runner-less while every other kind named one.
		st.Action = fmt.Sprintf("HTTP %s %s%s", h.Method, h.Path, spec.ViaRunner(h.Runner))
		if h.Retry != nil {
			st.Retry = buildRetry(h.Retry)
		}

	case spec.StepQuery:
		q := step.Query
		st.SQL = q.SQL
		st.Runner = q.Runner
		st.Action = "SQL query via " + q.Runner

	case spec.StepGRPC:
		g := step.GRPC
		st.Method = g.Method
		st.Runner = g.Runner
		st.Action = "gRPC " + g.Method + " via " + g.Runner

	case spec.StepCDP:
		c := step.CDP
		st.Runner = c.Runner
		st.Action = spec.CDPActionSummary(c)

	case spec.StepMockServer:
		ms := step.MockServer
		st.Target = ms.Name
		st.Action = fmt.Sprintf("start suite mock server %s (%d routes)", ms.Name, len(ms.Routes))
		if ms.Upstream != "" {
			st.Action = fmt.Sprintf("start suite observing proxy %s -> %s (allow_remote=%t)", ms.Name, ms.Upstream, ms.AllowRemote)
		}

	case spec.StepSignal:
		sg := step.Signal
		st.Target = sg.Service
		st.Action = "signal SIG" + spec.NormalizeSignalName(sg.Signal) + " to service " + sg.Service
		if sg.Wait != nil {
			timeout := sg.Wait.Timeout
			if timeout == "" {
				timeout = "5s"
			}
			st.Action += ", wait up to " + timeout + " for exit"
		}

	case spec.StepPTY:
		pt := step.PTY
		st.Command = pt.Command
		st.Shell = pt.ShellEnabled()
		st.ClearEnv = pt.ClearEnvEnabled()
		st.PassEnv = pt.PassEnv
		st.Action = "interactive (pty) " + pt.Command

	case spec.StepAssert:
		st.Target = assertTarget(step.Assert)
		st.Action = "assert " + st.Target
		// The target alone cannot say what the step checks: two different
		// assertions on one target reduce to the same word, and so do a strong
		// assertion and the weakened version of it — a suite whose assertions
		// were gutted produced a byte-identical manifest. The phrases come from
		// the describer explain prints, so the two documents cannot disagree.
		st.Asserts = assertdesc.Describe(step.Assert)

	case spec.StepStore:
		if step.Store != nil {
			st.Target = step.Store.Name
			st.Action = "store " + step.Store.Name
		}
	}
	return st
}

// buildRetry reduces a step's retry policy, including the until condition that
// ends the loop — the manifest carried times and interval and dropped the
// condition entirely. run and http share the retry shape, so they share this.
func buildRetry(r *spec.Retry) *Retry {
	if r == nil {
		return nil
	}
	out := &Retry{Times: r.Times, Interval: r.Interval}
	if r.Until != nil {
		out.Until = assertTarget(r.Until)
		// The condition that ends the loop carries the same detail an assert
		// step does, or the two spellings of one question drift apart.
		out.UntilAsserts = assertdesc.Describe(r.Until)
	}
	return out
}

// assertTarget returns the assertion target name (stdout, file, status …). When
// an assert sets several targets (exit_code + stdout + …), it joins them with
// "+" so the manifest names every target the step checks.
func assertTarget(a *spec.Assert) string {
	targets := a.SetTargets()
	if len(targets) == 0 {
		return "invalid"
	}
	names := make([]string, len(targets))
	for i, t := range targets {
		names[i] = string(t)
	}
	return strings.Join(names, "+")
}

func condition(c *spec.Condition) *Condition {
	if c == nil || (c.OS == "" && c.Env == "" && c.Command == "") {
		return nil
	}
	return &Condition{OS: c.OS, Env: c.Env, Command: c.Command}
}

func copyMap(m map[string]string) map[string]string {
	if len(m) == 0 {
		return nil
	}
	out := make(map[string]string, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}
