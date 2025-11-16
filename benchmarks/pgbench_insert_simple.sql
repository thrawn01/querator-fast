-- Simple INSERT benchmark - closest to querator's Produce operation
-- Uses gen_random_uuid() for unique IDs

\set payload_size 1024
\set max_attempts 3

INSERT INTO pgbench_items (
    id, is_leased, expire_deadline, created_at, attempts, max_attempts, payload
) VALUES (
    gen_random_uuid()::text,
    false,
    now() + interval '1 hour',
    now(),
    0,
    :max_attempts,
    repeat('x', :payload_size)::bytea
);
