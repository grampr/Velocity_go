# velocity-like-sample-plugin

Sample plugin jar using `VelocityPluginLike` facade API.

Behavior:

- logs pre-login events
- reroutes host suffix `.dev.local` to backend `dev`

## Build

```bash
cd /Users/mesuke/programs/go/velocity-go/plugin-host
./build.sh
cd /Users/mesuke/programs/go/velocity-go/plugin-host/examples/velocity-api-adapter
./build.sh
cd /Users/mesuke/programs/go/velocity-go/plugin-host/examples/velocity-like-sample-plugin
./build.sh
```

## Install

Copy into Velocity plugin directory (default `plugins`):

```bash
cp /Users/mesuke/programs/go/velocity-go/plugin-host/examples/velocity-like-sample-plugin/dist/sample-velocity-like-plugin.jar /Users/mesuke/programs/go/velocity-go/plugins/
```

The adapter (`velocity-api-adapter.jar`) should be in:

```bash
/Users/mesuke/programs/go/velocity-go/plugin-host/plugins/
```
