package api_test

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"sync"
	"testing"
	"time"

	api "github.com/kapetan-io/querator-fast"
	pb "github.com/kapetan-io/querator-fast/proto/v1"
	"github.com/stretchr/testify/require"
)

type ConcurrentBenchmark struct {
	daemon      *api.Daemon
	clients     []api.ClientInterface
	concurrency int
}

func NewConcurrentBenchmark(concurrency int) (*ConcurrentBenchmark, error) {
	ctx := context.Background()
	d, err := api.SpawnDaemon(ctx, api.DaemonConfig{})
	if err != nil {
		return nil, err
	}

	addr := d.Listener.Addr().String()
	clients := make([]api.ClientInterface, concurrency)
	for i := 0; i < concurrency; i++ {
		clients[i], err = api.NewClient(api.WithNoTLS(addr))
		if err != nil {
			return nil, err
		}
	}

	return &ConcurrentBenchmark{
		daemon:      d,
		clients:     clients,
		concurrency: concurrency,
	}, nil
}

func (cb *ConcurrentBenchmark) RunConcurrentProduce(payloadSize PayloadSize, batchSize, iterations int) BenchmarkMetrics {
	ctx := context.Background()

	collectors := make([]*MetricsCollector, cb.concurrency)
	for i := 0; i < cb.concurrency; i++ {
		collectors[i] = NewMetricsCollector()
	}

	var wg sync.WaitGroup
	wg.Add(cb.concurrency)

	for i := 0; i < cb.concurrency; i++ {
		go func(clientIdx int) {
			defer wg.Done()
			client := cb.clients[clientIdx]
			collector := collectors[clientIdx]
			items := GenerateProduceItems(batchSize, payloadSize, benchmarkSeed+clientIdx)

			for j := 0; j < iterations; j++ {
				start := time.Now()
				var resp pb.QueueProduceResponse
				err := client.QueueProduce(ctx, &pb.QueueProduceRequest{
					QueueName:      "benchmark",
					RequestTimeout: "30s",
					Items:          items,
				}, &resp)
				if err == nil {
					collector.RecordLatency(time.Since(start))
				}
			}
		}(i)
	}

	wg.Wait()

	allLatencies := []int64{}
	for _, c := range collectors {
		allLatencies = append(allLatencies, c.latencies...)
	}

	combined := &MetricsCollector{
		latencies: allLatencies,
		startTime: collectors[0].startTime,
	}

	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)

	return combined.Finalize(OpProduce, int(payloadSize), batchSize, cb.concurrency, 0, cb.concurrency*iterations, cb.concurrency*iterations*batchSize, memStats)
}

func (cb *ConcurrentBenchmark) RunConcurrentLease(batchSize, iterations int) BenchmarkMetrics {
	ctx := context.Background()

	collectors := make([]*MetricsCollector, cb.concurrency)
	for i := 0; i < cb.concurrency; i++ {
		collectors[i] = NewMetricsCollector()
	}

	var wg sync.WaitGroup
	wg.Add(cb.concurrency)

	for i := 0; i < cb.concurrency; i++ {
		go func(clientIdx int) {
			defer wg.Done()
			client := cb.clients[clientIdx]
			collector := collectors[clientIdx]

			for j := 0; j < iterations; j++ {
				start := time.Now()
				var resp pb.QueueLeaseResponse
				err := client.QueueLease(ctx, &pb.QueueLeaseRequest{
					QueueName:      "benchmark",
					ClientId:       fmt.Sprintf("bench-client-%d", clientIdx),
					RequestTimeout: "30s",
					BatchSize:      int32(batchSize),
				}, &resp)
				if err == nil {
					collector.RecordLatency(time.Since(start))
				}
			}
		}(i)
	}

	wg.Wait()

	allLatencies := []int64{}
	for _, c := range collectors {
		allLatencies = append(allLatencies, c.latencies...)
	}

	combined := &MetricsCollector{
		latencies: allLatencies,
		startTime: collectors[0].startTime,
	}

	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)

	return combined.Finalize(OpLease, 1024, batchSize, cb.concurrency, 0, cb.concurrency*iterations, cb.concurrency*iterations*batchSize, memStats)
}

