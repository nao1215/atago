package loader

import (
	"fmt"

	"github.com/nao1215/atago/internal/spec"
	"github.com/nao1215/atago/internal/yaml"
)

// attachRuntimeSources keeps diagnostics tied to the authored YAML after expansion.
func attachRuntimeSources(path string, root *yaml.Node, s *spec.Spec) {
	attachStepSources(path, root.Get("suite").Get("setup"), s.Suite.Setup)
	attachStepSources(path, root.Get("suite").Get("teardown"), s.Suite.Teardown)
	for i := range s.Scenarios {
		sc := &s.Scenarios[i]
		node := root.Get("scenarios").Index(sc.SourceIndex)
		attachStepSources(path, node.Get("steps"), sc.Steps)
		attachStepSources(path, node.Get("teardown"), sc.Teardown)
		for j := range sc.MockServers {
			sc.MockServers[j].UpstreamSource = runtimeSource(path, node.Get("mock_servers").Index(j).Get("upstream"))
		}
	}
}

func attachStepSources(path string, node *yaml.Node, steps []spec.Step) {
	for i := range steps {
		step, n := &steps[i], node.Index(i)
		attachDurationSource(path, n.Get("assert"), step.Assert)
		if step.Run != nil && step.Run.Retry != nil {
			attachDurationSource(path, n.Get("run").Get("retry").Get("until"), step.Run.Retry.Until)
		}
		if step.HTTP != nil && step.HTTP.Retry != nil {
			attachDurationSource(path, n.Get("http").Get("retry").Get("until"), step.HTTP.Retry.Until)
		}
		if step.MockServer != nil {
			step.MockServer.UpstreamSource = runtimeSource(path, n.Get("mock_server").Get("upstream"))
		}
	}
}

func attachDurationSource(path string, node *yaml.Node, a *spec.Assert) {
	if a == nil || a.Duration == nil {
		return
	}
	d := *a.Duration
	d.Sources = map[string]string{}
	for _, key := range []string{"lt", "lte", "gt", "gte"} {
		d.Sources[key] = runtimeSource(path, node.Get("duration").Get(key))
	}
	a.Duration = &d
}

func runtimeSource(path string, node *yaml.Node) string {
	if node == nil {
		return ""
	}
	return fmt.Sprintf("%s:%d:%d", path, node.Line, node.Col)
}
