package spec

import (
	"cmp"
	"fmt"
	"reflect"
	"slices"
	"sync"

	"github.com/nao1215/atago/internal/diag"
	"github.com/nao1215/atago/internal/yaml"
)

// DeprecationPolicy is the promise atago makes about a deprecated key, in the
// words every surface that lists one repeats: the schema, `atago explain`, and
// the reference docs.
const DeprecationPolicy = "A deprecated key keeps working, with the same meaning, at least until atago v1.0.0. Using one prints a warning (ATG2109) and never changes a result or an exit code."

// DeprecatedKey is a spec key that has been renamed. The old spelling still
// reads into the same field, so a spec written before the rename runs exactly
// as it did, and the loader reports each place it is used so the author can
// move to the new one.
type DeprecatedKey struct {
	// Owner is the struct the key belongs to. The rename applies wherever that
	// struct is decoded, including where another struct inlines it.
	Owner reflect.Type
	// Def is the JSON Schema definition the key is a property of
	// (`$defs/<Def>`), which is also the section the reference docs list it in.
	Def string
	// Old is the deprecated spelling; New is the key that replaces it.
	Old, New string
	// Since is the atago version that deprecated the key.
	Since string
}

// deprecatedKeys is every key atago has deprecated. A rename adds an entry
// here and nowhere else in Go: the decoder, the loader's warning, `atago
// explain`, and the drift tests over the schema and the docs all read it. An
// entry is not removed before v1.0.0 (see DeprecationPolicy).
var deprecatedKeys = []DeprecatedKey{
	// The file a fixture writes is named by path, as on the file, dir, and
	// image assertions and the http step.
	{Owner: reflect.TypeFor[Fixture](), Def: "fixture", Old: "file", New: "path", Since: "v0.31.0"},
}

var (
	deprecatedMu sync.RWMutex
	// registered is deprecatedKeys plus whatever a test declared on top. The
	// renames are declared to the decoder as the package initializes, before
	// anything can decode a spec.
	registered = declareRenames(deprecatedKeys)
)

// declareRenames hands each deprecated key to the decoder and returns the list
// it declared.
func declareRenames(keys []DeprecatedKey) []DeprecatedKey {
	for _, d := range keys {
		mustBeComplete(d)
		yaml.RenameKey(d.Owner, d.Old, d.New)
	}
	return slices.Clone(keys)
}

// mustBeComplete refuses a declaration with a field left empty: every surface
// that lists a deprecated key needs all of them.
func mustBeComplete(d DeprecatedKey) {
	if d.Owner == nil || d.Def == "" || d.Old == "" || d.New == "" || d.Since == "" {
		panic(fmt.Sprintf("spec: deprecated key %+v leaves a field empty", d))
	}
}

// RegisterDeprecatedKey declares a deprecated key and returns the function
// that withdraws it. atago's own renames are declared once from
// deprecatedKeys; a test uses it to declare a fixture rename and withdraws it
// when it is done.
func RegisterDeprecatedKey(d DeprecatedKey) (undo func()) {
	mustBeComplete(d)
	undoRename := yaml.RenameKey(d.Owner, d.Old, d.New)
	deprecatedMu.Lock()
	registered = append(registered, d)
	deprecatedMu.Unlock()
	return func() {
		undoRename()
		deprecatedMu.Lock()
		defer deprecatedMu.Unlock()
		for i, r := range registered {
			if r.Owner == d.Owner && r.Old == d.Old {
				registered = slices.Delete(registered, i, i+1)
				return
			}
		}
	}
}

// DeprecatedKeys returns every deprecated key, ordered by definition and then
// by the deprecated spelling, for the surfaces that list them.
func DeprecatedKeys() []DeprecatedKey {
	deprecatedMu.RLock()
	out := slices.Clone(registered)
	deprecatedMu.RUnlock()
	slices.SortFunc(out, func(a, b DeprecatedKey) int {
		return cmp.Or(cmp.Compare(a.Def, b.Def), cmp.Compare(a.Old, b.Old))
	})
	return out
}

