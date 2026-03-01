package core

import (
	"net"
	"testing"
)

func TestSanitizeTransferHost(t *testing.T) {
	if got := sanitizeTransferHost("play.example.com\x00FML\x00"); got != "play.example.com" {
		t.Fatalf("unexpected sanitized host: %q", got)
	}
	if got := sanitizeTransferHost(" "); got != "" {
		t.Fatalf("expected empty host, got %q", got)
	}
}

func TestTransferDestination(t *testing.T) {
	addr := &net.TCPAddr{IP: net.ParseIP("0.0.0.0"), Port: 25577}
	host, port := transferDestination("localhost", addr)
	if host != "localhost" || port != 25577 {
		t.Fatalf("unexpected destination: %s:%d", host, port)
	}
	host, port = transferDestination("", addr)
	if host != "127.0.0.1" || port != 25577 {
		t.Fatalf("unexpected fallback destination: %s:%d", host, port)
	}
}
