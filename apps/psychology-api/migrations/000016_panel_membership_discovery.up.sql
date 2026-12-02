ALTER TABLE memberships ENABLE ROW LEVEL SECURITY;
ALTER TABLE memberships FORCE ROW LEVEL SECURITY;

CREATE POLICY panel_membership_discovery ON memberships
    FOR SELECT TO app_user
    USING (
        NULLIF(current_setting('app.tenant_id', true), '') IS NULL
        AND user_id = (
            SELECT s.user_id
            FROM panel_sessions s
            JOIN panel_identities i ON i.id = s.user_id
            WHERE s.id = NULLIF(current_setting('app.panel_session_id', true), '')::uuid
              AND s.expires_at > now()
              AND i.status = 'active'
        )
    );
