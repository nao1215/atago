package service

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/nao1215/atago/internal/spec"
)

func skipWindows(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("relies on POSIX process groups / signals; Windows teardown is covered by the portable tests")
	}
}

// The helpers below spell service commands for both shells (service.Shell maps
// to /bin/sh on POSIX and cmd.exe on Windows), so most tests run on every OS.

// sleepCmd returns a silent shell command that blocks ~sec seconds. Windows has
// no sleep; ping -n waits ~1s between echoes and >nul keeps it quiet.
func sleepCmd(sec int) string {
	if runtime.GOOS == "windows" {
		return fmt.Sprintf("ping -n %d 127.0.0.1 >nul", sec+1)
	}
	return fmt.Sprintf("sleep %d", sec)
}

// publishThenIdle writes content into the workdir-relative file, then idles —
// the way a server publishes its bound address and keeps serving. cmd.exe's
// echo adds a trailing space + CRLF, which ready.store trims.
func publishThenIdle(content, file string, sec int) string {
	if runtime.GOOS == "windows" {
		return fmt.Sprintf("echo %s >%s& %s", content, file, sleepCmd(sec))
	}
	return fmt.Sprintf("printf '%s' > %s; %s", content, file, sleepCmd(sec))
}

// echoThenIdle prints msg, then idles.
func echoThenIdle(msg string, sec int) string {
	if runtime.GOOS == "windows" {
		return fmt.Sprintf("echo %s& %s", msg, sleepCmd(sec))
	}
	return fmt.Sprintf("echo %s; %s", msg, sleepCmd(sec))
}

// TestStart_FileReadinessCapturesContent covers the canonical pattern: a server
// publishes its (ephemeral) address to a file, and the spec captures it.
func TestStart_FileReadinessCapturesContent(t *testing.T) {
	wd := t.TempDir()
	svc := &spec.Service{
		Name:    "addr",
		Shell:   spec.Bool(true),
		Command: publishThenIdle("127.0.0.1:54321", "ready.txt", 5),
		Ready:   &spec.Ready{File: "ready.txt", Store: "addr", Timeout: "5s"},
	}
	p, captured, err := Start(context.Background(), svc, wd)
	if err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	defer p.Stop()
	if captured != "127.0.0.1:54321" {
		t.Errorf("captured = %q, want 127.0.0.1:54321", captured)
	}
}

// TestStart_ReadyFileTraversalRejected proves a ready.file path may not point
// outside the scenario workdir.
func TestStart_ReadyFileTraversalRejected(t *testing.T) {
	wd := t.TempDir()
	svc := &spec.Service{
		Name:    "s",
		Shell:   spec.Bool(true),
		Command: sleepCmd(5),
		Ready:   &spec.Ready{File: "../ready.txt", Timeout: "5s"},
	}
	p, _, err := Start(context.Background(), svc, wd)
	if p != nil {
		p.Stop()
	}
	if err == nil {
		t.Fatal("ready.file escaping the workdir was accepted")
	}
	if !strings.Contains(err.Error(), "escapes the scenario workdir") {
		t.Errorf("error %q should explain the containment failure", err)
	}
}

// Regression for issue #19: a silent service that never becomes ready must not
// produce a dangling "--- service output ---" header with nothing after it.
func TestStart_ReadinessErrorOmitsEmptyOutput(t *testing.T) {
	wd := t.TempDir()
	svc := &spec.Service{
		Name:    "silent",
		Shell:   spec.Bool(true),
		Command: sleepCmd(5), // prints nothing, never creates the ready file
		Ready:   &spec.Ready{File: "never.txt", Timeout: "150ms"},
	}
	_, _, err := Start(context.Background(), svc, wd)
	if err == nil {
		t.Fatal("Start() error = nil, want readiness timeout")
	}
	if strings.Contains(err.Error(), "--- service output ---") {
		t.Errorf("readiness error has a dangling output header for a silent service:\n%s", err)
	}
	if !strings.Contains(err.Error(), "not ready") {
		t.Errorf("error should mention 'not ready': %v", err)
	}
}

