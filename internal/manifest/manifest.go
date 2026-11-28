// Package manifest builds a stable, machine-readable summary of what one or more
// specs declare, without executing them (#49). Unlike the presentation-oriented
// `explain` and `doc` outputs, a manifest is a deterministic JSON document with a
// schema_version, intended for review tooling, indexing, editor integration, and
// automation. It describes the authored spec — suites, scenarios, tags, runners,
// services, matrix bindings, variable references, generated artifacts, and
// security-relevant operations — and never embeds scripting or workflow
// semantics.
package manifest

import (
	"path/filepath"
	"sort"

	"github.com/nao1215/atago/internal/security"
	"github.com/nao1215/atago/internal/spec"
)

// SchemaVersion is the stable top-level version of the manifest document. It is
// bumped only on a breaking change to the document shape.
const SchemaVersion = "1"

// Input pairs a loaded spec with the path it was read from. Source, when
// non-nil, supplies authored line/column positions so the manifest can carry
// source locations for editor/review-tool integration (#80).
type Input struct {
	Spec   *spec.Spec
	Path   string
	Source SourceLocator
}

// SourceLocator resolves authored source positions for a spec's declarations. It
// is satisfied by loader.Source; the manifest package stays decoupled from the
// loader by depending only on this small interface. Every method returns a
// 1-based (line, column); a zero line means the position is unknown and the
// field is omitted from the manifest.
type SourceLocator interface {
	SuitePos() (line, column int)
	RunnerPos(name string) (line, column int)
	ScenarioPos(authoredIndex int) (line, column int)
	StepPos(authoredScenarioIndex, stepIndex int) (line, column int)
}

// Source is a resolved authored source location, emitted only when known.
type Source struct {
	Line   int `json:"line"`
	Column int `json:"column,omitempty"`
}

// sourceFrom builds a *Source from a (line, column) pair, returning nil when the
// position is unknown so callers can leave the field unset.
func sourceFrom(line, column int) *Source {
	if line <= 0 {
		return nil
	}
	return &Source{Line: line, Column: column}
}

// Document is the top-level manifest shape.
type Document struct {
	SchemaVersion string `json:"schema_version"`
	Specs         []Spec `json:"specs"`
}

// Spec is one spec file's declarative summary.
type Spec struct {
	SpecPath string `json:"spec_path"`
	Suite    string `json:"suite"`
	// ProjectPath is the directory manifest that applied to this spec, and
	// FixturesDir the committed fixture tree it pointed at (#392, #394). Both
	// are omitted when no manifest applied, so tooling can tell a spec that
	// carries hidden configuration from one that does not.
	ProjectPath string `json:"project_path,omitempty"`
	FixturesDir string `json:"fixtures_dir,omitempty"`
	// SuiteTimeout mirrors suite.timeout, the suite-level default step timeout
	// (#17); empty when the built-in default applies.
	SuiteTimeout string `json:"suite_timeout,omitempty"`
	// Source is the authored location of the suite declaration (#80). Omitted
	// when positions are unavailable.
	Source  *Source  `json:"source,omitempty"`
	Secrets []string `json:"secrets,omitempty"`
	Network Network  `json:"network"`
	Runners []Runner `json:"runners,omitempty"`
	// SuiteEnv, SuiteSetup, and SuiteTeardown mirror the suite-level lifecycle
	// (#7): env exported to every scenario, steps run once before any scenario
	// (setup may contain service steps starting suite-wide peers), and steps
	// that always run after the last scenario.
	SuiteEnv      []string `json:"suite_env,omitempty"`
	SuiteSetup    []Step   `json:"suite_setup,omitempty"`
	SuiteTeardown []Step   `json:"suite_teardown,omitempty"`
	// SuiteVariables is the sorted union of ${name} references across the suite
	// setup/teardown steps (their commands, env, service ready probes, asserts).
	// It mirrors a scenario's Variables so tooling can see which variables the
	// suite lifecycle depends on.
	SuiteVariables []string `json:"suite_variables,omitempty"`
	// SuiteSecurity mirrors a scenario's Security for the suite lifecycle:
	// shell execution, network access, and host-environment reads performed by
	// setup/teardown steps. Without it, a consumer auditing egress from the
	// manifest saw no trace of a setup that curls or a suite service that
	// opens an ssh tunnel.
	SuiteSecurity []string `json:"suite_security,omitempty"`
	// SuiteGenerates mirrors a scenario's Generates for the suite lifecycle: a
	// redirect in setup or teardown writes a file exactly as a scenario's does,
	// and no suite-level list existed anywhere, so the path was unrecoverable
	// from any machine surface.
	SuiteGenerates []string `json:"suite_generates,omitempty"`
	// Subject is the binary under test declared by the directory manifest
	// (#393), including the command that builds it on the host before any
	// scenario runs. Omitted when no manifest declares one.
	Subject   *Subject   `json:"subject,omitempty"`
	Scenarios []Scenario `json:"scenarios"`
}

