package loader

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/nao1215/atago/internal/diag"
	"github.com/nao1215/atago/internal/spec"
	"github.com/nao1215/atago/internal/spectest"
)

// These tests declare process-wide renames, so none of them runs in parallel.

const deprecatedSpec = `version: "1"
suite:
  name: s
scenarios:
  - name: a
    steps:
      - run: {command: echo}
      - assert:
          stdout: {%s: "x"}
`

func TestLoad_DeprecatedKeyReadsAsItsReplacement(t *testing.T) {
	spectest.DeprecateFixtureKey(t)

	old, err := LoadBytes("old.atago.yaml", []byte(strings.Replace(deprecatedSpec, "%s", "legacy_contains", 1)))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	cur, err := LoadBytes("old.atago.yaml", []byte(strings.Replace(deprecatedSpec, "%s", "contains", 1)))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	want := []spec.DeprecatedUse{{Code: diag.DeprecatedKey, File: "old.atago.yaml", Line: 9, Col: 20, Old: "legacy_contains", New: "contains"}}
	if !reflect.DeepEqual(old.Deprecations, want) {
		t.Errorf("Deprecations = %+v, want %+v", old.Deprecations, want)
	}
	if len(cur.Deprecations) != 0 {
		t.Errorf("the current spelling recorded %+v", cur.Deprecations)
	}
	old.Deprecations = nil
	if !reflect.DeepEqual(old, cur) {
		t.Error("the deprecated spelling loaded to a different spec than its replacement")
	}
}

func TestLoad_DeprecatedAndCurrentKeyTogetherIsRefused(t *testing.T) {
	spectest.DeprecateFixtureKey(t)

	_, err := LoadBytes("x.atago.yaml", []byte(strings.Replace(deprecatedSpec, "%s", `contains: "y", legacy_contains`, 1)))
	if err == nil || !strings.Contains(err.Error(), "ATG2103") || !strings.Contains(err.Error(), `"legacy_contains" is the deprecated spelling of "contains"`) {
		t.Fatalf("err = %v, want ATG2103 naming both keys", err)
	}
}

func TestLoad_DeprecatedKeyInTheManifestIsReportedWithItsFile(t *testing.T) {
	t.Cleanup(spec.RegisterDeprecatedKey(spec.DeprecatedKey{
		Owner: reflect.TypeFor[spec.Run](), Def: "run", Old: "legacy_timeout", New: "timeout", Since: "v0.31.0",
	}))
	dir := writeTree(t, map[string]string{
		ProjectFileName: "defaults:\n  run:\n    legacy_timeout: 5s\n",
		"a.atago.yaml":  "version: \"1\"\nsuite:\n  name: s\nscenarios:\n  - name: a\n    steps:\n      - run: {command: echo}\n",
	})
	s, err := Load(filepath.Join(dir, "a.atago.yaml"))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if len(s.Deprecations) != 1 || filepath.Base(s.Deprecations[0].File) != ProjectFileName || s.Deprecations[0].Line != 3 {
		t.Fatalf("Deprecations = %+v, want one in the manifest at line 3", s.Deprecations)
	}
	cur, err := Load(filepath.Join(writeTree(t, map[string]string{
		ProjectFileName: "defaults:\n  run:\n    timeout: 5s\n",
		"a.atago.yaml":  "version: \"1\"\nsuite:\n  name: s\nscenarios:\n  - name: a\n    steps:\n      - run: {command: echo}\n",
	}), "a.atago.yaml"))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if s.Defaults == nil || s.Defaults.Run == nil || s.Defaults.Run.Timeout != "5s" {
		t.Fatalf("the manifest's deprecated key was not read: defaults = %+v", s.Defaults)
	}
	if !reflect.DeepEqual(s.Scenarios, cur.Scenarios) || !reflect.DeepEqual(s.Defaults, cur.Defaults) {
		t.Error("the manifest's deprecated key did not take effect like its replacement")
	}
}
