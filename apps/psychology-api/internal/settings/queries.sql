-- name: GetSiteSettings :one
SELECT tenant_id, title, description, phone, address, primary_color, logo_media_id,
       template_id, template_version, theme_radius, theme_scale, palette_id, created_at, updated_at,
       home_profile::text AS home_profile, portrait_media_id, about_media_id
FROM site_settings
WHERE tenant_id = $1;

-- name: UpsertSiteSettings :one
INSERT INTO site_settings (
    tenant_id, title, description, phone, address, primary_color, logo_media_id,
    template_id, template_version, theme_radius, theme_scale, palette_id, updated_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, now())
ON CONFLICT (tenant_id) DO UPDATE
SET title = EXCLUDED.title,
    description = EXCLUDED.description,
    phone = EXCLUDED.phone,
    address = EXCLUDED.address,
    primary_color = EXCLUDED.primary_color,
    logo_media_id = EXCLUDED.logo_media_id,
    template_id = EXCLUDED.template_id,
    template_version = EXCLUDED.template_version,
    theme_radius = EXCLUDED.theme_radius,
    theme_scale = EXCLUDED.theme_scale,
    palette_id = EXCLUDED.palette_id,
    updated_at = now()
RETURNING tenant_id, title, description, phone, address, primary_color, logo_media_id,
          template_id, template_version, theme_radius, theme_scale, palette_id, created_at, updated_at;

-- name: UpsertSiteProfile :one
INSERT INTO site_settings (
    tenant_id, title, description, phone, address, primary_color, logo_media_id, updated_at,
    home_profile, portrait_media_id, about_media_id
)
VALUES ($1, $2, $3, $4, $5, $6, $7, now(),
        COALESCE(sqlc.narg(home_profile)::text::jsonb, '{}'::jsonb), sqlc.narg(portrait_media_id), sqlc.narg(about_media_id))
ON CONFLICT (tenant_id) DO UPDATE
SET title = EXCLUDED.title,
    description = EXCLUDED.description,
    phone = EXCLUDED.phone,
    address = EXCLUDED.address,
    primary_color = EXCLUDED.primary_color,
    logo_media_id = EXCLUDED.logo_media_id,
    home_profile = COALESCE(sqlc.narg(home_profile)::text::jsonb, site_settings.home_profile),
    portrait_media_id = CASE WHEN sqlc.narg(home_profile)::text IS NOT NULL
        THEN EXCLUDED.portrait_media_id ELSE site_settings.portrait_media_id END,
    about_media_id = CASE WHEN sqlc.narg(home_profile)::text IS NOT NULL
        THEN EXCLUDED.about_media_id ELSE site_settings.about_media_id END,
    updated_at = now()
RETURNING tenant_id, title, description, phone, address, primary_color, logo_media_id,
          template_id, template_version, theme_radius, theme_scale, palette_id, created_at, updated_at,
          home_profile::text AS home_profile, portrait_media_id, about_media_id;

-- name: GetSiteAppearance :one
SELECT tenant_id, template_id, template_version, palette_id, theme_radius, theme_scale, created_at, updated_at
FROM site_settings
WHERE tenant_id = $1;

-- name: UpsertSiteAppearance :one
INSERT INTO site_settings (
    tenant_id, template_id, template_version, palette_id, theme_radius, theme_scale, updated_at
)
VALUES (
    $1, $2, $3, $4,
    COALESCE(NULLIF(sqlc.arg(theme_radius)::text, ''), 'md'),
    COALESCE(NULLIF(sqlc.arg(theme_scale)::text, ''), 'md'),
    now()
)
ON CONFLICT (tenant_id) DO UPDATE
SET template_id = EXCLUDED.template_id,
    template_version = EXCLUDED.template_version,
    palette_id = EXCLUDED.palette_id,
    theme_radius = COALESCE(NULLIF(sqlc.arg(theme_radius)::text, ''), site_settings.theme_radius),
    theme_scale = COALESCE(NULLIF(sqlc.arg(theme_scale)::text, ''), site_settings.theme_scale),
    updated_at = now()
RETURNING tenant_id, template_id, template_version, palette_id, theme_radius, theme_scale, created_at, updated_at;

-- name: GetPublicSiteProfile :one
SELECT t.name as clinic_name,
       s.title, s.description, s.phone, s.address, s.primary_color, s.logo_media_id,
       COALESCE(s.template_id, 'family-clinic')::text as template_id,
       COALESCE(s.template_version, '1.0.0')::text as template_version,
       COALESCE(s.theme_radius, 'md')::text as theme_radius,
       COALESCE(s.theme_scale, 'md')::text as theme_scale,
       COALESCE(s.palette_id, 'teal-emerald')::text as palette_id,
       COALESCE(s.home_profile, '{}'::jsonb)::text AS home_profile, s.portrait_media_id, s.about_media_id
FROM tenants t
LEFT JOIN site_settings s ON s.tenant_id = t.id
WHERE t.id = $1 AND t.status = 'active';

-- name: GetPrimaryVerifiedDomain :one
SELECT host
FROM domains
WHERE tenant_id = $1 AND is_verified = true
ORDER BY is_primary DESC, created_at ASC
LIMIT 1;

-- name: ListPublishedContentRoutes :many
SELECT kind, route_key FROM (
    SELECT 'blog'::text AS kind, bp.slug::text AS route_key
    FROM blog_posts bp
    WHERE bp.tenant_id = $1 AND bp.status = 'published'
    UNION ALL
    SELECT 'course'::text AS kind, c.slug::text AS route_key
    FROM courses c
    WHERE c.tenant_id = $1 AND c.status = 'published' AND c.deleted_at IS NULL
    UNION ALL
    SELECT 'workshop'::text AS kind, w.id::text AS route_key
    FROM workshops w
    WHERE w.tenant_id = $1 AND w.status IN ('published', 'closed') AND w.ends_at >= now()
) AS routes
ORDER BY kind ASC, route_key ASC;

-- name: CheckRuntimeSchema :one
SELECT (
    NOT EXISTS (
        SELECT FROM unnest(ARRAY['tenants','domains','site_settings','panel_identities','panel_sessions',
            'memberships','workshops','workshop_registrations','purchases','payment_attempts','refunds',
            'blog_posts','media_assets','media_uploads','therapists','therapist_working_hours',
            'therapist_schedule_exceptions','appointment_slots','appointments','appointment_status_history',
            'buyer_accounts','buyer_sessions','buyer_otp_codes','courses','course_lessons',
            'course_entitlements','outbox_events']) AS required(name)
        WHERE to_regclass('public.' || required.name) IS NULL
    )
    AND EXISTS (
        SELECT FROM pg_catalog.pg_policies
        WHERE schemaname = 'public' AND tablename = 'memberships'
          AND policyname = 'panel_membership_discovery'
    )
    AND NOT EXISTS (
        SELECT FROM (VALUES ('site_settings','palette_id'), ('site_settings','home_profile'),
            ('site_settings','portrait_media_id'), ('site_settings','about_media_id'), ('courses','topic'), ('workshops','topic'),
            ('blog_posts','author_name'), ('blog_posts','category'), ('blog_posts','is_featured'),
            ('appointments','session_mode'), ('therapists','specialty_category'), ('therapists','supports_online')) AS required(tab, col)
        WHERE NOT EXISTS (
            SELECT FROM pg_catalog.pg_attribute
            WHERE attrelid = to_regclass('public.' || required.tab) AND attname = required.col AND NOT attisdropped
        )
    )
)::boolean AS compatible;
