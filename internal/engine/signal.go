package engine

import (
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
// was nothing to judge.
func runSignal(sg *spec.Signal, st *store.Store, scenarioServices, suiteServices []*servicerunner.Proc) ([]*assert.CheckResult, error) {
	name := spec.WalkSignalStrings(sg, st.Expand).Service
	proc := findServiceProc(name, scenarioServices, suiteServices)
	if proc == nil {
		return nil, diag.ServiceNotRunning.Errorf("signal step targets unknown service %q (no scenario or suite service with that name is running)", name)
	}
	sigName := spec.NormalizeSignalName(sg.Signal)
	if err := proc.Signal(sigName); err != nil {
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
	if !proc.WaitExit(timeout) {
		if proc.LeaderExited() {
			return nil, diag.ServiceNotRunning.Errorf("service %q did not exit within %s after SIG%s: the process atago started exited, but other processes of its process group are still running", name, timeout, sigName)
		}
		return nil, diag.ServiceNotRunning.Errorf("service %q did not exit within %s after SIG%s", name, timeout, sigName)
	}
	if ck := signalExitCheck(sg.Wait.ExitCode, proc, name, sigName); ck != nil {
		return []*assert.CheckResult{ck}, nil
	}
	return nil, nil
}

// signalExitCheck judges the exit status of a service a signal step waited
// for. It marks the status judged either way, so the scenario does not report
// the same exit again as an unexpected one.
func signalExitCheck(want *spec.ExitCode, proc *servicerunner.Proc, name, sigName string) *assert.CheckResult {
	code, desc, ok := proc.ExitStatus()
	if !ok {
		return nil
	}
	proc.MarkJudged()
	if want != nil {
		ck := assert.CheckExitCode(want, code)
		ck.Desc = fmt.Sprintf("service %q exits as wait.exit_code states after SIG%s", name, sigName)
		ck.Actual = desc
		if !ck.OK {
			ck.Hint = fmt.Sprintf("the service ended with %s, which wait.exit_code does not accept", desc)
		}
		return ck
	}
	ck := &assert.CheckResult{
		OK:       proc.ExpectedExit(code),
		Target:   string(spec.AssertExitCode),
		Desc:     fmt.Sprintf("service %q shuts down cleanly after SIG%s", name, sigName),
		Expected: fmt.Sprintf("exit code 0, or death by SIG%s", sigName),
		Actual:   desc,
	}
	if !ck.OK {
		ck.Hint = fmt.Sprintf("the service ended with %s instead of a clean exit; if that status is part of its contract, state it with wait.exit_code", desc)
	}
	return ck
}

// serviceExitCheck reports a scenario service that ended on its own in a way
// no step judged: a crash or a non-zero exit while the scenario still needed
// it. Each service is reported once. A clean exit (0) is not a failure: a
// one-shot service may finish its work and exit.
func serviceExitCheck(services []*servicerunner.Proc) *assert.CheckResult {
	for _, p := range services {
		if desc, bad := p.UnexpectedExit(); bad {
			return &assert.CheckResult{
				Target:   string(spec.AssertExitCode),
				Desc:     fmt.Sprintf("service %q keeps running or exits cleanly", p.Name()),
				Expected: "the service to run until the scenario stops it, or to exit 0",
				Actual:   fmt.Sprintf("it exited while the scenario ran: %s", desc),
				Hint:     "the service crashed or failed in the middle of the scenario; its captured output (--artifacts-dir) usually shows why. A signal step that ends it judges the exit itself when it sets wait",
			}
		}
	}
	return nil
}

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
