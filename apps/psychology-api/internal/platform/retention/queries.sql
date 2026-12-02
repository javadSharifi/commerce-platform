-- apps/psychology-api/internal/platform/retention/queries.sql

-- name: ListTenantIDsForRetention :many
SELECT id
FROM tenants
WHERE id > sqlc.arg(after_id)::uuid
ORDER BY id ASC
LIMIT sqlc.arg(batch_limit);

-- name: AnonymizeExpiredWorkshopRegistrations :execrows
UPDATE workshop_registrations wr
SET
    guest_name = 'مهمان',
    guest_phone = '',
    guest_lookup_hash = '',
    updated_at = now()
WHERE wr.tenant_id = sqlc.arg(tenant_id)
  AND wr.id IN (
    SELECT r.id
    FROM workshop_registrations r
    JOIN workshops w ON w.id = r.workshop_id AND w.tenant_id = r.tenant_id
    LEFT JOIN purchases p ON p.id = r.purchase_id AND p.tenant_id = r.tenant_id
    WHERE r.tenant_id = sqlc.arg(tenant_id)
      AND (
          (w.ends_at < sqlc.arg(cutoff))
          OR (r.status = 'cancelled' AND r.updated_at < sqlc.arg(cutoff))
      )
      AND (r.guest_phone <> '' OR r.guest_name <> 'مهمان' OR r.guest_lookup_hash <> '')
      AND (
          r.purchase_id IS NULL
          OR p.status IN ('completed', 'refunded', 'failed')
      )
    ORDER BY r.created_at ASC, r.id ASC
    LIMIT sqlc.arg(batch_limit)
);

-- name: CountPendingExpiredWorkshopRegistrations :one
SELECT count(*)::bigint
FROM workshop_registrations r
JOIN workshops w ON w.id = r.workshop_id AND w.tenant_id = r.tenant_id
LEFT JOIN purchases p ON p.id = r.purchase_id AND p.tenant_id = r.tenant_id
WHERE r.tenant_id = sqlc.arg(tenant_id)
  AND (
      (w.ends_at < sqlc.arg(cutoff))
      OR (r.status = 'cancelled' AND r.updated_at < sqlc.arg(cutoff))
  )
  AND (r.guest_phone <> '' OR r.guest_name <> 'مهمان' OR r.guest_lookup_hash <> '')
  AND (
      r.purchase_id IS NULL
      OR p.status IN ('completed', 'refunded', 'failed')
  );

-- name: ScrubLegacyAppointmentNotes :execrows
UPDATE appointments a
SET
    notes = '',
    updated_at = now()
WHERE a.tenant_id = sqlc.arg(tenant_id)
  AND a.id IN (
    SELECT app.id
    FROM appointments app
    WHERE app.tenant_id = sqlc.arg(tenant_id)
      AND app.notes <> ''
    ORDER BY app.created_at ASC, app.id ASC
    LIMIT sqlc.arg(batch_limit)
);

-- name: CountPendingLegacyAppointmentNotes :one
SELECT count(*)::bigint
FROM appointments app
WHERE app.tenant_id = sqlc.arg(tenant_id)
  AND app.notes <> '';

-- name: AnonymizeExpiredAppointments :execrows
UPDATE appointments a
SET
    guest_name = 'مراجع',
    guest_phone = '',
    guest_lookup_hash = '',
    notes = '',
    updated_at = now()
WHERE a.tenant_id = sqlc.arg(tenant_id)
  AND a.id IN (
    SELECT app.id
    FROM appointments app
    JOIN appointment_slots s ON s.id = app.slot_id AND s.tenant_id = app.tenant_id
    WHERE app.tenant_id = sqlc.arg(tenant_id)
      AND (
          (s.starts_at < sqlc.arg(cutoff))
          OR (app.status = 'cancelled' AND COALESCE(app.cancelled_at, app.updated_at) < sqlc.arg(cutoff))
      )
      AND (app.guest_phone <> '' OR app.guest_name <> 'مراجع' OR app.guest_lookup_hash <> '' OR app.notes <> '')
    ORDER BY app.created_at ASC, app.id ASC
    LIMIT sqlc.arg(batch_limit)
);

-- name: CountPendingExpiredAppointments :one
SELECT count(*)::bigint
FROM appointments app
JOIN appointment_slots s ON s.id = app.slot_id AND s.tenant_id = app.tenant_id
WHERE app.tenant_id = sqlc.arg(tenant_id)
  AND (
      (s.starts_at < sqlc.arg(cutoff))
      OR (app.status = 'cancelled' AND COALESCE(app.cancelled_at, app.updated_at) < sqlc.arg(cutoff))
  )
  AND (app.guest_phone <> '' OR app.guest_name <> 'مراجع' OR app.guest_lookup_hash <> '' OR app.notes <> '');

-- name: PurgeExpiredBuyerOTPs :execrows
DELETE FROM buyer_otp_codes
WHERE buyer_otp_codes.tenant_id = sqlc.arg(tenant_id)
  AND buyer_otp_codes.id IN (
    SELECT o.id
    FROM buyer_otp_codes o
    WHERE o.tenant_id = sqlc.arg(tenant_id)
      AND (o.expires_at < sqlc.arg(cutoff) OR (o.consumed_at IS NOT NULL AND o.consumed_at < sqlc.arg(cutoff)))
    ORDER BY o.created_at ASC, o.id ASC
    LIMIT sqlc.arg(batch_limit)
);

-- name: CountPendingExpiredBuyerOTPs :one
SELECT count(*)::bigint
FROM buyer_otp_codes o
WHERE o.tenant_id = sqlc.arg(tenant_id)
  AND (o.expires_at < sqlc.arg(cutoff) OR (o.consumed_at IS NOT NULL AND o.consumed_at < sqlc.arg(cutoff)));

-- name: PurgeExpiredBuyerSessions :execrows
DELETE FROM buyer_sessions
WHERE buyer_sessions.tenant_id = sqlc.arg(tenant_id)
  AND buyer_sessions.id IN (
    SELECT s.id
    FROM buyer_sessions s
    WHERE s.tenant_id = sqlc.arg(tenant_id)
      AND s.expires_at < sqlc.arg(cutoff)
    ORDER BY s.created_at ASC, s.id ASC
    LIMIT sqlc.arg(batch_limit)
);

-- name: CountPendingExpiredBuyerSessions :one
SELECT count(*)::bigint
FROM buyer_sessions s
WHERE s.tenant_id = sqlc.arg(tenant_id)
  AND s.expires_at < sqlc.arg(cutoff);
