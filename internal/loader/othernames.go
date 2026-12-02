package loader

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/nao1215/atago/internal/yaml"
)

// otherName is a key atago spells one way in one block and another way in a
// different block, written where the other spelling is not accepted. Each
// spelling is the right one where it lives, so neither is renamed; the
// unknown-key error names the spelling this block takes and why.
type otherName struct {
	// In is the block the key was written in: the mapping key above it
	// ("json", "repeat"), or "runner:<type>" for a runner of that type.
	In string
	// Key is the spelling written; Use is the one In takes.
	Key, Use string
	// Why says what the two spellings mean, in one clause.
	Why string
}

// otherNames is every such pair, in one place so the hints cannot disagree.
// TestOtherNames_EachHintIsGiven loads a spec for each entry.
var otherNames = []otherName{
	{In: "repeat", Key: "times", Use: "count", Why: "a pty repeat runs its steps count times (or until a check holds, at most max_count times); times is the spelling of retry and send"},
	{In: "retry", Key: "count", Use: "times", Why: "a retry makes at most times attempts; count is the spelling of a pty repeat and of matcher occurrences"},
	{In: "send", Key: "count", Use: "times", Why: "a send presses its key times times; count is the spelling of a pty repeat and of matcher occurrences"},
	{In: "json", Key: "count", Use: "length", Why: "a json check measures an array, object, or string with length; count counts occurrences of a matcher in text"},
	{In: "yaml", Key: "count", Use: "length", Why: "a yaml check measures an array, object, or string with length; count counts occurrences of a matcher in text"},
	{In: "dir", Key: "length", Use: "count", Why: "a dir assertion counts its entries with count (min_count, max_count); length belongs to a json check"},
	{In: "images", Key: "length", Use: "count", Why: "screen images are counted with count (min_count, max_count); length belongs to a json check"},
	{In: "stdin", Key: "path", Use: "file", Why: "stdin picks its source by kind: file (a workdir file) or base64 (inline bytes)"},
	{In: "upload", Key: "path", Use: "file", Why: "upload names the file to attach with file, a workdir-relative path"},
	{In: "ready", Key: "path", Use: "file", Why: "a readiness check picks its kind: file (a path that appears), log, store, or delay"},
	{In: "fixture", Key: "content_file", Use: "from", Why: "a fixture copies a file that sits beside the spec with from; path is the file it writes in the workdir"},
	{In: "fixture", Key: "source", Use: "from", Why: "a fixture copies a file that sits beside the spec with from; path is the file it writes in the workdir"},
	{In: "fixture", Key: "name", Use: "path", Why: "a fixture names the workdir file it writes with path"},
	{In: "run", Key: "workdir", Use: "cwd", Why: "a run step changes directory with cwd, relative to the scenario workdir"},
	{In: "run", Key: "dir", Use: "cwd", Why: "a run step changes directory with cwd, relative to the scenario workdir"},
	{In: "runner:http", Key: "host", Use: "base_url", Why: "an http runner takes its address as base_url (scheme, host, and port)"},
	{In: "runner:http", Key: "target", Use: "base_url", Why: "an http runner takes its address as base_url (scheme, host, and port)"},
	{In: "runner:grpc", Key: "base_url", Use: "target", Why: "a grpc runner takes its address as target (host:port), as gRPC names it"},
	{In: "runner:grpc", Key: "host", Use: "target", Why: "a grpc runner takes its address as target (host:port), as gRPC names it"},
	{In: "runner:ssh", Key: "target", Use: "host", Why: "an ssh runner takes its address as host (with user and port)"},
	{In: "runner:ssh", Key: "base_url", Use: "host", Why: "an ssh runner takes its address as host (with user and port)"},
}

// otherNameHint returns the hint for key written in block in, or "".
func otherNameHint(in, key string) string {
	for _, o := range otherNames {
		if o.In == in && o.Key == key {
			return fmt.Sprintf("in %s, write %q, not %q: %s", strings.TrimPrefix(o.In, "runner:")+blockNoun(o.In), o.Use, o.Key, o.Why)
		}
	}
	return ""
}

func blockNoun(in string) string {
	if strings.HasPrefix(in, "runner:") {
		return " runner"
	}
	return ""
}

// blockOf returns the block a decode path ends in, without list indexes:
// "scenarios[0].steps[1].assert.stdout.json[0]" -> "json".
func blockOf(path string) string {
	path = indexRe.ReplaceAllString(path, "")
	if i := strings.LastIndexByte(path, '.'); i >= 0 {
		path = path[i+1:]
	}
	return path
}

var indexRe = regexp.MustCompile(`\[[0-9]+\]`)

// customUnknownKeyRe reads the unknown-key message a hand-written decoder
// (stdin, send, exec, ...) gives: `send: unknown key "count" (accepted: ...)`.
var customUnknownKeyRe = regexp.MustCompile(`([a-z_.]+): unknown key "([^"]+)"`)

// blockAt returns the block an unknown-key error is in. The decode path names
// it, except where a hand-written decoder restarted the path (a json check is
// decoded on its own); then the document is read again to find the mapping key
// above the error's position.
func blockAt(e *yaml.Error, src []byte) string {
	if b := blockOf(e.Path); b != "" {
		return b
	}
	f, err := yaml.Parse(src)
	if err != nil || len(f.Docs) == 0 {
		return ""
	}
	parent, _ := keyAbove(f.Docs[0].Root, "", e.Line, e.Col)
	return parent
}

// keyAbove finds the key node at line:col under n and returns the mapping key
// its mapping is written under. in is the key n itself is written under.
func keyAbove(n *yaml.Node, in string, line, col int) (string, bool) {
	if n == nil {
		return "", false
	}
	for _, item := range n.Items {
		if p, ok := keyAbove(item, in, line, col); ok {
			return p, true
		}
	}
	for _, p := range n.Pairs {
		if p.Key != nil && p.Key.Line == line && p.Key.Col == col {
			return in, true
		}
		if p.Key != nil {
			if parent, ok := keyAbove(p.Value, p.Key.Value, line, col); ok {
				return parent, true
			}
		}
	}
	return "", false
}
