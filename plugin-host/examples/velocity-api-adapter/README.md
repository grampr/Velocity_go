# velocity-api-adapter (example)

External `HostListener` plugin loaded by `plugin-host` via `ServiceLoader`.

This adapter discovers Velocity plugin jars (from `VELOCITY_PLUGIN_DIR`, default `plugins`) and invokes optional methods on their main class:

- `void onPreLogin(dev.mesuke.govelocityhost.PreLoginEvent)`
- `void onServerPreConnect(dev.mesuke.govelocityhost.ServerPreConnectEvent)`
- `String decideBackend(dev.mesuke.govelocityhost.RouteDecisionRequest)`

It also supports a facade-style API for plugin main classes:

- implement `dev.mesuke.velocityadapter.api.VelocityPluginLike`
- optionally use constructor injection: `PluginMain(ProxyServerFacade proxy)`
- handle:
  - `onProxyInitialize(ProxyServerFacade proxy)`
  - `onPreLogin(LoginContext context)`
  - `onServerPreConnect(ServerPreConnectContext context)` with mutable target backend

And it includes minimal `com.velocitypowered.api.*` compatibility stubs:

- `com.velocitypowered.api.proxy.ProxyServer`
- `com.velocitypowered.api.event.EventManager`
- `com.velocitypowered.api.event.Subscribe`
- `com.velocitypowered.api.event.connection.PreLoginEvent`
- `com.velocitypowered.api.event.player.ServerPreConnectEvent`
- `com.velocitypowered.api.event.proxy.ProxyInitializeEvent`
- `com.velocitypowered.api.event.proxy.ProxyShutdownEvent`
- `com.velocitypowered.api.plugin.Plugin`
- `com.velocitypowered.api.plugin.annotation.DataDirectory`

So plugins with `@Subscribe` handlers can be discovered and invoked.

`@Subscribe` supports:

- `order = PostOrder.FIRST|EARLY|NORMAL|LATE|LAST`
- handler return type `void` or `CompletableFuture<?>` / `CompletionStage<?>` (adapter waits before continuing)

Plugin metadata is resolved from `velocity-plugin.json` and `@Plugin` annotation (if present), then logged on load.

Duplicate plugin `id` policy can be controlled with:

- `VELOCITY_ADAPTER_DUPLICATE_ID=first` (default, keep first)
- `VELOCITY_ADAPTER_DUPLICATE_ID=last` (replace with later one)
- `VELOCITY_ADAPTER_DUPLICATE_ID=reject` (ignore duplicates)
- `VELOCITY_ADAPTER_DUPLICATE_FAIL_FAST=true` (with `reject`, abort adapter initialization on duplicate)

When `DUPLICATE_FAIL_FAST=true` and a duplicate is found, `velocity-api-adapter` is not loaded, but `plugin-host` continues running.

External dependency jars can be supplied via:

- `VELOCITY_PLUGIN_LIB_DIR` (default `plugins-libs`)

## Build

```bash
cd /Users/mesuke/programs/go/velocity-go/plugin-host
./build.sh
cd /Users/mesuke/programs/go/velocity-go/plugin-host/examples/velocity-api-adapter
./build.sh
cp ./dist/velocity-api-adapter.jar /Users/mesuke/programs/go/velocity-go/plugin-host/plugins/
```

## Note

This is a compatibility scaffold, not full Velocity API emulation.
