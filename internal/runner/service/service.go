// Package service runs the background processes a scenario declares under
// `services`: a long-lived peer (a TCP server, an API stub) started
// before the scenario's steps and torn down — with its whole process group —
// when the scenario ends. It reuses the command runner's tokenization and
// environment handling so a service spawns identically to a run step.
package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/nao1215/atago/internal/diag"
	"github.com/nao1215/atago/internal/fskind"
	"github.com/nao1215/atago/internal/runner/cmd"
	"github.com/nao1215/atago/internal/runner/procgroup"
	"github.com/nao1215/atago/internal/security"
	"github.com/nao1215/atago/internal/spec"
)

// errExitedEarly is the readiness failure when the service process exits before
// its probe (delay/file/port/log) succeeds. Shared so every wait path words it
// identically; exitedEarly wraps it with how the process ended.
var errExitedEarly = diag.ServiceNotReady.Errorf("service exited before it became ready")

// exitedEarly is the error a readiness wait returns when the process is gone. It
// names the exit status, which is the first thing an author needs: a service that
// died with status 127 is a missing binary and one that died with 1 is a config
// error, and the two are indistinguishable from "it exited" alone. Callers must
// only use it after p.done has fired, which is what orders the read of waitErr.
func (p *Proc) exitedEarly() error {
	var ee *exec.ExitError
	switch {
	case p.waitErr == nil:
		return fmt.Errorf("%w (exit status 0)", errExitedEarly)
	case errors.As(p.waitErr, &ee):
		// ExitError renders "exit status 3", or "signal: killed" when a signal
		// ended it.
		return fmt.Errorf("%w (%w)", errExitedEarly, ee)
	default:
		return fmt.Errorf("%w (%w)", errExitedEarly, p.waitErr)
	}
}

// defaultReadyTimeout bounds a readiness probe when the spec omits one.
const defaultReadyTimeout = 5 * time.Second

// pollInterval is how often a file/port/log probe re-checks. A readiness
// signal is noticed on average half an interval after it appears, and a probe
// is a stat, a dial or a scan of the captured log, so the interval is short.
const pollInterval = 5 * time.Millisecond

// defaultMaxLogBytes caps a service's retained stdout/stderr when the spec
// does not set services[].max_log_bytes: suite-level services live for the
// whole run and --parallel multiplies scenario services, so an unbounded
// capture lets one chatty server grow atago's memory without limit. 8 MiB of
// tail is far more than any readiness excerpt or preserved log artifact needs.
const defaultMaxLogBytes = 8 << 20

// outputWait bounds how long Stop waits for the output pipe to reach EOF once
// the group is gone, matching the WaitDelay exec gives a command: a process
// that left the group (setsid) can hold the pipe open for as long as it runs.
const outputWait = 5 * time.Second

// Proc is a running background service. Stop terminates it and its children.
type Proc struct {
	name string
	c    *processCmd
	out  *syncBuffer
	// done is closed once the process atago started has exited and been
	// reaped. It does not wait for the output: a process the leader left in
	// its group inherits the output pipe and can hold it open long after the
	// leader's exit, which is already final.
	done chan struct{}
	// waitErr is what Wait returned, written before done is closed and read only
	// after done is received from, so the channel's close orders the two. It lets
	// a readiness failure say HOW the process ended instead of only that it did.
	waitErr error
	// outR is atago's end of the output pipe, and drained is closed when the
	// copy from it into out has ended.
	outR    *os.File
	drained chan struct{}

	stopOnce sync.Once
	stopped  StopResult

	// mu guards the fields below, which signal steps and the engine's
	// per-step check touch from the scenario's goroutine while teardown may
	// run from another.
	mu sync.Mutex
	// sent lists the signals signal steps delivered, so a death by one of
	// them is told apart from a crash.
	sent []*sentSignal
	// judged is set once a step has judged the exit status (a signal step's
	// wait), so it is not judged a second time as an unexpected exit.
	judged bool
}

// sentSignal is a signal a signal step delivered to the service's group.
type sentSignal struct {
	num int
	// toLeader is false when the process atago started had already exited:
	// the signal reached only what it left in its group, so it cannot be how
	// the leader ended.
	toLeader bool
}

