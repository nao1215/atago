package loader

import (
	"fmt"
	"strings"

	"github.com/nao1215/atago/internal/diag"
	"github.com/nao1215/atago/internal/spec"
	"github.com/nao1215/atago/internal/yaml"
)

// sessionBusVar is the variable sandbox_home withholds from what a child
// inherits, and the one an env the spec writes can still set.
const sessionBusVar = "DBUS_SESSION_BUS_ADDRESS"

// envLayer is one env mapping that can supply a variable to a step or
// service, named by its key path in the file it is written in.
type envLayer struct {
	file string
	path string
	env  *yaml.Node
}

// sessionBusWarnings warns (ATG2111) where an env the spec writes gives
// DBUS_SESSION_BUS_ADDRESS to a step or service that runs with sandbox_home.
// sandbox_home withholds only the inherited value, so such a child still
// connects to the bus the value names, which is easy to miss when the value
// comes from a suite or defaults env far from the step. A value that mentions
// ${workdir} names a bus the scenario started for itself and is not reported.
//
// Each layer that can supply the variable is checked in the order the merge
// gives them weight (the step's or service's own env, defaults, the scenario
// env, the suite env, the manifest), and the first one that writes the key is
// the one the child gets. A place written once is reported once, however many
// steps it reaches.
func sessionBusWarnings(path string, doc *yaml.Node, s *spec.Spec, proj *Project) []spec.DeprecatedUse {
	w := &busWarner{seen: map[string]bool{}}
	var manifest *yaml.Node
	manifestPath := ""
	if proj != nil {
		manifest, manifestPath = proj.doc, proj.Path
	}
	inFile := func(n *yaml.Node, keyPath string) envLayer { return envLayer{file: path, path: keyPath, env: n} }
	inManifest := func(keys ...string) envLayer {
		n := manifest
		for _, k := range keys {
			n = n.Get(k)
		}
		return envLayer{file: manifestPath, path: strings.Join(keys, "."), env: n}
	}
	suiteLayers := []envLayer{inFile(doc.Get("suite").Get("env"), "suite.env"), inManifest("env")}
	scenarioLayers := func(node *yaml.Node, where string) []envLayer {
		return append([]envLayer{
			inFile(node.Get("env"), where+".env"),
			inFile(doc.Get("defaults").Get("scenario").Get("env"), "defaults.scenario.env"),
			inManifest("defaults", "scenario", "env"),
		}, suiteLayers...)
	}

	suite := doc.Get("suite")
	for _, block := range []struct {
		name  string
		steps []spec.Step
	}{{"setup", s.Suite.Setup}, {"teardown", s.Suite.Teardown}} {
		for i := range block.steps {
			step := &block.steps[i]
			node := suite.Get(block.name).Index(i)
			where := fmt.Sprintf("suite.%s[%d]", block.name, i)
			if kind, on := sandboxedStep(step); on {
				w.check(append([]envLayer{inFile(node.Get(kind).Get("env"), where+"."+kind+".env")}, suiteLayers...))
			}
			if svc := step.Service; svc != nil && svc.SandboxHomeEnabled() {
				w.check(append([]envLayer{inFile(node.Get("service").Get("env"), where+".service.env")}, suiteLayers...))
			}
		}
	}

	scenarios := doc.Get("scenarios")
	for i := range s.Scenarios {
		sc := &s.Scenarios[i]
		node := scenarios.Index(sc.SourceIndex)
		where := fmt.Sprintf("scenario %q", sc.Name)
		around := scenarioLayers(node, where)
		for _, block := range []struct {
			name  string
			steps []spec.Step
		}{{"steps", sc.Steps}, {"teardown", sc.Teardown}} {
			for j := range block.steps {
				kind, on := sandboxedStep(&block.steps[j])
				if !on {
					continue
				}
				own := fmt.Sprintf("%s.%s[%d].%s.env", where, block.name, j, kind)
				w.check(append([]envLayer{
					inFile(node.Get(block.name).Index(j).Get(kind).Get("env"), own),
					inFile(doc.Get("defaults").Get("run").Get("env"), "defaults.run.env"),
					inManifest("defaults", "run", "env"),
				}, around...))
			}
		}
		for k := range sc.Services {
			if !sc.Services[k].SandboxHomeEnabled() {
				continue
			}
			own := fmt.Sprintf("%s.services[%d].env", where, k)
			w.check(append([]envLayer{
				inFile(node.Get("services").Index(k).Get("env"), own),
				inFile(doc.Get("defaults").Get("service").Get("env"), "defaults.service.env"),
				inManifest("defaults", "service", "env"),
			}, around...))
		}
	}
	return w.out
}

// sandboxedStep reports whether a run or pty step runs with sandbox_home, and
// the key its block is written under.
func sandboxedStep(step *spec.Step) (string, bool) {
	switch {
	case step.Run != nil:
		return "run", step.Run.SandboxHomeEnabled()
	case step.PTY != nil:
		return "pty", step.PTY.SandboxHomeEnabled()
	}
	return "", false
}

// busWarner collects the ATG2111 warnings, each written place once.
type busWarner struct {
	seen map[string]bool
	out  []spec.DeprecatedUse
}

// check finds the layer that supplies the variable and warns about it.
func (w *busWarner) check(layers []envLayer) {
	for _, l := range layers {
		if l.env == nil {
			continue
		}
		key := mappingKey(l.env, sessionBusVar)
		if key == nil {
			continue
		}
		value := l.env.Get(sessionBusVar)
		if value != nil && strings.Contains(value.Value, "${workdir}") {
			return
		}
		id := fmt.Sprintf("%s:%d:%d", l.file, key.Line, key.Col)
		if w.seen[id] {
			return
		}
		w.seen[id] = true
		// The value is left out: the address can be a declared secret, and a
		// warning is printed and written into reports without masking.
		w.out = append(w.out, spec.DeprecatedUse{
			Code: diag.SessionBusUnderSandbox, File: l.file, Line: key.Line, Col: key.Col,
			Note: fmt.Sprintf("%s sets %s, and a step or service that runs with sandbox_home receives it, so it still connects to the bus it names; sandbox_home withholds only the inherited value. Remove it, or point it at a bus under ${workdir}", l.path, sessionBusVar),
		})
		return
	}
}
