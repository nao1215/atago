package grpc

import (
	"context"
	"errors"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/k1LoW/grpcstub"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/reflection"
	"google.golang.org/grpc/status"
)

// pastDeadlineCtx models the race window Invoke must survive: the deadline has
// already elapsed, but the local timer goroutine has not yet run, so Err() is
// still nil while Deadline() is in the past. A real context.WithDeadline cannot
// be held in this state (its Err flips the instant the deadline passes), so the
// test uses a fake.
type pastDeadlineCtx struct {
	context.Context

	deadline time.Time
}

func (c pastDeadlineCtx) Deadline() (time.Time, bool) { return c.deadline, true }
func (c pastDeadlineCtx) Err() error                  { return nil }

// TestDeadlineFailure covers the timeout-detection logic that keeps a hung
// server from passing as Result{GRPCStatus:4}. The ctx.Err()-only guard flaked
// on a server-enforced deadline whose DeadlineExceeded status arrived over the
// wire before the local timer marked the context Done (main CI:
// TestInvoke_CallTimeoutIsError).
func TestDeadlineFailure(t *testing.T) {
	t.Parallel()

	deadlineErr := status.Error(codes.DeadlineExceeded, "context deadline exceeded")

	t.Run("no invoke error is not a timeout", func(t *testing.T) {
		t.Parallel()
		if err := deadlineFailure(context.Background(), nil); err != nil {
			t.Errorf("deadlineFailure(nil) = %v, want nil", err)
		}
	})

	t.Run("a canceled context reports its error", func(t *testing.T) {
		t.Parallel()
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		if err := deadlineFailure(ctx, deadlineErr); !errors.Is(err, context.Canceled) {
			t.Errorf("deadlineFailure(canceled) = %v, want context.Canceled", err)
		}
	})

	t.Run("an elapsed deadline with a nil Err is still a timeout", func(t *testing.T) {
		t.Parallel()
		ctx := pastDeadlineCtx{Context: context.Background(), deadline: time.Now().Add(-time.Second)}
		if err := deadlineFailure(ctx, deadlineErr); !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("deadlineFailure(past deadline, nil Err) = %v, want context.DeadlineExceeded; a hung server must not pass", err)
		}
	})

	t.Run("a live deadline leaves a real status alone", func(t *testing.T) {
		t.Parallel()
		ctx, cancel := context.WithTimeout(context.Background(), time.Hour)
		defer cancel()
		if err := deadlineFailure(ctx, deadlineErr); err != nil {
			t.Errorf("deadlineFailure(live deadline) = %v, want nil so the status is recorded as a Result", err)
		}
	})
}

func TestSplitMethod(t *testing.T) {
	t.Parallel()
	tests := []struct {
		in      string
		svc     string
		method  string
		wantErr bool
	}{
		{in: "pkg.Service/Method", svc: "pkg.Service", method: "Method"},
		{in: "a.b.c.Svc/Do", svc: "a.b.c.Svc", method: "Do"},
		// A single leading slash (the fully-qualified gRPC form) is tolerated.
		{in: "/pkg.Service/Method", svc: "pkg.Service", method: "Method"},
		{in: "NoSlash", wantErr: true},
		{in: "/Method", wantErr: true},
		{in: "Svc/", wantErr: true},
		// More than one internal slash is a malformed method, not a nested service.
		{in: "a/b/c", wantErr: true},
		{in: "/pkg.Service/Method/extra", wantErr: true},
		{in: "", wantErr: true},
	}
	for _, tt := range tests {
		svc, method, err := splitMethod(tt.in)
		if tt.wantErr {
			if err == nil {
				t.Errorf("splitMethod(%q) error = nil, want error", tt.in)
			}
			continue
		}
		if err != nil {
			t.Errorf("splitMethod(%q) error = %v", tt.in, err)
			continue
		}
		if svc != tt.svc || method != tt.method {
			t.Errorf("splitMethod(%q) = %q, %q; want %q, %q", tt.in, svc, method, tt.svc, tt.method)
		}
	}
}

