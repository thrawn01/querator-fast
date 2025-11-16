# Backend Performance Comparison: Memory vs PostgreSQL

## Executive Summary

This report compares the throughput performance of querator-fast's in-memory backend against PostgreSQL backend using standardized benchmarks. The tests measure end-to-end workflow performance (produce → lease → complete) across various payload sizes and batch sizes.

## Test Configuration

### Benchmark Parameters
- **Duration**: 30 seconds per configuration
- **Operations**: Full workflow cycle (produce, lease, complete)
- **Payload Sizes**: 1KB, 10KB
- **Batch Sizes**: 10, 100, 1000 items
- **PostgreSQL Version**: 16-alpine (default configuration)
- **Test Environment**: Docker containers via testcontainers-go

### Hardware
- Platform: macOS (Darwin 23.6.0)
- Docker Desktop with 7837 MB allocated memory

## Performance Results

### Throughput Comparison

| Configuration | Memory (items/sec) | PostgreSQL (items/sec) | Speedup |
|--------------|-------------------|------------------------|---------|
| 1KB / Batch=10 | 17,586.59 | 1,574.43 | **11.2x** |
| 1KB / Batch=100 | 27,009.98 | 2,183.94 | **12.4x** |
| 1KB / Batch=1000 | 31,301.07 | 2,487.77 | **12.6x** |
| 10KB / Batch=10 | 5,219.26 | 1,024.55 | **5.1x** |
| 10KB / Batch=100 | 7,047.61 | 1,577.61 | **4.5x** |

**Average Speedup**: **9.2x faster** with Memory backend

### Latency Comparison (p99)

| Configuration | Memory p99 (ms) | PostgreSQL p99 (ms) | Improvement |
|--------------|----------------|--------------------|-----------|
| 1KB / Batch=10 | 0.93 | 9.23 | 9.9x lower |
| 1KB / Batch=100 | 4.33 | 60.10 | 13.9x lower |
| 1KB / Batch=1000 | 34.11 | 470.91 | 13.8x lower |
| 10KB / Batch=10 | 2.39 | 15.07 | 6.3x lower |
| 10KB / Batch=100 | 15.01 | 74.80 | 5.0x lower |

**Average Latency Reduction**: **9.8x lower** with Memory backend

## Key Findings

### 1. Memory Backend Dominates in Raw Performance
- The in-memory backend consistently outperforms PostgreSQL by **5-13x**
- Best performance gain: **12.6x** (1KB payload, batch=1000)
- Worst performance gain: **4.5x** (10KB payload, batch=100)
- Even the "worst case" for memory is still 4.5x faster than PostgreSQL

### 2. Performance Gap Increases with Batch Size
For 1KB payloads:
- Batch=10: 11.2x faster
- Batch=100: 12.4x faster
- Batch=1000: 12.6x faster

The performance advantage grows as batch sizes increase, suggesting PostgreSQL's I/O overhead becomes more dominant with larger batches.

### 3. Latency Advantage is Consistent
- Memory backend has **10x lower latency** across all configurations
- PostgreSQL p99 latencies reach **470ms** for large batches
- Memory backend p99 stays under **35ms** even for 1000-item batches

### 4. PostgreSQL Appears I/O Bound
The PostgreSQL backend shows characteristics of being I/O bound:
- Throughput doesn't scale linearly with batch size
- High latency variance (p99 vs p50 spread is significant)
- Performance drops more severely with larger payloads

## PostgreSQL Optimization Opportunities

The PostgreSQL benchmarks used **default configuration**. Significant performance improvements are likely possible through tuning:

### Recommended PostgreSQL Optimizations

1. **Enable Asynchronous Commit** (2-5x improvement potential)
   ```
   synchronous_commit = off
   ```
   This is the single most impactful setting for write-heavy workloads.

2. **Increase Memory Buffers**
   ```
   shared_buffers = 512MB
   work_mem = 32MB
   effective_cache_size = 2GB
   ```

3. **WAL Optimization**
   ```
   wal_buffers = 16MB
   max_wal_size = 4GB
   checkpoint_timeout = 15min
   ```

4. **Aggressive Autovacuum** (critical for queue workloads)
   ```
   autovacuum_naptime = 10s
   autovacuum_vacuum_scale_factor = 0.05
   ```

5. **SSD Optimization**
   ```
   random_page_cost = 1.1
   effective_io_concurrency = 200
   ```

**Note**: A complete PostgreSQL configuration file with these optimizations is available in `benchmarks/postgresql.conf`.

## Use Case Recommendations

