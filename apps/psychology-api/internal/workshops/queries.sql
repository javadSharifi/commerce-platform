-- name: CreateWorkshop :one
INSERT INTO workshops (
    tenant_id,
    title,
    slug,
    description,
    instructor_name,
    starts_at,
    ends_at,
    location,
    registration_deadline,
    capacity,
    price_rials,
    status,
    topic
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13
)
RETURNING *;

-- name: GetWorkshopByID :one
SELECT * FROM workshops
WHERE tenant_id = $1 AND id = $2;

-- name: GetWorkshopByIDForUpdate :one
SELECT * FROM workshops
WHERE tenant_id = $1 AND id = $2
FOR UPDATE;

-- name: GetWorkshopBySlug :one
SELECT * FROM workshops
WHERE tenant_id = $1 AND slug = $2;

-- name: ListWorkshops :many
SELECT * FROM workshops
WHERE tenant_id = $1
  AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status'))
ORDER BY starts_at DESC;

-- name: ListWorkshopsWithCounts :many
SELECT w.id, w.tenant_id, w.title, w.slug, w.description, w.instructor_name,
       w.starts_at, w.ends_at, w.location, w.registration_deadline,
       w.capacity, w.price_rials, w.status, w.created_at, w.updated_at, w.topic,
       COUNT(r.id) FILTER (WHERE r.status = 'confirmed')::bigint AS confirmed_count,
       COUNT(r.id) FILTER (
           WHERE r.status = 'confirmed'
              OR (r.status = 'pending_payment' AND r.expires_at > statement_timestamp())
       )::bigint AS active_count
FROM workshops w
LEFT JOIN workshop_registrations r
  ON r.tenant_id = w.tenant_id AND r.workshop_id = w.id
WHERE w.tenant_id = $1
  AND (sqlc.narg('status')::text IS NULL OR w.status = sqlc.narg('status'))
GROUP BY w.id
ORDER BY w.starts_at DESC;

-- name: ListPublishedWorkshops :many
SELECT * FROM workshops
WHERE tenant_id = $1
  AND status = 'published'
  AND ends_at >= now()
ORDER BY starts_at ASC;

-- name: ListPublishedWorkshopsWithCounts :many
SELECT w.id, w.tenant_id, w.title, w.slug, w.description, w.instructor_name,
       w.starts_at, w.ends_at, w.location, w.registration_deadline,
       w.capacity, w.price_rials, w.status, w.created_at, w.updated_at, w.topic,
       COUNT(r.id) FILTER (
           WHERE r.status = 'confirmed'
              OR (r.status = 'pending_payment' AND r.expires_at > statement_timestamp())
       )::bigint AS active_registrations
FROM workshops w
LEFT JOIN workshop_registrations r
  ON r.tenant_id = w.tenant_id AND r.workshop_id = w.id
WHERE w.tenant_id = $1
  AND w.status = 'published'
  AND w.ends_at >= now()
GROUP BY w.id
ORDER BY w.starts_at ASC;

-- name: UpdateWorkshop :one
UPDATE workshops
SET title = $3,
    slug = $4,
    description = $5,
    instructor_name = $6,
    starts_at = $7,
    ends_at = $8,
    location = $9,
    registration_deadline = $10,
    capacity = $11,
    price_rials = $12,
    topic = COALESCE(sqlc.narg('topic')::text, topic),
    updated_at = now()
WHERE tenant_id = $1 AND id = $2
RETURNING *;

-- name: UpdateWorkshopStatus :one
UPDATE workshops
SET status = $3,
    updated_at = now()
WHERE tenant_id = $1 AND id = $2
RETURNING *;

-- name: UpdateWorkshopCapacity :one
UPDATE workshops
SET capacity = $3,
    updated_at = now()
WHERE tenant_id = $1 AND id = $2
RETURNING *;

-- name: CountActiveRegistrations :one
SELECT COUNT(*)::bigint
FROM workshop_registrations
WHERE tenant_id = $1 AND workshop_id = $2
  AND (status = 'confirmed' OR (status = 'pending_payment' AND expires_at > statement_timestamp()));

