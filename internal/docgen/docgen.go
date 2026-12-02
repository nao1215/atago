// Package docgen renders Markdown documentation from specs
// with a small Markdown writer of its own. Each spec becomes a section with
// Given / When / Then subsections per scenario.
package docgen

import (
	"bytes"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/nao1215/atago/internal/plural"
	"github.com/nao1215/atago/internal/spec"
	"github.com/nao1215/atago/internal/store"
)

// Source pairs a spec with the path it was loaded from.
type Source struct {
	Path string
	Spec *spec.Spec
}

// Generate writes Markdown documentation for all sources to w. The document
// opens with a summary and a table of contents (#66) so large generated docs
// stay navigable, then renders one section per suite.
//
// Output is normalized to LF line endings on every platform: the underlying
// Markdown writer emits CRLF on Windows, which would otherwise make `atago doc`
// output — and the committed behavior docs — differ by OS and fail the drift
// tests on Windows CI.
func Generate(w io.Writer, sources []Source) error {
	return GenerateTo(w, sources, "")
}

// GenerateTo is Generate with the directory the document will be written to, used
// to build relative links to committed golden files (e.g. an image baseline) so
// they render inline when the doc is viewed (#67). Pass "" when writing to
// stdout or when relative links are not wanted; golden images then stay as text
// references instead of embeds.
func GenerateTo(w io.Writer, sources []Source, outputDir string) error {
	md := &mdDoc{}
	md.H1("atago Behavior Specs")
	writeHeader(md, sources)

	for _, src := range sources {
		writeSuite(md, src, outputDir)
	}
	// Authored text that carried CRLF must not make the output differ by
	// platform.
	normalized := bytes.ReplaceAll([]byte(md.String()), []byte("\r\n"), []byte("\n"))
	// End the document with exactly one newline. A generated Markdown file is a
	// POSIX text file, and manifest/list --json already terminate their output the
	// same way; without it a shell prompt joins onto the last line and git reports
	// "no newline at end of file" for every generated doc.
	normalized = append(bytes.TrimRight(normalized, "\n"), '\n')
	_, err := w.Write(normalized)
	return err
}

// writeHeader emits the top-of-file summary block and table of contents (#66).
// The summary reports suite/scenario counts and a tag breakdown; the TOC links
// to every suite and scenario. It is deterministic so committed docs stay
// byte-stable and reviewable.
func writeHeader(md *mdDoc, sources []Source) {
	sum := computeSummary(sources)

	md.H2("Summary")
	md.PlainTextf("%s · %s", pluralize(sum.suites, "suite"), pluralize(sum.scenarios, "scenario"))
	if tags := sum.tagLine(); tags != "" {
		md.PlainTextf("Tags: %s", tags)
	}

	md.H2("Contents")
	toc, _ := tableOfContents(sources)
	md.PlainText(strings.TrimRight(toc, "\n"))
}

