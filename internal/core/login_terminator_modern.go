package core

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"strings"
	"time"

	"github.com/mesuke/velocity-go/internal/mcproto"
)

const (
	loginClientboundCustomQueryPacketID     = 0x04
	loginServerboundCustomQueryPacketID     = 0x02
	velocityPlayerInfoChannel               = "velocity:player_info"
	modernForwardingPayloadVersionMin   int = 1
	modernForwardingPayloadVersionV2    int = 2
	modernForwardingPayloadVersionV3    int = 3
	modernForwardingPayloadVersionV4    int = 4
	modernForwardingPayloadVersionMax   int = modernForwardingPayloadVersionV4
	protocolMC119                       int = 759
	protocolMC1191                      int = 760
	protocolMC1193                      int = 761
	protocolMC1202                      int = 764
)

type ModernForwardingTerminator struct {
	secret   string
	provider *legacyForwardingProvider
}

func NewModernForwardingTerminator(secret string, timeout time.Duration) *ModernForwardingTerminator {
	return &ModernForwardingTerminator{
		secret:   strings.TrimSpace(secret),
		provider: newLegacyForwardingProvider(timeout),
	}
}

func (t *ModernForwardingTerminator) Prepare(_ context.Context, _ *SessionContext) error {
	if t.secret == "" {
		return errors.New("modern forwarding requires runtime.forwarding_secret")
	}
	return nil
}

func (t *ModernForwardingTerminator) PumpLogin(ctx context.Context, state *SessionContext, client net.Conn, backend net.Conn) error {
	if err := writeAll(backend, state.HandshakeRaw); err != nil {
		return err
	}
	if err := writeAll(backend, state.LoginStartRaw); err != nil {
		return err
	}

	for {
		packetID, payload, raw, err := mcproto.ReadPacket(backend)
		if err != nil {
			return err
		}
		log.Printf("[modern-forwarding] session=%s user=%s backend=%s backend_login_packet id=%d payload_bytes=%d",
			state.SessionID, state.Username, state.TargetBackend, packetID, len(payload))
		if packetID != loginClientboundCustomQueryPacketID {
			if err := writeAll(client, raw); err != nil {
				return err
			}
			return nil
		}

		requestID, channel, requestData, err := parseLoginPluginRequest(payload)
		if err != nil {
			// Keep compatibility with unknown/unsupported login queries.
			log.Printf("[modern-forwarding] session=%s user=%s backend=%s passthrough=unparsed-login-query",
				state.SessionID, state.Username, state.TargetBackend)
			if err := writeAll(client, raw); err != nil {
				return err
			}
			if err := relayLoginPluginResponse(client, backend); err != nil {
				return err
			}
			continue
		}

		if channel != velocityPlayerInfoChannel {
			log.Printf("[modern-forwarding] session=%s user=%s backend=%s passthrough=login-query channel=%s request_id=%d",
				state.SessionID, state.Username, state.TargetBackend, channel, requestID)
			if err := writeAll(client, raw); err != nil {
				return err
			}
			if err := relayLoginPluginResponse(client, backend); err != nil {
				return err
			}
			continue
		}

		playerKey, err := parsePlayerKeyFromLoginStart(state.Handshake.ProtocolVersion, state.LoginStartRaw)
		if err != nil {
			return err
		}
		version, err := selectForwardingVersion(state.Handshake.ProtocolVersion, requestData, playerKey)
		if err != nil {
			return err
		}
		requested := requestedForwardingVersion(requestData)
		log.Printf("[modern-forwarding] session=%s user=%s backend=%s protocol=%d request_id=%d requested=%d selected=%d has_key=%t",
			state.SessionID,
			state.Username,
			state.TargetBackend,
			state.Handshake.ProtocolVersion,
			requestID,
			requested,
			version,
			playerKey != nil,
		)
		forwardingData, err := t.buildForwardingPayload(ctx, state, version, playerKey)
		if err != nil {
			return err
		}
		responseFrame := buildLoginPluginResponsePacket(requestID, true, forwardingData)
		if err := writeAll(backend, responseFrame); err != nil {
			return err
		}
	}
}

func requestedForwardingVersion(requestData []byte) int {
	if len(requestData) == 0 {
		return modernForwardingPayloadVersionMin
	}
	return int(requestData[0])
}

func relayLoginPluginResponse(client net.Conn, backend net.Conn) error {
	packetID, _, raw, err := mcproto.ReadPacket(client)
	if err != nil {
		return err
	}
	if packetID != loginServerboundCustomQueryPacketID {
		return fmt.Errorf("unexpected login plugin response packet id: %d", packetID)
	}
	return writeAll(backend, raw)
}

