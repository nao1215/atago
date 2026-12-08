// Package ssh implements the SSH runner: a `run` step naming an ssh runner
// executes its command on a remote host over SSH, capturing stdout, stderr, and
// the exit code as a runner.Result. It is the atago
// counterpart to runn's SSH runner and builds on golang.org/x/crypto/ssh — the
// same transport runn uses — driven entirely by the runner's declared
// connection fields (no ~/.ssh/config dependency, so runs stay reproducible).
package ssh

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"

	"github.com/nao1215/atago/internal/diag"
	"github.com/nao1215/atago/internal/fsread"
	"github.com/nao1215/atago/internal/runner"
)

// Config is the resolved configuration for an ssh runner.
type Config struct {
	// Addr is the remote endpoint; a bare host gets the default port 22.
	Addr string
	// User is the login user (required).
	User string
	// Password, when set, enables password authentication.
	Password string
	// KeyFile, when set, is the path to a private key for public-key auth.
	KeyFile string
	// KnownHosts, when set, is a known_hosts file used to verify the host key.
	KnownHosts string
	// InsecureHostKey must be set to connect with an empty KnownHosts (host-key
	// verification disabled, for test/lab infrastructure). Without it an empty
	// KnownHosts is a configuration error, so the insecure mode is opt-in rather
	// than a silent MITM-able default (issue #17).
	InsecureHostKey bool
	// Timeout bounds connection establishment: the TCP connect, the SSH
	// handshake and authentication. Zero means only ctx bounds them. Each
	// command gets its bound from the caller's context.
	Timeout time.Duration
}

// Runner holds a live SSH connection for one ssh runner.
type Runner struct {
	client *ssh.Client
}

// Open dials the host and authenticates, returning a connected runner. ctx
// bounds the whole of it along with cfg.Timeout: a peer that accepts the
// connection and then stalls (no banner, no answer to the key exchange or to
// authentication) is cut off instead of holding the step.
func Open(ctx context.Context, cfg Config) (*Runner, error) {
	if cfg.User == "" {
		return nil, diag.RunnerConfigIncomplete.Errorf("ssh runner requires a user")
	}
	auth, err := authMethods(cfg)
	if err != nil {
		return nil, err
	}
	hostKey, err := hostKeyCallback(cfg.KnownHosts, cfg.InsecureHostKey)
	if err != nil {
		return nil, err
	}
	clientCfg := &ssh.ClientConfig{
		User:            cfg.User,
		Auth:            auth,
		HostKeyCallback: hostKey,
	}
	client, err := dial(ctx, withDefaultPort(cfg.Addr), clientCfg, cfg.Timeout)
	if err != nil {
		return nil, diag.ConnectFailed.Errorf("ssh dial %s: %w", cfg.Addr, err)
	}
	return &Runner{client: client}, nil
}

// dial connects and runs the SSH handshake under one bound. ssh.Dial applies
// ClientConfig.Timeout to the TCP connect only, and the handshake that follows
// reads with no deadline at all, so the connection gets a deadline for the
// handshake and is closed if ctx ends first. Both are lifted once the client
// is up: the connection then lives for the rest of the scenario.
func dial(ctx context.Context, addr string, clientCfg *ssh.ClientConfig, timeout time.Duration) (*ssh.Client, error) {
	d := net.Dialer{Timeout: timeout}
	conn, err := d.DialContext(ctx, "tcp", addr)
	if err != nil {
		return nil, err
	}
	if timeout > 0 {
		_ = conn.SetDeadline(time.Now().Add(timeout))
	}
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	c, chans, reqs, err := ssh.NewClientConn(conn, addr, clientCfg)
	if !stop() {
		// ctx ended during the handshake and closed the connection; whatever
		// the handshake returned, the client is unusable.
		if c != nil {
			_ = c.Close()
		}
		if err == nil {
			return nil, ctx.Err()
		}
		return nil, fmt.Errorf("%w: %w", ctx.Err(), err)
	}
	if err != nil {
		_ = conn.Close()
		return nil, err
	}
	_ = conn.SetDeadline(time.Time{})
	return ssh.NewClient(c, chans, reqs), nil
}

// Close ends the SSH connection.
func (r *Runner) Close() error { return r.client.Close() }

// Run executes command in a fresh session and captures the result. A non-zero
// remote exit status is a successful Run with Result.ExitCode set (mirroring the
// cmd runner); only a transport/session failure returns an error.
//
// ctx bounds the command, including opening its session: the engine arms the
// step's effective timeout as ctx's deadline, and a deadline that fires while
// the command runs is a TimedOut result. Without a deadline the command is
// unbounded, which is what an explicit timeout of "0" asks for.
func (r *Runner) Run(ctx context.Context, command string) (*runner.Result, error) {
	sess, err := r.newSession(ctx)
	if err != nil {
		return nil, diag.ConnectFailed.Errorf("ssh session: %w", err)
	}
	defer func() { _ = sess.Close() }()

	var stdout, stderr lockedBuilder
	sess.Stdout = &stdout
	sess.Stderr = &stderr

	done := make(chan error, 1)
	start := time.Now()
	go func() { done <- sess.Run(command) }()

	var runErr error
	select {
	case <-ctx.Done():
		// Signal and Close write to the connection, and a peer that stopped
		// reading blocks those writes; they run aside so the bounded wait
		// below stays bounded.
		go func() {
			_ = sess.Signal(ssh.SIGKILL)
			_ = sess.Close()
		}()
		// Wait (bounded) for the session goroutine so the captured output is
		// as complete as possible; the builders are lock-guarded, so even a
		// remote that ignores the kill and keeps streaming past the grace
		// window cannot turn the read below into a data race.
		select {
		case runErr = <-done:
		case <-time.After(2 * time.Second):
		}
		// A fired deadline is an OBSERVABLE outcome assertions can inspect —
		// TimedOut with the captured output so far — matching the cmd runner
		// (#17). Only a cancellation (Ctrl-C / suite teardown) is an error.
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return &runner.Result{
				Command:  command,
				Stdout:   []byte(stdout.String()),
				Stderr:   []byte(stderr.String()),
				Duration: time.Since(start),
				ExitCode: -1,
				TimedOut: true,
			}, nil
		}
		// The session error, if the goroutine returned in time, says how the
		// kill ended it; keep it next to the cancellation instead of dropping it.
		return nil, errors.Join(ctx.Err(), runErr)
	case runErr = <-done:
	}
	elapsed := time.Since(start)

	res := &runner.Result{
		Command:  command,
		Stdout:   []byte(stdout.String()),
		Stderr:   []byte(stderr.String()),
		Duration: elapsed,
	}
	var exitErr *ssh.ExitError
	switch {
	case runErr == nil:
		res.ExitCode = 0
	case errors.As(runErr, &exitErr):
		res.ExitCode = exitErr.ExitStatus()
	default:
		return nil, fmt.Errorf("ssh run %q: %w", command, runErr)
	}
	return res, nil
}

