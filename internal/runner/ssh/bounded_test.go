package ssh

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"net"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"

	"github.com/nao1215/atago/internal/security/securitytest"
)

// listenLocal opens a loopback listener closed with the test, and hands every
// accepted connection to serve on its own goroutine. Connections are closed
// with the test too.
func listenLocal(t *testing.T, serve func(net.Conn)) string {
	t.Helper()
	var lc net.ListenConfig
	ln, err := lc.Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	var conns []net.Conn
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			mu.Lock()
			conns = append(conns, c)
			mu.Unlock()
			go serve(c)
		}
	}()
	t.Cleanup(func() {
		_ = ln.Close()
		mu.Lock()
		defer mu.Unlock()
		for _, c := range conns {
			_ = c.Close()
		}
	})
	return ln.Addr().String()
}

// within runs fn and returns its result, failing the test when fn has not
// returned within d. The blocked goroutine is left behind on failure; the
// listener's cleanup closes its connection.
func within[T any](t *testing.T, d time.Duration, what string, fn func() T) T {
	t.Helper()
	done := make(chan T, 1)
	go func() { done <- fn() }()
	select {
	case v := <-done:
		return v
	case <-time.After(d):
		t.Fatalf("%s did not return within %s", what, d)
		var zero T
		return zero
	}
}

// silentChannelServer completes the SSH handshake and accepts any password,
// then never answers a channel-open request: the shape of a wedged sshd or a
// bastion that stalls after login.
func silentChannelServer(t *testing.T) string {
	t.Helper()
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ssh.NewSignerFromKey(priv)
	if err != nil {
		t.Fatal(err)
	}
	cfg := &ssh.ServerConfig{
		PasswordCallback: func(ssh.ConnMetadata, []byte) (*ssh.Permissions, error) { return &ssh.Permissions{}, nil },
	}
	cfg.AddHostKey(signer)
	return listenLocal(t, func(c net.Conn) {
		_, chans, reqs, err := ssh.NewServerConn(c, cfg)
		if err != nil {
			return
		}
		go ssh.DiscardRequests(reqs)
		for range chans { //nolint:revive // the requests are held unanswered on purpose
		}
	})
}

// TestOpen_HandshakeIsBoundedByTheTimeout is the regression for a dial whose
// timeout covered only the TCP connect. A peer that accepts the connection
// and never sends its SSH banner (a dying sshd, a port that belongs to another
// service) held Open in the handshake for as long as the peer kept the
// connection open, whatever runner.timeout said.
func TestOpen_HandshakeIsBoundedByTheTimeout(t *testing.T) {
	t.Parallel()
	addr := listenLocal(t, func(c net.Conn) {
		// Read and discard the client's banner, never answer.
		buf := make([]byte, 256)
		for {
			if _, err := c.Read(buf); err != nil {
				return
			}
		}
	})
	cfg := Config{Addr: addr, User: "tester", Password: "x", InsecureHostKey: true, Timeout: 300 * time.Millisecond}
	start := time.Now()
	err := within(t, 5*time.Second, "Open against a peer that never sends a banner", func() error {
		r, err := Open(context.Background(), cfg)
		if err == nil {
			_ = r.Close()
		}
		return err
	})
	if err == nil {
		t.Fatal("Open succeeded against a peer that never completed the handshake")
	}
	if elapsed := time.Since(start); elapsed > 3*time.Second {
		t.Errorf("Open returned after %s; runner.timeout was %s", elapsed, cfg.Timeout)
	}
}

// TestOpen_HandshakeEndsWithTheContext proves the same stalled handshake also
// yields to the step's context (Ctrl-C, the step's own deadline) when no
// runner timeout is set.
func TestOpen_HandshakeEndsWithTheContext(t *testing.T) {
	t.Parallel()
	addr := listenLocal(t, func(c net.Conn) {
		buf := make([]byte, 256)
		for {
			if _, err := c.Read(buf); err != nil {
				return
			}
		}
	})
	cfg := Config{Addr: addr, User: "tester", Password: "x", InsecureHostKey: true}
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	err := within(t, 5*time.Second, "Open with a canceled context", func() error {
		r, err := Open(ctx, cfg)
		if err == nil {
			_ = r.Close()
		}
		return err
	})
	if err == nil || !strings.Contains(err.Error(), context.DeadlineExceeded.Error()) {
		t.Fatalf("Open() error = %v, want the context's deadline", err)
	}
}

// TestRun_SessionOpenIsBoundedByTheContext is the regression for NewSession
// running before the step's deadline was armed: a server that authenticates
// and then never answers the channel-open request held the step forever.
func TestRun_SessionOpenIsBoundedByTheContext(t *testing.T) {
	t.Parallel()
	addr := silentChannelServer(t)
	r, err := Open(context.Background(), Config{Addr: addr, User: "tester", Password: "x", InsecureHostKey: true, Timeout: 5 * time.Second})
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	t.Cleanup(func() { _ = r.Close() })
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	type result struct {
		timedOut bool
		err      error
	}
	got := within(t, 5*time.Second, "Run against a server that never opens the session", func() result {
		res, err := r.Run(ctx, "true")
		return result{timedOut: res != nil && res.TimedOut, err: err}
	})
	if got.err == nil && !got.timedOut {
		t.Fatal("Run reported success although the session never opened")
	}
}

// TestHostKeyCallback_RefusesANamedPipe is the regression for known_hosts
// bypassing the read gate: knownhosts.New opened the path itself, and a named
// pipe there (a preceding step can create one) blocked the open before any
// timeout applied.
func TestHostKeyCallback_RefusesANamedPipe(t *testing.T) {
	t.Parallel()
	pipe := filepath.Join(t.TempDir(), "known_hosts")
	securitytest.Mkfifo(t, pipe)
	err := securitytest.Bounded(t, 5*time.Second, "hostKeyCallback(named pipe)", func() error {
		_, err := hostKeyCallback(pipe, false)
		return err
	})
	if err == nil || !strings.Contains(err.Error(), "named pipe") {
		t.Fatalf("hostKeyCallback(pipe) error = %v, want a refusal naming the named pipe", err)
	}
}
