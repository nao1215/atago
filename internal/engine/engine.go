// Package engine orchestrates spec execution: it plans scenarios, isolates each
// in its own temporary workdir, materializes fixtures, runs steps in order, and
// aggregates results.
package engine

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/nao1215/atago/internal/artifact"
	"github.com/nao1215/atago/internal/assert"
	"github.com/nao1215/atago/internal/runner"
	runnercmd "github.com/nao1215/atago/internal/runner/cmd"
	mockrunner "github.com/nao1215/atago/internal/runner/mock"
	servicerunner "github.com/nao1215/atago/internal/runner/service"
	"github.com/nao1215/atago/internal/scrub"
	"github.com/nao1215/atago/internal/security"
	"github.com/nao1215/atago/internal/spec"
	"github.com/nao1215/atago/internal/store"
)

// teardownInterruptTimeout bounds teardown execution after the run itself was
// canceled (Ctrl-C / SIGTERM): cleanup of external resources still runs, but a
// hung teardown cannot keep an interrupted process alive indefinitely.
const teardownInterruptTimeout = 30 * time.Second

// Engine executes specs.
type Engine struct {
	cmd      runner.Runner
	builtins map[string]string

	// OnScenario, if set, is called as soon as each scenario finishes. It lets a
	// caller stream live progress (e.g. dot-style output) while a run is still
	// in flight. It must not retain the value beyond the call.
	OnScenario func(ScenarioResult)

	// OnScenarioStart, if set, is called when a scenario starts running, with
	// its suite and name. With OnScenario it tells a caller what is in flight,
	// for the progress line a quiet run prints on a log. It may be called from
	// several workers at once.
	OnScenarioStart func(suite, name string)

	// UpdateSnapshots makes snapshot assertions write the snapshot file instead
	// of comparing against it.
	UpdateSnapshots bool
	// snapshotWrites records what this run has written to each snapshot path, so
	// two scenarios cannot claim one path with different content — which made an
	// update run report green and leave the next verify run red. One Engine
	// serves the whole run, so the record spans every spec file it executes,
	// which is the scope the conflict actually lives in: two specs beside each
	// other can name the same golden as easily as two scenarios can.
	snapshotWrites *assert.SnapshotWrites

	// Parallel is the maximum number of scenarios to run concurrently. Values
	// < 1 mean sequential execution.
	Parallel int

	// FailFast stops scheduling new scenarios once one of them turns the run red
	// (see FailsRun). In-flight scenarios are allowed to finish. With RetryFailed
	// it triggers only on a FINAL verdict, never on an attempt that still has
	// retries left.
	FailFast bool

	// AllowFlaky and AllowXPass carry the run-level policies into the engine, so
	// FailFast stops for exactly the outcomes that decide the exit code. Without
	// them the two would disagree: a flaky recovery or an XPASS fails the run,
	// and fail-fast would keep scheduling scenarios for a verdict already made.
	AllowFlaky bool
	AllowXPass bool

	// Repeat runs each selected scenario this many times (#29) to surface
	// flakiness. The per-iteration statuses are recorded and the fold is
	// classified (#138): all-clean passes, a partial failure is flaky (green,
	// with a flake rate), and an all-failed repeat is a deterministic failure.
	// Values < 2 disable it.
	Repeat int

	// RetryFailed re-runs a failed/errored scenario up to this many times in
	// a fresh workdir (#29); a recovering re-run yields StatusFlaky — counted
	// green for the exit code but reported loudly. Mutually exclusive with
	// Repeat (the CLI enforces it).
	RetryFailed int

	// Sem, if set, is a shared concurrency limiter acquired around every
	// scenario. It lets a caller run multiple suites concurrently while capping
	// the TOTAL number of in-flight scenarios across all of them (a global
	// worker pool). When nil, only this suite's own Parallel workers bound it.
	Sem chan struct{}

	// FilterNames, Tags, and SkipTags select which scenarios run.
	// FilterNames keeps a scenario whose name contains ANY listed substring
	// (OR semantics, mirroring Tags); Tags keeps only scenarios carrying at
	// least one listed tag; SkipTags drops scenarios carrying any listed tag.
	// Unselected scenarios are excluded entirely.
	FilterNames []string
	Tags        []string
	SkipTags    []string

	// Select, when non-nil, restricts execution to the exact scenario identities
	// it contains, keyed by ScenarioID(specPath, scenarioName). It composes with
	// (is intersected with) the filter/tag selection above and powers the
	// `--rerun-failed` red-green loop (#64). A nil map disables identity
	// selection; an empty (non-nil) map selects nothing.
	Select map[string]bool

	// Artifacts, when non-nil, is the directory into which failed text
	// assertions write durable sidecar files for review tooling (#48, the
	// --artifacts-dir flag). Nil disables artifact export.
	Artifacts *artifact.Dir

	// probeTimeout bounds a skip/only probe command so a hanging probe cannot
	// stall the (sequential) selection phase. Zero means unbounded.
	probeTimeout time.Duration
}

