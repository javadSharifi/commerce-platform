-- name: GetTenantSummaryMetrics :one
WITH ws AS (
    SELECT
        COUNT(*)::bigint AS total_workshops,
        COUNT(*) FILTER (WHERE w.status = 'published')::bigint AS published_workshops,
        COUNT(*) FILTER (WHERE w.status = 'draft')::bigint AS draft_workshops,
        COUNT(*) FILTER (WHERE w.status = 'closed')::bigint AS closed_workshops,
        COUNT(*) FILTER (WHERE w.status = 'cancelled')::bigint AS cancelled_workshops
    FROM workshops AS w
    WHERE w.tenant_id = sqlc.arg(tenant_id)
),
reg AS (
    SELECT
        COUNT(*)::bigint AS total_registrations,
        COUNT(*) FILTER (WHERE r.status = 'confirmed')::bigint AS confirmed_registrations,
        COUNT(*) FILTER (WHERE r.status = 'pending')::bigint AS pending_registrations,
        COUNT(*) FILTER (WHERE r.status = 'cancelled')::bigint AS cancelled_registrations
    FROM workshop_registrations AS r
    WHERE r.tenant_id = sqlc.arg(tenant_id)
),
th AS (
    SELECT COUNT(*)::bigint AS active_therapists
    FROM therapists AS t
    WHERE t.tenant_id = sqlc.arg(tenant_id) AND t.is_active = true AND t.deleted_at IS NULL
),
sl AS (
    SELECT
        COUNT(*)::bigint AS total_slots,
        COUNT(*) FILTER (WHERE s.status = 'available')::bigint AS available_slots,
        COUNT(*) FILTER (WHERE s.status = 'booked')::bigint AS booked_slots,
        COUNT(*) FILTER (WHERE s.status = 'held')::bigint AS held_slots
    FROM appointment_slots AS s
    WHERE s.tenant_id = sqlc.arg(tenant_id)
),
ap AS (
    SELECT
        COUNT(*)::bigint AS total_appointments,
        COUNT(*) FILTER (WHERE a.status = 'confirmed')::bigint AS confirmed_appointments,
        COUNT(*) FILTER (WHERE a.status = 'pending')::bigint AS pending_appointments,
        COUNT(*) FILTER (WHERE a.status = 'completed')::bigint AS completed_appointments,
        COUNT(*) FILTER (WHERE a.status = 'cancelled')::bigint AS cancelled_appointments
    FROM appointments AS a
    WHERE a.tenant_id = sqlc.arg(tenant_id)
),
c AS (
    SELECT
        COUNT(*)::bigint AS total_courses,
        COUNT(*) FILTER (WHERE crs.status = 'published')::bigint AS published_courses,
        COUNT(*) FILTER (WHERE crs.status = 'draft')::bigint AS draft_courses,
        COUNT(*) FILTER (WHERE crs.status = 'archived')::bigint AS archived_courses
    FROM courses AS crs
    WHERE crs.tenant_id = sqlc.arg(tenant_id)
),
l AS (
    SELECT COUNT(*)::bigint AS total_lessons
    FROM course_lessons AS cl
    WHERE cl.tenant_id = sqlc.arg(tenant_id)
),
ent AS (
    SELECT
        COUNT(*)::bigint AS total_entitlements,
        COUNT(*) FILTER (WHERE ce.status = 'active')::bigint AS active_entitlements,
        COUNT(*) FILTER (WHERE ce.status = 'revoked')::bigint AS revoked_entitlements,
        COUNT(*) FILTER (WHERE ce.status = 'pending')::bigint AS pending_entitlements
    FROM course_entitlements AS ce
    WHERE ce.tenant_id = sqlc.arg(tenant_id)
),
fin AS (
    SELECT
        COUNT(*)::bigint AS total_purchases,
        COUNT(*) FILTER (WHERE p.status = 'completed')::bigint AS completed_purchases,
        COUNT(*) FILTER (WHERE p.status = 'pending')::bigint AS pending_purchases,
        COUNT(*) FILTER (WHERE p.status = 'failed')::bigint AS failed_purchases,
        COUNT(*) FILTER (WHERE p.status = 'refund_required')::bigint AS refund_required_purchases,
        COUNT(*) FILTER (WHERE p.status = 'refunded')::bigint AS refunded_purchases,
        COALESCE(SUM(p.amount_rials) FILTER (WHERE p.status IN ('completed', 'refunded', 'refund_required')), 0)::bigint AS gross_revenue_rials,
        COALESCE(SUM(p.amount_rials) FILTER (WHERE p.status = 'completed' AND p.item_type = 'workshop'), 0)::bigint AS workshop_revenue_rials,
        COALESCE(SUM(p.amount_rials) FILTER (WHERE p.status = 'completed' AND p.item_type = 'course'), 0)::bigint AS course_revenue_rials
    FROM purchases AS p
    WHERE p.tenant_id = sqlc.arg(tenant_id)
),
att AS (
    SELECT
        COUNT(*)::bigint AS total_attempts,
        COUNT(*) FILTER (WHERE pa.status = 'initiated')::bigint AS initiated_attempts,
        COUNT(*) FILTER (WHERE pa.status = 'verified')::bigint AS verified_attempts,
        COUNT(*) FILTER (WHERE pa.status = 'failed')::bigint AS failed_attempts
    FROM payment_attempts AS pa
    WHERE pa.tenant_id = sqlc.arg(tenant_id)
),
med AS (
    SELECT
        COUNT(*)::bigint AS total_assets,
        COALESCE(SUM(ma.size_bytes), 0)::bigint AS total_bytes,
        COALESCE(SUM(ma.size_bytes) FILTER (WHERE ma.access_class = 'public'), 0)::bigint AS public_bytes,
        COALESCE(SUM(ma.size_bytes) FILTER (WHERE ma.access_class = 'course_private'), 0)::bigint AS course_private_bytes,
        COUNT(*) FILTER (WHERE ma.mime_type LIKE 'video/%')::bigint AS video_count,
        COUNT(*) FILTER (WHERE ma.mime_type LIKE 'audio/%')::bigint AS audio_count,
        COUNT(*) FILTER (WHERE ma.mime_type LIKE 'image/%')::bigint AS image_count
    FROM media_assets AS ma
    WHERE ma.tenant_id = sqlc.arg(tenant_id) AND ma.validation_status = 'verified'
)
SELECT
    ws.total_workshops, ws.published_workshops, ws.draft_workshops, ws.closed_workshops, ws.cancelled_workshops,
    reg.total_registrations, reg.confirmed_registrations, reg.pending_registrations, reg.cancelled_registrations,
    th.active_therapists,
    sl.total_slots, sl.available_slots, sl.booked_slots, sl.held_slots,
    ap.total_appointments, ap.confirmed_appointments, ap.pending_appointments, ap.completed_appointments, ap.cancelled_appointments,
    c.total_courses, c.published_courses, c.draft_courses, c.archived_courses,
    l.total_lessons,
    ent.total_entitlements, ent.active_entitlements, ent.revoked_entitlements, ent.pending_entitlements,
    fin.total_purchases, fin.completed_purchases, fin.pending_purchases, fin.failed_purchases, fin.refund_required_purchases, fin.refunded_purchases,
    fin.gross_revenue_rials, fin.workshop_revenue_rials, fin.course_revenue_rials,
    att.total_attempts, att.initiated_attempts, att.verified_attempts, att.failed_attempts,
    med.total_assets, med.total_bytes, med.public_bytes, med.course_private_bytes, med.video_count, med.audio_count, med.image_count
