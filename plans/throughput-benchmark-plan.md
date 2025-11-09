# End-to-End Throughput Benchmark Implementation Plan

## Overview

This plan implements a standalone throughput benchmark that measures how many items per second can flow through the complete querator lifecycle (produce → lease → complete). The benchmark will be created in querator-fast and then duplicated in the original querator repository for performance comparison.

## Current State Analysis

### What Exists
- **Workflow infrastructure**: `WorkflowBenchmark` struct and `RunCompleteWorkflow()` method in `benchmark_workflow_test.go:15-114`
- **Metrics collection**: `BenchmarkMetrics` and `MetricsCollector` in `benchmark_support_test.go:60-151`
- **CSV output**: `FormatAsCSV()` and `WriteBenchmarkResults()` in `benchmark_support_test.go:279-315`
- **Data generation**: `GenerateProduceItems()` in `benchmark_support_test.go:41-54`

### Key Discoveries
From existing benchmark results (`benchmark_results.csv`):
- **Max throughput configuration**: 1KB payload, batch size 100
- **Produce performance**: ~437,656 items/sec (1KB payload, batch 100)
- **Current workflow benchmark**: Uses `testing.B` framework, no CSV output
- **Operation breakdown**: Produce, Lease, Complete measured separately

## Desired End State

A standalone throughput benchmark that:

1. **Measures Sustained Throughput**: How many items/second can be processed through produce → lease → complete cycle
2. **Tests Key Configurations**:
   - Batch sizes: 10, 100, 1000
   - Payload sizes: 1KB (1024 bytes), 10KB (10240 bytes)
   - Focus on configurations that showed good performance
3. **Outputs Simple CSV Format**:
   ```csv
   payload_size_bytes,batch_size,total_items,duration_sec,items_per_sec,cycles_per_sec,avg_cycle_ms,p50_cycle_ms,p95_cycle_ms,p99_cycle_ms
   1024,100,10000,12.5,800.0,8.0,125.0,120.5,145.2,178.3
   ```
4. **Easy to Replicate**: Simple enough to duplicate in original querator codebase
5. **Runs Independently**: Separate from main benchmark suite via dedicated test function

### Verification Criteria
- Running the test produces `benchmark_results/throughput_results.csv`
- CSV contains throughput data for all tested configurations
- Same test can be implemented in original querator for comparison
- Results show sustained throughput over extended duration (30+ seconds per config)

## What We're NOT Doing

- Not integrating with `BenchmarkRunner` or `TestRunAllBenchmarks`
- Not measuring individual operation latencies separately (focus on end-to-end)
- Not testing concurrency (single client for apples-to-apples comparison)
- Not testing queue depth scenarios (start with empty queue each cycle)
- Not creating visualization tools (just output data for analysis)

## Implementation Approach

### Strategy

**Throughput Measurement Approach**:
Instead of running many iterations of the full workflow, we'll run continuous cycles for a fixed duration:

```
For each configuration:
  Start timer
  While elapsed < 30 seconds:
    1. Produce batch of N items
    2. Lease batch of N items
    3. Complete batch of N items
    4. Record cycle latency
    5. Increment items counter
  End timer
  Calculate: items_per_sec = total_items / elapsed_seconds
```

This gives us:
- **Sustained throughput** (not just burst performance)
- **Realistic workload** (continuous processing)
- **Statistical significance** (many cycles over 30+ seconds)

### CSV Format Design

Simple format optimized for throughput comparison:

| Field | Description |
|-------|-------------|
| `payload_size_bytes` | Size of each item's payload in bytes |
| `batch_size` | Number of items per produce/lease/complete operation |
| `total_items` | Total items processed during test |
| `duration_sec` | Total test duration in seconds |
| `items_per_sec` | Throughput: total_items / duration_sec |
| `cycles_per_sec` | Workflow cycles per second: total_cycles / duration_sec |
| `avg_cycle_ms` | Average time for one complete workflow cycle (ms) |
| `p50_cycle_ms` | Median cycle latency (ms) |
| `p95_cycle_ms` | 95th percentile cycle latency (ms) |
| `p99_cycle_ms` | 99th percentile cycle latency (ms) |

### Architecture

**File Structure**:
```
benchmarks/
├── benchmark_throughput_test.go    # New: throughput benchmark
└── benchmark_results/
    └── throughput_results.csv      # New: output file
```

