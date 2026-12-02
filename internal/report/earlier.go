package report

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/nao1215/atago/internal/assert"
	"github.com/nao1215/atago/internal/engine"
	"github.com/nao1215/atago/internal/spec"
)

// earlierTailLines and earlierTailBytes bound the output an earlier-step note
// inlines: the last lines a failing command printed are usually its error, and
// the note sits inside another step's failure block, so it stays short.
// --verbose shows everything.
const (
	earlierTailLines = 10
	earlierTailBytes = 2048
)

// resultKinds are the step kinds that replace the result later assertions
// read. An exit_code check after one of them is about that step, not an
// earlier one.
var resultKinds = map[spec.StepKind]bool{
	spec.StepRun: true, spec.StepHTTP: true, spec.StepQuery: true,
	spec.StepGRPC: true, spec.StepPTY: true, spec.StepCDP: true,
}

// uncheckedExitBefore returns the first step before steps[pos] that ran a
// command which exited non-zero while nothing checked its exit code, or nil.
// An assertion that fails after such a step is often failing because of it —
// a build that broke, a setup command that did not run — and the failure block
// alone points at the assertion instead.
func uncheckedExitBefore(steps []engine.StepResult, pos int) *engine.StepResult {
	for j := 0; j < pos && j < len(steps); j++ {
		run := steps[j].Run
		if run == nil || !hasProcessStreams(run) || run.ExitCode == 0 || run.TimedOut {
			continue
		}
		if exitChecked(steps, j) {
			continue
		}
		return &steps[j]
	}
	return nil
}

// exitChecked reports whether an exit_code check reads the result of steps[j]:
// the step's own checks, or an assert before the next step that replaces the
// result.
func exitChecked(steps []engine.StepResult, j int) bool {
	if hasExitCheck(steps[j].Checks) {
		return true
	}
	for k := j + 1; k < len(steps); k++ {
		if resultKinds[steps[k].Kind] {
			return false
		}
		if hasExitCheck(steps[k].Checks) {
			return true
		}
	}
	return false
}

func hasExitCheck(checks []*assert.CheckResult) bool {
	for _, ck := range checks {
		if ck != nil && ck.Target == string(spec.AssertExitCode) {
			return true
		}
	}
	return false
}

// firstEarlierExit finds the note for a scenario's failure: the first failing
// check that an unchecked non-zero exit came before, and that step. ok is
// false when there is none.
func firstEarlierExit(steps []engine.StepResult) (pos int, earlier *engine.StepResult, ok bool) {
	for i, step := range steps {
		for _, ck := range step.Checks {
			if ck == nil || ck.OK {
				continue
			}
			if e := uncheckedExitBefore(steps, i); e != nil {
				return i, e, true
			}
			// Only the first failing check is looked at: a later one that a
			// non-zero exit precedes is explained by the same note or by the
			// failure already reported.
			return 0, nil, false
		}
	}
	return 0, nil, false
}

// earlierExitText renders the note for an earlier step, unindented: which
// step exited with which code, its command, the tail of its stderr (stdout
// when stderr is empty), and where to see the rest.
func earlierExitText(step *engine.StepResult) string {
	run := step.Run
	var b strings.Builder
	fmt.Fprintf(&b, "step %d (%s) exited with code %d, and no exit_code assertion checks it\n", step.Index, step.Kind, run.ExitCode)
	if run.Command != "" {
		fmt.Fprintf(&b, "Command: %s\n", oneLineCommand(run.Command))
	}
	stream, label := run.Stderr, "Stderr"
	if len(stream) == 0 {
		stream, label = run.Stdout, "Stdout"
	}
	if len(stream) == 0 {
		fmt.Fprintf(&b, "Stdout/Stderr: %s\n", assert.EmptyExcerpt)
	} else {
		tail, kept, total, cut := boundedTail(stream)
		switch {
		case cut:
			fmt.Fprintf(&b, "%s (last %d bytes):\n%s\n", label, len(tail), indent(tail))
		case kept < total:
			fmt.Fprintf(&b, "%s (last %d of %d lines):\n%s\n", label, kept, total, indent(tail))
		default:
			fmt.Fprintf(&b, "%s:\n%s\n", label, indent(tail))
		}
	}
	b.WriteString("Run with --verbose to see the output of every step.")
	return b.String()
}

// boundedTail is tailLines capped at earlierTailBytes as well, cut at a rune
// boundary so a multi-byte character is never split. cut reports the byte cap
// applied.
func boundedTail(buf []byte) (tail string, kept, total int, cut bool) {
	tail, kept, total = tailLines(buf, earlierTailLines)
	if len(tail) <= earlierTailBytes {
		return tail, kept, total, false
	}
	start := len(tail) - earlierTailBytes
	for start < len(tail) && !utf8.RuneStart(tail[start]) {
		start++
	}
	return tail[start:], kept, total, true
}
