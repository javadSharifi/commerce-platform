-- 000020_retention_anonymization.down.sql
DROP INDEX IF EXISTS workshop_registrations_active_phone_uq;

CREATE UNIQUE INDEX workshop_registrations_active_phone_uq
    ON workshop_registrations (tenant_id, workshop_id, guest_phone)
    WHERE status IN ('pending_payment', 'confirmed');