**Key Design Decisions**:
- Single test function: `TestThroughputBenchmark(t *testing.T)`
- Reuse existing `WorkflowBenchmark` for execution
- Create new CSV format optimized for throughput comparison
- Run each configuration for fixed duration (30 seconds)
- Keep implementation simple for easy replication in querator

---

## Phase 1: Throughput Benchmark Implementation

### Overview
Create a standalone benchmark that measures sustained end-to-end throughput across multiple configurations and outputs results to CSV.

### Changes Required

#### 1. Throughput Test Structure ✓
**File**: `benchmarks/benchmark_throughput_test.go`
**Changes**: Create new file with throughput benchmark

```go
package api_test

import (
	"context"
	"encoding/csv"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	api "github.com/kapetan-io/querator-fast"
	pb "github.com/kapetan-io/querator-fast/proto/v1"
	"github.com/stretchr/testify/require"
)

type ThroughputConfig struct {
	PayloadSize PayloadSize
	BatchSize   int
	Duration    time.Duration
}

type ThroughputResult struct {
	PayloadSizeBytes int
	BatchSize        int
	TotalItems       int
	DurationSec      float64
	ItemsPerSec      float64
	CyclesPerSec     float64
	AvgCycleMs       float64
	P50CycleMs       float64
	P95CycleMs       float64
	P99CycleMs       float64
}

func TestThroughputBenchmark(t *testing.T)

func runThroughputTest(config ThroughputConfig) (ThroughputResult, error)

func writeThroughputResults(results []ThroughputResult, filename string) error
```

**Function Responsibilities**:

- `ThroughputConfig`: Configuration for a single throughput test run
- `ThroughputResult`: Results from a throughput test run
- `TestThroughputBenchmark`: Main test function that orchestrates all configurations
  - Define test configurations (payload sizes × batch sizes)
  - Run each configuration
  - Collect results
  - Write to CSV
  - Print summary to stdout
- `runThroughputTest`: Execute single throughput test for given configuration
  - Create daemon and client
  - Run workflow cycles for specified duration
  - Collect cycle latencies
  - Calculate throughput metrics
  - Return results
- `writeThroughputResults`: Write results array to CSV file
  - Create CSV with header row
  - Format each result as CSV row
  - Write to file

**Testing Requirements**:
This IS the test - run via `go test -v -run TestThroughputBenchmark`

**Test Objectives**:
- Measure sustained throughput for each configuration
- Generate CSV output for comparison
- Validate that throughput is reasonable (> 0 items/sec)
- Ensure all configurations complete successfully

**Context for implementation**:
- Use `testing.T` (not `testing.B`) since we're measuring throughput, not benchmarking with Go's framework
- Skip test if `testing.Short()` to avoid long run times in CI
- Each configuration should run for at least 30 seconds
- Reuse `WorkflowBenchmark` from existing code

#### 2. Test Execution Logic ✓
**File**: `benchmarks/benchmark_throughput_test.go`
**Changes**: Implement `TestThroughputBenchmark` function

```go
func TestThroughputBenchmark(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping throughput benchmark in short mode")
	}

	// Define test configurations
	configs := []ThroughputConfig{
		{PayloadSize: Payload1KB, BatchSize: 10, Duration: 30 * time.Second},
		{PayloadSize: Payload1KB, BatchSize: 100, Duration: 30 * time.Second},
		{PayloadSize: Payload1KB, BatchSize: 1000, Duration: 30 * time.Second},
		{PayloadSize: Payload10KB, BatchSize: 10, Duration: 30 * time.Second},
		{PayloadSize: Payload10KB, BatchSize: 100, Duration: 30 * time.Second},
	}

	results := make([]ThroughputResult, 0, len(configs))

	for _, config := range configs {
		t.Logf("Running throughput test: payload=%d bytes, batch=%d, duration=%s",
			config.PayloadSize, config.BatchSize, config.Duration)

		result, err := runThroughputTest(config)
		require.NoError(t, err)

		t.Logf("  Result: %.2f items/sec, %.2f cycles/sec, p99=%.2f ms",
			result.ItemsPerSec, result.CyclesPerSec, result.P99CycleMs)

		results = append(results, result)
	}

	// Write results to CSV
	err := os.MkdirAll("benchmark_results", 0755)
	require.NoError(t, err)

	err = writeThroughputResults(results, "benchmark_results/throughput_results.csv")
	require.NoError(t, err)

	t.Log("Throughput benchmark complete. Results saved to benchmark_results/throughput_results.csv")
}
```

**Function Responsibilities**:
- Define array of test configurations
- Run each configuration sequentially
- Log progress and results
- Collect all results
- Write to CSV
- Report completion

