package bridge

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
	"strconv"
	"sync"
	"sync/atomic"

	"github.com/mesuke/velocity-go/internal/core"
	"github.com/mesuke/velocity-go/internal/plugin"
)

type envelope struct {
	Type string      `json:"type"`
	Data interface{} `json:"data"`
}

type inEnvelope struct {
	Type string          `json:"type"`
	Data json.RawMessage `json:"data"`
}

type routeDecisionWire struct {
	RequestID string `json:"request_id"`
	Backend   string `json:"backend"`
	Reason    string `json:"reason"`
}

type diagnosticsWire struct {
	RequestID       string   `json:"request_id"`
	PluginDir       string   `json:"plugin_dir"`
	LibDir          string   `json:"lib_dir"`
	LoadedListeners []string `json:"loaded_listeners"`
	FailedJars      []string `json:"failed_jars"`
	ListenerCount   int      `json:"listener_count"`
}

type StdioJSONBridge struct {
	cmd     *exec.Cmd
	stdin   io.WriteCloser
	stdout  io.ReadCloser
	stderr  io.ReadCloser
	mu      sync.Mutex
	seq     atomic.Uint64
	waiters map[string]chan routeDecisionWire
	diag    map[string]chan diagnosticsWire
	waitMu  sync.Mutex
}

func NewStdioJSONBridge(command string, args []string, plugins []plugin.Manifest) (*StdioJSONBridge, error) {
	cmd := exec.Command(command, args...)

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}

	b := &StdioJSONBridge{
		cmd:     cmd,
		stdin:   stdin,
		stdout:  stdout,
		stderr:  stderr,
		waiters: make(map[string]chan routeDecisionWire),
		diag:    make(map[string]chan diagnosticsWire),
	}
	go b.logStderr()
	go b.readStdout()

	handshake := core.BridgeHandshake{
		ProtocolVersion: 1,
		Plugins:         plugins,
	}
	if err := b.send("handshake", handshake); err != nil {
		_ = b.Close()
		return nil, fmt.Errorf("send handshake: %w", err)
	}
	return b, nil
}

func (b *StdioJSONBridge) Publish(evt core.Event) error {
	return b.send("event", evt)
}

func (b *StdioJSONBridge) Close() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.stdin != nil {
		_ = b.stdin.Close()
		b.stdin = nil
	}
	if b.cmd != nil && b.cmd.Process != nil {
		_ = b.cmd.Process.Kill()
		_, _ = b.cmd.Process.Wait()
	}

	b.waitMu.Lock()
	for id, ch := range b.waiters {
		close(ch)
		delete(b.waiters, id)
	}
	for id, ch := range b.diag {
		close(ch)
		delete(b.diag, id)
	}
	b.waitMu.Unlock()
	return nil
}

func (b *StdioJSONBridge) send(kind string, payload interface{}) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.stdin == nil {
		return fmt.Errorf("bridge stdin closed")
	}
	enc := json.NewEncoder(b.stdin)
	return enc.Encode(envelope{Type: kind, Data: payload})
}

func (b *StdioJSONBridge) logStderr() {
	s := bufio.NewScanner(b.stderr)
	for s.Scan() {
		// Keep sidecar logs visible through proxy stdout.
		fmt.Println("[plugin-host]", s.Text())
	}
}

func (b *StdioJSONBridge) readStdout() {
	dec := json.NewDecoder(b.stdout)
	for {
		var msg inEnvelope
		if err := dec.Decode(&msg); err != nil {
			return
		}
		switch msg.Type {
		case "route_decision":
			var rd routeDecisionWire
			if err := json.Unmarshal(msg.Data, &rd); err != nil {
				continue
			}
			if rd.RequestID == "" {
				continue
			}
			b.waitMu.Lock()
			ch, ok := b.waiters[rd.RequestID]
			if ok {
				delete(b.waiters, rd.RequestID)
			}
			b.waitMu.Unlock()
			if ok {
				ch <- rd
				close(ch)
			}
		case "diagnostics_response":
			var dr diagnosticsWire
			if err := json.Unmarshal(msg.Data, &dr); err != nil {
				continue
			}
			if dr.RequestID == "" {
				continue
			}
			b.waitMu.Lock()
			ch, ok := b.diag[dr.RequestID]
			if ok {
				delete(b.diag, dr.RequestID)
			}
			b.waitMu.Unlock()
			if ok {
				ch <- dr
				close(ch)
			}
		}
	}
}

func (b *StdioJSONBridge) DecideBackend(ctx context.Context, req core.RouteDecisionRequest) (core.RouteDecisionResponse, error) {
	reqID := strconv.FormatUint(b.seq.Add(1), 10)
	respCh := make(chan routeDecisionWire, 1)

	b.waitMu.Lock()
	b.waiters[reqID] = respCh
	b.waitMu.Unlock()

	sendReq := struct {
		RequestID string                    `json:"request_id"`
		Request   core.RouteDecisionRequest `json:"request"`
	}{
		RequestID: reqID,
		Request:   req,
	}
	if err := b.send("route_decision_request", sendReq); err != nil {
		b.waitMu.Lock()
		delete(b.waiters, reqID)
		b.waitMu.Unlock()
		return core.RouteDecisionResponse{}, err
	}

	select {
	case <-ctx.Done():
		b.waitMu.Lock()
		delete(b.waiters, reqID)
		b.waitMu.Unlock()
		return core.RouteDecisionResponse{}, ctx.Err()
	case rd, ok := <-respCh:
		if !ok {
			return core.RouteDecisionResponse{}, fmt.Errorf("bridge closed")
		}
		return core.RouteDecisionResponse{Backend: rd.Backend, Reason: rd.Reason}, nil
	}
}

func (b *StdioJSONBridge) QueryDiagnostics(ctx context.Context) (core.BridgeDiagnostics, error) {
	reqID := strconv.FormatUint(b.seq.Add(1), 10)
	respCh := make(chan diagnosticsWire, 1)

	b.waitMu.Lock()
	b.diag[reqID] = respCh
	b.waitMu.Unlock()

	sendReq := struct {
		RequestID string `json:"request_id"`
	}{
		RequestID: reqID,
	}
	if err := b.send("diagnostics_request", sendReq); err != nil {
		b.waitMu.Lock()
		delete(b.diag, reqID)
		b.waitMu.Unlock()
		return core.BridgeDiagnostics{}, err
	}

	select {
	case <-ctx.Done():
		b.waitMu.Lock()
		delete(b.diag, reqID)
		b.waitMu.Unlock()
		return core.BridgeDiagnostics{}, ctx.Err()
	case dr, ok := <-respCh:
		if !ok {
			return core.BridgeDiagnostics{}, fmt.Errorf("bridge closed")
		}
		return core.BridgeDiagnostics{
			PluginDir:       dr.PluginDir,
			LibDir:          dr.LibDir,
			LoadedListeners: dr.LoadedListeners,
			FailedJars:      dr.FailedJars,
			ListenerCount:   dr.ListenerCount,
		}, nil
	}
}
