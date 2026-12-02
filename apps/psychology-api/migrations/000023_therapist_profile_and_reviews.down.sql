-- 000023_therapist_profile_and_reviews.down.sql
DROP TABLE IF EXISTS therapist_reviews;

ALTER TABLE therapists
    DROP COLUMN IF EXISTS profile_details,
    DROP COLUMN IF EXISTS supports_phone,
    DROP COLUMN IF EXISTS license_number;
