package core

import (
	"testing"

	"github.com/mesuke/velocity-go/internal/config"
)

func TestSelectBackend(t *testing.T) {
	t.Parallel()
	rules := []config.RouteRule{
		{Backend: "staff", UsernamePrefix: "admin"},
		{Backend: "event", HostEquals: "event.example.com"},
		{Backend: "dev", HostSuffix: ".dev.local"},
	}

	got := selectBackend("lobby", rules, "event.example.com", "alice")
	if got.Backend != "event" {
		t.Fatalf("backend = %q; want event", got.Backend)
	}

	got = selectBackend("lobby", rules, "x.dev.local", "bob")
	if got.Backend != "dev" {
		t.Fatalf("backend = %q; want dev", got.Backend)
	}

	got = selectBackend("lobby", rules, "main.example.com", "admin123")
	if got.Backend != "staff" {
		t.Fatalf("backend = %q; want staff", got.Backend)
	}

	got = selectBackend("lobby", rules, "main.example.com", "guest")
	if got.Backend != "lobby" {
		t.Fatalf("backend = %q; want lobby", got.Backend)
	}
}
