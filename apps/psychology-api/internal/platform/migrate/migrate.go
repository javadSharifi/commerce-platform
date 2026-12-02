package migrate

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"sort"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const advisoryLockID int64 = 7420819201

// Migration represents a paired SQL schema migration.
type Migration struct {
	Version int64
	Name    string
	UpSQL   string
	DownSQL string
}

// Status captures the observed schema_migrations state vs the expected version.
type Status struct {
	Exists          bool
	Version         int64
	Dirty           bool
	ExpectedVersion int64
	Compatible      bool
}

// Result reports the migrations applied or rolled back in one run.
type Result struct {
	VersionBefore int64
	VersionAfter  int64
	Applied       []int64
}

// QueryRower is satisfied by pgxpool.Pool, pgx.Conn, and pgx.Tx.
type QueryRower interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// Load parses, pairs, and validates sequential SQL migrations from fsys.
func Load(fsys fs.FS) ([]Migration, error) {
	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return nil, fmt.Errorf("read migrations directory: %w", err)
	}

	type rawPair struct {
		name    string
		upSQL   string
		downSQL string
		hasUp   bool
		hasDown bool
	}
	byVersion := make(map[int64]*rawPair)

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		filename := entry.Name()
		var direction string
		var stem string
		switch {
		case strings.HasSuffix(filename, ".up.sql"):
			direction = "up"
			stem = strings.TrimSuffix(filename, ".up.sql")
		case strings.HasSuffix(filename, ".down.sql"):
			direction = "down"
			stem = strings.TrimSuffix(filename, ".down.sql")
		default:
			continue
		}

		parts := strings.SplitN(stem, "_", 2)
		if len(parts) != 2 || parts[1] == "" {
			return nil, fmt.Errorf("invalid migration filename %q", filename)
		}
		version, err := strconv.ParseInt(parts[0], 10, 64)
		if err != nil || version <= 0 {
			return nil, fmt.Errorf("invalid migration version in %q", filename)
		}

		content, err := fs.ReadFile(fsys, filename)
		if err != nil {
			return nil, fmt.Errorf("read migration %q: %w", filename, err)
		}
		sqlText := string(content)
		if strings.TrimSpace(sqlText) == "" {
			return nil, fmt.Errorf("migration %q is empty", filename)
		}

		pair := byVersion[version]
		if pair == nil {
			pair = &rawPair{name: parts[1]}
			byVersion[version] = pair
		} else if pair.name != parts[1] {
			return nil, fmt.Errorf("mismatched migration names for version %d: %q vs %q", version, pair.name, parts[1])
		}

		if direction == "up" {
			if pair.hasUp {
				return nil, fmt.Errorf("duplicate up migration for version %d", version)
			}
			pair.upSQL = sqlText
			pair.hasUp = true
		} else {
			if pair.hasDown {
				return nil, fmt.Errorf("duplicate down migration for version %d", version)
			}
			pair.downSQL = sqlText
			pair.hasDown = true
		}
	}

	if len(byVersion) == 0 {
		return nil, errors.New("no migrations found")
	}

	versions := make([]int64, 0, len(byVersion))
	for v := range byVersion {
		versions = append(versions, v)
	}
	sort.Slice(versions, func(i, j int) bool { return versions[i] < versions[j] })

	out := make([]Migration, 0, len(versions))
	for idx, v := range versions {
		expected := int64(idx + 1)
		if v != expected {
			return nil, fmt.Errorf("non-sequential migration version: expected %d, got %d", expected, v)
		}
		pair := byVersion[v]
		if !pair.hasUp || !pair.hasDown {
			return nil, fmt.Errorf("migration %06d_%s is missing up or down SQL", v, pair.name)
		}
		out = append(out, Migration{
			Version: v,
			Name:    pair.name,
			UpSQL:   pair.upSQL,
			DownSQL: pair.downSQL,
		})
	}
	return out, nil
}

// LatestVersion returns the highest migration version in list, or 0 if empty.
func LatestVersion(list []Migration) int64 {
	if len(list) == 0 {
		return 0
	}
	return list[len(list)-1].Version
}

// FormatVersion formats a migration version for logs and readiness payloads.
func FormatVersion(version int64) string {
	return strconv.FormatInt(version, 10)
}

// ReadStatus inspects public.schema_migrations without mutating schema.
func ReadStatus(ctx context.Context, q QueryRower, expectedVersion int64) (Status, error) {
	status := Status{ExpectedVersion: expectedVersion}
	var exists bool
	if err := q.QueryRow(ctx, `SELECT to_regclass('public.schema_migrations') IS NOT NULL`).Scan(&exists); err != nil {
		return status, fmt.Errorf("check schema_migrations presence: %w", err)
	}
	status.Exists = exists
	if !exists {
		return status, nil
	}
	if err := q.QueryRow(ctx, `
		SELECT COALESCE(MAX(version) FILTER (WHERE NOT dirty), 0)::bigint,
		       COALESCE(bool_or(dirty), false)
		FROM public.schema_migrations
	`).Scan(&status.Version, &status.Dirty); err != nil {
		return status, fmt.Errorf("read schema_migrations state: %w", err)
	}
	status.Compatible = !status.Dirty && expectedVersion > 0 && status.Version >= expectedVersion
	return status, nil
}