FROM ws, reg, th, sl, ap, c, l, ent, fin, att, med;

-- name: GetWorkshopMetrics :one
SELECT
    COUNT(*)::bigint AS total_workshops,
    COUNT(*) FILTER (WHERE status = 'published')::bigint AS published_workshops,
    COUNT(*) FILTER (WHERE status = 'draft')::bigint AS draft_workshops,
    COUNT(*) FILTER (WHERE status = 'closed')::bigint AS closed_workshops,
    COUNT(*) FILTER (WHERE status = 'cancelled')::bigint AS cancelled_workshops
FROM workshops
WHERE tenant_id = $1;

-- name: GetRegistrationMetrics :one
SELECT
    COUNT(*)::bigint AS total_registrations,
    COUNT(*) FILTER (WHERE status = 'confirmed')::bigint AS confirmed_registrations,
    COUNT(*) FILTER (WHERE status = 'pending')::bigint AS pending_registrations,
    COUNT(*) FILTER (WHERE status = 'cancelled')::bigint AS cancelled_registrations
FROM workshop_registrations
WHERE tenant_id = $1;

-- name: GetTherapistCount :one
SELECT COUNT(*)::bigint AS active_therapists
FROM therapists
WHERE tenant_id = $1 AND is_active = true AND deleted_at IS NULL;

-- name: GetSlotMetrics :one
SELECT
    COUNT(*)::bigint AS total_slots,
    COUNT(*) FILTER (WHERE status = 'available')::bigint AS available_slots,
    COUNT(*) FILTER (WHERE status = 'booked')::bigint AS booked_slots,
    COUNT(*) FILTER (WHERE status = 'held')::bigint AS held_slots
