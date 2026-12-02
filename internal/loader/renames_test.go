package loader

import (
	"reflect"
	"strings"
	"testing"

	"github.com/nao1215/atago/internal/spec"
)

// renameCases has one spec per key atago has deprecated, written with %s
// where the key goes. TestLoad_EveryRenameReadsAsItsReplacement fails when a
// key is deprecated without a case here.
var renameCases = map[string]string{
	"fixture.file": "fixture: {%s: in.txt, content: hi}",
}

// TestLoad_EveryRenameReadsAsItsReplacement holds each real rename to its
// promise: the old spelling loads to exactly the spec the new one does,
// records where it was used, and writing both is refused with ATG2103.
func TestLoad_EveryRenameReadsAsItsReplacement(t *testing.T) {
	t.Parallel()
	for _, d := range spec.DeprecatedKeys() {
		name := d.Def + "." + d.Old
		step, ok := renameCases[name]
		if !ok {
			t.Errorf("%s is deprecated but renameCases has no spec for it", name)
			continue
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			load := func(key string) (*spec.Spec, error) {
				return LoadBytes("r.atago.yaml", []byte(specSteps(strings.Replace(step, "%s", key, 1))))
			}
			old, err := load(d.Old)
			if err != nil {
				t.Fatalf("old spelling: %v", err)
			}
			cur, err := load(d.New)
			if err != nil {
				t.Fatalf("new spelling: %v", err)
			}
			if len(old.Deprecations) != 1 || old.Deprecations[0].Old != d.Old || old.Deprecations[0].New != d.New {
				t.Errorf("Deprecations = %+v", old.Deprecations)
			}
			if len(cur.Deprecations) != 0 {
				t.Errorf("the new spelling warned: %+v", cur.Deprecations)
			}
			old.Deprecations = nil
			if !reflect.DeepEqual(old, cur) {
				t.Error("the old spelling loaded to a different spec")
			}
			if _, err := load(d.New + ": x, " + d.Old); err == nil || !strings.Contains(err.Error(), "ATG2103") {
				t.Errorf("both spellings: err = %v, want ATG2103", err)
			}
		})
	}
}
