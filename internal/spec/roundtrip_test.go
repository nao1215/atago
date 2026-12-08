package spec

import (
	"math/rand"
	"reflect"
	"strings"
	"testing"
	"testing/quick"

	"github.com/nao1215/atago/internal/yaml"
)

// Three spec fields decode several authoring shapes through a custom
// UnmarshalYAML (a scalar or one of a few mappings). Marshaling them back must
// emit a shape the same unmarshaler accepts, or a loaded spec cannot be written
// out and re-read — the round-trip a future canonicalizer/formatter would rely
// on. These tests pin that marshal/unmarshal symmetry per type; the default
// struct marshal breaks it (it writes fields like `equals`/`inline`/`text` the
// unmarshaler rejects or silently drops).

func TestExitCode_YAMLRoundTrip(t *testing.T) {
	t.Parallel()
	cases := map[string]ExitCode{
		"equals zero":     {Equals: intp(0)},
		"equals nonzero":  {Equals: intp(2)},
		"equals negative": {Equals: intp(-1)},
		"not":             {Not: intp(1)},
		"in pair":         {In: []int{0, 2}},
		"in single":       {In: []int{127}},
	}
	for name, in := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got := marshalReload(t, in)
			if !reflect.DeepEqual(in, got) {
				t.Errorf("exit_code round-trip:\n in  = %+v\n got = %+v", in, got)
			}
		})
	}
}

// TestExitCode_YAMLRoundTrip_Property fuzzes the integer forms with a fixed seed:
// any equals/not/in built from arbitrary ints must survive marshal→unmarshal.
func TestExitCode_YAMLRoundTrip_Property(t *testing.T) {
	t.Parallel()
	f := func(n int, form uint8) bool {
		var in ExitCode
		switch form % 3 {
		case 0:
			in.Equals = &n
		case 1:
			in.Not = &n
		default:
			in.In = []int{n, n + 1}
		}
		return reflect.DeepEqual(in, marshalReloadNoT(in))
	}
	if err := quick.Check(f, &quick.Config{MaxCount: 500, Rand: rand.New(rand.NewSource(1))}); err != nil {
		t.Error(err)
	}
}

func TestStdin_YAMLRoundTrip(t *testing.T) {
	t.Parallel()
	cases := map[string]Stdin{
		"inline plain":    {Inline: "hello"},
		"inline empty":    {Inline: ""},
		"inline unicode":  {Inline: "日本語 \t emoji 💥 line1\nline2"},
		"inline yamlmeta": {Inline: "- : # * & [x]"},
		"file":            {File: "input.txt", mapped: true},
		"base64":          {Base64: "aGVsbG8=", mapped: true},
	}
	for name, in := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got := marshalReload(t, in)
			if !reflect.DeepEqual(in, got) {
				t.Errorf("stdin round-trip:\n in  = %+v\n got = %+v", in, got)
			}
		})
	}
}

func TestPTYSend_YAMLRoundTrip(t *testing.T) {
	t.Parallel()
	// A lone carriage return is deliberately not exercised: YAML normalizes bare
	// CRs in scalars, so no marshaler could round-trip one — that key press is
	// authored as {key: enter}, which is covered below.
	cases := map[string]PTYSend{
		"text plain":     {Text: strp("yes")},
		"text empty":     {Text: strp("")},
		"text multiline": {Text: strp("line1\nline2")},
		"text escape":    {Text: strp("\x01\x1b[A")},
		"key enter":      {Key: "enter"},
		"key ctrl-c":     {Key: "ctrl-c"},
		"key times":      {Key: "left", Times: 16},
		"key times one":  {Key: "left", Times: 1},
	}
	for name, in := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got := marshalReload(t, in)
			if !reflect.DeepEqual(in, got) {
				t.Errorf("send round-trip:\n in  = %+v\n got = %+v", in, got)
			}
		})
	}
}

// TestPTYSend_YAMLRoundTrip_EveryKey walks the WHOLE named-key vocabulary
// through marshal-and-reload, so a key whose name YAML would mangle (the
// punctuation aliases `ctrl-[`, `ctrl-\`, `ctrl-@`, and anything a later family
// adds) cannot be introduced silently. `atago record --pty` writes these
// mappings, so a name that does not survive a round trip would produce a
// recording atago itself cannot reload.
func TestPTYSend_YAMLRoundTrip_EveryKey(t *testing.T) {
	t.Parallel()
	for name := range ptyKeySequences {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			in := PTYSend{Key: name}
			got := marshalReload(t, in)
			if !reflect.DeepEqual(in, got) {
				t.Errorf("send round-trip:\n in  = %+v\n got = %+v", in, got)
			}
		})
	}
}