// TestInvoke_CallTimeoutIsError is a regression: a unary call that hangs past
// the per-call timeout must be a hard error, not a passing Result. status.From
// Error maps a client-deadline DeadlineExceeded to ok=true, which would
// otherwise be recorded as a normal Result{GRPCStatus:4} and pass against a hung
// server unless the spec happened to assert grpc_status.
func TestInvoke_CallTimeoutIsError(t *testing.T) {
	// NOT parallel: grpcstub.NewServer registers the proto into the global
	// protoregistry with a check-then-register that races another grpcstub server
	// spun up in parallel (TestInvoke_RepeatedReflectionCallsSucceed), panicking
	// with "file already registered". Running sequentially, the first registration
	// wins and the second is skipped.
	ts := grpcstub.NewServer(t, "testdata/greeter.proto")
	t.Cleanup(func() { ts.Close() })
	ts.Method("SayHello").Handler(func(_ *grpcstub.Request) *grpcstub.Response {
		time.Sleep(2 * time.Second) // longer than the client's per-call timeout
		return grpcstub.NewResponse()
	})

	r, err := Open(Config{Target: ts.Addr(), Timeout: 300 * time.Millisecond})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { _ = r.Close() })

	out, err := r.Invoke(context.Background(), "atago.test.Greeter/SayHello", nil, []byte(`{"name":"x"}`))
	if err == nil {
		t.Fatalf("Invoke against a hung handler returned no error; got Result %+v (a timed-out call must be an error, not a passing status)", out)
	}
}

func TestOpen_RequiresTarget(t *testing.T) {
	t.Parallel()
	if _, err := Open(Config{}); err == nil {
		t.Error("Open with empty target should error")
	}
}

// Regression for issue #29: resolveMethod now defers refClient.Reset() to drain
// the per-call reflection stream. This test guards that Reset does not break
// reflection for subsequent calls on the same connection: many sequential
// invocations on one Runner must all resolve their method and succeed.
func TestInvoke_RepeatedReflectionCallsSucceed(t *testing.T) {
	t.Parallel()
	ts := grpcstub.NewServer(t, "testdata/greeter.proto")
	t.Cleanup(func() { ts.Close() })
	ts.Method("SayHello").Response(map[string]any{"message": "hi"})

	r, err := Open(Config{Target: ts.Addr(), Timeout: 5 * time.Second})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { _ = r.Close() })

	const method = "atago.test.Greeter/SayHello"
	for i := 0; i < 20; i++ {
		out, err := r.Invoke(context.Background(), method, nil, []byte(`{"name":"x"}`))
		if err != nil {
			t.Fatalf("invoke %d after prior Reset: %v", i, err)
		}
		if out.GRPCStatus != 0 {
			t.Fatalf("invoke %d status = %d, want 0", i, out.GRPCStatus)
		}
	}
}

// TestReflectionFailure_BlamesTheRightThing is a regression: every failure on
// the reflection path carried the same "(is server reflection enabled?)" hint,
// including ones where no connection was ever established. Pointing a runner
// with `tls: true` at a plaintext endpoint reported a reflection problem, and
// the real cause — "authentication handshake failed" — sat behind it. The hint
// belongs to the case it describes: the server answered and does not serve
// reflection.
func TestReflectionFailure_BlamesTheRightThing(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name     string
		err      error
		wantHint bool
	}{
		{
			name:     "server does not serve reflection",
			err:      status.Error(codes.Unimplemented, "unknown service grpc.reflection.v1.ServerReflection"),
			wantHint: true,
		},
		{
			name:     "symbol is absent from a server that does serve reflection",
			err:      status.Error(codes.NotFound, `Symbol not found: pkg.Svc`),
			wantHint: true,
		},
		{
			name:     "tls handshake against a plaintext endpoint",
			err:      status.Error(codes.Unavailable, `connection error: desc = "transport: authentication handshake failed: connection reset by peer"`),
			wantHint: false,
		},
		{
			name:     "nothing is listening",
			err:      status.Error(codes.Unavailable, `connection error: desc = "transport: dial tcp 127.0.0.1:1: connect: connection refused"`),
			wantHint: false,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			got := reflectionError("pkg.Svc", c.err).Error()
			if !strings.Contains(got, "pkg.Svc") {
				t.Errorf("error does not name the service: %s", got)
			}
			// The underlying error is always kept: it is the only thing that
			// says what actually went wrong.
			if !strings.Contains(got, c.err.Error()) {
				t.Errorf("error drops its cause: %s", got)
			}
			if hasHint := strings.Contains(got, "server reflection enabled"); hasHint != c.wantHint {
				t.Errorf("reflection hint present = %v, want %v: %s", hasHint, c.wantHint, got)
			}
		})
	}
}