func parseLoginPluginRequest(payload []byte) (requestID int, channel string, data []byte, err error) {
	r := bytes.NewReader(payload)
	requestID, err = readVarIntField(r)
	if err != nil {
		return 0, "", nil, err
	}
	channel, err = readStringField(r)
	if err != nil {
		return 0, "", nil, err
	}
	rest, err := io.ReadAll(r)
	if err != nil {
		return 0, "", nil, err
	}
	return requestID, channel, rest, nil
}

func buildLoginPluginResponsePacket(requestID int, successful bool, data []byte) []byte {
	payload := make([]byte, 0, len(data)+8)
	payload = append(payload, encodeVarIntField(requestID)...)
	if successful {
		payload = append(payload, 0x01)
		payload = append(payload, data...)
	} else {
		payload = append(payload, 0x00)
	}

	body := make([]byte, 0, len(payload)+5)
	body = append(body, encodeVarIntField(loginServerboundCustomQueryPacketID)...)
	body = append(body, payload...)

	frame := make([]byte, 0, len(body)+5)
	frame = append(frame, encodeVarIntField(len(body))...)
	frame = append(frame, body...)
	return frame
}

type profileProperty struct {
	Name      string `json:"name"`
	Value     string `json:"value"`
	Signature string `json:"signature,omitempty"`
}

func selectForwardingVersion(protocolVersion int, requestData []byte, key *playerKeyData) (int, error) {
	if len(requestData) == 0 {
		return modernForwardingPayloadVersionMin, nil
	}
	requested := int(requestData[0])
	if requested < modernForwardingPayloadVersionMin {
		return 0, fmt.Errorf("unsupported forwarding version requested: %d", requested)
	}
	if requested > modernForwardingPayloadVersionMax {
		requested = modernForwardingPayloadVersionMax
	}

	// Align with Velocity behavior:
	// - 1.19.3+ can use lazy session (v4).
	// - v2/v3 require identified-key extraction from login start, which is not
	//   implemented yet in this proxy; fall back to v1.
	if requested > modernForwardingPayloadVersionMin {
		if protocolVersion >= protocolMC1193 {
			if requested >= modernForwardingPayloadVersionV4 {
				return modernForwardingPayloadVersionV4, nil
			}
			return modernForwardingPayloadVersionMin, nil
		}
		if key == nil {
			return modernForwardingPayloadVersionMin, nil
		}
		switch {
		case protocolVersion == protocolMC119:
			if requested >= modernForwardingPayloadVersionV2 {
				return modernForwardingPayloadVersionV2, nil
			}
		case protocolVersion >= protocolMC1191:
			if requested >= modernForwardingPayloadVersionV3 {
				return modernForwardingPayloadVersionV3, nil
			}
		}
		return modernForwardingPayloadVersionMin, nil
	}
	return modernForwardingPayloadVersionMin, nil
}

func (t *ModernForwardingTerminator) buildForwardingPayload(ctx context.Context, state *SessionContext, version int, key *playerKeyData) ([]byte, error) {
	ip := parseRemoteIP(state.RemoteAddr)
	uuidText, propsJSON := t.provider.lookupProfile(ctx, state.Username)
	uuidBytes, err := parseUUIDBytes(uuidText)
	if err != nil {
		return nil, err
	}

	var props []profileProperty
	if strings.TrimSpace(propsJSON) != "" {
		if err := json.Unmarshal([]byte(propsJSON), &props); err != nil {
			props = nil
		}
	}
	log.Printf("[modern-forwarding] session=%s user=%s profile_uuid=%s props=%d",
		state.SessionID, state.Username, uuidText, len(props))

	body := make([]byte, 0, 512)
	body = append(body, encodeVarIntField(version)...)
	body = append(body, encodeStringField(ip)...)
	body = append(body, uuidBytes...)
	body = append(body, encodeStringField(state.Username)...)
	body = append(body, encodeVarIntField(len(props))...)
	for _, prop := range props {
		body = append(body, encodeStringField(prop.Name)...)
		body = append(body, encodeStringField(prop.Value)...)
		if prop.Signature != "" {
			body = append(body, 0x01)
			body = append(body, encodeStringField(prop.Signature)...)
		} else {
			body = append(body, 0x00)
		}
	}
	if version >= modernForwardingPayloadVersionV2 && version < modernForwardingPayloadVersionV4 {
		if key == nil {
			return nil, errors.New("forwarding v2/v3 requires player key data")
		}
		var expiry [8]byte
		binary.BigEndian.PutUint64(expiry[:], uint64(key.expiryMillis))
		body = append(body, expiry[:]...)
		body = append(body, encodeVarIntField(len(key.publicKeyBytes))...)
		body = append(body, key.publicKeyBytes...)
		body = append(body, encodeVarIntField(len(key.signatureBytes))...)
		body = append(body, key.signatureBytes...)
		if version >= modernForwardingPayloadVersionV3 {
			if len(key.signerUUID) == 16 {
				body = append(body, 0x01)
				body = append(body, key.signerUUID...)
			} else {
				body = append(body, 0x00)
			}
		}
	}

	mac := hmac.New(sha256.New, []byte(t.secret))
	if _, err := mac.Write(body); err != nil {
		return nil, err
	}
	signature := mac.Sum(nil)
	out := make([]byte, 0, len(signature)+len(body))
	out = append(out, signature...)
	out = append(out, body...)
	return out, nil
}

