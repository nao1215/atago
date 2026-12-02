package loader

import "github.com/nao1215/atago/internal/yaml"

// newSource parses data for position lookups. A parse failure yields a Source
// that reports every position as unknown.
func newSource(data []byte) *Source {
	f, err := yaml.Parse(data)
	if err != nil {
		return &Source{}
	}
	return &Source{root: f.First()}
}
