# plugin-host (JVM sidecar)

Minimal JVM sidecar for `velocity-go` route decision override.

This host now maps incoming proxy events into typed Java events:

- `PreLoginEvent`
- `ServerPreConnectEvent`

and dispatches them to listeners.

It also loads external listeners via `ServiceLoader` from plugin jars in:

- `/Users/mesuke/programs/go/velocity-go/plugin-host/plugins`
- or path specified by env `PLUGIN_HOST_PLUGIN_DIR`

## Build

```bash
cd /Users/mesuke/programs/go/velocity-go/plugin-host
./build.sh
```

Outputs:

- `/Users/mesuke/programs/go/velocity-go/plugin-host/dist/plugin-host.jar`

## Run

```bash
cd /Users/mesuke/programs/go/velocity-go
PLUGIN_HOST_ROUTES='username_prefix:admin=staff,host_suffix:.dev.local=dev,host_equals:event.example.com=event' \
  go run ./cmd/govelocity ./examples/velocity-go.json
```

Your `examples/velocity-go.json` bridge command can point to:

- `java -jar /Users/mesuke/programs/go/velocity-go/plugin-host/dist/plugin-host.jar`

## Route rules

Environment variable `PLUGIN_HOST_ROUTES` format:

- `username_prefix:<prefix>=<backend>`
- `host_suffix:<suffix>=<backend>`
- `host_equals:<host>=<backend>`

Rules are checked from left to right.

## Listener model

Listeners are loaded in-process and via `ServiceLoader`.

Built-in:

- `LoggingListener`
- `RuleBasedRouteListener`

Source files are in:

- `/Users/mesuke/programs/go/velocity-go/plugin-host/src/main/java/dev/mesuke/govelocityhost`

External listener example:

```bash
cd /Users/mesuke/programs/go/velocity-go/plugin-host
./build.sh
cd /Users/mesuke/programs/go/velocity-go/plugin-host/examples/admin-route-listener
./build.sh
cp ./dist/admin-route-listener.jar /Users/mesuke/programs/go/velocity-go/plugin-host/plugins/
```

Velocity compatibility adapter example:

```bash
cd /Users/mesuke/programs/go/velocity-go/plugin-host
./build.sh
cd /Users/mesuke/programs/go/velocity-go/plugin-host/examples/velocity-api-adapter
./build.sh
cp ./dist/velocity-api-adapter.jar /Users/mesuke/programs/go/velocity-go/plugin-host/plugins/
```

The adapter exposes a `ProxyServer`-style facade API:

- `dev.mesuke.velocityadapter.api.ProxyServerFacade`
- `dev.mesuke.velocityadapter.api.LoginContext`
- `dev.mesuke.velocityadapter.api.ServerPreConnectContext`
- `dev.mesuke.velocityadapter.api.VelocityPluginLike`

Environment variables:

- `PLUGIN_HOST_PLUGIN_DIR`: plugin-host external listener jar directory (default `plugin-host/plugins`)
- `PLUGIN_HOST_LIB_DIR`: extra dependency jars for external listeners (default `plugin-host/libs`)
- `VELOCITY_PLUGIN_DIR`: Velocity plugin jar directory consumed by `velocity-api-adapter` (default `plugins`)
- `VELOCITY_PLUGIN_LIB_DIR`: extra dependency jars for Velocity plugins loaded by `velocity-api-adapter` (default `plugins-libs`)

## Diagnostics API

You can query runtime loader state via stdin message:

```json
{"type":"diagnostics_request","data":{}}
```

Response:

```json
{"type":"diagnostics_response","data":{"plugin_dir":"...","lib_dir":"...","loaded_listeners":[...],"failed_jars":[...],"listener_count":N}}
```

Sample Velocity-like plugin using facade API:

```bash
cd /Users/mesuke/programs/go/velocity-go/plugin-host/examples/velocity-like-sample-plugin
./build.sh
cp ./dist/sample-velocity-like-plugin.jar /Users/mesuke/programs/go/velocity-go/plugins/
```

Sample plugin using `com.velocitypowered.api.*` compatibility stubs and `@Subscribe`:

```bash
cd /Users/mesuke/programs/go/velocity-go/plugin-host/examples/velocity-compat-sample-plugin
./build.sh
cp ./dist/velocity-compat-sample-plugin.jar /Users/mesuke/programs/go/velocity-go/plugins/
```