-- name: CountConfirmedRegistrations :one
SELECT COUNT(*)::bigint
FROM workshop_registrations
WHERE tenant_id = $1 AND workshop_id = $2
  AND status = 'confirmed';

-- name: WorkshopHasConfirmedRegistration :one
SELECT EXISTS (
    SELECT FROM workshop_registrations r
    WHERE r.tenant_id = sqlc.arg(tenant_id) AND r.workshop_id = sqlc.arg(workshop_id)
      AND (r.status = 'confirmed' OR (r.status = 'cancelled' AND (r.expires_at IS NULL OR EXISTS (
          SELECT FROM purchases p WHERE p.tenant_id = r.tenant_id AND p.id = r.purchase_id
            AND p.item_type = 'workshop' AND p.item_id = r.workshop_id AND p.status = 'completed'
      ))))
) AS has_confirmed;

-- name: CreateRegistration :one
INSERT INTO workshop_registrations (
    tenant_id,
    workshop_id,
    guest_name,
    guest_phone,
    status,
    expires_at,
    purchase_id,
    guest_lookup_hash
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8
)
RETURNING *;

-- name: WorkshopReservationTime :one
SELECT GREATEST(clock_timestamp(), sqlc.arg(requested_at)::timestamptz)::timestamptz AS checked_at;

-- name: ReserveWorkshopSeat :one
WITH reservation_time AS MATERIALIZED (
    SELECT GREATEST(clock_timestamp(), sqlc.arg(requested_at)::timestamptz) AS held_at
)
INSERT INTO workshop_registrations (tenant_id, workshop_id, guest_name, guest_phone, status, expires_at, guest_lookup_hash)
SELECT w.tenant_id, w.id, sqlc.arg(guest_name), sqlc.arg(guest_phone),
       CASE WHEN w.price_rials = 0 THEN 'confirmed' ELSE 'pending_payment' END,
       CASE WHEN w.price_rials > 0 THEN LEAST(reservation_time.held_at + interval '15 minutes', w.registration_deadline) END,
       sqlc.arg(guest_lookup_hash)
FROM workshops w CROSS JOIN reservation_time
WHERE w.tenant_id = sqlc.arg(tenant_id) AND w.id = sqlc.arg(workshop_id)
  AND w.status = 'published' AND w.registration_deadline > reservation_time.held_at
RETURNING *;

-- name: GetRegistrationByID :one
SELECT * FROM workshop_registrations
WHERE tenant_id = $1 AND id = $2;

-- name: GetGuestWorkshopRegistration :one
SELECT r.id, r.workshop_id, w.title AS workshop_title, r.guest_name, r.expires_at,
       CASE 
            WHEN p.status = 'refund_required' THEN 'refund_required'
            WHEN p.status = 'refunded' THEN 'refunded'
            WHEN r.status = 'pending_payment' AND (r.expires_at IS NULL OR r.expires_at <= clock_timestamp())
            THEN 'expired' 
            ELSE r.status 
       END::text AS status
FROM workshop_registrations r 
JOIN workshops w ON w.tenant_id = r.tenant_id AND w.id = r.workshop_id
LEFT JOIN purchases p ON p.tenant_id = r.tenant_id AND p.id = r.purchase_id
WHERE r.tenant_id = $1 AND r.id = $2 AND r.guest_lookup_hash = $3;

-- name: GetRegistrationByIDForUpdate :one
SELECT * FROM workshop_registrations
WHERE tenant_id = $1 AND id = $2
FOR UPDATE;

-- name: LockWorkshopRegistration :one
SELECT * FROM workshop_registrations
WHERE tenant_id = $1 AND workshop_id = $2 AND id = $3
FOR UPDATE;

-- name: GetRegistrationByPurchaseID :one
SELECT * FROM workshop_registrations
WHERE tenant_id = $1 AND purchase_id = $2;

-- name: GetRegistrationByPurchaseIDForUpdate :one
SELECT * FROM workshop_registrations
WHERE tenant_id = $1 AND purchase_id = $2
FOR UPDATE;

-- name: GetRegistrationByLookupHash :one
SELECT * FROM workshop_registrations
WHERE tenant_id = $1 AND guest_lookup_hash = $2;

