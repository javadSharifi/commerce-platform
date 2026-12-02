#!/bin/sh
set -eu

# infrastructure/psychology/scripts/restore.sh
# Fail-closed disaster recovery & non-production restore verification script.

if [ $# -lt 1 ] || [ -z "${1:-}" ]; then
    echo "Usage: $0 <path_to_backup.dump>" >&2
    exit 1
fi

BACKUP_FILE="$1"
POSTGRES_HOST="${POSTGRES_HOST:-}"
POSTGRES_PORT="${POSTGRES_PORT:-5432}"
POSTGRES_USER="${POSTGRES_USER:-psychology_admin}"
POSTGRES_DB="${POSTGRES_DB:-}"
RESTORE_TARGET_CONFIRMED="${RESTORE_TARGET_CONFIRMED:-}"
ALLOW_ACTIVE_RESTORE="${ALLOW_ACTIVE_RESTORE:-}"
REQUIRE_MANIFEST="${REQUIRE_MANIFEST:-1}"
CHECKSUM_FILE="${CHECKSUM_FILE:-${BACKUP_FILE}.sha256}"
MANIFEST_FILE="${MANIFEST_FILE:-${BACKUP_FILE}.manifest}"

if [ -z "$POSTGRES_HOST" ] || [ -z "$POSTGRES_DB" ]; then
    echo "ERROR: POSTGRES_HOST and POSTGRES_DB must be set explicitly (no implicit production target default)." >&2
    exit 1
fi

if [ "$RESTORE_TARGET_CONFIRMED" != "$POSTGRES_DB" ]; then
    echo "ERROR: RESTORE_TARGET_CONFIRMED must equal POSTGRES_DB (${POSTGRES_DB}) to authorize destructive restore." >&2
    exit 1
fi

# Prevent restore drills from targeting an active deployment accidentally.
is_active_target=0
case "${ENV:-}" in
    production|prod) is_active_target=1 ;;
esac
case "$POSTGRES_HOST" in
    postgres|psychology-postgres) is_active_target=1 ;;
esac
case "$POSTGRES_DB" in
    psychology_prod) is_active_target=1 ;;
esac
if [ "$is_active_target" -eq 1 ] && [ "$ALLOW_ACTIVE_RESTORE" != "I_UNDERSTAND_TARGET_IS_ACTIVE" ]; then
    echo "ERROR: Refusing restore against active/production target (${POSTGRES_HOST}/${POSTGRES_DB}). Set ALLOW_ACTIVE_RESTORE=I_UNDERSTAND_TARGET_IS_ACTIVE only for an approved maintenance restore." >&2
    exit 1
fi

if [ ! -s "$BACKUP_FILE" ]; then
    echo "ERROR: Backup file ${BACKUP_FILE} does not exist or is empty!" >&2
    exit 1
fi

TMP_TOC="/tmp/restore_toc.$$"
cleanup() {
    rm -f "$TMP_TOC"
}
trap cleanup EXIT INT TERM

if ! pg_restore -l "$BACKUP_FILE" > "$TMP_TOC"; then
    echo "ERROR: Backup archive ${BACKUP_FILE} is truncated or corrupt (pg_restore -l failed)!" >&2
    exit 1
fi

REQUIRED_TABLES="tenants domains site_settings panel_identities memberships panel_sessions password_resets workshops purchases workshop_registrations payment_attempts refunds blog_posts media_assets media_uploads therapists therapist_working_hours therapist_schedule_exceptions appointment_slots appointments appointment_status_history buyer_accounts buyer_sessions buyer_otp_codes courses course_lessons course_entitlements outbox_events schema_migrations"

