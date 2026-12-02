-- 000017_outbox_claim_leases.down.sql

REVOKE UPDATE ON outbox_events FROM worker_user;
GRANT SELECT, UPDATE (status, retry_count, last_error, processed_at) ON outbox_events TO worker_user;

DROP INDEX IF EXISTS idx_outbox_events_claimable;

ALTER TABLE outbox_events
    DROP COLUMN IF EXISTS next_retry_at,
    DROP COLUMN IF EXISTS lease_expires_at,
    DROP COLUMN IF EXISTS claimed_by;
