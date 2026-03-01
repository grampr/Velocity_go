package core

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"net"

	"github.com/mesuke/velocity-go/internal/mcproto"
)

func relayBackendToClientPacketAware(dst net.Conn, src net.Conn, brand string, debug bool, debugLimit int, username string, protocol int, enableProxyCommands bool) error {
	seen := 0
	for {
		packetID, payload, _, err := mcproto.ReadPacket(src)
		if err != nil {
			return err
		}
		if enableProxyCommands && isLikelyAvailableCommandsPacket(protocol, packetID) {
			// Keep backend commands and append "/server" into the Brigadier tree.
			if rewritten, ok := appendServerLiteralToCommandTree(payload); ok {
				payload = rewritten
				log.Printf("[proxy-commands] available-commands patched packet_id=0x%02x protocol=%d bytes=%d",
					packetID, protocol, len(payload))
			} else if packetID == availableCommandsPacketID(protocol) {
				// Expected packet ID but parse failed; send minimal tree as fallback.
				payload = buildServerOnlyCommandTreePayload()
				log.Printf("[proxy-commands] fallback to minimal command tree protocol=%d packet_id=0x%02x", protocol, packetID)
			}
		}
		if debug && seen < debugLimit {
			containsTextures := bytes.Contains(payload, []byte("textures"))
			containsUsername := username != "" && bytes.Contains(payload, []byte(username))
			upsert := isLikelyUpsertPlayerInfoPacket(protocol, packetID)
			log.Printf("[debug-clientbound] user=%s packet_id=%d payload_bytes=%d has_textures=%t has_username=%t",
				username, packetID, len(payload), containsTextures, containsUsername)
			if upsert {
				log.Printf("[debug-clientbound] user=%s packet_id=%d likely=upsert_player_info", username, packetID)
			}
			seen++
		}
		if out, ok := maybeRewriteBrandPayload(payload, brand); ok {
			payload = out
		}
		if err := writePacketFrame(dst, packetID, payload); err != nil {
			return err
		}
	}
}

func isLikelyUpsertPlayerInfoPacket(protocol int, packetID int) bool {
	switch {
	case protocol >= 774:
		return packetID == 0x44
	case protocol >= 772:
		return packetID == 0x40
	case protocol >= 770:
		return packetID == 0x3F
	case protocol >= 768:
		return packetID == 0x40
	case protocol >= 766:
		return packetID == 0x3E
	case protocol >= 764:
		return packetID == 0x3C
	case protocol >= 762:
		return packetID == 0x3A
	case protocol >= 761:
		return packetID == 0x36
	default:
		return false
	}
}

func maybeRewriteBrandPayload(payload []byte, brand string) ([]byte, bool) {
	if len(payload) == 0 || brand == "" {
		return nil, false
	}
	r := bytes.NewReader(payload)
	channel, err := readStringField(r)
	if err != nil || channel != "minecraft:brand" {
		return nil, false
	}
	_, err = readStringField(r)
	if err != nil {
		return nil, false
	}
	rewritten := make([]byte, 0, len(payload)+16)
	rewritten = append(rewritten, encodeStringField(channel)...)
	rewritten = append(rewritten, encodeStringField(brand)...)
	rest, _ := io.ReadAll(r)
	rewritten = append(rewritten, rest...)
	return rewritten, true
}

func writePacketFrame(w io.Writer, packetID int, payload []byte) error {
	body := make([]byte, 0, len(payload)+5)
	body = append(body, encodeVarIntField(packetID)...)
	body = append(body, payload...)
	frame := make([]byte, 0, len(body)+5)
	frame = append(frame, encodeVarIntField(len(body))...)
	frame = append(frame, body...)
	return writeAll(w, frame)
}

func readStringField(r *bytes.Reader) (string, error) {
	n, err := readVarIntField(r)
	if err != nil {
		return "", err
	}
	if n < 0 || n > r.Len() {
		return "", fmt.Errorf("invalid string length: %d", n)
	}
	buf := make([]byte, n)
	if _, err := io.ReadFull(r, buf); err != nil {
		return "", err
	}
	return string(buf), nil
}

func readVarIntField(r *bytes.Reader) (int, error) {
	var numRead int
	var result int
	for {
		b, err := r.ReadByte()
		if err != nil {
			return 0, err
		}
		result |= int(b&0x7F) << (7 * numRead)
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

func encodeStringField(s string) []byte {
	raw := []byte(s)
	out := make([]byte, 0, len(raw)+5)
	out = append(out, encodeVarIntField(len(raw))...)
	out = append(out, raw...)
	return out
}

func encodeVarIntField(value int) []byte {
	out := make([]byte, 0, 5)
	v := value
	for {
		if (v & ^0x7F) == 0 {
			out = append(out, byte(v))
			return out
		}
		out = append(out, byte((v&0x7F)|0x80))
		v >>= 7
	}
}
