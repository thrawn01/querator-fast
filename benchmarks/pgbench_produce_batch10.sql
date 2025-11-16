-- pgbench script: Batch INSERT (simulates Produce with batch=10)
-- This mimics querator's Produce operation

\set payload_size 1024
\set max_attempts 3

-- Batch INSERT (10 items)
-- Using client_id and scale to generate unique IDs
INSERT INTO pgbench_items (id, is_leased, expire_deadline, created_at, attempts, max_attempts, payload)
VALUES
    ('pb10-' || :client_id || '-' || :scale || '-1', false, now() + interval '1 hour', now(), 0, :max_attempts, repeat('x', :payload_size)::bytea),
    ('pb10-' || :client_id || '-' || :scale || '-2', false, now() + interval '1 hour', now(), 0, :max_attempts, repeat('x', :payload_size)::bytea),
    ('pb10-' || :client_id || '-' || :scale || '-3', false, now() + interval '1 hour', now(), 0, :max_attempts, repeat('x', :payload_size)::bytea),
    ('pb10-' || :client_id || '-' || :scale || '-4', false, now() + interval '1 hour', now(), 0, :max_attempts, repeat('x', :payload_size)::bytea),
    ('pb10-' || :client_id || '-' || :scale || '-5', false, now() + interval '1 hour', now(), 0, :max_attempts, repeat('x', :payload_size)::bytea),
    ('pb10-' || :client_id || '-' || :scale || '-6', false, now() + interval '1 hour', now(), 0, :max_attempts, repeat('x', :payload_size)::bytea),
    ('pb10-' || :client_id || '-' || :scale || '-7', false, now() + interval '1 hour', now(), 0, :max_attempts, repeat('x', :payload_size)::bytea),
    ('pb10-' || :client_id || '-' || :scale || '-8', false, now() + interval '1 hour', now(), 0, :max_attempts, repeat('x', :payload_size)::bytea),
    ('pb10-' || :client_id || '-' || :scale || '-9', false, now() + interval '1 hour', now(), 0, :max_attempts, repeat('x', :payload_size)::bytea),
    ('pb10-' || :client_id || '-' || :scale || '-10', false, now() + interval '1 hour', now(), 0, :max_attempts, repeat('x', :payload_size)::bytea);
