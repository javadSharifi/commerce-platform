package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"psychology/api/internal/platform/cache"
	"psychology/api/internal/platform/db"
	"psychology/api/internal/platform/tenantctx"
	"psychology/api/internal/testsupport/dbfixture"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type spyCDNPurger struct {
	mu      sync.Mutex
	calls   map[string]int
	failErr error
}

func (s *spyCDNPurger) Purge(_ context.Context, host string, _ []string) error {
	if s.failErr != nil {
		return s.failErr
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.calls == nil {
		s.calls = make(map[string]int)
	}
	s.calls[host]++
	return nil
}

func checkOutboxDurability(t *testing.T, appStore *db.Store, tenant uuid.UUID, host string) {
	t.Helper()
	ctx := context.Background()
	scope := tenantctx.With(ctx, tenant)
	workerPool := dbfixture.Connect(t, dbfixture.WorkerDSN, "worker_user")
	adminPool := dbfixture.Connect(t, dbfixture.AdminDSN, "phase1_admin")

	drainOutbox := func(t *testing.T) {
		t.Helper()
		if _, err := adminPool.Exec(ctx, "DELETE FROM outbox_events WHERE tenant_id = $1", tenant); err != nil {
			t.Fatalf("clean outbox events: %v", err)
		}
	}

	t.Run("two worker_user processes claim disjoin events atomically without collision", func(t *testing.T) {
		drainOutbox(t)
		t.Cleanup(func() {
			_, _ = adminPool.Exec(context.Background(), "DELETE FROM outbox_events WHERE tenant_id = $1", tenant)
		})

		const totalEvents = 6
		for i := 0; i < totalEvents; i++ {
			if err := appStore.WithTenantTx(scope, func(tx pgx.Tx, tid uuid.UUID) error {
				return cache.InsertCacheInvalidationEvent(ctx, tx, tid, "site.updated", host, []string{"/", "/courses"})
			}); err != nil {
				t.Fatalf("seed event %d: %v", i, err)
			}
		}

		purger := &spyCDNPurger{}
		worker1 := cache.NewOutboxWorker(workerPool, purger, cache.WithWorkerID("w1"), cache.WithLeaseDuration(5*time.Second))
		worker2 := cache.NewOutboxWorker(workerPool, purger, cache.WithWorkerID("w2"), cache.WithLeaseDuration(5*time.Second))

		start := make(chan struct{})
		var totalCompleted atomic.Int64
		var wg sync.WaitGroup
		for _, w := range []*cache.OutboxWorker{worker1, worker2} {
			wg.Add(1)
			go func(worker *cache.OutboxWorker) {
				defer wg.Done()
				<-start
				for {
					n, err := worker.ProcessBatch(ctx, 2)
					if err != nil {
						t.Errorf("concurrent worker failed: %v", err)
						return
					}
					if n == 0 {
						return
					}
					totalCompleted.Add(int64(n))
				}
			}(w)
		}
		close(start)
		wg.Wait()

		if totalCompleted.Load() != totalEvents {
			t.Fatalf("expected exactly %d total completions across two workers, got %d", totalEvents, totalCompleted.Load())
		}
		if purger.calls[host] != totalEvents {
			t.Fatalf("expected %d CDN purges without duplicate delivery, got %d", totalEvents, purger.calls[host])
		}
	})

	t.Run("crash recovery reclaims expired lease and rejects stale claim completion", func(t *testing.T) {
		drainOutbox(t)
		t.Cleanup(func() {
			_, _ = adminPool.Exec(context.Background(), "DELETE FROM outbox_events WHERE tenant_id = $1", tenant)
		})

		if err := appStore.WithTenantTx(scope, func(tx pgx.Tx, tid uuid.UUID) error {
			return cache.InsertCacheInvalidationEvent(ctx, tx, tid, "blog.updated", host, []string{"/blog"})
		}); err != nil {
			t.Fatal(err)
		}

		// Crash simulator claims event with 40ms lease and never finishes.
		staleOwner := "crashed-worker:" + uuid.NewString()
		claimed, err := cache.ClaimPendingEvents(ctx, workerPool, 5, staleOwner, 40*time.Millisecond)
		if err != nil || len(claimed) != 1 {
			t.Fatalf("initial claim failed: err=%v len=%d", err, len(claimed))
		}
		evID := claimed[0].ID

		// Wait until PostgreSQL clock sees lease_expires_at <= now().
		time.Sleep(80 * time.Millisecond)

		recoveryPurger := &spyCDNPurger{}
		recoveredWorker := cache.NewOutboxWorker(workerPool, recoveryPurger, cache.WithWorkerID("recovered"))
		processed, err := recoveredWorker.ProcessBatch(ctx, 5)
		if err != nil || processed != 1 {
			t.Fatalf("recovered worker expected 1 completed event, got %d (err=%v)", processed, err)
		}

		// Late completion/failure from the crashed claim must be rejected cleanly.
		if err := cache.MarkClaimedEventCompleted(ctx, workerPool, evID, staleOwner); !errors.Is(err, cache.ErrClaimLost) {
			t.Fatalf("expected ErrClaimLost on stale complete, got %v", err)
		}
		if err := cache.MarkClaimedEventFailed(ctx, workerPool, evID, staleOwner, "stale err", 1, 3, nil); !errors.Is(err, cache.ErrClaimLost) {
			t.Fatalf("expected ErrClaimLost on stale fail, got %v", err)
		}
	})

	t.Run("provider failure, missing credentials, and cooldown preserve pending events", func(t *testing.T) {
		drainOutbox(t)
		t.Cleanup(func() {
			_, _ = adminPool.Exec(context.Background(), "DELETE FROM outbox_events WHERE tenant_id = $1", tenant)
		})

		if err := appStore.WithTenantTx(scope, func(tx pgx.Tx, tid uuid.UUID) error {
			return cache.InsertCacheInvalidationEvent(ctx, tx, tid, "site.updated", host, []string{"/"})
		}); err != nil {
			t.Fatal(err)
		}

		// Missing ArvanCloud credentials must record failure + retry cooldown, never completed.
		unconfiguredWorker := cache.NewOutboxWorker(
			workerPool,
			cache.NewArvanCloudPurger("", nil),
			cache.WithRetryCooldown(10*time.Second),
			cache.WithMaxRetries(3),
		)
		rep1, err := unconfiguredWorker.ProcessBatchDetailed(ctx, 5)
		if err != nil {
			t.Fatalf("unconfigured purger batch errored at DB layer: %v", err)
		}
		if rep1.Completed != 0 || rep1.FailedAttempts != 1 {
			t.Fatalf("expected 0 completed and 1 failed attempt on missing key, got %+v", rep1)
		}

		// Cooldown must prevent immediate second claim.
		rep2, err := unconfiguredWorker.ProcessBatchDetailed(ctx, 5)
		if err != nil {
			t.Fatalf("cooldown check batch errored: %v", err)
		}
		if rep2.Claimed != 0 || rep2.PendingCount != 1 {
			t.Fatalf("expected cooldown to preserve 1 pending event without reclaim, got %+v", rep2)
		}

		// Disabled CDN config at startup leaves producer outbox events pending.
		_, disabledServe := startFixtureServer(t, uuid.NewString(), "OUTBOX_MODE=disabled", "ARVANCLOUD_API_KEY=")
		req := httptest.NewRequest(http.MethodGet, "/v1/health", nil)
		rec := httptest.NewRecorder()
		disabledServe(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("health check with disabled outbox failed: %d", rec.Code)
		}
		metrics, err := cache.GetOutboxHealthMetrics(ctx, workerPool)
		if err != nil || metrics.PendingCount < 1 {
			t.Fatalf("expected pending event preserved when outbox disabled, got %+v err=%v", metrics, err)
		}
	})

	t.Run("worker_user cannot insert, delete, alter immutable outbox columns, or touch tenant data", func(t *testing.T) {
		for _, stmt := range []struct {
			name string
			sql  string
		}{
			{"insert outbox_events", `INSERT INTO outbox_events (tenant_id, event_type) VALUES ('` + tenant.String() + `', 'rogue')`},
			{"delete outbox_events", `DELETE FROM outbox_events`},
			{"mutate immutable outbox payload", `UPDATE outbox_events SET payload = '{}'::jsonb`},
			{"read tenant courses table", `SELECT count(*) FROM courses`},
			{"mutate site_settings", `UPDATE site_settings SET title = 'hijacked'`},
		} {
			if _, err := workerPool.Exec(ctx, stmt.sql); err == nil {
				t.Errorf("least privilege violation: worker_user was allowed to %s", stmt.name)
			}
		}
	})
}