EXPECTED_SCHEMA_VERSION=""
if [ "$REQUIRE_MANIFEST" = "1" ] || [ -f "$CHECKSUM_FILE" ] || [ -f "$MANIFEST_FILE" ]; then
    if [ ! -s "$CHECKSUM_FILE" ]; then
        echo "ERROR: Checksum file ${CHECKSUM_FILE} is missing or empty!" >&2
        exit 1
    fi
    if [ ! -s "$MANIFEST_FILE" ]; then
        echo "ERROR: Manifest file ${MANIFEST_FILE} is missing or empty!" >&2
        exit 1
    fi

    EXPECTED_SHA=$(awk 'NR==1 {print $1}' "$CHECKSUM_FILE")
    ACTUAL_SHA=$(sha256sum "$BACKUP_FILE" | awk '{print $1}')
    if [ -z "$EXPECTED_SHA" ] || [ "$EXPECTED_SHA" != "$ACTUAL_SHA" ]; then
        echo "ERROR: Backup SHA-256 mismatch (expected=${EXPECTED_SHA}, actual=${ACTUAL_SHA})!" >&2
        exit 1
    fi

    MANIFEST_FORMAT=$(sed -n 's/^format=//p' "$MANIFEST_FILE" | head -n1)
    MANIFEST_SHA=$(sed -n 's/^sha256=//p' "$MANIFEST_FILE" | head -n1)
    MANIFEST_DIRTY=$(sed -n 's/^schema_dirty=//p' "$MANIFEST_FILE" | head -n1)
    EXPECTED_SCHEMA_VERSION=$(sed -n 's/^schema_version=//p' "$MANIFEST_FILE" | head -n1)
    MANIFEST_TABLES=$(sed -n 's/^tables=//p' "$MANIFEST_FILE" | head -n1)

    if [ "$MANIFEST_FORMAT" != "pg_dump-custom" ]; then
        echo "ERROR: Invalid manifest format '${MANIFEST_FORMAT}'!" >&2
        exit 1
    fi
    if [ "$MANIFEST_SHA" != "$ACTUAL_SHA" ]; then
        echo "ERROR: Manifest SHA-256 mismatch!" >&2
        exit 1
    fi
    if [ "$MANIFEST_DIRTY" != "false" ]; then
        echo "ERROR: Manifest indicates dirty schema (${MANIFEST_DIRTY})!" >&2
        exit 1
    fi
    if [ -z "$EXPECTED_SCHEMA_VERSION" ]; then
        echo "ERROR: Manifest missing schema_version!" >&2
        exit 1
    fi

    for tbl in $REQUIRED_TABLES; do
        case ",${MANIFEST_TABLES}," in
            *,"${tbl}",*) ;;
            *)
                echo "ERROR: Manifest missing required table '${tbl}'!" >&2
                exit 1
                ;;
        esac
    done
fi

for tbl in $REQUIRED_TABLES; do
    if ! grep -Eq "[[:space:]]TABLE[[:space:]]+public[[:space:]]+${tbl}([[:space:]]|$)" "$TMP_TOC"; then
        echo "ERROR: Archive TOC missing required table 'public.${tbl}'!" >&2
        exit 1
    fi
done

DB_COMMENT=$(psql -h "$POSTGRES_HOST" -p "$POSTGRES_PORT" -U "$POSTGRES_USER" -d "$POSTGRES_DB" -At -v ON_ERROR_STOP=1 -c "SELECT COALESCE(shobj_description(oid, 'pg_database'), '') FROM pg_database WHERE datname = current_database();")
case "$DB_COMMENT" in
    psychology-active-prod:*)
        if [ "$ALLOW_ACTIVE_RESTORE" != "I_UNDERSTAND_TARGET_IS_ACTIVE" ]; then
            echo "ERROR: Target database is marked active production (${DB_COMMENT}); refusing restore!" >&2
            exit 1
        fi
        ;;
esac

START_EPOCH=$(date -u +%s)
echo "[$(date -u +"%Y-%m-%dT%H:%M:%SZ")] Restoring ${POSTGRES_DB} on ${POSTGRES_HOST}:${POSTGRES_PORT} from ${BACKUP_FILE}..."

# Fail immediately on any pg_restore error and preserve runtime role grants (--no-owner only).
pg_restore -h "$POSTGRES_HOST" -p "$POSTGRES_PORT" -U "$POSTGRES_USER" -d "$POSTGRES_DB" \
    --exit-on-error --clean --if-exists --no-owner "$BACKUP_FILE"

echo "[$(date -u +"%Y-%m-%dT%H:%M:%SZ")] Verifying schema, forced RLS, policies, and runtime role grants post-restore..."

psql -h "$POSTGRES_HOST" -p "$POSTGRES_PORT" -U "$POSTGRES_USER" -d "$POSTGRES_DB" \
    -q -v ON_ERROR_STOP=1 -v expected_schema_version="$EXPECTED_SCHEMA_VERSION" << 'EOF'