type playerKeyData struct {
	expiryMillis   int64
	publicKeyBytes []byte
	signatureBytes []byte
	signerUUID     []byte
}

func parsePlayerKeyFromLoginStart(protocolVersion int, loginStartRaw []byte) (*playerKeyData, error) {
	if protocolVersion < protocolMC119 || protocolVersion >= protocolMC1193 {
		return nil, nil
	}
	packetID, payload, _, err := mcproto.ReadPacket(bytes.NewReader(loginStartRaw))
	if err != nil {
		return nil, err
	}
	if packetID != 0 {
		return nil, fmt.Errorf("unexpected login start packet id: %d", packetID)
	}
	r := bytes.NewReader(payload)
	if _, err := readStringField(r); err != nil {
		return nil, err
	}
	hasKey, err := readBoolField(r)
	if err != nil {
		return nil, err
	}
	var key *playerKeyData
	if hasKey {
		expiry, err := readInt64Field(r)
		if err != nil {
			return nil, err
		}
		pub, err := readByteArrayField(r)
		if err != nil {
			return nil, err
		}
		sig, err := readByteArrayField(r)
		if err != nil {
			return nil, err
		}
		key = &playerKeyData{
			expiryMillis:   expiry,
			publicKeyBytes: pub,
			signatureBytes: sig,
		}
	}
	if protocolVersion >= protocolMC1202 {
		// 1.20.2+ always has holder uuid in login start, but player key has been
		// removed from login packet since 1.19.3. This path is unreachable.
		return key, nil
	}
	if protocolVersion >= protocolMC1191 {
		hasSigner, err := readBoolField(r)
		if err != nil {
			return nil, err
		}
		if hasSigner {
			uuid, err := readUUIDBytesField(r)
			if err != nil {
				return nil, err
			}
			if key != nil {
				key.signerUUID = uuid
			}
		}
	}
	return key, nil
}

func readBoolField(r *bytes.Reader) (bool, error) {
	b, err := r.ReadByte()
	if err != nil {
		return false, err
	}
	return b != 0, nil
}

func readInt64Field(r *bytes.Reader) (int64, error) {
	var buf [8]byte
	if _, err := io.ReadFull(r, buf[:]); err != nil {
		return 0, err
	}
	return int64(binary.BigEndian.Uint64(buf[:])), nil
}

func readByteArrayField(r *bytes.Reader) ([]byte, error) {
	n, err := readVarIntField(r)
	if err != nil {
		return nil, err
	}
	if n < 0 || n > r.Len() {
		return nil, fmt.Errorf("invalid byte array length: %d", n)
	}
	buf := make([]byte, n)
	if _, err := io.ReadFull(r, buf); err != nil {
		return nil, err
	}
	return buf, nil
}

func readUUIDBytesField(r *bytes.Reader) ([]byte, error) {
	buf := make([]byte, 16)
	if _, err := io.ReadFull(r, buf); err != nil {
		return nil, err
	}
	return buf, nil
}

func parseUUIDBytes(uuidText string) ([]byte, error) {
	hexText := strings.ReplaceAll(strings.TrimSpace(uuidText), "-", "")
	if len(hexText) != 32 {
		return nil, fmt.Errorf("invalid uuid length: %d", len(hexText))
	}
	raw, err := hex.DecodeString(hexText)
	if err != nil {
		return nil, err
	}
	if len(raw) != 16 {
		return nil, fmt.Errorf("invalid uuid bytes: %d", len(raw))
	}
	return raw, nil
}

func decodeForwardingPayload(secret string, payload []byte) ([]byte, error) {
	if len(payload) < sha256.Size {
		return nil, io.ErrUnexpectedEOF
	}
	signature := payload[:sha256.Size]
	body := payload[sha256.Size:]
	mac := hmac.New(sha256.New, []byte(secret))
	if _, err := mac.Write(body); err != nil {
		return nil, err
	}
	if !hmac.Equal(signature, mac.Sum(nil)) {
		return nil, errors.New("invalid forwarding signature")
	}
	return body, nil
}