// Subject is the binary under test declared by a directory manifest (#393).
type Subject struct {
	Name    string `json:"name"`
	Command string `json:"command"`
	Shell   bool   `json:"shell,omitempty"`
}

// Network summarizes the spec's network policy.
type Network struct {
	// Policy is "allowlist" when hosts are restricted, else "unrestricted".
	Policy string   `json:"policy"`
	Allow  []string `json:"allow,omitempty"`
}

// Runner is a named runner declaration, reduced to its identifying fields.
type Runner struct {
	Name    string `json:"name"`
	Type    string `json:"type,omitempty"`
	BaseURL string `json:"base_url,omitempty"`
	Target  string `json:"target,omitempty"`
	Host    string `json:"host,omitempty"`
	// User is an ssh runner's login name, and Cwd/Timeout a cmd runner's
	// declarative bounds. Credential material (password, key file) stays out,
	// the rule has_dsn already established for a db runner's dsn.
	User    string `json:"user,omitempty"`
	Cwd     string `json:"cwd,omitempty"`
	Timeout string `json:"timeout,omitempty"`
	// InsecureHostKey reports that an ssh runner connects without verifying the
	// host key. The loader forces every ssh runner to decide this explicitly,
	// and the matching security note fires only when a run step actually uses
	// the runner — so the runner table said nothing about the opt-out.
	InsecureHostKey bool `json:"insecure_host_key,omitempty"`
	// HasDSN reports that a db runner declares a dsn, without exposing the dsn
	// itself (it may embed credentials).
	HasDSN bool `json:"has_dsn,omitempty"`
	// Browser-runner configuration (omitted for other runner types). Headless is a
	// pointer so an unset field is elided while an explicit `headless: false` is
	// preserved.
	Headless    *bool    `json:"headless,omitempty"`
	ExecPath    string   `json:"exec_path,omitempty"`
	BrowserArgs []string `json:"browser_args,omitempty"`
	// Source is the authored location of this runner declaration (#80).
	Source *Source `json:"source,omitempty"`
}

// Scenario is one scenario's declarative summary.
type Scenario struct {
	Name string   `json:"name"`
	Tags []string `json:"tags,omitempty"`
	// Vars holds the bound matrix row for a scenario expanded from a matrix,
	// so tooling can see which parameterized instance this is.
	Vars map[string]string `json:"vars,omitempty"`
	Only *Condition        `json:"only,omitempty"`
	Skip *Condition        `json:"skip,omitempty"`
	// ExpectFail marks a scenario that documents a known bug (#395): it is
	// expected to fail, so tooling reading the manifest must not count it as a
	// guarantee the suite makes.
	ExpectFail *ExpectFail `json:"expect_fail,omitempty"`
	Services   []Service   `json:"services,omitempty"`
	// MockServers summarizes the scenario's stub HTTP servers (#24).
	MockServers []MockServer `json:"mock_servers,omitempty"`
	Steps       []Step       `json:"steps"`
	// Teardown lists steps that always run after Steps (pass, fail, error, or
	// interrupt), sharing the scenario's variable store. Their failures never
	// change the scenario's verdict.
	Teardown  []Step   `json:"teardown,omitempty"`
	Variables []string `json:"variables,omitempty"`
	Generates []string `json:"generates,omitempty"`
	Security  []string `json:"security,omitempty"`
	// Source is the authored location of this scenario (#80). Every instance
	// expanded from one matrix template shares its template's location.
	Source *Source `json:"source,omitempty"`
}

// Condition mirrors a skip/only gate.
type Condition struct {
	OS      string `json:"os,omitempty"`
	Env     string `json:"env,omitempty"`
	Command string `json:"command,omitempty"`
}

// MockServer summarizes a stub HTTP server (#24).
type MockServer struct {
	Upstream    string `json:"upstream,omitempty"`
	AllowRemote bool   `json:"allow_remote,omitempty"`
	Name        string `json:"name"`
	// Routes is the number of canned routes.
	Routes int `json:"routes"`
}

