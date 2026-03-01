package bench

import (
	"context"
	"testing"
	"time"
)

func TestRunDirectEcho(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	addr, err := StartEchoServer(ctx, "127.0.0.1:0")
	if err != nil {
		t.Fatalf("StartEchoServer() error = %v", err)
	}

	res, err := Run(LoadConfig{
		TargetAddr:      addr,
		Clients:         5,
		RequestsPerConn: 20,
		PayloadBytes:    32,
		RequestTimeout:  2 * time.Second,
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
}