// defaultProbeTimeout bounds a skip/only probe command: quick checks like
// `command -v tool` need far less, but a generous ceiling still stops a
// pathological probe (`sleep 9999`) from hanging the selection phase.
const defaultProbeTimeout = 30 * time.Second

// New returns an Engine with the default command runner.
func New() *Engine {
	return &Engine{
		cmd:            runnercmd.New(),
		builtins:       builtinVars(),
		probeTimeout:   defaultProbeTimeout,
		snapshotWrites: assert.NewSnapshotWrites(),
	}
}

// SnapshotsUpdated reports how many distinct golden files this engine's run
// rewrote under --update-snapshots. It comes from the recorder the writes
// themselves go through, which is the only place that sees all of them: a walk
// over the reported results misses a teardown, a suite lifecycle block, and the
// repeat/retry iterations that are not the surviving one, and it counts a check
// per matrix row where one file was written.
func (e *Engine) SnapshotsUpdated() int { return e.snapshotWrites.Count() }

// builtinVars are variables seeded into every scenario's store. ${atago} is the
// absolute path of the running atago binary, which lets self-hosted E2E specs
// invoke atago from inside their isolated temp workdir.
func builtinVars() map[string]string {
	m := make(map[string]string)
	if exe, err := os.Executable(); err == nil {
		m[store.BuiltinAtago] = exe
	}
	return m
}

// Run executes every scenario in s and returns the aggregated suite result.
// Scenarios run with up to e.Parallel workers, but the returned result and the
// failure report stay in definition order for determinism.
func (e *Engine) Run(ctx context.Context, s *spec.Spec, specPath string) *SuiteResult {
	start := time.Now()
	res := &SuiteResult{Suite: s.Suite.Name, SpecPath: specPath, Status: StatusPassed, Deprecations: s.Deprecations}
	rc := newRunConfig(s, specPath)

	selected := e.selectScenarios(s, specPath)

	// Suite lifecycle (#7): run suite.setup once before any scenario, expose
	// its scratch dir/stores/services to every scenario, and guarantee
	// suite.teardown runs after the last one (before services stop, LIFO).
	suiteRT, rtErr := e.newSuiteRuntime(s, rc.specDir, rc.fixturesDir)
	if rtErr != nil {
		res.Status = StatusError
		res.Scenarios = e.errorSelected(s, selected, suiteSetupLabel+": "+rtErr.Error(), false)
		res.Duration = time.Since(start)
		return res
	}
	if suiteRT != nil {
		// After suite teardown (deferred below, so it runs first), stop what
		// is still running and report a SIGKILL the stop needed as a suite
		// teardown failure, which leaves the verdict alone.
		defer func() { res.Teardown = append(res.Teardown, suiteRT.stop()...) }()
		var setupOK bool
		res.Setup, setupOK = e.runSuiteSteps(ctx, s.Suite.Setup, suiteRT, rc, true, "suite setup")
		if !setupOK {
			// Every selected scenario is errored with the suite-setup phase
			// named; none of their steps run. Teardown still runs: a partially
			// executed setup may have created external state worth cleaning.
			res.Status = StatusError
			res.Scenarios = e.errorSelected(s, selected, suiteSetupFailure(res.Setup), true)
			res.Teardown = e.runSuiteTeardown(ctx, s, suiteRT, rc)
			res.Duration = time.Since(start)
			return res
		}
		rc.suiteVars = suiteRT.vars
		rc.suiteEnv = suiteRT.env
		rc.suiteServices = suiteRT.services
		rc.suiteMocks = suiteRT.mocks
		defer func() {
			// Deferred after suiteRT.stop ⇒ runs before it, so teardown can
			// still reach the suite services.
			res.Teardown = e.runSuiteTeardown(ctx, s, suiteRT, rc)
		}()
	}

	results, done := e.runSelected(ctx, s, selected, rc)

	// Build the report from the selected scenarios in definition order. Selected
	// scenarios that never ran (stopped by fail-fast) are recorded as skipped.
	// A scenario that was selected but never ran was stopped either by fail-fast or
	// by an interrupt; name the cause so the report is unambiguous.
	unrunReason := "skipped after fail-fast"
	if ctx.Err() != nil {
		unrunReason = "skipped after interrupt"
	}
	res.Scenarios = make([]ScenarioResult, 0, len(selected))
	for _, i := range selected {
		if !done[i] {
			results[i] = ScenarioResult{Name: s.Scenarios[i].Name, Suite: s.Suite.Name, Status: StatusSkipped, SkipReason: unrunReason, NotRun: true}
		}
		res.Scenarios = append(res.Scenarios, results[i])
		res.Status = worseStatus(res.Status, results[i].Status)
		if results[i].SecurityViolation {
			res.SecurityViolation = true
		}
	}
	res.Duration = time.Since(start)
	return res
}

