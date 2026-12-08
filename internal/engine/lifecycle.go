package engine

import (
	"context"
	"fmt"
	"time"

	"github.com/nao1215/atago/internal/assert"
	"github.com/nao1215/atago/internal/fixture"
	mockrunner "github.com/nao1215/atago/internal/runner/mock"
	"github.com/nao1215/atago/internal/runner/procgroup"
	servicerunner "github.com/nao1215/atago/internal/runner/service"
	"github.com/nao1215/atago/internal/spec"
	"github.com/nao1215/atago/internal/store"
)

// initStore seeds the scenario's variable store and resolves its effective env.
// Order matters: built-ins first, then suite-level values (#7), ${workdir}, and
// finally the matrix row so the most specific values win. suite.env layers
// beneath the scenario's own env (the scenario wins per key).
func (x *scenarioRun) initStore() {
	st := store.New()
	for k, v := range x.e.builtins {
		st.Set(k, v)
	}
	// ${scenario} is seeded first so that every binding a spec makes itself
	// (a suite capture, a matrix or forall row, a store) wins over it.
	st.Set(store.Scenario, x.sc.Name)
	// Suite-level values (#7) come before the scenario's own: ${suitedir} and
	// suite.setup captures are shared context every scenario may reference.
	for k, v := range x.rc.suiteVars {
		st.Set(k, v)
	}
	// ${workdir} is the absolute path of this scenario's isolated temp dir, so
	// specs can build absolute env paths (e.g. HOME=${workdir}/home,
	// GOBIN=${workdir}/gobin) that child toolchains require.
	st.Set(store.BuiltinWorkdir, x.workdir)
	// ${specdir} is where the spec file lives, and ${fixtures} the committed
	// fixture tree a directory manifest points at (#394). Both are inputs: a
	// scenario reads from them and writes into ${workdir}, which is the only
	// directory it owns. They are seeded after the suite values and before the
	// matrix row, so a matrix cell could shadow neither by accident.
	st.Set(store.BuiltinSpecdir, absPath(x.specDir))
	if x.rc.fixturesDir != "" {
		st.Set(store.BuiltinFixtures, x.rc.fixturesDir)
	}
	// Seed matrix row variables so ${name} references in commands, env, and
	// assertions resolve to this instance's values.
	for k, v := range x.sc.Vars {
		st.Set(k, v)
	}
	x.st = st
	x.scEnv = mergedEnv(x.rc.suiteEnv, x.sc.Env)
}

// checkEnvRefs refuses a suite.env value that references a ${name} nothing
// defines, before any child process can receive the literal text as its value
// (#399). It runs per scenario because that is the first moment every setup
// capture is guaranteed to exist.
func (x *scenarioRun) checkEnvRefs() bool {
	msg := envRefGuard(x.st, "suite.env", x.rc.suiteEnv)
	if msg == "" {
		return true
	}
	x.out.Status = StatusError
	x.out.Steps = append(x.out.Steps, StepResult{Kind: spec.StepNone, Setup: true, ErrMsg: x.masker.Mask(msg)})
	x.out.Duration = time.Since(x.start)
	return false
}

// startMocks starts the scenario's mock servers (#24) before the leading
// fixtures and services, so fixture contents and service commands/env can
// reference ${<mock>.url}, and so can the routes' own payloads. Each binds an ephemeral loopback port and seeds
// ${<name>.url} / ${<name>.port} into the store; they stop LIFO with the
// scenario. It reports false (after recording the error) if any fails to start.
func (x *scenarioRun) startMocks(ctx context.Context) bool {
	for i := range x.sc.MockServers {
		ms, err := mockrunner.StartWithPolicy(ctx, &x.sc.MockServers[i], x.specDir, x.rc.allow)
		if err != nil {
			x.out.Status = StatusError
			x.out.Steps = append(x.out.Steps, StepResult{Kind: spec.StepNone, Setup: true, ErrMsg: x.masker.Mask(err.Error())})
			x.out.Duration = time.Since(x.start)
			return false
		}
		ms.SetWorkdir(x.workdir)
		x.mocks = append(x.mocks, ms)
		x.st.Set(ms.Name()+".url", ms.URL())
		x.st.Set(ms.Name()+".port", ms.Port())
	}
	// Expand only once every server is listening, so a route can name any of
	// the scenario's mocks, itself included.
	for _, ms := range x.mocks {
		ms.ExpandRoutes(x.st.Expand)
	}
	return true
}