BEGIN;
SELECT set_config('app.expected_schema_version', :'expected_schema_version', true);
DO $$
DECLARE
    required_tables TEXT[] := ARRAY[
        'tenants', 'domains', 'site_settings', 'panel_identities', 'memberships', 'panel_sessions', 'password_resets',
        'workshops', 'purchases', 'workshop_registrations', 'payment_attempts', 'refunds',
        'blog_posts', 'media_assets', 'media_uploads',
        'therapists', 'therapist_working_hours', 'therapist_schedule_exceptions',
        'appointment_slots', 'appointments', 'appointment_status_history',
        'buyer_accounts', 'buyer_sessions', 'buyer_otp_codes',
        'courses', 'course_lessons', 'course_entitlements',
        'outbox_events', 'schema_migrations'
    ];
    rls_tables TEXT[] := ARRAY[
        'domains', 'site_settings', 'memberships',
        'workshops', 'purchases', 'workshop_registrations', 'payment_attempts', 'refunds',
        'blog_posts', 'media_assets', 'media_uploads',
        'therapists', 'therapist_working_hours', 'therapist_schedule_exceptions',
        'appointment_slots', 'appointments', 'appointment_status_history',
        'buyer_accounts', 'buyer_sessions', 'buyer_otp_codes',
        'courses', 'course_lessons', 'course_entitlements',
        'outbox_events'
    ];
    tbl TEXT;
    role_name TEXT;
    is_super BOOLEAN;
    can_bypass BOOLEAN;
    actual_ver BIGINT;
    actual_dirty BOOLEAN;
    expected_ver_text TEXT := NULLIF(current_setting('app.expected_schema_version', true), '');
BEGIN
    FOREACH tbl IN ARRAY required_tables LOOP
        IF NOT EXISTS (
            SELECT 1 FROM pg_tables
            WHERE schemaname = 'public' AND tablename = tbl
        ) THEN
            RAISE EXCEPTION 'Restore failed: required table public.% is missing!', tbl;
        END IF;
    END LOOP;

    SELECT version, dirty INTO actual_ver, actual_dirty
    FROM public.schema_migrations
    ORDER BY version DESC
    LIMIT 1;
    IF actual_ver IS NULL OR actual_dirty THEN
        RAISE EXCEPTION 'Restore failed: schema_migrations invalid (version=%, dirty=%)', actual_ver, actual_dirty;
    END IF;
    IF expected_ver_text IS NOT NULL AND actual_ver <> expected_ver_text::bigint THEN
        RAISE EXCEPTION 'Restore failed: schema_migrations version % != manifest version %', actual_ver, expected_ver_text;
    END IF;

    FOREACH tbl IN ARRAY rls_tables LOOP
        IF NOT EXISTS (
            SELECT 1 FROM pg_class c
            JOIN pg_namespace n ON n.oid = c.relnamespace
            WHERE n.nspname = 'public'
              AND c.relname = tbl
              AND c.relrowsecurity = true
              AND c.relforcerowsecurity = true
        ) THEN
            RAISE EXCEPTION 'Restore failed: table public.% lacks forced RLS!', tbl;
        END IF;

        IF NOT EXISTS (
            SELECT 1 FROM pg_policies
            WHERE schemaname = 'public' AND tablename = tbl
        ) THEN
            RAISE EXCEPTION 'Restore failed: table public.% has no RLS policy!', tbl;
        END IF;
    END LOOP;

    IF NOT EXISTS (SELECT 1 FROM pg_policies WHERE schemaname = 'public' AND tablename = 'domains' AND policyname = 'domain_lookup') THEN
        RAISE EXCEPTION 'Restore failed: domains missing domain_lookup policy!';
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_policies WHERE schemaname = 'public' AND tablename = 'memberships' AND policyname = 'panel_membership_discovery') THEN
        RAISE EXCEPTION 'Restore failed: memberships missing panel_membership_discovery policy!';
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_policies WHERE schemaname = 'public' AND tablename = 'outbox_events' AND policyname = 'outbox_worker_policy') THEN
        RAISE EXCEPTION 'Restore failed: outbox_events missing outbox_worker_policy!';
    END IF;

    FOREACH role_name IN ARRAY ARRAY['app_user', 'worker_user', 'lookup_user'] LOOP
        SELECT rolsuper, rolbypassrls INTO is_super, can_bypass
        FROM pg_roles
        WHERE rolname = role_name;
        IF NOT FOUND THEN
            RAISE EXCEPTION 'Restore failed: runtime role % does not exist!', role_name;
        END IF;
        IF is_super OR can_bypass THEN
            RAISE EXCEPTION 'Restore failed: runtime role % has elevated privileges (super=%, bypassrls=%)!', role_name, is_super, can_bypass;
        END IF;
    END LOOP;

    IF NOT has_schema_privilege('app_user', 'public', 'USAGE') OR has_schema_privilege('app_user', 'public', 'CREATE') THEN
        RAISE EXCEPTION 'Restore failed: app_user schema public privileges are invalid!';
    END IF;
    IF NOT has_table_privilege('app_user', 'public.site_settings', 'SELECT, INSERT, UPDATE, DELETE')
       OR NOT has_table_privilege('app_user', 'public.appointments', 'SELECT, INSERT, UPDATE, DELETE')
       OR NOT has_table_privilege('app_user', 'public.outbox_events', 'SELECT, INSERT')
       OR has_table_privilege('app_user', 'public.outbox_events', 'DELETE') THEN
        RAISE EXCEPTION 'Restore failed: app_user table privileges are missing or excessive!';
    END IF;

    IF has_schema_privilege('worker_user', 'public', 'CREATE')
       OR has_table_privilege('worker_user', 'public.site_settings', 'SELECT')
       OR NOT has_table_privilege('worker_user', 'public.outbox_events', 'SELECT')
       OR NOT has_column_privilege('worker_user', 'public.outbox_events', 'status', 'UPDATE')
       OR NOT has_column_privilege('worker_user', 'public.outbox_events', 'claimed_by', 'UPDATE')
       OR has_column_privilege('worker_user', 'public.outbox_events', 'payload', 'UPDATE') THEN
        RAISE EXCEPTION 'Restore failed: worker_user outbox privileges are missing or excessive!';
    END IF;

    IF NOT has_table_privilege('lookup_user', 'public.domains', 'SELECT')
       OR NOT has_table_privilege('lookup_user', 'public.memberships', 'SELECT')
       OR has_table_privilege('lookup_user', 'public.domains', 'INSERT') THEN
        RAISE EXCEPTION 'Restore failed: lookup_user privileges are missing or excessive!';
    END IF;
