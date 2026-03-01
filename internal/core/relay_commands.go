package core

import (
	"bytes"
	"errors"
	"fmt"
	"log"
	"net"
	"sort"
	"strings"

	"github.com/mesuke/velocity-go/internal/mcproto"
)

func relayClientToBackendWithCommands(
	client net.Conn,
	backend net.Conn,
	protocol int,
	username string,
	currentBackend string,
	backends map[string]string,
	transferHost string,
	transferPort int,
) error {
	for {
		packetID, payload, raw, err := mcproto.ReadPacket(client)
		if err != nil {
			return err
		}
		handled, switchReq, err := maybeHandleProxyCommand(
			client,
			protocol,
			packetID,
			payload,
			username,
			currentBackend,
			backends,
			transferHost,
			transferPort,
		)
		if err != nil {
			return err
		}
		if switchReq != nil {
			return switchReq
		}
		if handled {
			continue
		}
		if err := writeAll(backend, raw); err != nil {
			return err
		}
	}
}

func maybeHandleProxyCommand(
	client net.Conn,
	protocol int,
	packetID int,
	payload []byte,
	username string,
	currentBackend string,
	backends map[string]string,
	transferHost string,
	transferPort int,
) (bool, *backendSwitchRequestError, error) {
	if handled, err := maybeHandleTabComplete(client, protocol, packetID, payload, backends); handled || err != nil {
		return handled, nil, err
	}

	command, ok := parseProxyCommand(protocol, packetID, payload)
	if !ok {
		return false, nil, nil
	}
	cmd := strings.TrimSpace(command)
	if cmd == "" {
		return false, nil, nil
	}
	parts := strings.Fields(cmd)
	if len(parts) == 0 || !strings.EqualFold(parts[0], "server") {
		return false, nil, nil
	}
	log.Printf("[proxy-commands] /server invoked user=%s raw=%q", username, cmd)
	if len(parts) == 1 {
		return true, nil, writeSystemChat(client, protocol, formatServerListMessage(currentBackend, backends))
	}
	target := parts[1]
	if _, ok := backends[target]; !ok {
		return true, nil, writeSystemChat(client, protocol, fmt.Sprintf("[velocity-go] unknown server: %s", target))
	}
	if target == currentBackend {
		return true, nil, writeSystemChat(client, protocol, fmt.Sprintf("[velocity-go] already connected: %s", target))
	}
	if transferPacketSupported(protocol) && transferHost != "" && transferPort > 0 {
		log.Printf("[proxy-commands] transfer switch user=%s target=%s transfer=%s:%d",
			username, target, transferHost, transferPort)
		if err := writeTransferPacket(client, protocol, transferHost, transferPort); err != nil {
			return true, nil, err
		}
		return true, &backendSwitchRequestError{TargetBackend: target}, nil
	}

	msg := fmt.Sprintf("[velocity-go] switching to %s... reconnect to apply", target)
	if !transferPacketSupported(protocol) {
		msg = fmt.Sprintf("[velocity-go] switching to %s... reconnect required (protocol %d has no transfer packet)", target, protocol)
	}
	if err := writeSystemChat(client, protocol, msg); err != nil {
		return true, nil, err
	}
	return true, &backendSwitchRequestError{TargetBackend: target}, nil
}

type backendSwitchRequestError struct {
	TargetBackend string
}

func (e *backendSwitchRequestError) Error() string {
	if e == nil {
		return "backend switch requested"
	}
	return "backend switch requested: " + e.TargetBackend
}

func asBackendSwitchRequest(err error) (*backendSwitchRequestError, bool) {
	var req *backendSwitchRequestError
	if errors.As(err, &req) {
		return req, true
	}
	return nil, false
}

