package core

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"time"
)

type legacyForwardingProvider struct {
	client *http.Client
}

func newLegacyForwardingProvider(timeout time.Duration) *legacyForwardingProvider {
	return &legacyForwardingProvider{
		client: &http.Client{Timeout: timeout},
	}
}

func (p *legacyForwardingProvider) forwardedHost(ctx context.Context, serverAddress string, remoteAddr string, username string) string {
	ip := parseRemoteIP(remoteAddr)
	uuid, props := p.lookupProfile(ctx, username)
	return serverAddress + "\x00" + ip + "\x00" + uuid + "\x00" + props
}

func parseRemoteIP(addr string) string {
	host := addr
	if h, _, ok := strings.Cut(addr, ":"); ok && h != "" {
		host = h
	}
	if ap, err := netip.ParseAddrPort(addr); err == nil {
		return ap.Addr().String()
	}
	if a, err := netip.ParseAddr(host); err == nil {
		return a.String()
	}
	return "127.0.0.1"
}

func (p *legacyForwardingProvider) lookupProfile(ctx context.Context, username string) (string, string) {
	fallbackUUID := offlineUUID(username)
	fallbackProps := "[]"
	if username == "" {
		return fallbackUUID, fallbackProps
	}

	profileID, err := p.lookupUUID(ctx, username)
	if err != nil || profileID == "" {
		return fallbackUUID, fallbackProps
	}
	props, err := p.lookupProperties(ctx, profileID)
	if err != nil || props == "" {
		return normalizeUUID(profileID), fallbackProps
	}
	return normalizeUUID(profileID), props
}

func (p *legacyForwardingProvider) lookupUUID(ctx context.Context, username string) (string, error) {
	endpoint := "https://api.mojang.com/users/profiles/minecraft/" + url.PathEscape(username)
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	resp, err := p.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("uuid lookup status=%d", resp.StatusCode)
	}
	var payload struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return "", err
	}
	return payload.ID, nil
}

func (p *legacyForwardingProvider) lookupProperties(ctx context.Context, uuid string) (string, error) {
	normalized := strings.ReplaceAll(uuid, "-", "")
	endpoint := "https://sessionserver.mojang.com/session/minecraft/profile/" + normalized + "?unsigned=false"
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	resp, err := p.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("properties lookup status=%d", resp.StatusCode)
	}
	var payload struct {
		Properties []struct {
			Name      string `json:"name"`
			Value     string `json:"value"`
			Signature string `json:"signature,omitempty"`
		} `json:"properties"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil && err != io.EOF {
		return "", err
	}
	if len(payload.Properties) == 0 {
		return "[]", nil
	}
	raw, err := json.Marshal(payload.Properties)
	if err != nil {
		return "[]", nil
	}
	return string(raw), nil
}

func offlineUUID(username string) string {
	sum := md5.Sum([]byte("OfflinePlayer:" + username))
	b := sum[:]
	b[6] = (b[6] & 0x0f) | 0x30
	b[8] = (b[8] & 0x3f) | 0x80
	hexed := hex.EncodeToString(b)
	return normalizeUUID(hexed)
}

func normalizeUUID(uuid string) string {
	hexed := strings.ReplaceAll(strings.ToLower(uuid), "-", "")
	if len(hexed) != 32 {
		return "00000000-0000-0000-0000-000000000000"
	}
	return hexed[0:8] + "-" + hexed[8:12] + "-" + hexed[12:16] + "-" + hexed[16:20] + "-" + hexed[20:32]
}
