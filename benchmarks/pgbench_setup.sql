-- Setup script for pgbench benchmark
-- Creates table structure matching querator's PostgreSQL schema

DROP TABLE IF EXISTS pgbench_items CASCADE;

CREATE TABLE pgbench_items (
    id TEXT COLLATE "C" PRIMARY KEY,
    is_leased BOOLEAN NOT NULL DEFAULT false,
    lease_deadline TIMESTAMPTZ,
    expire_deadline TIMESTAMPTZ NOT NULL,
    enqueue_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL,
    attempts INT NOT NULL DEFAULT 0,
    max_attempts INT NOT NULL,
    reference TEXT,
    encoding TEXT,
    kind TEXT,
    payload BYTEA
);

-- Create indexes matching querator's schema
CREATE INDEX idx_pgbench_lse ON pgbench_items (is_leased, enqueue_at)
    WHERE is_leased = false AND enqueue_at IS NULL;

CREATE INDEX idx_pgbench_sch ON pgbench_items (enqueue_at)
    WHERE enqueue_at IS NOT NULL;

CREATE INDEX idx_pgbench_dln ON pgbench_items (lease_deadline)
    WHERE is_leased = true;

CREATE INDEX idx_pgbench_exp ON pgbench_items (expire_deadline);

-- Pre-populate with some initial items for leasing
-- This ensures there's always work available
INSERT INTO pgbench_items (
    id, is_leased, expire_deadline, created_at, attempts, max_attempts, payload
)
SELECT
    'INIT-' || lpad(i::text, 10, '0'),
    false,
    now() + interval '1 hour',
    now(),
    0,
    3,
    repeat('x', 1024)::bytea  -- 1KB payload
FROM generate_series(1, 10000) AS i;

ANALYZE pgbench_items;
