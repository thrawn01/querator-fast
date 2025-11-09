package api_test

import (
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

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