// StopResult records what Stop had to send to the service's process group.
type StopResult struct {
	// Terminated is true when a member of the group was still running and got
	// SIGTERM (a tree kill on Windows).
	Terminated bool
	// Killed is true when a member outlived the grace and got SIGKILL.
	Killed bool
}

// Name returns the service's declared name.
func (p *Proc) Name() string { return p.name }

// Output returns whatever the service has written to stdout/stderr so far. It is
// used to enrich a readiness failure message.
func (p *Proc) Output() string { return p.out.String() }

// Start spawns svc in workdir and blocks until its readiness probe passes. The
// returned captured value is the trimmed content of the ready file when
// Ready.File and Ready.Store are both set (otherwise ""); the caller stores it
// as ${Ready.Store}. On any error the (partially started) process is stopped
// before returning.
func Start(ctx context.Context, svc *spec.Service, workdir string) (*Proc, string, error) {
	name, args, err := cmd.CommandLine(svc.Command, svc.ShellEnabled())
	if err != nil {
		return nil, "", fmt.Errorf("service %q: %w", svc.Name, err)
	}

	// The same isolated home a run step's sandbox_home gives, in the directory
	// the service runs from: the scenario workdir, or the suite directory for a
	// suite service.
	var sandbox map[string]string
	if svc.SandboxHomeEnabled() {
		if sandbox, err = cmd.EnsureSandboxHome(workdir); err != nil {
			return nil, "", fmt.Errorf("service %q: %w", svc.Name, err)
		}
	}
	maxLog := svc.MaxLogBytes
	if maxLog <= 0 {
		maxLog = defaultMaxLogBytes
	}
	out := &syncBuffer{cap: maxLog}
	pc := newProcessCmd(ctx, name, args)
	pc.cmd.Dir = cmd.ResolveDir(workdir, svc.Cwd)
	pc.cmd.Env = cmd.BuildEnv(svc.Env, svc.ClearEnvEnabled(), svc.PassEnv, sandbox)
	cmd.UseEnvPath(pc.cmd)
	if svc.ShellEnabled() {
		// On Windows this hands cmd.exe the raw command line and a POSIX
		// shell the command in its environment (see cmd.ConfigureShell), so
		// it comes after the environment is set.
		cmd.ConfigureShell(pc.cmd, svc.Command)
	}
	// The output goes through a pipe atago copies from itself rather than
	// one exec copies in Wait. Wait would then return only once every holder
	// of the pipe closed it, and a process the leader leaves in its group
	// holds it: the leader's exit would stay unseen until teardown.
	outR, outW, err := os.Pipe()
	if err != nil {
		return nil, "", diag.CommandNotStarted.Errorf("service %q: failed to create its output pipe: %w", svc.Name, err)
	}
	pc.cmd.Stdout = outW
	pc.cmd.Stderr = outW

	err = pc.cmd.Start()
	_ = outW.Close() // the child has its copy; EOF comes when every holder closes it
	if err != nil {
		_ = outR.Close()
		return nil, "", diag.CommandNotStarted.Errorf("service %q: failed to start %q: %w", svc.Name, svc.Command, err)
	}
	// Tie the process to its teardown mechanism now that it has a pid: a job
	// object on Windows, a no-op on POSIX (the process group was set at spawn).
	// A failure is non-fatal — the service runs and teardown degrades to a
	// single-process kill — so it must not abort a working start.
	_ = pc.started()

	p := &Proc{name: svc.Name, c: pc, out: out, done: make(chan struct{}), outR: outR, drained: make(chan struct{})}
	go func() {
		_, _ = io.Copy(out, outR)
		close(p.drained)
	}()
	go func() {
		p.waitErr = pc.cmd.Wait()
		close(p.done)
	}()

	captured, err := p.waitReady(ctx, svc.Ready, workdir)
	if err != nil {
		p.Stop()
		// Return the stopped Proc alongside the error so the caller can still read
		// its captured output — e.g. to preserve it as a durable log artifact
		// (#51). Its output buffer survives Stop.
		// Only append the service-output block when the service actually produced
		// output; a dangling "--- service output ---" header with nothing after it
		// is noise for a service that printed nothing (issue #19).
		if output := strings.TrimSpace(out.String()); output != "" {
			return p, "", fmt.Errorf("service %q not ready: %w\n--- service output ---\n%s", svc.Name, err, out.String())
		}
		return p, "", fmt.Errorf("service %q not ready: %w", svc.Name, err)
	}
	return p, captured, nil
}