// newRunConfig derives the per-suite execution config from the spec.
func newRunConfig(s *spec.Spec, specPath string) runConfig {
	rc := runConfig{
		specDir:      filepath.Dir(specPath),
		fixturesDir:  absPath(s.FixturesDir),
		specPath:     specPath,
		masker:       security.NewMaskerForSpec(s),
		scrubber:     newScrubber(s),
		runners:      s.Runners,
		allow:        allowedHosts(s),
		suiteTimeout: s.Suite.Timeout,
	}
	if s.Defaults != nil && s.Defaults.Run != nil {
		rc.defaultsRunTimeout = s.Defaults.Run.Timeout
	}
	return rc
}

// errorSelected marks every selected scenario as errored with the suite-setup
// failure named, none of their steps having run. emit additionally streams each
// result through OnScenario: a suite whose runtime never came up has no live
// progress to reconcile, so that path stays silent.
func (e *Engine) errorSelected(s *spec.Spec, selected []int, errMsg string, emit bool) []ScenarioResult {
	out := make([]ScenarioResult, 0, len(selected))
	for _, i := range selected {
		sr := ScenarioResult{Name: s.Scenarios[i].Name, Suite: s.Suite.Name, Status: StatusError,
			Steps: []StepResult{{Kind: spec.StepNone, Setup: true, ErrMsg: errMsg}}}
		if emit && e.OnScenario != nil {
			e.OnScenario(sr)
		}
		out = append(out, sr)
	}
	return out
}

// runSelected executes the selected scenarios on the worker pool and reports
// which finished. results and done are indexed by scenario position in the
// spec, so unrun entries are zero values with done[i] false.
func (e *Engine) runSelected(ctx context.Context, s *spec.Spec, selected []int, rc runConfig) (results []ScenarioResult, done []bool) {
	workers := e.Parallel
	if workers < 1 {
		workers = 1
	}

	pool := &scenarioPool{
		e:       e,
		s:       s,
		rc:      rc,
		results: make([]ScenarioResult, len(s.Scenarios)),
		done:    make([]bool, len(s.Scenarios)),
	}
	jobs := make(chan int)
	go pool.produce(ctx, selected, jobs)

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			pool.work(ctx, jobs)
		}()
	}
	wg.Wait()
	return pool.results, pool.done
}

// scenarioPool is the shared state of one suite's scenario workers: the
// results/done slices they fill in, and the fail-fast flag that stops
// scheduling.
type scenarioPool struct {
	e       *Engine
	s       *spec.Spec
	rc      runConfig
	results []ScenarioResult
	done    []bool

	mu       sync.Mutex // guards OnScenario, failStop, results/done writes from the emit path
	failStop bool
}

// stopped reports whether fail-fast has tripped.
func (p *scenarioPool) stopped() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.failStop
}

// produce feeds selected scenario indices until fail-fast stops scheduling or
// the run is canceled (Ctrl-C / SIGTERM). On cancellation it stops scheduling
// new scenarios; in-flight scenarios stop at their next step via ctx.Err().
func (p *scenarioPool) produce(ctx context.Context, selected []int, jobs chan<- int) {
	defer close(jobs)
	for _, i := range selected {
		if ctx.Err() != nil {
			return
		}
		if p.stopped() {
			return
		}
		select {
		case jobs <- i:
		case <-ctx.Done():
			return
		}
	}
}