-- name: GetActiveRegistrationByPhone :one
SELECT * FROM workshop_registrations
WHERE tenant_id = $1 AND workshop_id = $2 AND guest_phone = $3
  AND (status = 'confirmed' OR (status = 'pending_payment' AND expires_at > now()))
LIMIT 1;

-- name: ListRegistrationsByWorkshop :many
SELECT * FROM workshop_registrations
WHERE tenant_id = $1 AND workshop_id = $2
ORDER BY created_at ASC;

-- name: UpdateRegistrationStatus :one
UPDATE workshop_registrations
SET status = sqlc.arg(status)::text,
    purchase_id = COALESCE($3, purchase_id),
    expires_at = CASE WHEN sqlc.arg(status)::text = 'confirmed' THEN NULL ELSE expires_at END,
    updated_at = now()
WHERE tenant_id = $1 AND id = $2
RETURNING *;

-- name: ExpirePendingRegistrations :execrows
UPDATE workshop_registrations
SET status = 'expired',
    updated_at = now()
WHERE status = 'pending_payment'
  AND expires_at <= now();

-- name: ExpireWorkshopHolds :execrows
UPDATE workshop_registrations
SET status = 'expired', updated_at = clock_timestamp()
WHERE tenant_id = sqlc.arg(tenant_id) AND workshop_id = sqlc.arg(workshop_id)
  AND status = 'pending_payment' AND (expires_at IS NULL OR expires_at <= sqlc.arg(cutoff)::timestamptz);

-- name: ExpireTenantWorkshopHolds :many
WITH expired_holds AS (
    SELECT r.id, r.workshop_id
    FROM workshop_registrations r
    WHERE r.tenant_id = sqlc.arg(tenant_id)
      AND r.status = 'pending_payment'
      AND r.expires_at IS NOT NULL
      AND r.expires_at <= sqlc.arg(cutoff)::timestamptz
    ORDER BY r.expires_at ASC, r.id ASC
    LIMIT sqlc.arg(batch_limit)
    FOR UPDATE SKIP LOCKED
), updated AS (
    UPDATE workshop_registrations wr
    SET status = 'expired',
        updated_at = clock_timestamp()
    FROM expired_holds eh
    WHERE wr.tenant_id = sqlc.arg(tenant_id)
      AND wr.id = eh.id
    RETURNING wr.workshop_id
)
SELECT workshop_id, count(*)::bigint AS expired_count
FROM updated
GROUP BY workshop_id;

-- name: CancelWorkshopRegistrations :one
WITH changed AS (
    UPDATE workshop_registrations AS r
    SET status = CASE WHEN r.status IN ('confirmed', 'cancelled') OR r.expires_at > statement_timestamp()
                      THEN 'cancelled' ELSE 'expired' END,
        -- A former confirmed registration has no active hold deadline.
        expires_at = CASE WHEN r.status IN ('confirmed', 'cancelled') THEN NULL ELSE r.expires_at END,
        updated_at = clock_timestamp()
    WHERE r.tenant_id = sqlc.arg(tenant_id) AND r.workshop_id = sqlc.arg(workshop_id)
      AND (sqlc.narg(registration_id)::uuid IS NULL OR r.id = sqlc.narg(registration_id)::uuid)
      AND (r.status IN ('confirmed', 'pending_payment') OR (r.status = 'cancelled' AND EXISTS (
          SELECT FROM purchases p WHERE p.tenant_id = r.tenant_id AND p.id = r.purchase_id
            AND p.item_type = 'workshop' AND p.item_id = r.workshop_id AND p.status = 'completed'
      )))
    RETURNING r.purchase_id
), refunds AS (
    UPDATE purchases p SET status = 'refund_required', updated_at = clock_timestamp()
    WHERE p.tenant_id = sqlc.arg(tenant_id) AND p.item_type = 'workshop' AND p.item_id = sqlc.arg(workshop_id)
      AND p.status = 'completed'
      AND p.id IN (SELECT c.purchase_id FROM changed c)
)
SELECT count(*)::bigint AS changed_registrations FROM changed;
