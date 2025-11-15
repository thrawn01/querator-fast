package store_test

import (
	"context"
	"testing"

	"github.com/kapetan-io/querator-fast/internal/store"
	"github.com/stretchr/testify/require"
)

func TestHashQueueName(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "EmptyString",
			input: "",
		},
		{
			name:  "SimpleQueueName",
			input: "my-queue",
		},
		{
			name:  "QueueNameWithNumbers",
			input: "queue-123",
		},
		{
			name:  "LongQueueName",
			input: "this-is-a-very-long-queue-name-with-many-characters",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := store.HashQueueName(test.input)
			require.Len(t, result, 10)
			require.NotEmpty(t, result)

			for _, ch := range result {
				require.True(t, (ch >= '0' && ch <= '9') || (ch >= 'A' && ch <= 'Z') || (ch >= 'a' && ch <= 'z'),
					"hash should only contain alphanumeric characters")
			}
		})
	}
}

func TestHashQueueNameDeterministic(t *testing.T) {
	const queueName = "test-queue"

	hash1 := store.HashQueueName(queueName)
	hash2 := store.HashQueueName(queueName)
	hash3 := store.HashQueueName(queueName)

	require.Equal(t, hash1, hash2)
	require.Equal(t, hash2, hash3)
}

func TestHashQueueNameUnique(t *testing.T) {
	hash1 := store.HashQueueName("queue-1")
	hash2 := store.HashQueueName("queue-2")
	hash3 := store.HashQueueName("queue-3")

	require.NotEqual(t, hash1, hash2)
	require.NotEqual(t, hash2, hash3)
	require.NotEqual(t, hash1, hash3)
}

func TestPostgresConfigPing(t *testing.T) {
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

	conf := store.PostgresConfig{
		ConnectionString: pg.dsn,
	}

	err = conf.Ping(ctx)
	require.NoError(t, err)

	conf.Close()
}

func TestPostgresConfigPingWithoutDSN(t *testing.T) {
	ctx := context.Background()

	conf := store.PostgresConfig{}

	err := conf.Ping(ctx)
	require.Error(t, err)
	require.Contains(t, err.Error(), "connection string is required")
}

func TestTableName(t *testing.T) {
	ctx := context.Background()

	if testing.Short() {
		t.Skip("Skipping PostgreSQL test in short mode")
	}

	if !isDockerAvailable() {
		t.Skip("Docker not available, skipping PostgreSQL test")
	}

	pg, err := startPostgresContainer(ctx)
	require.NoError(t, err)
	defer func() { _ = pg.cleanup(ctx) }()

	conf := store.PostgresConfig{
		ConnectionString: pg.dsn,
	}

	partitionStore := store.NewPostgresPartitionStore(conf)
	require.NotNil(t, partitionStore)
}
