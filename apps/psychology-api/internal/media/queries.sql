-- apps/psychology-api/internal/media/queries.sql

-- name: CreateMediaUpload :one
INSERT INTO media_uploads (
    id,
    tenant_id,
    staging_key,
    original_name,
    access_class,
    expected_mime_type,
    expected_size_bytes,
    expires_at,
    status,
    initiated_by,
    final_asset_id,
    final_storage_key
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, 'reserved', $9, $10, $11
)
RETURNING *;

-- name: GetMediaUploadByID :one
SELECT * FROM media_uploads
WHERE tenant_id = $1 AND id = $2;

-- name: GetMediaUploadForFinalization :one
SELECT
    id,
    tenant_id,
    staging_key,
    original_name,
    access_class,
    expected_mime_type,
    expected_size_bytes,
    expires_at,
    status,
    initiated_by,
    created_at,
    final_asset_id,
    final_storage_key,
    claim_token,
    claim_expires_at,
    staging_cleaned_at,
    failure_code,
    failure_message,
    updated_at,
    (expires_at <= now())::boolean AS is_expired,
    (claim_expires_at IS NOT NULL AND claim_expires_at > now())::boolean AS is_claim_active
FROM media_uploads
WHERE tenant_id = $1 AND id = $2
FOR UPDATE;

-- name: GetMediaUploadByStagingKey :one
SELECT * FROM media_uploads
WHERE tenant_id = $1 AND staging_key = $2;

-- name: ClaimMediaUploadForFinalization :one
UPDATE media_uploads
SET status = 'finalizing',
    claim_token = sqlc.arg('claim_token')::uuid,
    claim_expires_at = now() + make_interval(secs => sqlc.arg('claim_ttl_seconds')::double precision),
    final_asset_id = COALESCE(final_asset_id, sqlc.arg('fallback_asset_id')::uuid),
    final_storage_key = COALESCE(final_storage_key, sqlc.arg('fallback_storage_key')::text),
    updated_at = now()
WHERE tenant_id = sqlc.arg('tenant_id')::uuid
  AND id = sqlc.arg('id')::uuid
  AND (
      status = 'reserved'
      OR (status = 'finalizing' AND (claim_expires_at IS NULL OR claim_expires_at <= now()))
  )
  AND expires_at > now()
RETURNING *;

-- name: ReleaseMediaUploadFinalizationClaim :exec
UPDATE media_uploads
SET status = 'reserved',
    claim_token = NULL,
    claim_expires_at = NULL,
    updated_at = now()
WHERE tenant_id = $1 AND id = $2 AND status = 'finalizing' AND claim_token = $3;

-- name: MarkMediaUploadFailed :exec
UPDATE media_uploads
SET status = 'failed',
    claim_token = NULL,
    claim_expires_at = NULL,
    failure_code = $4,
    failure_message = $5,
    updated_at = now()
WHERE tenant_id = $1 AND id = $2 AND status = 'finalizing' AND claim_token = $3;

-- name: MarkMediaUploadCompleted :one
UPDATE media_uploads
SET status = 'completed',
    claim_token = NULL,
    claim_expires_at = NULL,
    updated_at = now()
WHERE tenant_id = $1 AND id = $2 AND status = 'finalizing' AND claim_token = $3
RETURNING *;

-- name: MarkMediaUploadStagingCleaned :execrows
UPDATE media_uploads
SET staging_cleaned_at = COALESCE(staging_cleaned_at, now()),
    updated_at = now()
WHERE tenant_id = $1 AND id = $2
  AND status IN ('completed', 'failed', 'expired')
  AND staging_cleaned_at IS NULL;

-- name: ClaimMediaUploadsForCleanup :many
WITH candidates AS (
    SELECT mu.id
    FROM media_uploads mu
    WHERE mu.staging_cleaned_at IS NULL
      AND (
          (mu.status = 'reserved' AND mu.expires_at < $1)
          OR (mu.status = 'finalizing' AND mu.expires_at < $1 AND (mu.claim_expires_at IS NULL OR mu.claim_expires_at <= $1))
          OR mu.status IN ('completed', 'failed', 'expired')
      )
      AND (mu.claim_token IS NULL OR mu.claim_expires_at IS NULL OR mu.claim_expires_at <= $1)
    ORDER BY mu.created_at ASC
    LIMIT $2
    FOR UPDATE SKIP LOCKED
)
UPDATE media_uploads u
SET claim_token = $3,
    claim_expires_at = $4,
    updated_at = now()
FROM candidates c
WHERE u.id = c.id
RETURNING u.*;

-- name: ClaimMediaUploadsForCleanupByTenant :many
WITH candidates AS (
    SELECT mu.id
    FROM media_uploads mu
    WHERE mu.tenant_id = $1
      AND mu.staging_cleaned_at IS NULL
      AND (
          (mu.status = 'reserved' AND mu.expires_at < now())
          OR (mu.status = 'finalizing' AND mu.expires_at < now() AND (mu.claim_expires_at IS NULL OR mu.claim_expires_at <= now()))
          OR mu.status IN ('completed', 'failed', 'expired')
      )
      AND (mu.claim_token IS NULL OR mu.claim_expires_at IS NULL OR mu.claim_expires_at <= now())
    ORDER BY mu.created_at ASC
    LIMIT $2
    FOR UPDATE SKIP LOCKED
)
UPDATE media_uploads u
SET claim_token = $3,
    claim_expires_at = now() + make_interval(secs => $4::double precision),
    updated_at = now()
