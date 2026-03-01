package core

import (
	"context"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/mesuke/velocity-go/internal/config"
	"github.com/mesuke/velocity-go/internal/mcproto"
	"github.com/mesuke/velocity-go/internal/plugin"
)

type Proxy struct {
	cfg          config.Config
	plugins      []plugin.Manifest
	bridge       PluginBridge
	connector    *BackendConnector
	backendBy    map[string]string
	brandName    string
	sessions     *SessionManager
	terminator   LoginTerminator
	stickyMu     sync.Mutex
	stickyByUser map[string]string
}

func NewProxy(cfg config.Config, plugins []plugin.Manifest, bridge PluginBridge) *Proxy {
	if cfg.Runtime.ConnectionWorkers <= 0 {
		cfg.Runtime.ConnectionWorkers = 4
	}
	if cfg.Runtime.EventQueueSize <= 0 {
		cfg.Runtime.EventQueueSize = 1024
	}
	if cfg.Runtime.EventWorkers <= 0 {
		cfg.Runtime.EventWorkers = 1
	}
	if cfg.Runtime.BackendDialTimeoutMS <= 0 {
		cfg.Runtime.BackendDialTimeoutMS = 2000
	}
	if cfg.Runtime.BackendPreconnect < 0 {
		cfg.Runtime.BackendPreconnect = 0
	}

	asyncBridge := NewAsyncBridge(
		bridge,
		cfg.Runtime.EventWorkers,
		cfg.Runtime.EventQueueSize,
	)

	return &Proxy{
		cfg:     cfg,
		plugins: plugins,
		bridge:  asyncBridge,
		connector: NewBackendConnector(
			cfg.BackendMap(),
			cfg.Runtime.BackendPreconnect,
			time.Duration(cfg.Runtime.BackendDialTimeoutMS)*time.Millisecond,
		),
		backendBy: cfg.BackendMap(),
		brandName: cfg.Runtime.BrandOverride,
		sessions:  NewSessionManager(),
		terminator: selectLoginTerminator(
			cfg.Runtime.ForwardingMode,
			time.Duration(cfg.Runtime.ForwardingProfileMS)*time.Millisecond,
			cfg.Runtime.ForwardingSecret,
		),
		stickyByUser: make(map[string]string),
	}
}

func (p *Proxy) Start(ctx context.Context) error {
	defer func() {
		_ = p.bridge.Close()
		p.connector.Close()
	}()

	if err := p.bridge.Publish(NewEvent("ProxyInitializeEvent", map[string]interface{}{
		"plugin_count": len(p.plugins),
	})); err != nil {
		return fmt.Errorf("publish init event: %w", err)
	}

	var acceptWG sync.WaitGroup
	var workerWG sync.WaitGroup
	errCh := make(chan error, len(p.cfg.Listeners))
	connJobs := make(chan connectionJob, p.cfg.Runtime.ConnectionWorkers*2)
	listeners := make([]net.Listener, 0, len(p.cfg.Listeners))

	for range p.cfg.Runtime.ConnectionWorkers {
		workerWG.Add(1)
		go func() {
			defer workerWG.Done()
			for job := range connJobs {
				p.handleConnection(ctx, job.client, job.defaultBackend)
			}
		}()
	}

	for _, listenerCfg := range p.cfg.Listeners {
		if _, ok := p.backendBy[listenerCfg.Backend]; !ok {
			return fmt.Errorf("unknown backend %q", listenerCfg.Backend)
		}

		ln, err := net.Listen("tcp", listenerCfg.Bind)
		if err != nil {
			return fmt.Errorf("listen %s: %w", listenerCfg.Bind, err)
		}
		listeners = append(listeners, ln)
		_ = p.bridge.Publish(NewEvent("ListenerBoundEvent", map[string]interface{}{
			"bind":          listenerCfg.Bind,
			"listener_type": "MINECRAFT",
			"backend":       listenerCfg.Backend,
		}))

		acceptWG.Add(1)
		go func(bind, backendName string, ln net.Listener) {
			defer acceptWG.Done()
			defer ln.Close()
			for {
				conn, err := ln.Accept()
				if err != nil {
					select {
					case <-ctx.Done():
						return
					default:
						errCh <- fmt.Errorf("accept %s: %w", bind, err)
						return
					}
				}
				select {
				case <-ctx.Done():
					_ = conn.Close()
					return
				case connJobs <- connectionJob{client: conn, defaultBackend: backendName}:
				}
			}
		}(listenerCfg.Bind, listenerCfg.Backend, ln)
	}

	for _, rule := range p.cfg.Routes {
		if rule.Backend == "" {
			continue
		}
		if _, ok := p.backendBy[rule.Backend]; !ok {
			return fmt.Errorf("unknown route backend %q", rule.Backend)
		}
	}

	go func() {
		<-ctx.Done()
		for _, ln := range listeners {
			_ = ln.Close()
		}
	}()

	select {
	case <-ctx.Done():
		_ = p.bridge.Publish(NewEvent("ProxyShutdownEvent", nil))
		acceptWG.Wait()
		close(connJobs)
		workerWG.Wait()
		return ctx.Err()
	case err := <-errCh:
		_ = p.bridge.Publish(NewEvent("ProxyShutdownEvent", map[string]interface{}{"error": err.Error()}))
		acceptWG.Wait()
		close(connJobs)
		workerWG.Wait()
		return err
	}
}

