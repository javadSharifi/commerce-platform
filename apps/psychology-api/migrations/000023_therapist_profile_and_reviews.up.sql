-- 000023_therapist_profile_and_reviews.up.sql
-- Extended therapist profile metadata (license number, phone support, structured bio/publications)
-- and tenant-scoped therapist_reviews table with strict RLS.

ALTER TABLE therapists
    ADD COLUMN license_number  text    NOT NULL DEFAULT '',
    ADD COLUMN supports_phone  boolean NOT NULL DEFAULT false,
    ADD COLUMN profile_details jsonb   NOT NULL DEFAULT '{}'::jsonb;

CREATE TABLE therapist_reviews (
    id           uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id    uuid        NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    therapist_id uuid        NOT NULL,
    author_name  text        NOT NULL,
    author_phone text        NOT NULL,
    rating       smallint    NOT NULL CHECK (rating BETWEEN 1 AND 5),
    comment      text        NOT NULL,
    status       text        NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'approved', 'rejected')),
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT therapist_reviews_tenant_id_id_uq UNIQUE (tenant_id, id),
    CONSTRAINT therapist_reviews_therapist_fk FOREIGN KEY (tenant_id, therapist_id) REFERENCES therapists(tenant_id, id) ON DELETE CASCADE
);

CREATE INDEX therapist_reviews_public_lookup_idx
    ON therapist_reviews (tenant_id, therapist_id, status, created_at DESC);

ALTER TABLE therapist_reviews ENABLE ROW LEVEL SECURITY;
ALTER TABLE therapist_reviews FORCE  ROW LEVEL SECURITY;

CREATE POLICY tenant_isolation ON therapist_reviews
    USING      (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid)
    WITH CHECK (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid);

GRANT SELECT, INSERT, UPDATE, DELETE ON therapist_reviews TO app_user;