// TestStart_DelayReadyDetectsEarlyExit is a regression: a `ready.delay` service
// whose command exits during the delay window must fail readiness, not be
// reported ready — otherwise the scenario runs against a dead peer. The
// file/port/log probes already detect early exit; the delay branch did not.
func TestStart_DelayReadyDetectsEarlyExit(t *testing.T) {
	wd := t.TempDir()
	svc := &spec.Service{
		Name:    "crasher",
		Shell:   spec.Bool(true),
		Command: "exit 3", // exits immediately, well within the delay
		Ready:   &spec.Ready{Delay: "2s"},
	}
	_, _, err := Start(context.Background(), svc, wd)
	if err == nil {
		t.Fatal("Start() error = nil, want 'exited before it became ready'")
	}
	if !strings.Contains(err.Error(), "exited before it became ready") {
		t.Errorf("error = %v, want it to report the early exit", err)
	}
	// The status is the first thing an author needs: 127 is a missing binary and
	// 1 is a config error, and "it exited" tells them neither.
	if !strings.Contains(err.Error(), "exit status 3") {
		t.Errorf("error = %v, want it to name the exit status the service died with", err)
	}
}

// TestStart_DelayBoundedByTimeout is a regression: ready.timeout must bound the
// ready.delay wait, as the docs promise ("Timeout bounds the readiness wait").
// A delay longer than the timeout was waited out in full — a spec with
// delay: 5s, timeout: 100ms stalled for 5 seconds, a CI-hang hazard.
func TestStart_DelayBoundedByTimeout(t *testing.T) {
	skipWindows(t)
	wd := t.TempDir()
	svc := &spec.Service{
		Name:    "slow",
		Shell:   spec.Bool(true),
		Command: sleepCmd(5), // stays alive well past both the delay and the timeout
		Ready:   &spec.Ready{Delay: "5s", Timeout: "100ms"},
	}
	start := time.Now()
	_, _, err := Start(context.Background(), svc, wd)
	elapsed := time.Since(start)
	if err == nil {
		t.Fatal("Start() error = nil, want a readiness timeout (delay exceeds timeout)")
	}
	if elapsed > 2*time.Second {
		t.Errorf("Start waited %s; ready.timeout 100ms must bound the 5s ready.delay", elapsed)
	}
}

// TestStart_ZeroTimeoutReadinessIsUnbounded is a regression: ready.timeout "0"
// documents an unbounded readiness wait, and the delay probe already honored it,
// but the file/port/log probes handed 0 straight to a zero-duration timer and
// failed on the first tick. A ready file that appears shortly after start must
// still be detected under timeout "0", not lose a race to an instant timeout.
func TestStart_ZeroTimeoutReadinessIsUnbounded(t *testing.T) {
	skipWindows(t)
	wd := t.TempDir()
	svc := &spec.Service{
		Name:  "late",
		Shell: spec.Bool(true),
		// Publish the ready file only after a short delay, so the first poll check
		// misses it — exactly the case a zero-duration timer would fail instantly.
		Command: "sleep 0.3; printf '127.0.0.1:5555' > ready.txt; " + sleepCmd(5),
		Ready:   &spec.Ready{File: "ready.txt", Store: "addr", Timeout: "0"},
	}
	start := time.Now()
	p, captured, err := Start(context.Background(), svc, wd)
	if err != nil {
		t.Fatalf("Start() with ready.timeout 0 error = %v; want an unbounded wait to detect the late file", err)
	}
	defer p.Stop()
	if captured != "127.0.0.1:5555" {
		t.Errorf("captured = %q, want the published address", captured)
	}
	if elapsed := time.Since(start); elapsed < 200*time.Millisecond {
		t.Errorf("returned after %s; a zero timeout must wait for the file, not return before it appears", elapsed)
	}
}

