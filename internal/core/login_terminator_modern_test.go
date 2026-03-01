package core

import (
	"bytes"
	"context"
	"encoding/binary"
	"testing"
	"time"

	"github.com/mesuke/velocity-go/internal/mcproto"
)

func TestModernBuildForwardingPayload(t *testing.T) {
	term := NewModernForwardingTerminator("test-secret", 100*time.Millisecond)
	state := &SessionContext{
		RemoteAddr: "127.0.0.1:25565",
		Username:   "Notch",
	}

	payload, err := term.buildForwardingPayload(context.Background(), state, modernForwardingPayloadVersionMin, nil)
	if err != nil {
		t.Fatalf("build forwarding payload: %v", err)
	}
	body, err := decodeForwardingPayload("test-secret", payload)
	if err != nil {
		t.Fatalf("decode forwarding payload: %v", err)
	}

	r := bytes.NewReader(body)
	version, err := readVarIntField(r)
	if err != nil {
		t.Fatalf("read version: %v", err)
	}
	if version != modernForwardingPayloadVersionMin {
		t.Fatalf("unexpected version: %d", version)
	}
	ip, err := readStringField(r)
	if err != nil {
		t.Fatalf("read ip: %v", err)
	}
	if ip != "127.0.0.1" {
		t.Fatalf("unexpected ip: %s", ip)
	}
	uuid := make([]byte, 16)
	if _, err := r.Read(uuid); err != nil {
		t.Fatalf("read uuid bytes: %v", err)
	}
	name, err := readStringField(r)
	if err != nil {
		t.Fatalf("read username: %v", err)
	}
	if name != "Notch" {
		t.Fatalf("unexpected username: %s", name)
	}
}

func TestParseLoginPluginRequest(t *testing.T) {
	payload := make([]byte, 0, 64)
	payload = append(payload, encodeVarIntField(42)...)
	payload = append(payload, encodeStringField(velocityPlayerInfoChannel)...)
	payload = append(payload, 0x04)

	id, channel, requestData, err := parseLoginPluginRequest(payload)
	if err != nil {
		t.Fatalf("parse request: %v", err)
	}
	if id != 42 {
		t.Fatalf("unexpected request id: %d", id)
	}
	if channel != velocityPlayerInfoChannel {
		t.Fatalf("unexpected channel: %s", channel)
	}
	if len(requestData) != 1 || requestData[0] != 0x04 {
		t.Fatalf("unexpected request data: %v", requestData)
	}
}

func TestSelectForwardingVersion(t *testing.T) {
	v, err := selectForwardingVersion(protocolMC1193, []byte{0x04}, nil)
	if err != nil {
		t.Fatalf("select forwarding version: %v", err)
	}
	if v != modernForwardingPayloadVersionV4 {
		t.Fatalf("unexpected selected version: %d", v)
	}

	v, err = selectForwardingVersion(protocolMC1193, []byte{0x03}, nil)
	if err != nil {
		t.Fatalf("select forwarding version: %v", err)
	}
	if v != modernForwardingPayloadVersionMin {
		t.Fatalf("unexpected selected version for requested v3: %d", v)
	}

	v, err = selectForwardingVersion(760, []byte{0x04}, nil)
	if err != nil {
		t.Fatalf("select forwarding version: %v", err)
	}
	if v != modernForwardingPayloadVersionMin {
		t.Fatalf("unexpected selected version for 1.19.2 protocol: %d", v)
	}

	key := &playerKeyData{
		expiryMillis:   1234,
		publicKeyBytes: []byte{0x01},
		signatureBytes: []byte{0x02},
	}
	v, err = selectForwardingVersion(protocolMC119, []byte{0x02}, key)
	if err != nil {
		t.Fatalf("select forwarding version: %v", err)
	}
	if v != modernForwardingPayloadVersionV2 {
		t.Fatalf("unexpected selected version for 1.19 protocol: %d", v)
	}
	v, err = selectForwardingVersion(protocolMC1191, []byte{0x03}, key)
	if err != nil {
		t.Fatalf("select forwarding version: %v", err)
	}
	if v != modernForwardingPayloadVersionV3 {
		t.Fatalf("unexpected selected version for 1.19.1 protocol: %d", v)
	}
}

func TestParsePlayerKeyFromLoginStart(t *testing.T) {
	packet := make([]byte, 0, 128)
	packet = append(packet, encodeVarIntField(0)...)
	packet = append(packet, encodeStringField("Notch")...)
	packet = append(packet, 0x01)
	var expiry [8]byte
	binary.BigEndian.PutUint64(expiry[:], uint64(123456))
	packet = append(packet, expiry[:]...)
	packet = append(packet, encodeVarIntField(3)...)
	packet = append(packet, []byte{0x11, 0x22, 0x33}...)
	packet = append(packet, encodeVarIntField(2)...)
	packet = append(packet, []byte{0x44, 0x55}...)
	packet = append(packet, 0x01)
	signer := []byte{
		0x00, 0x11, 0x22, 0x33,
		0x44, 0x55, 0x66, 0x77,
		0x88, 0x99, 0xaa, 0xbb,
		0xcc, 0xdd, 0xee, 0xff,
	}
	packet = append(packet, signer...)
	frame := make([]byte, 0, len(packet)+5)
	frame = append(frame, encodeVarIntField(len(packet))...)
	frame = append(frame, packet...)

	key, err := parsePlayerKeyFromLoginStart(protocolMC1191, frame)
	if err != nil {
		t.Fatalf("parse player key: %v", err)
	}
	if key == nil {
		t.Fatalf("expected parsed key")
	}
	if key.expiryMillis != 123456 {
		t.Fatalf("unexpected expiry: %d", key.expiryMillis)
	}
	if len(key.signerUUID) != 16 {
		t.Fatalf("unexpected signer uuid length: %d", len(key.signerUUID))
	}
}

func TestBuildLoginPluginResponsePacket(t *testing.T) {
	frame := buildLoginPluginResponsePacket(7, true, []byte{0x01, 0x02, 0x03})
	packetID, payload, _, err := readPacketFromBytes(frame)
	if err != nil {
		t.Fatalf("decode packet: %v", err)
	}
	if packetID != loginServerboundCustomQueryPacketID {
		t.Fatalf("unexpected packet id: %d", packetID)
	}
	r := bytes.NewReader(payload)
	reqID, err := readVarIntField(r)
	if err != nil {
		t.Fatalf("read request id: %v", err)
	}
	if reqID != 7 {
		t.Fatalf("unexpected request id: %d", reqID)
	}
	ok, err := r.ReadByte()
	if err != nil {
		t.Fatalf("read successful: %v", err)
	}
	if ok != 0x01 {
		t.Fatalf("unexpected success flag: %d", ok)
	}
}

func readPacketFromBytes(frame []byte) (int, []byte, []byte, error) {
	return mcproto.ReadPacket(bytes.NewReader(frame))
}
