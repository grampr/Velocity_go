package core

import (
	"context"
	"net"
	"strings"
	"time"

	"github.com/mesuke/velocity-go/internal/mcproto"
)

type LegacyForwardingTerminator struct {
	provider *legacyForwardingProvider
}

func NewLegacyForwardingTerminator(timeout time.Duration) *LegacyForwardingTerminator {
	return &LegacyForwardingTerminator{
		provider: newLegacyForwardingProvider(timeout),
	}
}

func (t *LegacyForwardingTerminator) Prepare(ctx context.Context, state *SessionContext) error {
	if state == nil {
		return nil
	}
	forwardedHost := t.provider.forwardedHost(
		ctx,
		state.Handshake.ServerAddress,
		state.RemoteAddr,
		state.Username,
	)
	state.HandshakeRaw = mcproto.BuildHandshakePacket(
		state.Handshake.ProtocolVersion,
		forwardedHost,
		state.Handshake.ServerPort,
		state.Handshake.NextState,
	)
	return nil
}

func (t *LegacyForwardingTerminator) PumpLogin(_ context.Context, state *SessionContext, _ net.Conn, backend net.Conn) error {
	if err := writeAll(backend, state.HandshakeRaw); err != nil {
		return err
	}
	return writeAll(backend, state.LoginStartRaw)
}

func selectLoginTerminator(mode string, timeout time.Duration, secret string) LoginTerminator {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "legacy":
		return NewLegacyForwardingTerminator(timeout)
	case "modern":
		return NewModernForwardingTerminator(secret, timeout)
	default:
		return TransparentLoginTerminator{}
	}
}