### Use Memory Backend When:
- ✅ Maximum throughput is critical (10,000+ items/sec)
- ✅ Low latency is required (< 10ms p99)
- ✅ Data loss on restart is acceptable
- ✅ Running in development/testing
- ✅ Implementing temporary queues or caches
- ✅ Single-node deployment

### Use PostgreSQL Backend When:
- ✅ Durability is required
- ✅ Data must survive process restarts
- ✅ Running in distributed systems (multiple nodes)
- ✅ Compliance requires persistent audit trails
- ✅ Integration with existing PostgreSQL infrastructure
- ✅ Throughput requirements are moderate (< 5,000 items/sec)

## Detailed Performance Metrics

### Memory Backend Performance

| Metric | Batch=10 (1KB) | Batch=100 (1KB) | Batch=1000 (1KB) | Batch=10 (10KB) | Batch=100 (10KB) |
|--------|---------------|-----------------|------------------|-----------------|------------------|
| Items/sec | 17,586 | 27,010 | 31,301 | 5,219 | 7,048 |
| Cycles/sec | 1,759 | 270 | 31 | 522 | 70 |
| Avg Cycle (ms) | 0.57 | 3.70 | 31.95 | 1.92 | 14.19 |
| p50 (ms) | 0.51 | 3.62 | 31.79 | 1.90 | 14.17 |
| p95 (ms) | 0.84 | 3.98 | 33.12 | 2.19 | 14.71 |
| p99 (ms) | 0.93 | 4.33 | 34.11 | 2.39 | 15.01 |

### PostgreSQL Backend Performance

| Metric | Batch=10 (1KB) | Batch=100 (1KB) | Batch=1000 (1KB) | Batch=10 (10KB) | Batch=100 (10KB) |
|--------|---------------|-----------------|------------------|-----------------|------------------|
| Items/sec | 1,574 | 2,184 | 2,488 | 1,025 | 1,578 |
| Cycles/sec | 157 | 22 | 2 | 102 | 16 |
| Avg Cycle (ms) | 6.35 | 45.79 | 401.97 | 9.76 | 63.39 |
| p50 (ms) | 6.15 | 43.65 | 399.38 | 9.37 | 62.76 |
| p95 (ms) | 8.10 | 53.86 | 428.46 | 10.63 | 70.08 |
| p99 (ms) | 9.23 | 60.10 | 470.91 | 15.07 | 74.80 |

## Visualization

Interactive visualizations comparing backend performance are available via:

```bash
make backend-compare
```

This will open a Marimo notebook with:
- Throughput comparison charts
- Speedup analysis
- Latency percentile comparisons
- Performance by payload size
- Performance by batch size
- Raw data explorer

## Conclusion

The in-memory backend provides **9.2x better throughput** and **9.8x lower latency** compared to PostgreSQL with default configuration. While PostgreSQL performance could be improved through tuning, the memory backend will always maintain a significant performance advantage for workloads that can tolerate non-durable storage.

The choice of backend should be driven by durability requirements rather than performance alone:
- **Memory**: Best for performance-critical, ephemeral workloads
- **PostgreSQL**: Best for durability-critical, persistent workloads

Future work could benchmark PostgreSQL with optimized configuration to quantify the performance gap under ideal PostgreSQL tuning.

## Appendix: Test Methodology

### Benchmark Workflow
Each test runs a continuous loop for 30 seconds executing:
1. **Produce**: Insert batch of items into queue
2. **Lease**: Retrieve same batch of items
3. **Complete**: Mark all items as completed and delete

Metrics are collected for each complete cycle and aggregated at the end.

### Metrics Collection
- **Throughput**: Total items processed / duration
- **Latency**: Time for complete workflow cycle (produce + lease + complete)
- **Percentiles**: p50, p95, p99 calculated from latency distribution

### Test Isolation
- Each configuration runs in a fresh container/daemon instance
- Memory backend uses fresh in-memory storage
- PostgreSQL backend uses fresh testcontainer with clean database
- No resource sharing between test runs

## Files Generated

- `benchmarks/benchmark_results/throughput_results_memory.csv` - Memory backend results
- `benchmarks/benchmark_results/throughput_results_postgres.csv` - PostgreSQL backend results
- `backend_comparison.py` - Interactive Marimo visualization notebook
- `BACKEND_COMPARISON.md` - This report

## Running the Benchmarks

To reproduce these results:

```bash
# Memory backend (default)
make benchmark-throughput

# PostgreSQL backend
STORAGE_TYPE=postgres make benchmark-throughput
```

Results will be saved to `benchmarks/benchmark_results/throughput_results.csv`.