// TestStart_BarePortReadyRejected is a regression: a host-less ready.port must
// fail fast with a clear message, not swallow "missing port in address" and run
// to the full readiness timeout.
func TestStart_BarePortReadyRejected(t *testing.T) {
	wd := t.TempDir()
	svc := &spec.Service{
		Name:    "svc",
		Shell:   spec.Bool(true),
		Command: sleepCmd(5),
		Ready:   &spec.Ready{Port: "9997", Timeout: "5s"}, // no host
	}
	start := time.Now()
	_, _, err := Start(context.Background(), svc, wd)
	if err == nil {
		t.Fatal("Start() error = nil, want an invalid-port error")
	}
	if !strings.Contains(err.Error(), "invalid ready.port") {
		t.Errorf("error = %v, want it to name the invalid ready.port", err)
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Errorf("took %s; a bare port must fail fast, not run to the readiness timeout", elapsed)
	}
}

// On a readiness failure, Start returns the stopped Proc so the caller can still
// read its captured output to preserve it as a log artifact (#51).
func TestStart_ReadinessFailureReturnsProcForLogCapture(t *testing.T) {
	wd := t.TempDir()
	svc := &spec.Service{
		Name:    "chatty",
		Shell:   spec.Bool(true),
		Command: echoThenIdle("booting-up", 5),
		Ready:   &spec.Ready{File: "never.txt", Timeout: "150ms"},
	}
	p, _, err := Start(context.Background(), svc, wd)
	if err == nil {
		t.Fatal("Start() error = nil, want readiness timeout")
	}
	if p == nil {
		t.Fatal("Start() proc = nil on readiness failure, want the stopped proc for log capture")
	}
	if p.Name() != "chatty" {
		t.Errorf("proc name = %q", p.Name())
	}
	if !strings.Contains(p.Output(), "booting-up") {
		t.Errorf("proc output = %q, want the captured output", p.Output())
	}
}

// A service that DID print output keeps the output block in its readiness error.
func TestStart_ReadinessErrorKeepsNonEmptyOutput(t *testing.T) {
	wd := t.TempDir()
	svc := &spec.Service{
		Name:    "chatty",
		Shell:   spec.Bool(true),
		Command: echoThenIdle("starting up", 5),
		Ready:   &spec.Ready{File: "never.txt", Timeout: "150ms"},
	}
	_, _, err := Start(context.Background(), svc, wd)
	if err == nil {
		t.Fatal("Start() error = nil, want readiness timeout")
	}
	if !strings.Contains(err.Error(), "--- service output ---") || !strings.Contains(err.Error(), "starting up") {
		t.Errorf("readiness error should include the captured output:\n%s", err)
	}
}

// TestStart_FileReadinessWithoutStore waits but captures nothing.
func TestStart_FileReadinessWithoutStore(t *testing.T) {
	wd := t.TempDir()
	svc := &spec.Service{
		Name:    "f",
		Shell:   spec.Bool(true),
		Command: publishThenIdle("up", "ready.txt", 5),
		Ready:   &spec.Ready{File: "ready.txt"},
	}
	p, captured, err := Start(context.Background(), svc, wd)
	if err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	defer p.Stop()
	if captured != "" {
		t.Errorf("captured = %q, want empty", captured)
	}
}

// TestStart_LogReadiness waits for a regexp on combined output.
func TestStart_LogReadiness(t *testing.T) {
	wd := t.TempDir()
	svc := &spec.Service{
		Name:    "log",
		Shell:   spec.Bool(true),
		Command: echoThenIdle("now listening on 127.0.0.1", 5),
		Ready:   &spec.Ready{Log: "listening on", Timeout: "5s"},
	}
	p, _, err := Start(context.Background(), svc, wd)
	if err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	defer p.Stop()
	if got := p.Output(); got == "" {
		t.Error("expected captured output, got empty")
	}
}

// TestStart_DelayReadiness waits a fixed duration.
func TestStart_DelayReadiness(t *testing.T) {
	wd := t.TempDir()
	start := time.Now()
	svc := &spec.Service{
		Name:    "d",
		Shell:   spec.Bool(true),
		Command: sleepCmd(5),
		Ready:   &spec.Ready{Delay: "100ms"},
	}
	p, _, err := Start(context.Background(), svc, wd)
	if err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	defer p.Stop()
	if elapsed := time.Since(start); elapsed < 100*time.Millisecond {
		t.Errorf("returned after %s, want >= 100ms", elapsed)
	}
}