// Service summarizes a background service.
type Service struct {
	Name    string `json:"name"`
	Command string `json:"command"`
	Shell   bool   `json:"shell,omitempty"`
	// ClearEnv / PassEnv mirror the hermetic-environment controls (#16).
	ClearEnv bool     `json:"clear_env,omitempty"`
	PassEnv  []string `json:"pass_env,omitempty"`
	// Ready is the readiness signal kind ("file", "port", "log", "delay") or
	// empty when the steps start as soon as the process spawns.
	Ready string `json:"ready,omitempty"`
	Store string `json:"store,omitempty"`
}

// Step is one step, reduced to its kind and salient declarative fields.
type Step struct {
	Index  int    `json:"index"`
	Kind   string `json:"kind"`
	Action string `json:"action,omitempty"` // one-line human-oriented summary

	// Kind-specific fields, all optional.
	Command string `json:"command,omitempty"`
	Shell   bool   `json:"shell,omitempty"`
	// ClearEnv / PassEnv mirror the hermetic-environment controls on run, pty,
	// and suite service steps (#16).
	ClearEnv bool     `json:"clear_env,omitempty"`
	PassEnv  []string `json:"pass_env,omitempty"`
	Runner   string   `json:"runner,omitempty"`
	Method   string   `json:"method,omitempty"`
	Path     string   `json:"path,omitempty"`
	SQL      string   `json:"sql,omitempty"`
	File     string   `json:"file,omitempty"`
	Target   string   `json:"target,omitempty"` // assert target / store name
	// Asserts carries one prose phrase per target an assert step checks —
	// "exit code is 0", `stdout contains "ready"` — the same phrases `atago
	// explain` prints. The target name alone reduced two different assertions
	// on one target, and a strong assertion and its weakened version, to the
	// same word, so a manifest could not answer what a suite checks. Values a
	// spec declares as secrets are masked before they reach here.
	Asserts []string `json:"asserts,omitempty"`
	// Cwd and Timeout are the step's own declarative bounds — where it runs and
	// how long it may take. Without them a consumer cannot answer "which steps
	// have no explicit timeout" or "which steps run outside the workdir root"
	// from the document, which is what the manifest exists for.
	Cwd     string `json:"cwd,omitempty"`
	Timeout string `json:"timeout,omitempty"`
	// StdoutTo / StderrTo (run) and BodyTo (http) are the files the step
	// redirects into. The scenario's `generates` array names the paths but
	// attributes them to no step.
	StdoutTo string `json:"stdout_to,omitempty"`
	StderrTo string `json:"stderr_to,omitempty"`
	BodyTo   string `json:"body_to,omitempty"`
	Retry    *Retry `json:"retry,omitempty"`
	// Deterministic mirrors a run step's same-input-same-output claim (#398), so
	// a reviewer reading the manifest sees that the command is run more than
	// once and what is compared.
	Deterministic *Deterministic `json:"deterministic,omitempty"`
	// Source is the authored location of this step (#80).
	Source *Source `json:"source,omitempty"`
}

// Deterministic mirrors a run step's determinism check (#398).
type Deterministic struct {
	Runs    int      `json:"runs"`
	Compare []string `json:"compare"`
}

// ExpectFail mirrors a scenario's declared known bug (#395).
type ExpectFail struct {
	Reason string `json:"reason"`
	Issue  string `json:"issue,omitempty"`
}

// Retry mirrors a run or http step's retry policy.
type Retry struct {
	Times    int    `json:"times"`
	Interval string `json:"interval,omitempty"`
	// Until names the assertion target(s) whose success ends the retry loop,
	// joined with "+" when several are set — the same reduction an assert
	// step's `target` carries, so a consumer reads a condition the same way
	// wherever it appears. Omitted when the retry states no condition.
	Until string `json:"until,omitempty"`
	// UntilAsserts carries the condition in full, as Step.Asserts does for an
	// assert step: a retry's condition is an assertion and reduces the same way.
	UntilAsserts []string `json:"until_asserts,omitempty"`
}

// Build assembles a deterministic manifest document from the given specs, in the
// order they were supplied. Every map is emitted in sorted key order so repeated
// runs over the same specs produce byte-identical output.
func Build(inputs []Input) Document {
	doc := Document{SchemaVersion: SchemaVersion, Specs: make([]Spec, 0, len(inputs))}
	for _, in := range inputs {
		doc.Specs = append(doc.Specs, buildSpec(in))
	}
	return doc
}

