-- apps/psychology-api/internal/platform/cache/queries.sql

-- name: InsertOutboxEvent :exec
INSERT INTO outbox_events (
    tenant_id,
    event_type,
    payload,
    status,
    retry_count,
    created_at
) VALUES ($1, $2, $3, 'pending', 0, now());

-- name: ClaimOutboxEvents :many
WITH claimable AS (
    SELECT oe.id
    FROM outbox_events oe
    WHERE (
        (oe.status = 'pending' AND (oe.next_retry_at IS NULL OR oe.next_retry_at <= now()))
        OR (oe.status = 'processing' AND oe.lease_expires_at IS NOT NULL AND oe.lease_expires_at <= now())
    )
    ORDER BY oe.created_at ASC
    LIMIT $1
    FOR UPDATE SKIP LOCKED
)
UPDATE outbox_events AS target
SET
    status = 'processing',
    claimed_by = sqlc.arg('claimed_by')::text,
    lease_expires_at = sqlc.arg('lease_expires_at')::timestamptz
FROM claimable
WHERE target.id = claimable.id
RETURNING
    target.id,
    target.tenant_id,
    target.event_type,
    target.payload,
    target.status,
    target.retry_count,
    target.last_error,
    target.created_at,
    target.processed_at,
    target.claimed_by,
    target.lease_expires_at,
    target.next_retry_at;

-- name: CompleteClaimedOutboxEvent :execrows
UPDATE outbox_events
SET
    status = 'completed',
    processed_at = now(),
    claimed_by = NULL,
    lease_expires_at = NULL,
    next_retry_at = NULL
WHERE id = $1
  AND status = 'processing'
  AND claimed_by = sqlc.arg('claimed_by')::text
  AND (lease_expires_at IS NULL OR lease_expires_at > now());

-- name: FailClaimedOutboxEvent :execrows
UPDATE outbox_events
SET
    status = sqlc.arg('next_status')::text,
    retry_count = sqlc.arg('retry_count')::int,
    last_error = sqlc.arg('last_error')::text,
    claimed_by = NULL,
    lease_expires_at = NULL,
    next_retry_at = sqlc.narg('next_retry_at')::timestamptz
WHERE id = sqlc.arg('id')::uuid
  AND status = 'processing'
  AND claimed_by = sqlc.arg('claimed_by')::text
  AND (lease_expires_at IS NULL OR lease_expires_at > now());

-- name: GetOutboxMetrics :one
SELECT
    COUNT(*) FILTER (WHERE status = 'pending')::bigint AS pending_count,
    COUNT(*) FILTER (WHERE status = 'processing')::bigint AS processing_count,
    COUNT(*) FILTER (WHERE status = 'failed')::bigint AS failed_count,
    COALESCE(
        FLOOR(EXTRACT(EPOCH FROM (now() - MIN(created_at) FILTER (WHERE status IN ('pending', 'processing'))))),
        0
    )::bigint AS oldest_unprocessed_age_seconds
FROM outbox_events;