// TestStart_NoReadinessProbe returns as soon as the process is spawned.
func TestStart_NoReadinessProbe(t *testing.T) {
	wd := t.TempDir()
	svc := &spec.Service{Name: "n", Shell: spec.Bool(true), Command: sleepCmd(5)}
	p, captured, err := Start(context.Background(), svc, wd)
	if err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	defer p.Stop()
	if captured != "" || p.Name() != "n" {
		t.Errorf("unexpected captured=%q name=%q", captured, p.Name())
	}
}

// TestStart_TimeoutWhenNeverReady fails when the readiness signal never arrives.
func TestStart_TimeoutWhenNeverReady(t *testing.T) {
	wd := t.TempDir()
	svc := &spec.Service{
		Name:    "slow",
		Shell:   spec.Bool(true),
		Command: sleepCmd(5),
		Ready:   &spec.Ready{File: "never.txt", Timeout: "150ms"},
	}
	_, _, err := Start(context.Background(), svc, wd)
	if err == nil {
		t.Fatal("Start() error = nil, want timeout error")
	}
}

// TestStart_ExitedBeforeReady fails fast (does not wait the full timeout) when
// the process dies before publishing readiness.
func TestStart_ExitedBeforeReady(t *testing.T) {
	wd := t.TempDir()
	start := time.Now()
	svc := &spec.Service{
		Name:    "dies",
		Shell:   spec.Bool(true),
		Command: `exit 1`,
		Ready:   &spec.Ready{File: "ready.txt", Timeout: "10s"},
	}
	_, _, err := Start(context.Background(), svc, wd)
	if err == nil {
		t.Fatal("Start() error = nil, want exited-before-ready error")
	}
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Errorf("took %s; should fail fast when the process exits", elapsed)
	}
}

// TestStart_InvalidCommand reports a start failure.
func TestStart_InvalidCommand(t *testing.T) {
	wd := t.TempDir()
	svc := &spec.Service{Name: "bad", Command: "definitely-not-a-real-binary-xyz"}
	_, _, err := Start(context.Background(), svc, wd)
	if err == nil {
		t.Fatal("Start() error = nil, want failure for a missing binary")
	}
}

// TestStart_BadDuration rejects an unparseable readiness duration.
func TestStart_BadDuration(t *testing.T) {
	wd := t.TempDir()
	svc := &spec.Service{
		Name:    "x",
		Shell:   spec.Bool(true),
		Command: sleepCmd(5),
		Ready:   &spec.Ready{Delay: "notaduration"},
	}
	if _, _, err := Start(context.Background(), svc, wd); err == nil {
		t.Fatal("expected error for bad delay duration")
	}
}

// TestStart_PortReadiness waits until a TCP port accepts a connection. A Go
// listener stands in for the service's socket; the service process itself just
// idles, so readiness is decided purely by the port probe.
func TestStart_PortReadiness(t *testing.T) {
	var lc net.ListenConfig
	ln, err := lc.Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer ln.Close()
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			_ = c.Close()
		}
	}()

	wd := t.TempDir()
	svc := &spec.Service{
		Name:    "port",
		Shell:   spec.Bool(true),
		Command: sleepCmd(5),
		Ready:   &spec.Ready{Port: ln.Addr().String(), Timeout: "5s"},
	}
	p, _, err := Start(context.Background(), svc, wd)
	if err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	defer p.Stop()
}

// TestStart_PortReadinessTimeout times out when nothing listens.
func TestStart_PortReadinessTimeout(t *testing.T) {
	wd := t.TempDir()
	svc := &spec.Service{
		Name:    "noport",
		Shell:   spec.Bool(true),
		Command: sleepCmd(5),
		// Port 1 on localhost is not listening in the sandbox.
		Ready: &spec.Ready{Port: "127.0.0.1:1", Timeout: "150ms"},
	}
	if _, _, err := Start(context.Background(), svc, wd); err == nil {
		t.Fatal("expected timeout waiting for an unbound port")
	}
}

