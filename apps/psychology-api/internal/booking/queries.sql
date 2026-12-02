-- Therapist queries
-- name: CreateTherapist :one
INSERT INTO therapists (
    tenant_id,
    user_id,
    name,
    slug,
    title,
    bio,
    avatar_asset_id,
    session_duration_minutes,
    is_active,
    specialty_category,
    supports_online,
    license_number,
    supports_phone,
    profile_details
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, COALESCE(sqlc.arg(profile_details)::jsonb, '{}'::jsonb)
)
RETURNING *;

-- name: GetTherapistByID :one
SELECT * FROM therapists
WHERE tenant_id = $1 AND id = $2 AND deleted_at IS NULL;

-- name: LockScheduleTherapist :one
SELECT * FROM therapists
WHERE tenant_id = $1 AND id = $2 AND deleted_at IS NULL
FOR NO KEY UPDATE;

-- name: GetTherapistBySlug :one
SELECT * FROM therapists
WHERE tenant_id = $1 AND slug = $2 AND deleted_at IS NULL;

-- name: GetTherapistByUserID :one
SELECT * FROM therapists
WHERE tenant_id = $1 AND user_id = $2 AND deleted_at IS NULL;

-- name: ListTherapists :many
SELECT * FROM therapists
WHERE tenant_id = $1 AND deleted_at IS NULL
ORDER BY created_at ASC;

-- name: ListActiveTherapists :many
SELECT * FROM therapists
WHERE tenant_id = $1 AND is_active = true AND deleted_at IS NULL
ORDER BY name ASC;

-- name: ListActiveTherapistsWithNextSlot :many
SELECT t.*, ns.starts_at AS next_available_slot_at
FROM therapists t
LEFT JOIN LATERAL (
    SELECT s.starts_at
    FROM appointment_slots s
    WHERE s.tenant_id = t.tenant_id
      AND s.therapist_id = t.id
      AND s.status = 'available'
      AND s.starts_at > clock_timestamp()
    ORDER BY s.starts_at ASC
    LIMIT 1
) ns ON true
WHERE t.tenant_id = $1 AND t.is_active = true AND t.deleted_at IS NULL
ORDER BY t.name ASC;

-- name: UpdateTherapist :one
UPDATE therapists
SET user_id = $3,
    name = $4,
    slug = $5,
    title = $6,
    bio = $7,
    avatar_asset_id = $8,
    session_duration_minutes = $9,
    is_active = $10,
    specialty_category = $11,
    supports_online = $12,
    license_number = $13,
    supports_phone = $14,
    profile_details = COALESCE(sqlc.arg(profile_details)::jsonb, '{}'::jsonb),
    updated_at = now()
WHERE tenant_id = $1 AND id = $2 AND deleted_at IS NULL
RETURNING *;

-- name: SoftDeleteTherapist :exec
UPDATE therapists
SET deleted_at = now(),
    updated_at = now()
WHERE tenant_id = $1 AND id = $2 AND deleted_at IS NULL;

-- Therapist review queries
-- name: CreateTherapistReview :one
INSERT INTO therapist_reviews (
    tenant_id,
    therapist_id,
    author_name,
    author_phone,
    rating,
    comment,
    status
) VALUES (
    $1, $2, $3, $4, $5, $6, 'pending'
)
RETURNING *;

-- name: ListApprovedTherapistReviews :many
SELECT id, therapist_id, author_name, rating, comment, created_at
FROM therapist_reviews
WHERE tenant_id = $1 AND therapist_id = $2 AND status = 'approved'
ORDER BY created_at DESC
LIMIT $3;

-- name: GetTherapistRatingSummary :one
SELECT
    COUNT(*)::bigint AS review_count,
    COALESCE(ROUND(AVG(rating)::numeric, 1), 0)::float8 AS average_rating
FROM therapist_reviews
WHERE tenant_id = $1 AND therapist_id = $2 AND status = 'approved';

-- name: ListAdminTherapistReviews :many
SELECT r.*, t.name AS therapist_name
FROM therapist_reviews r
JOIN therapists t ON t.tenant_id = r.tenant_id AND t.id = r.therapist_id
WHERE r.tenant_id = $1
  AND ($2::uuid IS NULL OR r.therapist_id = $2)
  AND ($3::text = '' OR r.status = $3)
ORDER BY r.created_at DESC
LIMIT $4;