// stopGrace is how long Stop lets the group exit after SIGTERM before it
// sends SIGKILL.
const stopGrace = procgroup.StopGrace

// reapWait bounds the wait for the group after SIGKILL: an orphaned member is
// reaped by init, not by atago, so it can stay visible for a moment.
const reapWait = 2 * time.Second

// Stop terminates the service's process group: a graceful signal first, then a
// hard kill if anything in the group outlives a short grace period. It follows
// the group, not only the process atago started: a launcher that exited after
// starting the real server in the background has left the service running,
// and the grace applies to that server the same as to a leader. It reports what
// it had to send. Later calls return the first call's result.
func (p *Proc) Stop() StopResult {
	if p == nil || p.c == nil {
		return StopResult{}
	}
	p.stopOnce.Do(func() { p.stopped = p.stop() })
	return p.stopped
}

func (p *Proc) stop() StopResult {
	defer p.closeOutput()
	defer p.c.sweep()
	if !p.running() {
		return StopResult{}
	}
	res := StopResult{Terminated: true}
	p.c.terminate() // graceful (SIGTERM to the group on unix)
	if p.awaitExit(time.Now().Add(stopGrace)) {
		return res
	}
	res.Killed = true
	p.c.kill() // hard (SIGKILL to the group on unix)
	<-p.done
	p.awaitExit(time.Now().Add(reapWait))
	return res
}

// awaitOutput waits up to d for the output pipe to reach EOF, which it does
// once every process holding it has exited, and reports whether it did.
func (p *Proc) awaitOutput(d time.Duration) bool {
	if p.drained == nil {
		return true
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-p.drained:
		return true
	case <-timer.C:
		return false
	}
}

// closeOutput lets the output copy finish, up to outputWait, then closes
// atago's end of the pipe, which ends the copy if a process outside the group
// still holds the other end. Output is complete once it returns.
func (p *Proc) closeOutput() {
	if p.outR == nil {
		return
	}
	p.awaitOutput(outputWait)
	_ = p.outR.Close()
	<-p.drained
}

// running reports whether the leader or any other member of its process
// group is still running.
func (p *Proc) running() bool {
	select {
	case <-p.done:
	default:
		return true
	}
	return p.c.alive()
}

// awaitExit waits until running reports false, and reports whether that
// happened before the deadline. It takes a deadline rather than a context
// because teardown calls it when the scenario's context may be canceled.
func (p *Proc) awaitExit(deadline time.Time) bool {
	timer := time.NewTimer(time.Until(deadline))
	defer timer.Stop()
	select {
	case <-p.done:
	case <-timer.C:
		return false
	}
	return p.c.waitGone(deadline)
}

// Signal delivers the named POSIX signal (TERM, INT, HUP, USR1, USR2, KILL)
// to the service's whole process group (#23), consistent with the teardown
// kill semantics. Signaling a service that already exited is an error naming
// the service — a graceful-shutdown spec that signals a dead process is
// asserting against nothing. A service whose leader exited while the rest of
// its group runs has not exited: the signal reaches what is left.
//
// toLeader reports whether the process atago started was still running when
// the signal was sent. When it was not, the signal reached only what it left
// behind, and cannot be how it ended.
func (p *Proc) Signal(name string) (toLeader bool, err error) {
	if p == nil || p.c == nil {
		return false, diag.ServiceNotRunning.Errorf("service is not running")
	}
	if !p.running() {
		return false, diag.ServiceNotRunning.Errorf("service %q already exited", p.name)
	}
	// Recorded before it is sent: a scenario asking whether a suite service
	// crashed must not see the leader dead by the signal before the record
	// that explains it.
	var rec *sentSignal
	if n, ok := signalNumber(name); ok {
		rec = &sentSignal{num: n, toLeader: !p.LeaderExited()}
		p.mu.Lock()
		p.sent = append(p.sent, rec)
		p.mu.Unlock()
	}
	if err := p.c.signalByName(name); err != nil {
		if rec != nil {
			p.mu.Lock()
			p.sent = slices.DeleteFunc(p.sent, func(s *sentSignal) bool { return s == rec })
			p.mu.Unlock()
		}
		return false, err
	}
	return rec != nil && rec.toLeader, nil
}

