-- 000022_family_clinic_default_and_session_mode.down.sql

ALTER TABLE appointments
    DROP COLUMN IF EXISTS session_mode;

ALTER TABLE therapists
    DROP COLUMN IF EXISTS supports_online,
    DROP COLUMN IF EXISTS specialty_category;

UPDATE site_settings
SET template_id = 'minimal'
WHERE template_id = 'family-clinic';

UPDATE site_settings
SET palette_id = 'calm-sage'
WHERE palette_id = 'teal-emerald';

ALTER TABLE site_settings
    DROP CONSTRAINT IF EXISTS site_settings_about_media_fk,
    DROP COLUMN IF EXISTS about_media_id,
    ALTER COLUMN template_id SET DEFAULT 'minimal',
    ALTER COLUMN palette_id SET DEFAULT 'calm-sage',
    DROP CONSTRAINT site_settings_palette_id_check,
    ADD CONSTRAINT site_settings_palette_id_check
        CHECK (palette_id IN ('calm-sage', 'ocean-trust', 'warm-sand', 'royal-plum', 'stitch-editorial'));