-- name: UpdateTherapistReviewStatus :one
UPDATE therapist_reviews
SET status = $3,
    updated_at = now()
WHERE tenant_id = $1 AND id = $2
RETURNING *;

-- Working hours queries
-- name: ListWorkingHoursByTherapist :many
SELECT * FROM therapist_working_hours
WHERE tenant_id = $1 AND therapist_id = $2
ORDER BY day_of_week ASC, start_time ASC;

-- name: DeleteWorkingHoursByTherapist :exec
DELETE FROM therapist_working_hours
WHERE tenant_id = $1 AND therapist_id = $2;

-- name: CreateWorkingHour :one
INSERT INTO therapist_working_hours (
    tenant_id,
    therapist_id,
    day_of_week,
    start_time,
    end_time,
    is_active
) VALUES (
    $1, $2, $3, $4, $5, $6
)
RETURNING *;

-- Schedule exceptions queries
-- name: ListScheduleExceptionsByTherapist :many
SELECT * FROM therapist_schedule_exceptions
WHERE tenant_id = $1 AND therapist_id = $2
ORDER BY date ASC, start_time ASC;

-- name: GetScheduleExceptionByID :one
SELECT * FROM therapist_schedule_exceptions
WHERE tenant_id = $1 AND id = $2;

-- name: CreateScheduleException :one
INSERT INTO therapist_schedule_exceptions (
    tenant_id,
    therapist_id,
    date,
    is_unavailable,
    start_time,
    end_time,
    reason
) VALUES (
    $1, $2, $3, $4, $5, $6, $7
)
RETURNING *;

-- name: DeleteScheduleException :exec
DELETE FROM therapist_schedule_exceptions
WHERE tenant_id = $1 AND id = $2;

-- Appointment slots queries
-- name: CreateAppointmentSlot :one
INSERT INTO appointment_slots (
    tenant_id,
    therapist_id,
    starts_at,
    ends_at,
    status
) VALUES (
    $1, $2, $3, $4, $5
)
RETURNING *;

-- name: GenerateScheduleSlot :execrows
INSERT INTO appointment_slots (tenant_id, therapist_id, starts_at, ends_at, status)
SELECT sqlc.arg(tenant_id), sqlc.arg(therapist_id), sqlc.arg(starts_at), sqlc.arg(ends_at), 'available'
WHERE sqlc.arg(starts_at)::timestamptz > clock_timestamp()
  AND NOT EXISTS (
    SELECT FROM appointment_slots s
    WHERE s.tenant_id = sqlc.arg(tenant_id) AND s.therapist_id = sqlc.arg(therapist_id)
      AND s.starts_at < sqlc.arg(ends_at)::timestamptz AND s.ends_at > sqlc.arg(starts_at)::timestamptz
      AND (s.status <> 'blocked'
           OR NOT EXISTS (SELECT FROM appointments a WHERE a.tenant_id = s.tenant_id AND a.slot_id = s.id)
           OR EXISTS (SELECT FROM appointments a WHERE a.tenant_id = s.tenant_id AND a.slot_id = s.id
                      AND a.status IN ('pending', 'confirmed', 'completed')))
  )
ON CONFLICT (tenant_id, therapist_id, starts_at) DO UPDATE
SET status = 'available', updated_at = clock_timestamp()
WHERE appointment_slots.status = 'blocked' AND appointment_slots.ends_at = EXCLUDED.ends_at;

-- name: GetAppointmentSlotByID :one
SELECT * FROM appointment_slots
WHERE tenant_id = $1 AND id = $2;

-- name: GetAppointmentSlotByIDForUpdate :one
SELECT * FROM appointment_slots
WHERE tenant_id = $1 AND id = $2
FOR UPDATE;

-- name: ListSlotsByTherapist :many
SELECT * FROM appointment_slots
WHERE tenant_id = $1 AND therapist_id = $2
  AND starts_at >= $3 AND ends_at <= $4
ORDER BY starts_at ASC;

-- name: ListAvailableSlots :many
SELECT * FROM appointment_slots
WHERE tenant_id = $1 AND therapist_id = $2
  AND status = 'available'
  AND starts_at >= $3 AND starts_at <= $4
ORDER BY starts_at ASC;

-- name: DeleteFutureAvailableSlots :exec
DELETE FROM appointment_slots
WHERE tenant_id = $1 AND therapist_id = $2
  AND status = 'available'
  AND starts_at >= $3;