func maybeHandleTabComplete(
	client net.Conn,
	protocol int,
	packetID int,
	payload []byte,
	backends map[string]string,
) (bool, error) {
	if !isServerboundTabCompletePacket(protocol, packetID) {
		return false, nil
	}
	txID, input, ok := parseTabCompleteRequestPayload(payload)
	if !ok {
		return false, nil
	}
	start, length, offers, intercept := buildProxyTabCompletions(input, backends)
	if !intercept {
		return false, nil
	}
	log.Printf("[proxy-commands] tab-complete intercept packet_id=0x%02x tx=%d input=%q start=%d length=%d offers=%d",
		packetID, txID, input, start, length, len(offers))
	resp := buildTabCompleteResponsePacket(protocol, txID, start, length, offers)
	return true, writeAll(client, resp)
}

func parseProxyCommand(protocol int, packetID int, payload []byte) (string, bool) {
	if !isServerboundCommandPacket(protocol, packetID) {
		return "", false
	}
	r := bytes.NewReader(payload)
	cmd, err := readStringField(r)
	if err != nil {
		return "", false
	}
	return cmd, true
}

func isServerboundTabCompletePacket(protocol int, packetID int) bool {
	// Be tolerant for 1.19.3+ packet shuffles; this keeps command assist alive
	// across closely-related protocol variants.
	if protocol >= 761 {
		switch packetID {
		case 0x08, 0x09, 0x0A, 0x0B, 0x0D, 0x0E:
			return true
		}
	}
	switch {
	case protocol >= 771:
		return packetID == 0x0E
	case protocol >= 768:
		return packetID == 0x0D
	case protocol >= 766:
		return packetID == 0x0B
	case protocol >= 764:
		return packetID == 0x0A
	case protocol >= 762:
		return packetID == 0x09
	case protocol >= 761:
		return packetID == 0x08
	default:
		return false
	}
}

func parseTabCompleteRequestPayload(payload []byte) (int, string, bool) {
	r := bytes.NewReader(payload)
	txID, err := readVarIntField(r)
	if err != nil {
		return 0, "", false
	}
	input, err := readStringField(r)
	if err != nil {
		return 0, "", false
	}
	return txID, input, true
}

