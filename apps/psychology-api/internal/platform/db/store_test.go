package db_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"psychology/api/internal/platform/db"
	"psychology/api/internal/platform/tenantctx"
	"psychology/api/internal/settings"
	"psychology/api/internal/testsupport/dbfixture"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func TestWithTenantTxWithoutTenant(t *testing.T) {
	store := db.NewStore(nil)
	ctx := context.Background()

	err := store.WithTenantTx(ctx, func(tx pgx.Tx, tenantID uuid.UUID) error {
		return nil
	})

	if err != db.ErrNoTenant {
		t.Fatalf("expected ErrNoTenant, got %v", err)
	}
}

func TestWithTenantTxContextDetection(t *testing.T) {
	tenantID := uuid.New()
	ctx := tenantctx.With(context.Background(), tenantID)

	id, ok := tenantctx.ID(ctx)
	if !ok || id != tenantID {
		t.Fatalf("expected to detect tenantID %s in context, got %s (ok=%v)", tenantID, id, ok)
	}
}

func TestWithTenantTxRejectsInvalidScope(t *testing.T) {
	ctx := context.Background()
	a, b := uuid.New(), uuid.New()
	for name, scoped := range map[string]context.Context{
		"zero":                    tenantctx.With(ctx, uuid.Nil),
		"zero replaced":           tenantctx.With(tenantctx.With(ctx, uuid.Nil), a),
		"conflicting replacement": tenantctx.With(tenantctx.With(ctx, a), b),
		"conflict then rebound":   tenantctx.With(tenantctx.With(tenantctx.With(ctx, a), b), a),
	} {
		t.Run(name, func(t *testing.T) {
			if id, ok := tenantctx.ID(scoped); ok {
				t.Fatalf("invalid scope resolved to %s", id)
			}
			if err := db.NewStore(nil).WithTenantTx(scoped, func(pgx.Tx, uuid.UUID) error {
				t.Fatal("invalid scope reached callback")
				return nil
			}); !errors.Is(err, db.ErrNoTenant) {
				t.Fatalf("expected ErrNoTenant, got %v", err)
			}
		})
	}
}

func TestReadTenantRejectsZeroScopeBeforeQuery(t *testing.T) {
	ctx := tenantctx.With(context.Background(), uuid.Nil)
	_, err := db.ReadTenant(ctx, nil, uuid.New(), 0, func(pgx.Tx) int { return 0 }, func(int) (int, error) {
		t.Error("invalid scope reached query")
		return 0, nil
	})
	if !errors.Is(err, db.ErrNoTenant) {
		t.Fatalf("expected ErrNoTenant, got %v", err)
	}
}

func TestWithTenantTxLivePoolAndRollback(t *testing.T) {
	app := dbfixture.Connect(t, dbfixture.AppDSN, "app_user")
	admin := dbfixture.Connect(t, dbfixture.AdminDSN, "phase1_admin")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	a, b := uuid.New(), uuid.New()
	_, err := admin.Exec(ctx, `
		INSERT INTO tenants (id, name, slug, status)
		VALUES ($1, 'Clinic A', $2, 'active'), ($3, 'Clinic B', $4, 'active')
	`, a, a.String(), b, b.String())
	if err != nil {
		t.Fatal(err)
	}

	store := db.NewStore(app)
	svc := settings.NewServiceWithStore(store)
	ctxA, ctxB := tenantctx.With(ctx, a), tenantctx.With(ctx, b)
	for _, tc := range []struct {
		ctx   context.Context
		id    uuid.UUID
		title string
	}{{ctxA, a, "Clinic A"}, {ctxB, b, "Clinic B"}} {
		if err := store.WithTenantTx(tc.ctx, func(tx pgx.Tx, id uuid.UUID) error {
			if id != tc.id {
				t.Fatalf("scope is %s, want %s", id, tc.id)
			}
			_, err := tx.Exec(ctx, "INSERT INTO site_settings (tenant_id, title) VALUES ($1, $2)", id, tc.title)
			return err
		}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := svc.GetSettings(ctxA, b); !errors.Is(err, db.ErrNoTenant) {
		t.Errorf("settings must reject conflicting scope, got %v", err)
	}

	var pidA, pidB, pidUnscoped int
	for _, tc := range []struct {
		ctx   context.Context
		title string
		pid   *int
	}{{ctxA, "Clinic A", &pidA}, {ctxB, "Clinic B", &pidB}} {
		if err := store.WithTenantTx(tc.ctx, func(tx pgx.Tx, _ uuid.UUID) error {
			var count int
			var title string
			// Both fixture tenants are requested explicitly to exercise RLS.
			err := tx.QueryRow(ctx, `
				SELECT pg_backend_pid(), count(*), coalesce(min(title), '')
				FROM site_settings WHERE tenant_id IN ($1, $2)
			`, a, b).Scan(tc.pid, &count, &title)
			if err == nil && (count != 1 || title != tc.title) {
				t.Fatalf("expected only %q, found %d rows with minimum title %q", tc.title, count, title)
			}
			return err
		}); err != nil {
			t.Fatal(err)
		}
	}

	abort := errors.New("abort compound operation")
	err = store.WithTenantTx(ctxA, func(tx pgx.Tx, id uuid.UUID) error {
		if _, err := tx.Exec(ctx, "UPDATE site_settings SET title = 'rolled back' WHERE tenant_id = $1", id); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "INSERT INTO outbox_events (tenant_id, event_type) VALUES ($1, 'site.updated')", id); err != nil {
			return err
		}
		return abort
	})
	if !errors.Is(err, abort) {
		t.Fatalf("expected callback error, got %v", err)
	}
	var visible int
	if err := app.QueryRow(ctx, "SELECT pg_backend_pid(), count(*) FROM site_settings WHERE tenant_id IN ($1, $2)", a, b).
		Scan(&pidUnscoped, &visible); err != nil {
		t.Fatal(err)
	}
	if pidA != pidB || pidA != pidUnscoped || visible != 0 {
		t.Fatalf("expected one reused session and no unscoped rows, got PIDs %d/%d/%d and %d rows", pidA, pidB, pidUnscoped, visible)
	}
	if err := store.WithTenantTx(ctxA, func(tx pgx.Tx, id uuid.UUID) error {
		var title string
		var events int
		err := tx.QueryRow(ctx, `
			SELECT title, (SELECT count(*) FROM outbox_events WHERE tenant_id = $1)
			FROM site_settings WHERE tenant_id = $1
		`, id).Scan(&title, &events)
		if err == nil && (title != "Clinic A" || events != 0) {
			t.Fatalf("rollback left title %q and %d outbox events", title, events)
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
}