// WaitExit blocks until the service has exited or timeout elapses, reporting
// whether it exited (#23). Exited means the whole process group: a worker
// that ignored the signal is still the service even when the leader is gone.
//
// It also ends when ctx does, returning ctx's error. A signal step waits here
// while the run is live, and a worker that ignores the signal would otherwise
// hold the canceled run for the whole timeout before teardown could stop it.
func (p *Proc) WaitExit(ctx context.Context, timeout time.Duration) (bool, error) {
	if p == nil || p.c == nil {
		return true, nil
	}
	deadline := time.Now().Add(timeout)
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case <-p.done:
	case <-timer.C:
		return false, nil
	case <-ctx.Done():
		return false, ctx.Err()
	}
	// The leader is gone; the rest of the group is watched in slices, so the
	// wait notices a cancellation within one slice.
	for {
		slice := time.Now().Add(exitWaitSlice)
		if slice.After(deadline) {
			slice = deadline
		}
		if p.c.waitGone(slice) {
			return true, nil
		}
		if !time.Now().Before(deadline) {
			return false, nil
		}
		if err := ctx.Err(); err != nil {
			return false, err
		}
	}
}

// exitWaitSlice is how long WaitExit watches the group between checks of its
// context.
const exitWaitSlice = 50 * time.Millisecond

// LeaderExited reports whether the process atago started has exited, whether
// or not other members of its group still run.
func (p *Proc) LeaderExited() bool {
	if p == nil || p.c == nil {
		return true
	}
	select {
	case <-p.done:
		return true
	default:
		return false
	}
}

// Exit is how the process atago started ended.
type Exit struct {
	// Code is the exit code in the convention every atago runner reports:
	// 128+N for a death by signal N on POSIX. It is what wait.exit_code is
	// compared against.
	Code int
	// Signal is the number of the signal that killed the process, or 0 when
	// it exited on its own. A process that ran `exit 143` has Code 143 and
	// Signal 0: it was not killed, whatever the number says.
	Signal int
	// Desc names the ending for a message, the signal by name.
	Desc string
}

// ExitStatus reports how the process atago started ended. ok is false while
// the process has not been reaped. It is the leader's status: the other
// members of the group are not atago's children, so their statuses are not
// atago's to read.
func (p *Proc) ExitStatus() (Exit, bool) {
	if !p.LeaderExited() || p.c == nil {
		return Exit{}, false
	}
	ps := p.c.cmd.ProcessState
	if ps == nil {
		return Exit{Code: -1, Desc: fmt.Sprintf("no exit status (%v)", p.waitErr)}, true
	}
	return Exit{Code: cmd.ExitCode(&exec.ExitError{ProcessState: ps}), Signal: killSignal(ps), Desc: describeExit(ps)}, true
}

// ShutDownBy reports whether e is how a service ends when it handles signal
// sig cleanly: it exits 0, or it is killed by sig itself. An exit code that
// merely equals 128+N is not a death by signal N, and a death by another
// signal, one an earlier step sent included, is not a shutdown on sig.
// toLeader is what Signal reported for sig: a signal sent after the process
// atago started had exited did not kill it, whatever signal it died by.
func ShutDownBy(e Exit, sig string, toLeader bool) bool {
	if e.Signal == 0 {
		return e.Code == 0
	}
	n, ok := signalNumber(sig)
	return ok && toLeader && e.Signal == n
}

