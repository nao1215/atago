package main

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/nao1215/atago/internal/buildinfo"
	"github.com/nao1215/atago/internal/yaml"
)

// This file pins names that people outside this repository depend on. Nothing
// inside the repository breaks when they change, which is why they need a test
// of their own: the failure would show up somewhere else, for someone else.

// TestSchemaPaths_AreAnExternalContract pins where the two JSON Schemas live.
//
// Editors do not read these files from a checkout. They fetch them from the
// raw GitHub URL of the main branch (and of release tags), and public schema
// catalogs associate *.atago.yaml, *.atago.yml and atago.project.yaml with
// exactly these URLs. Every spec atago writes also carries a
// `# yaml-language-server: $schema=` header pointing at the same path. Moving
// or renaming a file turns completion and validation off for every user
// without a single test here failing, so the paths are fixed by this test.
// Change them only together with every catalog entry and a redirect plan.
func TestSchemaPaths_AreAnExternalContract(t *testing.T) {
	t.Parallel()
	contracts := []struct {
		path string
		id   string // the $id the file declares
	}{
		{path: "schema/atago.schema.json", id: "https://github.com/nao1215/atago/schema/atago.schema.json"},
		{path: "schema/atago.project.schema.json", id: "https://raw.githubusercontent.com/nao1215/atago/main/schema/atago.project.schema.json"},
	}
	for _, c := range contracts {
		data, err := os.ReadFile(c.path)
		if err != nil {
			t.Errorf("%s is referenced by URL from outside this repository and must stay at this path: %v", c.path, err)
			continue
		}
		var doc map[string]any
		if err := json.Unmarshal(data, &doc); err != nil {
			t.Errorf("%s is not valid JSON: %v", c.path, err)
			continue
		}
		if got := doc["$id"]; got != c.id {
			t.Errorf("%s declares $id %v, want %q", c.path, got, c.id)
		}
	}
	// The header atago writes into generated specs resolves to the same file.
	if url := buildinfo.SchemaURL(); !strings.HasSuffix(url, "/schema/atago.schema.json") {
		t.Errorf("SchemaURL() = %q; generated specs must point at schema/atago.schema.json", url)
	}
}

// goreleaserConfig is the part of .goreleaser.yml the release contract reads.
type goreleaserConfig struct {
	ProjectName string `yaml:"project_name"`
	Builds      []struct {
		Goos   []string `yaml:"goos"`
		Goarch []string `yaml:"goarch"`
	} `yaml:"builds"`
	Archives []struct {
		NameTemplate    string   `yaml:"name_template"`
		Formats         []string `yaml:"formats"`
		FormatOverrides []struct {
			Goos    string   `yaml:"goos"`
			Formats []string `yaml:"formats"`
		} `yaml:"format_overrides"`
	} `yaml:"archives"`
	Checksum struct {
		NameTemplate string `yaml:"name_template"`
	} `yaml:"checksum"`
	Signs []struct {
		Cmd       string   `yaml:"cmd"`
		Signature string   `yaml:"signature"`
		Args      []string `yaml:"args"`
		Artifacts string   `yaml:"artifacts"`
	} `yaml:"signs"`
}

// TestReleaseAssetNames_AreAnExternalContract pins the release asset names.
//
// Package managers that install atago from GitHub Releases build the download
// URL from a template of these names and verify it against checksums.txt and
// the cosign bundle checksums.txt.sigstore.json, whose signer identity is the
// release workflow at .github/workflows/release.yml running for a v* tag. A
// renamed archive, a different checksum file name, or a signature written
// somewhere else breaks every one of those installs at once, and nothing in
// this repository notices: the release itself still succeeds.
func TestReleaseAssetNames_AreAnExternalContract(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile(".goreleaser.yml")
	if err != nil {
		t.Fatal(err)
	}
	var cfg goreleaserConfig
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		t.Fatalf("parse .goreleaser.yml: %v", err)
	}

	if cfg.ProjectName != "atago" {
		t.Errorf("project_name = %q, want atago (it is the archive name prefix)", cfg.ProjectName)
	}
	if len(cfg.Builds) != 1 {
		t.Fatalf("builds has %d entries, want 1", len(cfg.Builds))
	}
	for _, goos := range []string{"linux", "darwin", "windows"} {
		if !slices.Contains(cfg.Builds[0].Goos, goos) {
			t.Errorf("builds.goos lacks %s", goos)
		}
	}
	for _, goarch := range []string{"amd64", "arm64"} {
		if !slices.Contains(cfg.Builds[0].Goarch, goarch) {
			t.Errorf("builds.goarch lacks %s", goarch)
		}
	}

	if len(cfg.Archives) != 1 {
		t.Fatalf("archives has %d entries, want 1", len(cfg.Archives))
	}
	a := cfg.Archives[0]
	// atago_<version without v>_<os>_<arch>.tar.gz, and .zip on Windows.
	if want := "{{ .ProjectName }}_{{ .Version }}_{{ .Os }}_{{ .Arch }}"; a.NameTemplate != want {
		t.Errorf("archives.name_template = %q, want %q", a.NameTemplate, want)
	}
	if !slices.Equal(a.Formats, []string{"tar.gz"}) {
		t.Errorf("archives.formats = %v, want [tar.gz]", a.Formats)
	}
	windowsZip := false
	for _, o := range a.FormatOverrides {
		if o.Goos == "windows" && slices.Equal(o.Formats, []string{"zip"}) {
			windowsZip = true
		}
	}
	if !windowsZip {
		t.Error("archives.format_overrides must keep Windows archives as zip")
	}

	if cfg.Checksum.NameTemplate != "checksums.txt" {
		t.Errorf("checksum.name_template = %q, want checksums.txt", cfg.Checksum.NameTemplate)
	}

	if len(cfg.Signs) != 1 {
		t.Fatalf("signs has %d entries, want 1", len(cfg.Signs))
	}
	s := cfg.Signs[0]
	if s.Cmd != "cosign" || s.Artifacts != "checksum" {
		t.Errorf("signs = {cmd: %q, artifacts: %q}, want cosign signing the checksum file", s.Cmd, s.Artifacts)
	}
	// ${artifact} is checksums.txt, so the bundle is checksums.txt.sigstore.json.
	if s.Signature != "${artifact}.sigstore.json" {
		t.Errorf("signs.signature = %q, want ${artifact}.sigstore.json", s.Signature)
	}
	if !slices.Contains(s.Args, "--bundle=${signature}") {
		t.Errorf("signs.args = %v, want a cosign bundle written to ${signature}", s.Args)
	}

	// The signer identity in the bundle is this workflow file on a v* tag.
	wf, err := os.ReadFile(".github/workflows/release.yml")
	if err != nil {
		t.Fatalf("the release workflow is part of the signer identity and must stay at .github/workflows/release.yml: %v", err)
	}
	var workflow struct {
		On struct {
			Push struct {
				Tags []string `yaml:"tags"`
			} `yaml:"push"`
		} `yaml:"on"`
	}
	if err := yaml.Unmarshal(wf, &workflow); err != nil {
		t.Fatalf("parse release.yml: %v", err)
	}
	if !slices.Equal(workflow.On.Push.Tags, []string{"v*"}) {
		t.Errorf("release.yml runs on tags %v, want [v*]", workflow.On.Push.Tags)
	}
	if !strings.Contains(string(wf), "dist/checksums.txt.sigstore.json") {
		t.Error("release.yml no longer attests dist/checksums.txt.sigstore.json")
	}
}
