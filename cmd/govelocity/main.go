package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/mesuke/velocity-go/internal/bridge"
	"github.com/mesuke/velocity-go/internal/config"
	"github.com/mesuke/velocity-go/internal/core"
	"github.com/mesuke/velocity-go/internal/plugin"
)

func main() {
	cfgPath := flag.String("config", "velocity-go.json", "path to velocity-go config")
	bridgeDiagnosticsOnly := flag.Bool("bridge-diagnostics-only", false, "query bridge diagnostics and exit")
	bridgeDiagnosticsJSON := flag.Bool("bridge-diagnostics-json", false, "print bridge diagnostics as JSON")
	flag.Parse()
	if flag.NArg() > 0 {
		// Backward-compatible positional config path.
		*cfgPath = flag.Arg(0)
	}

	cfg, err := config.Load(*cfgPath)
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	pluginManifests, err := plugin.Discover(cfg.PluginDir)
	if err != nil {
		log.Fatalf("discover plugins: %v", err)
	}

	var plBridge core.PluginBridge = core.NoopBridge{}
	var runtimeBridge *bridge.StdioJSONBridge
	if cfg.Bridge.Command != "" {
		runtimeBridge, err = bridge.NewStdioJSONBridge(cfg.Bridge.Command, cfg.Bridge.Args, pluginManifests)
		if err != nil {
			log.Fatalf("start plugin bridge: %v", err)
		}
		maybeLogBridgeDiagnostics(runtimeBridge, *bridgeDiagnosticsJSON)
		plBridge = runtimeBridge
	} else if *bridgeDiagnosticsOnly {
		log.Fatalf("bridge diagnostics requested, but bridge.command is empty")
	}

	if *bridgeDiagnosticsOnly {
		if runtimeBridge != nil {
			_ = runtimeBridge.Close()
		}
		log.Printf("bridge diagnostics mode complete")
		return
	}

	proxy := core.NewProxy(cfg, pluginManifests, plBridge)

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	if err := proxy.Start(ctx); err != nil && !errors.Is(err, context.Canceled) {
		log.Fatalf("proxy start: %v", err)
	}

	fmt.Println("velocity-go stopped")
}

func maybeLogBridgeDiagnostics(bridgeInst core.PluginBridge, asJSON bool) {
	diagnoser, ok := bridgeInst.(core.DiagnosticsQuerier)
	if !ok {
		return
	}
	diagCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	diag, diagErr := diagnoser.QueryDiagnostics(diagCtx)
	cancel()
	if diagErr != nil {
		log.Printf("bridge diagnostics unavailable: %v", diagErr)
		return
	}
	if asJSON {
		enc := json.NewEncoder(os.Stdout)
		if err := enc.Encode(diag); err != nil {
			log.Printf("bridge diagnostics json encode failed: %v", err)
		}
		return
	}
	log.Printf("bridge diagnostics: listeners=%d loaded=%d failed=%d dir=%s",
		diag.ListenerCount, len(diag.LoadedListeners), len(diag.FailedJars), diag.PluginDir)
	if diag.LibDir != "" {
		log.Printf("bridge diagnostics libs dir=%s", diag.LibDir)
	}
}
