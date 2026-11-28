package engine

import (
	"strings"
	"testing"
)

func TestDurationExpandedHeader(t *testing.T) {
	t.Parallel()
	for _, value := range []string{"60", "invalid", "-1"} {
		t.Run(value, func(t *testing.T) {
			t.Parallel()
			res := runSpec(t, `version: "1"
suite: {name: header bound}
runners: {api: {type: http}}
scenarios:
  - name: retry timing
    mock_servers:
      - name: upstream
        routes: [{method: GET, path: /, header: {Retry-After: "`+value+`"}}]
    steps:
      - http: {runner: api, method: GET, path: "${upstream.url}/"}
      - store: {name: retry_after, from: {header: Retry-After}}
      - http: {runner: api, method: GET, path: "${upstream.url}/"}
      - assert: {duration: {lt: "${retry_after}s"}}
`)
			if value == "60" {
				if res.Status != StatusPassed {
					t.Fatalf("result=%+v", res)
				}
				return
			}
			if res.Status != StatusFailed {
				t.Fatalf("status=%s", res.Status)
			}
			checks := res.Scenarios[0].Steps[3].Checks
			if len(checks) != 1 || !strings.Contains(checks[0].Hint, "t.atago.yaml:13:") || !strings.Contains(checks[0].Hint, "expanded value") {
				t.Fatalf("checks=%+v", checks)
			}
		})
	}
}
