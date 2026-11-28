package loader

import (
	"strings"
	"testing"
)

func TestDurationTemplateLoadValidation(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		bounds string
		valid  bool
	}{
		{`lt: "${seconds}s"`, true}, {`lte: "${duration}", gte: 0s`, true},
		{`lt: nonsense`, false}, {`lt: -1s`, false}, {`lt: "${bound}", lte: 2s`, false},
		{`gt: 2s, lt: 1s`, false}, {`lt: "$${escaped}"`, false},
	} {
		_, err := LoadBytes("bounds.yaml", []byte(`version: "1"
suite: {name: duration}
scenarios:
  - name: validation
    steps:
      - run: {command: echo}
      - assert: {duration: {`+tc.bounds+`}}
`))
		if (err == nil) != tc.valid {
			t.Fatalf("bounds=%s error=%v", tc.bounds, err)
		}
		if err != nil && !strings.Contains(err.Error(), "line 7, column") {
			t.Fatal(err)
		}
	}
}

func TestProxyLoadValidation(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		config string
		valid  bool
	}{
		{`upstream: "http://127.0.0.1:8000"`, true}, {`upstream: "${service}"`, true},
		{`upstream: "https://example.invalid"`, false}, {`upstream: "https://example.invalid", allow_remote: true`, true},
		{`upstream: "http://localhost/path"`, false}, {`allow_remote: true`, false},
		{`upstream: "${service}", routes: [{method: GET, path: /}]`, false},
	} {
		_, err := LoadBytes("proxy.yaml", []byte(`version: "1"
suite: {name: proxy}
scenarios:
  - name: validation
    mock_servers:
      - {name: observe, `+tc.config+`}
    steps: [{run: {command: echo}}]
`))
		if (err == nil) != tc.valid {
			t.Fatalf("config=%s error=%v", tc.config, err)
		}
		if err != nil && !strings.Contains(err.Error(), "line 6, column") {
			t.Fatal(err)
		}
	}
}
