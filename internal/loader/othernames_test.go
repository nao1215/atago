package loader

import (
	"strings"
	"testing"
)

func runnerSpec(typ, field string) string {
	return "version: \"1\"\nsuite: {name: x}\nrunners:\n  r: {type: " + typ + ", " + field + ": x}\nscenarios: [{name: a, steps: [{run: {command: x}}]}]\n"
}

// otherNameSpecs writes each otherNames entry's key in its block.
var otherNameSpecs = map[string]string{
	"repeat/times":         specSteps("pty: {command: x, session: [{repeat: {times: 2, steps: [{send: a}]}}]}"),
	"retry/count":          specSteps("run: {command: x, retry: {count: 2, until: {exit_code: 0}}}"),
	"send/count":           specSteps("pty: {command: x, session: [{send: {key: a, count: 2}}]}"),
	"json/count":           specSteps("assert: {stdout: {json: [{path: $, count: 1}]}}"),
	"yaml/count":           specSteps("assert: {stdout: {yaml: {path: $, count: 1}}}"),
	"dir/length":           specSteps("assert: {dir: {path: a, length: 2}}"),
	"images/length":        specSteps("assert: {screen: {images: {length: 2}}}"),
	"stdin/path":           specSteps("run: {command: x, stdin: {path: a}}"),
	"upload/path":          specSteps("cdp: {actions: [{upload: {selector: a, path: b}}]}"),
	"ready/path":           "version: \"1\"\nsuite: {name: x}\nscenarios:\n  - name: a\n    steps:\n      - service: {name: s, command: x, ready: {path: a}}\n",
	"fixture/content_file": specSteps("fixture: {path: a, content_file: b}"),
	"fixture/source":       specSteps("fixture: {path: a, source: b}"),
	"fixture/name":         specSteps("fixture: {name: a, content: b}"),
	"run/workdir":          specSteps("run: {command: x, workdir: a}"),
	"run/dir":              specSteps("run: {command: x, dir: a}"),
	"runner:http/host":     runnerSpec("http", "host"),
	"runner:http/target":   runnerSpec("http", "target"),
	"runner:grpc/base_url": runnerSpec("grpc", "base_url"),
	"runner:grpc/host":     runnerSpec("grpc", "host"),
	"runner:ssh/target":    runnerSpec("ssh", "target"),
	"runner:ssh/base_url":  runnerSpec("ssh", "base_url"),
}

// TestOtherNames_EachHintIsGiven writes every key of the otherNames table in
// its block and checks that the error names the spelling that block takes.
func TestOtherNames_EachHintIsGiven(t *testing.T) {
	t.Parallel()
	for _, o := range otherNames {
		id := o.In + "/" + o.Key
		src, ok := otherNameSpecs[id]
		if !ok {
			t.Errorf("no spec for %s; add one to otherNameSpecs", id)
			continue
		}
		_, err := LoadBytes("t.atago.yaml", []byte(src))
		if err == nil {
			t.Errorf("%s: the spec loaded", id)
			continue
		}
		want := `write "` + o.Use + `", not "` + o.Key + `"`
		if !strings.Contains(err.Error(), want) {
			t.Errorf("%s: error does not say %s:\n%v", id, want, err)
		}
	}
}
