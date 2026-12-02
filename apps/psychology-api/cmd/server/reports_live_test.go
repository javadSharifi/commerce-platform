package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"psychology/api/internal/auth"
	"psychology/api/internal/platform/db"
	"psychology/api/internal/platform/tenantctx"
	"psychology/api/internal/reports"
	"psychology/api/internal/testsupport/dbfixture"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func TestServer_LiveTenantMetricsSnapshot(t *testing.T) {
	ctx := context.Background()
	pool := dbfixture.Connect(t, dbfixture.AppDSN, "app_user")
	admin := dbfixture.Connect(t, dbfixture.AdminDSN, "phase1_admin")
	dbfixture.Connect(t, dbfixture.WorkerDSN, "worker_user")
	store := db.NewStore(pool)
	clinicA, clinicB := uuid.New(), uuid.New()
	ownerA, ownerB, receptionist := uuid.New(), uuid.New(), uuid.New()
	shopPurchase := uuid.New()
	t.Cleanup(func() {
		if _, err := pool.Exec(ctx, "DELETE FROM tenants WHERE id IN ($1, $2)", clinicA, clinicB); err != nil {
			t.Error(err)
		}
		if _, err := pool.Exec(ctx, "DELETE FROM panel_identities WHERE id IN ($1, $2, $3)", ownerA, ownerB, receptionist); err != nil {
			t.Error(err)
		}
	})
	for _, clinic := range []uuid.UUID{clinicA, clinicB} {
		if _, err := pool.Exec(ctx, "INSERT INTO tenants (id, name, slug) VALUES ($1, 'Metrics fixture', $2)", clinic, clinic.String()); err != nil {
			t.Fatal(err)
		}
	}
	seedSession := func(clinic, identity uuid.UUID, role string) string {
		t.Helper()
		if _, err := pool.Exec(ctx, `INSERT INTO panel_identities (id, email, password_hash, full_name)
			VALUES ($1, $2, 'fixture', 'Fixture Name')`, identity, identity.String()+"@example.test"); err != nil {
			t.Fatal(err)
		}
		if err := store.WithTenantTx(tenantctx.With(ctx, clinic), func(tx pgx.Tx, tid uuid.UUID) error {
			_, err := tx.Exec(ctx, "INSERT INTO memberships (tenant_id, user_id, role) VALUES ($1, $2, $3)", tid, identity, role)
			return err
		}); err != nil {
			t.Fatal(err)
		}
		token := uuid.NewString()
		if _, err := pool.Exec(ctx, `INSERT INTO panel_sessions (user_id, token_hash, expires_at)
			VALUES ($1, $2, now() + interval '1 hour')`, identity, auth.HashToken(token)); err != nil {
			t.Fatal(err)
		}
		return token
	}
	tokenA := seedSession(clinicA, ownerA, "owner")
	tokenB := seedSession(clinicB, ownerB, "owner")
	tokenReception := seedSession(clinicA, receptionist, "receptionist")

	seedPurchase := func(clinic, id uuid.UUID, kind string, amount int64) {
		t.Helper()
		if err := store.WithTenantTx(tenantctx.With(ctx, clinic), func(tx pgx.Tx, tid uuid.UUID) error {
			_, err := tx.Exec(ctx, `INSERT INTO purchases (id, tenant_id, item_type, item_id, amount_rials, title_snapshot, status)
				VALUES ($1, $2, $3, $4, $5, 'Hidden purchase title', 'completed')`, id, tid, kind, uuid.New(), amount)
			return err
		}); err != nil {
			t.Fatal(err)
		}
	}
	seedPurchase(clinicA, shopPurchase, "workshop", 2_000_001)
	seedPurchase(clinicA, uuid.New(), "course", 1_500_002)
	address, _ := startFixtureServer(t, ownerA.String())
	client := &http.Client{Timeout: 8 * time.Second}
	t.Cleanup(client.CloseIdleConnections)
	get := func(clinic uuid.UUID, token string) (*http.Response, error) {
		request, err := http.NewRequest(http.MethodGet, "http://"+address+"/v1/admin/reports/metrics", nil)
		if err != nil {
			return nil, err
		}
		request.Header.Set("X-Tenant-ID", clinic.String())
		if token != "" {
			request.AddCookie(&http.Cookie{Name: "session_token", Value: token})
		}
		return client.Do(request)
	}
	read := func(t *testing.T, response *http.Response, err error, wantStatus int) reports.TenantMetricsReport {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		if response.StatusCode != wantStatus {
			t.Fatalf("metrics status = %d, want %d", response.StatusCode, wantStatus)
		}
		if cache := response.Header.Get("Cache-Control"); !strings.Contains(cache, "private") || !strings.Contains(cache, "no-store") {
			t.Errorf("metrics status %d has cache control %q", wantStatus, cache)
		}
		if wantStatus != http.StatusOK {
			return reports.TenantMetricsReport{}
		}
		var report reports.TenantMetricsReport
		decoder := json.NewDecoder(response.Body)
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&report); err != nil {
			t.Fatal(err)
		}
		return report
	}
	before := reports.FinancialMetrics{
		TotalPurchases: 2, CompletedPurchases: 2, GrossRevenueRials: 3_500_003,
		NetRevenueRials: 3_500_003, WorkshopRevenueRials: 2_000_001, CourseRevenueRials: 1_500_002,
	}
	t.Run("owner metrics and tenant isolation", func(t *testing.T) {
		for _, fixture := range []struct {
			clinic uuid.UUID
			token  string
			status int
		}{
			{clinicA, "", http.StatusUnauthorized},
			{clinicA, tokenReception, http.StatusForbidden},
			{clinicB, tokenA, http.StatusForbidden},
		} {
			response, err := get(fixture.clinic, fixture.token)
			read(t, response, err, fixture.status)
		}
		response, err := get(clinicB, tokenB)
		empty := read(t, response, err, http.StatusOK)
		if empty.TenantID != clinicB || empty.GeneratedAt.IsZero() ||
			empty.Workshops != (reports.WorkshopMetrics{}) || empty.Booking != (reports.BookingMetrics{}) ||
			empty.Courses != (reports.CourseMetrics{}) || empty.Financial != (reports.FinancialMetrics{}) ||
			empty.PaymentAttempts != (reports.PaymentAttemptMetrics{}) || empty.Media != (reports.MediaMetrics{StorageQuotaBytes: 10_737_418_240}) {
			t.Errorf("empty clinic report: %+v", empty)
		}
		seedPurchase(clinicB, uuid.New(), "course", 9_999_999)
		response, err = get(clinicB, tokenB)
		other := read(t, response, err, http.StatusOK)
		if other.TenantID != clinicB || other.Financial.NetRevenueRials != 9_999_999 {
			t.Errorf("clinic B metrics: %+v", other)
		}
		response, err = get(clinicA, tokenA)
		result := read(t, response, err, http.StatusOK)
		if result.TenantID != clinicA || result.Financial != before {
			t.Errorf("clinic A metrics: %+v, want financial %+v", result, before)
		}
	})

	t.Run("refund committed mid-report is visible only on next request", func(t *testing.T) {
		writeCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		tx, err := admin.Begin(writeCtx)
		if err != nil {
			t.Fatal(err)
		}
		defer func() {
			if err := tx.Rollback(ctx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
				t.Error(err)
			}
		}()
		// Gate the refund read until the earlier purchase aggregate has run.
		if _, err := tx.Exec(writeCtx, "LOCK TABLE refunds IN ACCESS EXCLUSIVE MODE"); err != nil {
			t.Fatal(err)
		}
		type requestResult struct {
			response *http.Response
			err      error
		}
		results := make(chan requestResult, 1)
		go func() {
			response, err := get(clinicA, tokenA)
			results <- requestResult{response, err}
		}()
		ticker := time.NewTicker(10 * time.Millisecond)
		defer ticker.Stop()
		for {
			var waiting bool
			if err := tx.QueryRow(writeCtx, `SELECT EXISTS (
				SELECT FROM pg_locks l JOIN pg_stat_activity a ON a.pid = l.pid
				WHERE l.relation = 'refunds'::regclass AND NOT l.granted
				  AND l.mode = 'AccessShareLock' AND a.usename = 'app_user'
				  AND pg_backend_pid() = ANY(pg_blocking_pids(l.pid))
			)`).Scan(&waiting); err != nil {
				t.Fatalf("wait for report at refund read: %v", err)
			}
			if waiting {
				break
			}
			select {
			case <-writeCtx.Done():
				t.Fatal("report did not reach the refund read")
			case <-ticker.C:
			}
		}
		if _, err := tx.Exec(writeCtx, "UPDATE purchases SET status='refunded' WHERE tenant_id=$1 AND id=$2", clinicA, shopPurchase); err != nil {
			t.Fatal(err)
		}
		if _, err := tx.Exec(writeCtx, `INSERT INTO refunds
			(tenant_id, purchase_id, amount_rials, reason, reference_number, registered_by)
			VALUES ($1, $2, 2000001, 'Fixture refund', $3, $4)`, clinicA, shopPurchase, uuid.NewString(), ownerA); err != nil {
			t.Fatal(err)
		}
		if err := tx.Commit(writeCtx); err != nil {
			t.Fatal(err)
		}
		first := <-results
		if report := read(t, first.response, first.err, http.StatusOK); report.Financial != before {
			t.Errorf("in-flight financial snapshot: %+v, want %+v", report.Financial, before)
		}
		response, err := get(clinicA, tokenA)
		after := reports.FinancialMetrics{
			TotalPurchases: 2, CompletedPurchases: 1, RefundedPurchases: 1, GrossRevenueRials: 3_500_003,
			TotalRefundedRials: 2_000_001, NetRevenueRials: 1_500_002, CourseRevenueRials: 1_500_002,
		}
		if report := read(t, response, err, http.StatusOK); report.Financial != after {
			t.Errorf("next report: %+v, want %+v", report.Financial, after)
		}
	})
}