// Up applies all pending migrations in sequential transactions under an advisory lock.
func Up(ctx context.Context, pool *pgxpool.Pool, list []Migration) (Result, error) {
	var res Result
	err := withAdvisoryLock(ctx, pool, func(conn *pgxpool.Conn) error {
		var migrationsExists, coreExists bool
		if err := conn.QueryRow(ctx, `
			SELECT to_regclass('public.schema_migrations') IS NOT NULL,
			       to_regclass('public.tenants') IS NOT NULL
		`).Scan(&migrationsExists, &coreExists); err != nil {
			return fmt.Errorf("inspect existing schema: %w", err)
		}
		if !migrationsExists && coreExists {
			return errors.New("existing database schema detected without schema_migrations; run migrate baseline <version> before migrate up")
		}
		if err := ensureMigrationsTable(ctx, conn); err != nil {
			return err
		}

		st, err := ReadStatus(ctx, conn, LatestVersion(list))
		if err != nil {
			return err
		}
		if st.Dirty {
			dirtyVersion, _ := readDirtyVersion(ctx, conn)
			return fmt.Errorf("database migration state is dirty at version %d; resolve and run migrate force <version>", dirtyVersion)
		}
		res.VersionBefore = st.Version
		res.VersionAfter = st.Version

		for _, m := range list {
			if m.Version <= st.Version {
				continue
			}
			if _, err := conn.Exec(ctx, `
				INSERT INTO public.schema_migrations (version, dirty, applied_at)
				VALUES ($1, true, now())
				ON CONFLICT (version) DO UPDATE SET dirty = true, applied_at = now()
			`, m.Version); err != nil {
				return fmt.Errorf("mark migration %06d_%s dirty: %w", m.Version, m.Name, err)
			}

			if err := pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error {
				_, execErr := tx.Exec(ctx, m.UpSQL)
				return execErr
			}); err != nil {
				return fmt.Errorf("apply migration %06d_%s: %w", m.Version, m.Name, err)
			}

			if _, err := conn.Exec(ctx, `
				UPDATE public.schema_migrations
				SET dirty = false, applied_at = now()
				WHERE version = $1
			`, m.Version); err != nil {
				return fmt.Errorf("finalize migration %06d_%s: %w", m.Version, m.Name, err)
			}

			res.VersionAfter = m.Version
			res.Applied = append(res.Applied, m.Version)
		}

		return grantRuntimeSelect(ctx, conn)
	})
	return res, err
}

// Down rolls back up to steps applied migrations in reverse order.
func Down(ctx context.Context, pool *pgxpool.Pool, list []Migration, steps int) (Result, error) {
	var res Result
	if steps <= 0 {
		return res, errors.New("rollback steps must be positive")
	}

	byVersion := make(map[int64]Migration, len(list))
	for _, m := range list {
		byVersion[m.Version] = m
	}

	err := withAdvisoryLock(ctx, pool, func(conn *pgxpool.Conn) error {
		st, err := ReadStatus(ctx, conn, LatestVersion(list))
		if err != nil {
			return err
		}
		if !st.Exists {
			return nil
		}
		if st.Dirty {
			dirtyVersion, _ := readDirtyVersion(ctx, conn)
			return fmt.Errorf("database migration state is dirty at version %d; resolve and run migrate force <version>", dirtyVersion)
		}
		res.VersionBefore = st.Version
		res.VersionAfter = st.Version

		rows, err := conn.Query(ctx, `
			SELECT version FROM public.schema_migrations
			WHERE NOT dirty
			ORDER BY version DESC
			LIMIT $1
		`, steps)
		if err != nil {
			return fmt.Errorf("list applied migrations: %w", err)
		}
		var targets []int64
		for rows.Next() {
			var v int64
			if err := rows.Scan(&v); err != nil {
				rows.Close()
				return err
			}
			targets = append(targets, v)
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return err
		}
		rows.Close()

		for _, v := range targets {
			m, ok := byVersion[v]
			if !ok {
				return fmt.Errorf("no down migration registered for applied version %d", v)
			}
			if _, err := conn.Exec(ctx, `UPDATE public.schema_migrations SET dirty = true WHERE version = $1`, v); err != nil {
				return fmt.Errorf("mark rollback %06d_%s dirty: %w", m.Version, m.Name, err)
			}
			if err := pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error {
				_, execErr := tx.Exec(ctx, m.DownSQL)
				return execErr
			}); err != nil {
				return fmt.Errorf("rollback migration %06d_%s: %w", m.Version, m.Name, err)
			}
			if _, err := conn.Exec(ctx, `DELETE FROM public.schema_migrations WHERE version = $1`, v); err != nil {
				return fmt.Errorf("delete rolled-back version %d: %w", v, err)
			}
			res.Applied = append(res.Applied, v)
		}

		after, err := ReadStatus(ctx, conn, LatestVersion(list))
		if err != nil {
			return err
		}
		res.VersionAfter = after.Version
		return nil
	})
	return res, err
}

