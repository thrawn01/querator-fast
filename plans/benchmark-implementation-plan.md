# Querator-Fast Benchmark Suite Implementation Plan

## Overview

This plan outlines the implementation of a comprehensive benchmarking suite for the querator-fast queue system. The suite will measure maximum throughput, latency characteristics, and identify performance bottlenecks under various conditions including different payload sizes, batch sizes, concurrent client scenarios, and queue depths.

## Current State Analysis

### Existing Implementation
- **Queue Operations**: `QueueProduce`, `QueueLease`, `QueueComplete`, `QueueRetry` (service.go:59-197)
- **Storage**: In-memory slice-based partitions with single `sync.RWMutex` (internal/store/memory.go:24-720)
- **Transport**: HTTP-based API using protobuf over HTTP (client.go:1-347)
- **Testing**: Functional tests exist in api_test.go but no benchmarks
- **Build System**: Makefile with test, lint, coverage targets (Makefile:1-32)

### Key Discoveries

**Storage Bottlenecks (internal/store/memory.go)**:
- Single mutex serializes all operations per partition (memory.go:34-35, 63-64, 97-98)
- Lease performs O(n) linear scan of all items while holding exclusive lock (memory.go:69-92)
- Complete performs O(n) ID lookup for each item in batch (memory.go:108)
- No indexing structure - every ID lookup is linear search (memory.go:534-547)
- Slice removal in Complete is O(n-idx) copy operation (memory.go:128)
- Memory allocation without pooling (memory.go:81 has TODO for memory pool)

**HTTP Layer Characteristics (client.go, daemon.go)**:
- Client supports 5,000 concurrent connections (client.go:69)
- Server limits to 1,000 concurrent requests via `netutil.LimitListener` (daemon.go:50, 165)
- No request/response timeouts configured
- Protobuf serialization overhead ~1-2μs per operation
- Connection pooling via `http.Transport` with aggressive keep-alive (client.go:68-73)

**Test Patterns (api_test.go)**:
- Use `context.Background()` for tests (api_test.go:16)
- Spawn daemon with empty config for defaults (api_test.go:17)
- Immediate defer shutdown: `defer func() { _ = d.Shutdown(ctx) }()` (api_test.go:19)
- Get client via `d.MustClient()` (api_test.go:21)
- Tests in external package `api_test` (api_test.go:3)

## Desired End State

A comprehensive benchmark suite that:

1. **Measures Performance Metrics**:
   - Throughput: operations/second and items/second
   - Latency: P50, P95, P99, and maximum for each operation type
   - Memory: allocations per operation, heap growth
   - Concurrency: performance degradation under concurrent load

2. **Tests Key Variables**:
   - Payload sizes: 100 bytes, 1KB, 10KB, 100KB, 300KB
   - Batch sizes: 1, 10, 100, 500, 1000 items per operation
   - Concurrency: 1 to runtime.NumCPU() concurrent clients
   - Queue depths: empty queue, 10,000 items, 100,000 items pre-populated

3. **Provides Dual Output Formats**:
   - Text format for quick terminal comparison between runs
   - JSON/CSV format for graph generation in Jupyter notebooks

4. **Integrates with Build System**:
   - `make benchmark` runs the full suite
   - `make benchmark-quick` runs abbreviated version for development

### Verification Criteria

After implementation, we can verify success by:
- Running `make benchmark` produces both text and JSON output files
- Benchmarks reveal expected bottlenecks (mutex contention, linear scans)
- Output files can be loaded into Jupyter notebooks for visualization
- Can compare performance between code changes using text diff

## What We're NOT Doing

To maintain focus and avoid scope creep:

1. **Not implementing performance optimizations** - only measuring current implementation
2. **Not testing distributed/multi-node scenarios** - single daemon only
3. **Not testing disk-based storage** - memory storage only
4. **Not implementing continuous benchmarking** - manual execution only
5. **Not creating visualization tools** - only output data format for external tools
6. **Not testing all edge cases** - focus on common usage patterns
7. **Not benchmarking unimplemented operations** - QueueRetry is not yet implemented (service.go:142-144)

## Implementation Approach

### Strategy

1. **Build incrementally in phases** - start simple, add complexity
2. **Follow TDD approach** - write benchmark tests that will guide implementation
3. **Reuse existing patterns** - follow api_test.go patterns for daemon/client setup
4. **Modular design** - separate concerns (data generation, metrics collection, output formatting)
5. **CPU-aware concurrency** - use `runtime.NumCPU()` to scale tests appropriately

### Key Decisions and Trade-offs

1. **Dual Execution Model**: Both testing.B and custom harness
   - `testing.B` benchmarks for Go tooling integration and quick iteration
   - Custom `BenchmarkRunner` for controlled metrics collection and JSON/CSV output