func writeSuite(md *mdDoc, src Source, outputDir string) {
	s := src.Spec
	md.H2f("%s", s.Suite.Name)
	// The suite's own words about what it guarantees come before the mechanical
	// metadata: a reader who opens the section wants the purpose first and the
	// file path second.
	writeDescription(md, s.Suite.Description)
	// Always render the source path with forward slashes so the generated docs are
	// byte-identical across platforms (Windows filepath.Clean uses backslashes).
	md.PlainTextf("Source: `%s`", filepath.ToSlash(src.Path))

	// The two spec-level declarations that are guarantees rather than steps: the
	// hosts a suite is confined to, and the values masked in every output.
	// explain and the manifest both report them; the published doc said nothing,
	// so a reader could not tell a suite confined to one host from one that talks
	// anywhere. An unrestricted policy and an empty secrets list are the absence
	// of a guarantee, so they stay silent rather than adding a line per suite.
	if s.Permissions != nil && s.Permissions.Network != nil && len(s.Permissions.Network.Allow) > 0 {
		md.PlainTextf("Network policy: egress is allowed only to %s.", codeList(spec.StringList(s.Permissions.Network.Allow)))
	}
	if len(s.Secrets) > 0 {
		md.PlainTextf("Secrets declared: %s.", codeList(spec.StringList(s.Secrets)))
	}
	// A deprecated key reads exactly like its replacement, so the rest of the
	// doc cannot show it; name each with the key to move to.
	for _, d := range s.Deprecations {
		// A manifest's path is absolute; its base name keeps the doc the same
		// on every machine that generates it.
		file := d.File
		if filepath.IsAbs(file) {
			file = filepath.Base(file)
		}
		if d.Note != "" {
			md.PlainTextf("Warning %s (line %d of `%s`): %s.", d.Code, d.Line, filepath.ToSlash(file), d.Note)
			continue
		}
		md.PlainTextf("Deprecated key: `%s` (line %d of `%s`) is deprecated; use `%s`.", d.Old, d.Line, filepath.ToSlash(file), d.New)
	}

	// The suite lifecycle is part of the documented behavior: setup runs once
	// before any scenario and teardown always runs after the last, and explain
	// and the manifest already describe both — the published doc was the one
	// summary that hid the bootstrap and the cleanup entirely, while rendering
	// a scenario's teardown for the same always-runs reason.
	noExpand := func(s string) string { return s }
	if cmds := narrative(s.Suite.Setup, noExpand, s.Runners); len(cmds) > 0 {
		md.H3("Suite setup (runs once before any scenario)")
		md.CodeBlocks("shell", strings.Join(cmds, "\n"))
	}
	if cmds := narrative(s.Suite.Teardown, noExpand, s.Runners); len(cmds) > 0 {
		md.H3("Suite teardown (always runs after the last scenario)")
		md.CodeBlocks("shell", strings.Join(cmds, "\n"))
	}

	// Golden files (snapshots, image baselines) are resolved relative to the spec
	// file's directory, so the doc can inline/embed the committed expected result
	// (#67). outputDir anchors relative links to embedded images.
	specDir := filepath.Dir(src.Path)
	for i := range s.Scenarios {
		writeScenario(md, &s.Scenarios[i], specDir, outputDir, s.Runners)
	}
}

func writeScenario(md *mdDoc, sc *spec.Scenario, specDir, outputDir string, runners map[string]spec.Runner) {
	md.H3f("Scenario: %s", sc.Name)
	writeDescription(md, sc.Description)
	if meta := scenarioMeta(sc); meta != "" {
		md.PlainText(meta)
	}

	// A matrix instance's name already shows the row's concrete values; render
	// its commands and assertions with the same values so the reader sees
	// `git checkout v9.9.9`, not the template's ${ref}. The substitution goes
	// through the shared walker, so doc, explain, and manifest expand the same
	// fields — they did not, and explain and manifest printed the template while
	// this page printed the values.
	sc = spec.ExpandScenarioRow(sc)
	expand := matrixExpander(sc)

	if given := givenBullets(sc, expand); len(given) > 0 {
		md.H4("Given")
		md.BulletList(given...)
	}

	if inputs := inputPreviews(sc); len(inputs) > 0 {
		md.H4("Inputs")
		writePreviews(md, inputs)
	}

	if cmds := commands(sc.Steps, expand, runners); len(cmds) > 0 {
		md.H4("When")
		md.CodeBlocks("shell", strings.Join(cmds, "\n"))
	}

	writeThen(md, sc, expand)

	// Teardown always runs — pass, fail, error, or interrupt — so document the
	// cleanup a scenario performs against external systems.
	if td := narrative(sc.Teardown, expand, runners); len(td) > 0 {
		md.H4("Finally (teardown, always runs)")
		md.CodeBlocks("shell", strings.Join(td, "\n"))
	}

	if exact := exactPreviews(sc, specDir, outputDir); len(exact) > 0 {
		md.H4("Expected output")
		writePreviews(md, exact)
	}

	if gen := generatedArtifacts(sc); len(gen) > 0 {
		md.H4("Generated artifacts")
		md.BulletList(gen...)
	}
}

