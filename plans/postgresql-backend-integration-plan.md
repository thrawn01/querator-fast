# PostgreSQL Backend Integration for querator-fast

## Overview

Integrate the PostgreSQL storage backend from `../querator` into `querator-fast` to enable benchmarking and testing against both in-memory and PostgreSQL storage backends. The integration will use environment variable configuration to easily switch between backends.

## Current State Analysis

### querator-fast (this project)
- **Storage Backend**: Memory-only implementation (`internal/store/memory.go`)
- **Benchmarks**: Comprehensive suite in `benchmarks/` directory, but only runs against memory backend
- **Configuration**: Hardcoded to memory backend in `service.go:31-34`
- **Testing**: No multi-backend test infrastructure

### querator (../querator) - Source Implementation
- **PostgreSQL Backend**: Complete implementation in `internal/store/postgres.go` (1618 lines)
- **Features**:
  - Global connection pool management with reference counting
  - pgx.Batch optimizations for multi-item operations
  - Transactions with FOR UPDATE SKIP LOCKED for lease operations
  - Cursor-based pagination in scan methods
  - Testcontainers integration for testing
- **Implementation Plan**: Well-documented in `plans/postgresql-storage-implementation.md`

### Key Differences to Handle
1. **Package structure**: querator uses `github.com/kapetan-io/querator`, querator-fast uses `github.com/kapetan-io/querator-fast`
2. **Dependencies**: querator uses `github.com/duh-rpc/duh-go`, querator-fast uses `github.com/duh-rpc/duh.go`
3. **Types package**: Need to ensure type compatibility between projects

## Desired End State

After implementation:

1. **PostgreSQL Backend Available**:
   - Full PostgreSQL implementation in `internal/store/postgres.go`
   - Same interface compatibility as memory backend
   - Production-ready connection management

2. **Environment Variable Configuration**:
   ```bash
   # Run with memory backend (default)
   make benchmark

   # Run with PostgreSQL backend
   STORAGE_TYPE=postgres make benchmark
   POSTGRES_DSN="postgres://user:pass@localhost:5432/querator_test" make benchmark
   ```

3. **Benchmarks Work with Both Backends**:
   - All existing benchmarks run against both memory and PostgreSQL
   - Easy comparison between backends
   - Results include backend name in output

4. **Testing Infrastructure**:
   - Testcontainers automatically start PostgreSQL for tests
   - Functional tests validate both backends
   - Docker required for PostgreSQL tests (graceful skip if unavailable)

### Verification Criteria

```bash
# Run benchmarks with memory backend
STORAGE_TYPE=memory make benchmark

# Run benchmarks with PostgreSQL backend
STORAGE_TYPE=postgres make benchmark

# Run functional tests against both backends
go test ./... -v

# Verify PostgreSQL backend produces valid results
STORAGE_TYPE=postgres go test -v -run=TestBasicWorkflow ./benchmarks/
```

## What We're NOT Doing

To maintain focus:

1. **Not optimizing PostgreSQL implementation** - using proven implementation from ../querator as-is
2. **Not creating new benchmarks** - focusing on running existing benchmarks against both backends
3. **Not implementing other backends** - only memory and PostgreSQL
4. **Not changing benchmark metrics** - keeping existing measurement infrastructure
5. **Not modifying service API** - only internal storage configuration changes
6. **Not creating visual comparison tools** - output data can be analyzed externally

## Implementation Approach

### Strategy

1. **Direct port with minimal changes** - Copy PostgreSQL implementation, adapt import paths only
2. **Environment variable driven** - Simple `STORAGE_TYPE=memory|postgres` flag
3. **Backward compatible** - Memory remains default, PostgreSQL opt-in
4. **Testcontainers for testing** - Automatic PostgreSQL container management

### Key Design Decisions

1. **Configuration Pattern**: Environment variables over config files
   - `STORAGE_TYPE`: Backend selection ("memory" or "postgres")
   - `POSTGRES_DSN`: Connection string (optional, has test default)
   - `POSTGRES_MAX_CONNS`: Pool size (optional, calculated default)

2. **Backward Compatibility**: Memory backend remains default
   - No environment variables = memory backend (current behavior)
   - Existing code continues to work unchanged

3. **Test Isolation**: Each test gets fresh PostgreSQL container
   - Testcontainers handles lifecycle
   - Parallel test execution supported
   - Automatic cleanup

4. **Makefile Integration**: New targets for backend-specific runs
   ```makefile
   make benchmark              # Memory (default)
   make benchmark-postgres     # PostgreSQL
   make benchmark-both         # Both backends sequentially
   ```

---

## Phase 1: PostgreSQL Backend Implementation