// slowHealth answers grpc.health.v1.Health/Check after delay. It is a compiled
// service, so a test server can serve it and reflection without grpcstub's
// global proto registration.
type slowHealth struct {
	healthpb.UnimplementedHealthServer

	delay time.Duration
}

func (h slowHealth) Check(context.Context, *healthpb.HealthCheckRequest) (*healthpb.HealthCheckResponse, error) {
	time.Sleep(h.delay)
	return &healthpb.HealthCheckResponse{Status: healthpb.HealthCheckResponse_SERVING}, nil
}

// startHealthServer serves slowHealth and server reflection on a loopback
// port. With token set, every call (reflection included) must carry
// `authorization: <token>` or it fails Unauthenticated, like a server that
// guards its whole surface.
func startHealthServer(t *testing.T, delay time.Duration, token string) string {
	t.Helper()
	authorized := func(ctx context.Context) error {
		if token == "" {
			return nil
		}
		md, _ := metadata.FromIncomingContext(ctx)
		if got := md.Get("authorization"); len(got) != 1 || got[0] != token {
			return status.Error(codes.Unauthenticated, "missing or wrong authorization")
		}
		return nil
	}
	srv := grpc.NewServer(
		grpc.UnaryInterceptor(func(ctx context.Context, req any, _ *grpc.UnaryServerInfo, next grpc.UnaryHandler) (any, error) {
			if err := authorized(ctx); err != nil {
				return nil, err
			}
			return next(ctx, req)
		}),
		grpc.StreamInterceptor(func(srv any, ss grpc.ServerStream, _ *grpc.StreamServerInfo, next grpc.StreamHandler) error {
			if err := authorized(ss.Context()); err != nil {
				return err
			}
			return next(srv, ss)
		}),
	)
	healthpb.RegisterHealthServer(srv, slowHealth{delay: delay})
	reflection.Register(srv)
	lis, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(srv.Stop)
	return lis.Addr().String()
}

// TestInvoke_DurationIsTheCall is a regression: a gRPC result never carried a
// duration, so `duration: {lt: ...}` after a grpc step compared against zero and
// passed however slow the call was.
func TestInvoke_DurationIsTheCall(t *testing.T) {
	t.Parallel()
	const delay = 300 * time.Millisecond
	r, err := Open(Config{Target: startHealthServer(t, delay, ""), Timeout: 10 * time.Second})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { _ = r.Close() })
	out, err := r.Invoke(context.Background(), "grpc.health.v1.Health/Check", nil, nil)
	if err != nil {
		t.Fatalf("Invoke: %v", err)
	}
	if out.Duration < delay {
		t.Errorf("Duration = %v, want at least %v: the handler took that long", out.Duration, delay)
	}
}

// TestInvoke_HeadersReachReflection is a regression: the step's headers were
// attached after the method was resolved, so a server that authenticates
// reflection as well as its methods refused the lookup and the call never ran.
func TestInvoke_HeadersReachReflection(t *testing.T) {
	t.Parallel()
	const token = "Bearer s3cret"
	r, err := Open(Config{Target: startHealthServer(t, 0, token), Timeout: 10 * time.Second})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { _ = r.Close() })
	out, err := r.Invoke(context.Background(), "grpc.health.v1.Health/Check", map[string]string{"authorization": token}, nil)
	if err != nil {
		t.Fatalf("Invoke with a valid authorization header: %v", err)
	}
	if out.GRPCStatus != 0 {
		t.Errorf("status = %d, want 0 (OK)", out.GRPCStatus)
	}
}