// retryBullet renders a step's retry policy as a Given bullet, or "" for a step
// that does not retry. It reads the retry through the step's own kind so run and
// http — the two kinds that share the retry shape — are described identically.
func retryBullet(step *spec.Step) string {
	var r *spec.Retry
	switch step.Kind() {
	case spec.StepRun:
		r = step.Run.Retry
	case spec.StepHTTP:
		r = step.HTTP.Retry
	case spec.StepFixture, spec.StepQuery, spec.StepGRPC, spec.StepCDP, spec.StepAssert,
		spec.StepStore, spec.StepService, spec.StepPTY, spec.StepSignal, spec.StepMockServer:
		// No retry shape: run and http are the only kinds that carry one.
	}
	if r == nil {
		return ""
	}
	desc := fmt.Sprintf("The step is retried up to %s", plural.Count(r.Times, "time", "times"))
	if r.Interval != "" {
		desc += " every " + r.Interval
	}
	if r.Until != nil {
		if until := describeAsserts(r.Until); len(until) > 0 {
			desc += " until " + strings.Join(until, " and ")
		}
	}
	return desc + "."
}

// matrixExpander returns a display-only ${name} expander seeded with the
// scenario's matrix-row variables. Runtime-captured variables (store,
// ready.store) stay as ${name} — their values exist only at run time, and the
// unresolved reference is exactly what the reader should see.
func matrixExpander(sc *spec.Scenario) func(string) string {
	if len(sc.Vars) == 0 {
		return func(s string) string { return s }
	}
	st := store.New()
	for k, v := range sc.Vars {
		st.Set(k, v)
	}
	return st.Expand
}

// writePreviews renders a list of preview blocks (#67) as labeled fenced code
// blocks. A block with an empty body (e.g. a snapshot reference) renders just its
// label so the reader still sees that the payload is authored elsewhere. An image
// block renders a Markdown image embed so a committed golden renders inline.
func writePreviews(md *mdDoc, blocks []previewBlock) {
	for _, b := range blocks {
		md.PlainTextf("_%s:_", b.label)
		lang := b.lang
		if lang == "" {
			// "text" keeps the generated docs markdownlint-clean (MD040)
			// without guessing the payload's real format.
			lang = "text"
		}
		switch {
		case b.image && b.body != "":
			md.PlainTextf("![%s](%s)", b.label, b.body)
		case b.body != "":
			md.CodeBlocks(lang, b.body)
		}
	}
}

// writeDescription emits an authored suite/scenario `description:` as prose
// directly under its heading, and emits nothing at all when there is
// none — so every doc generated from a spec without descriptions is byte-for-
// byte what it was before the field existed.
//
// The text is written through as Markdown, which is what the field is for: a
// paragraph, a list, a link to the issue a regression guards. It is never run
// through the ${name} expander, never templated, and never sourced from
// anything but the spec file itself, so what a reader sees is exactly the
// literal the author typed.
//
// The trailing newline is what separates the description from whatever follows
// it. The generated document has no blank lines anywhere else, and without one
// here the next line ("Source: `...`", or a scenario's italic metadata) would
// be swallowed into the description's last paragraph by Markdown's lazy
// continuation rule.
func writeDescription(md *mdDoc, desc string) {
	text := normalizeDescription(desc)
	if text == "" {
		return
	}
	md.PlainText(text + "\n")
}

// normalizeDescription trims the surrounding whitespace a YAML block scalar
// carries (a leading newline, the trailing one) and folds CRLF, so a spec
// authored on Windows and the same spec on Linux generate identical bytes. A
// value that is empty or only whitespace normalizes to "" and is treated as
// unset rather than rendered as a blank paragraph.
func normalizeDescription(desc string) string {
	return strings.TrimSpace(strings.ReplaceAll(desc, "\r\n", "\n"))
}

func scenarioMeta(sc *spec.Scenario) string {
	var parts []string
	if len(sc.Tags) > 0 {
		parts = append(parts, "tags: "+strings.Join(sc.Tags, ", "))
	}
	parts = append(parts, conditionPhrases("only", sc.Only)...)
	parts = append(parts, conditionPhrases("skip", sc.Skip)...)
	if sc.ExpectFail != nil {
		phrase := "expected to FAIL (known bug): " + sc.ExpectFail.Reason
		if sc.ExpectFail.Issue != "" {
			phrase += " — " + sc.ExpectFail.Issue
		}
		parts = append(parts, phrase)
	}
	if len(parts) == 0 {
		return ""
	}
	return "_" + strings.Join(parts, " · ") + "_"
}

