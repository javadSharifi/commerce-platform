package migrate_test

import (
	"context"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"psychology/api/internal/platform/migrate"
	"psychology/api/internal/testsupport/dbfixture"
	"psychology/api/migrations"

	"github.com/jackc/pgx/v5"
)

func TestLoadMigrationsFromEmbed(t *testing.T) {
	list, err := migrate.Load(migrations.Files)
	if err != nil {
		t.Fatalf("load embedded migrations: %v", err)
	}
	if len(list) < 16 {
		t.Fatalf("expected at least 16 migrations, got %d", len(list))
	}
	if list[0].Version != 1 || list[len(list)-1].Version != migrate.LatestVersion(list) {
		t.Fatalf("unexpected migration bounds: first=%d last=%d", list[0].Version, list[len(list)-1].Version)
	}
	for i, m := range list {
		if m.Version != int64(i+1) {
			t.Fatalf("expected sequential version %d, got %d", i+1, m.Version)
		}
		if strings.TrimSpace(m.UpSQL) == "" || strings.TrimSpace(m.DownSQL) == "" {
			t.Fatalf("migration %d has empty SQL", m.Version)
		}
	}
}

func TestLoadMigrationsRejectsGapsAndMissingDown(t *testing.T) {
	_, err := migrate.Load(fstest.MapFS{
		"000001_init.up.sql":   &fstest.MapFile{Data: []byte("SELECT 1;")},
		"000001_init.down.sql": &fstest.MapFile{Data: []byte("SELECT 1;")},
		"000003_gap.up.sql":    &fstest.MapFile{Data: []byte("SELECT 1;")},
		"000003_gap.down.sql":  &fstest.MapFile{Data: []byte("SELECT 1;")},
	})
	if err == nil {
		t.Fatal("expected gap error")
	}

	_, err = migrate.Load(fstest.MapFS{
		"000001_init.up.sql": &fstest.MapFile{Data: []byte("SELECT 1;")},
	})
	if err == nil {
		t.Fatal("expected missing down migration error")
	}
}