**Pattern Reference**:
- Skip pattern from `benchmark_main_test.go:11-13`
- Logging pattern from `benchmark_main_test.go:18-19`
- Directory creation from `benchmark_main_test.go:29-30`

#### 3. Core Throughput Measurement ✓
**File**: `benchmarks/benchmark_throughput_test.go`
**Changes**: Implement `runThroughputTest` function

```go
func runThroughputTest(config ThroughputConfig) (ThroughputResult, error)
```

**Function Responsibilities**:
- Create daemon and `WorkflowBenchmark` instance
- Run continuous workflow cycles for specified duration:
  ```go
  wb, err := NewWorkflowBenchmark()
  if err != nil {
      return ThroughputResult{}, err
  }
  defer func() {
      if shutdownErr := wb.Shutdown(); shutdownErr != nil {
          // Log but don't fail if shutdown has issues
      }
  }()

  collector := NewMetricsCollector()
  totalItems := 0
  cycles := 0

  startTime := time.Now()
  for time.Since(startTime) < config.Duration {
      cycleStart := time.Now()

      // Run one complete workflow cycle
      items := GenerateProduceItems(config.BatchSize, config.PayloadSize, benchmarkSeed+cycles)

      ctx := context.Background()
      var produceResp pb.QueueProduceResponse
      err := wb.client.QueueProduce(ctx, &pb.QueueProduceRequest{
          QueueName:      "benchmark",
          RequestTimeout: "30s",
          Items:          items,
      }, &produceResp)
      if err != nil {
          return ThroughputResult{}, err
      }

      var leaseResp pb.QueueLeaseResponse
      err = wb.client.QueueLease(ctx, &pb.QueueLeaseRequest{
          QueueName:      "benchmark",
          ClientId:       "throughput-bench",
          RequestTimeout: "30s",
          BatchSize:      int32(config.BatchSize),
      }, &leaseResp)
      if err != nil {
          return ThroughputResult{}, err
      }

      ids := make([]string, len(leaseResp.Items))
      for i, item := range leaseResp.Items {
          ids[i] = item.Id
      }

      var completeResp pb.QueueCompleteResponse
      err = wb.client.QueueComplete(ctx, &pb.QueueCompleteRequest{
          QueueName:      leaseResp.QueueName,
          Partition:      leaseResp.Partition,
          RequestTimeout: "30s",
          Ids:            ids,
      }, &completeResp)
      if err != nil {
          return ThroughputResult{}, err
      }

      collector.RecordLatency(time.Since(cycleStart))
      totalItems += config.BatchSize
      cycles++
  }
  elapsed := time.Since(startTime)
  ```
- Calculate throughput metrics:
  ```go
  // Validate we processed some items
  if totalItems == 0 {
      return ThroughputResult{}, fmt.Errorf("no items processed during %v duration", config.Duration)
  }
  if cycles == 0 {
      return ThroughputResult{}, fmt.Errorf("no complete cycles during %v duration", config.Duration)
  }

  p50, p95, p99, _ := collector.CalculatePercentiles()

  // Calculate average from recorded latencies (more accurate than total elapsed / cycles)
  var sumLatency int64
  for _, lat := range collector.latencies {
      sumLatency += lat
  }
  avgCycleNs := sumLatency / int64(len(collector.latencies))

  result := ThroughputResult{
      PayloadSizeBytes: int(config.PayloadSize),
      BatchSize:        config.BatchSize,
      TotalItems:       totalItems,
      DurationSec:      elapsed.Seconds(),
      ItemsPerSec:      float64(totalItems) / elapsed.Seconds(),
      CyclesPerSec:     float64(cycles) / elapsed.Seconds(),
      AvgCycleMs:       float64(avgCycleNs) / 1e6,
      P50CycleMs:       float64(p50) / 1e6,
      P95CycleMs:       float64(p95) / 1e6,
      P99CycleMs:       float64(p99) / 1e6,
  }
  ```
- Return populated `ThroughputResult`

**Pattern Reference**:
- Workflow execution pattern from `benchmark_workflow_test.go:53-108`
- Metrics collection from `benchmark_support_test.go:103-151`
- Use existing `WorkflowBenchmark` and `MetricsCollector` types

#### 4. CSV Output Formatting ✓
**File**: `benchmarks/benchmark_throughput_test.go`
**Changes**: Implement `writeThroughputResults` function

```go
func writeThroughputResults(results []ThroughputResult, filename string) error
```

