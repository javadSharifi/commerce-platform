-- 000018_payment_attempt_merchant_binding.up.sql
-- Store a non-secret tenant-scoped merchant binding on each payment attempt so Verify
-- and reconciliation preserve historical merchant identity without guessing ownership.

ALTER TABLE payment_attempts
    ADD COLUMN IF NOT EXISTS merchant_binding text;
