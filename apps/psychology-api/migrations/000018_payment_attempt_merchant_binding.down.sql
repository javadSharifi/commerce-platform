-- 000018_payment_attempt_merchant_binding.down.sql

ALTER TABLE payment_attempts
    DROP COLUMN IF EXISTS merchant_binding;
