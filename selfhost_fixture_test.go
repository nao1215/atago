package main

import (
	"strings"
	"testing"

	"github.com/nao1215/atago/internal/loader"
	"github.com/nao1215/atago/internal/spec"
	"github.com/nao1215/atago/internal/store"
	"github.com/nao1215/atago/internal/yaml"
)

// Fixture contents are expanded before the inner YAML is parsed. Executable
// paths must survive that second parse without becoming YAML escape sequences.
func TestLiveFeatureFixturesPreserveExecutablePaths(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"json_lines", "json_lines_pages", "screen_image_regions", "screen_geometry", "pty_repeat", "terminal_images", "peak_rss", "step_timing", "duration_variables", "observing_proxy"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			outer, err := loader.Load("test/e2e/atago/" + name + ".atago.yaml")
			if err != nil {
				t.Fatal(err)
			}
			for _, executable := range []string{
				`C:\Users\RUNNER~1\AppData\Local\Temp\atago.exe`,
				`C:\Users\O'Neil\build #1\atago.exe`,
				`/tmp/build "quoted" and 'single'/atago`,
			} {
				st := store.New()
				st.Set(store.BuiltinAtago, executable)
				for _, scenario := range outer.Scenarios {
					for _, step := range scenario.Steps {
						checkFixtureExecutablePath(t, step.Fixture, st, executable)
					}
				}
			}
		})
	}
}

func checkFixtureExecutablePath(t *testing.T, fixture *spec.Fixture, st *store.Store, executable string) {
	t.Helper()
	if fixture == nil || !strings.HasSuffix(fixture.File, ".atago.yaml") {
		return
	}
	content := spec.WalkFixtureStrings(fixture, st.Expand).Content
	doc, err := yaml.Parse([]byte(content))
	if err != nil {
		t.Fatalf("fixture %s with executable %q: %v", fixture.File, executable, err)
	}
	// Some fixtures intentionally fail semantic validation; decode only.
	var inner spec.Spec
	if err := yaml.Decode(doc.First(), &inner, true); err != nil {
		t.Fatalf("fixture %s: %v", fixture.File, err)
	}
	if !strings.Contains(fixture.Content, "${atago} version") {
		return
	}
	found := false
	for _, sc := range inner.Scenarios {
		for _, innerStep := range sc.Steps {
			if innerStep.Run != nil && innerStep.Run.Command == executable+" version" {
				found = true
			}
		}
	}
	if !found {
		t.Fatalf("fixture %s did not preserve executable %q", fixture.File, executable)
	}
}
