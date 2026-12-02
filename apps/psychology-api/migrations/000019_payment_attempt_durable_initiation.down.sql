DROP INDEX IF EXISTS payment_attempts_tenant_status_idx;
DROP INDEX IF EXISTS payment_attempts_one_active_per_purchase_uq;

DELETE FROM payment_attempts
WHERE status IN ('initiating', 'initiation_uncertain') OR authority IS NULL;

ALTER TABLE payment_attempts
    DROP CONSTRAINT IF EXISTS payment_attempts_status_check;

ALTER TABLE payment_attempts
    ADD CONSTRAINT payment_attempts_status_check
    CHECK (status IN ('initiated', 'verified', 'failed'));

ALTER TABLE payment_attempts
    ALTER COLUMN authority SET NOT NULL;