END $$;
COMMIT;
EOF

RESTORED_SUMMARY=$(psql -h "$POSTGRES_HOST" -p "$POSTGRES_PORT" -U "$POSTGRES_USER" -d "$POSTGRES_DB" -At -F '|' -v ON_ERROR_STOP=1 << 'EOF'
SELECT
    (SELECT version FROM public.schema_migrations ORDER BY version DESC LIMIT 1)::text || '|' ||
    COALESCE(
        to_char(
            NULLIF(GREATEST(
                COALESCE((SELECT max(created_at) FROM tenants), '-infinity'::timestamptz),
                COALESCE((SELECT max(updated_at) FROM site_settings), '-infinity'::timestamptz),
                COALESCE((SELECT max(created_at) FROM workshops), '-infinity'::timestamptz),
                COALESCE((SELECT max(created_at) FROM workshop_registrations), '-infinity'::timestamptz),
                COALESCE((SELECT max(created_at) FROM purchases), '-infinity'::timestamptz),
                COALESCE((SELECT max(created_at) FROM appointments), '-infinity'::timestamptz),
                COALESCE((SELECT max(updated_at) FROM blog_posts), '-infinity'::timestamptz),
                COALESCE((SELECT max(updated_at) FROM courses), '-infinity'::timestamptz),
                COALESCE((SELECT max(created_at) FROM outbox_events), '-infinity'::timestamptz)
            ), '-infinity'::timestamptz) AT TIME ZONE 'UTC',
            'YYYY-MM-DD"T"HH24:MI:SS"Z"'
        ),
        'empty'
    );
EOF
)

END_EPOCH=$(date -u +%s)
RECOVERY_SECONDS=$((END_EPOCH - START_EPOCH))

echo "[$(date -u +"%Y-%m-%dT%H:%M:%SZ")] Restore and verification completed successfully (recovery_seconds=${RECOVERY_SECONDS}, schema_version=${RESTORED_SUMMARY%%|*}, latest_data_at_utc=${RESTORED_SUMMARY##*|})."