func (p *Proxy) handleConnection(ctx context.Context, client net.Conn, defaultBackend string) {
	defer client.Close()
	sessionID := sessionIDFromAddr(client.RemoteAddr().String())
	sessionCtx := &SessionContext{
		SessionID:      sessionID,
		RemoteAddr:     client.RemoteAddr().String(),
		DefaultBackend: defaultBackend,
		Stage:          StageAccepted,
	}

	handshake, handshakeRaw, err := mcproto.ReadHandshake(client)
	if err != nil {
		_ = p.bridge.Publish(NewEvent("DisconnectEvent", map[string]interface{}{
			"remote_addr": client.RemoteAddr().String(),
			"reason":      fmt.Sprintf("invalid handshake: %v", err),
		}))
		return
	}

	_ = p.bridge.Publish(NewEvent("ConnectionHandshakeEvent", map[string]interface{}{
		"remote_addr":      client.RemoteAddr().String(),
		"listener":         client.LocalAddr().String(),
		"protocol_version": handshake.ProtocolVersion,
		"server_address":   handshake.ServerAddress,
		"server_port":      handshake.ServerPort,
		"next_state":       handshake.NextState,
	}))
	sessionCtx.Handshake = handshake
	sessionCtx.HandshakeRaw = handshakeRaw
	sessionCtx.Stage = StageHandshakeRead

	if handshake.NextState == mcproto.NextStateStatus {
		p.handleStatusRequest(client)
		_ = p.bridge.Publish(NewEvent("DisconnectEvent", map[string]interface{}{
			"remote_addr": client.RemoteAddr().String(),
			"reason":      "status query handled by proxy",
		}))
		return
	}

	if handshake.NextState != mcproto.NextStateLogin {
		_ = p.bridge.Publish(NewEvent("DisconnectEvent", map[string]interface{}{
			"remote_addr": client.RemoteAddr().String(),
			"reason":      fmt.Sprintf("unsupported next_state: %d", handshake.NextState),
		}))
		return
	}

	username, loginStartRaw, err := mcproto.ReadLoginStart(client)
	if err != nil {
		_ = p.bridge.Publish(NewEvent("DisconnectEvent", map[string]interface{}{
			"remote_addr": client.RemoteAddr().String(),
			"reason":      fmt.Sprintf("invalid login start: %v", err),
		}))
		return
	}
	_ = p.bridge.Publish(NewEvent("PreLoginEvent", map[string]interface{}{
		"remote_addr": client.RemoteAddr().String(),
		"username":    username,
	}))
	sessionCtx.Username = username
	sessionCtx.LoginStartRaw = loginStartRaw
	sessionCtx.Stage = StageLoginStartRead
	sessionCtx.HandshakeRaw = handshakeRaw

	decision := selectBackend(defaultBackend, p.cfg.Routes, handshake.ServerAddress, username)
	if stickyBackend, ok := p.takeStickyBackend(username); ok {
		if _, exists := p.backendBy[stickyBackend]; exists {
			decision.Backend = stickyBackend
			decision.Reason = "sticky switch request"
		}
	}
	if decider, ok := p.bridge.(RouteDecider); ok {
		decisionCtx, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
		resp, err := decider.DecideBackend(decisionCtx, RouteDecisionRequest{
			RemoteAddr:       client.RemoteAddr().String(),
			Username:         username,
			ServerAddress:    handshake.ServerAddress,
			DefaultBackend:   defaultBackend,
			CandidateBackend: decision.Backend,
		})
		cancel()
		if err == nil && resp.Backend != "" {
			decision.Backend = resp.Backend
			if resp.Reason != "" {
				decision.Reason = "bridge override: " + resp.Reason
			} else {
				decision.Reason = "bridge override"
			}
		}
	}
	backendAddr, ok := p.backendBy[decision.Backend]
	if !ok {
		_ = p.bridge.Publish(NewEvent("DisconnectEvent", map[string]interface{}{
			"remote_addr": client.RemoteAddr().String(),
			"reason":      fmt.Sprintf("selected backend not found: %s", decision.Backend),
		}))
		return
	}
	_ = p.bridge.Publish(NewEvent("ServerPreConnectEvent", map[string]interface{}{
		"remote_addr":     client.RemoteAddr().String(),
		"username":        username,
		"server_address":  handshake.ServerAddress,
		"default_backend": defaultBackend,
		"target_backend":  decision.Backend,
		"route_reason":    decision.Reason,
	}))
	sessionCtx.TargetBackend = decision.Backend
	sessionCtx.RouteReason = decision.Reason
	sessionCtx.Stage = StageRouteSelected
	p.sessions.Upsert(PlayerSession{
		ID:             sessionID,
		RemoteAddr:     client.RemoteAddr().String(),
		Username:       username,
		ServerAddress:  handshake.ServerAddress,
		CurrentBackend: decision.Backend,
	})
	_ = p.bridge.Publish(NewEvent("PlayerSessionEstablishedEvent", map[string]interface{}{
		"session_id":      sessionID,
		"remote_addr":     client.RemoteAddr().String(),
		"username":        username,
		"server_address":  handshake.ServerAddress,
		"current_backend": decision.Backend,
	}))

	backend, err := p.connector.Acquire(ctx, backendAddr)
	if err != nil {
		_ = p.bridge.Publish(NewEvent("DisconnectEvent", map[string]interface{}{
			"remote_addr": client.RemoteAddr().String(),
			"reason":      err.Error(),
		}))
		return
	}
	defer backend.Close()
	sessionCtx.BackendAddr = backendAddr
	sessionCtx.Stage = StageBackendConnected

	if err := p.terminator.Prepare(ctx, sessionCtx); err != nil {
		_ = p.bridge.Publish(NewEvent("DisconnectEvent", map[string]interface{}{
			"remote_addr": client.RemoteAddr().String(),
			"reason":      fmt.Sprintf("login termination failed: %v", err),
		}))
		return
	}

	if err := p.terminator.PumpLogin(ctx, sessionCtx, client, backend); err != nil {
		_ = p.bridge.Publish(NewEvent("DisconnectEvent", map[string]interface{}{
			"remote_addr": client.RemoteAddr().String(),
			"reason":      fmt.Sprintf("forward login phase: %v", err),
		}))
		return
	}
	_ = p.bridge.Publish(NewEvent("PostLoginEvent", map[string]interface{}{
		"remote_addr": client.RemoteAddr().String(),
		"username":    username,
	}))

	// Ensure shutdown doesn't block on long-lived copies.
	done := make(chan struct{})
	go func() {
		select {
		case <-ctx.Done():
			_ = client.Close()
			_ = backend.Close()
		case <-done:
		}
	}()
	defer close(done)

	transferHost, transferPort := transferDestination(sessionCtx.Handshake.ServerAddress, client.LocalAddr())
	var wg sync.WaitGroup
	relayErrCh := make(chan error, 2)
	wg.Add(2)
	go func() {
		defer wg.Done()
		var err error
		if p.cfg.Runtime.EnableProxyCommands {
			err = relayClientToBackendWithCommands(
				client,
				backend,
				sessionCtx.Handshake.ProtocolVersion,
				username,
				sessionCtx.TargetBackend,
				p.backendBy,
				transferHost,
				transferPort,
			)
		} else {
			err = relayOneWay(backend, client)
		}
		closeWrite(backend)
		relayErrCh <- err
	}()
	go func() {
		defer wg.Done()
		var err error
		if p.brandName != "" || p.cfg.Runtime.DebugClientboundPacketLog || p.cfg.Runtime.EnableProxyCommands {
			err = relayBackendToClientPacketAware(
				client,
				backend,
				p.brandName,
				p.cfg.Runtime.DebugClientboundPacketLog,
				p.cfg.Runtime.DebugClientboundPacketLimit,
				username,
				sessionCtx.Handshake.ProtocolVersion,
				p.cfg.Runtime.EnableProxyCommands,
			)
		} else {
			err = relayOneWay(client, backend)
		}
		closeWrite(client)
		relayErrCh <- err
	}()
	sessionCtx.Stage = StageProxyRelayRunning
	firstRelayErr := <-relayErrCh
	if switchReq, ok := asBackendSwitchRequest(firstRelayErr); ok {
		p.setStickyBackend(username, switchReq.TargetBackend)
		_ = p.bridge.Publish(NewEvent("ServerSwitchRequestEvent", map[string]interface{}{
			"session_id":      sessionID,
			"remote_addr":     client.RemoteAddr().String(),
			"username":        username,
			"from_backend":    sessionCtx.TargetBackend,
			"target_backend":  switchReq.TargetBackend,
			"switch_strategy": "transfer_packet",
		}))
		_ = client.Close()
		_ = backend.Close()
	}
	wg.Wait()

	_ = p.bridge.Publish(NewEvent("DisconnectEvent", map[string]interface{}{
		"remote_addr": client.RemoteAddr().String(),
	}))
	p.sessions.Remove(sessionID)
	_ = p.bridge.Publish(NewEvent("PlayerSessionClosedEvent", map[string]interface{}{
		"session_id":  sessionID,
		"remote_addr": client.RemoteAddr().String(),
		"username":    username,
	}))
}

