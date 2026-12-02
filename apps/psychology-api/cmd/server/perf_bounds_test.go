package main

import (
	"context"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"psychology/api/internal/platform/db"
	"psychology/api/internal/platform/tenantctx"
	"psychology/api/internal/reports"
	"psychology/api/internal/testsupport/dbfixture"
	"psychology/api/internal/workshops"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type queryCounterTracer struct {
	queries atomic.Int32
}

func (q *queryCounterTracer) TraceQueryStart(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryStartData) context.Context {
	trimmed := strings.TrimSpace(data.SQL)
	upper := strings.ToUpper(trimmed)
	if strings.HasPrefix(upper, "BEGIN") || strings.HasPrefix(upper, "COMMIT") ||
		strings.HasPrefix(upper, "ROLLBACK") || strings.Contains(data.SQL, "set_config('app.tenant_id'") {
		return ctx
	}
	q.queries.Add(1)
	return ctx
}

func (q *queryCounterTracer) TraceQueryEnd(context.Context, *pgx.Conn, pgx.TraceQueryEndData) {}

func checkPerformanceBounds(t *testing.T) {
	t.Helper()
	t.Run("bounded workshop list, report metrics queries, and query plans", func(t *testing.T) {
		ctx := context.Background()
		adminPool := dbfixture.Connect(t, dbfixture.AdminDSN, "phase1_admin")
		tracer := &queryCounterTracer{}
		cfg, err := pgxpool.ParseConfig(dbfixture.Connect(t, dbfixture.AppDSN, "app_user").Config().ConnString())
		if err != nil {
			t.Fatal(err)
		}
		cfg.ConnConfig.Tracer = tracer
		appPool, err := pgxpool.NewWithConfig(ctx, cfg)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(appPool.Close)

		tracedStore := db.NewStore(appPool)
		clinicPerf := uuid.New()
		clinicEmpty := uuid.New()
		t.Cleanup(func() {
			_, _ = adminPool.Exec(context.Background(), "DELETE FROM tenants WHERE id IN ($1, $2)", clinicPerf, clinicEmpty)
		})
		for _, id := range []uuid.UUID{clinicPerf, clinicEmpty} {
			if _, err := adminPool.Exec(ctx, "INSERT INTO tenants (id, name, slug) VALUES ($1, 'Perf Clinic', $2)", id, id.String()); err != nil {
				t.Fatal(err)
			}
		}

		// Seed 5 published workshops (varying active/confirmed/expired holds) + 1 draft workshop.
		base := time.Now().UTC().Add(48 * time.Hour)
		workshopIDs := make([]uuid.UUID, 5)
		if err := tracedStore.WithTenantTx(tenantctx.With(ctx, clinicPerf), func(tx pgx.Tx, tid uuid.UUID) error {
			for i := 0; i < 5; i++ {
				wid := uuid.New()
				workshopIDs[i] = wid
				starts := base.Add(time.Duration(i*24) * time.Hour)
				if _, err := tx.Exec(ctx, `
					INSERT INTO workshops (id, tenant_id, title, slug, instructor_name, location, starts_at, ends_at, registration_deadline, capacity, price_rials, status, topic)
					VALUES ($1, $2, $3, $4, 'دکتر آزمون', 'تهران', $5, $6, $7, 4, 100000, 'published', 'anxiety')
				`, wid, tid, "کارگاه "+string(rune('A'+i)), "ws-"+wid.String(), starts, starts.Add(2*time.Hour), starts.Add(-1*time.Hour)); err != nil {
					return err
				}
				// 1 confirmed + 1 active pending hold + 1 expired hold per workshop -> active=2, confirmed=1, pending=1, remaining=2.
				for _, reg := range []struct {
					status string
					offset string
					phone  string
				}{
					{"confirmed", "+10 minutes", "09120000001"},
					{"pending_payment", "+10 minutes", "09120000002"},
					{"pending_payment", "-10 minutes", "09120000003"},
				} {
					if _, err := tx.Exec(ctx, `
						INSERT INTO workshop_registrations (tenant_id, workshop_id, guest_name, guest_phone, status, expires_at, guest_lookup_hash)
						VALUES ($1, $2, 'مهمان', $3, $4, now() + $5::interval, $6)
					`, tid, wid, reg.phone, reg.status, reg.offset, uuid.NewString()); err != nil {
						return err
					}
				}
			}
			draftID := uuid.New()
			if _, err := tx.Exec(ctx, `
				INSERT INTO workshops (id, tenant_id, title, slug, instructor_name, location, starts_at, ends_at, registration_deadline, capacity, price_rials, status, topic)
				VALUES ($1, $2, 'کارگاه پیش‌نویس', $3, 'دکتر آزمون', 'تهران', $4, $5, $6, 5, 0, 'draft', 'anxiety')
			`, draftID, tid, "ws-draft-"+draftID.String(), base.Add(200*time.Hour), base.Add(202*time.Hour), base.Add(199*time.Hour)); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `
				INSERT INTO purchases (tenant_id, item_type, item_id, amount_rials, title_snapshot, status)
				VALUES ($1, 'workshop', $2, 100000, 'کارگاه', 'completed')
			`, tid, workshopIDs[0]); err != nil {
				return err
			}
			return nil
		}); err != nil {
			t.Fatal(err)
		}

		wsService := workshops.NewService(nil).WithCatalogStore(tracedStore)

		// 1. Public list must execute in 1 SQL query regardless of workshop count (no N+1).
		tracer.queries.Store(0)
		pubItems, err := wsService.ListPublishedWorkshops(ctx, clinicPerf)
		if err != nil {
			t.Fatalf("list published workshops: %v", err)
		}
		if got := tracer.queries.Load(); got != 1 {
			t.Fatalf("expected 1 SQL query for ListPublishedWorkshops across 5 workshops, executed %d", got)
		}
		if len(pubItems) != 5 {
			t.Fatalf("expected 5 published workshops, got %d", len(pubItems))
		}
		for i, item := range pubItems {
			if item.ID != workshopIDs[i] {
				t.Fatalf("expected ASC sort order at %d: got %s, want %s", i, item.ID, workshopIDs[i])
			}
			if item.RemainingCapacity != 2 || !item.IsRegistrationOpen {
				t.Fatalf("unexpected workshop %d capacity=%d open=%v", i, item.RemainingCapacity, item.IsRegistrationOpen)
			}
		}

		// Empty clinic returns empty slice in 1 query.
		tracer.queries.Store(0)
		emptyItems, err := wsService.ListPublishedWorkshops(ctx, clinicEmpty)
		if err != nil {
			t.Fatal(err)
		}
		if len(emptyItems) != 0 || tracer.queries.Load() != 1 {
			t.Fatalf("empty clinic published workshops: len=%d queries=%d", len(emptyItems), tracer.queries.Load())
		}

		// 2. Admin list must execute in 1 SQL query regardless of workshop count (no 2N+1).
		tracer.queries.Store(0)
		adminItems, err := wsService.ListAdminWorkshops(ctx, clinicPerf, nil)
		if err != nil {
			t.Fatalf("list admin workshops: %v", err)
		}
		if got := tracer.queries.Load(); got != 1 {
			t.Fatalf("expected 1 SQL query for ListAdminWorkshops across 6 workshops, executed %d", got)
		}
		if len(adminItems) != 6 {
			t.Fatalf("expected 6 admin workshops, got %d", len(adminItems))
		}
		if adminItems[0].Status != "draft" || adminItems[1].ID != workshopIDs[4] {
			t.Fatalf("unexpected DESC sort order in admin workshops: %+v", adminItems[:2])
		}
		if adminItems[1].ConfirmedCount != 1 || adminItems[1].PendingCount != 1 {
			t.Fatalf("unexpected admin counts: confirmed=%d pending=%d", adminItems[1].ConfirmedCount, adminItems[1].PendingCount)
		}

		// 3. Reports metrics must be bounded to 2 SQL queries (summary + refunds) while preserving snapshot totals.
		repService := reports.NewServiceWithStore(tracedStore)
		tracer.queries.Store(0)
		metrics, err := repService.GetTenantMetrics(tenantctx.With(ctx, clinicPerf), clinicPerf)
		if err != nil {
			t.Fatalf("get tenant metrics: %v", err)
		}
		if got := tracer.queries.Load(); got > 2 {
			t.Fatalf("expected at most 2 SQL queries for GetTenantMetrics, executed %d", got)
		}
		if metrics.Workshops.TotalWorkshops != 6 || metrics.Workshops.PublishedWorkshops != 5 ||
			metrics.Workshops.DraftWorkshops != 1 || metrics.Workshops.ConfirmedRegistrations != 5 ||
			metrics.Financial.GrossRevenueRials != 100000 {
			t.Fatalf("unexpected metrics totals: %+v", metrics)
		}

		// 4. Verify PostgreSQL query plans execute cleanly under app_user RLS.
		if err := tracedStore.WithTenantTx(tenantctx.With(ctx, clinicPerf), func(tx pgx.Tx, tid uuid.UUID) error {
			rows, err := tx.Query(ctx, `EXPLAIN SELECT w.id FROM workshops w LEFT JOIN workshop_registrations r ON r.tenant_id = w.tenant_id AND r.workshop_id = w.id WHERE w.tenant_id = $1 AND w.status = 'published' GROUP BY w.id`, tid)
			if err != nil {
				return err
			}
			defer rows.Close()
			var plan []string
			for rows.Next() {
				var line string
				if err := rows.Scan(&line); err != nil {
					return err
				}
				plan = append(plan, line)
			}
			t.Logf("workshop list plan (%d lines): %s", len(plan), strings.Join(plan, " | "))
			return rows.Err()
		}); err != nil {
			t.Fatal(err)
		}
	})
}
