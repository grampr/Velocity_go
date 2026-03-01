package config

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime"
)

type Backend struct {
	Name    string `json:"name"`
	Address string `json:"address"`
}

type Listener struct {
	Bind    string `json:"bind"`
	Backend string `json:"backend"`
}

type BridgeConfig struct {
	Command string   `json:"command"`
	Args    []string `json:"args"`
}

type RuntimeConfig struct {
	ConnectionWorkers           int    `json:"connection_workers"`
	EventQueueSize              int    `json:"event_queue_size"`
	EventWorkers                int    `json:"event_workers"`
	BackendPreconnect           int    `json:"backend_preconnect"`
	BackendDialTimeoutMS        int    `json:"backend_dial_timeout_ms"`
	BrandOverride               string `json:"brand_override"`
	ForwardingMode              string `json:"forwarding_mode"`
	ForwardingProfileMS         int    `json:"forwarding_profile_timeout_ms"`
	ForwardingSecret            string `json:"forwarding_secret"`
	EnableProxyCommands         bool   `json:"enable_proxy_commands"`
	DebugClientboundPacketLog   bool   `json:"debug_clientbound_packet_log"`
	DebugClientboundPacketLimit int    `json:"debug_clientbound_packet_limit"`
}

type StatusConfig struct {
	VersionName   string `json:"version_name"`
	Protocol      int    `json:"protocol"`
	MOTD          string `json:"motd"`
	MaxPlayers    int    `json:"max_players"`
	OnlinePlayers int    `json:"online_players"`
}

type RouteRule struct {
	Backend        string `json:"backend"`
	HostEquals     string `json:"host_equals"`
	HostSuffix     string `json:"host_suffix"`
	UsernamePrefix string `json:"username_prefix"`
}

type Config struct {
	PluginDir string        `json:"plugin_dir"`
	Listeners []Listener    `json:"listeners"`
	Backends  []Backend     `json:"backends"`
	Bridge    BridgeConfig  `json:"bridge"`
	Runtime   RuntimeConfig `json:"runtime"`
	Status    StatusConfig  `json:"status"`
	Routes    []RouteRule   `json:"routes"`
}

func Load(path string) (Config, error) {
	var cfg Config
	raw, err := os.ReadFile(path)
	if err != nil {
		return cfg, fmt.Errorf("read %s: %w", path, err)
	}
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return cfg, fmt.Errorf("parse %s: %w", path, err)
	}
	if cfg.PluginDir == "" {
		cfg.PluginDir = "plugins"
	}
	if cfg.Runtime.ConnectionWorkers <= 0 {
		cfg.Runtime.ConnectionWorkers = max(4, runtime.NumCPU()*2)
	}
	if cfg.Runtime.EventQueueSize <= 0 {
		cfg.Runtime.EventQueueSize = 1024
	}
	if cfg.Runtime.EventWorkers <= 0 {
		// Keep event order stable by default.
		cfg.Runtime.EventWorkers = 1
	}
	if cfg.Runtime.BackendPreconnect < 0 {
		cfg.Runtime.BackendPreconnect = 0
	}
	if cfg.Runtime.BackendDialTimeoutMS <= 0 {
		cfg.Runtime.BackendDialTimeoutMS = 2000
	}
	if cfg.Runtime.ForwardingProfileMS <= 0 {
		cfg.Runtime.ForwardingProfileMS = 1500
	}
	if cfg.Runtime.DebugClientboundPacketLimit <= 0 {
		cfg.Runtime.DebugClientboundPacketLimit = 120
	}
	if cfg.Status.VersionName == "" {
		cfg.Status.VersionName = "velocity-go"
	}
	if cfg.Status.Protocol <= 0 {
		cfg.Status.Protocol = 769
	}
	if cfg.Status.MOTD == "" {
		cfg.Status.MOTD = "A Velocity-Go Proxy"
	}
	if cfg.Status.MaxPlayers < 0 {
		cfg.Status.MaxPlayers = 0
	}
	if cfg.Status.OnlinePlayers < 0 {
		cfg.Status.OnlinePlayers = 0
	}
	return cfg, nil
}

func (c Config) BackendMap() map[string]string {
	m := make(map[string]string, len(c.Backends))
	for _, b := range c.Backends {
		m[b.Name] = b.Address
	}
	return m
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