FROM appointment_slots
WHERE tenant_id = $1;

-- name: GetAppointmentMetrics :one
SELECT
    COUNT(*)::bigint AS total_appointments,
    COUNT(*) FILTER (WHERE status = 'confirmed')::bigint AS confirmed_appointments,
    COUNT(*) FILTER (WHERE status = 'pending')::bigint AS pending_appointments,
    COUNT(*) FILTER (WHERE status = 'completed')::bigint AS completed_appointments,
    COUNT(*) FILTER (WHERE status = 'cancelled')::bigint AS cancelled_appointments
FROM appointments
WHERE tenant_id = $1;

-- name: GetCourseMetrics :one
SELECT
    COUNT(*)::bigint AS total_courses,
    COUNT(*) FILTER (WHERE status = 'published')::bigint AS published_courses,
    COUNT(*) FILTER (WHERE status = 'draft')::bigint AS draft_courses,
    COUNT(*) FILTER (WHERE status = 'archived')::bigint AS archived_courses
FROM courses
WHERE tenant_id = $1;

-- name: GetLessonCount :one
SELECT COUNT(*)::bigint AS total_lessons
FROM course_lessons
WHERE tenant_id = $1;

-- name: GetEntitlementMetrics :one
SELECT
    COUNT(*)::bigint AS total_entitlements,
    COUNT(*) FILTER (WHERE status = 'active')::bigint AS active_entitlements,
    COUNT(*) FILTER (WHERE status = 'revoked')::bigint AS revoked_entitlements,
    COUNT(*) FILTER (WHERE status = 'pending')::bigint AS pending_entitlements
FROM course_entitlements
WHERE tenant_id = $1;

-- name: GetFinancialMetrics :one
SELECT
    COUNT(*)::bigint AS total_purchases,
    COUNT(*) FILTER (WHERE status = 'completed')::bigint AS completed_purchases,
    COUNT(*) FILTER (WHERE status = 'pending')::bigint AS pending_purchases,
    COUNT(*) FILTER (WHERE status = 'failed')::bigint AS failed_purchases,
    COUNT(*) FILTER (WHERE status = 'refund_required')::bigint AS refund_required_purchases,
    COUNT(*) FILTER (WHERE status = 'refunded')::bigint AS refunded_purchases,
    COALESCE(SUM(amount_rials) FILTER (WHERE status IN ('completed', 'refunded', 'refund_required')), 0)::bigint AS gross_revenue_rials,
    COALESCE(SUM(amount_rials) FILTER (WHERE status = 'completed' AND item_type = 'workshop'), 0)::bigint AS workshop_revenue_rials,
    COALESCE(SUM(amount_rials) FILTER (WHERE status = 'completed' AND item_type = 'course'), 0)::bigint AS course_revenue_rials
FROM purchases
WHERE tenant_id = $1;

-- name: GetRefundMetrics :one
SELECT
    COUNT(*)::bigint AS total_refunds,
    COALESCE(SUM(amount_rials), 0)::bigint AS total_refunded_rials
FROM refunds
WHERE tenant_id = $1;

-- name: GetPaymentAttemptMetrics :one
SELECT
    COUNT(*)::bigint AS total_attempts,
    COUNT(*) FILTER (WHERE status = 'initiated')::bigint AS initiated_attempts,
    COUNT(*) FILTER (WHERE status = 'verified')::bigint AS verified_attempts,
    COUNT(*) FILTER (WHERE status = 'failed')::bigint AS failed_attempts
FROM payment_attempts
WHERE tenant_id = $1;

-- name: GetMediaMetrics :one
SELECT
    COUNT(*)::bigint AS total_assets,
    COALESCE(SUM(size_bytes), 0)::bigint AS total_bytes,
    COALESCE(SUM(size_bytes) FILTER (WHERE access_class = 'public'), 0)::bigint AS public_bytes,
    COALESCE(SUM(size_bytes) FILTER (WHERE access_class = 'course_private'), 0)::bigint AS course_private_bytes,
    COUNT(*) FILTER (WHERE mime_type LIKE 'video/%')::bigint AS video_count,
    COUNT(*) FILTER (WHERE mime_type LIKE 'audio/%')::bigint AS audio_count,
    COUNT(*) FILTER (WHERE mime_type LIKE 'image/%')::bigint AS image_count
FROM media_assets
WHERE tenant_id = $1 AND validation_status = 'verified';