// expectedExit reports whether e is an exit a service may end with when no
// step judged it: a clean exit, or a death by a signal a signal step sent it
// while it ran. Anything else (a non-zero exit, a crash) is a failure the
// scenario has to report.
func (p *Proc) expectedExit(e Exit) bool {
	if e.Signal == 0 {
		return e.Code == 0
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, s := range p.sent {
		if s.toLeader && e.Signal == s.num {
			return true
		}
	}
	return false
}

// MarkJudged records that a step judged the exit status, so UnexpectedExit
// does not judge it again.
func (p *Proc) MarkJudged() {
	p.mu.Lock()
	p.judged = true
	p.mu.Unlock()
}

// UnexpectedExit reports, once, a process atago started for a service that
// ended in a way no step judged and that is neither a clean exit nor a death
// by a signal a step sent it: a crash or a non-zero exit in the middle of a
// scenario. Its exit is final as soon as it happens, so it is judged then,
// whether or not other processes of its group still run: a launcher that
// exits 0 leaving its server running is fine, and one that exits 3 has failed
// whatever it left behind. It returns the exit description and true the first
// time, and false afterwards or while the process runs. It is safe to call
// from several scenarios at once: exactly one of them gets true.
func (p *Proc) UnexpectedExit() (string, bool) {
	if p == nil || p.c == nil {
		return "", false
	}
	e, ok := p.ExitStatus()
	if !ok {
		return "", false
	}
	p.mu.Lock()
	if p.judged {
		p.mu.Unlock()
		return "", false
	}
	p.judged = true
	p.mu.Unlock()
	if p.expectedExit(e) {
		return "", false
	}
	return e.Desc, true
}

// waitReady blocks until the readiness probe passes or its timeout elapses. A
// nil probe means "ready as soon as it is spawned".
func (p *Proc) waitReady(ctx context.Context, r *spec.Ready, workdir string) (string, error) {
	if r == nil {
		return "", nil
	}
	timeout := defaultReadyTimeout
	if r.Timeout != "" {
		d, err := time.ParseDuration(r.Timeout)
		if err != nil {
			return "", diag.InternalError.Errorf("invalid ready.timeout %q: %w", r.Timeout, err)
		}
		timeout = d
	}

	switch {
	case r.Delay != "":
		d, err := time.ParseDuration(r.Delay)
		if err != nil {
			return "", diag.InternalError.Errorf("invalid ready.delay %q: %w", r.Delay, err)
		}
		// Timeout is the ceiling on any readiness wait (documented on ready), so a
		// delay longer than the timeout can never be reached — wait only up to the
		// timeout and report the misconfiguration instead of stalling for the full
		// delay (a CI-hang hazard). A non-positive timeout means "unbounded".
		wait, cappedByTimeout := d, false
		if timeout > 0 && timeout < d {
			wait, cappedByTimeout = timeout, true
		}
		return "", p.waitDelay(ctx, wait, cappedByTimeout, timeout, r.Delay)
	case r.File != "":
		path, err := security.ResolveWorkdirPath("service.ready.file", workdir, r.File)
		if err != nil {
			return "", err
		}
		return p.waitFile(ctx, workdir, path, r.Store, timeout)
	case r.Port != "":
		// A bare port ("9997") makes every dial fail with "missing port in
		// address", which the probe swallows and then runs to the full timeout —
		// a slow, misleading failure. Reject a host-less value up front with a
		// clear message (":9997" for any host, "127.0.0.1:9997" for loopback).
		if _, _, err := net.SplitHostPort(r.Port); err != nil {
			return "", diag.BadEndpoint.Errorf("invalid ready.port %q (use host:port, e.g. 127.0.0.1:8080 or :8080): %w", r.Port, err)
		}
		dialer := readyPortDialer(timeout)
		return "", p.poll(ctx, timeout, func() bool {
			conn, err := dialer.DialContext(ctx, "tcp", r.Port)
			if err != nil {
				return false
			}
			_ = conn.Close()
			return true
		})
	case r.Log != "":
		re, err := regexp.Compile(r.Log)
		if err != nil {
			return "", diag.InternalError.Errorf("invalid ready.log regexp %q: %w", r.Log, err)
		}
		// Rescan only when new bytes arrived: the probe polls every 20ms, and
		// copying + re-matching the whole capture on every idle tick is
		// O(output²) across a readiness window for a chatty service. The
		// freshness signal must be the MONOTONIC written-byte total, not the
		// retained length — once a capped buffer reaches max_log_bytes its
		// length never changes again, and a length-based check would stop
		// rescanning exactly while the ready line is still streaming in.
		var lastTotal int64 = -1
		return "", p.poll(ctx, timeout, func() bool {
			n := p.out.TotalWritten()
			if n == lastTotal {
				return false
			}
			lastTotal = n
			return re.MatchString(p.out.String())
		})
	default:
		return "", nil
	}
}

// readReadyFile reads the ready file under the workdir's confinement. It is a
// variable so tests can script transient read failures that a real filesystem
// only produces under a race.
var readReadyFile = security.ReadFileNoFollow

// waitFile waits until path is a non-empty regular file, then returns its trimmed
// content when store is set (so the caller can bind a dynamic address).
//
// The probe neither stats nor reads through a symlink at path: a service that
// links the ready file to a host file would otherwise pass its content to later
// steps through the store. A refused entry keeps the wait going and is named
// when the wait times out.
//
// With store set, the read is part of the readiness check and is retried on
// every poll until timeout: on Windows a reader can hit a sharing violation
// while the writer renames the file into place or an antivirus scanner holds
// it open, and any reader can catch a file whose content is not flushed yet.
// Those are moments of the write, not failures, so a read error or blank
// content keeps the wait going, and only the timeout (naming the last read
// error) or the service exiting ends it.
func (p *Proc) waitFile(ctx context.Context, workdir, path, store string, timeout time.Duration) (string, error) {
	var (
		captured string
		lastErr  error
	)
	err := p.poll(ctx, timeout, func() bool {
		fi, err := security.StatNoFollow(workdir, path)
		if err != nil {
			if !errors.Is(err, fs.ErrNotExist) {
				lastErr = err
			}
			return false
		}
		// Only a regular file is a ready file. A directory has a nonzero size
		// on most POSIX filesystems, so the size test alone declared a service
		// ready the moment it created a directory at the path.
		if !fi.Mode().IsRegular() {
			lastErr = fmt.Errorf("%q is a %s, not a regular file", path, fskind.Name(fi.Mode()))
			return false
		}
		if fi.Size() == 0 {
			return false
		}
		if store == "" {
			return true
		}
		data, err := readReadyFile(workdir, path)
		if err != nil {
			lastErr = err
			return false
		}
		captured = strings.TrimSpace(string(data))
		return captured != ""
	})
	if err != nil {
		if lastErr != nil {
			return "", fmt.Errorf("%w (last read of ready file %q: %w)", err, path, lastErr)
		}
		return "", err
	}
	return captured, nil
}

// waitDelay waits out a ready.delay of wait. The service fails readiness when
// it exits during the window: that is, when every process of its group has.
// A leader that exited while the rest of its group runs (a launcher that
// started the real server and returned) has not ended the service, so the
// wait goes on, and only the group's liveness can end it early.
func (p *Proc) waitDelay(ctx context.Context, wait time.Duration, cappedByTimeout bool, timeout time.Duration, delay string) error {
	timer := time.NewTimer(wait)
	defer timer.Stop()
	done := p.done
	var (
		ticker *time.Ticker
		tick   <-chan time.Time
	)
	defer func() {
		if ticker != nil {
			ticker.Stop()
		}
	}()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-done:
			// From now on the group's liveness decides, polled: nothing
			// notifies atago when a process it is not the parent of exits.
			done = nil
			ticker = time.NewTicker(pollInterval)
			tick = ticker.C
		case <-tick:
		case <-timer.C:
			if cappedByTimeout {
				return diag.ReadinessTimeout.Errorf("timed out after %s waiting for readiness (ready.delay %s exceeds ready.timeout)", timeout, delay)
			}
			// The delay elapsed with the service still running, unless it
			// ended in the same instant; check once more so a crash at the
			// boundary is not missed.
			if !p.running() {
				return p.exitedEarly()
			}
			return nil
		}
		if done == nil && !p.running() {
			// The process exited during the delay window: it is not ready,
			// matching how the file/port/log probes detect an early exit.
			// Without this, a command that crashes (e.g. `exit 3`) during the
			// delay was reported READY and the scenario ran against a dead peer.
			return p.exitedEarly()
		}
	}
}

