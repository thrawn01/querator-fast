package api_test

import (
	"context"
	"encoding/csv"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	api "github.com/kapetan-io/querator-fast"
	pb "github.com/kapetan-io/querator-fast/proto/v1"
	"github.com/stretchr/testify/require"
)

type ConcurrentThroughputConfig struct {
	Partitions  int
	Concurrency int
	PayloadSize PayloadSize
	BatchSize   int
	Duration    time.Duration
}

type ConcurrentThroughputResult struct {
	Partitions          int
	Concurrency         int
	PayloadSizeBytes    int
	BatchSize           int
	TotalItems          int
	DurationSec         float64
	ItemsPerSec         float64
	CyclesPerSec        float64
	AvgCycleMs          float64
	P50CycleMs          float64
	P95CycleMs          float64
	P99CycleMs          float64
	ClientsPerPartition float64
}

func TestConcurrentThroughputBenchmark(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping concurrent throughput benchmark in short mode")
	}

	// Determine benchmark scope based on environment variable
	mode := os.Getenv("BENCHMARK_MODE")

	var concurrencyLevels []int
	var partitionCounts []int
	var payloadSizes []PayloadSize
	var batchSizes []int
	var testDuration time.Duration

	switch mode {
	case "quick":
		// Quick mode: ~15 minutes (3 x 2 x 2 x 2 = 24 configs)
		concurrencyLevels = []int{1, 8, 32}
		partitionCounts = []int{1, 8}
		payloadSizes = []PayloadSize{Payload1KB, Payload10KB}
		batchSizes = []int{100, 1000}
		testDuration = 30 * time.Second
		t.Logf("Running QUICK benchmark mode: %d configurations",
			len(concurrencyLevels)*len(partitionCounts)*len(payloadSizes)*len(batchSizes))
	case "full":
		// Full mode: ~2-3 hours (5 x 4 x 2 x 3 = 120 configs)
		concurrencyLevels = []int{1, 4, 8, 16, 32}
		partitionCounts = []int{1, 4, 8, 16}
		payloadSizes = []PayloadSize{Payload1KB, Payload10KB}
		batchSizes = []int{10, 100, 1000}
		testDuration = 30 * time.Second
		t.Logf("Running FULL benchmark mode: %d configurations",
			len(concurrencyLevels)*len(partitionCounts)*len(payloadSizes)*len(batchSizes))
	default:
		// Default/standard mode: ~45 minutes (4 x 3 x 2 x 2 = 48 configs)
		concurrencyLevels = []int{1, 4, 8, 16}
		partitionCounts = []int{1, 4, 8}
		payloadSizes = []PayloadSize{Payload1KB, Payload10KB}
		batchSizes = []int{100, 1000}
		testDuration = 30 * time.Second
		t.Logf("Running STANDARD benchmark mode: %d configurations (set BENCHMARK_MODE=quick or full for other modes)",
			len(concurrencyLevels)*len(partitionCounts)*len(payloadSizes)*len(batchSizes))
	}

	var configs []ConcurrentThroughputConfig
	for _, partitions := range partitionCounts {
		for _, concurrency := range concurrencyLevels {
			for _, payloadSize := range payloadSizes {
				for _, batchSize := range batchSizes {
					// Skip configurations that exceed 5MB request limit
					requestSizeBytes := int(payloadSize) * batchSize
					maxRequestSize := 5 * 1024 * 1024 // 5MB
					if requestSizeBytes > maxRequestSize {
						continue
					}

					configs = append(configs, ConcurrentThroughputConfig{
						Partitions:  partitions,
						Concurrency: concurrency,
						PayloadSize: payloadSize,
						BatchSize:   batchSize,
						Duration:    testDuration,
					})
				}
			}
		}
	}

	t.Logf("Running %d concurrent throughput configurations", len(configs))
	results := make([]ConcurrentThroughputResult, 0, len(configs))

	for i, config := range configs {
		t.Logf("[%d/%d] partitions=%d, concurrency=%d, payload=%d bytes, batch=%d",
			i+1, len(configs), config.Partitions, config.Concurrency, config.PayloadSize, config.BatchSize)

		result, err := runConcurrentThroughputTest(config)
		require.NoError(t, err)

		t.Logf("  Result: %.2f items/sec, %.2f cycles/sec, p99=%.2f ms",
			result.ItemsPerSec, result.CyclesPerSec, result.P99CycleMs)

		results = append(results, result)
	}

	err := os.MkdirAll("benchmark_results", 0755)
	require.NoError(t, err)

	err = writeConcurrentThroughputResults(results, "benchmark_results/concurrent_throughput_results.csv")
	require.NoError(t, err)

	t.Logf("Concurrent throughput benchmark complete. Results saved to benchmark_results/concurrent_throughput_results.csv")
}