// osDisplayName renders a spec OS value (linux/darwin/windows, always lowercase
// in the spec) as its proper-noun display form for prose. "darwin" reads as
// macOS, the name users know it by.
func osDisplayName(os string) string {
	switch os {
	case "linux":
		return "Linux"
	case "darwin":
		return "macOS"
	case "windows":
		return "Windows"
	default:
		return os
	}
}

// conditionPhrases renders every gate a run/skip condition carries — OS, env,
// and command — not just the OS. `atago list` shows env and command gates, so a
// generated doc that named only the OS made an env- or command-gated scenario
// read as unconditional (the reader could not tell it was gated at all).
func conditionPhrases(kind string, c *spec.Condition) []string {
	if c == nil {
		return nil
	}
	verb := map[string]string{"only": "only", "skip": "skipped"}[kind]
	var out []string
	if c.OS != "" {
		out = append(out, verb+" on "+osDisplayName(c.OS))
	}
	if c.Env != "" {
		out = append(out, verb+" when env "+c.Env+" is set")
	}
	if c.Command != "" {
		out = append(out, verb+" when `"+c.Command+"` succeeds")
	}
	return out
}

func givenBullets(sc *spec.Scenario, expand func(string) string) []string {
	var out []string
	// Background services are part of the given world: they are started before
	// the scenario's steps run, so document them up front (#41).
	for i := range sc.Services {
		svc := &sc.Services[i]
		out = append(out, fmt.Sprintf("Background service `%s` is started: `%s`.", svc.Name, expand(svc.Command)))
	}
	for i := range sc.MockServers {
		ms := &sc.MockServers[i]
		if ms.Upstream != "" {
			out = append(out, fmt.Sprintf("Observing proxy `%s` forwards `${%s.url}` to `%s` and records every request (allow_remote: %t).", ms.Name, ms.Name, expand(ms.Upstream), ms.AllowRemote))
			continue
		}
		out = append(out, fmt.Sprintf("Stub HTTP server `%s` serves %d canned route(s) at `${%s.url}` and records every request (#24).", ms.Name, len(ms.Routes), ms.Name))
	}
	for i := range sc.Steps {
		step := &sc.Steps[i]
		// A retry decides how many times the step's side effects happen, so the
		// published contract has to state it — the same reason `deterministic:`
		// is documented. run and http share the retry shape and this bullet.
		if note := retryBullet(step); note != "" {
			out = append(out, note)
		}
		switch step.Kind() {
		case spec.StepFixture:
			out = append(out, fmt.Sprintf("Fixture file `%s` is created.", step.Fixture.Path))
		case spec.StepRun:
			if len(step.Run.Env) > 0 {
				out = append(out, "Environment variables are set: "+strings.Join(sortedEnvKeys(step.Run.Env), ", ")+".")
			}
			if step.Run.ClearEnvEnabled() {
				out = append(out, clearedEnvBullet(step.Run.PassEnv))
			}
			if step.Run.SandboxHomeEnabled() {
				out = append(out, sandboxHomeBullet)
			}
		case spec.StepPTY:
			if step.PTY.ClearEnvEnabled() {
				out = append(out, clearedEnvBullet(step.PTY.PassEnv))
			}
			if step.PTY.SandboxHomeEnabled() {
				out = append(out, sandboxHomeBullet)
			}
		case spec.StepHTTP, spec.StepQuery, spec.StepGRPC, spec.StepCDP, spec.StepAssert, spec.StepStore, spec.StepSignal:
			// No environment of their own to declare: they act through a runner
			// the Runners section documents, or they only read the result.
		case spec.StepService, spec.StepMockServer:
			// Suite-level only (ATG-2106). A scenario's own services are rendered
			// above, from sc.Services.
		}
	}
	return out
}

// sandboxHomeBullet is the Given bullet for a step that runs with an isolated
// home (sandbox_home, #71).
const sandboxHomeBullet = "The command runs with an isolated home under `${workdir}/.atago-home` (HOME/XDG or APPDATA redirected)."

