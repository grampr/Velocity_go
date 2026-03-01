package core

import (
	"context"
	"net"
	"testing"
	"time"
)

func TestBackendConnectorAcquire(t *testing.T) {
	t.Parallel()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer ln.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				buf := make([]byte, 1)
				_, _ = c.Read(buf)
			}(conn)
		}
	}()

	connector := NewBackendConnector(map[string]string{"b": ln.Addr().String()}, 2, 500*time.Millisecond)
	defer connector.Close()

	// Let preconnect refill once.
	time.Sleep(250 * time.Millisecond)

	conn, err := connector.Acquire(ctx, ln.Addr().String())
	if err != nil {
		t.Fatalf("Acquire() error = %v", err)
	}
	_ = conn.Close()
}
