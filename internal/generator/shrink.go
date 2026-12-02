package generator

import (
	"strconv"
	"strings"

	"github.com/rivo/uniseg"
)

// Candidates returns the values a failing value shrinks to, smallest jump
// first. The shrink loop keeps the first candidate that still fails the same
// way, so the order is the strategy: the most aggressive cut is tried before
// the gentle ones.
//
// Every candidate is derived from value alone (no draw from the stream, no
// clock), stays inside the variable's own range, and is strictly smaller than
// value by the kind's measure: fewer grapheme clusters for a string, a shorter
// distance to the int target, false for a bool, an earlier position for a
// choice. That last property is what makes the loop terminate.
func Candidates(v *Var, value string) []string {
	switch v.Kind {
	case Int:
		return intCandidates(v, value)
	case Bool:
		if value == "true" {
			return []string{"false"}
		}
		return nil
	case OneOf:
		for i, c := range v.Values {
			if c == value {
				return append([]string(nil), v.Values[:i]...)
			}
		}
		return nil
	case Digits, Alpha, Alphanumeric, ASCII, Unicode:
		return textCandidates(v, value)
	}
	return nil
}

// intTarget is where an int shrinks to: zero when the range holds it,
// otherwise the bound nearest to zero.
func intTarget(v *Var) int {
	switch {
	case v.Min > 0:
		return v.Min
	case v.Max < 0:
		return v.Max
	default:
		return 0
	}
}

// intCandidates jumps to the target first and then halves the remaining
// distance, ending one step away from value.
func intCandidates(v *Var, value string) []string {
	n, err := strconv.Atoi(value)
	if err != nil {
		return nil
	}
	target := intTarget(v)
	var out []string
	for d := n - target; d != 0; d /= 2 {
		c := n - d
		if c >= v.Min && c <= v.Max {
			out = append(out, strconv.Itoa(c))
		}
	}
	return out
}

// textCandidates cuts a string: to its minimum length, to each half, then by
// one cluster at a time. It works on grapheme clusters so a cut never leaves a
// combining mark without its base or half of a flag.
func textCandidates(v *Var, value string) []string {
	clusters := graphemes(value)
	n := len(clusters)
	seen := map[string]bool{value: true}
	var out []string
	add := func(parts []string) {
		if len(parts) < v.Min || len(parts) >= n || len(parts) > v.Max {
			return
		}
		s := strings.Join(parts, "")
		if seen[s] {
			return
		}
		seen[s] = true
		out = append(out, s)
	}
	if v.Min < n {
		add(clusters[:v.Min])
	}
	add(clusters[:n/2])
	add(clusters[n/2:])
	for i := range clusters {
		rest := make([]string, 0, n-1)
		rest = append(rest, clusters[:i]...)
		add(append(rest, clusters[i+1:]...))
	}
	return out
}

func graphemes(s string) []string {
	var out []string
	g := uniseg.NewGraphemes(s)
	for g.Next() {
		out = append(out, g.Str())
	}
	return out
}
