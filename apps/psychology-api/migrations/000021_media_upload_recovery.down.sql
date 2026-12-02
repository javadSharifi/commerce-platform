DROP INDEX IF EXISTS media_uploads_staging_cleanup_idx;
DROP INDEX IF EXISTS media_uploads_final_storage_key_uq;
DROP INDEX IF EXISTS media_uploads_final_asset_id_uq;

DELETE FROM media_uploads
WHERE status IN ('finalizing', 'failed');

ALTER TABLE media_uploads
    DROP CONSTRAINT IF EXISTS media_uploads_status_check;

ALTER TABLE media_uploads
    ADD CONSTRAINT media_uploads_status_check
    CHECK (status IN ('reserved', 'completed', 'expired'));

ALTER TABLE media_uploads
    DROP COLUMN IF EXISTS updated_at,
    DROP COLUMN IF EXISTS failure_message,
    DROP COLUMN IF EXISTS failure_code,
    DROP COLUMN IF EXISTS staging_cleaned_at,
    DROP COLUMN IF EXISTS claim_expires_at,
    DROP COLUMN IF EXISTS claim_token,
    DROP COLUMN IF EXISTS final_storage_key,
    DROP COLUMN IF EXISTS final_asset_id;
