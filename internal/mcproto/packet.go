package mcproto

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
)

const maxPacketLength = 1 << 20

type Handshake struct {
	ProtocolVersion int
	ServerAddress   string
	ServerPort      uint16
	NextState       int
}

const (
	NextStateStatus = 1
	NextStateLogin  = 2
)

func ReadHandshake(r io.Reader) (Handshake, []byte, error) {
	packetID, payload, raw, err := ReadPacket(r)
	if err != nil {
		return Handshake{}, nil, err
	}
	if packetID != 0 {
		return Handshake{}, nil, fmt.Errorf("expected handshake packet id 0, got %d", packetID)
	}

	pr := bytes.NewReader(payload)
	protocolVersion, err := readVarIntFromBytes(pr)
	if err != nil {
		return Handshake{}, nil, fmt.Errorf("read protocol version: %w", err)
	}
	serverAddr, err := readStringFromBytes(pr)
	if err != nil {
		return Handshake{}, nil, fmt.Errorf("read server address: %w", err)
	}
	var serverPort uint16
	if err := binary.Read(pr, binary.BigEndian, &serverPort); err != nil {
		return Handshake{}, nil, fmt.Errorf("read server port: %w", err)
	}
	nextState, err := readVarIntFromBytes(pr)
	if err != nil {
		return Handshake{}, nil, fmt.Errorf("read next state: %w", err)
	}

	return Handshake{
		ProtocolVersion: protocolVersion,
		ServerAddress:   serverAddr,
		ServerPort:      serverPort,
		NextState:       nextState,
	}, raw, nil
}

func ReadLoginStart(r io.Reader) (username string, raw []byte, err error) {
	packetID, payload, raw, err := ReadPacket(r)
	if err != nil {
		return "", nil, err
	}
	if packetID != 0 {
		return "", nil, fmt.Errorf("expected login start packet id 0, got %d", packetID)
	}

	pr := bytes.NewReader(payload)
	username, err = readStringFromBytes(pr)
	if err != nil {
		return "", nil, fmt.Errorf("read login username: %w", err)
	}
	return username, raw, nil
}

func ReadPacket(r io.Reader) (packetID int, payload []byte, raw []byte, err error) {
	length, lengthRaw, err := readVarIntWithRaw(r)
	if err != nil {
		return 0, nil, nil, err
	}
	if length <= 0 || length > maxPacketLength {
		return 0, nil, nil, fmt.Errorf("invalid packet length: %d", length)
	}

	body := make([]byte, length)
	if _, err := io.ReadFull(r, body); err != nil {
		return 0, nil, nil, err
	}
	bodyReader := bytes.NewReader(body)
	packetID, err = readVarIntFromBytes(bodyReader)
	if err != nil {
		return 0, nil, nil, err
	}
	payload, err = io.ReadAll(bodyReader)
	if err != nil {
		return 0, nil, nil, err
	}

	raw = make([]byte, 0, len(lengthRaw)+len(body))
	raw = append(raw, lengthRaw...)
	raw = append(raw, body...)
	return packetID, payload, raw, nil
}

func WriteStatusResponse(w io.Writer, versionName string, protocol int, motd string, maxPlayers int, onlinePlayers int) error {
	resp := map[string]any{
		"version": map[string]any{
			"name":     versionName,
			"protocol": protocol,
		},
		"players": map[string]any{
			"max":    maxPlayers,
			"online": onlinePlayers,
		},
		"description": map[string]any{
			"text": motd,
		},
	}
	jsonBytes, err := json.Marshal(resp)
	if err != nil {
		return err
	}

	payload := make([]byte, 0, len(jsonBytes)+8)
	payload = append(payload, encodeVarInt(0)...)
	payload = append(payload, encodeString(string(jsonBytes))...)
	return writePacket(w, payload)
}

func WritePong(w io.Writer, pingPayload []byte) error {
	if len(pingPayload) != 8 {
		return fmt.Errorf("invalid ping payload length: %d", len(pingPayload))
	}
	payload := make([]byte, 0, 16)
	payload = append(payload, encodeVarInt(1)...)
	payload = append(payload, pingPayload...)
	return writePacket(w, payload)
}

func BuildHandshakePacket(protocol int, host string, port uint16, nextState int) []byte {
	payload := make([]byte, 0, 64)
	payload = append(payload, encodeVarInt(0)...)
	payload = append(payload, encodeVarInt(protocol)...)
	payload = append(payload, encodeString(host)...)
	payload = append(payload, byte(port>>8), byte(port))
	payload = append(payload, encodeVarInt(nextState)...)

	frame := make([]byte, 0, len(payload)+5)
	frame = append(frame, encodeVarInt(len(payload))...)
	frame = append(frame, payload...)
	return frame
}

func BuildLoginStartPacket(username string) []byte {
	payload := make([]byte, 0, len(username)+8)
	payload = append(payload, encodeVarInt(0)...)
	payload = append(payload, encodeString(username)...)

	frame := make([]byte, 0, len(payload)+5)
	frame = append(frame, encodeVarInt(len(payload))...)
	frame = append(frame, payload...)
	return frame
}

func writePacket(w io.Writer, payload []byte) error {
	frame := make([]byte, 0, 5+len(payload))
	frame = append(frame, encodeVarInt(len(payload))...)
	frame = append(frame, payload...)
	_, err := w.Write(frame)
	return err
}

func readVarIntWithRaw(r io.Reader) (int, []byte, error) {
	var numRead int
	var result int
	raw := make([]byte, 0, 5)
	for {
		var b [1]byte
		if _, err := io.ReadFull(r, b[:]); err != nil {
			return 0, nil, err
		}
		raw = append(raw, b[0])

		value := int(b[0] & 0x7F)
		result |= value << (7 * numRead)
		numRead++
		if numRead > 5 {
			return 0, nil, fmt.Errorf("varint too big")
		}
		if (b[0] & 0x80) == 0 {
			break
		}
	}
	return result, raw, nil
}

func readVarIntFromBytes(r *bytes.Reader) (int, error) {
	var numRead int
	var result int
	for {
		b, err := r.ReadByte()
		if err != nil {
			return 0, err
		}
		value := int(b & 0x7F)
		result |= value << (7 * numRead)
		numRead++
		if numRead > 5 {
			return 0, fmt.Errorf("varint too big")
		}
		if (b & 0x80) == 0 {
			break
		}
	}
	return result, nil
}

func readStringFromBytes(r *bytes.Reader) (string, error) {
	length, err := readVarIntFromBytes(r)
	if err != nil {
		return "", err
	}
	if length < 0 || length > maxPacketLength {
		return "", fmt.Errorf("invalid string length: %d", length)
	}
	buf := make([]byte, length)
	if _, err := io.ReadFull(r, buf); err != nil {
		return "", err
	}
	return string(buf), nil
}

func encodeString(s string) []byte {
	b := []byte(s)
	out := make([]byte, 0, len(b)+5)
	out = append(out, encodeVarInt(len(b))...)
	out = append(out, b...)
	return out
}

func encodeVarInt(v int) []byte {
	if v == 0 {
		return []byte{0}
	}
	out := make([]byte, 0, 5)
	uv := uint32(v)
	for uv != 0 {
		b := byte(uv & 0x7F)
		uv >>= 7
		if uv != 0 {
			b |= 0x80
		}
		out = append(out, b)
	}
	return out
}
