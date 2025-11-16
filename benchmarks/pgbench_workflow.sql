-- pgbench workflow script
-- Simulates querator's produce -> lease -> complete cycle
-- Each transaction does: INSERT (produce) -> SELECT+UPDATE (lease) -> SELECT+DELETE (complete)

\set payload_size 1024
\set max_attempts 3

-- PRODUCE: Insert a new item (using random ID to avoid conflicts)
INSERT INTO pgbench_items (
    id, is_leased, expire_deadline, created_at, attempts, max_attempts, payload
) VALUES (
    'pgb-' || :client_id || '-' || :scale,
    false,
    now() + interval '1 hour',
    now(),
    0,
    :max_attempts,
    repeat('x', :payload_size)::bytea
);

-- LEASE: Select and update an available item
BEGIN;
WITH selected AS (
    SELECT id
    FROM pgbench_items
    WHERE is_leased = false AND enqueue_at IS NULL
    ORDER BY id
    LIMIT 1
    FOR UPDATE SKIP LOCKED
)
UPDATE pgbench_items
SET is_leased = true,
    lease_deadline = now() + interval '30 seconds',
    attempts = attempts + 1
FROM selected
WHERE pgbench_items.id = selected.id
RETURNING pgbench_items.id;
COMMIT;

-- COMPLETE: Delete a leased item
BEGIN;
WITH to_delete AS (
    SELECT id
    FROM pgbench_items
    WHERE is_leased = true
    LIMIT 1
    FOR UPDATE
)
DELETE FROM pgbench_items
WHERE id IN (SELECT id FROM to_delete);
COMMIT;