// newSession opens a session channel, giving up when ctx ends. NewSession
// waits for the server to answer the channel-open request with no deadline of
// its own, and a server that never answers leaves the connection unusable for
// anything that follows, so a canceled wait closes the connection, which also
// releases the pending request.
func (r *Runner) newSession(ctx context.Context) (*ssh.Session, error) {
	type opened struct {
		sess *ssh.Session
		err  error
	}
	ch := make(chan opened, 1)
	go func() {
		sess, err := r.client.NewSession()
		ch <- opened{sess, err}
	}()
	select {
	case o := <-ch:
		return o.sess, o.err
	case <-ctx.Done():
		_ = r.client.Close()
		return nil, fmt.Errorf("the server did not open a session: %w", ctx.Err())
	}
}

// lockedBuilder is a strings.Builder safe for the session goroutine to write
// while the timeout path reads: a killed remote may ignore the signal and keep
// streaming past the bounded grace wait, so the read must not race the write.
type lockedBuilder struct {
	mu sync.Mutex
	b  strings.Builder
}

func (w *lockedBuilder) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.b.Write(p)
}

func (w *lockedBuilder) String() string {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.b.String()
}

func authMethods(cfg Config) ([]ssh.AuthMethod, error) {
	var methods []ssh.AuthMethod
	if cfg.KeyFile != "" {
		key, err := fsread.ReadFile(cfg.KeyFile)
		if err != nil {
			return nil, diag.StepFileUnusable.Errorf("reading ssh key %q: %w", cfg.KeyFile, err)
		}
		signer, err := ssh.ParsePrivateKey(key)
		if err != nil {
			return nil, diag.StepFileUnusable.Errorf("parsing ssh key %q: %w", cfg.KeyFile, err)
		}
		methods = append(methods, ssh.PublicKeys(signer))
	}
	if cfg.Password != "" {
		methods = append(methods, ssh.Password(cfg.Password))
	}
	if len(methods) == 0 {
		return nil, diag.RunnerConfigIncomplete.Errorf("ssh runner requires a password or key_file")
	}
	return methods, nil
}

func hostKeyCallback(knownHosts string, insecure bool) (ssh.HostKeyCallback, error) {
	if knownHosts == "" {
		if !insecure {
			return nil, diag.RunnerConfigIncomplete.Errorf("ssh runner requires known_hosts to verify the host key; set insecure_host_key: true to connect without verification (test/lab only)")
		}
		return ssh.InsecureIgnoreHostKey(), nil // #nosec G106 -- opt-in via insecure_host_key: disables checking for test infra
	}
	// The file goes through the read gate like every other path a spec names,
	// so a named pipe or device is refused instead of opened and waited on.
	data, err := fsread.ReadFile(knownHosts)
	if err != nil {
		return nil, diag.StepFileUnusable.Errorf("reading known_hosts %q: %w", knownHosts, err)
	}
	cb, err := knownHostsCallback(data)
	if err != nil {
		return nil, diag.StepFileUnusable.Errorf("reading known_hosts %q: %w", knownHosts, err)
	}
	return cb, nil
}

// knownHostsCallback builds the host-key check from known_hosts content that
// was already read. knownhosts parses only files it opens by name, so the
// bytes are staged in a private regular file atago creates, which knownhosts
// reads in full before New returns.
func knownHostsCallback(data []byte) (ssh.HostKeyCallback, error) {
	f, err := os.CreateTemp("", "atago-known-hosts-*")
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.Remove(f.Name()) }()
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		return nil, err
	}
	if err := f.Close(); err != nil {
		return nil, err
	}
	return knownhosts.New(f.Name())
}

// withDefaultPort appends the default SSH port 22 when addr carries none. It
// must handle a bare IPv6 literal without mangling it: net.JoinHostPort on an
// already-bracketed "[::1]" would double-bracket it ("[[::1]]:22"), and a
// trailing-colon "host:" parses as a present-but-empty port that must still get
// the default.
func withDefaultPort(addr string) string {
	if host, port, err := net.SplitHostPort(addr); err == nil {
		if port != "" {
			return addr
		}
		return net.JoinHostPort(host, "22") // "host:" → "host:22"
	}
	// No port present. Strip surrounding brackets from a bracketed IPv6 literal
	// so JoinHostPort re-wraps it exactly once.
	host := addr
	if strings.HasPrefix(host, "[") && strings.HasSuffix(host, "]") {
		host = host[1 : len(host)-1]
	}
	return net.JoinHostPort(host, "22")
}
