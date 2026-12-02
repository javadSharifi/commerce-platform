-- 000019_payment_attempt_durable_initiation.up.sql
-- Persist a tenant-scoped durable initiation owner on payment_attempts before
-- calling the external payment gateway, represent uncertain outcomes visibly,
-- and prevent silent duplicate initiations per purchase.

ALTER TABLE payment_attempts
    ALTER COLUMN authority DROP NOT NULL;

ALTER TABLE payment_attempts
    DROP CONSTRAINT IF EXISTS payment_attempts_status_check;

ALTER TABLE payment_attempts
    ADD CONSTRAINT payment_attempts_status_check
    CHECK (status IN ('initiating', 'initiated', 'initiation_uncertain', 'verified', 'failed'));

CREATE UNIQUE INDEX IF NOT EXISTS payment_attempts_one_active_per_purchase_uq
    ON payment_attempts (tenant_id, purchase_id)
    WHERE status IN ('initiating', 'initiated', 'initiation_uncertain');

CREATE INDEX IF NOT EXISTS payment_attempts_tenant_status_idx
    ON payment_attempts (tenant_id, status, created_at)
    WHERE status IN ('initiating', 'initiated', 'initiation_uncertain');
