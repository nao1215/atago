package loader

import (
	"fmt"
	"strings"

	"github.com/nao1215/atago/internal/spec"
	"github.com/nao1215/atago/internal/yaml"
)

// positionFeatureErrors attaches authored locations without changing existing diagnostics.
func positionFeatureErrors(errs []string, root *yaml.Node, s *spec.Spec) []string {
	positions := map[string]Position{}
	collectFeaturePositions(root.Get("suite"), "suite", positions)
	for _, sc := range s.Scenarios {
		node := root.Get("scenarios").Index(sc.SourceIndex)
		collectFeaturePositions(node, fmt.Sprintf("scenario %q", sc.Name), positions)
	}
	for i, msg := range errs {
		if !liveFeatureDiagnostic(msg) {
			continue
		}
		longest := ""
		var pos Position
		for path, p := range positions {
			if len(path) > len(longest) && strings.Contains(msg, path) {
				longest, pos = path, p
			}
		}
		if pos.Line > 0 {
			errs[i] = fmt.Sprintf("%s (line %d, column %d)", msg, pos.Line, pos.Column)
		}
	}
	return errs
}

func collectFeaturePositions(node *yaml.Node, path string, positions map[string]Position) {
	if node == nil {
		return
	}
	positions[path] = at(node)
	for _, p := range node.Pairs {
		collectFeaturePositions(p.Value, path+"."+p.Key.Value, positions)
	}
	for i, n := range node.Items {
		collectFeaturePositions(n, fmt.Sprintf("%s[%d]", path, i), positions)
	}
}

func liveFeatureDiagnostic(msg string) bool {
	for _, key := range []string{".duration", ".upstream", ".allow_remote", ".json_lines", ".geometry", ".images.regions", ".repeat", ".images.where", ".images.within", ".images.window", ".images.min_frames", ".images.min_fps", ".max_rss", ".expect_screen.record"} {
		if strings.Contains(msg, key) {
			return true
		}
	}
	return false
}
