# velocity-compat-sample-plugin

Sample plugin using `com.velocitypowered.api.*` compatibility stubs and `@Subscribe` handlers.

Behavior:

- logs pre-login user
- reroutes host suffix `.compat.local` to backend `compat`

## Build

```bash
cd /Users/mesuke/programs/go/velocity-go/plugin-host
./build.sh
cd /Users/mesuke/programs/go/velocity-go/plugin-host/examples/velocity-api-adapter
./build.sh
cd /Users/mesuke/programs/go/velocity-go/plugin-host/examples/velocity-compat-sample-plugin
./build.sh
```

## Install

```bash
cp /Users/mesuke/programs/go/velocity-go/plugin-host/examples/velocity-compat-sample-plugin/dist/velocity-compat-sample-plugin.jar /Users/mesuke/programs/go/velocity-go/plugins/
```
