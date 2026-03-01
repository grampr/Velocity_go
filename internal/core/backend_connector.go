package core

import (
	"context"
	"net"
	"sync"
	"time"
)

type BackendConnector struct {
	dialer     net.Dialer
	timeout    time.Duration
	preconnect int
	cancel     context.CancelFunc
	wg         sync.WaitGroup
	pools      map[string]chan net.Conn
	poolsMu    sync.RWMutex
}

func NewBackendConnector(backends map[string]string, preconnect int, dialTimeout time.Duration) *BackendConnector {
	ctx, cancel := context.WithCancel(context.Background())
	c := &BackendConnector{
		dialer:     net.Dialer{},
		timeout:    dialTimeout,
		preconnect: preconnect,
		cancel:     cancel,
		pools:      make(map[string]chan net.Conn),
	}
	if preconnect <= 0 {
		return c
	}

	seen := make(map[string]struct{})
	for _, addr := range backends {
		if _, ok := seen[addr]; ok {
			continue
		}
		seen[addr] = struct{}{}
		pool := make(chan net.Conn, preconnect)
		c.pools[addr] = pool
		c.wg.Add(1)
		go c.refillLoop(ctx, addr, pool)
	}

	return c
}

func (c *BackendConnector) Acquire(ctx context.Context, backendAddr string) (net.Conn, error) {
	if c.preconnect > 0 {
		c.poolsMu.RLock()
		pool := c.pools[backendAddr]
		c.poolsMu.RUnlock()
		if pool != nil {
			select {
			case conn := <-pool:
				if conn != nil {
					return conn, nil
				}
			default:
			}
		}
	}
	return c.dial(ctx, backendAddr)
}

func (c *BackendConnector) Close() {
	c.cancel()
	c.wg.Wait()

	c.poolsMu.Lock()
	defer c.poolsMu.Unlock()
	for _, pool := range c.pools {
		close(pool)
		for conn := range pool {
			_ = conn.Close()
		}
	}
}

func (c *BackendConnector) refillLoop(ctx context.Context, backendAddr string, pool chan net.Conn) {
	defer c.wg.Done()
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()

	for {
		for len(pool) < cap(pool) {
			conn, err := c.dial(ctx, backendAddr)
			if err != nil {
				break
			}
			select {
			case <-ctx.Done():
				_ = conn.Close()
				return
			case pool <- conn:
			default:
				_ = conn.Close()
			}
		}

		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (c *BackendConnector) dial(ctx context.Context, backendAddr string) (net.Conn, error) {
	dialCtx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	return c.dialer.DialContext(dialCtx, "tcp", backendAddr)
}
