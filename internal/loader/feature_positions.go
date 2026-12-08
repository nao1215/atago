package loader

import (
	"fmt"
	"strings"

	"github.com/nao1215/atago/internal/spec"
	"github.com/nao1215/atago/internal/yaml"
)

// positionErrors appends the authored line and column to each validation
// message that names a field the document writes. A message names its field
// by the logical path the checks build (`scenario "a".steps[1].assert...`,
// `runner "box".type`, `defaults.run.cwd`), so the location is the node that
// path leads to. The path that starts earliest in the message is its subject;
// among paths starting there, the longest is the most specific. A message
// that names no written field is left as it is.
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
			for _, r := range p.Value.Pairs {
				collectPositions(r.Value, fmt.Sprintf("runner %q", r.Key.Value), positions)
			}
		default:
			collectPositions(p.Value, p.Key.Value, positions)
		}
	}
	scenarios := root.Get("scenarios")
	for i, sc := range s.Scenarios {
		node := scenarios.Index(sc.SourceIndex)
		collectPositions(node, fmt.Sprintf("scenarios[%d]", i), positions)
		if sc.Name != "" {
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

// subjectPosition finds the position of the path msg is about.
func subjectPosition(msg string, positions map[string]Position) (Position, bool) {
	head, _, _ := strings.Cut(msg, "\n")
	best, bestAt := "", len(head)
	var pos Position
	for path, p := range positions {
		idx := strings.Index(head, path)
		if idx < 0 || p.Line == 0 {
			continue
		}
		if idx < bestAt || (idx == bestAt && len(path) > len(best)) {
			best, bestAt, pos = path, idx, p
		}
	}
	return pos, best != ""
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
