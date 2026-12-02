package engine

import (
	"context"
	"maps"

	"github.com/nao1215/atago/internal/generator"
	"github.com/nao1215/atago/internal/spec"
)

// maxShrinkRuns caps how many candidate runs one failing forall instance may
// spend on shrinking. Each candidate is a full scenario run, so the cap is what
// keeps a red CI run's duration bounded; the report says when it was reached.
const maxShrinkRuns = 100

// Shrink records what shrinking found for a failing forall instance: the input
// the generator drew, the smallest input that still failed the same way, and
// what it cost.
type Shrink struct {
	// Original is the generated row the instance ran with (and is named after).
	Original map[string]string
	// Smallest is the smallest row found that fails at the same step and
	// assertion. It equals Original when no candidate still failed.
	Smallest map[string]string
	// Runs is how many candidate scenario runs shrinking spent.
	Runs int
	// Capped reports that shrinking stopped at maxShrinkRuns with candidates
	// left, so a smaller failing input may exist.
	Capped bool
}

// Shrunk reports whether shrinking found an input smaller than the original.
func (s *Shrink) Shrunk() bool {
	return s != nil && !maps.Equal(s.Original, s.Smallest)
}

// failureSite identifies where a scenario failed: the step and the position of
// the first failing check in it. A shrink candidate counts as failing only if
// it fails at the same site, so a smaller input that turns an assertion failure
// into a different assertion's failure, an error, or a timeout is not accepted.
type failureSite struct {
	step  int
	check int
}

func firstFailure(res *ScenarioResult) (failureSite, bool) {
	if res.Status != StatusFailed {
		return failureSite{}, false
	}
	for _, st := range res.Steps {
		for j, ck := range st.Checks {
			if ck != nil && !ck.OK {
				return failureSite{step: st.Index, check: j}, true
			}
		}
	}
	return failureSite{}, false
}

// shrinkForall reruns a failing forall instance with smaller inputs and records
// the smallest one that still fails the same way. The returned result keeps the
// original run's steps and name, so --filter and --rerun-failed still find the
// instance and the failure shown is the one the generated input produced.
//
// It does nothing for a scenario that did not come from forall, did not fail on
// an assertion, or runs under --update-snapshots (a candidate run there would
// rewrite goldens with output from an input nobody asked for).
func (e *Engine) shrinkForall(ctx context.Context, idx int, sc *spec.Scenario, rc runConfig, res ScenarioResult) ScenarioResult {
	if len(sc.ForallVars) == 0 || e.UpdateSnapshots {
		return res
	}
	site, ok := firstFailure(&res)
	if !ok {
		return res
	}
	rc.discardArtifacts = true
	attempt := 1
	smallest, runs, capped := shrinkRow(sc.ForallVars, sc.Vars, maxShrinkRuns, func(row map[string]string) (fails, ok bool) {
		if ctx.Err() != nil {
			return false, false
		}
		cand := *sc
		cand.Vars = row
		// Named after its own row, so ${scenario} and anything keyed on the
		// name (a coverage label, a file under ${suitedir}) never collide with
		// the instance being shrunk.
		cand.Name = spec.MatrixInstanceName(sc.ForallName, row)
		attempt++
		r := e.runScenario(ctx, idx, &cand, rc, attempt)
		got, failed := firstFailure(&r)
		return failed && got == site, true
	})
	res.Shrink = &Shrink{Original: sc.Vars, Smallest: smallest, Runs: runs, Capped: capped}
	return res
}

// shrinkRow is the shrink loop, apart from how a candidate is run. One variable
// moves at a time while the others keep their current values; the first
// candidate that still fails becomes the new current row and that variable's
// candidates are drawn again from it. The loop ends when a full pass over the
// variables finds nothing smaller, when budget candidate runs are spent
// (capped), or when stillFails reports it could not run a candidate (ok false,
// e.g. the run was canceled).
//
// Candidates are strictly smaller than the value they come from, so the loop
// terminates even without the budget.
func shrinkRow(vars []generator.Var, row map[string]string, budget int, stillFails func(map[string]string) (fails, ok bool)) (smallest map[string]string, runs int, capped bool) {
	current := maps.Clone(row)
	for {
		improved := false
		for i := range vars {
			v := &vars[i]
			for _, c := range generator.Candidates(v, current[v.Name]) {
				if runs >= budget {
					return current, runs, true
				}
				cand := maps.Clone(current)
				cand[v.Name] = c
				runs++
				fails, ok := stillFails(cand)
				if !ok {
					return current, runs, false
				}
				if fails {
					current = cand
					improved = true
					break
				}
			}
		}
		if !improved {
			return current, runs, false
		}
	}
}