// readyPortAttempt bounds one ready.port connection attempt. It has to cover a
// real round trip, not just loopback: a peer in a container or VM, or a loaded
// CI machine, takes well over the poll interval to answer a SYN. A refused
// connect still returns at once, so a longer bound does not slow the probe
// while the service is starting.
const readyPortAttempt = time.Second

// readyPortDialer is the dialer a ready.port probe connects with, made when
// the wait starts. One attempt gets readyPortAttempt, and no attempt runs past
// the end of the readiness timeout.
func readyPortDialer(timeout time.Duration) *net.Dialer {
	d := &net.Dialer{Timeout: readyPortAttempt}
	if timeout > 0 {
		d.Deadline = time.Now().Add(timeout)
		d.Timeout = min(d.Timeout, timeout)
	}
	return d
}

// poll calls check every pollInterval until it returns true, the service exits,
// the timeout elapses, or ctx is canceled. A non-positive timeout means
// "unbounded" (matching the documented ready semantics and the delay probe): the
// deadline channel stays nil so it never fires, and the wait is bounded only by
// the process staying alive or the scenario context. Without this, ready.timeout
// "0" made the file/port/log probes fail immediately via a zero-duration timer,
// contradicting the delay probe which already treated 0 as unbounded.
//
// The service has exited when every process of its group has. A leader that
// exited while the rest of its group runs (a launcher that started the real
// server and returned) has not ended it, so polling goes on until the probe
// passes or the group is gone; the error then still names how the leader
// ended.
func (p *Proc) poll(ctx context.Context, timeout time.Duration, check func() bool) error {
	var deadlineC <-chan time.Time
	if timeout > 0 {
		deadline := time.NewTimer(timeout)
		defer deadline.Stop()
		deadlineC = deadline.C
	}
	tick := time.NewTicker(pollInterval)
	defer tick.Stop()
	done := p.done
	for {
		if check() {
			return nil
		}
		select {
		case <-done:
			done = nil
		case <-deadlineC:
			return diag.ReadinessTimeout.Errorf("timed out after %s waiting for readiness", timeout)
		case <-ctx.Done():
			return ctx.Err()
		case <-tick.C:
		}
		if done == nil && !p.running() {
			// One last check: the signal we waited for may have appeared as the
			// process exited (e.g. a single-shot server that writes its ready file
			// then keeps serving, or that already finished). Its last output
			// may still be in the pipe.
			p.awaitOutput(outputWait)
			if check() {
				return nil
			}
			return p.exitedEarly()
		}
	}
}

