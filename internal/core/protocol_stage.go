package core

import (
	"context"
	"net"

	"github.com/mesuke/velocity-go/internal/mcproto"
)

type ProtocolStage string

const (
	StageAccepted          ProtocolStage = "accepted"
	StageHandshakeRead     ProtocolStage = "handshake_read"
	StageLoginStartRead    ProtocolStage = "login_start_read"
	StageRouteSelected     ProtocolStage = "route_selected"
	StageBackendConnected  ProtocolStage = "backend_connected"
	StageProxyRelayRunning ProtocolStage = "proxy_relay_running"
)

// SessionContext is a mutable connection state used by future protocol
// terminators (encryption/compression aware pipeline).
type SessionContext struct {
	SessionID      string
	RemoteAddr     string
	DefaultBackend string

	Handshake    mcproto.Handshake
	HandshakeRaw []byte
	LoginStartRaw []byte
	Username     string

	TargetBackend string
	RouteReason   string
	BackendAddr   string

	Stage ProtocolStage
}

// LoginTerminator is an extension point for future login termination features
// (encryption/compression/modern-forwarding).
type LoginTerminator interface {
	Prepare(ctx context.Context, state *SessionContext) error
	PumpLogin(ctx context.Context, state *SessionContext, client net.Conn, backend net.Conn) error
}

type TransparentLoginTerminator struct{}

func (TransparentLoginTerminator) Prepare(_ context.Context, _ *SessionContext) error {
	return nil
}

func (TransparentLoginTerminator) PumpLogin(_ context.Context, state *SessionContext, _ net.Conn, backend net.Conn) error {
	if err := writeAll(backend, state.HandshakeRaw); err != nil {
		return err
	}
	return writeAll(backend, state.LoginStartRaw)
}