func buildProxyTabCompletions(input string, backends map[string]string) (start int, length int, offers []string, intercept bool) {
	s := strings.TrimSpace(input)
	if s == "" {
		return 0, 0, []string{"server"}, true
	}
	base := 0
	if strings.HasPrefix(s, "/") {
		base = 1
		s = strings.TrimPrefix(s, "/")
	}
	if s == "" {
		return base, 0, []string{"server"}, true
	}
	// command root, e.g. "/ser" or "ser"
	if !strings.Contains(s, " ") {
		partial := strings.ToLower(s)
		if strings.HasPrefix("server", partial) {
			return base, len(partial), []string{"server"}, true
		}
		return base, len(partial), nil, true
	}
	cmd, argRaw, _ := strings.Cut(s, " ")
	if !strings.EqualFold(cmd, "server") {
		return 0, 0, nil, false
	}
	arg := strings.TrimSpace(argRaw)
	start = base + len(cmd) + 1
	length = len(arg)
	names := make([]string, 0, len(backends))
	for name := range backends {
		if arg == "" || strings.HasPrefix(strings.ToLower(name), strings.ToLower(arg)) {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	return start, length, names, true
}

func buildTabCompleteResponsePacket(protocol int, txID int, start int, length int, offers []string) []byte {
	payload := make([]byte, 0, 256)
	payload = append(payload, encodeVarIntField(txID)...)
	payload = append(payload, encodeVarIntField(start)...)
	payload = append(payload, encodeVarIntField(length)...)
	payload = append(payload, encodeVarIntField(len(offers))...)
	for _, offer := range offers {
		payload = append(payload, encodeStringField(offer)...)
		payload = append(payload, 0x00) // no tooltip
	}
	return buildClientboundPacketFrame(tabCompleteResponsePacketID(protocol), payload)
}

func tabCompleteResponsePacketID(protocol int) int {
	switch {
	case protocol >= 771:
		return 0x0F
	case protocol >= 764:
		return 0x10
	case protocol >= 762:
		return 0x0F
	case protocol >= 761:
		return 0x0D
	default:
		return 0x0D
	}
}

func buildClientboundPacketFrame(packetID int, payload []byte) []byte {
	body := make([]byte, 0, len(payload)+5)
	body = append(body, encodeVarIntField(packetID)...)
	body = append(body, payload...)
	frame := make([]byte, 0, len(body)+5)
	frame = append(frame, encodeVarIntField(len(body))...)
	frame = append(frame, body...)
	return frame
}

func writeTransferPacket(dst net.Conn, protocol int, host string, port int) error {
	packetID := transferPacketID(protocol)
	payload := make([]byte, 0, len(host)+8)
	payload = append(payload, encodeStringField(host)...)
	payload = append(payload, encodeVarIntField(port)...)
	return writePacketFrame(dst, packetID, payload)
}

func transferPacketSupported(protocol int) bool {
	return protocol >= 766
}

func transferPacketID(protocol int) int {
	switch {
	case protocol >= 773:
		return 0x7F
	case protocol >= 768:
		return 0x7A
	default:
		return 0x73
	}
}

func availableCommandsPacketID(protocol int) int {
	switch {
	case protocol >= 774:
		return 0x10
	case protocol >= 771:
		return 0x10
	case protocol >= 764:
		return 0x11
	case protocol >= 762:
		return 0x10
	case protocol >= 761:
		return 0x0E
	default:
		return 0x11
	}
}

func isLikelyAvailableCommandsPacket(protocol int, packetID int) bool {
	if packetID == availableCommandsPacketID(protocol) {
		return true
	}
	// Nearby IDs used by PLAY Available Commands across modern protocol ranges.
	switch packetID {
	case 0x0E, 0x0F, 0x10, 0x11, 0x12:
		return true
	default:
		return false
	}
}

func buildServerOnlyCommandTreePayload() []byte {
	// Minimal brigadier tree:
	// 0: root -> child 1
	// 1: literal "server" (executable)
	payload := make([]byte, 0, 64)
	payload = append(payload, encodeVarIntField(2)...) // node count

	// Node 0: root
	payload = append(payload, 0x00)                    // flags
	payload = append(payload, encodeVarIntField(1)...) // children count
	payload = append(payload, encodeVarIntField(1)...) // child index

	// Node 1: literal "server", executable
	payload = append(payload, 0x05)                    // 0x01 literal + 0x04 executable
	payload = append(payload, encodeVarIntField(0)...) // children count
	payload = append(payload, encodeStringField("server")...)

	// Root index
	payload = append(payload, encodeVarIntField(0)...)
	return payload
}

func appendServerLiteralToCommandTree(payload []byte) ([]byte, bool) {
	nodeCount, nodeCountLen, ok := decodeVarIntAt(payload, 0)
	if !ok || nodeCount <= 0 {
		return nil, false
	}
	pos := nodeCountLen
	if pos >= len(payload) {
		return nil, false
	}
	rootFlags := payload[pos]
	pos++
	if rootFlags&0x03 != 0x00 {
		return nil, false
	}
	childCount, n, ok := decodeVarIntAt(payload, pos)
	if !ok || childCount < 0 {
		return nil, false
	}
	pos += n
	rootChildren := make([]int, 0, childCount)
	for i := 0; i < childCount; i++ {
		childIdx, cn, ok := decodeVarIntAt(payload, pos)
		if !ok || childIdx < 0 {
			return nil, false
		}
		rootChildren = append(rootChildren, childIdx)
		pos += cn
	}
	var redirect int
	hasRedirect := (rootFlags & 0x08) != 0
	if hasRedirect {
		r, rn, ok := decodeVarIntAt(payload, pos)
		if !ok || r < 0 {
			return nil, false
		}
		redirect = r
		pos += rn
	}
	rootEnd := pos

	// Velocity/Paper command trees use root index 0. If the payload does not match,
	// do not rewrite it.
	if len(payload) == 0 || payload[len(payload)-1] != 0x00 {
		return nil, false
	}

	out := make([]byte, 0, len(payload)+24)
	out = append(out, encodeVarIntField(nodeCount+1)...)
	out = append(out, rootFlags)
	out = append(out, encodeVarIntField(childCount+1)...)
	for _, idx := range rootChildren {
		out = append(out, encodeVarIntField(idx)...)
	}
	out = append(out, encodeVarIntField(nodeCount)...)
	if hasRedirect {
		out = append(out, encodeVarIntField(redirect)...)
	}

	// Existing nodes after root, before trailing root index.
	out = append(out, payload[rootEnd:len(payload)-1]...)

	// New literal node: executable "server".
	out = append(out, 0x05)                    // literal + executable
	out = append(out, encodeVarIntField(0)...) // children count
	out = append(out, encodeStringField("server")...)

	// Root index.
	out = append(out, 0x00)
	return out, true
}

func decodeVarIntAt(b []byte, offset int) (value int, consumed int, ok bool) {
	if offset < 0 || offset >= len(b) {
		return 0, 0, false
	}
	var numRead int
	var result int
	for i := offset; i < len(b) && numRead < 5; i++ {
		current := b[i]
		result |= int(current&0x7F) << (7 * numRead)
		numRead++
		if (current & 0x80) == 0 {
			return result, numRead, true
		}
	}
	return 0, 0, false
}

func isServerboundCommandPacket(protocol int, packetID int) bool {
	// SessionPlayerCommandPacket / UnsignedPlayerCommandPacket for 1.21.6+.
	if protocol >= 771 {
		return packetID == 0x06 || packetID == 0x07
	}
	if protocol >= 768 {
		return packetID == 0x05 || packetID == 0x06
	}
	if protocol >= 766 {
		return packetID == 0x04 || packetID == 0x05
	}
	if protocol >= 761 {
		return packetID == 0x04
	}
	return false
}

func formatServerListMessage(currentBackend string, backends map[string]string) string {
	names := make([]string, 0, len(backends))
	for name := range backends {
		if name == currentBackend {
			names = append(names, name+"*")
		} else {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	return "[velocity-go] available servers: " + strings.Join(names, ", ")
}

func writeSystemChat(dst net.Conn, protocol int, msg string) error {
	packetID := systemChatPacketID(protocol)
	payload := buildSystemChatPayload(protocol, msg)
	return writePacketFrame(dst, packetID, payload)
}

func systemChatPacketID(protocol int) int {
	switch {
	case protocol >= 773:
		return 0x77
	case protocol >= 771:
		return 0x72
	case protocol >= 768:
		return 0x73
	case protocol >= 766:
		return 0x6C
	case protocol >= 765:
		return 0x69
	case protocol >= 764:
		return 0x67
	case protocol >= 762:
		return 0x64
	case protocol >= 761:
		return 0x60
	default:
		return 0x5F
	}
}

func buildSystemChatPayload(protocol int, msg string) []byte {
	out := make([]byte, 0, 256)
	if protocol >= 765 {
		out = append(out, encodeNBTTextComponent(msg)...)
	} else {
		out = append(out, encodeStringField(`{"text":"`+escapeJSON(msg)+`"}`)...)
	}
	// false = system chat (not overlay/actionbar)
	out = append(out, 0x00)
	return out
}

func encodeNBTTextComponent(msg string) []byte {
	// Compound tag root:
	// TAG_Compound (10)
	// TAG_String "text" = msg
	// TAG_End (0)
	textName := []byte("text")
	textValue := []byte(msg)
	out := make([]byte, 0, len(msg)+32)
	out = append(out, 10) // root compound
	out = append(out, 8)  // TAG_String entry
	out = append(out, byte(len(textName)>>8), byte(len(textName)))
	out = append(out, textName...)
	out = append(out, byte(len(textValue)>>8), byte(len(textValue)))
	out = append(out, textValue...)
	out = append(out, 0) // TAG_End
	return out
}

func escapeJSON(in string) string {
	replacer := strings.NewReplacer(`\`, `\\`, `"`, `\"`)
	return replacer.Replace(in)
}
