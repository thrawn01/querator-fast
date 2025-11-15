package store

import (
	"fmt"
	"log/slog"
	"os"
	"strconv"
)

type BackendType string

const (
	BackendMemory   BackendType = "memory"
	BackendPostgres BackendType = "postgres"
)

const (
	defaultStorageType = "memory"
	defaultPostgresDSN = "postgres://postgres:postgres@localhost:5432/querator_test?sslmode=disable"
	defaultMaxConns    = 0
)

type StorageConfig struct {
	Backend  BackendType
	Postgres PostgresConfig
}

func LoadStorageConfigFromEnv() StorageConfig {
	config := StorageConfig{
		Backend: BackendType(defaultStorageType),
	}

	if storageType := os.Getenv("STORAGE_TYPE"); storageType != "" {
		config.Backend = BackendType(storageType)
	}

	if config.Backend == BackendPostgres {
		dsn := os.Getenv("POSTGRES_DSN")
		if dsn == "" {
			dsn = defaultPostgresDSN
		}

		maxConns := defaultMaxConns
		if maxConnsStr := os.Getenv("POSTGRES_MAX_CONNS"); maxConnsStr != "" {
			parsed, err := strconv.Atoi(maxConnsStr)
			if err == nil {
				maxConns = parsed
			}
		}

		config.Postgres = PostgresConfig{
			ConnectionString: dsn,
			MaxConns:         int32(maxConns),
		}
	}

	return config
}

func (c StorageConfig) CreateQueues(log *slog.Logger) (Queues, error) {
	switch c.Backend {
	case BackendMemory:
		return NewMemoryQueues(log), nil
	case BackendPostgres:
		if c.Postgres.ConnectionString == "" {
			return nil, fmt.Errorf("POSTGRES_DSN is required when STORAGE_TYPE=postgres")
		}
		return NewPostgresQueues(c.Postgres), nil
	default:
		return nil, fmt.Errorf("invalid storage backend: %s (must be 'memory' or 'postgres')", c.Backend)
	}
}

func (c StorageConfig) CreatePartitionStore(log *slog.Logger) (PartitionStore, error) {
	switch c.Backend {
	case BackendMemory:
		return NewMemoryPartitionStore(Config{}, log), nil
	case BackendPostgres:
		if c.Postgres.ConnectionString == "" {
			return nil, fmt.Errorf("POSTGRES_DSN is required when STORAGE_TYPE=postgres")
		}
		return NewPostgresPartitionStore(c.Postgres), nil
	default:
		return nil, fmt.Errorf("invalid storage backend: %s (must be 'memory' or 'postgres')", c.Backend)
	}
}
