package spec

// Outcome is what the asserts about one step say of how its process ended.
// The engine judges a run or pty step by it, and explain says what a run step
// is expected to do from it, so the two cannot disagree.
type Outcome struct {
	// Read: an assert reads the step's result. Before v0.33.0 that alone
	// accepted a timeout kill; the failure still says so.
	Read bool
	// Exit: an assert states the exit code, or says timed_out: true, which
	// states the outcome as a kill. Without it a run step has to exit 0.
	Exit bool
	// TimedOut: an assert has timed_out, so a kill is judged by it.
	TimedOut bool
}

// OutcomeAfter collects what the assert steps after index i say about the
// result of the step at i. Only the asserts before the next result-producing
// step count: once another run/http/query/grpc/pty/cdp step lands, it
// replaces the current result, so a later assert is looking at that one.
func OutcomeAfter(steps []Step, i int) Outcome {
	var o Outcome
	for k := i + 1; k < len(steps); k++ {
		switch steps[k].Kind() {
		case StepAssert:
			a := steps[k].Assert
			o.Read = o.Read || a.ReadsResult()
			o.Exit = o.Exit || a.ExitCode != nil || (a.TimedOut != nil && *a.TimedOut)
			o.TimedOut = o.TimedOut || a.TimedOut != nil
		case StepRun, StepHTTP, StepQuery, StepGRPC, StepPTY, StepCDP:
			return o
		case StepNone, StepFixture, StepStore, StepService, StepSignal, StepMockServer:
			// Keep scanning: none of these replaces the current result, so an
			// assert further down is still looking at the step at i.
		}
	}
	return o
}

// ReadsResult reports whether an assert inspects the runner result of the
// step it follows, rather than something that step left behind. file, dir,
// image, pdf, and mock targets read the filesystem or a mock server's log, so
// they say nothing about whether the command itself finished.
func (a *Assert) ReadsResult() bool {
	if a == nil {
		return false
	}
	return a.ExitCode != nil || a.TimedOut != nil || a.Stdout != nil || a.Stderr != nil ||
		a.Status != nil || a.Header != nil || a.Body != nil ||
		a.Rows != nil || a.GRPCStatus != nil || a.Message != nil ||
		a.Value != nil || a.Screen != nil ||
		a.Duration != nil || a.Changes != nil
}

// UntilStatesExit reports whether the run's retry condition states its exit
// code (or a timeout kill), which, like an assert, lifts the default that the
// command has to exit 0.
func (r *Run) UntilStatesExit() bool {
	if r == nil || r.Retry == nil || r.Retry.Until == nil {
		return false
	}
	u := r.Retry.Until
	return u.ExitCode != nil || (u.TimedOut != nil && *u.TimedOut)
}