// Baseline records an initial clean version for a pre-existing unversioned warm volume.
func Baseline(ctx context.Context, pool *pgxpool.Pool, version int64) error {
	if version <= 0 {
		return errors.New("baseline version must be positive")
	}
	return withAdvisoryLock(ctx, pool, func(conn *pgxpool.Conn) error {
		var migrationsExists, coreExists bool
		if err := conn.QueryRow(ctx, `
			SELECT to_regclass('public.schema_migrations') IS NOT NULL,
			       to_regclass('public.tenants') IS NOT NULL
		`).Scan(&migrationsExists, &coreExists); err != nil {
			return fmt.Errorf("inspect schema for baseline: %w", err)
		}
		if !coreExists {
			return errors.New("cannot baseline an empty database; run migrate up instead")
		}
		if err := ensureMigrationsTable(ctx, conn); err != nil {
			return err
		}
		var count int64
		if err := conn.QueryRow(ctx, `SELECT count(*) FROM public.schema_migrations`).Scan(&count); err != nil {
			return err
		}
		if count > 0 {
			return errors.New("schema_migrations already contains rows; baseline only applies to unversioned schemas")
		}
		if err := pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error {
			for v := int64(1); v <= version; v++ {
				if _, err := tx.Exec(ctx, `INSERT INTO public.schema_migrations (version, dirty) VALUES ($1, false)`, v); err != nil {
					return err
				}
			}
			return nil
		}); err != nil {
			return fmt.Errorf("record baseline %d: %w", version, err)
		}
		return grantRuntimeSelect(ctx, conn)
	})
}

// Force sets the clean version state after manual recovery from a failed migration.
func Force(ctx context.Context, pool *pgxpool.Pool, version int64) error {
	if version < 0 {
		return errors.New("forced version cannot be negative")
	}
	return withAdvisoryLock(ctx, pool, func(conn *pgxpool.Conn) error {
		if err := ensureMigrationsTable(ctx, conn); err != nil {
			return err
		}
		if err := pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, `DELETE FROM public.schema_migrations WHERE version > $1`, version); err != nil {
				return err
			}
			if version > 0 {
				if _, err := tx.Exec(ctx, `
					INSERT INTO public.schema_migrations (version, dirty, applied_at)
					VALUES ($1, false, now())
					ON CONFLICT (version) DO UPDATE SET dirty = false, applied_at = now()
				`, version); err != nil {
					return err
				}
			}
			return nil
		}); err != nil {
			return fmt.Errorf("force migration version %d: %w", version, err)
		}
		return grantRuntimeSelect(ctx, conn)
	})
}

func withAdvisoryLock(ctx context.Context, pool *pgxpool.Pool, fn func(conn *pgxpool.Conn) error) error {
	conn, err := pool.Acquire(ctx)
	if err != nil {
		return fmt.Errorf("acquire migration connection: %w", err)
	}
	defer conn.Release()

	if _, err := conn.Exec(ctx, `SELECT pg_advisory_lock($1)`, advisoryLockID); err != nil {
		return fmt.Errorf("acquire migration advisory lock: %w", err)
	}
	defer func() {
		_, _ = conn.Exec(context.Background(), `SELECT pg_advisory_unlock($1)`, advisoryLockID)
	}()

	return fn(conn)
}

func ensureMigrationsTable(ctx context.Context, conn *pgxpool.Conn) error {
	if _, err := conn.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS public.schema_migrations (
			version    bigint      PRIMARY KEY,
			dirty      boolean     NOT NULL DEFAULT false,
			applied_at timestamptz NOT NULL DEFAULT now()
		)
	`); err != nil {
		return fmt.Errorf("ensure schema_migrations table: %w", err)
	}
	return grantRuntimeSelect(ctx, conn)
}

func grantRuntimeSelect(ctx context.Context, conn *pgxpool.Conn) error {
	if _, err := conn.Exec(ctx, `
		DO $$
		BEGIN
			REVOKE ALL ON public.schema_migrations FROM PUBLIC;
			IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'app_user') THEN
				REVOKE INSERT, UPDATE, DELETE, TRUNCATE, REFERENCES, TRIGGER ON public.schema_migrations FROM app_user;
				GRANT SELECT ON public.schema_migrations TO app_user;
			END IF;
		END $$;
	`); err != nil {
		return fmt.Errorf("grant runtime read on schema_migrations: %w", err)
	}
	return nil
}

func readDirtyVersion(ctx context.Context, q QueryRower) (int64, error) {
	var v int64
	err := q.QueryRow(ctx, `SELECT COALESCE(MAX(version), 0)::bigint FROM public.schema_migrations WHERE dirty`).Scan(&v)
	return v, err
}