func (p *Proxy) setStickyBackend(username, backend string) {
	if strings.TrimSpace(username) == "" || strings.TrimSpace(backend) == "" {
		return
	}
	p.stickyMu.Lock()
	defer p.stickyMu.Unlock()
	p.stickyByUser[username] = backend
}

func (p *Proxy) takeStickyBackend(username string) (string, bool) {
	if strings.TrimSpace(username) == "" {
		return "", false
	}
	p.stickyMu.Lock()
	defer p.stickyMu.Unlock()
	backend, ok := p.stickyByUser[username]
	if !ok {
		return "", false
	}
	delete(p.stickyByUser, username)
	return backend, true
}

type connectionJob struct {
	client         net.Conn
	defaultBackend string
}

func closeWrite(conn net.Conn) {
	if tcpConn, ok := conn.(*net.TCPConn); ok {
		_ = tcpConn.CloseWrite()
	}
}

func writeAll(w io.Writer, b []byte) error {
	written := 0
	for written < len(b) {
		n, err := w.Write(b[written:])
		if err != nil {
			return err
		}
		written += n
	}
	return nil
}

func sessionIDFromAddr(remote string) string {
	safe := strings.NewReplacer(":", "_", ".", "_", "[", "", "]", "").Replace(remote)
	if safe == "" {
		return fmt.Sprintf("sess_%d", time.Now().UnixNano())
	}
	return "sess_" + safe
}

