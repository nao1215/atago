package engine

import (
	"context"
	"fmt"
	"time"

	"github.com/nao1215/atago/internal/assert"
	"github.com/nao1215/atago/internal/diag"
	servicerunner "github.com/nao1215/atago/internal/runner/service"
	"github.com/nao1215/atago/internal/spec"
	"github.com/nao1215/atago/internal/store"
)

// defaultSignalWait bounds `signal.wait` when no timeout is authored (#23).
const defaultSignalWait = 5 * time.Second

// runSignal executes a signal step (#23): resolve the target service by name
// (scenario services first, then suite services), deliver the named POSIX
// signal to its process group, and — when wait is set — block until the
// service exits or the timeout elapses. The service name is ${name}-expanded
// so matrix instances can target parameterized services; the signal name is
// normalized (an optional SIG prefix, any case) to match the loader's rule.
//
// The service has exited when every process of its group has: a leader that
// died on the signal while a worker ignores it has not shut the service down.
// Once it exited, its exit status is judged: against wait.exit_code when the
// spec states one, otherwise it must be 0 or a death by the signal sent. The
// returned checks hold the judgment, failing or not, and are empty when there
// was nothing to judge. A canceled ctx ends the wait at once, so teardown can
// stop a service that ignores the signal.
func runSignal(ctx context.Context, sg *spec.Signal, st *store.Store, scenarioServices, suiteServices []*servicerunner.Proc) ([]*assert.CheckResult, error) {
	name := spec.WalkSignalStrings(sg, st.Expand).Service
	proc := findServiceProc(name, scenarioServices, suiteServices)
	if proc == nil {
		return nil, diag.ServiceNotRunning.Errorf("signal step targets unknown service %q (no scenario or suite service with that name is running)", name)
	}
	sigName := spec.NormalizeSignalName(sg.Signal)
	toLeader, err := proc.Signal(sigName)
	if err != nil {
		return nil, fmt.Errorf("signal step: %w", err)
	}
	if sg.Wait == nil {
		return nil, nil
	}
	timeout := defaultSignalWait
	if sg.Wait.Timeout != "" {
		d, err := time.ParseDuration(sg.Wait.Timeout) // validated at load time
		if err == nil {
			timeout = d
		}
	}
	exited, err := proc.WaitExit(ctx, timeout)
	if err != nil {
		return nil, diag.RunInterrupted.Errorf("signal step: waiting for service %q to exit after SIG%s: %w", name, sigName, err)
	}
	if !exited {
		if proc.LeaderExited() {
			return nil, diag.ServiceNotRunning.Errorf("service %q did not exit within %s after SIG%s: the process atago started exited, but other processes of its process group are still running", name, timeout, sigName)
		}
		return nil, diag.ServiceNotRunning.Errorf("service %q did not exit within %s after SIG%s", name, timeout, sigName)
	}
	if ck := signalExitCheck(sg.Wait.ExitCode, proc, name, sigName, toLeader); ck != nil {
		return []*assert.CheckResult{ck}, nil
	}
	return nil, nil
}

// signalExitCheck judges the exit status of a service a signal step waited
// for. It marks the status judged either way, so the scenario does not report
// the same exit again as an unexpected one. toLeader is whether the signal
// reached the process atago started (see Proc.Signal).
func signalExitCheck(want *spec.ExitCode, proc *servicerunner.Proc, name, sigName string, toLeader bool) *assert.CheckResult {
	e, ok := proc.ExitStatus()
	if !ok {
		return nil
	}
	proc.MarkJudged()
	if want != nil {
		// An explicit code is compared as a number, in the 128+N convention
		// every atago runner reports a death by signal N in.
		ck := assert.CheckExitCode(want, e.Code)
		ck.Desc = fmt.Sprintf("service %q exits as wait.exit_code states after SIG%s", name, sigName)
		ck.Actual = e.Desc
		if !ck.OK {
			ck.Hint = fmt.Sprintf("the service ended with %s, which wait.exit_code does not accept", e.Desc)
		}
		return ck
	}
	// Without one, the service has to exit 0 or really die by the signal this
	// step sent: a handler that exits 143 itself was not killed by SIGTERM,
	// and a death by a signal an earlier step sent, or by any signal before
	// this one was sent, is not this shutdown.
	ck := &assert.CheckResult{
		OK:       servicerunner.ShutDownBy(e, sigName, toLeader),
		Target:   string(spec.AssertExitCode),
		Desc:     fmt.Sprintf("service %q shuts down cleanly after SIG%s", name, sigName),
		Expected: fmt.Sprintf("exit code 0, or death by SIG%s", sigName),
		Actual:   e.Desc,
	}
	switch {
	case ck.OK:
	case !toLeader:
		ck.Hint = fmt.Sprintf("the process atago started had already ended with %s before this step sent SIG%s, which reached only the processes it left in its group; if that status is part of its contract, state it with wait.exit_code", e.Desc, sigName)
	default:
		ck.Hint = fmt.Sprintf("the service ended with %s instead of a clean exit or a death by SIG%s; if that status is part of its contract, state it with wait.exit_code", e.Desc, sigName)
	}
	return ck
}

// serviceExitCheck reports a service that ended on its own in a way no step
// judged: a crash or a non-zero exit while the scenario still needed it. Each
// service is reported once, even when several scenarios ask at the same time
// (UnexpectedExit decides who gets it under the service's own lock), so a
// suite service that crashed fails exactly one scenario, the first to notice.
// A clean exit (0) is not a failure: a one-shot service may finish its work
// and exit. kind is "service" or "suite service", for the message.
func serviceExitCheck(kind string, services []*servicerunner.Proc) *assert.CheckResult {
	for _, p := range services {
		if desc, bad := p.UnexpectedExit(); bad {
			ck := &assert.CheckResult{
				Target:   string(spec.AssertExitCode),
				Desc:     fmt.Sprintf("%s %q keeps running or exits cleanly", kind, p.Name()),
				Expected: "the service to run until atago stops it, or to exit 0",
				Actual:   fmt.Sprintf("it exited while the scenario ran: %s", desc),
				Hint:     "the service crashed or failed in the middle of the scenario; its captured output (--artifacts-dir) usually shows why. A signal step that ends it judges the exit itself when it sets wait",
			}
			if kind == suiteServiceKind {
				ck.Actual = fmt.Sprintf("it exited while the suite ran: %s", desc)
				ck.Hint = "a service started by suite.setup crashed or failed while the suite ran. It is reported once, at the first step to finish after it, and whatever ran after that ran without the service"
			}
			return ck
		}
	}
	return nil
}

// Labels serviceExitCheck puts in its messages.
const (
	scenarioServiceKind = "service"
	suiteServiceKind    = "suite service"
)

// findServiceProc resolves a service name against the scenario's own services
// first, then the suite-wide ones, mirroring the store's scenario-over-suite
// precedence.
func findServiceProc(name string, scenarioServices, suiteServices []*servicerunner.Proc) *servicerunner.Proc {
	for _, p := range scenarioServices {
		if p.Name() == name {
			return p
		}
	}
	for _, p := range suiteServices {
		if p.Name() == name {
			return p
		}
	}
	return nil
}