2. **In-Process Testing**: All benchmarks run against in-memory daemon (no network overhead from separate processes)
3. **Deterministic Data**: Fixed seeds ensure reproducible results across runs
4. **State Isolation**: Each benchmark sub-test gets fresh daemon to prevent contamination
5. **Pragmatic Combinations**: Not testing all possible combinations (5×5×8×3 = 600+), focusing on meaningful scenarios
6. **Expected Duration**: Full suite ~60-90 minutes on modern hardware, quick suite ~2-5 minutes

### Architecture

**File Structure**:
```
benchmark_test.go           # Main Go benchmark functions
benchmark_runner.go         # Orchestration and metrics collection
benchmark_output.go         # Output formatting (text, JSON, CSV)
benchmark_data.go           # Test data generation
benchmark.json              # Example output
benchmark_results.txt       # Example output
```

**Key Design Decisions**:
- Use Go's built-in `testing.B` for standard benchmarks
- Add custom harness for complex scenarios (concurrent clients, varying queue depth)
- Collect metrics in structured format during runs, format at end
- Generate deterministic payloads for reproducibility

---

## Phase 1: Foundation and Data Generation

### Overview
Establish the foundation for benchmarking by creating test data generators, basic metric collection infrastructure, and simple single-operation benchmarks.

### Changes Required

#### 1. Test Data Generation
**File**: `benchmark_data.go`
**Changes**: Create new file for generating test payloads and items

```go
package api_test

type PayloadSize int

const (
    Payload100B  PayloadSize = 100
    Payload1KB   PayloadSize = 1024
    Payload10KB  PayloadSize = 10 * 1024
    Payload100KB PayloadSize = 100 * 1024
    Payload300KB PayloadSize = 300 * 1024
)

func GeneratePayload(size PayloadSize, seed int) []byte

func GenerateProduceItems(count int, payloadSize PayloadSize, seed int) []*pb.QueueProduceItem

func GenerateBatchSizes() []int
```

**Function Responsibilities**:
- `GeneratePayload`: Create deterministic byte slice of specified size using seed for reproducibility
- `GenerateProduceItems`: Generate array of queue items with specified payload size and count
- `GenerateBatchSizes`: Return standard batch sizes to test (1, 10, 100, 500, 1000)
- Use consistent seed for reproducibility: `const benchmarkSeed = 12345`
- Payloads should be compressible to simulate real data (mix of patterns)
- Document seed value in output for reproducibility verification

**Reproducibility Requirements**:
- Use fixed seed `const benchmarkSeed = 12345` for all data generation
- Same inputs must produce identical outputs across runs
- Avoid time-based or random data generation
- Include seed in benchmark output metadata

**Testing Requirements**:
```go
func TestGeneratePayload(t *testing.T)
func TestGenerateProduceItems(t *testing.T)
```

**Note on Testing Helpers**: While CLAUDE.md mandates functional testing through public interfaces, these are pure utility functions that support benchmarks. Testing them directly ensures correctness of payload generation (size, determinism) and calculations (percentiles, throughput) before integration into benchmarks.

**Test Objectives**:
- Verify payload generation produces correct byte sizes
- Verify deterministic generation (same seed produces same output)
- Verify items have proper structure (Kind, Encoding, payload set correctly)

**Context for implementation**:
- Follow pattern from api_test.go for package structure (package api_test)
- Use pb.QueueProduceItem structure from existing tests (api_test.go:27-33)
- Reference existing item creation patterns (api_test.go:108-109)

#### 2. Metrics Collection Infrastructure
**File**: `benchmark_metrics.go`
**Changes**: Create new file for metrics collection and aggregation

```go
package api_test

type OperationType string

const (
    OpProduce  OperationType = "produce"
    OpLease    OperationType = "lease"
    OpComplete OperationType = "complete"
    OpWorkflow OperationType = "workflow"
)

type BenchmarkMetrics struct {
    LatencyMaxNs    int64
    LatencyP99Ns    int64
    LatencyP95Ns    int64
    LatencyP50Ns    int64
    BytesPerOp      uint64
    AllocsPerOp     uint64
    DurationNs      int64
    Concurrency     int
    PayloadSize     int
    QueueDepth      int
    BatchSize       int
    Operations      int
    Items           int
    Operation       OperationType
}

func (m *BenchmarkMetrics) CalculateThroughput() (opsPerSec, itemsPerSec float64)

type MetricsCollector struct {
    latencies []int64
    startTime time.Time
}

func NewMetricsCollector() *MetricsCollector

func (c *MetricsCollector) RecordLatency(d time.Duration)

func (c *MetricsCollector) CalculatePercentiles() (p50, p95, p99, max int64)

func (c *MetricsCollector) Finalize(operation OperationType, payloadSize, batchSize, concurrency, queueDepth, operations, items int, memStats runtime.MemStats) BenchmarkMetrics
```

**Function Responsibilities**:
- `BenchmarkMetrics`: Structure to hold all metrics for a single benchmark run
- `CalculateThroughput`: Compute ops/sec and items/sec from duration and counts
- `MetricsCollector`: Accumulate latency measurements during benchmark
- `RecordLatency`: Add single latency measurement to collection
- `CalculatePercentiles`: Sort latencies and compute P50, P95, P99, max
- `Finalize`: Compute final metrics including memory stats