-- name: InvalidateScheduleSlots :exec
WITH targets AS MATERIALIZED (
    SELECT s.id, EXISTS (
        SELECT FROM appointments a WHERE a.tenant_id = s.tenant_id AND a.slot_id = s.id
    ) AS referenced
    FROM appointment_slots s
    WHERE s.tenant_id = sqlc.arg(tenant_id) AND s.therapist_id = sqlc.arg(therapist_id)
      AND s.status = 'available' AND s.starts_at > clock_timestamp()
      AND (sqlc.narg(range_start)::timestamptz IS NULL OR s.ends_at > sqlc.narg(range_start)::timestamptz)
      AND (sqlc.narg(range_end)::timestamptz IS NULL OR s.starts_at < sqlc.narg(range_end)::timestamptz)
    ORDER BY s.id
    FOR UPDATE OF s
), retained AS (
    UPDATE appointment_slots AS s SET status = 'blocked', updated_at = clock_timestamp()
    FROM targets t WHERE s.tenant_id = sqlc.arg(tenant_id) AND s.id = t.id AND t.referenced
)
DELETE FROM appointment_slots AS s USING targets t
WHERE s.tenant_id = sqlc.arg(tenant_id) AND s.id = t.id AND NOT t.referenced;

-- name: UpdateSlotStatus :one
UPDATE appointment_slots
SET status = $3,
    updated_at = now()
WHERE tenant_id = $1 AND id = $2
RETURNING *;

-- Appointments queries
-- name: ReserveFutureAppointmentSlot :one
UPDATE appointment_slots
SET status = 'reserved',
    updated_at = clock_timestamp()
WHERE tenant_id = $1 AND id = $2 AND therapist_id = $3
  AND status = 'available'
  AND starts_at > GREATEST(sqlc.arg(requested_at)::timestamptz, clock_timestamp())
RETURNING *;

-- name: CreateAppointment :one
INSERT INTO appointments (
    tenant_id,
    therapist_id,
    slot_id,
    status,
    guest_name,
    guest_phone,
    guest_lookup_hash,
    notes,
    expires_at,
    session_mode
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10
)
RETURNING *;

-- name: GetAppointmentByID :one
SELECT * FROM appointments
WHERE tenant_id = $1 AND id = $2;

-- name: GetAppointmentByIDForUpdate :one
SELECT * FROM appointments
WHERE tenant_id = $1 AND id = $2
FOR UPDATE;

-- name: GetAppointmentBySlotID :one
SELECT * FROM appointments
WHERE tenant_id = $1 AND slot_id = $2
  AND status IN ('pending', 'confirmed', 'completed');

-- name: UpdateAppointmentStatus :one
UPDATE appointments
SET status = $3,
    confirmed_at = CASE WHEN $3 = 'confirmed' THEN now() ELSE confirmed_at END,
    cancelled_at = CASE WHEN $3 = 'cancelled' THEN now() ELSE cancelled_at END,
    cancellation_reason = CASE WHEN $3 = 'cancelled' THEN $4 ELSE cancellation_reason END,
    updated_at = now()
WHERE tenant_id = $1 AND id = $2
RETURNING *;

-- name: ListAppointmentsByTherapist :many
SELECT * FROM appointments
WHERE tenant_id = $1 AND therapist_id = $2
ORDER BY created_at DESC;

-- name: TransitionAppointment :one
UPDATE appointments AS a
SET status = sqlc.arg(next_status)::text,
    confirmed_at = CASE WHEN sqlc.arg(next_status)::text = 'confirmed' THEN clock_timestamp() ELSE a.confirmed_at END,
    cancelled_at = CASE WHEN sqlc.arg(next_status)::text = 'cancelled' THEN clock_timestamp() ELSE a.cancelled_at END,
    cancellation_reason = CASE WHEN sqlc.arg(next_status)::text = 'cancelled' THEN sqlc.arg(reason)::text ELSE a.cancellation_reason END,
    updated_at = clock_timestamp()