// clearedEnvBullet renders the hermetic-environment Given bullet shared by run
// and pty steps (#16).
func clearedEnvBullet(passEnv []string) string {
	bullet := "The command runs with a cleared environment"
	if len(passEnv) > 0 {
		bullet += " (passing through: " + strings.Join(passEnv, ", ") + ")"
	}
	return bullet + "."
}

// commands renders the "When" narrative. It covers every action step kind, not
// just run steps, so HTTP/query/gRPC/CDP interactions are documented too (#41),
// and store steps appear as comments so a later ${name} reference is explained
// where it is born instead of appearing out of nowhere.
func commands(steps []spec.Step, expand func(string) string, runners map[string]spec.Runner) []string {
	return renderSteps(steps, expand, runners, commandLine)
}

// narrative renders a block that documents a step sequence outside the
// Given/When/Then split: a scenario's teardown and the suite lifecycle. Those
// have no Given or Then of their own, so a fixture written or an assertion made
// there has nowhere else to appear — and rendering them through `commands`
// dropped both, which hid a documented cleanup guarantee and made a
// fixture-only suite.setup produce no block at all.
func narrative(steps []spec.Step, expand func(string) string, runners map[string]spec.Runner) []string {
	return renderSteps(steps, expand, runners, narrativeLine)
}

// renderSteps is the shared walk behind commands and narrative: same loop, one
// line per step, differing only in which renderer decides what a step says.
func renderSteps(steps []spec.Step, expand func(string) string, runners map[string]spec.Runner,
	line func(*spec.Step, func(string) string, map[string]spec.Runner) (string, bool)) []string {
	var out []string
	for i := range steps {
		if l, ok := line(&steps[i], expand, runners); ok {
			out = append(out, l)
		}
	}
	return out
}

// narrativeLine renders one step of a teardown or suite lifecycle block: every
// command line, plus the fixtures and assertions those blocks have no Given or
// Then to carry. Both render as comments, like every other non-pasteable line.
func narrativeLine(step *spec.Step, expand func(string) string, runners map[string]spec.Runner) (string, bool) {
	switch step.Kind() {
	case spec.StepFixture:
		return "# write fixture " + expand(step.Fixture.Path), true
	case spec.StepAssert:
		if desc := describeAsserts(step.Assert); len(desc) > 0 {
			return "# expect " + expand(strings.Join(desc, " and ")), true
		}
		return "", false
	case spec.StepRun, spec.StepHTTP, spec.StepQuery, spec.StepGRPC, spec.StepCDP,
		spec.StepStore, spec.StepService, spec.StepPTY, spec.StepSignal, spec.StepMockServer:
		// commandLine owns the phrasing of every acting kind, so a lifecycle block
		// reads the way a scenario's When does.
	}
	return commandLine(step, expand, runners)
}

// commandLine renders one step's "When" line; ok is false for a step kind that
// contributes nothing (fixtures, asserts).
func commandLine(step *spec.Step, expand func(string) string, runners map[string]spec.Runner) (string, bool) {
	switch step.Kind() {
	case spec.StepRun:
		// A remote command is a comment like every other non-local step: it is
		// not something a reader can paste into their own shell, and printing
		// it bare made an ssh run indistinguishable from one that ran here.
		if host := spec.RunHost(step.Run, runners); host != "" {
			return fmt.Sprintf("# %s: %s", host, expand(step.Run.Command)), true
		}
		return expand(step.Run.Command), true
	case spec.StepHTTP:
		if step.HTTP != nil {
			// Name the runner like every other runner-backed kind: without it
			// two requests to different hosts render as the same line.
			return fmt.Sprintf("# HTTP %s %s%s", step.HTTP.Method, expand(step.HTTP.Path), spec.ViaRunner(step.HTTP.Runner)), true
		}
	case spec.StepQuery:
		if step.Query != nil {
			return fmt.Sprintf("# SQL via %s: %s", step.Query.Runner, expand(step.Query.SQL)), true
		}
	case spec.StepGRPC:
		if step.GRPC != nil {
			return fmt.Sprintf("# gRPC %s via %s", step.GRPC.Method, step.GRPC.Runner), true
		}
	case spec.StepPTY:
		if step.PTY != nil {
			return fmt.Sprintf("# interactive (pty): %s", expand(step.PTY.Command)), true
		}
	case spec.StepService:
		// Suite-only kinds (the loader rejects them elsewhere): a comment like
		// every other non-pasteable step, so the suite lifecycle block reads
		// the way a scenario's When does.
		if step.Service != nil {
			return fmt.Sprintf("# start service %s: %s", step.Service.Name, expand(step.Service.Command)), true
		}
	case spec.StepMockServer:
		if step.MockServer != nil {
			if step.MockServer.Upstream != "" {
				return fmt.Sprintf("# start observing proxy %s -> %s", step.MockServer.Name, step.MockServer.Upstream), true
			}
			return fmt.Sprintf("# start mock server %s (%s)", step.MockServer.Name,
				plural.Count(len(step.MockServer.Routes), "route", "routes")), true
		}
	case spec.StepCDP:
		if step.CDP != nil {
			return "# CDP via " + step.CDP.Runner + ": " + cdpActions(step.CDP), true
		}
	case spec.StepStore:
		if step.Store != nil {
			return fmt.Sprintf("# capture ${%s} from %s", step.Store.Name, storeSourceLabel(step.Store)), true
		}
	case spec.StepSignal:
		if step.Signal != nil {
			return signalLine(step.Signal, expand), true
		}
	case spec.StepFixture, spec.StepAssert:
		// Not commands. narrativeLine renders these for the blocks that have no
		// Given or Then section to carry them.
	}
	return "", false
}