### Overview
Port the complete PostgreSQL implementation from `../querator` to `querator-fast` with necessary import path adaptations.

### Changes Required

#### 1. Add PostgreSQL Dependencies
**File**: `go.mod`
**Changes**: Add pgx and testcontainers dependencies

```bash
# Use latest compatible versions
go get github.com/jackc/pgx/v5
go get github.com/jackc/pgx/v5/pgxpool
go get github.com/testcontainers/testcontainers-go
go get github.com/testcontainers/testcontainers-go/modules/postgres
```

**Testing Requirements**: Verify dependencies install correctly
```bash
go mod tidy
go mod verify
go build ./...
```

**Context for implementation**:
- Use querator-fast Go version (1.24.7)
- Use latest compatible versions of dependencies (not exact versions from querator)
- Testcontainers is test-only dependency
- Verify compatibility after install by building entire project

#### 2. Copy PostgreSQL Implementation
**File**: `internal/store/postgres.go` (new file)
**Changes**: Copy from `../querator/internal/store/postgres.go` with import path updates

**Port Strategy**:
1. Copy entire file (1619 lines)
2. Update import paths:
   - `github.com/kapetan-io/querator/internal/types` → `github.com/kapetan-io/querator-fast/internal/types`
   - `github.com/kapetan-io/querator/transport` → `github.com/kapetan-io/querator-fast/transport`
3. Keep all implementation logic unchanged
4. Verify type compatibility

**Key Components to Verify**:
- Global pool manager (lines 30-103)
- PostgresConfig (lines 109-163)
- PostgresQueues (lines 169-451)
- PostgresPartitionStore (lines 457-476)
- PostgresPartition (lines 481-1619)

**Testing Requirements**: Unit tests for PostgreSQL types
```go
// In internal/store/postgres_test.go
package store_test  // Functional testing package per CLAUDE.md

func TestPostgresConfigPing(t *testing.T)
func TestHashQueueName(t *testing.T)
func TestTableName(t *testing.T)
```

**Test Objectives**:
- Verify configuration validation (uses testcontainers for real PostgreSQL)
- Verify hash function produces deterministic results
- Verify table naming is SQL-safe
- Skip tests when Docker unavailable or in short mode