func runConcurrentThroughputTest(config ConcurrentThroughputConfig) (ConcurrentThroughputResult, error) {
	ctx := context.Background()
	d, err := api.SpawnDaemon(ctx, api.DaemonConfig{})
	if err != nil {
		return ConcurrentThroughputResult{}, err
	}
	defer func() {
		if shutdownErr := d.Shutdown(ctx); shutdownErr != nil {
			// Log but don't fail if shutdown has issues
		}
	}()

	// NOTE: querator-fast doesn't support QueuesCreate or partition configuration yet.
	// The queue will be auto-created with default settings.
	// We still track "partitions" in our config for future when this is implemented.

	addr := d.Listener.Addr().String()
	clients := make([]api.ClientInterface, config.Concurrency)
	for i := 0; i < config.Concurrency; i++ {
		clients[i], err = api.NewClient(api.WithNoTLS(addr))
		if err != nil {
			return ConcurrentThroughputResult{}, err
		}
	}

	collectors := make([]*MetricsCollector, config.Concurrency)
	for i := 0; i < config.Concurrency; i++ {
		collectors[i] = NewMetricsCollector()
	}

	itemCounts := make([]int, config.Concurrency)
	var wg sync.WaitGroup
	wg.Add(config.Concurrency)

	startTime := time.Now()

	for i := 0; i < config.Concurrency; i++ {
		go func(clientIdx int) {
			defer wg.Done()
			client := clients[clientIdx]
			collector := collectors[clientIdx]

			cycles := 0

			for time.Since(startTime) < config.Duration {
				cycleStart := time.Now()

				items := GenerateProduceItems(config.BatchSize, config.PayloadSize, benchmarkSeed+clientIdx*10000+cycles)

				var produceResp pb.QueueProduceResponse
				err := client.QueueProduce(ctx, &pb.QueueProduceRequest{
					RequestTimeout: "30s",
					QueueName:      "benchmark",
					Items:          items,
				}, &produceResp)
				if err != nil {
					continue
				}

				var leaseResp pb.QueueLeaseResponse
				err = client.QueueLease(ctx, &pb.QueueLeaseRequest{
					RequestTimeout: "30s",
					QueueName:      "benchmark",
					ClientId:       fmt.Sprintf("client-%d", clientIdx),
					BatchSize:      int32(config.BatchSize),
				}, &leaseResp)
				if err != nil {
					continue
				}

				ids := make([]string, len(leaseResp.Items))
				for j, item := range leaseResp.Items {
					ids[j] = item.Id
				}

				var completeResp pb.QueueCompleteResponse
				err = client.QueueComplete(ctx, &pb.QueueCompleteRequest{
					RequestTimeout: "30s",
					QueueName:      leaseResp.QueueName,
					Partition:      leaseResp.Partition,
					Ids:            ids,
				}, &completeResp)
				if err != nil {
					continue
				}

				collector.RecordLatency(time.Since(cycleStart))
				itemCounts[clientIdx] += config.BatchSize
				cycles++
			}
		}(i)
	}

	wg.Wait()
	elapsed := time.Since(startTime)

	allLatencies := []int64{}
	totalItems := 0
	for i := 0; i < config.Concurrency; i++ {
		allLatencies = append(allLatencies, collectors[i].latencies...)
		totalItems += itemCounts[i]
	}

	if totalItems == 0 {
		return ConcurrentThroughputResult{}, fmt.Errorf("no items processed during %v duration", config.Duration)
	}
	if len(allLatencies) == 0 {
		return ConcurrentThroughputResult{}, fmt.Errorf("no complete cycles during %v duration", config.Duration)
	}

	combined := &MetricsCollector{
		latencies: allLatencies,
		startTime: startTime,
	}

	p50, p95, p99, _ := combined.CalculatePercentiles()

	var sumLatency int64
	for _, lat := range allLatencies {
		sumLatency += lat
	}
	avgCycleNs := sumLatency / int64(len(allLatencies))

	result := ConcurrentThroughputResult{
		Partitions:          config.Partitions,
		Concurrency:         config.Concurrency,
		PayloadSizeBytes:    int(config.PayloadSize),
		BatchSize:           config.BatchSize,
		TotalItems:          totalItems,
		DurationSec:         elapsed.Seconds(),
		ItemsPerSec:         float64(totalItems) / elapsed.Seconds(),
		CyclesPerSec:        float64(len(allLatencies)) / elapsed.Seconds(),
		AvgCycleMs:          float64(avgCycleNs) / 1e6,
		P50CycleMs:          float64(p50) / 1e6,
		P95CycleMs:          float64(p95) / 1e6,
		P99CycleMs:          float64(p99) / 1e6,
		ClientsPerPartition: float64(config.Concurrency) / float64(config.Partitions),
	}

	return result, nil
}

func writeConcurrentThroughputResults(results []ConcurrentThroughputResult, filename string) error {
	var buf strings.Builder
	w := csv.NewWriter(&buf)

	if err := w.Write([]string{
		"partitions",
		"concurrency",
		"payload_size_bytes",
		"batch_size",
		"total_items",
		"duration_sec",
		"items_per_sec",
		"cycles_per_sec",
		"avg_cycle_ms",
		"p50_cycle_ms",
		"p95_cycle_ms",
		"p99_cycle_ms",
		"clients_per_partition",
	}); err != nil {
		return err
	}

	for _, r := range results {
		if err := w.Write([]string{
			fmt.Sprintf("%d", r.Partitions),
			fmt.Sprintf("%d", r.Concurrency),
			fmt.Sprintf("%d", r.PayloadSizeBytes),
			fmt.Sprintf("%d", r.BatchSize),
			fmt.Sprintf("%d", r.TotalItems),
			fmt.Sprintf("%.2f", r.DurationSec),
			fmt.Sprintf("%.2f", r.ItemsPerSec),
			fmt.Sprintf("%.2f", r.CyclesPerSec),
			fmt.Sprintf("%.2f", r.AvgCycleMs),
			fmt.Sprintf("%.2f", r.P50CycleMs),
			fmt.Sprintf("%.2f", r.P95CycleMs),
			fmt.Sprintf("%.2f", r.P99CycleMs),
			fmt.Sprintf("%.2f", r.ClientsPerPartition),
		}); err != nil {
			return err
		}
	}

	w.Flush()
	if err := w.Error(); err != nil {
		return err
	}

	return os.WriteFile(filename, []byte(buf.String()), 0644)
}
