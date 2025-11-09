# Querator-Fast Benchmarks

This directory contains comprehensive benchmarks for measuring querator-fast performance.

## Available Benchmarks

### 1. Single-Client Throughput Benchmark

Measures sustained end-to-end throughput with a single client.

```bash
make benchmark-throughput
```

**Duration**: ~2.5 minutes
**Output**: `benchmark_results/throughput_results.csv`

**Tests**:
- Payload sizes: 1KB, 10KB
- Batch sizes: 10, 100, 1000
- Duration: 30 seconds per configuration

### 2. Concurrent Client Throughput Benchmark

Measures throughput scaling with multiple concurrent clients and partition configurations.

#### Quick Mode (Development/Iteration)
```bash
make benchmark-concurrent-quick
```

**Duration**: ~15 minutes
**Configurations**: 24 (3 concurrency × 2 partitions × 2 payloads × 2 batches)
- Concurrency: 1, 8, 32 clients
- Partitions: 1, 8
- Payloads: 1KB, 10KB
- Batches: 100, 1000

#### Standard Mode (Default)
```bash
make benchmark-concurrent
```

**Duration**: ~45 minutes
**Configurations**: 48 (4 concurrency × 3 partitions × 2 payloads × 2 batches)
- Concurrency: 1, 4, 8, 16 clients
- Partitions: 1, 4, 8
- Payloads: 1KB, 10KB
- Batches: 100, 1000

#### Full Mode (Comprehensive Baseline)
```bash
make benchmark-concurrent-full
```

**Duration**: ~2-3 hours
**Configurations**: 120 (5 concurrency × 4 partitions × 2 payloads × 3 batches)
- Concurrency: 1, 4, 8, 16, 32 clients
- Partitions: 1, 4, 8, 16
- Payloads: 1KB, 10KB
- Batches: 10, 100, 1000

**Output**: `benchmark_results/concurrent_throughput_results.csv`

## Visualization

### Concurrent Benchmark Analysis
```bash
make benchmark-concurrent-viz
```

Opens an interactive marimo notebook with:
- Throughput scaling charts
- Speedup analysis (vs single client)
- Latency impact visualization
- Batch size comparison
- Per-client efficiency metrics
- Saturation point detection

### Standard Benchmark Analysis
```bash
make benchmark-viz
```

### Querator vs Querator-Fast Comparison
```bash
make benchmark-compare
```

## CSV Output Formats

### Throughput Results
```csv
payload_size_bytes,batch_size,total_items,duration_sec,items_per_sec,cycles_per_sec,avg_cycle_ms,p50_cycle_ms,p95_cycle_ms,p99_cycle_ms
```

### Concurrent Throughput Results
```csv
partitions,concurrency,payload_size_bytes,batch_size,total_items,duration_sec,items_per_sec,cycles_per_sec,avg_cycle_ms,p50_cycle_ms,p95_cycle_ms,p99_cycle_ms,clients_per_partition
```

## Benchmark Workflow

### For Quick Iteration
1. Run quick benchmark: `make benchmark-concurrent-quick`
2. Analyze results: `make benchmark-concurrent-viz`
3. Make code changes
4. Repeat

### For Establishing Baseline
1. Run full benchmark: `make benchmark-concurrent-full`
2. Save results with timestamp: `cp benchmark_results/concurrent_throughput_results.csv benchmark_results/baseline_YYYY-MM-DD.csv`
3. Document baseline in git
4. Use for future comparisons

### For Measuring Improvements
1. Run standard benchmark before changes
2. Make optimizations
3. Run standard benchmark after changes
4. Compare CSVs to quantify improvement

## Key Metrics

- **items_per_sec**: Total items processed per second (primary throughput metric)
- **cycles_per_sec**: Complete workflow cycles per second
- **avg_cycle_ms**: Average latency for produce → lease → complete cycle
- **p50_cycle_ms**: Median cycle latency
- **p95_cycle_ms**: 95th percentile cycle latency
- **p99_cycle_ms**: 99th percentile cycle latency (tail latency)
- **clients_per_partition**: Ratio of concurrent clients to partitions

## Understanding Results

### Throughput Scaling
- **Linear scaling**: throughput increases proportionally with clients
- **Sub-linear scaling**: throughput increases but with diminishing returns
- **Saturation**: adding more clients provides < 10% improvement

### Latency Patterns
- **P99 latency**: Key metric for user experience (tail latency)
- Watch for latency degradation as concurrency increases
- Compare latency vs throughput tradeoffs

### Efficiency Metrics
- **Items/sec per client**: Measures per-client efficiency
- Declining efficiency indicates contention or saturation
- Helps identify optimal client count

## Current Limitations

**Note**: The `partitions` parameter is tracked but not functional in the current querator-fast implementation. Queues are auto-created with default settings. Once partition configuration is implemented, these benchmarks will automatically measure partition scaling effects.

## Tips

- **Quick iterations**: Use `benchmark-concurrent-quick` during development
- **CI/regression testing**: Use `benchmark-concurrent` (standard mode)
- **Comprehensive analysis**: Use `benchmark-concurrent-full` for quarterly baseline updates
- **Clean results directory**: `make benchmark-clean` to start fresh
- **Save important baselines**: Copy CSV files with meaningful names before overwriting

## Example Workflow

```bash
# Initial baseline
make benchmark-concurrent-full
cp benchmark_results/concurrent_throughput_results.csv benchmark_results/baseline_v1.0.csv
git add benchmark_results/baseline_v1.0.csv
git commit -m "Add v1.0 performance baseline"

# Development iteration
make benchmark-concurrent-quick
make benchmark-concurrent-viz
# ... make code changes ...
make benchmark-concurrent-quick
make benchmark-concurrent-viz
# Compare improvements

# Pre-release validation
make benchmark-concurrent
# Verify no regression vs baseline
```