// work runs scenarios from jobs until the channel closes.
func (p *scenarioPool) work(ctx context.Context, jobs <-chan int) {
	e := p.e
	for idx := range jobs {
		// A job may have been queued just before another worker tripped
		// fail-fast; re-check so it is left as skipped rather than run.
		if p.stopped() {
			continue
		}
		if e.Sem != nil {
			// The global semaphore is shared across every suite in the run.
			// On Ctrl-C, slots free up only as in-flight scenarios unwind, so
			// waiting for one here would both stall shutdown and then run a
			// scenario the user already canceled. Bail instead; the scenario
			// is reported as "skipped after interrupt".
			select {
			case e.Sem <- struct{}{}:
			case <-ctx.Done():
				continue
			}
		}
		if e.OnScenarioStart != nil {
			e.OnScenarioStart(p.s.Suite.Name, p.s.Scenarios[idx].Name)
		}
		sc := e.runScenarioWithPolicy(ctx, idx, &p.s.Scenarios[idx], p.rc)
		sc.Suite = p.s.Suite.Name
		if e.Sem != nil {
			<-e.Sem
		}
		p.emit(idx, sc)
	}
}

// emit records one finished scenario and trips fail-fast when its outcome
// fails the run.
func (p *scenarioPool) emit(idx int, sc ScenarioResult) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.results[idx] = sc
	p.done[idx] = true
	if p.e.OnScenario != nil {
		p.e.OnScenario(sc)
	}
	if p.e.FailFast && FailsRun(sc.Status, p.e.AllowFlaky, p.e.AllowXPass) {
		p.failStop = true
	}
}

// CountSelected reports how many of the spec's scenarios the run's selection
// keeps: the total a progress line counts against.
func (e *Engine) CountSelected(s *spec.Spec, specPath string) int {
	return len(e.selectScenarios(s, specPath))
}

// selectScenarios returns the indices of scenarios that pass the filter/tag
// selection, in definition order.
func (e *Engine) selectScenarios(s *spec.Spec, specPath string) []int {
	var out []int
	for i := range s.Scenarios {
		if e.matches(&s.Scenarios[i], specPath) {
			out = append(out, i)
		}
	}
	return out
}

func (e *Engine) matches(sc *spec.Scenario, specPath string) bool {
	if len(e.FilterNames) > 0 && !nameMatchesAny(sc.Name, e.FilterNames) {
		return false
	}
	if len(e.Tags) > 0 && !hasAnyTag(sc, e.Tags) {
		return false
	}
	if len(e.SkipTags) > 0 && hasAnyTag(sc, e.SkipTags) {
		return false
	}
	if e.Select != nil && !e.Select[ScenarioID(specPath, sc.Name)] {
		return false
	}
	return true
}

// ScenarioID is the stable identity of a scenario for cross-run selection: its
// spec path joined with its (already matrix-expanded) name. It is the key used
// by the --rerun-failed state file and Engine.Select (#64).
func ScenarioID(specPath, scenarioName string) string {
	return specPath + "\x00" + scenarioName
}

// nameMatchesAny reports whether name contains any of the substrings (OR),
// giving --filter the same multi-value semantics as --tag.
func nameMatchesAny(name string, subs []string) bool {
	for _, sub := range subs {
		if strings.Contains(name, sub) {
			return true
		}
	}
	return false
}

func hasAnyTag(sc *spec.Scenario, tags []string) bool {
	for _, want := range tags {
		for _, have := range sc.Tags {
			if have == want {
				return true
			}
		}
	}
	return false
}