FROM candidates c
WHERE u.tenant_id = $1 AND u.id = c.id
RETURNING u.*;

-- name: CompleteMediaUploadCleanup :execrows
UPDATE media_uploads
SET status = CASE WHEN status IN ('reserved', 'finalizing') THEN 'expired' ELSE status END,
    staging_cleaned_at = now(),
    claim_token = NULL,
    claim_expires_at = NULL,
    updated_at = now()
WHERE tenant_id = $1 AND id = $2 AND claim_token = $3 AND staging_cleaned_at IS NULL;

-- name: ReleaseMediaUploadCleanupClaim :exec
UPDATE media_uploads
SET claim_token = NULL,
    claim_expires_at = NULL,
    updated_at = now()
WHERE tenant_id = $1 AND id = $2 AND claim_token = $3;

-- name: MarkMediaUploadExpired :exec
UPDATE media_uploads
SET status = 'expired',
    updated_at = now()
WHERE tenant_id = $1 AND id = $2;

-- name: ListExpiredMediaUploads :many
SELECT * FROM media_uploads
WHERE status = 'reserved' AND expires_at < $1
ORDER BY expires_at ASC
LIMIT $2;

-- name: ListExpiredMediaUploadsByTenant :many
SELECT * FROM media_uploads
WHERE tenant_id = $1 AND status = 'reserved' AND expires_at < $2
ORDER BY expires_at ASC
LIMIT $3;

-- name: AcquireMediaQuotaLock :exec
SELECT pg_advisory_xact_lock(hashtext('media_quota:' || ($1::uuid)::text)::bigint);

-- name: GetTotalMediaUsageBytes :one
SELECT 
    (COALESCE((SELECT SUM(ma.size_bytes) FROM media_assets ma WHERE ma.tenant_id = $1 AND ma.validation_status = 'verified'), 0) +
     COALESCE((SELECT SUM(mu.expected_size_bytes) FROM media_uploads mu WHERE mu.tenant_id = $1 AND (
         (mu.status = 'reserved' AND mu.expires_at > $2)
         OR (mu.status = 'finalizing' AND (mu.expires_at > $2 OR mu.claim_expires_at > $2))
     )), 0))::bigint AS total_used_bytes;

-- name: GetTotalMediaUsageBytesNow :one
SELECT
    (COALESCE((SELECT SUM(ma.size_bytes) FROM media_assets ma WHERE ma.tenant_id = $1 AND ma.validation_status = 'verified'), 0) +
     COALESCE((SELECT SUM(mu.expected_size_bytes) FROM media_uploads mu WHERE mu.tenant_id = $1 AND (
         (mu.status = 'reserved' AND mu.expires_at > now())
         OR (mu.status = 'finalizing' AND (mu.expires_at > now() OR mu.claim_expires_at > now()))
     )), 0))::bigint AS total_used_bytes;

-- name: CreateMediaAsset :one
INSERT INTO media_assets (
    tenant_id,
    storage_key,
    original_name,
    mime_type,
    size_bytes,
    access_class,
    validation_status,
    uploaded_by,
    verified_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9
)
RETURNING *;

-- name: CreateMediaAssetWithID :one
INSERT INTO media_assets (
    id,
    tenant_id,
    storage_key,
    original_name,
    mime_type,
    size_bytes,
    access_class,
    validation_status,
    uploaded_by,
    verified_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10
)
RETURNING *;

-- name: GetMediaAssetByID :one
SELECT * FROM media_assets
WHERE tenant_id = $1 AND id = $2;

-- name: HasPublicMediaReference :one
SELECT EXISTS (
    SELECT 1 FROM blog_posts AS p
    WHERE p.tenant_id = sqlc.arg('tenant_id') AND p.status = 'published'
      AND (
          p.cover_media_id = sqlc.arg('media_id')::uuid
          OR EXISTS (
              SELECT 1
              FROM jsonb_array_elements(CASE WHEN jsonb_typeof(p.content_blocks) = 'array'
                  THEN p.content_blocks ELSE '[]'::jsonb END) AS block(value)
              WHERE block.value->>'type' IN ('image', 'audio', 'video')
                AND block.value->'data'->>'media_id' = (sqlc.arg('media_id')::uuid)::text
          )
      )
) OR EXISTS (
    SELECT 1 FROM courses AS c
    WHERE c.tenant_id = sqlc.arg('tenant_id') AND c.status = 'published' AND c.deleted_at IS NULL
      AND c.cover_media_id = sqlc.arg('media_id')::uuid
) OR EXISTS (
    SELECT 1 FROM site_settings AS s
    WHERE s.tenant_id = sqlc.arg('tenant_id')
      AND (s.portrait_media_id = sqlc.arg('media_id')::uuid OR s.logo_media_id = sqlc.arg('media_id')::uuid)
);

-- name: GetMediaAssetByStorageKey :one
SELECT * FROM media_assets
WHERE tenant_id = $1 AND storage_key = $2;

-- name: ListMediaAssetsByTenant :many
SELECT * FROM media_assets
WHERE tenant_id = $1
ORDER BY created_at DESC;
