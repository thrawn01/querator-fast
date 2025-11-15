# Storage Backend Configuration

querator-fast supports multiple storage backends configured via environment variables.

## Memory Backend (Default)

No configuration needed - memory is the default backend.

```bash
# No configuration needed - memory is default
go test ./...
make benchmark
```

The memory backend is ideal for:
- Development and testing
- Fast iteration cycles
- Single-process deployments
- No persistence requirements

## PostgreSQL Backend

Configure PostgreSQL backend using environment variables:

```bash
# Set environment variables
export STORAGE_TYPE=postgres
export POSTGRES_DSN="postgres://user:pass@localhost:5432/dbname"
export POSTGRES_MAX_CONNS=50  # Optional

# Run tests or benchmarks
go test ./...
make benchmark
```

The PostgreSQL backend provides:
- Full ACID guarantees
- Persistent storage
- Multi-process support
- Production-ready performance

## Environment Variables

### STORAGE_TYPE

Backend selection: `memory` or `postgres`

- **Default**: `memory`
- **Values**: `memory`, `postgres`
- **Example**: `export STORAGE_TYPE=postgres`

### POSTGRES_DSN

PostgreSQL connection string (required when `STORAGE_TYPE=postgres`)

- **Default**: `postgres://postgres:postgres@localhost:5432/querator_test?sslmode=disable`
- **Format**: Standard PostgreSQL connection string
- **Example**: `export POSTGRES_DSN="postgres://user:pass@localhost:5432/querator"`

### POSTGRES_MAX_CONNS

Maximum connection pool size (optional)

- **Default**: `0` (auto-calculated based on CPU count)
- **Format**: Integer
- **Example**: `export POSTGRES_MAX_CONNS=50`

## Docker Requirement

PostgreSQL tests require Docker to be running (uses testcontainers).
If Docker is not available, PostgreSQL tests are automatically skipped.

```bash
# Verify Docker is running
docker ps

# If Docker is not running, start it
# Tests will skip gracefully if Docker is unavailable
```

## Testing Configuration

### Test Memory Backend (Default)

```bash
# No configuration needed
go test ./...

# Or explicitly set
export STORAGE_TYPE=memory
go test ./...
```

### Test PostgreSQL Backend

```bash
# Requires Docker to be running
export STORAGE_TYPE=postgres
export POSTGRES_DSN="postgres://postgres:postgres@localhost:5432/test"
go test ./...
```

### Run Tests in Short Mode

PostgreSQL tests are skipped in short mode:

```bash
go test -short ./...
```

## Configuration Examples

### Development with Memory

```bash
# Default - no configuration needed
make test
make benchmark
```

### Development with PostgreSQL

```bash
# Start PostgreSQL container manually (optional - testcontainers does this automatically)
docker run -d \
  -e POSTGRES_PASSWORD=postgres \
  -e POSTGRES_DB=querator_test \
  -p 5432:5432 \
  postgres:16-alpine

# Configure and run
export STORAGE_TYPE=postgres
export POSTGRES_DSN="postgres://postgres:postgres@localhost:5432/querator_test?sslmode=disable"
make test
make benchmark
```

### Production Configuration

```bash
export STORAGE_TYPE=postgres
export POSTGRES_DSN="postgres://user:password@db.example.com:5432/querator?sslmode=require"
export POSTGRES_MAX_CONNS=100

./querator-fast
```

## Troubleshooting

### PostgreSQL tests won't run

**Issue**: Tests are being skipped or failing to connect

**Solutions**:
1. Verify Docker is running: `docker ps`
2. Check if testcontainers can start containers: `docker logs <container_id>`
3. Ensure Docker has enough resources (memory, disk space)
4. Check firewall settings that might block container networking

### Connection pool exhausted

**Issue**: `too many connections` or `connection pool exhausted` errors

**Solutions**:
1. Increase `POSTGRES_MAX_CONNS`: `export POSTGRES_MAX_CONNS=200`
2. Reduce benchmark concurrency
3. Check for connection leaks in application code
4. Verify connections are properly closed after use

### Tests hang or timeout

**Issue**: Tests start but never complete

**Solutions**:
1. Increase test timeout: `go test -timeout=10m ./...`
2. Check Docker logs for PostgreSQL errors: `docker logs <container_id>`
3. Verify PostgreSQL container is healthy: `docker ps`
4. Try running tests in short mode to skip PostgreSQL: `go test -short ./...`

### Invalid storage backend error

**Issue**: `invalid storage backend: <value>` error

**Solutions**:
1. Verify `STORAGE_TYPE` is set to either `memory` or `postgres`
2. Check for typos in environment variable values
3. Ensure environment variables are exported: `export STORAGE_TYPE=postgres`
4. Verify environment variables are available to the process: `env | grep STORAGE`

## CI/CD Configuration

### Example GitHub Actions Pattern

For reference when setting up CI/CD pipelines:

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

**Note**: Testcontainers automatically manages PostgreSQL containers in CI environments. No manual PostgreSQL setup is required.

## Validation Commands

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

# Run only fast tests (skip PostgreSQL)
go test -short ./...
```
