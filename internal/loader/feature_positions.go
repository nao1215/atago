package loader

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/nao1215/atago/internal/spec"
	"github.com/nao1215/atago/internal/yaml"
)

// positionErrors appends the authored line and column to each validation
// message that names a field the document writes. A message names its field
// by the logical path the checks build (`scenario "a".steps[1].assert...`,
// `runner "box".type`, `defaults.run.cwd`), so the location is the node that
// path leads to. A message that names no written field is left as it is.
//
// s is the spec the messages were produced from: before expansion for the
// forall and matrix checks, after it for the rest. An expanded scenario is
// traced back to the scenario it came from through SourceIndex, under both
// the names the checks use for it (its name and its position in the list).
func positionErrors(errs []string, root *yaml.Node, s *spec.Spec) []string {
	positions := map[string]Position{}
	for _, p := range root.Pairs {
		switch p.Key.Value {
		case "scenarios":
			positions["scenarios"] = at(p.Value)
		case "runners":
			if p.Value == nil {
				continue
			}
			for _, r := range p.Value.Pairs {
				collectPositions(r.Value, fmt.Sprintf("runner %q", r.Key.Value), positions)
			}
		default:
			collectPositions(p.Value, p.Key.Value, positions)
		}
	}
	// Two scenarios with one name (an error reported on its own) cannot both
	// own the `scenario "name"` paths, and either choice would point one
	// scenario's error at the other, so such a name gets no name-based
	// positions.
	names := map[string]int{}
	for _, sc := range s.Scenarios {
		names[sc.Name]++
	}
	scenarios := root.Get("scenarios")
	for i, sc := range s.Scenarios {
		node := scenarios.Index(sc.SourceIndex)
		collectPositions(node, fmt.Sprintf("scenarios[%d]", i), positions)
		if sc.Name != "" && names[sc.Name] == 1 {
			collectPositions(node, fmt.Sprintf("scenario %q", sc.Name), positions)
		}
	}
	for i, msg := range errs {
		if pos, ok := subjectPosition(msg, positions); ok {
			errs[i] = withPosition(msg, pos)
		}
	}
	return errs
}

// codePrefix is the "ATG1234: " a diagnostic code puts before a message.
var codePrefix = regexp.MustCompile(`^ATG\d+: `)

// subjectPosition finds the position of the path msg is about. The checks
// start a message with the path of the field it is about, right after the
// diagnostic code, so only a path at that place counts: a path that appears
// later, such as inside a quoted value (`duplicate scenario name "version"`),
// is not the subject. Among the paths that start the message, the longest is
// the most specific.
func subjectPosition(msg string, positions map[string]Position) (Position, bool) {
	head, _, _ := strings.Cut(msg, "\n")
	head = codePrefix.ReplaceAllString(head, "")
	best := ""
	var pos Position
	for path, p := range positions {
		if p.Line == 0 || len(path) <= len(best) || !startsWithPath(head, path) {
			continue
		}
		best, pos = path, p
	}
	return pos, best != ""
}

// startsWithPath reports whether s begins with path as a whole path: path is
// followed by the end of s or by a character a key cannot continue with, so
// `version` does not start `versions ...`.
func startsWithPath(s, path string) bool {
	if !strings.HasPrefix(s, path) {
		return false
	}
	if len(s) == len(path) {
		return true
	}
	next := s[len(path)]
	isKeyChar := next == '_' || (next >= '0' && next <= '9') || (next >= 'a' && next <= 'z') || (next >= 'A' && next <= 'Z')
	return !isKeyChar
}

// withPosition puts the location at the end of the message's first line, so
// a hint on the lines below still reads as a hint.
func withPosition(msg string, pos Position) string {
	where := fmt.Sprintf(" (line %d, column %d)", pos.Line, pos.Column)
	head, rest, multi := strings.Cut(msg, "\n")
	if !multi {
		return msg + where
	}
	return head + where + "\n" + rest
}

func collectPositions(node *yaml.Node, path string, positions map[string]Position) {
	if node == nil {
		return
	}
	positions[path] = at(node)
	for _, p := range node.Pairs {
		collectPositions(p.Value, path+"."+p.Key.Value, positions)
	}
	for i, n := range node.Items {
		collectPositions(n, fmt.Sprintf("%s[%d]", path, i), positions)
	}
}
