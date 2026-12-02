#!/bin/sh
set -eu

# infrastructure/psychology/scripts/backup.sh
# Atomic PostgreSQL backup with archive verification, SHA-256 checksum, and schema/data manifest.

BACKUP_DIR="${BACKUP_DIR:-/backups}"
POSTGRES_HOST="${POSTGRES_HOST:-postgres}"
POSTGRES_PORT="${POSTGRES_PORT:-5432}"
POSTGRES_USER="${POSTGRES_USER:-psychology_admin}"
POSTGRES_DB="${POSTGRES_DB:-psychology_prod}"
RETENTION_DAYS="${RETENTION_DAYS:-30}"

mkdir -p "$BACKUP_DIR"

TIMESTAMP=$(date -u +"%Y%m%d_%H%M%S")
BACKUP_FILE="${BACKUP_DIR}/${POSTGRES_DB}_${TIMESTAMP}.dump"
CHECKSUM_FILE="${BACKUP_FILE}.sha256"
MANIFEST_FILE="${BACKUP_FILE}.manifest"

TMP_DUMP="${BACKUP_FILE}.tmp.$$"
TMP_TOC="${BACKUP_FILE}.toc.$$"
TMP_CHECKSUM="${CHECKSUM_FILE}.tmp.$$"
TMP_MANIFEST="${MANIFEST_FILE}.tmp.$$"

cleanup() {
    rm -f "$TMP_DUMP" "$TMP_TOC" "$TMP_CHECKSUM" "$TMP_MANIFEST"
}
trap cleanup EXIT INT TERM

echo "[$(date -u +"%Y-%m-%dT%H:%M:%SZ")] Starting backup of ${POSTGRES_DB} to ${BACKUP_FILE}..."

pg_dump -h "$POSTGRES_HOST" -p "$POSTGRES_PORT" -U "$POSTGRES_USER" -d "$POSTGRES_DB" -Fc -f "$TMP_DUMP"

if [ ! -s "$TMP_DUMP" ]; then
    echo "[$(date -u +"%Y-%m-%dT%H:%M:%SZ")] ERROR: Backup file is empty or missing!" >&2
    exit 1
fi

if ! pg_restore -l "$TMP_DUMP" > "$TMP_TOC"; then
    echo "[$(date -u +"%Y-%m-%dT%H:%M:%SZ")] ERROR: Generated dump failed pg_restore archive inspection!" >&2
    exit 1
fi

SCHEMA_ROW=$(psql -h "$POSTGRES_HOST" -p "$POSTGRES_PORT" -U "$POSTGRES_USER" -d "$POSTGRES_DB" -At -F '|' -v ON_ERROR_STOP=1 << 'EOF'
SELECT version::text || '|' || dirty::text
FROM schema_migrations
ORDER BY version DESC
LIMIT 1;
EOF
)
if [ -z "$SCHEMA_ROW" ]; then
    echo "[$(date -u +"%Y-%m-%dT%H:%M:%SZ")] ERROR: schema_migrations has no applied version!" >&2
    exit 1
fi
SCHEMA_VERSION="${SCHEMA_ROW%%|*}"
SCHEMA_DIRTY="${SCHEMA_ROW##*|}"
if [ "$SCHEMA_DIRTY" != "f" ] && [ "$SCHEMA_DIRTY" != "false" ]; then
    echo "[$(date -u +"%Y-%m-%dT%H:%M:%SZ")] ERROR: schema_migrations is dirty (${SCHEMA_ROW}); refusing backup!" >&2
    exit 1
fi

CAPTURED_AT_UTC=$(psql -h "$POSTGRES_HOST" -p "$POSTGRES_PORT" -U "$POSTGRES_USER" -d "$POSTGRES_DB" -At -v ON_ERROR_STOP=1 -c "SELECT to_char(now() AT TIME ZONE 'UTC', 'YYYY-MM-DD\"T\"HH24:MI:SS\"Z\"');")

LATEST_DATA_AT_UTC=$(psql -h "$POSTGRES_HOST" -p "$POSTGRES_PORT" -U "$POSTGRES_USER" -d "$POSTGRES_DB" -At -v ON_ERROR_STOP=1 << 'EOF'
SELECT COALESCE(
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

TABLES_CSV=$(psql -h "$POSTGRES_HOST" -p "$POSTGRES_PORT" -U "$POSTGRES_USER" -d "$POSTGRES_DB" -At -v ON_ERROR_STOP=1 -c "SELECT string_agg(tablename, ',' ORDER BY tablename) FROM pg_tables WHERE schemaname = 'public';")

DUMP_SHA256=$(sha256sum "$TMP_DUMP" | awk '{print $1}')
DUMP_BYTES=$(wc -c < "$TMP_DUMP" | tr -d ' ')
DUMP_BASENAME=$(basename "$BACKUP_FILE")

printf '%s  %s\n' "$DUMP_SHA256" "$DUMP_BASENAME" > "$TMP_CHECKSUM"

cat > "$TMP_MANIFEST" << EOF
format=pg_dump-custom
database=${POSTGRES_DB}
schema_version=${SCHEMA_VERSION}
schema_dirty=false
captured_at_utc=${CAPTURED_AT_UTC}
latest_data_at_utc=${LATEST_DATA_AT_UTC}
size_bytes=${DUMP_BYTES}
sha256=${DUMP_SHA256}
tables=${TABLES_CSV}
EOF

mv "$TMP_DUMP" "$BACKUP_FILE"
mv "$TMP_CHECKSUM" "$CHECKSUM_FILE"
mv "$TMP_MANIFEST" "$MANIFEST_FILE"

echo "[$(date -u +"%Y-%m-%dT%H:%M:%SZ")] Backup completed successfully. Size: ${DUMP_BYTES} bytes, schema_version=${SCHEMA_VERSION}, latest_data_at_utc=${LATEST_DATA_AT_UTC}, sha256=${DUMP_SHA256}"

# Clean up dumps and sidecar files older than RETENTION_DAYS
echo "[$(date -u +"%Y-%m-%dT%H:%M:%SZ")] Cleaning up backups older than ${RETENTION_DAYS} days..."
find "$BACKUP_DIR" -type f \( -name "${POSTGRES_DB}_*.dump" -o -name "${POSTGRES_DB}_*.dump.sha256" -o -name "${POSTGRES_DB}_*.dump.manifest" \) -mtime +"$RETENTION_DAYS" -exec rm -f {} \; || true

echo "[$(date -u +"%Y-%m-%dT%H:%M:%SZ")] Backup routine finished."