// TestStop_TerminatesChildren verifies the whole process group is torn down: a
// shell that backgrounds a child writing to a file must stop writing after Stop.
// TestStop_TerminatesChildTree proves Stop tears down the WHOLE process tree, not
// just the service's leader: a surviving grandchild would keep appending to the
// marker after Stop. It runs on every OS by re-executing the test binary as the
// service (the os/exec test idiom) instead of a shell one-liner, so the same
// assertion covers the POSIX process-group kill and the Windows job-object kill.
func TestStop_TerminatesChildTree(t *testing.T) {
	wd := t.TempDir()
	marker := filepath.Join(wd, "tick")
	svc := &spec.Service{
		Name:    "tree",
		Command: helperServiceCommand(),
		Env:     helperEnv("parent", marker),
		Ready:   &spec.Ready{Log: "ready", Timeout: "10s"},
	}
	p, _, err := Start(context.Background(), svc, wd)
	if err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	// The parent announces "ready", then (after the job assignment has landed)
	// spawns the ticking grandchild — give it time to write a few ticks.
	time.Sleep(900 * time.Millisecond)
	if n := fileLen(marker); n == 0 {
		p.Stop()
		t.Fatal("grandchild never ticked; the test's process tree never came up")
	}
	p.Stop()
	time.Sleep(150 * time.Millisecond) // let any survivor tick once
	mid := fileLen(marker)
	time.Sleep(500 * time.Millisecond)
	if after := fileLen(marker); after != mid {
		t.Errorf("grandchild kept writing after Stop: %d -> %d bytes (tree not fully killed)", mid, after)
	}
}

// fileLen returns the byte length of a file, or 0 if it cannot be read.
func fileLen(path string) int {
	b, err := os.ReadFile(path)
	if err != nil {
		return 0
	}
	return len(b)
}

// helperServiceCommand is the command string that runs the test binary as the
// service under test. The path is double-quoted so a space survives the runner's
// argv tokenizer on both shells.
func helperServiceCommand() string {
	return `"` + os.Args[0] + `" -test.run=TestHelperProcess`
}

// helperEnv builds the environment that selects a TestHelperProcess mode.
func helperEnv(mode, marker string) map[string]string {
	return map[string]string{"ATAGO_SVC_HELPER": mode, "ATAGO_SVC_MARKER": marker}
}

// TestHelperProcess is not a real test: TestStop_TerminatesChildTree re-executes
// the test binary as the service under test to build a real process tree on every
// OS. With no ATAGO_SVC_HELPER set (a normal `go test` run) it is an instant
// no-op. Mode "parent" announces readiness, IMMEDIATELY spawns a "grandchild",
// then idles — the immediate spawn deliberately stresses the case where a child
// appears before any post-Start bookkeeping, which race-free teardown must still
// reap. Mode "grandchild" appends to the marker forever, so a survivor of Stop
// keeps the file growing.
func TestHelperProcess(t *testing.T) {
	marker := os.Getenv("ATAGO_SVC_MARKER")
	switch os.Getenv("ATAGO_SVC_HELPER") {
	case "grandchild":
		// Append forever, but self-terminate after ~30s so a tree-kill regression
		// leaves no lingering process behind — the assertion fires within ~2s.
		for i := 0; i < 600; i++ {
			if f, err := os.OpenFile(marker, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644); err == nil {
				_, _ = f.WriteString("tick\n")
				_ = f.Close()
			}
			time.Sleep(50 * time.Millisecond)
		}
	case "parent":
		// Spawn the grandchild first thing, before announcing readiness, so it is
		// alive well before Stop and exercises the immediate-child-spawn path.
		child := exec.CommandContext(context.Background(), os.Args[0], "-test.run=TestHelperProcess")
		child.Env = append(os.Environ(), "ATAGO_SVC_HELPER=grandchild", "ATAGO_SVC_MARKER="+marker)
		_ = child.Start()
		fmt.Println("ready")         // service readiness
		time.Sleep(60 * time.Second) // idle until teardown kills the tree; self-exit is the backstop
	}
}