// stopMocks stops the scenario's mock servers LIFO.
func (x *scenarioRun) stopMocks() {
	for i := len(x.mocks) - 1; i >= 0; i-- {
		x.mocks[i].Stop()
	}
}

// applyLeadingFixtures writes the uninterrupted prefix of fixture steps BEFORE
// services start, so a background server can consume authored input (its config
// file, seed data) the way a real daemon does. Fixtures after the first
// non-fixture step keep their in-order, after-services timing, so a scenario can
// still simulate files appearing while the service runs. The prefix also ends
// at the first fixture that references a value a service's ready.store
// captures: that value does not exist before the services are ready, so the
// fixture and those after it are written in order once they are. It returns
// the number of leading fixtures applied and false if one failed (already
// recorded).
func (x *scenarioRun) applyLeadingFixtures() (int, bool) {
	n := 0
	for n < len(x.sc.Steps) && x.sc.Steps[n].Kind() == spec.StepFixture {
		fx := x.sc.Steps[n].Fixture
		if x.needsServiceStore(fx) {
			break
		}
		sr := StepResult{Index: n, Kind: spec.StepFixture}
		if err := fixture.Write(expandFixture(x.st, fx), x.workdir, x.specDir); err != nil {
			sr.ErrMsg = err.Error()
			x.out.Steps = append(x.out.Steps, sr)
			x.out.Status = StatusError
			x.out.Duration = time.Since(x.start)
			return n, false
		}
		x.out.Steps = append(x.out.Steps, sr)
		n++
	}
	return n, true
}

// needsServiceStore reports whether fx references a name that one of the
// scenario's services stores from its ready output. A name suite setup already
// bound counts too: the service's capture replaces it for the later steps, so
// the fixture waits for the same value they see.
func (x *scenarioRun) needsServiceStore(fx *spec.Fixture) bool {
	stored := map[string]bool{}
	for _, svc := range x.sc.Services {
		if svc.Ready != nil && svc.Ready.Store != "" {
			stored[svc.Ready.Store] = true
		}
	}
	if len(stored) == 0 {
		return false
	}
	// An empty store resolves nothing, so Unresolved lists every live reference.
	refs := store.New()
	found := false
	spec.WalkFixtureStrings(fx, func(s string) string {
		for _, name := range refs.Unresolved(s) {
			if stored[name] {
				found = true
			}
		}
		return s
	})
	return found
}

// startServices starts the scenario's background services after the store is
// seeded (so their commands can reference ${workdir} and matrix vars) and after
// the leading fixtures, but before any other step runs. They are stopped LIFO
// when the scenario ends, however it ends. It reports false if one fails to
// become ready, preserving the failed service's log as a durable artifact (#51).
func (x *scenarioRun) startServices(ctx context.Context) bool {
	for i := range x.sc.Services {
		svc := expandService(x.st, x.scEnv, &x.sc.Services[i])
		x.masker.AddFromEnv(svc.Env)
		proc, captured, err := servicerunner.Start(ctx, svc, x.workdir)
		if err != nil {
			x.out.Status = StatusError
			// Preserve the failed service's log (and any peers already started) as a
			// durable artifact before tearing down, so a readiness failure stays
			// inspectable (#51). proc is the stopped-but-readable failed service.
			if proc != nil {
				x.services = append(x.services, proc)
			}
			x.e.writeServiceLogs(&x.out, x.masker, x.services, x.artifactScope())
			// The readiness error can embed the service's raw output, so mask secrets
			// before it reaches a report (issue #12).
			x.out.Steps = append(x.out.Steps, StepResult{Kind: spec.StepNone, Setup: true, ErrMsg: x.masker.Mask(err.Error())})
			x.out.Duration = time.Since(x.start)
			return false
		}
		x.services = append(x.services, proc)
		if x.sc.Services[i].Ready != nil && x.sc.Services[i].Ready.Store != "" {
			x.st.Set(x.sc.Services[i].Ready.Store, captured)
		}
	}
	return true
}