**Function Responsibilities**:
- Create CSV writer with string builder
- Write header row
- Write data rows for each result
- Flush and write to file
- Complete implementation:
  ```go
  func writeThroughputResults(results []ThroughputResult, filename string) error {
      var buf strings.Builder
      w := csv.NewWriter(&buf)

      // Write header
      if err := w.Write([]string{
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
      }); err != nil {
          return err
      }

      // Write data rows
      for _, r := range results {
          if err := w.Write([]string{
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
  ```

**Pattern Reference**:
- CSV writing pattern from `benchmark_support_test.go:279-315`
- Use `encoding/csv` package with `strings.Builder`
- Format floats with 2 decimal places for readability
- Check errors from CSV writer operations

### Validation Commands

```bash
# Run throughput benchmark
go test -v -run TestThroughputBenchmark ./benchmarks/

# Run with timeout for long duration
go test -v -run TestThroughputBenchmark -timeout 10m ./benchmarks/

# Verify output file exists
ls -lh benchmarks/benchmark_results/throughput_results.csv

# View results
cat benchmarks/benchmark_results/throughput_results.csv

# Load in pandas/marimo for analysis
python3 -c "import pandas as pd; df = pd.read_csv('benchmarks/benchmark_results/throughput_results.csv'); print(df)"
```

---

## Phase 2: Replication in Original Querator

### Overview
Once the throughput benchmark is working in querator-fast, replicate it in the original querator repository for comparison.

### Changes Required

#### 1. Port Test File ✓
**File**: `benchmarks/benchmark_throughput_test.go` (in original querator)
**Changes**: Copy and adapt test from querator-fast

**Function Responsibilities**:
- Same as querator-fast version
- Adapt imports for original querator package structure
- Adapt daemon/client initialization if different
- Keep test configurations identical for fair comparison

**Context for implementation**:
- Original querator may have different package structure
- May need to adjust imports and initialization
- Keep measurement logic identical
- Use same CSV format for comparison

#### 2. Comparison Analysis
**File**: `benchmarks/compare_throughput.py` (optional)
**Changes**: Create Python script to compare results

```python
import pandas as pd

# Load both results
fast_df = pd.read_csv('../querator-fast/benchmarks/benchmark_results/throughput_results.csv')
orig_df = pd.read_csv('../querator/benchmarks/benchmark_results/throughput_results.csv')

# Add implementation column
fast_df['implementation'] = 'querator-fast'
orig_df['implementation'] = 'querator'

# Combine
combined = pd.concat([fast_df, orig_df])

# Compare
print(combined.pivot_table(
    index=['payload_size_bytes', 'batch_size'],
    columns='implementation',
    values='items_per_sec'
))
```

**Function Responsibilities**:
- Load both CSV files
- Compare throughput metrics
- Calculate speedup ratios
- Generate comparison visualization

**Context for implementation**:
- Optional - can do comparison in marimo instead
- Useful for quick command-line comparison
- Shows relative performance differences

### Validation Commands

```bash
# Run in original querator
cd /Users/thrawn/Development/querator
go test -v -run TestThroughputBenchmark -timeout 10m ./benchmarks/

# Compare results
python3 benchmarks/compare_throughput.py

# Or compare in marimo
cd /Users/thrawn/Development/querator-fast
uv run marimo edit benchmark_comparison.py
```

---

## Additional Context

### Expected Performance Characteristics

Based on existing benchmark results:

**querator-fast Predictions**:
- **1KB, batch 100**: ~400-600 items/sec end-to-end (slower than individual ops due to full cycle)
- **1KB, batch 1000**: ~1000+ items/sec (better amortization)
- **10KB payloads**: Lower items/sec due to larger data transfer
- **Batch size scaling**: Should see throughput increase with batch size

**Comparison Expectations**:
- querator-fast should be faster than original querator
- Speedup should be most noticeable at higher batch sizes
- Latency percentiles should be lower in querator-fast

### Test Configuration Rationale

| Configuration | Rationale |
|---------------|-----------|
| 1KB, batch 10 | Small batch baseline |
| 1KB, batch 100 | Optimal configuration from previous tests |
| 1KB, batch 1000 | Large batch to test scaling |
| 10KB, batch 10 | Larger payload baseline |
| 10KB, batch 100 | Larger payload optimal |

Skipping:
- Very small payloads (100B) - not realistic for comparison
- Very large payloads (100KB+) - would require many iterations
- Batch size 1 - too slow for throughput measurement

### Duration Considerations