// TestStop_EscalatesToKill covers the hard-kill path: a service that traps and
// ignores SIGTERM must still be torn down (Stop escalates to SIGKILL after the
// grace period).
func TestStop_EscalatesToKill(t *testing.T) {
	skipWindows(t)
	wd := t.TempDir()
	svc := &spec.Service{
		Name:  "stubborn",
		Shell: spec.Bool(true),
		// Ignore SIGTERM, then idle. Only SIGKILL can stop it.
		Command: `trap '' TERM; echo ready; while true; do sleep 1; done`,
		Ready:   &spec.Ready{Log: "ready", Timeout: "5s"},
	}
	p, _, err := Start(context.Background(), svc, wd)
	if err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	done := make(chan struct{})
	go func() { p.Stop(); close(done) }()
	select {
	case <-done:
	case <-time.After(8 * time.Second):
		t.Fatal("Stop() did not escalate to SIGKILL for a SIGTERM-ignoring service")
	}
}

// TestStop_Idempotent is a no-op on a nil/stopped proc.
func TestStop_Idempotent(t *testing.T) {
	var nilProc *Proc
	nilProc.Stop() // must not panic

	wd := t.TempDir()
	svc := &spec.Service{Name: "n", Shell: spec.Bool(true), Command: sleepCmd(5)}
	p, _, err := Start(context.Background(), svc, wd)
	if err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	p.Stop()
	p.Stop() // second call is a no-op
}

// TestStart_ContextCancellation tears the service down when ctx is canceled.
func TestStart_ContextCancellation(t *testing.T) {
	wd := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	svc := &spec.Service{Name: "c", Shell: spec.Bool(true), Command: sleepCmd(30)}
	p, _, err := Start(ctx, svc, wd)
	if err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	cancel()
	done := make(chan struct{})
	go func() { p.Stop(); close(done) }()
	select {
	case <-done:
	case <-time.After(8 * time.Second):
		t.Fatal("Stop() did not return after context cancellation")
	}
}

// TestSyncBuffer_CapRetainsTail guards the max_log_bytes retention contract: a
// chatty service must not grow atago's memory without bound (suite-level
// services live for the whole run, and --parallel multiplies scenario
// services), so the capture keeps only the newest bytes up to the cap and says
// so. Every consumer — the readiness-failure excerpt, the preserved log
// artifact (#51) — only ever needs the tail.
func TestSyncBuffer_CapRetainsTail(t *testing.T) {
	t.Parallel()
	b := &syncBuffer{cap: 16}
	for i := 0; i < 10; i++ {
		if _, err := b.Write([]byte("0123456789")); err != nil {
			t.Fatal(err)
		}
	}
	out := b.String()
	if !strings.Contains(out, "earlier output truncated") {
		t.Errorf("Output = %q, want a truncation notice so a capped log never reads as complete", out)
	}
	if !strings.HasSuffix(out, "0123456789") {
		t.Errorf("Output = %q, want the NEWEST bytes retained", out)
	}
	if tail := strings.SplitN(out, "\n", 2); len(tail) == 2 && len(tail[1]) > 16 {
		t.Errorf("retained tail is %d bytes, want at most the 16-byte cap", len(tail[1]))
	}

	// Under the cap: no trimming, no notice.
	small := &syncBuffer{cap: 64}
	if _, err := small.Write([]byte("hello")); err != nil {
		t.Fatal(err)
	}
	if got := small.String(); got != "hello" {
		t.Errorf("Output = %q, want untouched content under the cap", got)
	}
}

