package mcproto

import (
	"bytes"
	"testing"
)

func TestReadHandshake(t *testing.T) {
	t.Parallel()
	packet := BuildHandshakePacket(769, "localhost", 25565, NextStateStatus)

	hs, raw, err := ReadHandshake(bytes.NewReader(packet))
	if err != nil {
		t.Fatalf("ReadHandshake() error = %v", err)
	}
	if hs.ProtocolVersion != 769 || hs.ServerAddress != "localhost" || hs.ServerPort != 25565 || hs.NextState != NextStateStatus {
		t.Fatalf("unexpected handshake: %+v", hs)
	}
	if !bytes.Equal(raw, packet) {
		t.Fatal("raw packet mismatch")
	}
}

func TestWriteStatusResponseAndPong(t *testing.T) {
	t.Parallel()
	var out bytes.Buffer
	if err := WriteStatusResponse(&out, "velocity-go", 769, "motd", 100, 5); err != nil {
		t.Fatalf("WriteStatusResponse() error = %v", err)
	}
	if out.Len() == 0 {
		t.Fatal("status response empty")
	}

	var pong bytes.Buffer
	ping := []byte{0, 0, 0, 0, 0, 0, 0, 1}
	if err := WritePong(&pong, ping); err != nil {
		t.Fatalf("WritePong() error = %v", err)
	}
	if pong.Len() == 0 {
		t.Fatal("pong response empty")
	}
}

func TestReadLoginStart(t *testing.T) {
	t.Parallel()
	packet := BuildLoginStartPacket("mesuke")
	username, raw, err := ReadLoginStart(bytes.NewReader(packet))
	if err != nil {
		t.Fatalf("ReadLoginStart() error = %v", err)
	}
	if username != "mesuke" {
		t.Fatalf("username = %q; want mesuke", username)
	}
	if !bytes.Equal(raw, packet) {
		t.Fatal("raw packet mismatch")
	}
}
