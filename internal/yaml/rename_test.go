package yaml

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

type RenameInner struct {
	Contains string `yaml:"contains,omitempty"`
}

type RenameOuter struct {
	RenameInner `yaml:",inline"`

	Path string `yaml:"path"`
}

// These tests declare renames on types of their own, so they cannot collide
// with a rename atago declares; they still must not run in parallel with each
// other, since the table is process-wide.

func TestRenameKey_OldSpellingDecodesIntoTheSameField(t *testing.T) {
	t.Cleanup(RenameKey(reflect.TypeFor[RenameInner](), "includes", "contains"))

	f, err := Parse([]byte("includes: hello\n"))
	if err != nil {
		t.Fatal(err)
	}
	var got RenameInner
	if err := Decode(f.First(), &got, true); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if got.Contains != "hello" {
		t.Errorf("Contains = %q, want %q", got.Contains, "hello")
	}
	keys := RenamedKeys(f.First())
	if len(keys) != 1 || keys[0].Value != "includes" || keys[0].RenamedTo != "contains" || keys[0].Line != 1 || keys[0].Col != 1 {
		t.Errorf("RenamedKeys = %+v, want one includes -> contains at 1:1", keys)
	}
}

func TestRenameKey_AppliesWhereTheTypeIsInlined(t *testing.T) {
	t.Cleanup(RenameKey(reflect.TypeFor[RenameInner](), "includes", "contains"))

	f, err := Parse([]byte("path: a\nincludes: x\n"))
	if err != nil {
		t.Fatal(err)
	}
	var got RenameOuter
	if err := Decode(f.First(), &got, true); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if got.Contains != "x" || got.Path != "a" {
		t.Errorf("got %+v", got)
	}
}

func TestRenameKey_CurrentSpellingIsNotMarked(t *testing.T) {
	t.Cleanup(RenameKey(reflect.TypeFor[RenameInner](), "includes", "contains"))

	f, err := Parse([]byte("contains: x\n"))
	if err != nil {
		t.Fatal(err)
	}
	var got RenameInner
	if err := Decode(f.First(), &got, true); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if keys := RenamedKeys(f.First()); len(keys) != 0 {
		t.Errorf("RenamedKeys = %+v, want none", keys)
	}
}

func TestRenameKey_BothSpellingsIsAConflict(t *testing.T) {
	t.Cleanup(RenameKey(reflect.TypeFor[RenameInner](), "includes", "contains"))

	for _, doc := range []string{"contains: a\nincludes: b\n", "includes: b\ncontains: a\n"} {
		f, err := Parse([]byte(doc))
		if err != nil {
			t.Fatal(err)
		}
		var got RenameInner
		err = Decode(f.First(), &got, true)
		var ye *Error
		if !errors.As(err, &ye) || !ye.Conflict {
			t.Fatalf("%q: err = %v, want a conflict error", doc, err)
		}
		if !strings.Contains(ye.Msg, `"includes" is the deprecated spelling of "contains"`) {
			t.Errorf("%q: message %q does not name which key is deprecated", doc, ye.Msg)
		}
		if ye.Line != 2 {
			t.Errorf("%q: error at line %d, want the second key's line 2", doc, ye.Line)
		}
	}
}

func TestRenameKey_UndoRestoresUnknownKey(t *testing.T) {
	undo := RenameKey(reflect.TypeFor[RenameInner](), "includes", "contains")
	undo()

	f, err := Parse([]byte("includes: x\n"))
	if err != nil {
		t.Fatal(err)
	}
	var got RenameInner
	err = Decode(f.First(), &got, true)
	var ye *Error
	if !errors.As(err, &ye) || ye.Key != "includes" {
		t.Fatalf("err = %v, want unknown field includes", err)
	}
}

func TestRenamedKeys_AnAliasedKeyIsReportedOnce(t *testing.T) {
	t.Cleanup(RenameKey(reflect.TypeFor[RenameInner](), "includes", "contains"))

	src := "a: &m {includes: x}\nb: *m\nc:\n  <<: *m\n"
	f, err := Parse([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]RenameInner
	if err := Decode(f.First(), &got, true); err != nil {
		t.Fatalf("decode: %v", err)
	}
	for k, v := range got {
		if v.Contains != "x" {
			t.Errorf("%s.Contains = %q, want x", k, v.Contains)
		}
	}
	if keys := RenamedKeys(f.First()); len(keys) != 1 {
		t.Errorf("RenamedKeys = %d keys, want the one written on line 1", len(keys))
	}
}

func TestRenameKey_RefusesAMisdeclaration(t *testing.T) {
	cases := map[string]func(){
		"no such current key": func() { RenameKey(reflect.TypeFor[RenameInner](), "x", "nope") },
		"old is still a field": func() {
			RenameKey(reflect.TypeFor[RenameOuter](), "path", "contains")
		},
		"not a struct": func() { RenameKey(reflect.TypeFor[string](), "a", "b") },
	}
	for name, call := range cases {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("RenameKey did not panic")
				}
			}()
			call()
		})
	}
}