// stopServices stops the scenario's background services LIFO.
func (x *scenarioRun) stopServices() {
	for i := len(x.services) - 1; i >= 0; i-- {
		x.services[i].Stop()
	}
}

// stopProcesses stops what the scenario started and is still running once its
// steps and teardown are done, and records on out.Teardown what the stop had
// to kill (see stopAndReport).
func (x *scenarioRun) stopProcesses() {
	x.out.Teardown = append(x.out.Teardown, stopAndReport(x.services, x.groups)...)
}

// stopAndReport stops the services LIFO, then the process groups run steps
// and pty sessions left behind. A group that ignored SIGTERM for the whole
// grace and had to be killed is reported as a teardown failure, which does
// not change the verdict: the cleanup is not what the scenario tested, but a
// SIGKILL is worth knowing about, since a process that needs one never ran
// its own shutdown. The suite's cleanup reports the same way.
func stopAndReport(services []*servicerunner.Proc, groups *procgroup.Registry) []StepResult {
	var out []StepResult
	for i := len(services) - 1; i >= 0; i-- {
		p := services[i]
		if res := p.Stop(); res.Killed {
			out = append(out, StepResult{Kind: spec.StepService, Index: i, Checks: []*assert.CheckResult{{
				Target:   string(spec.StepService),
				Desc:     fmt.Sprintf("service %q stops on SIGTERM", p.Name()),
				Expected: fmt.Sprintf("its process group to exit within %s of SIGTERM", procgroup.StopGrace),
				Actual:   "a process of the group was still running, so atago sent SIGKILL",
				Hint:     fmt.Sprintf("a process of its group was still running %s after SIGTERM, so atago sent SIGKILL. The service, or a process it started, ignores or outlasts SIGTERM, and a process that needs SIGKILL never runs its own shutdown", procgroup.StopGrace),
			}}})
		}
	}
	for _, o := range groups.StopAll() {
		if !o.Killed {
			continue
		}
		out = append(out, StepResult{Kind: spec.StepRun, Checks: []*assert.CheckResult{{
			Target:   string(spec.StepRun),
			Desc:     "processes a step left running stop on SIGTERM",
			Expected: fmt.Sprintf("the process group to exit within %s of SIGTERM", procgroup.StopGrace),
			Actual:   fmt.Sprintf("a process of group %d was still running, so atago sent SIGKILL", o.PGID),
			Hint:     fmt.Sprintf("a process of group %d was still running %s after SIGTERM, so atago sent SIGKILL. A run or pty step started it in the background, and it ignores or outlasts SIGTERM; stop it in the step that started it", o.PGID, procgroup.StopGrace),
		}}})
	}
	return out
}

// closeConns closes the lazily-opened per-scenario connections (db, ssh, grpc,
// browser), each opened on first use and closed once at scenario end.
func (x *scenarioRun) closeConns() {
	for _, c := range x.dbConns {
		_ = c.Close()
	}
	for _, c := range x.sshConns {
		_ = c.Close()
	}
	for _, c := range x.grpcConns {
		_ = c.Close()
	}
	for _, c := range x.browserConns {
		_ = c.Close()
	}
}

// mockRecords resolves a mock server's recorded requests for the `mock:`
// assertion target (#24): the scenario's own mocks first, then suite-wide ones,
// mirroring the store's scenario-over-suite precedence.
func (x *scenarioRun) mockRecords(name string) ([]mockrunner.Record, bool) {
	for _, m := range x.mocks {
		if m.Name() == name {
			return m.Records(), true
		}
	}
	for _, m := range x.rc.suiteMocks {
		if m.Name() == name {
			return m.Records(), true
		}
	}
	return nil, false
}

// resolveProxies binds upstream references captured by service readiness.
func (x *scenarioRun) resolveProxies() bool {
	for _, ms := range x.mocks {
		if err := ms.ResolveUpstream(x.st.Expand); err != nil {
			x.out.Status = StatusError
			x.out.Steps = append(x.out.Steps, StepResult{Kind: spec.StepNone, Setup: true, ErrMsg: x.masker.Mask(err.Error())})
			x.out.Duration = time.Since(x.start)
			return false
		}
	}
	return true
}
