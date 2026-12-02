-- 000021_media_upload_recovery.up.sql
-- Associate a stable final identity with each media_uploads reservation,
-- add guarded finalization claim/failure tracking, and track staging cleanup
-- so retries and background cleanup converge without orphan objects.

ALTER TABLE media_uploads
    ADD COLUMN final_asset_id uuid,
    ADD COLUMN final_storage_key text,
    ADD COLUMN claim_token uuid,
    ADD COLUMN claim_expires_at timestamptz,
    ADD COLUMN staging_cleaned_at timestamptz,
    ADD COLUMN failure_code text,
    ADD COLUMN failure_message text,
    ADD COLUMN updated_at timestamptz NOT NULL DEFAULT now();

UPDATE media_uploads
SET staging_cleaned_at = created_at
WHERE status IN ('completed', 'expired') AND staging_cleaned_at IS NULL;

ALTER TABLE media_uploads
    DROP CONSTRAINT IF EXISTS media_uploads_status_check;

ALTER TABLE media_uploads
    ADD CONSTRAINT media_uploads_status_check
    CHECK (status IN ('reserved', 'finalizing', 'completed', 'failed', 'expired'));

CREATE UNIQUE INDEX IF NOT EXISTS media_uploads_final_asset_id_uq
    ON media_uploads (final_asset_id)
    WHERE final_asset_id IS NOT NULL;

CREATE UNIQUE INDEX IF NOT EXISTS media_uploads_final_storage_key_uq
    ON media_uploads (final_storage_key)
    WHERE final_storage_key IS NOT NULL;

CREATE INDEX IF NOT EXISTS media_uploads_staging_cleanup_idx
    ON media_uploads (tenant_id, status, expires_at)
    WHERE staging_cleaned_at IS NULL;