**Context for implementation**:
- Reference implementation: ../querator/internal/store/postgres.go
- Implementation plan: ../querator/plans/postgresql-storage-implementation.md
- Must maintain lazy initialization pattern (per querator's design)
- Must maintain connection pool sharing across Queues and Partitions
- Use `package store_test` for functional testing (CLAUDE.md requirement)
- Use testcontainers for PostgreSQL tests (skip if Docker unavailable)

#### 3. Verify Type Compatibility
**File**: `internal/types/items.go`, `internal/types/partition.go`, `internal/types/requests.go`
**Changes**: Ensure types match between projects

**Type Verification Checklist**:
- [x] `types.Item` has all required fields
- [x] `types.QueueInfo` structure matches
- [x] `types.PartitionInfo` structure matches
- [x] `types.ProduceBatch`, `types.LeaseBatch` exist
- [x] `types.CompleteRequest`, `types.RetryRequest` exist
- [x] `types.Action` and action constants exist
- [x] `transport.NewInvalidOption`, `transport.NewConflict` exist

**Testing Requirements**:
```go
func TestTypeCompatibility(t *testing.T)
```

**Test Objectives**:
- Verify all types used by PostgreSQL implementation exist
- Verify field types and tags match expectations
- Catch any structural differences early

**Context for implementation**:
- Compare internal/types/ in both projects
- If differences found, adapt postgres.go accordingly
- Document any type translation needed

### Validation Commands

```bash
# Verify dependencies
go mod tidy
go mod verify
go build ./...

# Verify PostgreSQL types compile
go build ./internal/store/postgres.go

# Run PostgreSQL unit tests
go test ./internal/store/postgres_test.go -v

# Verify no import conflicts
go list -f '{{.ImportPath}}: {{.Imports}}' ./internal/store/
```

---

## Phase 2: Configuration Infrastructure

### Overview
Implement environment variable-based configuration system to select storage backends dynamically.

### Changes Required

#### 1. Storage Configuration Package
**File**: `internal/store/config.go` (new file)
**Changes**: Create configuration system for backend selection

```go
package store

type BackendType string

const (
    BackendMemory   BackendType = "memory"
    BackendPostgres BackendType = "postgres"
)

type StorageConfig struct {
    Backend  BackendType
    Postgres PostgresConfig
}

func LoadStorageConfigFromEnv() StorageConfig

func (c StorageConfig) CreateQueues(log *slog.Logger) (Queues, error)

func (c StorageConfig) CreatePartitionStore(log *slog.Logger) (PartitionStore, error)
```

**Function Responsibilities**:
- `LoadStorageConfigFromEnv`: Read environment variables and populate config
  - `STORAGE_TYPE`: Backend selection (default: "memory")
  - `POSTGRES_DSN`: Connection string (default: test DSN for development)
  - `POSTGRES_MAX_CONNS`: Pool size (default: calculated from CPU count)
- `CreateQueues`: Factory method to instantiate correct Queues implementation
- `CreatePartitionStore`: Factory method to instantiate correct PartitionStore implementation
- Validate configuration and return errors for invalid combinations

**Environment Variable Defaults**:
```go
const (
    defaultStorageType = "memory"
    defaultPostgresDSN = "postgres://postgres:postgres@localhost:5432/querator_test?sslmode=disable"
    defaultMaxConns    = 0  // Let pgxpool calculate based on CPU
)
```

**Testing Requirements**:
```go
func TestLoadStorageConfigFromEnv(t *testing.T)
func TestLoadStorageConfigInvalidBackend(t *testing.T)
func TestLoadStorageConfigInvalidMaxConns(t *testing.T)
func TestCreateQueuesMemory(t *testing.T)
func TestCreateQueuesPostgres(t *testing.T)
func TestCreateQueuesPostgresWithoutDSN(t *testing.T)
func TestCreatePartitionStoreMemory(t *testing.T)
func TestCreatePartitionStorePostgres(t *testing.T)
```

**Test Objectives**:
- Verify environment variable parsing
- Verify defaults are applied correctly
- Verify backend factories create correct types
- Verify invalid config returns errors
- Test edge cases: invalid STORAGE_TYPE (e.g., "invalid"), empty POSTGRES_DSN when STORAGE_TYPE=postgres, invalid POSTGRES_MAX_CONNS (e.g., "abc")

**Context for implementation**:
- Use `os.Getenv()` for environment variable access
- Use `strconv.Atoi()` for numeric parsing with error handling
- Pattern: Read → Validate → Default → Create

#### 2. Update Service Configuration
**File**: `service.go`
**Changes**: Modify ServiceConfig to use new configuration system

**Current Code** (lines 20-29):
```go
type ServiceConfig struct {
    Log   *slog.Logger
    Store *MemoryPartitionStore  // Concrete type
    Queues Queues
}
```

**Updated Code**:
```go
type ServiceConfig struct {
    Log    *slog.Logger
    Store  PartitionStore  // Interface (was concrete)
    Queues Queues          // Already interface
}
```

**Update NewService** (lines 31-34):
```go
func NewService(conf ServiceConfig) (ServiceInterface, error) {
    set.Default(&conf.Log, slog.Default())

    // Load storage configuration from environment
    storageConfig := store.LoadStorageConfigFromEnv()

    if conf.Store == nil {
        var err error
        conf.Store, err = storageConfig.CreatePartitionStore(conf.Log)
        if err != nil {
            return nil, fmt.Errorf("failed to create partition store: %w", err)
        }
    }

    if conf.Queues == nil {
        var err error
        conf.Queues, err = storageConfig.CreateQueues(conf.Log)
        if err != nil {
            return nil, fmt.Errorf("failed to create queues: %w", err)
        }
    }

    // ... rest of NewService remains unchanged
}
```

**Required Imports**: Add `"fmt"` to service.go imports if not already present

**Backward Compatibility**:
- If `conf.Store` or `conf.Queues` are already set, use them (direct injection)
- Only load from environment if not provided
- Memory backend remains default when no environment variables set

**Testing Requirements**:
```go
func TestNewServiceWithMemoryBackend(t *testing.T)
func TestNewServiceWithPostgresBackend(t *testing.T)
func TestNewServiceWithProvidedStorage(t *testing.T)
```

**Test Objectives**:
- Verify service creation with environment-configured backends
- Verify backward compatibility (direct injection still works)
- Verify error handling for invalid configuration

**Context for implementation**:
- Follow existing pattern for default application (using `set.Default`)
- Maintain nil-check pattern before applying defaults
- Ensure errors propagate up to caller

#### 3. Update Daemon Configuration
**File**: `daemon.go`
**Changes**: No changes required

**Reasoning**:
- Daemon passes through to ServiceConfig (line 57)
- Service layer handles storage configuration
- Daemon remains agnostic to storage backend
- Environment variables already accessible from service layer

#### 4. Configuration Documentation
**File**: `STORAGE.md` (new file)
**Changes**: Document storage backend configuration

**Note**: This is comprehensive documentation for storage backends. README.md will have a simpler summary section added in Phase 5.

**Documentation Content**:
```markdown
## Storage Backend Configuration

querator-fast supports multiple storage backends configured via environment variables.

### Memory Backend (Default)

```bash
# No configuration needed - memory is default
go test ./...
make benchmark
```

### PostgreSQL Backend

```bash
# Set environment variables
export STORAGE_TYPE=postgres
export POSTGRES_DSN="postgres://user:pass@localhost:5432/dbname"
export POSTGRES_MAX_CONNS=50  # Optional

# Run tests or benchmarks
go test ./...
make benchmark
```

### Environment Variables

- `STORAGE_TYPE`: Backend selection (`memory` or `postgres`, default: `memory`)
- `POSTGRES_DSN`: PostgreSQL connection string (default: test database)
- `POSTGRES_MAX_CONNS`: Maximum connection pool size (default: auto-calculated)

### Docker Requirement

PostgreSQL tests require Docker to be running (uses testcontainers).
If Docker is not available, PostgreSQL tests are automatically skipped.
```

### Validation Commands

```bash
# Test configuration loading
go test ./internal/store/config_test.go -v

# Test memory backend selection (default)
unset STORAGE_TYPE
go test -v -run=TestNewService

# Test PostgreSQL backend selection
export STORAGE_TYPE=postgres
export POSTGRES_DSN="postgres://postgres:postgres@localhost:5432/test"
go test -v -run=TestNewService

# Verify backward compatibility
go test ./... -v
```

---

## Phase 3: Benchmark Integration

### Overview
Update benchmark infrastructure to run against both memory and PostgreSQL backends based on environment configuration.

### Changes Required

#### 1. Benchmark Storage Setup
**File**: `benchmarks/benchmark_support_test.go`
**Changes**: Add storage backend initialization

**Current Pattern**: Benchmarks create daemon with default config:
```go
ctx := context.Background()
d, err := api.SpawnDaemon(ctx, api.DaemonConfig{})
```

**New Pattern**: Support backend selection:
```go
func setupStorageForBenchmark(t testing.TB) (*api.Daemon, func()) {
    ctx := context.Background()

    // Storage configured via environment variables
    // SpawnDaemon → NewService → LoadStorageConfigFromEnv
    d, err := api.SpawnDaemon(ctx, api.DaemonConfig{})
    require.NoError(t, err)

    cleanup := func() {
        _ = d.Shutdown(ctx)
    }

    return d, cleanup
}
```

**Testing Requirements**:
```go
func TestBenchmarkSetupMemory(t *testing.T)
func TestBenchmarkSetupPostgres(t *testing.T)
```

**Test Objectives**:
- Verify daemon creation with memory backend
- Verify daemon creation with PostgreSQL backend (requires Docker)
- Verify cleanup properly closes connections

**Context for implementation**:
- No changes to benchmark logic needed
- Backend selection happens transparently via environment variables
- Testcontainers automatically manages PostgreSQL lifecycle for tests

#### 2. Testcontainers Integration
**File**: `benchmarks/postgres_testcontainer.go` (new file)
**Changes**: Helper functions for PostgreSQL container management

```go
package benchmarks

type PostgresContainer struct {
    container *postgres.PostgresContainer
    dsn       string
}

func StartPostgresContainer(ctx context.Context) (*PostgresContainer, error)

func (p *PostgresContainer) GetDSN() string

func (p *PostgresContainer) Cleanup(ctx context.Context) error

func isDockerAvailable() bool
```

**Function Responsibilities**:
- `StartPostgresContainer`: Launch PostgreSQL 16 container with testcontainers
- `GetDSN`: Return connection string for connecting to container
- `Cleanup`: Terminate container and clean up resources
- `isDockerAvailable`: Check if Docker is running (used by tests to skip gracefully)

**Usage Pattern**:
```go
// For tests that need explicit PostgreSQL setup
func TestWithPostgres(t *testing.T) {
    if testing.Short() {
        t.Skip("Skipping PostgreSQL test in short mode")
    }

    ctx := context.Background()
    pg, err := StartPostgresContainer(ctx)
    require.NoError(t, err)
    defer pg.Cleanup(ctx)

    // Set environment for this test
    t.Setenv("STORAGE_TYPE", "postgres")
    t.Setenv("POSTGRES_DSN", pg.GetDSN())

    // Run test
    d, cleanup := setupStorageForBenchmark(t)
    defer cleanup()
    // ...
}
```

**Testing Requirements**:
```go
func TestStartPostgresContainer(t *testing.T)
```

**Test Objectives**:
- Verify container starts successfully
- Verify connection string is valid
- Verify cleanup removes container

**Context for implementation**:
- Pattern from ../querator/plans/postgresql-storage-implementation.md (lines 1801-1854)
- Use postgres:16-alpine image
- Wait strategy: "database system is ready to accept connections" × 2
- 30-second startup timeout
- `isDockerAvailable()` uses `exec.Command("docker", "info")` to check Docker availability

#### 3. Benchmark Runner Updates
**File**: `benchmarks/benchmark_runner_test.go`
**Changes**: Add backend identification to results

**Update BenchmarkMetrics**:
```go
type BenchmarkMetrics struct {
    StorageBackend  string        // ADD: "memory" or "postgres" - place first
    Operation       OperationType // Existing field
    // ... rest of existing fields
}
```

**Note**: Place `StorageBackend` as the first field for visual prominence in output

**Update RunBenchmark methods**: Include backend in metrics
```go
func (r *BenchmarkRunner) RunProduceBenchmarks() error {
    backend := os.Getenv("STORAGE_TYPE")
    if backend == "" {
        backend = "memory"
    }

    // ... existing benchmark logic

    // When recording metrics:
    metrics.StorageBackend = backend
    r.results = append(r.results, metrics)
}
```

**Update Output Formatting** (`benchmarks/benchmark_helpers_test.go`):
- Add "Backend" column to text output
- Include "storage_backend" field in JSON output
- Add backend to CSV columns

**Testing Requirements**: Existing tests should pass unchanged

**Context for implementation**:
- Minimal changes to benchmark logic
- Results automatically tagged with backend type
- Enables easy comparison in analysis tools

### Validation Commands

```bash
# Run benchmarks with memory backend
STORAGE_TYPE=memory make benchmark-quick

# Run benchmarks with PostgreSQL backend (requires Docker)
STORAGE_TYPE=postgres make benchmark-quick

# Verify backend is recorded in results
STORAGE_TYPE=memory make benchmark-quick
cat benchmark_results/benchmark_results.json | jq '.[0].storage_backend'
# Should output: "memory"

STORAGE_TYPE=postgres make benchmark-quick
cat benchmark_results/benchmark_results.json | jq '.[0].storage_backend'
# Should output: "postgres"
```

---

## Phase 4: Makefile and Testing Integration

### Overview
Update Makefile targets to support easy backend switching and create convenient targets for running benchmarks against both backends.

### Changes Required

#### 1. Makefile Updates
**File**: `Makefile`
**Changes**: Add backend-specific targets

**Important**: Update the `.PHONY:` declaration at the top of Makefile to include all new targets.

```makefile
# Existing benchmark target (default to memory)
.PHONY: benchmark
benchmark:
	@echo "Running comprehensive benchmark suite (memory backend)..."
	@mkdir -p benchmark_results
	STORAGE_TYPE=memory go test -bench=. -benchmem -benchtime=30s -timeout=120m ./benchmarks/ | tee benchmark_results/benchmark_memory.log
	@echo "Results saved to benchmark_results/benchmark_memory.log"

# Quick benchmark (default to memory)
.PHONY: benchmark-quick
benchmark-quick:
	@echo "Running quick benchmark suite (memory backend)..."
	@mkdir -p benchmark_results
	STORAGE_TYPE=memory go test -bench=. -benchmem -benchtime=5s -timeout=30m ./benchmarks/ | tee benchmark_results/benchmark_quick_memory.log
	@echo "Results saved to benchmark_results/benchmark_quick_memory.log"

# PostgreSQL benchmark target
.PHONY: benchmark-postgres
benchmark-postgres:
	@echo "Running comprehensive benchmark suite (PostgreSQL backend)..."
	@echo "Note: Requires Docker to be running"
	@mkdir -p benchmark_results
	STORAGE_TYPE=postgres go test -bench=. -benchmem -benchtime=30s -timeout=120m ./benchmarks/ | tee benchmark_results/benchmark_postgres.log
	@echo "Results saved to benchmark_results/benchmark_postgres.log"

# Quick PostgreSQL benchmark
.PHONY: benchmark-postgres-quick
benchmark-postgres-quick:
	@echo "Running quick benchmark suite (PostgreSQL backend)..."
	@echo "Note: Requires Docker to be running"
	@mkdir -p benchmark_results
	STORAGE_TYPE=postgres go test -bench=. -benchmem -benchtime=5s -timeout=30m ./benchmarks/ | tee benchmark_results/benchmark_quick_postgres.log
	@echo "Results saved to benchmark_results/benchmark_quick_postgres.log"

# Run benchmarks against both backends sequentially
.PHONY: benchmark-both
benchmark-both: benchmark benchmark-postgres
	@echo "Completed benchmarks for both backends"
	@echo "Memory results: benchmark_results/benchmark_memory.log"
	@echo "PostgreSQL results: benchmark_results/benchmark_postgres.log"

# Quick version of benchmark-both
.PHONY: benchmark-both-quick
benchmark-both-quick: benchmark-quick benchmark-postgres-quick
	@echo "Completed quick benchmarks for both backends"
	@echo "Memory results: benchmark_results/benchmark_quick_memory.log"
	@echo "PostgreSQL results: benchmark_results/benchmark_quick_postgres.log"

# Clean benchmark results
.PHONY: benchmark-clean
benchmark-clean:
	rm -rf benchmark_results/
```

**Context for implementation**:
- Existing Makefile has test, lint, coverage targets
- Add new targets without breaking existing ones
- Use STORAGE_TYPE environment variable for backend selection
- Separate log files for each backend

#### 2. Test Infrastructure Updates
**File**: `api_test.go`
**Changes**: Ensure functional tests work with both backends

**Current Tests**: Use default (memory) backend

**Add Backend Matrix Testing**:
```go
func TestBasicWorkflowMemory(t *testing.T) {
    t.Setenv("STORAGE_TYPE", "memory")
    testBasicWorkflow(t)
}

func TestBasicWorkflowPostgres(t *testing.T) {
    if testing.Short() {
        t.Skip("Skipping PostgreSQL test in short mode")
    }

    // Check if Docker is available
    if !isDockerAvailable() {
        t.Skip("Docker not available, skipping PostgreSQL test")
    }

    ctx := context.Background()
    pg, err := StartPostgresContainer(ctx)
    require.NoError(t, err)
    defer pg.Cleanup(ctx)

    t.Setenv("STORAGE_TYPE", "postgres")
    t.Setenv("POSTGRES_DSN", pg.GetDSN())

    testBasicWorkflow(t)
}

func testBasicWorkflow(t *testing.T) {
    // Existing test logic moved here
    // ...
}
```

**Testing Requirements**:
- Existing tests continue to pass with memory backend
- PostgreSQL tests run when Docker is available
- PostgreSQL tests gracefully skip when Docker is not available

**Context for implementation**:
- Pattern: Extract test logic to helper function
- Create backend-specific test functions that set environment and call helper
- Use `t.Setenv()` for test-scoped environment variables (Go 1.17+)
- Use `testing.Short()` to skip slow tests

#### 3. CI/CD Considerations
**File**: Document in `STORAGE.md` (do not create actual GitHub Actions workflow)
**Changes**: Document CI/CD setup patterns for PostgreSQL tests

**CI Configuration Pattern** (for documentation only):
```yaml
# Example GitHub Actions pattern - for reference only
jobs:
  test-memory:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      - uses: actions/setup-go@v4
        with:
          go-version: '1.24'
      - run: make test
      - run: STORAGE_TYPE=memory make benchmark-quick

  test-postgres:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      - uses: actions/setup-go@v4
        with:
          go-version: '1.24'
      - run: STORAGE_TYPE=postgres make benchmark-quick
```

**Documentation Note**: Add this pattern to STORAGE.md as a reference for future CI/CD setup. Do not create actual `.github/workflows/test.yml` file.

### Validation Commands

```bash
# Verify Makefile targets exist
make help

# Test memory backend
make benchmark-quick

# Test PostgreSQL backend (requires Docker)
docker ps  # Verify Docker is running
make benchmark-postgres-quick

# Test both backends
make benchmark-both-quick

# Verify separate output files
ls -lh benchmark_results/
# Should show:
#   benchmark_quick_memory.log
#   benchmark_quick_postgres.log

# Run functional tests with memory backend
STORAGE_TYPE=memory go test -v ./api_test.go

# Run functional tests with PostgreSQL backend
STORAGE_TYPE=postgres go test -v -run=TestBasicWorkflowPostgres

# Clean up
make benchmark-clean
```

---

## Phase 5: Validation and Documentation

### Overview
Comprehensive testing and documentation to ensure the integration is complete and usable.

### Changes Required

#### 1. Integration Tests
**File**: `benchmarks/integration_test.go` (new file)
**Changes**: Create end-to-end integration tests

```go
func TestMemoryBackendIntegration(t *testing.T)
func TestPostgresBackendIntegration(t *testing.T)
func TestBackendComparison(t *testing.T)
```

**Function Responsibilities**:
- `TestMemoryBackendIntegration`: Verify memory backend works end-to-end
- `TestPostgresBackendIntegration`: Verify PostgreSQL backend works end-to-end (requires Docker)
- `TestBackendComparison`: Run same operations on both backends, verify results match

**TestBackendComparison Implementation Structure**:
```go
func TestBackendComparison(t *testing.T) {
    // 1. Create daemon with memory backend
    // 2. Create daemon with postgres backend (testcontainer)
    // 3. Produce 100 items to both backends
    // 4. Lease 10 items from both backends
    // 5. Complete leased items in both backends
    // 6. Verify same number of items remain in queue (90 each)
    // 7. Verify queue stats match (total, available, leased counts)
    // Note: Item IDs will differ between backends - compare counts/statuses, not IDs
}
```

**Test Objectives**:
- Verify produce → lease → complete workflow works with both backends
- Verify both backends produce same results for same operations
- Verify configuration switching works correctly
- Catch any backend-specific bugs

**Context for implementation**:
- Use testify assertions for clear error messages
- Run same test logic against both backends
- Verify data integrity across backends

#### 2. Performance Comparison Documentation
**File**: `BENCHMARKING.md` (new file)
**Changes**: Document how to run and compare benchmarks

**Content**:
```markdown
# Benchmarking Guide

## Running Benchmarks

### Memory Backend (Fast)
```bash
make benchmark-quick
# Full suite
make benchmark
```

### PostgreSQL Backend (Realistic)
```bash
# Requires Docker
docker ps  # Verify Docker is running

make benchmark-postgres-quick
# Full suite
make benchmark-postgres
```

### Both Backends
```bash
make benchmark-both-quick
```

## Comparing Results

Results are saved in `benchmark_results/`:
- `benchmark_memory.log` - Memory backend results
- `benchmark_postgres.log` - PostgreSQL backend results

### Load into Analysis Tool

```python
import pandas as pd
import json

# Load JSON results
memory = pd.read_json('benchmark_results/benchmark_results_memory.json')
postgres = pd.read_json('benchmark_results/benchmark_results_postgres.json')

# Compare throughput
comparison = pd.DataFrame({
    'operation': memory['operation'],
    'memory_ops_per_sec': memory['throughput_ops_per_sec'],
    'postgres_ops_per_sec': postgres['throughput_ops_per_sec'],
})
print(comparison)
```

## Expected Differences

### Memory Backend
- **Fastest**: No network/disk I/O
- **Best for**: Development, quick iterations
- **Limitations**: No persistence, single process only

### PostgreSQL Backend
- **Realistic**: Production-like performance
- **Best for**: Capacity planning, realistic benchmarks
- **Benefits**: Persistence, multi-process support, production-ready

## Troubleshooting

### PostgreSQL tests won't run
- Verify Docker is running: `docker ps`
- Check PostgreSQL container: `docker logs <container_id>`
- Verify connection: `psql "$POSTGRES_DSN"`

### Connection pool exhausted
- Increase `POSTGRES_MAX_CONNS`
- Reduce benchmark concurrency
- Check for connection leaks
```

#### 3. README Updates
**File**: `README.md`
**Changes**: Add storage backend section

**Note**: README.md currently has minimal content. Add a focused storage section without creating a comprehensive README.

**Add Section**:
```markdown
## Storage Backends

querator-fast supports multiple storage backends for different use cases:

### Available Backends

- **Memory** (default): Fast, in-memory storage ideal for development and testing
- **PostgreSQL**: Production-ready persistent storage with full ACID guarantees

### Configuration

Select the storage backend using the `STORAGE_TYPE` environment variable:

```bash
# Memory backend (default - no configuration needed)
make benchmark

# PostgreSQL backend
export STORAGE_TYPE=postgres
export POSTGRES_DSN="postgres://user:pass@localhost:5432/querator"
make benchmark
```

### Environment Variables

- `STORAGE_TYPE`: Backend selection (`memory` or `postgres`, default: `memory`)
- `POSTGRES_DSN`: PostgreSQL connection string (required when `STORAGE_TYPE=postgres`)
- `POSTGRES_MAX_CONNS`: Maximum connection pool size (optional, defaults to CPU-based calculation)

For detailed configuration options and benchmarking guidance, see:
- [STORAGE.md](STORAGE.md) - Complete storage configuration documentation
- [BENCHMARKING.md](BENCHMARKING.md) - Performance comparison and benchmarking guide

### Requirements

- **Memory backend**: No dependencies
- **PostgreSQL backend**: Requires Docker for tests (uses testcontainers)
```
```

### Validation Commands

```bash
# Run integration tests
go test -v ./benchmarks/integration_test.go

# Verify documentation exists and is valid
ls -lh STORAGE.md BENCHMARKING.md
cat STORAGE.md | grep "STORAGE_TYPE"

# Run complete validation suite
make test                          # All functional tests
make benchmark-quick               # Memory benchmarks
make benchmark-postgres-quick      # PostgreSQL benchmarks (requires Docker)

# Verify results are comparable
ls -lh benchmark_results/
cat benchmark_results/benchmark_quick_memory.log | grep "ops/sec"
cat benchmark_results/benchmark_quick_postgres.log | grep "ops/sec"
```

---

## Success Criteria

The integration is complete when:

1. **PostgreSQL Backend Functional**:
   - [ ] All 18 Partition interface methods implemented
   - [ ] Queues interface fully implemented
   - [ ] Connection pooling works correctly
   - [ ] Lazy initialization functions properly

2. **Configuration Working**:
   - [x] `STORAGE_TYPE=memory` uses memory backend
   - [x] `STORAGE_TYPE=postgres` uses PostgreSQL backend
   - [x] Invalid configuration returns clear errors
   - [x] Defaults work correctly (memory backend)

3. **Benchmarks Integrated**:
   - [x] All existing benchmarks run against memory backend
   - [x] All existing benchmarks run against PostgreSQL backend
   - [x] Results include backend identification
   - [x] Makefile targets work for both backends

4. **Testing Complete**:
   - [ ] Functional tests pass with both backends
   - [ ] Integration tests verify both backends
   - [ ] Testcontainers automatically manage PostgreSQL
   - [ ] Tests gracefully skip when Docker unavailable

5. **Documentation Complete**:
   - [x] STORAGE.md explains configuration
   - [ ] BENCHMARKING.md explains how to compare backends
   - [ ] README.md updated with storage backend section
   - [ ] Inline code comments document key decisions

## Plan Review and Revisions

This plan was reviewed by a sub-agent and updated based on the review feedback and user input. Key revisions made:

### Technical Corrections
- Fixed postgres.go line count (1618, not 1619)
- Clarified use of `package store_test` for functional testing per CLAUDE.md
- Added note about `fmt` import requirement in service.go
- Specified placement of `StorageBackend` field in BenchmarkMetrics struct
- Added note to update `.PHONY` declaration in Makefile

### Enhanced Test Coverage
- Added edge case tests for invalid environment variables
- Added `TestLoadStorageConfigInvalidBackend`, `TestLoadStorageConfigInvalidMaxConns`, `TestCreateQueuesPostgresWithoutDSN`
- Added implementation structure for `TestBackendComparison` integration test
- Clarified that `isDockerAvailable()` function belongs in `benchmarks/postgres_testcontainer.go`

### Scope Clarifications (Based on User Input)
- **Go Version**: Use querator-fast version (1.24.7)
- **Dependencies**: Use latest compatible versions (not exact versions from querator)
- **CI/CD**: Document patterns only, do not create actual GitHub Actions workflow
- **ADR Documentation**: Do not copy ADR 0021 to querator-fast
- **README Scope**: Add focused storage section only, not comprehensive README rewrite

### Documentation Enhancements
- Enhanced README.md storage section with clearer structure and requirements
- Clarified CI/CD section is for documentation reference only
- Added note about STORAGE.md being comprehensive while README has summary

### Context Additions
- Noted testcontainers for postgres tests (with Docker availability checks)
- Clarified lazy initialization pattern preservation (from querator's design)
- Added verification step to build entire project after adding dependencies

## Timeline Estimate

Based on implementation complexity:

- **Phase 1** (PostgreSQL Backend): 2-4 hours
  - Copy and adapt existing implementation
  - Verify type compatibility
  - Basic compilation and unit tests

- **Phase 2** (Configuration): 1-2 hours
  - Environment variable parsing
  - Factory methods
  - Service integration

- **Phase 3** (Benchmark Integration): 2-3 hours
  - Testcontainers setup
  - Benchmark runner updates
  - Output format changes

- **Phase 4** (Makefile and Testing): 1-2 hours
  - Makefile targets
  - Test infrastructure
  - CI/CD documentation

- **Phase 5** (Validation and Documentation): 2-3 hours
  - Integration tests
  - Documentation writing
  - End-to-end validation

**Total Estimated Time**: 8-14 hours

---

## Notes for Implementation

This plan is designed to be executed in a separate implementation session using the `/implement-plan` command. The implementation should follow a Test-Driven Development (TDD) approach where possible, writing tests before implementation code.

Key principles to maintain during implementation:
- Maintain backward compatibility (memory backend as default)
- Follow lazy initialization pattern (ADR 0021)
- Preserve connection pool sharing semantics
- Use testify for all test assertions
- Follow visual tapering for struct field formatting
- Document any deviations from plan with justification
