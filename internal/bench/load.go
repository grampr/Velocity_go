package bench

import (
	"bytes"
	"fmt"
	"io"
	"net"
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

type LoadConfig struct {
	TargetAddr      string
	Clients         int
	RequestsPerConn int
	PayloadBytes    int
	RequestTimeout  time.Duration
	PreludeWrite    []byte
	PreludeRead     int
}

type LoadResult struct {
	TotalRequests int
	Successes     int
	Failures      int
	Duration      time.Duration
	RPS           float64
	AvgLatency    time.Duration
	P50Latency    time.Duration
	P95Latency    time.Duration
	P99Latency    time.Duration
	MaxLatency    time.Duration
}

func Run(cfg LoadConfig) (LoadResult, error) {
	if cfg.TargetAddr == "" {
		return LoadResult{}, fmt.Errorf("target address required")
	}
	if cfg.Clients <= 0 || cfg.RequestsPerConn <= 0 || cfg.PayloadBytes <= 0 {
		return LoadResult{}, fmt.Errorf("clients, requests-per-conn and payload-bytes must be > 0")
	}
	if cfg.RequestTimeout <= 0 {
		cfg.RequestTimeout = 5 * time.Second
	}

	total := cfg.Clients * cfg.RequestsPerConn
	latencies := make([]time.Duration, 0, total)
	latCh := make(chan time.Duration, min(total, 4096))
	var failCount atomic.Int64

	collectorDone := make(chan struct{})
	go func() {
		for d := range latCh {
			latencies = append(latencies, d)
		}
		close(collectorDone)
	}()

	payload := bytes.Repeat([]byte{'x'}, cfg.PayloadBytes)
	var wg sync.WaitGroup
	start := time.Now()

	for range cfg.Clients {
		wg.Add(1)
		go func() {
			defer wg.Done()
			conn, err := net.DialTimeout("tcp", cfg.TargetAddr, cfg.RequestTimeout)
			if err != nil {
				failCount.Add(int64(cfg.RequestsPerConn))
				return
			}
			defer conn.Close()

			buf := make([]byte, cfg.PayloadBytes)
			if len(cfg.PreludeWrite) > 0 {
				if err := writeFull(conn, cfg.PreludeWrite); err != nil {
					failCount.Add(int64(cfg.RequestsPerConn))
					return
				}
			}
			if cfg.PreludeRead > 0 {
				drain := make([]byte, cfg.PreludeRead)
				if _, err := io.ReadFull(conn, drain); err != nil {
					failCount.Add(int64(cfg.RequestsPerConn))
					return
				}
			}
			for range cfg.RequestsPerConn {
				_ = conn.SetDeadline(time.Now().Add(cfg.RequestTimeout))
				reqStart := time.Now()
				if err := writeFull(conn, payload); err != nil {
					failCount.Add(1)
					continue
				}
				if _, err := io.ReadFull(conn, buf); err != nil {
					failCount.Add(1)
					continue
				}
				latCh <- time.Since(reqStart)
			}
		}()
	}

	wg.Wait()
	close(latCh)
	<-collectorDone

	dur := time.Since(start)
	successes := len(latencies)
	failures := int(failCount.Load())

	result := LoadResult{
		TotalRequests: total,
		Successes:     successes,
		Failures:      failures,
		Duration:      dur,
		RPS:           float64(successes) / dur.Seconds(),
	}
	if successes == 0 {
		return result, nil
	}

	sort.Slice(latencies, func(i, j int) bool {
		return latencies[i] < latencies[j]
	})
	var sum time.Duration
	for _, l := range latencies {
		sum += l
	}
	result.AvgLatency = sum / time.Duration(successes)
	result.P50Latency = quantile(latencies, 0.50)
	result.P95Latency = quantile(latencies, 0.95)
	result.P99Latency = quantile(latencies, 0.99)
	result.MaxLatency = latencies[len(latencies)-1]
	return result, nil
}

func quantile(sorted []time.Duration, q float64) time.Duration {
	if len(sorted) == 0 {
		return 0
	}
	if q <= 0 {
		return sorted[0]
	}
	if q >= 1 {
		return sorted[len(sorted)-1]
	}
	idx := int(float64(len(sorted)-1) * q)
	return sorted[idx]
}

func writeFull(w io.Writer, b []byte) error {
	written := 0
	for written < len(b) {
		n, err := w.Write(b[written:])
		if err != nil {
			return err
		}
		written += n
	}
	return nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
