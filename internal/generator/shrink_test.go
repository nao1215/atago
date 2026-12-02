package generator

import (
	"reflect"
	"strconv"
	"testing"
	"testing/quick"

	"github.com/rivo/uniseg"
)

// size is the measure shrinking must strictly decrease: a string's length in
// grapheme clusters, an int's distance from its target, a bool's truth, a
// choice's position. A candidate that is not strictly smaller than its parent
// could make the shrink loop revisit a value and never stop.
func size(t *testing.T, v *Var, s string) int {
	t.Helper()
	switch v.Kind {
	case Int:
		n, err := strconv.Atoi(s)
		if err != nil {
			t.Fatalf("int candidate %q is not an integer", s)
		}
		d := n - intTarget(v)
		if d < 0 {
			d = -d
		}
		return d
	case Bool:
		if s == "true" {
			return 1
		}
		return 0
	case OneOf:
		for i, c := range v.Values {
			if c == s {
				return i
			}
		}
		t.Fatalf("one_of candidate %q is not one of %v", s, v.Values)
	case Digits, Alpha, Alphanumeric, ASCII, Unicode:
		return uniseg.GraphemeClusterCount(s)
	}
	return 0
}

// inRange reports whether a candidate stays inside the variable's own range.
func inRange(t *testing.T, v *Var, s string) bool {
	t.Helper()
	switch v.Kind {
	case Int:
		n, err := strconv.Atoi(s)
		return err == nil && n >= v.Min && n <= v.Max
	case Digits, Alpha, Alphanumeric, ASCII, Unicode:
		n := uniseg.GraphemeClusterCount(s)
		return n >= v.Min && n <= v.Max
	case Bool:
		return s == "true" || s == "false"
	case OneOf:
		for _, c := range v.Values {
			if c == s {
				return true
			}
		}
	}
	return false
}

// TestShrink_CandidatesAreSmallerAndInRange is the termination property: for
// every generated value of every kind, each candidate is strictly smaller than
// its parent and stays inside the variable's range, so the shrink loop can only
// move downward and can never hand the scenario a value its generator could not
// have produced.
func TestShrink_CandidatesAreSmallerAndInRange(t *testing.T) {
	t.Parallel()
	vars := []Var{
		{Name: "i", Kind: Int, Min: -50, Max: 50},
		{Name: "p", Kind: Int, Min: 10, Max: 90},
		{Name: "n", Kind: Int, Min: -90, Max: -10},
		{Name: "b", Kind: Bool},
		{Name: "o", Kind: OneOf, Values: []string{"json", "yaml", "text"}},
		{Name: "d", Kind: Digits, Min: 0, Max: 12},
		{Name: "a", Kind: Alpha, Min: 3, Max: 12},
		{Name: "x", Kind: ASCII, Min: 1, Max: 24},
		{Name: "u", Kind: Unicode, Min: 0, Max: 10},
	}
	prop := func(seed uint64) bool {
		for _, row := range Rows(seed, 8, vars) {
			for i := range vars {
				v := &vars[i]
				parent := row[v.Name]
				for _, c := range Candidates(v, parent) {
					if !inRange(t, v, c) {
						t.Logf("%s: candidate %q of %q is out of range [%d,%d]", v.Name, c, parent, v.Min, v.Max)
						return false
					}
					if size(t, v, c) >= size(t, v, parent) {
						t.Logf("%s: candidate %q is not smaller than %q", v.Name, c, parent)
						return false
					}
				}
			}
		}
		return true
	}
	if err := quick.Check(prop, &quick.Config{MaxCount: 200, Rand: nil}); err != nil {
		t.Fatal(err)
	}
}

// TestShrink_CandidateOrder pins the order the issue describes, because the
// loop keeps the FIRST candidate that still fails: the smallest jump first.
func TestShrink_CandidateOrder(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		v     Var
		value string
		want  []string
	}{
		{name: "string tries the minimum length, the halves, then each removal", v: Var{Kind: Alpha, Min: 0, Max: 8}, value: "abcd",
			want: []string{"", "ab", "cd", "bcd", "acd", "abd", "abc"}},
		{name: "string with a minimum length keeps it", v: Var{Kind: Alpha, Min: 2, Max: 8}, value: "abcd",
			want: []string{"ab", "cd", "bcd", "acd", "abd", "abc"}},
		{name: "string at its minimum length has nothing smaller", v: Var{Kind: Alpha, Min: 3, Max: 8}, value: "abc", want: nil},
		{name: "duplicate candidates are dropped", v: Var{Kind: Alpha, Min: 0, Max: 8}, value: "aa",
			want: []string{"", "a"}},
		{name: "unicode removes whole grapheme clusters", v: Var{Kind: Unicode, Min: 0, Max: 8}, value: "éx",
			want: []string{"", "é", "x"}},
		{name: "int moves toward zero by halves", v: Var{Kind: Int, Min: -100, Max: 100}, value: "40",
			want: []string{"0", "20", "30", "35", "38", "39"}},
		{name: "negative int moves toward zero", v: Var{Kind: Int, Min: -100, Max: 100}, value: "-8",
			want: []string{"0", "-4", "-6", "-7"}},
		{name: "int without zero in range moves toward min", v: Var{Kind: Int, Min: 10, Max: 100}, value: "14",
			want: []string{"10", "12", "13"}},
		{name: "int range below zero moves toward max", v: Var{Kind: Int, Min: -100, Max: -10}, value: "-14",
			want: []string{"-10", "-12", "-13"}},
		{name: "int at its target has nothing smaller", v: Var{Kind: Int, Min: 0, Max: 9}, value: "0", want: nil},
		{name: "true shrinks to false", v: Var{Kind: Bool}, value: "true", want: []string{"false"}},
		{name: "false is already the smallest", v: Var{Kind: Bool}, value: "false", want: nil},
		{name: "one_of tries the earlier choices", v: Var{Kind: OneOf, Values: []string{"a", "b", "c"}}, value: "c",
			want: []string{"a", "b"}},
		{name: "an int example outside the range only offers in-range candidates", v: Var{Kind: Int, Min: 0, Max: 10}, value: "1000",
			want: []string{"0"}},
		{name: "a value that is not an int has no candidates", v: Var{Kind: Int, Min: 0, Max: 10}, value: "x", want: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := Candidates(&tt.v, tt.value)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Candidates(%q) = %q, want %q", tt.value, got, tt.want)
			}
		})
	}
}

// TestShrink_Deterministic: candidates come from the failing value alone, so
// two calls agree and a shrink reproduces on every machine.
func TestShrink_Deterministic(t *testing.T) {
	t.Parallel()
	v := Var{Kind: ASCII, Min: 0, Max: 24}
	value := "a!b c~d"
	if !reflect.DeepEqual(Candidates(&v, value), Candidates(&v, value)) {
		t.Fatal("two calls returned different candidates")
	}
}
