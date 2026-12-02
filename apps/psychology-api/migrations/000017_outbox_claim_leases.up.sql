-- 000017_outbox_claim_leases.up.sql
-- Add durable lease ownership and retry cooldown columns to outbox_events,
-- keeping worker_user restricted to claim/status columns only.

ALTER TABLE outbox_events
    ADD COLUMN IF NOT EXISTS claimed_by TEXT,
    ADD COLUMN IF NOT EXISTS lease_expires_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS next_retry_at TIMESTAMPTZ;

CREATE INDEX IF NOT EXISTS idx_outbox_events_claimable
    ON outbox_events (created_at)
    WHERE status IN ('pending', 'processing');

REVOKE UPDATE ON outbox_events FROM worker_user;
GRANT SELECT, UPDATE (
    status,
    retry_count,
    last_error,
    processed_at,
    claimed_by,
    lease_expires_at,
    next_retry_at
) ON outbox_events TO worker_user;
