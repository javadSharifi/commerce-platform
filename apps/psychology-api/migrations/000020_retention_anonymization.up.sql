-- 000020_retention_anonymization.up.sql
-- Exclude anonymized empty phone placeholders from the active registration uniqueness index
-- so multiple old confirmed attendees in the same workshop can be anonymized without 23505 collisions.

DROP INDEX IF EXISTS workshop_registrations_active_phone_uq;

CREATE UNIQUE INDEX workshop_registrations_active_phone_uq
    ON workshop_registrations (tenant_id, workshop_id, guest_phone)
    WHERE status IN ('pending_payment', 'confirmed') AND guest_phone <> '';
