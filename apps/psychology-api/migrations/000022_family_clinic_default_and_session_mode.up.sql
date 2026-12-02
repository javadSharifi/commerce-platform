-- 000022_family_clinic_default_and_session_mode.up.sql
-- Register the family-clinic default template, teal-emerald palette,
-- optional site_settings.about_media_id, therapist specialty/online metadata,
-- and appointment session_mode (in_person | online).

ALTER TABLE site_settings
    DROP CONSTRAINT site_settings_palette_id_check,
    ADD CONSTRAINT site_settings_palette_id_check
        CHECK (palette_id IN ('calm-sage', 'ocean-trust', 'warm-sand', 'royal-plum', 'stitch-editorial', 'teal-emerald')),
    ALTER COLUMN template_id SET DEFAULT 'family-clinic',
    ALTER COLUMN palette_id SET DEFAULT 'teal-emerald',
    ADD COLUMN about_media_id uuid,
    ADD CONSTRAINT site_settings_about_media_fk
        FOREIGN KEY (tenant_id, about_media_id)
        REFERENCES media_assets (tenant_id, id)
        ON DELETE SET NULL (about_media_id);

UPDATE site_settings
SET template_id = 'family-clinic'
WHERE template_id = 'minimal';

UPDATE site_settings
SET palette_id = 'teal-emerald'
WHERE palette_id = 'calm-sage';

ALTER TABLE therapists
    ADD COLUMN specialty_category text NOT NULL DEFAULT '' CHECK (specialty_category IN ('', 'family', 'child', 'individual')),
    ADD COLUMN supports_online boolean NOT NULL DEFAULT true;

ALTER TABLE appointments
    ADD COLUMN session_mode text NOT NULL DEFAULT 'in_person' CHECK (session_mode IN ('in_person', 'online'));