**30 seconds per configuration**:
- Allows queue to reach steady state
- Provides statistical significance (100+ cycles)
- Not so long that test becomes impractical
- Total test time: ~5 configs × 30s = 2.5 minutes

**Can adjust** if needed:
- Shorter (15s) for quick iteration during development
- Longer (60s) for more stable measurements

### Replication Notes for Original Querator

When porting to original querator:

1. **Package structure**: May need to adjust import paths
2. **Daemon initialization**: Might use different config struct
3. **Client creation**: API might differ slightly
4. **Protobuf messages**: Should be compatible if using same proto definitions
5. **Test duration**: Keep identical for fair comparison
6. **Batch sizes**: Use exact same values
7. **Payload sizes**: Use exact same values

The goal is to run **identical workloads** on both implementations to get a fair comparison.

## Plan Review and Fixes

This plan was reviewed by an agent and scored **80/100** initially. The following critical issues were identified and fixed:

### Critical Fixes Applied

1. **Fixed Imports** (BLOCKING)
   - Added missing `encoding/csv`, `fmt`, `strings` imports
   - Added `pb` import for protobuf message types
   - Now includes all required packages for compilation

2. **Fixed Shutdown Pattern** (BLOCKING)
   - Changed from `defer wb.Shutdown()` to proper error handling:
     ```go
     defer func() {
         if shutdownErr := wb.Shutdown(); shutdownErr != nil {
             // Log but don't fail if shutdown has issues
         }
     }()
     ```
   - Follows existing pattern from codebase

3. **Fixed Average Cycle Calculation** (CRITICAL)
   - Changed from `elapsed.Nanoseconds() / int64(cycles)` (includes overhead)
   - To calculating average from recorded latencies (more accurate):
     ```go
     var sumLatency int64
     for _, lat := range collector.latencies {
         sumLatency += lat
     }
     avgCycleNs := sumLatency / int64(len(collector.latencies))
     ```
   - Now matches percentiles from `MetricsCollector`

4. **Added Result Validation** (MODERATE)
   - Added validation after measurement loop:
     ```go
     if totalItems == 0 {
         return ThroughputResult{}, fmt.Errorf("no items processed during %v duration", config.Duration)
     }
     if cycles == 0 {
         return ThroughputResult{}, fmt.Errorf("no complete cycles during %v duration", config.Duration)
     }
     ```
   - Prevents returning invalid results with zero throughput

5. **Completed CSV Writing Implementation** (MODERATE)
   - Provided complete, compilable implementation with proper error checking
   - Uses `strings.Builder` pattern from existing benchmarks
   - Includes all error handling for CSV writer operations

### Design Decisions Documented

Based on user input, the plan now explicitly follows these patterns:

- **Error Handling**: Fail fast on any error (user selected)
- **Average Calculation**: Use recorded latencies for accuracy (user selected)
- **Queue Creation**: Assume auto-creation works (user selected)
- **Client ID**: Uses `"throughput-bench"` for clear identification

### Remaining Considerations

- **Queue auto-creation**: Plan assumes existing daemon auto-creates "benchmark" queue
- **Test duration**: 30 seconds per config (2.5 minutes total) - adjust if needed for CI
- **Seed variation**: Each cycle uses `benchmarkSeed+cycles` to avoid caching effects

## Success Criteria

Phase 1 is complete when:
- ✅ `TestThroughputBenchmark` runs successfully in querator-fast
- ✅ CSV file is created at `benchmark_results/throughput_results.csv`
- ✅ CSV contains results for all configured test cases
- ✅ Results show reasonable throughput (> 0 items/sec)
- ✅ Test can run via `go test -v -run TestThroughputBenchmark`

Phase 2 is complete when:
- ✅ Same test runs successfully in original querator
- ✅ Both CSVs have same format and configurations
- ✅ Results can be compared side-by-side
- ✅ Performance differences are documented

## File Summary

**Files to Create**:
- `benchmarks/benchmark_throughput_test.go` - New throughput benchmark test
- `benchmark_results/throughput_results.csv` - Output file (generated)

**Files Referenced (not modified)**:
- `benchmarks/benchmark_workflow_test.go` - Use `WorkflowBenchmark` struct
- `benchmarks/benchmark_support_test.go` - Use `MetricsCollector`, `GenerateProduceItems`
- `proto/v1/api.proto` - Protobuf message definitions

**Files to Create in Original Querator** (Phase 2):
- `benchmarks/benchmark_throughput_test.go` - Replicated test
- `benchmarks/compare_throughput.py` - Optional comparison script