// TestStart_MaxLogBytesCapsOutput proves the spec key reaches the capture: a
// service that writes more than its declared max_log_bytes retains only the
// tail, and its readiness (a log probe on RECENT output) still works.
func TestStart_MaxLogBytesCapsOutput(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("uses a POSIX shell one-liner")
	}
	svc := &spec.Service{
		Name:        "chatty",
		Command:     `sh -c 'i=0; while [ $i -lt 200 ]; do echo "noise line $i"; i=$((i+1)); done; echo READY-NOW; sleep 5'`,
		Shell:       spec.Bool(true),
		MaxLogBytes: 256,
		Ready:       &spec.Ready{Log: "READY-NOW", Timeout: "5s"},
	}
	p, _, err := Start(context.Background(), svc, t.TempDir())
	if err != nil {
		t.Fatalf("Start: %v (output=%q)", err, outputOf(p))
	}
	defer p.Stop()
	out := p.Output()
	if !strings.Contains(out, "READY-NOW") {
		t.Errorf("Output = %q, want the recent READY line retained", out)
	}
	if strings.Contains(out, "noise line 0\n") {
		t.Errorf("Output = %q, want the oldest lines trimmed by the 256-byte cap", out)
	}
	if !strings.Contains(out, "earlier output truncated") {
		t.Errorf("Output = %q, want the truncation notice", out)
	}
}

func outputOf(p *Proc) string {
	if p == nil {
		return ""
	}
	return p.Output()
}

// TestSyncBuffer_TotalWrittenIsMonotonic guards the log-probe freshness signal
// against the capped-buffer trap that flaked on macOS CI: once the buffer
// reaches its cap, its retained LENGTH never changes again, so a length-based
// "did anything new arrive?" check stops rescanning exactly while the ready
// line is still streaming in. The written-byte total must keep growing.
func TestSyncBuffer_TotalWrittenIsMonotonic(t *testing.T) {
	t.Parallel()
	b := &syncBuffer{cap: 8}
	var prev int64
	for i := 0; i < 5; i++ {
		if _, err := b.Write([]byte("0123456789")); err != nil {
			t.Fatal(err)
		}
		if got := b.TotalWritten(); got <= prev {
			t.Fatalf("write %d: TotalWritten = %d, want > %d (must grow past the cap)", i, got, prev)
		} else {
			prev = got
		}
	}
	if prev != 50 {
		t.Errorf("TotalWritten = %d, want 50 (every written byte counted)", prev)
	}
}

// TestReadyPortDialer_ReachesAPeerBeyondFiveMilliseconds is the regression for
// the ready.port probe giving each connection attempt the 5ms poll interval.
// A peer whose round trip is longer than that (a service in a container or VM,
// a loaded CI machine) never completed a connect inside one attempt, so the
// probe ran out the whole readiness timeout against a listener that was up.
// Under netem with a 20ms round trip the probe failed every attempt. Here the
// dialer's control hook adds the same 20ms before the connect, which counts
// against the attempt's timeout exactly as a slow handshake does.
func TestReadyPortDialer_ReachesAPeerBeyondFiveMilliseconds(t *testing.T) {
	t.Parallel()
	var lc net.ListenConfig
	ln, err := lc.Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			_ = c.Close()
		}
	}()
	d := readyPortDialer(3 * time.Second)
	d.ControlContext = func(context.Context, string, string, syscall.RawConn) error {
		time.Sleep(20 * time.Millisecond)
		return nil
	}
	conn, err := d.DialContext(context.Background(), "tcp", ln.Addr().String())
	if err != nil {
		t.Fatalf("a connect that takes 20ms failed: %v", err)
	}
	_ = conn.Close()
}

// TestReadyPortDialer_StaysWithinTheReadinessTimeout keeps the other side: one
// attempt never outlasts a short readiness timeout.
func TestReadyPortDialer_StaysWithinTheReadinessTimeout(t *testing.T) {
	t.Parallel()
	start := time.Now()
	d := readyPortDialer(200 * time.Millisecond)
	if d.Timeout > 200*time.Millisecond {
		t.Errorf("per-attempt timeout = %s, want at most the 200ms readiness timeout", d.Timeout)
	}
	if d.Deadline.IsZero() || d.Deadline.After(start.Add(time.Second)) {
		t.Errorf("deadline = %v, want the end of the 200ms readiness wait", d.Deadline)
	}
	if d := readyPortDialer(0); d.Timeout <= 0 {
		t.Errorf("per-attempt timeout with an unbounded readiness wait = %s, want a positive bound", d.Timeout)
	}
}
