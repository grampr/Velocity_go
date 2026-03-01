package bench

import (
	"context"
	"errors"
	"net"
	"testing"
	"time"

	"github.com/mesuke/velocity-go/internal/config"
	"github.com/mesuke/velocity-go/internal/core"
	"github.com/mesuke/velocity-go/internal/mcproto"
)

func TestRunThroughProxy(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	backendAddr, err := StartEchoServer(ctx, "127.0.0.1:0")
	if err != nil {
		t.Fatalf("StartEchoServer() error = %v", err)
	}

	proxyAddr := mustFreeAddr(t)
	proxy := core.NewProxy(config.Config{
		Listeners: []config.Listener{{Bind: proxyAddr, Backend: "echo"}},
		Backends:  []config.Backend{{Name: "echo", Address: backendAddr}},
		Runtime: config.RuntimeConfig{
			ConnectionWorkers: 8,
			EventQueueSize:    256,
			EventWorkers:      1,
		},
	}, nil, core.NoopBridge{})

	proxyErrCh := make(chan error, 1)
	go func() { proxyErrCh <- proxy.Start(ctx) }()

	if err := waitReachable(proxyAddr, 2*time.Second); err != nil {
		t.Fatalf("proxy not reachable: %v", err)
	}

	handshake := mcproto.BuildHandshakePacket(769, "localhost", 25565, mcproto.NextStateLogin)
	loginStart := mcproto.BuildLoginStartPacket("test-user")
	res, err := Run(LoadConfig{
		TargetAddr:      proxyAddr,
		Clients:         5,
		RequestsPerConn: 20,
		PayloadBytes:    32,
		RequestTimeout:  2 * time.Second,
		PreludeWrite:    append(handshake, loginStart...),
		PreludeRead:     len(handshake) + len(loginStart),
	})
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if res.Successes != 100 {
		t.Fatalf("successes = %d; want 100", res.Successes)
	}
	if res.Failures != 0 {
		t.Fatalf("failures = %d; want 0", res.Failures)
	}

	cancel()
	select {
	case err := <-proxyErrCh:
		if err != nil && !errors.Is(err, context.Canceled) {
			t.Fatalf("proxy error = %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("proxy did not stop")
	}
}

func mustFreeAddr(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	addr := ln.Addr().String()
	_ = ln.Close()
	return addr
}

func waitReachable(addr string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		conn, err := net.DialTimeout("tcp", addr, 150*time.Millisecond)
		if err == nil {
			_ = conn.Close()
			return nil
		}
		time.Sleep(30 * time.Millisecond)
	}
	return errors.New("timeout")
}