// signalLine renders a signal step's "When" line, naming the wait budget when
// the step also waits for the service to exit.
func signalLine(sg *spec.Signal, expand func(string) string) string {
	line := fmt.Sprintf("# send SIG%s to service %s", spec.NormalizeSignalName(sg.Signal), expand(sg.Service))
	if sg.Wait != nil {
		timeout := sg.Wait.Timeout
		if timeout == "" {
			timeout = "5s"
		}
		line += fmt.Sprintf(" and wait up to %s for exit", timeout)
	}
	return line
}

// storeSourceLabel names where a store step reads its value from.
func storeSourceLabel(st *spec.Store) string {
	f := st.From
	switch {
	case f == nil:
		return "the last result"
	case f.Stdout != nil:
		return "stdout"
	case f.Body != nil:
		return "the response body"
	case f.File != nil:
		return "file " + f.File.Path
	case f.Header != "":
		return "response header " + f.Header
	case f.Rows != nil:
		return "the result rows"
	case f.Message != nil:
		return "the response message"
	case f.Value != nil:
		return "the captured value"
	default:
		return "the last result"
	}
}

// cdpActions renders a cdp step's action list as a single readable line, reusing
// the shared per-action labels so doc stays aligned with explain/manifest (#50).
func cdpActions(c *spec.CDP) string {
	acts := make([]string, 0, len(c.Actions))
	for _, a := range c.Actions {
		acts = append(acts, spec.CDPActionLabel(a))
	}
	return strings.Join(acts, " → ")
}

// thenGroup ties the assert bullets that follow one action step back to that
// action. Without the grouping, a scenario with several commands pools every
// assertion into one list and the reader has to line up "exit code is 0 /
// exit code is not 0" with the right command by hand.
type thenGroup struct {
	actionIdx int    // step index of the action these bullets check (-1: none yet)
	action    string // short label of that action
	bullets   []string
}

// isActionStep reports whether a step performs an action an assertion can be
// read against. It is the one definition of that set: writeThen counts actions
// to decide between a flat bullet list and grouped ones, and thenGroups assigns
// each assert to the most recent action. When the two spelled the set
// separately, a step kind added to one of them either flattened grouped bullets
// or grouped flat ones.
func isActionStep(kind spec.StepKind) bool {
	switch kind {
	case spec.StepRun, spec.StepHTTP, spec.StepQuery, spec.StepGRPC, spec.StepCDP, spec.StepSignal, spec.StepPTY:
		return true
	case spec.StepFixture, spec.StepAssert, spec.StepStore, spec.StepService, spec.StepMockServer:
		// Not an action an assertion reads against: a fixture and a store observe
		// nothing, an assert IS the reading, and the two suite-level kinds never
		// appear among a scenario's steps.
		return false
	}
	return false
}