FROM appointment_slots AS s
WHERE a.tenant_id = sqlc.arg(tenant_id) AND a.id = sqlc.arg(id)
  AND a.status = sqlc.arg(expected_status)::text
  AND s.tenant_id = a.tenant_id AND s.id = a.slot_id AND s.therapist_id = a.therapist_id
  AND CASE sqlc.arg(next_status)::text
    WHEN 'confirmed' THEN a.status = 'pending'
      AND LEAST(a.expires_at, s.starts_at) > GREATEST(sqlc.arg(requested_at)::timestamptz, clock_timestamp())
    WHEN 'cancelled' THEN a.status IN ('pending', 'confirmed')
      AND s.starts_at > GREATEST(sqlc.arg(requested_at)::timestamptz, clock_timestamp())
    WHEN 'expired' THEN a.status = 'pending'
      AND a.expires_at <= GREATEST(sqlc.arg(requested_at)::timestamptz, clock_timestamp())
    ELSE false
  END
RETURNING a.*;

-- name: TransitionAppointmentSlot :execrows
UPDATE appointment_slots
SET status = sqlc.arg(next_status)::text, updated_at = clock_timestamp()
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id)
  AND therapist_id = sqlc.arg(therapist_id) AND status = sqlc.arg(expected_status)::text;

-- name: ListExpiredPendingAppointments :many
SELECT * FROM appointments
WHERE tenant_id = $1 AND status = 'pending' AND expires_at <= $2;

-- Appointment Status History queries
-- name: CreateAppointmentStatusHistory :one
INSERT INTO appointment_status_history (
    tenant_id,
    appointment_id,
    from_status,
    to_status,
    action,
    actor_type,
    actor_id,
    reason,
    metadata,
    created_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, clock_timestamp()
)
RETURNING *;

-- name: ListAppointmentHistory :many
SELECT * FROM appointment_status_history
WHERE tenant_id = $1 AND appointment_id = $2
ORDER BY created_at ASC;

-- name: GetAppointmentDetail :one
SELECT a.*, t.name as therapist_name, s.starts_at, s.ends_at
FROM appointments a
JOIN therapists t ON t.tenant_id = a.tenant_id AND t.id = a.therapist_id
JOIN appointment_slots s ON s.tenant_id = a.tenant_id AND s.id = a.slot_id
WHERE a.tenant_id = $1 AND a.id = $2;

-- name: ListAdminAppointments :many
SELECT a.*, t.name as therapist_name, s.starts_at, s.ends_at
FROM appointments a
JOIN therapists t ON t.tenant_id = a.tenant_id AND t.id = a.therapist_id
JOIN appointment_slots s ON s.tenant_id = a.tenant_id AND s.id = a.slot_id
WHERE a.tenant_id = $1
  AND (sqlc.narg('therapist_id')::uuid IS NULL OR a.therapist_id = sqlc.narg('therapist_id'))
  AND (sqlc.narg('status')::text IS NULL OR a.status = sqlc.narg('status'))
ORDER BY a.created_at DESC;

-- name: UpdateAppointmentSlot :one
UPDATE appointments
SET slot_id = $3,
    updated_at = now()
WHERE tenant_id = $1 AND id = $2
RETURNING *;

-- name: LockRescheduleSlots :many
SELECT * FROM appointment_slots
WHERE tenant_id = sqlc.arg(tenant_id)
  AND id IN (sqlc.arg(old_slot_id), sqlc.arg(new_slot_id))
ORDER BY id
FOR UPDATE;

-- name: MoveAppointment :execrows
UPDATE appointments AS a
SET slot_id = new_slot.id,
    status = 'confirmed',
    confirmed_at = CASE WHEN a.status = 'pending' THEN clock_timestamp() ELSE a.confirmed_at END,
    updated_at = clock_timestamp()
FROM appointment_slots AS old_slot, appointment_slots AS new_slot
WHERE a.tenant_id = sqlc.arg(tenant_id) AND a.id = sqlc.arg(id)
  AND a.status = sqlc.arg(expected_status)::text AND a.status IN ('pending', 'confirmed')
  AND old_slot.tenant_id = a.tenant_id AND old_slot.id = a.slot_id AND old_slot.therapist_id = a.therapist_id
  AND new_slot.tenant_id = a.tenant_id AND new_slot.id = sqlc.arg(new_slot_id) AND new_slot.therapist_id = a.therapist_id
  AND old_slot.id <> new_slot.id
  AND new_slot.starts_at > GREATEST(sqlc.arg(requested_at)::timestamptz, clock_timestamp())
  AND (a.status = 'confirmed' OR LEAST(a.expires_at, old_slot.starts_at)
       > GREATEST(sqlc.arg(requested_at)::timestamptz, clock_timestamp()));