// syncBuffer is a bytes.Buffer safe for concurrent writes (the process's output
// goroutine) and reads (the log readiness probe). cap bounds retention: once
// the buffer exceeds it, the OLDEST bytes are dropped (every consumer — the
// readiness excerpt, the preserved log artifact — wants the tail) and String
// prepends an honest truncation notice so a capped log never reads as
// complete. A zero cap means unbounded (only tests construct that).
type syncBuffer struct {
	mu      sync.Mutex
	buf     bytes.Buffer
	cap     int
	dropped int64
	total   int64
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	n, err := b.buf.Write(p)
	b.total += int64(n)
	if b.cap > 0 && b.buf.Len() > b.cap {
		over := b.buf.Len() - b.cap
		b.buf.Next(over) // discard the oldest bytes
		b.dropped += int64(over)
	}
	return n, err
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.dropped > 0 {
		return fmt.Sprintf("[atago] earlier output truncated (%d bytes dropped, max_log_bytes %d)\n%s", b.dropped, b.cap, b.buf.String())
	}
	return b.buf.String()
}

// TotalWritten reports the monotonic count of bytes ever written, letting the
// log probe skip rescans when nothing new arrived. The retained length is
// useless for that: it stops changing the moment the buffer reaches its cap.
func (b *syncBuffer) TotalWritten() int64 {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.total
}
