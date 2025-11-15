package store_test

import (
	"context"
	"log/slog"
	"testing"

	"github.com/kapetan-io/querator-fast/internal/store"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadStorageConfigFromEnv(t *testing.T) {
	t.Setenv("STORAGE_TYPE", "memory")

	config := store.LoadStorageConfigFromEnv()

	assert.Equal(t, store.BackendMemory, config.Backend)
}

func TestLoadStorageConfigFromEnvPostgres(t *testing.T) {
	const testDSN = "postgres://user:pass@localhost:5432/testdb"

	t.Setenv("STORAGE_TYPE", "postgres")
	t.Setenv("POSTGRES_DSN", testDSN)
	t.Setenv("POSTGRES_MAX_CONNS", "50")

	config := store.LoadStorageConfigFromEnv()

	assert.Equal(t, store.BackendPostgres, config.Backend)
	assert.Equal(t, testDSN, config.Postgres.ConnectionString)
	assert.Equal(t, int32(50), config.Postgres.MaxConns)
}

func TestLoadStorageConfigFromEnvDefaults(t *testing.T) {
	config := store.LoadStorageConfigFromEnv()

	assert.Equal(t, store.BackendMemory, config.Backend)
}

func TestLoadStorageConfigFromEnvPostgresDefaults(t *testing.T) {
	t.Setenv("STORAGE_TYPE", "postgres")

	config := store.LoadStorageConfigFromEnv()

	assert.Equal(t, store.BackendPostgres, config.Backend)
	assert.NotEmpty(t, config.Postgres.ConnectionString)
	assert.Equal(t, int32(0), config.Postgres.MaxConns)
}

func TestLoadStorageConfigInvalidMaxConns(t *testing.T) {
	t.Setenv("STORAGE_TYPE", "postgres")
	t.Setenv("POSTGRES_DSN", "postgres://localhost/test")
	t.Setenv("POSTGRES_MAX_CONNS", "invalid")

	config := store.LoadStorageConfigFromEnv()

	assert.Equal(t, int32(0), config.Postgres.MaxConns)
}

func TestCreateQueuesMemory(t *testing.T) {
	config := store.StorageConfig{
		Backend: store.BackendMemory,
	}

	queues, err := config.CreateQueues(slog.Default())

	require.NoError(t, err)
	require.NotNil(t, queues)
}

func TestCreateQueuesPostgres(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping PostgreSQL test in short mode")
	}

	if !isDockerAvailable() {
		t.Skip("Docker not available, skipping PostgreSQL test")
	}

	ctx := context.Background()
	pg, err := startPostgresContainer(ctx)
	require.NoError(t, err)
	defer func() { _ = pg.cleanup(ctx) }()

	config := store.StorageConfig{
		Postgres: store.PostgresConfig{
			ConnectionString: pg.dsn,
			MaxConns:         10,
		},
		Backend: store.BackendPostgres,
	}

	queues, err := config.CreateQueues(slog.Default())

	require.NoError(t, err)
	require.NotNil(t, queues)
}

func TestCreateQueuesPostgresWithoutDSN(t *testing.T) {
	config := store.StorageConfig{
		Backend: store.BackendPostgres,
	}

	queues, err := config.CreateQueues(slog.Default())

	require.Error(t, err)
	require.Nil(t, queues)
	require.ErrorContains(t, err, "POSTGRES_DSN is required")
}

func TestCreateQueuesInvalidBackend(t *testing.T) {
	config := store.StorageConfig{
		Backend: store.BackendType("invalid"),
	}

	queues, err := config.CreateQueues(slog.Default())

	require.Error(t, err)
	require.Nil(t, queues)
	require.ErrorContains(t, err, "invalid storage backend")
}

func TestCreatePartitionStoreMemory(t *testing.T) {
	config := store.StorageConfig{
		Backend: store.BackendMemory,
	}

	partitionStore, err := config.CreatePartitionStore(slog.Default())

	require.NoError(t, err)
	require.NotNil(t, partitionStore)
}

func TestCreatePartitionStorePostgres(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping PostgreSQL test in short mode")
	}

	if !isDockerAvailable() {
		t.Skip("Docker not available, skipping PostgreSQL test")
	}

	ctx := context.Background()
	pg, err := startPostgresContainer(ctx)
	require.NoError(t, err)
	defer func() { _ = pg.cleanup(ctx) }()

	config := store.StorageConfig{
		Postgres: store.PostgresConfig{
			ConnectionString: pg.dsn,
			MaxConns:         10,
		},
		Backend: store.BackendPostgres,
	}

	partitionStore, err := config.CreatePartitionStore(slog.Default())

	require.NoError(t, err)
	require.NotNil(t, partitionStore)
}

func TestCreatePartitionStorePostgresWithoutDSN(t *testing.T) {
	config := store.StorageConfig{
		Backend: store.BackendPostgres,
	}

	partitionStore, err := config.CreatePartitionStore(slog.Default())

	require.Error(t, err)
	require.Nil(t, partitionStore)
	require.ErrorContains(t, err, "POSTGRES_DSN is required")
}

func TestCreatePartitionStoreInvalidBackend(t *testing.T) {
	config := store.StorageConfig{
		Backend: store.BackendType("invalid"),
	}

	partitionStore, err := config.CreatePartitionStore(slog.Default())

	require.Error(t, err)
	require.Nil(t, partitionStore)
	require.ErrorContains(t, err, "invalid storage backend")
}
