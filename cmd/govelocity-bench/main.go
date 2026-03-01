package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"time"

	"github.com/mesuke/velocity-go/internal/bench"
	"github.com/mesuke/velocity-go/internal/config"
	"github.com/mesuke/velocity-go/internal/core"
	"github.com/mesuke/velocity-go/internal/mcproto"
)

func main() {
	var (
		backendBind       = flag.String("backend-bind", "127.0.0.1:0", "echo backend bind address")
		proxyBind         = flag.String("proxy-bind", "127.0.0.1:25577", "proxy bind address")
		clients           = flag.Int("clients", 200, "concurrent client connections")
		requestsPerConn   = flag.Int("requests-per-conn", 100, "requests per connection")
		payloadBytes      = flag.Int("payload-bytes", 64, "bytes per request")
		connWorkers       = flag.Int("connection-workers", 16, "proxy connection worker count")
		eventQueueSize    = flag.Int("event-queue-size", 2048, "proxy event queue size")
		eventWorkers      = flag.Int("event-workers", 1, "proxy event worker count")
		backendPreconnect = flag.Int("backend-preconnect", 0, "pre-opened backend connections per backend")
		backendDialMS     = flag.Int("backend-dial-timeout-ms", 2000, "backend dial timeout in ms")
		requestTimeoutMS  = flag.Int("request-timeout-ms", 5000, "request timeout in ms")
		compareDirect     = flag.Bool("compare-direct", true, "run direct-to-backend benchmark too")
		startupTimeoutSec = flag.Int("startup-timeout-sec", 5, "startup wait timeout in seconds")
	)
	flag.Parse()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	backendAddr, err := bench.StartEchoServer(ctx, *backendBind)
	if err != nil {
		log.Fatalf("start echo backend: %v", err)
	}

	proxyCfg := config.Config{
		PluginDir: "plugins",
		Listeners: []config.Listener{{
			Bind:    *proxyBind,
			Backend: "echo",
		}},
		Backends: []config.Backend{{
			Name:    "echo",
			Address: backendAddr,
		}},
		Runtime: config.RuntimeConfig{
			ConnectionWorkers:    *connWorkers,
			EventQueueSize:       *eventQueueSize,
			EventWorkers:         *eventWorkers,
			BackendPreconnect:    *backendPreconnect,
			BackendDialTimeoutMS: *backendDialMS,
		},
	}

	proxy := core.NewProxy(proxyCfg, nil, core.NoopBridge{})
	proxyErrCh := make(chan error, 1)
	go func() {
		proxyErrCh <- proxy.Start(ctx)
	}()

	if err := waitForTCP(*proxyBind, time.Duration(*startupTimeoutSec)*time.Second); err != nil {
		log.Fatalf("proxy startup: %v", err)
	}

	loadCfg := bench.LoadConfig{
		TargetAddr:      *proxyBind,
		Clients:         *clients,
		RequestsPerConn: *requestsPerConn,
		PayloadBytes:    *payloadBytes,
		RequestTimeout:  time.Duration(*requestTimeoutMS) * time.Millisecond,
	}
	handshake := mcproto.BuildHandshakePacket(769, "localhost", 25577, mcproto.NextStateLogin)
	loginStart := mcproto.BuildLoginStartPacket("bench-user")
	loadCfg.PreludeWrite = append(handshake, loginStart...)
	loadCfg.PreludeRead = len(handshake) + len(loginStart)

	proxyResult, err := bench.Run(loadCfg)
	if err != nil {
		log.Fatalf("benchmark proxy: %v", err)
	}

	fmt.Printf("== velocity-go benchmark ==\n")
	fmt.Printf("backend: %s\n", backendAddr)
	fmt.Printf("proxy: %s\n", *proxyBind)
	fmt.Printf("clients: %d, requests/conn: %d, payload bytes: %d\n\n", *clients, *requestsPerConn, *payloadBytes)

	printResult("proxy", proxyResult)

	if *compareDirect {
		directCfg := loadCfg
		directCfg.TargetAddr = backendAddr
		directResult, err := bench.Run(directCfg)
		if err != nil {
			log.Fatalf("benchmark direct backend: %v", err)
		}
		printResult("direct", directResult)
		if directResult.RPS > 0 {
			overhead := ((directResult.RPS - proxyResult.RPS) / directResult.RPS) * 100
			fmt.Printf("overhead: %.2f%% throughput loss vs direct\n", overhead)
		}
	}

	cancel()
	select {
	case err := <-proxyErrCh:
		if err != nil && err != context.Canceled {
			log.Fatalf("proxy shutdown error: %v", err)
		}
	case <-time.After(2 * time.Second):
	}
}

func waitForTCP(addr string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		conn, err := net.DialTimeout("tcp", addr, 150*time.Millisecond)
		if err == nil {
			_ = conn.Close()
			return nil
		}
		time.Sleep(50 * time.Millisecond)
	}
	return fmt.Errorf("timed out waiting for %s", addr)
}

func printResult(name string, r bench.LoadResult) {
	fmt.Printf("[%s]\n", name)
	fmt.Printf("total: %d, success: %d, failures: %d\n", r.TotalRequests, r.Successes, r.Failures)
	fmt.Printf("duration: %s, rps: %.2f\n", r.Duration.Round(time.Millisecond), r.RPS)
	fmt.Printf("latency avg/p50/p95/p99/max: %s / %s / %s / %s / %s\n\n",
		r.AvgLatency.Round(time.Microsecond),
		r.P50Latency.Round(time.Microsecond),
		r.P95Latency.Round(time.Microsecond),
		r.P99Latency.Round(time.Microsecond),
		r.MaxLatency.Round(time.Microsecond),
	)
}
