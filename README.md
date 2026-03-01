# velocity-go (PoC)

`velocity-go` is a Go-first proxy core designed for server refactoring with lower runtime overhead, while preserving compatibility with existing Velocity plugins through a JVM sidecar.

## What this gives you

- Go proxy core for connection lifecycle and forwarding.
- Existing Velocity plugin discovery from `velocity-plugin.json` inside `.jar` files.
- Plugin compatibility bridge via a JSON-over-stdio protocol to a JVM plugin host.
- Connection worker pool for controlled, concurrent connection handling.
- Async event queue to decouple networking latency from plugin event delivery.
- Linux relay path prefers `TCPConn.ReadFrom` for kernel-assisted copy.
- Backend preconnect pool to reduce dial latency under bursty load.
- Minecraft `Handshake` parsing and `Status` response handling in Go.
- Minecraft `Login Start` parsing in Go, then forwarding to backend.
- `ServerPreConnectEvent`-equivalent routing hook (host/username based backend selection).

## Architecture

1. `govelocity` starts in Go and loads runtime configuration.
2. Plugin `.jar` files are scanned from `plugin_dir`.
3. A sidecar process (for example, `java -jar plugin-host.jar`) receives:
   - initial handshake containing plugin metadata
   - lifecycle events (`ProxyInitializeEvent`, `ConnectionHandshakeEvent`, `DisconnectEvent`, `ProxyShutdownEvent`)
   - route decision requests (`route_decision_request`) and can respond with `route_decision`
   - external host listeners via Java `ServiceLoader` from `plugin-host/plugins/*.jar`
4. Sidecar maps these events to Velocity API callbacks.

Examples of external host listeners:

- `/Users/mesuke/programs/go/velocity-go/plugin-host/examples/admin-route-listener`
- `/Users/mesuke/programs/go/velocity-go/plugin-host/examples/velocity-api-adapter`
- `/Users/mesuke/programs/go/velocity-go/plugin-host/examples/velocity-like-sample-plugin`
- `/Users/mesuke/programs/go/velocity-go/plugin-host/examples/velocity-compat-sample-plugin`

## Why this model

Native execution of Java Velocity plugins inside Go is not feasible directly. A sidecar allows you to keep plugin compatibility while moving the networking and orchestration layers into Go.

## Run

```bash
cd /Users/mesuke/programs/go/velocity-go
./plugin-host/build.sh
go run ./cmd/govelocity ./examples/velocity-go.json
```

On startup, `govelocity` now queries bridge diagnostics once and logs loaded/failed listener counts.

Bridge diagnostics only mode:

```bash
cd /Users/mesuke/programs/go/velocity-go
go run ./cmd/govelocity --config ./examples/velocity-go.json --bridge-diagnostics-only
```

JSON output mode:

```bash
cd /Users/mesuke/programs/go/velocity-go
go run ./cmd/govelocity --config ./examples/velocity-go.json --bridge-diagnostics-only --bridge-diagnostics-json
```

## Load experiment

Use the built-in benchmark tool to measure proxy throughput/latency and compare with direct backend:

```bash
cd /Users/mesuke/programs/go/velocity-go
go run ./cmd/govelocity-bench \
  -clients 300 \
  -requests-per-conn 120 \
  -payload-bytes 128 \
  -connection-workers 32 \
  -event-queue-size 4096 \
  -event-workers 1 \
  -backend-preconnect 64 \
  -compare-direct=true
```

## Runtime tuning

Set these in config `runtime`:

- `connection_workers`: Number of goroutine workers handling accepted connections.
- `event_queue_size`: Buffered queue size for plugin events.
- `event_workers`: Number of goroutines publishing events to the bridge (set `1` to preserve event order).
- `backend_preconnect`: Number of pre-opened backend TCP connections per backend.
- `backend_dial_timeout_ms`: Timeout used for backend dial/preconnect attempts.
- `status.version_name`, `status.protocol`, `status.motd`, `status.max_players`, `status.online_players`: values used for Minecraft status ping response.
- `routes[]`: backend routing rules evaluated on login (`host_equals`, `host_suffix`, `username_prefix`).

Note: for Minecraft-style session protocols, each player still consumes a dedicated backend connection. `backend_preconnect` reduces connection establishment latency; it is not session reuse.

## Next steps for production

- Replace raw TCP forwarding with full Minecraft protocol-aware routing and packet handling.
- Implement a JVM plugin host that uses Velocity API and adapts sidecar events to real plugin events.
- Add command registration and permission integration over the bridge.
- Add metrics/tracing and hot reload for bridge/plugin process.

## Current `/server` behavior

- `/server` lists configured backend names.
- `/server <name>` uses transfer-assisted switching on modern protocols (1.20.5+):
  - proxy sends Minecraft `Transfer` packet back to the same proxy address/port,
  - target backend is remembered once per username,
  - client auto-reconnects immediately and is routed to that backend.
- Older protocols fall back to reconnect-required behavior.

This is an interim step until seamless in-session backend switching is implemented.