// TestJSONAssert_YAMLRoundTrip covers the pair `equals: null` and no `equals`
// key at all (#309). The default struct marshal drops a null `equals` (omitempty
// cannot see the difference between "null" and "unset"), which would rewrite a
// null assertion as a matcher-less check the loader then rejects.
func TestJSONAssert_YAMLRoundTrip(t *testing.T) {
	t.Parallel()
	cases := map[string]JSONAssert{
		"equals null":   {Path: "$.v", EqualsSet: true},
		"equals string": {Path: "$.v", Equals: "x"},
		"equals number": {Path: "$.v", Equals: int64(2)},
		"equals bool":   {Path: "$.v", Equals: true},
		"equals empty":  {Path: "$.v", Equals: ""},
		"matches":       {Path: "$.v", Matches: strp("^a")},
		"length":        {Path: "$.v", Length: intp(0)},
		"gt":            {Path: "$.v", Gt: float64p(1.5)},
		"lte":           {Path: "$.v", Lte: float64p(-2)},
		"no matcher":    {Path: "$.v"}, // invalid, but must not gain one on the way out
	}
	for name, in := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			want := in
			// A non-nil value implies the key: HasEquals reports both the same
			// way, so a reloaded check carries the flag its YAML shows.
			want.EqualsSet = in.HasEquals()
			got := marshalReload(t, in)
			// A reloaded check also remembers the digits it was written with
			// (boundText); a check built in Go has none to compare.
			got.boundText = [4]string{}
			if !reflect.DeepEqual(want, got) {
				t.Errorf("json check round-trip:\n in  = %+v\n got = %+v", want, got)
			}
			if got.HasEquals() != in.HasEquals() {
				t.Errorf("HasEquals() = %v, want %v", got.HasEquals(), in.HasEquals())
			}
		})
	}
}

// TestJSONAssert_MarshalSpellsNull pins the emitted text, not just the reload:
// the whole point is that the written spec says `equals: null` where an absent
// matcher writes nothing.
func TestJSONAssert_MarshalSpellsNull(t *testing.T) {
	t.Parallel()
	b, err := yaml.Marshal(JSONAssert{Path: "$.v", EqualsSet: true})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if got := string(b); !strings.Contains(got, "equals: null") {
		t.Errorf("marshaled = %q, want it to spell equals: null", got)
	}
	b, err = yaml.Marshal(JSONAssert{Path: "$.v"})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if got := string(b); strings.Contains(got, "equals") {
		t.Errorf("marshaled = %q, want no equals key at all", got)
	}
}

// marshalReload marshals v to YAML and decodes it back into a fresh T, failing
// the test on any encode/decode error. It is how each round-trip case checks
// that a value survives a write-then-read cycle.
func marshalReload[T any](t *testing.T, v T) T {
	t.Helper()
	b, err := yaml.Marshal(v)
	if err != nil {
		t.Fatalf("marshal %+v: %v", v, err)
	}
	var got T
	if err := yaml.Unmarshal(b, &got); err != nil {
		t.Fatalf("reload %q: %v", b, err)
	}
	return got
}

// marshalReloadNoT is the property-test variant: it returns the zero value on
// any error so quick.Check reports the offending input via a false result.
func marshalReloadNoT[T any](v T) T {
	var got T
	b, err := yaml.Marshal(v)
	if err != nil {
		return got
	}
	_ = yaml.Unmarshal(b, &got)
	return got
}