func TestMigrate_LiveEmptyUpgradeFailureAndRoleDenial(t *testing.T) {
	adminPool := dbfixture.ConnectMigration(t)
	appPool := dbfixture.Connect(t, dbfixture.AppDSN, "app_user")
	workerPool := dbfixture.Connect(t, dbfixture.WorkerDSN, "worker_user")

	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	// Ensure the migration fixture starts clean and returns clean for subsequent tests.
	cleanup := func(failOnErr bool) {
		cleanCtx, cleanCancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cleanCancel()
		_, _ = adminPool.Exec(cleanCtx, "DELETE FROM public.tenants WHERE slug = 'upgrade-clinic'")
		list, err := migrate.Load(migrations.Files)
		if err == nil {
			if forceErr := migrate.Force(cleanCtx, adminPool, migrate.LatestVersion(list)); forceErr != nil && failOnErr {
				t.Errorf("cleanup force: %v", forceErr)
			}
			if _, downErr := migrate.Down(cleanCtx, adminPool, list, len(list)); downErr != nil && failOnErr {
				t.Errorf("cleanup down: %v", downErr)
			}
		}
		if _, dropErr := adminPool.Exec(cleanCtx, "DROP TABLE IF EXISTS public.schema_migrations"); dropErr != nil && failOnErr {
			t.Errorf("cleanup drop schema_migrations: %v", dropErr)
		}
	}
	cleanup(false)
	t.Cleanup(func() { cleanup(true) })

	list, err := migrate.Load(migrations.Files)
	if err != nil {
		t.Fatalf("load migrations: %v", err)
	}
	expected := migrate.LatestVersion(list)

	// 1. Empty database must report unmigrated / incompatible.
	st, err := migrate.ReadStatus(ctx, adminPool, expected)
	if err != nil {
		t.Fatalf("read empty status: %v", err)
	}
	if st.Exists || st.Compatible || st.Version != 0 {
		t.Fatalf("expected unmigrated empty status, got %+v", st)
	}

	// 2. Partial migration + representative rows + upgrade to latest.
	if len(list) < 14 {
		t.Fatalf("unexpectedly small migration list: %d", len(list))
	}
	res, err := migrate.Up(ctx, adminPool, list[:13])
	if err != nil {
		t.Fatalf("partial up failed: %v", err)
	}
	if res.VersionAfter != 13 {
		t.Fatalf("expected version 13 after partial up, got %d", res.VersionAfter)
	}

	var tenantID string
	if err := adminPool.QueryRow(ctx, `
		INSERT INTO tenants (name, slug) VALUES ('Upgrade Clinic', 'upgrade-clinic') RETURNING id::text
	`).Scan(&tenantID); err != nil {
		t.Fatalf("seed representative tenant row: %v", err)
	}
	if _, err := adminPool.Exec(ctx, `
		INSERT INTO site_settings (tenant_id, title, palette_id) VALUES ($1, 'کلینیک ارتقا', 'calm-sage')
	`, tenantID); err != nil {
		t.Fatalf("seed representative settings row: %v", err)
	}

	// Upgrade remaining migrations (14..latest) with existing rows present.
	res, err = migrate.Up(ctx, adminPool, list)
	if err != nil {
		t.Fatalf("upgrade up failed: %v", err)
	}
	if res.VersionBefore != 13 || res.VersionAfter != expected {
		t.Fatalf("expected upgrade 13 -> %d, got %+v", expected, res)
	}
	var preservedTitle string
	if err := adminPool.QueryRow(ctx, `SELECT title FROM site_settings WHERE tenant_id = $1`, tenantID).Scan(&preservedTitle); err != nil {
		t.Fatalf("read upgraded row: %v", err)
	}
	if preservedTitle != "کلینیک ارتقا" {
		t.Fatalf("upgrade altered existing row title: %q", preservedTitle)
	}

	// 3. Runtime app_user can read migration status, but runtime roles cannot alter schema or run migrations.
	// Check both the runtime pool (primary fixture DB) and SET LOCAL ROLE app_user on the migration DB.
	appStatus, err := migrate.ReadStatus(ctx, appPool, expected)
	if err != nil {
		t.Fatalf("app_user status check failed: %v", err)
	}
	if !appStatus.Exists || appStatus.Dirty || appStatus.Version != expected || !appStatus.Compatible {
		t.Fatalf("unexpected app_user migration status: %+v", appStatus)
	}
	if err := pgx.BeginFunc(ctx, adminPool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SET LOCAL ROLE app_user"); err != nil {
			return err
		}
		st, err := migrate.ReadStatus(ctx, tx, expected)
		if err != nil {
			return err
		}
		if !st.Exists || st.Dirty || st.Version != expected || !st.Compatible {
			t.Fatalf("unexpected app_user status on migration DB: %+v", st)
		}
		return nil
	}); err != nil {
		t.Fatalf("migration DB app_user role check failed: %v", err)
	}
	if _, err := appPool.Exec(ctx, "CREATE TABLE runtime_ddl_forbidden (id int)"); err == nil {
		t.Fatal("expected app_user CREATE TABLE to be denied")
	}
	if _, err := appPool.Exec(ctx, "INSERT INTO schema_migrations (version, dirty) VALUES (999, false)"); err == nil {
		t.Fatal("expected app_user INSERT into schema_migrations to be denied")
	}
	if _, err := workerPool.Exec(ctx, "CREATE TABLE worker_ddl_forbidden (id int)"); err == nil {
		t.Fatal("expected worker_user CREATE TABLE to be denied")
	}
	if _, err := workerPool.Exec(ctx, "SELECT version FROM schema_migrations"); err == nil {
		t.Fatal("expected worker_user SELECT on schema_migrations to be denied")
	}

	// 4. Migration failure marks dirty=true, blocks subsequent runs and readiness, and Force recovers.
	failing := append(append([]migrate.Migration{}, list...), migrate.Migration{
		Version: expected + 1,
		Name:    "broken_test_migration",
		UpSQL:   "CREATE TABLE broken_ok (id int); SELECT * FROM non_existent_table_xyz;",
		DownSQL: "DROP TABLE IF EXISTS broken_ok;",
	})
	if _, err := migrate.Up(ctx, adminPool, failing); err == nil {
		t.Fatal("expected failing migration to return an error")
	}
	dirtyStatus, err := migrate.ReadStatus(ctx, adminPool, expected+1)
	if err != nil {
		t.Fatalf("read dirty status: %v", err)
	}
	if !dirtyStatus.Dirty || dirtyStatus.Compatible {
		t.Fatalf("expected dirty incompatible status after failed migration, got %+v", dirtyStatus)
	}
	if err := pgx.BeginFunc(ctx, adminPool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SET LOCAL ROLE app_user"); err != nil {
			return err
		}
		st, err := migrate.ReadStatus(ctx, tx, expected+1)
		if err != nil {
			return err
		}
		if !st.Dirty || st.Compatible {
			t.Fatalf("expected app_user to observe dirty incompatible status, got %+v", st)
		}
		return nil
	}); err != nil {
		t.Fatalf("app_user dirty status check failed: %v", err)
	}
	if _, err := migrate.Up(ctx, adminPool, list); err == nil {
		t.Fatal("expected subsequent Up to refuse while dirty")
	}
	var brokenTableExists bool
	if err := adminPool.QueryRow(ctx, "SELECT to_regclass('public.broken_ok') IS NOT NULL").Scan(&brokenTableExists); err != nil {
		t.Fatal(err)
	}
	if brokenTableExists {
		t.Fatal("expected failed migration DDL transaction to roll back")
	}
	if err := migrate.Force(ctx, adminPool, expected); err != nil {
		t.Fatalf("force clear dirty failed: %v", err)
	}
	cleanAfterForce, err := migrate.ReadStatus(ctx, appPool, expected)
	if err != nil {
		t.Fatal(err)
	}
	if cleanAfterForce.Dirty || !cleanAfterForce.Compatible || cleanAfterForce.Version != expected {
		t.Fatalf("expected clean status after Force, got %+v", cleanAfterForce)
	}
}