func transferDestination(handshakeServerAddress string, listenerAddr net.Addr) (host string, port int) {
	host = sanitizeTransferHost(handshakeServerAddress)

	switch addr := listenerAddr.(type) {
	case *net.TCPAddr:
		port = addr.Port
		if host == "" {
			host = addr.IP.String()
		}
	default:
		if h, p, err := net.SplitHostPort(listenerAddr.String()); err == nil {
			if host == "" {
				host = h
			}
			if parsed, err := parsePort(p); err == nil {
				port = parsed
			}
		}
	}

	if host == "" || host == "::" || host == "0.0.0.0" || host == ":::" {
		host = "127.0.0.1"
	}
	if port <= 0 {
		port = 25577
	}
	return host, port
}

func sanitizeTransferHost(in string) string {
	s := strings.TrimSpace(in)
	if s == "" {
		return ""
	}
	if idx := strings.IndexByte(s, 0x00); idx >= 0 {
		s = s[:idx]
	}
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	if h, _, err := net.SplitHostPort(s); err == nil {
		return h
	}
	return s
}

func parsePort(raw string) (int, error) {
	n, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || n <= 0 || n > 65535 {
		return 0, fmt.Errorf("invalid port: %s", raw)
	}
	return n, nil
}

func (p *Proxy) handleStatusRequest(client net.Conn) {
	packetID, payload, _, err := mcproto.ReadPacket(client)
	if err != nil || packetID != 0 {
		return
	}
	if len(payload) != 0 {
		return
	}

	_ = mcproto.WriteStatusResponse(
		client,
		p.cfg.Status.VersionName,
		p.cfg.Status.Protocol,
		p.cfg.Status.MOTD,
		p.cfg.Status.MaxPlayers,
		p.cfg.Status.OnlinePlayers,
	)

	packetID, pingPayload, _, err := mcproto.ReadPacket(client)
	if err != nil || packetID != 1 {
		return
	}
	_ = mcproto.WritePong(client, pingPayload)
}