// TestPTYExec_YAMLRoundTrip pins both authored shapes of a mid-session host
// command (#380): the scalar form stays scalar, and a mapping keeps every knob
// it carried. `atago explain` and the doc generator both re-marshal specs, so a
// form that does not survive the trip would silently change what a session runs.
func TestPTYExec_YAMLRoundTrip(t *testing.T) {
	t.Parallel()
	yes := true
	cases := map[string]PTYExec{
		"scalar":            {Command: "touch marker.txt"},
		"mapping with all":  {Command: "echo hi >> log", Shell: &yes, Timeout: "30s"},
		"mapping with some": {Command: "git commit --allow-empty -m x", Timeout: "5s"},
	}
	for name, in := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got := marshalReload(t, in)
			if got.Command != in.Command || got.Timeout != in.Timeout {
				t.Errorf("exec round-trip:\n in  = %+v\n got = %+v", in, got)
			}
			if (got.Shell == nil) != (in.Shell == nil) || (in.Shell != nil && *got.Shell != *in.Shell) {
				t.Errorf("shell round-trip: in=%v got=%v", in.Shell, got.Shell)
			}
		})
	}
}

// TestGenerator_YAMLRoundTrip pins both authored shapes of a forall generator
// (#656): the scalar kind name stays a scalar, and a mapping keeps its range or
// its choices. `atago explain` and the doc generator re-marshal specs, so a
// generator that did not survive the trip would describe a spec nobody wrote —
// and the default struct marshal breaks it, writing a `type: ""` that the
// unmarshaler then reads back as a kind nobody named.
func TestGenerator_YAMLRoundTrip(t *testing.T) {
	t.Parallel()
	zero, eight := 0, 8
	cases := map[string]Generator{
		"scalar kind":    {Type: "ascii"},
		"range":          {Type: "int", Min: &zero, Max: &eight},
		"min only":       {Type: "alpha", Min: &zero},
		"choices":        {OneOf: []string{"json", "yaml"}},
		"examples":       {Type: "ascii", Examples: []string{"", "--"}},
		"choice numbers": {OneOf: []string{"007", "1.20"}},
	}
	for name, in := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got := marshalReload(t, in)
			if !reflect.DeepEqual(in, got) {
				t.Errorf("generator round-trip:\n in  = %+v\n got = %+v", in, got)
			}
		})
	}
}

// TestJSONAssert_BoundDigitsSurviveRoundTrip pins the S3 fix through a write:
// a bound beyond 2^53 is marshaled with the digits it was read with, not as
// its float, so a written spec still compares against the same number.
func TestJSONAssert_BoundDigitsSurviveRoundTrip(t *testing.T) {
	t.Parallel()
	var in JSONAssert
	if err := yaml.Unmarshal([]byte("path: $.n\ngte: 9007199254740993\nlt: 0.1\n"), &in); err != nil {
		t.Fatal(err)
	}
	got := marshalReload(t, in)
	var texts []string
	for _, b := range got.Bounds() {
		texts = append(texts, b.String())
	}
	if want := []string{"0.1", "9007199254740993"}; !reflect.DeepEqual(texts, want) {
		t.Fatalf("bounds after round trip = %v, want %v", texts, want)
	}
}

// TestJSONPayload_NullIsKept is a regression: `json: null` on an http step or
// a mock route decoded like an omitted key, so the request went out, and the
// route answered, with no body instead of the JSON document null. The key's
// presence is recorded, and a marshal writes it back.
func TestJSONPayload_NullIsKept(t *testing.T) {
	t.Parallel()
	var h HTTP
	if err := yaml.Unmarshal([]byte("method: POST\npath: /x\njson: null\n"), &h); err != nil {
		t.Fatal(err)
	}
	if !h.HasJSON() {
		t.Error("http json: null decoded as no payload")
	}
	var none HTTP
	if err := yaml.Unmarshal([]byte("method: GET\npath: /x\n"), &none); err != nil {
		t.Fatal(err)
	}
	if none.HasJSON() {
		t.Error("an http step without json reports a json payload")
	}
	if got := marshalReload(t, h); !got.HasJSON() {
		t.Error("http json: null did not survive a marshal and reload")
	}

	var rt MockRoute
	if err := yaml.Unmarshal([]byte("method: GET\npath: /x\njson: null\n"), &rt); err != nil {
		t.Fatal(err)
	}
	if !rt.HasJSON() {
		t.Error("mock route json: null decoded as no payload")
	}
	if got := marshalReload(t, rt); !got.HasJSON() {
		t.Error("mock route json: null did not survive a marshal and reload")
	}
	// Strictness survives the custom decode: an unknown key is still an error.
	if err := yaml.Unmarshal([]byte("method: GET\npath: /x\nbogus: 1\n"), &HTTP{}); err == nil {
		t.Error("an unknown http key was accepted")
	}
}