func (cb *ConcurrentBenchmark) RunConcurrentComplete(batchSize, iterations int) BenchmarkMetrics {
	ctx := context.Background()

	collectors := make([]*MetricsCollector, cb.concurrency)
	for i := 0; i < cb.concurrency; i++ {
		collectors[i] = NewMetricsCollector()
	}

	var wg sync.WaitGroup
	wg.Add(cb.concurrency)

	for i := 0; i < cb.concurrency; i++ {
		go func(clientIdx int) {
			defer wg.Done()
			client := cb.clients[clientIdx]
			collector := collectors[clientIdx]

			for j := 0; j < iterations; j++ {
				items := GenerateProduceItems(batchSize, Payload1KB, benchmarkSeed+clientIdx*1000+j)

				var produceResp pb.QueueProduceResponse
				err := client.QueueProduce(ctx, &pb.QueueProduceRequest{
					QueueName:      "benchmark",
					RequestTimeout: "30s",
					Items:          items,
				}, &produceResp)
				if err != nil {
					continue
				}

				var leaseResp pb.QueueLeaseResponse
				err = client.QueueLease(ctx, &pb.QueueLeaseRequest{
					QueueName:      "benchmark",
					ClientId:       fmt.Sprintf("bench-client-%d", clientIdx),
					RequestTimeout: "30s",
					BatchSize:      int32(batchSize),
				}, &leaseResp)
				if err != nil {
					continue
				}

				ids := make([]string, len(leaseResp.Items))
				for k, item := range leaseResp.Items {
					ids[k] = item.Id
				}

				start := time.Now()
				var resp pb.QueueCompleteResponse
				err = client.QueueComplete(ctx, &pb.QueueCompleteRequest{
					QueueName:      leaseResp.QueueName,
					Partition:      leaseResp.Partition,
					RequestTimeout: "30s",
					Ids:            ids,
				}, &resp)
				if err == nil {
					collector.RecordLatency(time.Since(start))
				}
			}
		}(i)
	}

	wg.Wait()

	allLatencies := []int64{}
	for _, c := range collectors {
		allLatencies = append(allLatencies, c.latencies...)
	}

	combined := &MetricsCollector{
		latencies: allLatencies,
		startTime: collectors[0].startTime,
	}

	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)

	return combined.Finalize(OpComplete, 1024, batchSize, cb.concurrency, 0, cb.concurrency*iterations, cb.concurrency*iterations*batchSize, memStats)
}

func (cb *ConcurrentBenchmark) Shutdown() error {
	ctx := context.Background()
	return cb.daemon.Shutdown(ctx)
}

func BenchmarkConcurrencyScaling(b *testing.B) {
	concurrencyLevels := []int{1, 2, 4, runtime.NumCPU()}

	for _, concurrency := range concurrencyLevels {
		b.Run(fmt.Sprintf("Concurrency_%d", concurrency), func(b *testing.B) {
			cb, err := NewConcurrentBenchmark(concurrency)
			if err != nil {
				b.Fatal(err)
			}
			defer func() { _ = cb.Shutdown() }()

			b.ReportAllocs()
			b.ResetTimer()

			for i := 0; i < b.N; i++ {
				b.StopTimer()
				items := GenerateProduceItems(10, Payload1KB, benchmarkSeed+i)
				b.StartTimer()

				ctx := context.Background()
				var wg sync.WaitGroup
				wg.Add(concurrency)

				for j := 0; j < concurrency; j++ {
					go func(clientIdx int) {
						defer wg.Done()
						client := cb.clients[clientIdx]

						var resp pb.QueueProduceResponse
						_ = client.QueueProduce(ctx, &pb.QueueProduceRequest{
							QueueName:      "benchmark",
							RequestTimeout: "30s",
							Items:          items,
						}, &resp)
					}(j)
				}

				wg.Wait()
			}
		})
	}
}

// TestConcurrentThroughputSmokeTest runs a quick smoke test with just one configuration
func TestConcurrentThroughputSmokeTest(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping concurrent throughput smoke test in short mode")
	}

	config := ConcurrentThroughputConfig{
		Partitions:  4,
		Concurrency: 8,
		PayloadSize: Payload1KB,
		BatchSize:   100,
		Duration:    10 * time.Second,
	}

	t.Logf("Running smoke test: partitions=%d, concurrency=%d, payload=%d bytes, batch=%d",
		config.Partitions, config.Concurrency, config.PayloadSize, config.BatchSize)

	result, err := runConcurrentThroughputTest(config)
	require.NoError(t, err)

	t.Logf("Result: %.2f items/sec, %.2f cycles/sec, p99=%.2f ms",
		result.ItemsPerSec, result.CyclesPerSec, result.P99CycleMs)

	require.Greater(t, result.ItemsPerSec, 0.0)
	require.Greater(t, result.TotalItems, 0)

	err = os.MkdirAll("benchmark_results", 0755)
	require.NoError(t, err)

	err = writeConcurrentThroughputResults([]ConcurrentThroughputResult{result}, "benchmark_results/concurrent_smoke_test.csv")
	require.NoError(t, err)

	t.Log("Smoke test passed! Full benchmark ready to run.")
}
