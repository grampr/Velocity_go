package core

import (
	"context"
	"fmt"
	"sync"
)

type AsyncBridge struct {
	base PluginBridge
	ch   chan Event

	wg        sync.WaitGroup
	closeOnce sync.Once

	mu       sync.Mutex
	closed   bool
	firstErr error
}

func NewAsyncBridge(base PluginBridge, workers, queueSize int) *AsyncBridge {
	if workers <= 0 {
		workers = 1
	}
	if queueSize <= 0 {
		queueSize = 1024
	}

	b := &AsyncBridge{
		base: base,
		ch:   make(chan Event, queueSize),
	}

	b.wg.Add(workers)
	for range workers {
		go func() {
			defer b.wg.Done()
			for evt := range b.ch {
				if err := b.base.Publish(evt); err != nil {
					b.rememberErr(err)
				}
			}
		}()
	}

	return b
}

func (b *AsyncBridge) Publish(evt Event) error {
	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		return fmt.Errorf("event bridge closed")
	}
	b.mu.Unlock()

	select {
	case b.ch <- evt:
		return nil
	default:
		return fmt.Errorf("event queue full")
	}
}

func (b *AsyncBridge) Close() error {
	b.closeOnce.Do(func() {
		b.mu.Lock()
		b.closed = true
		close(b.ch)
		b.mu.Unlock()
		b.wg.Wait()
	})

	if err := b.base.Close(); err != nil {
		b.rememberErr(err)
	}
	return b.Err()
}

func (b *AsyncBridge) Err() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.firstErr
}

func (b *AsyncBridge) rememberErr(err error) {
	if err == nil {
		return
	}
	b.mu.Lock()
	if b.firstErr == nil {
		b.firstErr = err
	}
	b.mu.Unlock()
}

func (b *AsyncBridge) DecideBackend(ctx context.Context, req RouteDecisionRequest) (RouteDecisionResponse, error) {
	decider, ok := b.base.(RouteDecider)
	if !ok {
		return RouteDecisionResponse{}, nil
	}
	return decider.DecideBackend(ctx, req)
}

func (b *AsyncBridge) QueryDiagnostics(ctx context.Context) (BridgeDiagnostics, error) {
	querier, ok := b.base.(DiagnosticsQuerier)
	if !ok {
		return BridgeDiagnostics{}, nil
	}
	return querier.QueryDiagnostics(ctx)
}