// thenGroups walks the steps and groups each assert under the most recent
// action step (isActionStep is the one definition of that set). Fixture and
// store steps never break a group: they observe nothing.
func thenGroups(sc *spec.Scenario, expand func(string) string) []thenGroup {
	var groups []thenGroup
	actionIdx, actionLbl := -1, ""
	for i := range sc.Steps {
		step := &sc.Steps[i]
		if isActionStep(step.Kind()) {
			actionIdx, actionLbl = i, actionLabel(step, expand)
			continue
		}
		switch step.Kind() {
		case spec.StepAssert:
			if len(groups) == 0 || groups[len(groups)-1].actionIdx != actionIdx {
				groups = append(groups, thenGroup{actionIdx: actionIdx, action: actionLbl})
			}
			g := &groups[len(groups)-1]
			for _, b := range describeAsserts(step.Assert) {
				g.bullets = append(g.bullets, expand(b))
			}
		case spec.StepFixture, spec.StepStore:
			// Never break a group: they observe nothing, so the assertions after
			// them still read against the same action.
		case spec.StepService, spec.StepMockServer:
			// Suite-level only (ATG-2106).
		case spec.StepRun, spec.StepHTTP, spec.StepQuery, spec.StepGRPC, spec.StepCDP, spec.StepPTY, spec.StepSignal:
			// Unreachable: isActionStep claimed these above and continued. Listed
			// so a new kind has to be classified here as well as there.
		}
	}
	return groups
}

// actionLabel is the short inline label a Then group uses to name the action it
// checks.
func actionLabel(step *spec.Step, expand func(string) string) string {
	switch step.Kind() {
	case spec.StepRun:
		return expand(step.Run.Command)
	case spec.StepHTTP:
		return fmt.Sprintf("HTTP %s %s", step.HTTP.Method, expand(step.HTTP.Path))
	case spec.StepQuery:
		return expand(step.Query.SQL)
	case spec.StepGRPC:
		return "gRPC " + step.GRPC.Method
	case spec.StepCDP:
		return "the browser flow"
	case spec.StepSignal:
		return "SIG" + spec.NormalizeSignalName(step.Signal.Signal) + " to " + expand(step.Signal.Service)
	case spec.StepPTY:
		// Match the "When" line's phrasing so the group header names the same
		// thing the code block shows.
		return "interactive (pty): " + expand(step.PTY.Command)
	case spec.StepFixture, spec.StepAssert, spec.StepStore, spec.StepService, spec.StepMockServer:
		// Not actions (isActionStep says so), so they never label a Then group.
		return ""
	}
	return ""
}

// writeThen renders the Then section. A scenario with at most one action keeps
// the flat bullet list; with several, each group opens with "after
// `<command>`:" so every assertion reads against its command — even when only
// the last command is asserted on.
func writeThen(md *mdDoc, sc *spec.Scenario, expand func(string) string) {
	groups := thenGroups(sc, expand)
	if len(groups) == 0 {
		return
	}
	actions := 0
	for i := range sc.Steps {
		if isActionStep(sc.Steps[i].Kind()) {
			actions++
		}
	}
	md.H4("Then")
	if actions <= 1 {
		var flat []string
		for _, g := range groups {
			flat = append(flat, g.bullets...)
		}
		md.BulletList(flat...)
		return
	}
	var b strings.Builder
	for _, g := range groups {
		if g.action == "" {
			for _, bl := range g.bullets {
				fmt.Fprintf(&b, "- %s\n", bl)
			}
			continue
		}
		fmt.Fprintf(&b, "- after %s:\n", inlineCode(g.action))
		for _, bl := range g.bullets {
			fmt.Fprintf(&b, "  - %s\n", bl)
		}
	}
	md.PlainText(strings.TrimRight(b.String(), "\n"))
}

// generatedArtifacts lists the files this scenario produces, reusing the shared
// spec model so image outputs and browser screenshots are documented too — not
// just file exists:true assertions (#56).
func generatedArtifacts(sc *spec.Scenario) []string {
	paths := spec.GeneratedArtifacts(sc)
	out := make([]string, 0, len(paths))
	for _, p := range paths {
		out = append(out, inlineCode(p))
	}
	return out
}