func buildSpec(in Input) Spec {
	s := in.Spec
	out := Spec{
		// Forward slashes keep spec_path stable across platforms (Windows
		// filepath.Clean uses backslashes), so the manifest is a portable contract.
		SpecPath:     filepath.ToSlash(in.Path),
		ProjectPath:  filepath.ToSlash(in.Spec.ProjectPath),
		FixturesDir:  filepath.ToSlash(in.Spec.FixturesDir),
		Suite:        s.Suite.Name,
		SuiteTimeout: s.Suite.Timeout,
		Secrets:      append([]string(nil), s.Secrets...),
		Network:      buildNetwork(s),
		Runners:      buildRunners(s.Runners, in.Source),
		Scenarios:    make([]Scenario, 0, len(s.Scenarios)),
	}
	if in.Source != nil {
		out.Source = sourceFrom(in.Source.SuitePos())
	}
	// Suite lifecycle (#7). Env is emitted as sorted key names only — values
	// may embed credentials, same rule as a db runner's dsn.
	if len(s.Suite.Env) > 0 {
		keys := make([]string, 0, len(s.Suite.Env))
		for k := range s.Suite.Env {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		out.SuiteEnv = keys
	}
	suiteVars := map[string]bool{}
	for i := range s.Suite.Setup {
		out.SuiteSetup = append(out.SuiteSetup, buildStep(i, &s.Suite.Setup[i], suiteVars, s.Runners))
	}
	for i := range s.Suite.Teardown {
		out.SuiteTeardown = append(out.SuiteTeardown, buildStep(i, &s.Suite.Teardown[i], suiteVars, s.Runners))
	}
	out.SuiteVariables = spec.SortedKeys(suiteVars)
	out.SuiteSecurity = spec.SuiteSecurityNotes(s)
	out.SuiteGenerates = spec.SuiteGeneratedArtifacts(&s.Suite)
	if sub := s.Subject; sub != nil {
		out.Subject = &Subject{Name: sub.Name, Command: sub.Command, Shell: sub.Shell}
	}
	for i := range s.Scenarios {
		out.Scenarios = append(out.Scenarios, buildScenario(&s.Scenarios[i], in.Source, s.Runners))
	}
	maskAsserts(&out, s)
	return out
}

// maskAsserts runs every assertion phrase through the spec's own masker before
// it leaves the builder. An assertion can name the value it expects, and a
// value the spec declares under `secrets:` must not reach a document meant to
// be committed and diffed — the same rule that keeps an ssh runner's password
// and a db runner's dsn out, and that emits suite_env as names without values.
func maskAsserts(out *Spec, s *spec.Spec) {
	m := security.NewMaskerForSpec(s)
	if m.Empty() {
		return
	}
	maskSteps := func(steps []Step) {
		for i := range steps {
			for j, phrase := range steps[i].Asserts {
				steps[i].Asserts[j] = m.Mask(phrase)
			}
			if r := steps[i].Retry; r != nil {
				for j, phrase := range r.UntilAsserts {
					r.UntilAsserts[j] = m.Mask(phrase)
				}
			}
		}
	}
	maskSteps(out.SuiteSetup)
	maskSteps(out.SuiteTeardown)
	for i := range out.Scenarios {
		maskSteps(out.Scenarios[i].Steps)
		maskSteps(out.Scenarios[i].Teardown)
	}
}

func buildNetwork(s *spec.Spec) Network {
	if s.Permissions != nil && s.Permissions.Network != nil && len(s.Permissions.Network.Allow) > 0 {
		return Network{Policy: "allowlist", Allow: append([]string(nil), s.Permissions.Network.Allow...)}
	}
	return Network{Policy: "unrestricted"}
}

func buildRunners(runners map[string]spec.Runner, src SourceLocator) []Runner {
	if len(runners) == 0 {
		return nil
	}
	names := make([]string, 0, len(runners))
	for name := range runners {
		names = append(names, name)
	}
	sort.Strings(names)
	out := make([]Runner, 0, len(names))
	for _, name := range names {
		r := runners[name]
		mr := Runner{
			Name:            name,
			Type:            r.Type,
			BaseURL:         r.BaseURL,
			Target:          r.Target,
			Host:            r.Host,
			User:            r.User,
			Cwd:             r.Cwd,
			Timeout:         r.Timeout,
			InsecureHostKey: r.InsecureHostKey,
			HasDSN:          r.DSN != "",
			Headless:        r.Headless,
			ExecPath:        r.ExecPath,
			BrowserArgs:     r.BrowserArgs,
		}
		if src != nil {
			mr.Source = sourceFrom(src.RunnerPos(name))
		}
		out = append(out, mr)
	}
	return out
}