// DeprecatedMeaning is a key that keeps its name and changes what it does at
// v1.0.0. Until then it works as it always did, and each use warns (ATG2109)
// and names the key that keeps today's meaning, so a spec can move before the
// meaning does.
type DeprecatedMeaning struct {
	// Def is the JSON Schema definition the key is a property of, and Parent
	// the YAML key the definition is written under (`file:` for $defs/file).
	Def, Parent string
	// Key is the key whose meaning moves; Use is the key that keeps the
	// meaning Key has today.
	Key, Use string
	// Now is what Key does today and Later what it does from v1.0.0, each
	// written to finish "compares".
	Now, Later string
	// Since is the atago version that started the warning.
	Since string
}

// deprecatedMeanings is every key whose meaning moves at v1.0.0.
var deprecatedMeanings = []DeprecatedMeaning{
	// equals on stdout/stderr/body ignores CRLF and one trailing newline; on a
	// file it compared bytes. One key, one meaning: equals normalizes
	// everywhere and equals_bytes is the byte-exact comparison everywhere.
	{
		Def: "file", Parent: "file", Key: "equals", Use: "equals_bytes",
		Now:   "the bytes exactly",
		Later: "with CRLF read as LF and one trailing newline ignored, as on stdout",
		Since: "v0.31.0",
	},
	{
		Def: "file", Parent: "file", Key: "not_equals", Use: "not_equals_bytes",
		Now:   "the bytes exactly",
		Later: "with CRLF read as LF and one trailing newline ignored, as on stdout, so content that differs only in line endings counts as equal and not_equals fails where it passed before",
		Since: "v0.31.0",
	},
}

// DeprecatedMeanings returns every key whose meaning moves at v1.0.0.
func DeprecatedMeanings() []DeprecatedMeaning { return slices.Clone(deprecatedMeanings) }

// Message is the warning for a use of the key, without the position and code.
func (m DeprecatedMeaning) Message() string {
	return fmt.Sprintf("%q on %s compares %s; write %q to keep that comparison (from v1.0.0, %q compares %s)", m.Key, m.Parent, m.Now, m.Use, m.Key, m.Later)
}

// DeprecatedValue is a value a key accepts with a meaning nothing else in the
// spec gives it. It keeps working, with the same meaning, at least until
// v1.0.0; each place it is written warns (ATG2109) and names the form that
// says the same thing.
type DeprecatedValue struct {
	// Def is the JSON Schema definition the key is a property of, and Key
	// the key the value is written under.
	Def, Key string
	// Scalar is the scalar the value decodes from, Value the value as the
	// docs and the warning write it, and Means what it does.
	Scalar, Value, Means string
	// Use is the form that does the same and says so.
	Use string
	// Since is the atago version that started the warning.
	Since string
}

// deprecatedValues is every deprecated value.
var deprecatedValues = []DeprecatedValue{
	// An empty send transmits Ctrl-D: the absence of text standing for a
	// control key. {key: ctrl-d} sends the same byte and says which key.
	{
		Def: "pty", Key: "send", Scalar: "", Value: `""`,
		Means: "sends Ctrl-D (0x04, end of input)",
		Use:   "{key: ctrl-d}",
		Since: "v0.33.0",
	},
}

// DeprecatedValues returns every deprecated value.
func DeprecatedValues() []DeprecatedValue { return slices.Clone(deprecatedValues) }

// Message is the warning for a use of the value, without the position and
// code.
func (v DeprecatedValue) Message() string {
	return fmt.Sprintf("%s: %s %s; write %s: %s, which does the same (the old form keeps working until at least v1.0.0)", v.Key, v.Value, v.Means, v.Key, v.Use)
}

// DeprecatedUse is one place a spec writes a deprecated key, or another
// warning the loader found at a position in the spec.
type DeprecatedUse struct {
	// Code is the warning's diagnostic, set by the loader that found the use.
	Code diag.Code
	// File is the file the key is written in: the spec, or the directory
	// manifest (atago.project.yaml) that applies to it.
	File string
	// Line and Col locate the key in File, counted from 1.
	Line, Col int
	// Old is the spelling written; New is the key that replaces it.
	Old, New string
	// Note, when set, is the whole warning: a use that is not a plain rename
	// (a key whose meaning moves, a matcher that cannot say much).
	Note string
}

// Message is the warning for this use, without the file position and the
// diagnostic code the caller adds.
func (u DeprecatedUse) Message() string {
	if u.Note != "" {
		return u.Note
	}
	return fmt.Sprintf("%q is deprecated; use %q instead (the old key keeps working until at least v1.0.0)", u.Old, u.New)
}