// runConfig carries the per-spec execution context shared by every scenario in a
// suite: where the spec lives, the secret masker, the named runners, and the
// network allowlist enforced for HTTP steps.
type runConfig struct {
	specDir string
	// fixturesDir is the committed fixture tree a directory manifest points at
	// (#394), exposed to every scenario as ${fixtures}.
	fixturesDir string
	specPath    string
	masker      *security.Masker
	// scrubber applies the spec's declarative snapshot scrub rules (#137). Nil
	// when the spec declares no `scrub:`; its Apply method is nil-safe, so it is
	// always safe to pass scrubber.Apply as the assert Env's Scrub hook.
	scrubber *scrub.Scrubber
	runners  map[string]spec.Runner
	allow    []string
	// suiteVars is the suite store snapshot (#7): ${suitedir} plus values
	// captured by suite.setup (store steps, service ready.store). Seeded into
	// every scenario's store before its own vars.
	suiteVars map[string]string
	// suiteEnv is the raw suite.env, layered beneath each scenario's env.
	suiteEnv map[string]string
	// suiteTimeout / defaultsRunTimeout feed the step-timeout precedence
	// resolver (#17): step > runner > defaults.run > suite > built-in 60s.
	// They stay separate strings (instead of being merged into each step at
	// load time) so the resolver knows which level supplied the winning value
	// and can name it in the timeout-kill hint.
	suiteTimeout       string
	defaultsRunTimeout string
	// suiteServices are the suite-wide background processes started by
	// suite.setup service steps (#7), threaded here so a scenario's `signal:`
	// step (#23) can target them by name alongside its own services.
	suiteServices []*servicerunner.Proc
	// suiteMocks are the suite-wide stub HTTP servers (#24), threaded here so
	// scenario `mock:` asserts can read their recorded requests.
	suiteMocks []*mockrunner.Server
	// snapshotWriter identifies who a snapshot claim belongs to. runScenario
	// sets it on its own copy to the scenario's identity, so a path claimed
	// twice under that name is one scenario's own repeat/retry attempt rather
	// than two scenarios sharing a golden. The suite lifecycle leaves it at the
	// suite-block label it sets for itself.
	snapshotWriter string
	// keepSnapshots freezes this scenario's snapshot goldens against
	// --update-snapshots. runScenario sets it on its own copy for an
	// expect_fail scenario, so it reaches every assert Env the scenario builds
	// — the step loop, the retry `until` contexts, and http steps — while the
	// suite lifecycle, which has no expect_fail, keeps updating.
	keepSnapshots bool
	// discardArtifacts drops this run's failure artifacts. The forall shrink
	// loop sets it for its candidate runs.
	discardArtifacts bool
}

// assertEnv builds the assertion context every checking site shares: the step
// loop, the run/http retry `until` polls, and the suite lifecycle. It is the
// one place the run-scoped fields are wired, because hand-built Envs are how
// they go missing — the snapshot-freeze flag and the clash writer were each
// added to some of the four sites and had to be chased into the rest. A site
// with extra context (mock records) sets it on the returned value.
func (e *Engine) assertEnv(rc runConfig, workdir, specDir string) assert.Env {
	return assert.Env{
		Workdir:         workdir,
		SpecDir:         specDir,
		UpdateSnapshots: e.UpdateSnapshots,
		SnapshotWrites:  e.snapshotWrites,
		Writer:          rc.snapshotWriter,
		KeepSnapshots:   rc.keepSnapshots,
		Secrets:         rc.masker.MaskBytes,
		Scrub:           rc.scrubber.Apply,
		// Named explicitly, not omitted: the mock records are the one field a
		// caller supplies afterwards, because only the scenario step path has them.
		// Spelling the nil out keeps this constructor exhaustive, which is what
		// stops the next run-scoped field from reaching three of the four sites.
		MockRecords: nil,
	}
}

// absPath makes a path absolute for use as a spec variable, falling back to the
// original when the working directory cannot be read.
//
// ${specdir} and ${fixtures} MUST be absolute: a scenario runs in an isolated
// temp workdir, so a relative path — which is what the CLI usually receives —
// would resolve against the wrong directory and silently read nothing. This is
// the same reason ${workdir} is absolute.
func absPath(p string) string {
	if p == "" {
		return p
	}
	abs, err := filepath.Abs(p)
	if err != nil {
		return p
	}
	return abs
}

// worseStatus returns the more severe of two statuses (error > failed > passed,
// skipped is neutral at suite level). xfail is neutral for the same reason
// flaky is — it is a fact about a scenario, and the run-level verdict is
// decided by the counts, not by the worst scenario (#395).
func worseStatus(a, b Status) Status {
	rank := map[Status]int{
		StatusPassed: 0, StatusSkipped: 0, StatusFlaky: 0, StatusXFail: 0, StatusXPass: 0,
		StatusFailed: 1, StatusError: 2,
	}
	if rank[b] > rank[a] {
		return b
	}
	return a
}
