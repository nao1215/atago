package loader

import (
	"strings"
	"testing"
)

// TestLoadBytes_ValidationErrorsCarryPosition: a semantic error names the
// line and column the author wrote, whichever check raised it — the step
// checks, the generator and matrix checks that run before expansion, the
// runner and defaults checks, and a scenario a matrix row expanded.
func TestLoadBytes_ValidationErrorsCarryPosition(t *testing.T) {
	t.Parallel()
	const head = "version: \"1\"\nsuite: {name: s}\n"
	for _, tc := range []struct {
		name, src, want, where string
	}{
		{
			name:  "regexp",
			src:   head + "scenarios:\n  - name: a\n    steps:\n      - run: {command: echo}\n      - assert:\n          stdout:\n            matches: \"[\"\n",
			want:  "not a valid regexp",
			where: "(line 9, column 22)",
		},
		{
			name:  "forall range",
			src:   head + "scenarios:\n  - name: a\n    forall:\n      vars:\n        s: {type: alpha, min: 5, max: 2}\n    steps:\n      - run: {command: echo}\n",
			want:  "greater than max",
			where: "(line 7, column 12)",
		},
		{
			name:  "matrix row",
			src:   head + "scenarios:\n  - name: a\n    matrix:\n      - {}\n    steps:\n      - run: {command: echo}\n",
			want:  "must contain at least one variable",
			where: "(line 6, column 9)",
		},
		{
			name:  "runner type",
			src:   head + "runners:\n  box:\n    type: nope\nscenarios:\n  - name: a\n    steps:\n      - run: {command: echo}\n",
			want:  "is invalid",
			where: "(line 5, column 11)",
		},
		{
			name:  "defaults",
			src:   head + "defaults:\n  run:\n    command: echo\nscenarios:\n  - name: a\n    steps:\n      - run: {command: echo}\n",
			want:  "defaults.run.command is not supported",
			where: "(line 5, column 14)",
		},
		{
			name: "after a matrix",
			src: head + "scenarios:\n  - name: m\n    matrix: [{x: 1}, {x: 2}]\n    steps:\n      - run: {command: echo}\n" +
				"  - steps:\n      - run: {command: echo}\n",
			want:  "scenarios[2].name is required",
			where: "(line 8, column 5)",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := LoadBytes("p.atago.yaml", []byte(tc.src))
			if err == nil {
				t.Fatal("LoadBytes() error = nil, want a validation error")
			}
			msg := err.Error()
			if !strings.Contains(msg, tc.want) || !strings.Contains(msg, tc.where) {
				t.Errorf("error = %q, want %q at %s", msg, tc.want, tc.where)
			}
		})
	}
}

// TestPositionErrors_FirstLineOnly: a position goes on the message's first
// line, so a hint below it still reads as a hint.
func TestPositionErrors_FirstLineOnly(t *testing.T) {
	t.Parallel()
	got := withPosition("bad thing\nhint: do this", Position{Line: 3, Column: 5})
	if got != "bad thing (line 3, column 5)\nhint: do this" {
		t.Errorf("withPosition = %q", got)
	}
}

// TestLoadBytes_PositionOnlyForTheSubject: a path inside a quoted value is not
// what the message is about, and a name two scenarios share cannot say which
// of them an error belongs to, so neither gets a position borrowed from
// somewhere else.
func TestLoadBytes_PositionOnlyForTheSubject(t *testing.T) {
	t.Parallel()
	const head = "version: \"1\"\nsuite: {name: s}\n"
	t.Run("path inside a value", func(t *testing.T) {
		t.Parallel()
		src := head + "scenarios:\n  - name: version\n    steps: [{run: {command: echo}}]\n  - name: version\n    steps: [{run: {command: echo}}]\n"
		_, err := LoadBytes("p.atago.yaml", []byte(src))
		if err == nil {
			t.Fatal("LoadBytes() error = nil, want the duplicate refused")
		}
		for line := range strings.SplitSeq(err.Error(), "\n") {
			if strings.Contains(line, `duplicate scenario name "version"`) && strings.Contains(line, "(line 1,") {
				t.Errorf("duplicate-name error points at the version key: %q", line)
			}
		}
	})
	t.Run("shared scenario name", func(t *testing.T) {
		t.Parallel()
		src := head + "scenarios:\n  - name: a\n    steps:\n      - run: {command: echo}\n      - assert: {stdout: {matches: \"[\"}}\n" +
			"  - name: a\n    steps:\n      - run: {command: echo}\n      - assert: {stdout: {matches: ok}}\n"
		_, err := LoadBytes("p.atago.yaml", []byte(src))
		if err == nil {
			t.Fatal("LoadBytes() error = nil, want the spec refused")
		}
		for line := range strings.SplitSeq(err.Error(), "\n") {
			if strings.Contains(line, "not a valid regexp") && strings.Contains(line, "(line 11,") {
				t.Errorf("the first scenario's regexp error points at the second scenario: %q", line)
			}
		}
	})
}

// TestLoadBytes_EmptyRunnersDoesNotPanic: `runners:` with no value is a null
// node, and attaching positions to the validation errors of such a document
// must not dereference it (found by FuzzLoadBytes). An otherwise valid
// document with an empty runners key still loads.
func TestLoadBytes_EmptyRunnersDoesNotPanic(t *testing.T) {
	t.Parallel()
	if _, err := LoadBytes("x.atago.yaml", []byte("runners:\n")); err == nil {
		t.Error("a document with only an empty runners key loaded without error")
	}
	valid := "version: \"1\"\nsuite: {name: s}\nrunners:\nscenarios:\n  - name: a\n    steps:\n      - run: {command: echo}\n"
	if _, err := LoadBytes("x.atago.yaml", []byte(valid)); err != nil {
		t.Errorf("valid document with an empty runners key: %v", err)
	}
}
