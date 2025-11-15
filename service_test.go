package api_test

import (
	"context"
	"log/slog"
	"os/exec"
	"testing"
	"time"

	"github.com/kapetan-io/querator-fast"
	"github.com/kapetan-io/querator-fast/internal/store"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

func isDockerAvailable() bool {
	cmd := exec.Command("docker", "info")
	err := cmd.Run()
	return err == nil
}

type postgresContainer struct {
	container *postgres.PostgresContainer
	dsn       string
}

func startPostgresContainer(ctx context.Context) (*postgresContainer, error) {
	const (
		dbName = "querator_test"
		dbUser = "postgres"
		dbPass = "postgres"
	)

	container, err := postgres.Run(ctx,
		"postgres:16-alpine",
		postgres.WithDatabase(dbName),
		postgres.WithUsername(dbUser),
		postgres.WithPassword(dbPass),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(30*time.Second)),
	)
	if err != nil {
		return nil, err
	}

	dsn, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		return nil, err
	}

	return &postgresContainer{
		container: container,
		dsn:       dsn,
	}, nil
}

func (p *postgresContainer) cleanup(ctx context.Context) error {
	if p.container != nil {
		return p.container.Terminate(ctx)
	}
	return nil
}

func TestNewServiceWithMemoryBackend(t *testing.T) {
	t.Setenv("STORAGE_TYPE", "memory")

	service, err := api.NewService(api.ServiceConfig{})
	require.NoError(t, err)
	require.NotNil(t, service)

	ctx := context.Background()
	defer func() { _ = service.Shutdown(ctx) }()
}

func TestNewServiceWithPostgresBackend(t *testing.T) {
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

	t.Setenv("STORAGE_TYPE", "postgres")
	t.Setenv("POSTGRES_DSN", pg.dsn)

	service, err := api.NewService(api.ServiceConfig{})
	require.NoError(t, err)
	require.NotNil(t, service)

	defer func() { _ = service.Shutdown(ctx) }()
}

func TestNewServiceWithProvidedStorage(t *testing.T) {
	memStore := store.NewMemoryPartitionStore(store.Config{}, slog.Default())
	memQueues := store.NewMemoryQueues(slog.Default())

	service, err := api.NewService(api.ServiceConfig{
		Store:  memStore,
		Queues: memQueues,
	})
	require.NoError(t, err)
	require.NotNil(t, service)

	ctx := context.Background()
	defer func() { _ = service.Shutdown(ctx) }()
}

func TestNewServiceWithInvalidBackend(t *testing.T) {
	t.Setenv("STORAGE_TYPE", "invalid")

	service, err := api.NewService(api.ServiceConfig{})

	require.Error(t, err)
	require.Nil(t, service)
	require.ErrorContains(t, err, "invalid storage backend")
}