**Testing Requirements**:
```go
func TestMetricsCollectorCalculatePercentiles(t *testing.T)
func TestBenchmarkMetricsCalculateThroughput(t *testing.T)
```

**Test Objectives**:
- Verify percentile calculation correctness with known data
- Verify throughput calculations are accurate
- Verify metrics structure serializes correctly

**Context for implementation**:
- Latency tracking should use `time.Since()` for measurements
- Percentile calculation requires sorting - use `sort.Slice()`
- Memory stats come from `runtime.ReadMemStats()`

#### 3. Output Formatting
**File**: `benchmark_output.go`
**Changes**: Create new file for formatting benchmark results

```go
package api_test

type OutputFormat string

const (
    FormatText OutputFormat = "text"
    FormatJSON OutputFormat = "json"
    FormatCSV  OutputFormat = "csv"
)

func WriteBenchmarkResults(results []BenchmarkMetrics, format OutputFormat, filename string) error

func FormatAsText(results []BenchmarkMetrics) string

func FormatAsJSON(results []BenchmarkMetrics) ([]byte, error)

func FormatAsCSV(results []BenchmarkMetrics) string
```

**Function Responsibilities**:
- `WriteBenchmarkResults`: Write results to file in specified format
- `FormatAsText`: Format results as human-readable table with columns for all metrics
- `FormatAsJSON`: Marshal results to JSON for Jupyter notebooks
- `FormatAsCSV`: Format results as CSV with header row

**Testing Requirements**:
```go
func TestFormatAsText(t *testing.T)
func TestFormatAsJSON(t *testing.T)
func TestFormatAsCSV(t *testing.T)
```

**Test Objectives**:
- Verify text output is properly aligned and readable
- Verify JSON marshaling includes all fields
- Verify CSV has proper header and escaping

**Context for implementation**:
- Use `encoding/json` for JSON formatting
- Use `text/tabwriter` for aligned text output
- CSV should be compatible with pandas: `pd.read_csv()`
- Write to files in project root for easy access

#### 4. Simple Operation Benchmarks
**File**: `benchmark_test.go`
**Changes**: Create new file with basic Go benchmarks

```go
package api_test

func BenchmarkQueueProduce(b *testing.B)
func BenchmarkQueueLease(b *testing.B)
func BenchmarkQueueComplete(b *testing.B)
```

**Function Responsibilities**:
- `BenchmarkQueueProduce`: Measure produce operation with default payload/batch
- `BenchmarkQueueLease`: Measure lease operation with pre-populated queue
- `BenchmarkQueueComplete`: Measure complete operation with leased items
- Each benchmark should use standard `testing.B` patterns
- Call `b.ResetTimer()` after setup
- Use `b.ReportAllocs()` for memory tracking

**Testing Requirements**:
These are benchmarks themselves, executed via `go test -bench=.`

**Test Objectives**:
- Establish baseline performance measurements
- Verify benchmark infrastructure works correctly
- Provide foundation for more complex benchmarks

