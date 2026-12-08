package loader

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/nao1215/atago/internal/diag"
	"github.com/nao1215/atago/internal/spec"
)

// busWarnings returns the ATG2111 warnings among a loaded spec's warnings.
func busWarnings(s *spec.Spec) []spec.DeprecatedUse {
	var out []spec.DeprecatedUse
	for _, d := range s.Deprecations {
		if d.Code == diag.SessionBusUnderSandbox {
			out = append(out, d)
		}
	}
	return out
}

// TestLoad_SessionBusUnderSandboxWarns: sandbox_home withholds only the
// inherited bus address, so an env the spec writes that sets it, here far
// from the step in suite.env, is reported at the key that sets it.
func TestLoad_SessionBusUnderSandboxWarns(t *testing.T) {
	t.Parallel()
	src := `version: "1"
suite:
  name: s
  env:
    DBUS_SESSION_BUS_ADDRESS: unix:path=/run/user/1000/bus
scenarios:
  - name: a
    steps:
      - run: {command: echo, sandbox_home: true}
      - run: {command: echo, sandbox_home: true}
`
	s := mustLoadSpec(t, "s.atago.yaml", src)
	got := busWarnings(s)
	if len(got) != 1 {
		t.Fatalf("ATG2111 warnings = %+v, want one for the suite.env key", got)
	}
	w := got[0]
	if w.File != "s.atago.yaml" || w.Line != 5 || w.Col != 5 {
		t.Errorf("warning at %s:%d:%d, want s.atago.yaml:5:5", w.File, w.Line, w.Col)
	}
	if msg := w.Message(); !strings.Contains(msg, "suite.env sets DBUS_SESSION_BUS_ADDRESS") || !strings.Contains(msg, "still connects to the bus it names") {
		t.Errorf("message = %q, want the key path and the consequence", msg)
	}
}

// TestLoad_SessionBusUnderWorkdirIsQuiet: a value that mentions ${workdir}
// names a bus the scenario started for itself.
func TestLoad_SessionBusUnderWorkdirIsQuiet(t *testing.T) {
	t.Parallel()
	src := `version: "1"
suite: {name: s}
scenarios:
  - name: a
    steps:
      - run:
          command: echo
          sandbox_home: true
          env: {DBUS_SESSION_BUS_ADDRESS: "unix:path=${workdir}/bus"}
`
	if got := busWarnings(mustLoadSpec(t, "s.atago.yaml", src)); len(got) != 0 {
		t.Errorf("ATG2111 warnings = %+v, want none for a bus under ${workdir}", got)
	}
}

// TestLoad_SessionBusWithoutSandboxIsQuiet: without sandbox_home nothing is
// withheld, so setting the variable says nothing unexpected.
func TestLoad_SessionBusWithoutSandboxIsQuiet(t *testing.T) {
	t.Parallel()
	src := `version: "1"
suite:
  name: s
  env: {DBUS_SESSION_BUS_ADDRESS: unix:path=/run/user/1000/bus}
scenarios:
  - name: a
    services:
      - {name: svc, command: sleep 1}
    steps:
      - run: {command: echo}
      - run: {command: echo, sandbox_home: false}
`
	if got := busWarnings(mustLoadSpec(t, "s.atago.yaml", src)); len(got) != 0 {
		t.Errorf("ATG2111 warnings = %+v, want none without sandbox_home", got)
	}
}

// TestLoad_SessionBusUnderSandboxedService: a service sandboxed through
// defaults.service gets its own env's bus address, and that key is reported.
func TestLoad_SessionBusUnderSandboxedService(t *testing.T) {
	t.Parallel()
	src := `version: "1"
suite: {name: s}
defaults:
  service:
    sandbox_home: true
scenarios:
  - name: a
    services:
      - name: svc
        command: sleep 1
        env:
          DBUS_SESSION_BUS_ADDRESS: unix:path=/run/user/1000/bus
    steps:
      - run: {command: echo}
`
	got := busWarnings(mustLoadSpec(t, "s.atago.yaml", src))
	if len(got) != 1 || got[0].Line != 12 || !strings.Contains(got[0].Message(), `scenario "a".services[0].env sets`) {
		t.Errorf("ATG2111 warnings = %+v, want one at line 12 naming the service env", got)
	}
}

// TestLoad_SessionBusFromManifest: a manifest default is an env the spec tree
// writes too, so it is reported at its own file and line.
func TestLoad_SessionBusFromManifest(t *testing.T) {
	t.Parallel()
	root := writeTree(t, map[string]string{
		"atago.project.yaml": "defaults:\n  run:\n    sandbox_home: true\n    env:\n      DBUS_SESSION_BUS_ADDRESS: unix:path=/run/user/1000/bus\n",
		"s.atago.yaml":       minimalSpec,
	})
	s, err := Load(filepath.Join(root, "s.atago.yaml"))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	got := busWarnings(s)
	if len(got) != 1 || filepath.Base(got[0].File) != ProjectFileName || got[0].Line != 5 || !strings.Contains(got[0].Message(), "defaults.run.env sets") {
		t.Errorf("ATG2111 warnings = %+v, want one at %s:5 naming defaults.run.env", got, ProjectFileName)
	}
}

// TestLoad_SessionBusWarningOmitsTheValue: the address can be declared a
// secret, and a warning is printed and written into reports unmasked, so the
// warning names the key and where it is, never the value.
func TestLoad_SessionBusWarningOmitsTheValue(t *testing.T) {
	t.Parallel()
	src := `version: "1"
suite:
  name: s
  env:
    DBUS_SESSION_BUS_ADDRESS: unix:path=/private/secret-bus-token
scenarios:
  - name: a
    steps:
      - run: {command: echo, sandbox_home: true}
`
	got := busWarnings(mustLoadSpec(t, "s.atago.yaml", src))
	if len(got) != 1 {
		t.Fatalf("ATG2111 warnings = %+v, want one", got)
	}
	msg := got[0].Message()
	if strings.Contains(msg, "secret-bus-token") {
		t.Errorf("message = %q, carries the value", msg)
	}
	if !strings.Contains(msg, "suite.env sets DBUS_SESSION_BUS_ADDRESS") {
		t.Errorf("message = %q, want the key path kept", msg)
	}
}
