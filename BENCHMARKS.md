# Benchmark Visualization

This project includes comprehensive benchmark visualizations using [marimo](https://marimo.io/).

## Prerequisites

The project uses `uv` for Python dependency management. The required dependencies are already configured in `pyproject.toml`.

## Quick Start

```bash
# Generate benchmark data
make benchmark-data

# Open visualizations
make benchmark-viz

# Or compare with querator (original implementation)
make benchmark-compare
```

## Running Benchmarks

Generate fresh benchmark data by running the benchmark test suite:

```bash
make benchmark-data
```

Or manually:

```bash
go test -v ./benchmarks -run TestRunAllBenchmarks -timeout 30m
```

This will create structured output files in `benchmarks/benchmark_results/`:
- `benchmark_results.csv` - CSV format for data analysis
- `benchmark_results.json` - JSON format with full metrics
- `benchmark_results.txt` - Human-readable summary

## Viewing Visualizations

Launch the marimo notebook to explore interactive visualizations:

```bash
make benchmark-viz
```

Or manually:

```bash
uv run marimo edit benchmark_analysis.py
```

This will open your browser with an interactive notebook containing:

### Performance Overview Dashboard
- Maximum throughput summary across all operations
- Latency percentile distribution (P50, P95, P99)
- Memory allocation statistics
- Comparison of operation types

### Scaling Analysis
- Throughput vs. concurrency (line charts)
- Latency vs. payload size (multi-line charts)
- Batch size impact on ops/sec
- Queue depth effect on performance
- Item throughput analysis

### Operation Comparisons
- Side-by-side comparison of produce, lease, complete, workflow operations
- Memory efficiency vs. throughput scatter plots
- Allocation efficiency analysis
- Performance heatmaps showing payload size vs. batch size

### Interactive Data Explorer
- Filter and explore raw benchmark data
- Multi-select table for detailed analysis

## Benchmark Metrics

The benchmarks capture the following metrics:

**Performance Metrics:**
- `ops_per_sec` - Operations per second (throughput)
- `items_per_sec` - Items processed per second
- `p50_ns`, `p95_ns`, `p99_ns`, `max_ns` - Latency percentiles in nanoseconds

**Memory Metrics:**
- `bytes_per_op` - Bytes allocated per operation
- `allocs_per_op` - Number of allocations per operation

**Configuration Parameters:**
- `operation` - Type: produce, lease, complete, workflow
- `payload_size` - Size of message payload in bytes
- `batch_size` - Number of items per batch
- `concurrency` - Number of concurrent clients
- `queue_depth` - Number of items in queue before operation

## Comparing Implementations (querator vs querator-fast)

To compare performance between the original `querator` and this `querator-fast` implementation:

### 1. Generate Benchmark Data for Both Implementations

```bash
# In querator-fast (this project)
cd /path/to/querator-fast
make benchmark-data

# In querator (original implementation)
cd /path/to/querator
make benchmark-data
```

### 2. Open the Comparison Visualization

```bash
# From querator-fast directory
make benchmark-compare
```

This opens an interactive comparison notebook showing:

**Performance Comparison:**
- Throughput comparison (ops/sec) for each operation type
- P99 latency comparison across payload sizes
- Side-by-side performance metrics

**Speedup Analysis:**
- Speedup factor (querator-fast / querator)
- Percentage improvement by operation
- Best and worst case scenarios

**Scaling Comparisons:**
- Batch size scaling for both implementations
- Payload size impact comparison
- Concurrency scaling differences

**Latency Distribution:**
- Percentile comparisons (P50, P95, P99)
- Per-operation latency analysis

**Memory Efficiency:**
- Memory usage comparison (bytes/op, allocations/op)
- Memory vs throughput tradeoffs

### Implementation Notes

The comparison benchmark suite:
- Uses identical test scenarios (payload sizes, batch sizes, iterations)
- Runs the same operations (produce, lease, complete, workflow)
- Outputs to the same CSV format for direct comparison
- The original `querator` implementation is in `../querator` (relative to this project)

Both implementations use the same benchmark infrastructure, ensuring fair and accurate comparisons.

## Regenerating Benchmark Data

To run benchmarks with different configurations, modify the benchmark runner in `benchmarks/benchmark_runner_test.go` and re-run the test suite. The marimo notebook will automatically pick up the new data on refresh.

## Exporting Visualizations

Marimo notebooks can be:
- Exported as standalone HTML files
- Run as web applications
- Converted to Python scripts

See the [marimo documentation](https://docs.marimo.io/) for more details.