**Context for implementation**:
- Follow daemon setup pattern from api_test.go:16-21
- Use `context.Background()` for context
- Defer daemon shutdown: `defer func() { _ = d.Shutdown(ctx) }()`
- Reset timer after daemon setup: `b.ResetTimer()`
- Pattern: setup → reset timer → loop b.N times → measure
- Use `require.NoError(b, err)` for errors (note: b not t, since we're in benchmark context)

**Error Handling in Benchmarks**:
- Call `b.Fatal(err)` on setup errors (before `b.ResetTimer()`)
- Call `b.Error(err)` for operation errors inside b.N loop to report but continue
- Never panic in benchmarks
- For custom harness: return errors from benchmark functions, log but continue with remaining benchmarks

**State Management Between Benchmarks**:
- Each sub-benchmark in `b.Run()` should use a fresh daemon instance
- Don't share daemon across `b.Run()` invocations to prevent state pollution
- Pattern:
  ```go
  func BenchmarkExample(b *testing.B) {
      for _, size := range sizes {
          b.Run(fmt.Sprintf("Size_%d", size), func(b *testing.B) {
              ctx := context.Background()
              d, err := api.SpawnDaemon(ctx, api.DaemonConfig{})
              if err != nil {
                  b.Fatal(err)
              }
              defer func() { _ = d.Shutdown(ctx) }()
              // ... benchmark logic with fresh daemon
          })
      }
  }
  ```

### Validation Commands

```bash
# Run tests for helper functions
go test -v -run=TestGenerate ./...
go test -v -run=TestMetrics ./...
go test -v -run=TestFormat ./...

# Run basic benchmarks
go test -bench=BenchmarkQueue -benchmem -benchtime=10s

# Verify output files are created
ls -lh benchmark_results.txt benchmark_results.json
```

---

## Phase 2: Payload and Batch Size Variations

### Overview
Extend benchmarks to test all payload sizes and batch sizes, measuring how these variables affect throughput and latency.

### Changes Required

#### 1. Parameterized Produce Benchmarks
**File**: `benchmark_test.go`
**Changes**: Add benchmarks that iterate over payload and batch sizes

```go
func BenchmarkProduceVaryingPayloadSize(b *testing.B)
func BenchmarkProduceVaryingBatchSize(b *testing.B)
func BenchmarkProduceCombinations(b *testing.B)
```

**Function Responsibilities**:
- `BenchmarkProduceVaryingPayloadSize`: Test each payload size (100B, 1KB, 10KB, 100KB, 300KB) with fixed batch size
- `BenchmarkProduceVaryingBatchSize`: Test each batch size (1, 10, 100, 500, 1000) with fixed payload size
- `BenchmarkProduceCombinations`: Test all combinations of payload × batch sizes
- Use `b.Run()` for sub-benchmarks to get separate results for each configuration
- Collect custom metrics beyond what `testing.B` provides

**Testing Requirements**:
These are benchmark functions run via `go test -bench=.`

**Test Objectives**:
- Measure how payload size affects throughput (should decrease as size increases)
- Measure how batch size affects throughput (should increase with batching)
- Identify optimal batch size for each payload size
- Measure memory allocations vs payload/batch size

**Context for implementation**:
- Use `b.Run()` for sub-benchmarks: `b.Run(fmt.Sprintf("Payload_%d_Batch_%d", size, batch), func(b *testing.B) {...})`
- Pattern from api_test.go:24-34 for creating produce requests
- Generate items using `GenerateProduceItems()` from Phase 1
- Each sub-benchmark needs its own daemon setup (don't share across sub-benchmarks)

#### 2. Parameterized Lease Benchmarks
**File**: `benchmark_test.go`
**Changes**: Add lease benchmarks with variations

```go
func BenchmarkLeaseVaryingPayloadSize(b *testing.B)
func BenchmarkLeaseVaryingBatchSize(b *testing.B)
```

**Function Responsibilities**:
- `BenchmarkLeaseVaryingPayloadSize`: Pre-populate queue with items of each payload size, measure lease performance
- `BenchmarkLeaseVaryingBatchSize`: Test leasing different batch sizes
- Pre-populate queue before resetting timer
- Measure impact of item size on lease operation (should have minimal impact since lease doesn't copy payloads)

**Testing Requirements**:
Benchmark functions run via `go test -bench=.`

**Test Objectives**:
- Verify lease performance is independent of payload size
- Measure batch size impact on lease throughput
- Identify linear scan overhead (should increase with queue depth)

**Context for implementation**:
- Pre-populate queue using Produce operation before `b.ResetTimer()`
- Pattern from api_test.go:95-127 for produce then lease workflow
- Use same payload/batch size for pre-population and leasing
- Lease operation returns items with payloads - memory impact should be measured

#### 3. Parameterized Complete Benchmarks
**File**: `benchmark_test.go`
**Changes**: Add complete benchmarks with variations

```go
func BenchmarkCompleteVaryingBatchSize(b *testing.B)
```

**Function Responsibilities**:
- `BenchmarkCompleteVaryingBatchSize`: Test completing different batch sizes
- Pre-populate queue, lease items, then measure complete operation
- Measure impact of batch size on complete throughput
- Complete should be independent of payload size (only operates on IDs)

**Testing Requirements**:
Benchmark functions run via `go test -bench=.`

**Test Objectives**:
- Measure batch size impact on complete performance
- Identify O(n×k) cost where n=queue depth, k=batch size
- Verify complete performance degrades with larger batches

**Context for implementation**:
- Pattern from api_test.go:149-189 for produce→lease→complete workflow
- Setup: produce items, lease them, reset timer, complete in loop
- Extract IDs from lease response: `ids := make([]string, len(leaseResp.Items))`
- Pattern from api_test.go:221-224 for ID extraction

#### 4. Results Collection and Storage
**File**: `benchmark_runner.go`
**Changes**: Create new file for benchmark orchestration

```go
package api_test

type BenchmarkRunner struct {
    results []BenchmarkMetrics
}

func NewBenchmarkRunner() *BenchmarkRunner

func (r *BenchmarkRunner) RunProduceBenchmarks() error

func (r *BenchmarkRunner) RunLeaseBenchmarks() error

func (r *BenchmarkRunner) RunCompleteBenchmarks() error

func (r *BenchmarkRunner) SaveResults(outputDir string) error
```

**Function Responsibilities**:
- `BenchmarkRunner`: Orchestrate running benchmarks and collecting results
- `RunProduceBenchmarks`: Execute all produce benchmark variations
- `RunLeaseBenchmarks`: Execute all lease benchmark variations
- `RunCompleteBenchmarks`: Execute all complete benchmark variations
- `SaveResults`: Write results in both text and JSON formats to files
- Accumulate all metrics for final reporting

**Testing Requirements**:
```go
func TestBenchmarkRunnerSaveResults(t *testing.T)
```

**Test Objectives**:
- Verify runner can execute benchmarks and collect metrics
- Verify results are saved to correct files
- Verify both text and JSON outputs are created

**Context for implementation**:
- This is separate from Go's `testing.B` framework - custom harness
- Run each operation multiple times for statistical significance
- Aggregate results across runs
- Output files: `benchmark_results.txt` and `benchmark_results.json`

### Validation Commands

```bash
# Run payload variation benchmarks
go test -bench=BenchmarkProduceVaryingPayloadSize -benchmem -benchtime=10s

# Run batch variation benchmarks
go test -bench=BenchmarkProduceVaryingBatchSize -benchmem -benchtime=10s

# Run combination benchmarks (may take longer)
go test -bench=BenchmarkProduceCombinations -benchmem -benchtime=5s

# Verify results show expected trends
cat benchmark_results.txt | grep "Payload_300KB"  # Should show lower throughput
cat benchmark_results.txt | grep "Batch_1000"    # Should show higher throughput
```

---

## Phase 3: Concurrency and Queue Depth Testing

### Overview
Add benchmarks that simulate concurrent clients and test performance with varying queue depths to identify mutex contention and scalability limits.

### Changes Required

#### 1. Concurrent Client Simulation
**File**: `benchmark_concurrent.go`
**Changes**: Create new file for concurrency benchmarks

```go
package api_test

type ConcurrentBenchmark struct {
    daemon      *api.Daemon
    clients     []api.ClientInterface
    concurrency int
}

func NewConcurrentBenchmark(concurrency int) (*ConcurrentBenchmark, error)

func (cb *ConcurrentBenchmark) RunConcurrentProduce(payloadSize PayloadSize, batchSize, iterations int) BenchmarkMetrics

func (cb *ConcurrentBenchmark) RunConcurrentLease(batchSize, iterations int) BenchmarkMetrics

func (cb *ConcurrentBenchmark) RunConcurrentComplete(batchSize, iterations int) BenchmarkMetrics

func (cb *ConcurrentBenchmark) Shutdown() error
```

**Function Responsibilities**:
- `ConcurrentBenchmark`: Structure holding daemon and multiple client connections
- `NewConcurrentBenchmark`: Create daemon and N client instances (N from runtime.NumCPU())
- `RunConcurrentProduce`: Launch N goroutines, each producing items concurrently
- `RunConcurrentLease`: Launch N goroutines, each leasing items concurrently
- `RunConcurrentComplete`: Launch N goroutines, each completing items concurrently
- Use `sync.WaitGroup` to coordinate goroutines
- Collect per-goroutine latencies and aggregate
- Measure contention effects via latency variance

**Testing Requirements**:
```go
func TestConcurrentBenchmarkSetup(t *testing.T)
func TestConcurrentProduceCorrectness(t *testing.T)
```

**Test Objectives**:
- Verify concurrent benchmark can spawn multiple clients
- Verify all goroutines complete successfully
- Verify metrics aggregation is correct
- Verify total item count matches expected (concurrency × iterations × batch)

**Context for implementation**:
- Create daemon once, then create separate client instances for each goroutine
- **IMPORTANT**: Cannot use `d.Client()` for multiple clients - it caches and returns same instance (daemon.go:107-108)
- **Correct pattern for multiple clients**:
  ```go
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
  ```
- Each goroutine uses its own client from the clients slice
- Use `sync.WaitGroup` for coordination
- Use separate `MetricsCollector` per goroutine to avoid race conditions
- Aggregate collectors sequentially after `wg.Wait()` (see Concurrent Metrics Safety below)

**Concurrent Metrics Collection Safety**:
```go
// UNSAFE - multiple goroutines writing to same collector
var collector MetricsCollector
for i := 0; i < concurrency; i++ {
    go func() {
        collector.RecordLatency(...)  // RACE CONDITION!
    }()
}

// SAFE - each goroutine has its own collector
collectors := make([]*MetricsCollector, concurrency)
for i := 0; i < concurrency; i++ {
    collectors[i] = NewMetricsCollector()
    go func(c *MetricsCollector) {
        c.RecordLatency(...)  // Safe - no sharing
    }(collectors[i])
}
wg.Wait()
// Aggregate sequentially after all goroutines complete
allLatencies := []int64{}
for _, c := range collectors {
    allLatencies = append(allLatencies, c.latencies...)
}
```

#### 2. Queue Depth Variation Benchmarks
**File**: `benchmark_queuedepth.go`
**Changes**: Create new file for queue depth testing

```go
package api_test

type QueueDepthBenchmark struct {
    daemon *api.Daemon
    client api.ClientInterface
}

func NewQueueDepthBenchmark() (*QueueDepthBenchmark, error)

func (qb *QueueDepthBenchmark) PrepopulateQueue(itemCount int, payloadSize PayloadSize) error

func (qb *QueueDepthBenchmark) BenchmarkLeaseWithDepth(depth int, batchSize int) BenchmarkMetrics

func (qb *QueueDepthBenchmark) BenchmarkCompleteWithDepth(depth int, batchSize int) BenchmarkMetrics

func (qb *QueueDepthBenchmark) Shutdown() error
```

**Function Responsibilities**:
- `QueueDepthBenchmark`: Structure for testing with pre-populated queues
- `PrepopulateQueue`: Produce N items before benchmark starts
- `BenchmarkLeaseWithDepth`: Measure lease performance with queue containing N items
- `BenchmarkCompleteWithDepth`: Measure complete performance with queue containing N items
- Test depths: 0 (empty), 10,000, 100,000 items
- Demonstrate O(n) linear scan impact on Lease operation

**Testing Requirements**:
```go
func TestPrepopulateQueue(t *testing.T)
func TestLeaseWithDepthCorrectness(t *testing.T)
```

**Test Objectives**:
- Verify prepopulation creates correct number of items
- Verify lease performance degrades linearly with queue depth
- Verify complete performance degrades with queue depth (due to findID)
- Measure impact on P99 latency as depth increases

**Context for implementation**:
- Use large batch sizes for prepopulation to speed up setup
- Don't count prepopulation time in benchmark metrics
- Lease from queue with depth N, measure time for linear scan
- Expected: Lease time ∝ queue depth (demonstrates O(n) scan)
- Reference memory.go:69-92 for lease scan implementation

**Memory Constraints Warning**:
- 100k items × 300KB payloads = ~30GB RAM required
- Systems with < 64GB RAM should limit combinations:
  - Use 10k depth max with 300KB payloads
  - Skip (300KB payload, 100k depth, high concurrency) combinations
- Add memory monitoring: call `runtime.ReadMemStats()` before/after prepopulation
- Consider implementing depth limits based on available memory:
  ```go
  maxDepth := 100_000
  if availableMemoryGB < 64 && payloadSize >= Payload100KB {
      maxDepth = 10_000
  }
  ```
- Log warning if prepopulation would exceed 50% of available system memory

#### 3. Concurrent + Queue Depth Combination
**File**: `benchmark_stress.go`
**Changes**: Create new file for stress testing

```go
package api_test

func RunStressBenchmark(concurrency, queueDepth int, payloadSize PayloadSize, batchSize int) []BenchmarkMetrics

func BenchmarkStressTest(b *testing.B)
```

**Function Responsibilities**:
- `RunStressBenchmark`: Combine concurrent clients with deep queue for maximum stress
- `BenchmarkStressTest`: Go benchmark that tests various stress scenarios
- Demonstrate mutex contention under realistic load
- Measure maximum sustainable throughput
- Identify breaking points (where latency becomes unacceptable)

**Testing Requirements**:
Benchmark function run via `go test -bench=BenchmarkStressTest`

**Test Objectives**:
- Measure system behavior under maximum load
- Identify contention bottlenecks (mutex wait time)
- Measure throughput degradation with concurrency
- Verify system remains stable under stress

**Context for implementation**:
- Combine techniques from concurrent and queue depth benchmarks
- Use runtime.NumCPU() for max concurrency
- Test queue depths: 10k, 100k items
- Expected result: throughput plateaus or decreases due to mutex serialization
- Reference memory.go:34-35 for mutex bottleneck

#### 4. Concurrency Scaling Analysis
**File**: `benchmark_concurrent.go`
**Changes**: Add analysis functions

```go
func BenchmarkConcurrencyScaling(b *testing.B)
```

**Function Responsibilities**:
- `BenchmarkConcurrencyScaling`: Test concurrency from 1 to runtime.NumCPU()
- Measure throughput at each concurrency level
- Demonstrate lack of scaling due to mutex serialization
- Generate data for "scaling" graph (throughput vs concurrency)

**Testing Requirements**:
Benchmark function run via `go test -bench=BenchmarkConcurrencyScaling`

**Test Objectives**:
- Show throughput should plateau (not scale linearly) due to mutex
- Measure latency increase with concurrency
- Demonstrate serialization bottleneck
- Provide data for identifying optimal concurrency level

**Context for implementation**:
- Start at concurrency=1, double until runtime.NumCPU()
- Use fixed payload and batch size
- Measure ops/sec at each level
- Expected: throughput increases initially, then plateaus
- This demonstrates the mutex contention described in research

### Validation Commands

```bash
# Run concurrency benchmarks
go test -bench=BenchmarkConcurrent -benchmem -benchtime=10s

# Run queue depth benchmarks
go test -bench=BenchmarkLeaseWithDepth -benchmem -benchtime=10s

# Run stress test (may take significant time)
go test -bench=BenchmarkStressTest -benchmem -benchtime=30s -timeout=60m

# Run concurrency scaling analysis
go test -bench=BenchmarkConcurrencyScaling -benchmem -benchtime=10s

# Check that results show expected degradation
cat benchmark_results.txt | grep "Depth_100000"  # Should show slower performance
cat benchmark_results.txt | grep "Concurrency"    # Should show contention effects
```

---

## Phase 4: Complete Workflow and Final Integration

### Overview
Implement end-to-end workflow benchmarks (Produce→Lease→Complete) and integrate everything with the Makefile for easy execution.

### Changes Required

#### 1. Workflow Benchmarks
**File**: `benchmark_workflow.go`
**Changes**: Create new file for end-to-end workflows

```go
package api_test

type WorkflowBenchmark struct {
    daemon *api.Daemon
    client api.ClientInterface
}

func NewWorkflowBenchmark() (*WorkflowBenchmark, error)

func (wb *WorkflowBenchmark) RunCompleteWorkflow(payloadSize PayloadSize, batchSize, iterations int) BenchmarkMetrics

func (wb *WorkflowBenchmark) RunConcurrentWorkflow(concurrency int, payloadSize PayloadSize, batchSize, iterations int) BenchmarkMetrics

func (wb *WorkflowBenchmark) Shutdown() error
```

**Function Responsibilities**:
- `WorkflowBenchmark`: Structure for end-to-end testing
- `RunCompleteWorkflow`: Execute Produce→Lease→Complete cycle and measure total latency
- `RunConcurrentWorkflow`: Run workflows from N concurrent clients
- Measure latency breakdown: produce time, lease time, complete time
- Calculate end-to-end throughput (items processed per second)
- Track total latency from produce to complete

**Testing Requirements**:
```go
func TestWorkflowCorrectness(t *testing.T)
func BenchmarkCompleteWorkflow(b *testing.B)
```

**Test Objectives**:
- Verify workflow completes successfully (items produced, leased, completed)
- Measure end-to-end latency for single item through system
- Measure throughput for continuous workflow processing
- Break down latency by operation (produce%, lease%, complete%)

**Context for implementation**:
- Pattern from api_test.go:191-245 for full workflow
- Sequence: Produce → Lease → Complete → verify empty
- Measure each phase separately for breakdown
- Total latency = produce + lease + complete
- Use same batch size for all operations

#### 2. Latency Breakdown Collection
**File**: `benchmark_workflow.go`
**Changes**: Add detailed latency tracking

```go
type WorkflowLatency struct {
    ProduceNs  int64
    LeaseNs    int64
    CompleteNs int64
    TotalNs    int64
}

func (wl *WorkflowLatency) CalculateBreakdown() (producePercent, leasePercent, completePercent float64)
```

**Function Responsibilities**:
- `WorkflowLatency`: Track latency for each phase of workflow
- `CalculateBreakdown`: Compute percentage of total time spent in each operation
- Track min/max/avg for each operation type across iterations
- Identify which operation dominates latency

**Testing Requirements**:
```go
func TestWorkflowLatencyBreakdown(t *testing.T)
```

**Test Objectives**:
- Verify latency tracking is accurate
- Verify breakdown percentages sum to 100%
- Verify expected operation ordering (Complete should be slowest with large batches)

**Context for implementation**:
- Use `time.Now()` before each operation, `time.Since()` after
- Store latencies in WorkflowLatency struct
- Aggregate across iterations for statistics
- Expected breakdown will vary by batch size and queue depth

#### 3. Makefile Integration
**File**: `Makefile`
**Changes**: Add benchmark targets

```makefile
.PHONY: benchmark benchmark-quick benchmark-clean

benchmark:
	@echo "Running comprehensive benchmark suite..."
	@mkdir -p benchmark_results
	go test -bench=. -benchmem -benchtime=30s -timeout=120m ./... | tee benchmark_results/benchmark.log
	@echo "Results saved to benchmark_results/"

benchmark-quick:
	@echo "Running quick benchmark suite..."
	@mkdir -p benchmark_results
	go test -bench=BenchmarkQueue -benchmem -benchtime=5s ./... | tee benchmark_results/benchmark_quick.log

benchmark-clean:
	rm -rf benchmark_results/
```

**Function Responsibilities**:
- `make benchmark`: Run full benchmark suite with extended time
- `make benchmark-quick`: Run abbreviated benchmarks for development
- `make benchmark-clean`: Remove benchmark output files
- Save outputs to `benchmark_results/` directory
- Use `tee` to show output and save to file

**Context for implementation**:
- Add to existing Makefile (Makefile:1-32)
- Follow existing patterns (.PHONY declarations, echo statements)
- Timeout set to 120m for long-running stress tests
- Quick version uses 5s benchtime for fast iteration

#### 4. Main Benchmark Orchestrator
**File**: `benchmark_main_test.go`
**Changes**: Create main test that runs all benchmarks and saves results

```go
package api_test

func TestRunAllBenchmarks(t *testing.T)
```

**Function Responsibilities**:
- `TestRunAllBenchmarks`: Entry point that orchestrates all benchmarks
- Create BenchmarkRunner
- Execute all benchmark phases in sequence
- Aggregate all results
- Save outputs in text, JSON, and CSV formats
- Print summary statistics to stdout
- Can be run with `go test -v -run=TestRunAllBenchmarks`

**Testing Requirements**:
This is the main orchestration test, run via `go test -v -run=TestRunAllBenchmarks`

**Test Objectives**:
- Execute complete benchmark suite
- Generate all output files
- Verify no errors during execution
- Provide summary of findings

**Context for implementation**:
- Use `testing.T` for orchestration (not `testing.B`)
- Call benchmark functions directly (not via testing framework)
- Aggregate results from all phases
- Write to `benchmark_results.txt`, `benchmark_results.json`, `benchmark_results.csv`
- Print summary table to stdout for immediate feedback

#### 5. Results Summary and Analysis
**File**: `benchmark_output.go`
**Changes**: Add summary generation

```go
func GenerateSummary(results []BenchmarkMetrics) string

func PrintSummary(results []BenchmarkMetrics)
```

**Function Responsibilities**:
- `GenerateSummary`: Create text summary with key findings
- `PrintSummary`: Output summary to stdout
- Include: max throughput, bottleneck operations, scaling characteristics
- Provide recommendations based on results
- Highlight unexpected findings

**Testing Requirements**:
```go
func TestGenerateSummary(t *testing.T)
```

**Test Objectives**:
- Verify summary includes all key metrics
- Verify formatting is readable
- Verify identifies correct bottlenecks

**Context for implementation**:
- Find max throughput across all configurations
- Identify which operation is slowest
- Note concurrency scaling characteristics
- Format as markdown for easy reading

### Validation Commands

```bash
# Run complete workflow benchmarks
go test -bench=BenchmarkCompleteWorkflow -benchmem -benchtime=30s

# Run main benchmark orchestrator
go test -v -run=TestRunAllBenchmarks -timeout=120m

# Use Makefile targets
make benchmark          # Full suite
make benchmark-quick    # Quick development iteration

# Verify outputs exist and are valid
ls -lh benchmark_results/
cat benchmark_results/benchmark_results.txt
python3 -c "import json; json.load(open('benchmark_results/benchmark_results.json'))"
head benchmark_results/benchmark_results.csv

# Load in Jupyter notebook
jupyter notebook
# In notebook: pd.read_json('benchmark_results/benchmark_results.json')
```

---

## Additional Context

### Performance Expectations Based on Research

From the storage analysis (internal/store/memory.go):

1. **Mutex Serialization**: All operations serialize on single mutex - expect throughput to plateau with concurrency
2. **Lease O(n) Scan**: Lease performance degrades linearly with queue depth (lines 69-92)
3. **Complete O(n×k) Cost**: Complete with batch k items on queue of n items requires n×k comparisons (lines 96-132)
4. **No Scaling**: Throughput should NOT scale linearly with CPU count due to mutex

### Expected Benchmark Findings

1. **Payload Size Impact**:
   - Produce: Throughput decreases with larger payloads (serialization cost)
   - Lease: Minimal impact (doesn't process payload)
   - Complete: No impact (only operates on IDs)

2. **Batch Size Impact**:
   - All operations: Higher batches = higher throughput (amortize fixed costs)
   - Complete: Large batches show O(n×k) degradation

3. **Concurrency Impact**:
   - Throughput plateaus around 1-2 concurrent clients
   - Higher concurrency increases latency variance (queuing)
   - No benefit beyond mutex serialization point

4. **Queue Depth Impact**:
   - Lease: Linear degradation (O(n) scan demonstrated)
   - Complete: Worse with depth (O(n) search per item)
   - Produce: Minimal impact (append is O(1) amortized)

### File Organization

```
querator-fast/
├── benchmark_data.go           # Phase 1: Data generation
├── benchmark_metrics.go        # Phase 1: Metrics collection
├── benchmark_output.go         # Phase 1 & 4: Output formatting
├── benchmark_test.go          # Phase 1 & 2: Basic benchmarks
├── benchmark_runner.go        # Phase 2: Orchestration
├── benchmark_concurrent.go    # Phase 3: Concurrency tests
├── benchmark_queuedepth.go    # Phase 3: Queue depth tests
├── benchmark_stress.go        # Phase 3: Stress tests
├── benchmark_workflow.go      # Phase 4: End-to-end workflows
├── benchmark_main_test.go     # Phase 4: Main orchestrator
├── Makefile                   # Updated with benchmark targets
└── benchmark_results/         # Output directory
    ├── benchmark.log
    ├── benchmark_results.txt
    ├── benchmark_results.json
    └── benchmark_results.csv
```

### Dependencies

No new external dependencies required - all functionality uses:
- Standard library: `testing`, `time`, `runtime`, `encoding/json`, `encoding/csv`, `text/tabwriter`, `sort`
- Existing project dependencies: `github.com/stretchr/testify` for tests
- Existing API: `api.SpawnDaemon`, `api.Client`, protobuf messages

### Testing Strategy

1. **Phase 1**: Test data generation and metrics collection in isolation
2. **Phase 2**: Verify benchmark variations produce expected trends
3. **Phase 3**: Confirm concurrency and depth tests show expected degradation
4. **Phase 4**: Validate end-to-end workflow and output generation

Each phase builds on previous phases, allowing for incremental testing and validation.
