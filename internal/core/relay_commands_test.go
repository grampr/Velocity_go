package core

import (
	"errors"
	"testing"
)

func TestParseProxyCommand(t *testing.T) {
	payload := append([]byte{}, encodeStringField("server")...)
	cmd, ok := parseProxyCommand(774, 0x07, payload)
	if !ok {
		t.Fatalf("expected command packet")
	}
	if cmd != "server" {
		t.Fatalf("unexpected cmd: %s", cmd)
	}
}

func TestParseProxyCommandIgnore(t *testing.T) {
	payload := append([]byte{}, encodeStringField("help")...)
	if _, ok := parseProxyCommand(774, 0x44, payload); ok {
		t.Fatalf("packet id 0x44 must not be treated as serverbound command")
	}
}

func TestFormatServerListMessage(t *testing.T) {
	msg := formatServerListMessage("lobby", map[string]string{
		"lobby": "127.0.0.1:25565",
		"pvp":   "127.0.0.1:25566",
	})
	if msg == "" || msg[0] != '[' {
		t.Fatalf("unexpected message: %s", msg)
	}
}

func TestBuildProxyTabCompletionsRoot(t *testing.T) {
	start, length, offers, ok := buildProxyTabCompletions("/ser", map[string]string{"lobby": "127.0.0.1:25565"})
	if !ok {
		t.Fatalf("expected intercept")
	}
	if start != 1 || length != 3 {
		t.Fatalf("unexpected range: %d %d", start, length)
	}
	if len(offers) != 1 || offers[0] != "server" {
		t.Fatalf("unexpected offers: %v", offers)
	}
}

func TestBuildProxyTabCompletionsServerArg(t *testing.T) {
	start, length, offers, ok := buildProxyTabCompletions("/server lo", map[string]string{
		"lobby": "127.0.0.1:25565",
		"pvp":   "127.0.0.1:25566",
	})
	if !ok {
		t.Fatalf("expected intercept")
	}
	if start != 8 || length != 2 {
		t.Fatalf("unexpected range: %d %d", start, length)
	}
	if len(offers) != 1 || offers[0] != "lobby" {
		t.Fatalf("unexpected offers: %v", offers)
	}
}

func TestBuildProxyTabCompletionsNoSlash(t *testing.T) {
	start, length, offers, ok := buildProxyTabCompletions("ser", map[string]string{"lobby": "127.0.0.1:25565"})
	if !ok {
		t.Fatalf("expected intercept")
	}
	if start != 0 || length != 3 {
		t.Fatalf("unexpected range: %d %d", start, length)
	}
	if len(offers) != 1 || offers[0] != "server" {
		t.Fatalf("unexpected offers: %v", offers)
	}
}

func TestAppendServerLiteralToCommandTree(t *testing.T) {
	orig := buildServerOnlyCommandTreePayload()
	rewritten, ok := appendServerLiteralToCommandTree(orig)
	if !ok {
		t.Fatalf("expected rewrite")
	}
	if len(rewritten) <= len(orig) {
		t.Fatalf("expected bigger payload: %d <= %d", len(rewritten), len(orig))
	}
	count, _, ok := decodeVarIntAt(rewritten, 0)
	if !ok || count != 3 {
		t.Fatalf("unexpected node count: %d (ok=%t)", count, ok)
	}
	if rewritten[len(rewritten)-1] != 0x00 {
		t.Fatalf("unexpected root index byte: %d", rewritten[len(rewritten)-1])
	}
}

func TestAsBackendSwitchRequest(t *testing.T) {
	req, ok := asBackendSwitchRequest(&backendSwitchRequestError{TargetBackend: "lobby"})
	if !ok || req == nil || req.TargetBackend != "lobby" {
		t.Fatalf("unexpected req=%v ok=%t", req, ok)
	}
	if _, ok := asBackendSwitchRequest(errors.New("x")); ok {
		t.Fatalf("non-switch error must not match")
	}
}

func TestTransferPacketVersioning(t *testing.T) {
	if !transferPacketSupported(774) {
		t.Fatalf("protocol 774 must support transfer")
	}
	if transferPacketID(774) != 0x7F {
		t.Fatalf("unexpected id for 774: %d", transferPacketID(774))
	}
	if transferPacketID(768) != 0x7A {
		t.Fatalf("unexpected id for 768: %d", transferPacketID(768))
	}
	if transferPacketID(766) != 0x73 {
		t.Fatalf("unexpected id for 766: %d", transferPacketID(766))
	}
	if transferPacketSupported(765) {
		t.Fatalf("protocol 765 must not support transfer")
	}
}
