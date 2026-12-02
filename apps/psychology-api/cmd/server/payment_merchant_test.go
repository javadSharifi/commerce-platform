package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"psychology/api/internal/courses/coursesdb"
	"psychology/api/internal/domain"
	"psychology/api/internal/domain/domaindb"
	"psychology/api/internal/payments"
	"psychology/api/internal/payments/paymentsdb"
	"psychology/api/internal/platform/db"
	"psychology/api/internal/platform/tenantctx"
	"psychology/api/internal/testsupport/dbfixture"
	"psychology/api/internal/workshops"
	"psychology/api/internal/workshops/workshopsdb"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func checkTenantMerchantBinding(t *testing.T, store *db.Store) {
	t.Helper()
	t.Run("payment attempts bind to tenant merchant across live PostgreSQL and callbacks", func(t *testing.T) {
		ctx := context.Background()
		admin := dbfixture.Connect(t, dbfixture.AdminDSN, "phase1_admin")
		clinicA := uuid.New()
		clinicB := uuid.New()
		clinicC := uuid.New()
		hostA := "pay-a-" + clinicA.String()[:8] + ".test"
		hostB := "pay-b-" + clinicB.String()[:8] + ".test"
		hostC := "pay-c-" + clinicC.String()[:8] + ".test"

		t.Cleanup(func() {
			_, _ = admin.Exec(context.Background(), "DELETE FROM tenants WHERE id IN ($1, $2, $3)", clinicA, clinicB, clinicC)
		})

		for _, c := range []struct {
			id   uuid.UUID
			host string
		}{
			{clinicA, hostA},
			{clinicB, hostB},
			{clinicC, hostC},
		} {
			if _, err := admin.Exec(ctx, "INSERT INTO tenants (id, name, slug) VALUES ($1, $2, $2)", c.id, c.id.String()); err != nil {
				t.Fatal(err)
			}
			if _, err := admin.Exec(ctx, "INSERT INTO domains (tenant_id, host, is_verified, verified_at) VALUES ($1, $2, true, now())", c.id, c.host); err != nil {
				t.Fatal(err)
			}
		}

		merchantA1 := "aaaaaaaa-0000-0000-0000-000000000001"
		merchantA2 := "aaaaaaaa-0000-0000-0000-000000000002"
		merchantB1 := "bbbbbbbb-0000-0000-0000-000000000001"

		var mu sync.Mutex
		var gatewayLog []struct{ path, merchant, authority string }
		seq := 0
		zp := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			m, _ := body["merchant_id"].(string)
			auth, _ := body["authority"].(string)
			mu.Lock()
			defer mu.Unlock()
			gatewayLog = append(gatewayLog, struct{ path, merchant, authority string }{r.URL.Path, m, auth})
			w.Header().Set("Content-Type", "application/json")
			if strings.HasSuffix(r.URL.Path, "/request.json") {
				seq++
				_ = json.NewEncoder(w).Encode(map[string]any{
					"data": map[string]any{"code": 100, "authority": "ZPLIVE_" + uuid.NewString()[:8], "fee": 0},
				})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{"code": 100, "ref_id": 555000 + seq},
			})
		}))
		defer zp.Close()

		rawCfg := `{"` + clinicA.String() + `":"` + merchantA1 + `","` + clinicB.String() + `":"` + merchantB1 + `"}`
		registry, err := payments.NewTenantMerchantRegistryFromJSON(rawCfg, true, zp.Client(), payments.WithBaseURL(zp.URL))
		if err != nil {
			t.Fatal(err)
		}

		// Use the real app_user pool + TenantTransactor with the registry.
		appPool := dbfixture.Connect(t, dbfixture.AppDSN, "app_user")
		wsSvc := workshops.NewService(workshopsdb.New(appPool)).WithCatalogStore(store)
		paySvc := payments.NewService(paymentsdb.New(appPool), nil, workshopsdb.New(appPool), coursesdb.New(appPool)).
			WithCheckoutStore(store).
			WithMerchantResolver(registry)
		wsSvc.SetPaidTenantCheck(paySvc.HasMerchant)

		domainResolver := domain.NewResolver(domaindb.New(appPool))
		wsHandler := workshops.NewHandler(wsSvc, domainResolver, nil)
		wsHandler.SetPaymentService(paySvc)
		payHandler := payments.NewHandler(paySvc, domainResolver, nil)

		mux := setupRouter(nil, nil, nil, nil, nil, wsHandler, payHandler, nil, nil)

		// Seed paid workshop on A & B, and both paid + free workshop on C (unenrolled).
		wsA, wsB, wsCPaid, wsCFree := uuid.New(), uuid.New(), uuid.New(), uuid.New()
		for _, item := range []struct {
			tid, wid uuid.UUID
			price    int64
		}{
			{clinicA, wsA, 150000},
			{clinicB, wsB, 150000},
			{clinicC, wsCPaid, 150000},
			{clinicC, wsCFree, 0},
		} {
			if err := store.WithTenantTx(tenantctx.With(ctx, item.tid), func(tx pgx.Tx, tid uuid.UUID) error {
				_, err := tx.Exec(ctx, `INSERT INTO workshops
					(id,tenant_id,title,slug,instructor_name,location,starts_at,ends_at,registration_deadline,capacity,price_rials,status)
					VALUES ($1,$2,'Pay workshop',$3,'Instructor','Tehran',now()+interval '2 days',now()+interval '3 days',now()+interval '1 day',4,$4,'published')`,
					item.wid, tid, item.wid.String(), item.price)
				return err
			}); err != nil {
				t.Fatal(err)
			}
		}

		postReg := func(host string, wid uuid.UUID, phone string) *httptest.ResponseRecorder {
			req := httptest.NewRequest(http.MethodPost, "/v1/public/workshops/"+wid.String()+"/register",
				strings.NewReader(`{"guest_name":"مراجع پرداخت","guest_phone":"`+phone+`"}`))
			req.Host = host
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			return rec
		}

		// 1. Clinic C without merchant: free confirms 201, paid returns 503 without creating a hold.
		if rec := postReg(hostC, wsCFree, "09120001001"); rec.Code != http.StatusCreated {
			t.Fatalf("free workshop on unenrolled clinic C: %d %s", rec.Code, rec.Body.String())
		}
		if rec := postReg(hostC, wsCPaid, "09120001002"); rec.Code != http.StatusServiceUnavailable {
			t.Fatalf("paid workshop on unenrolled clinic C must return 503, got %d %s", rec.Code, rec.Body.String())
		}
		var holdsOnC int
		if err := store.WithTenantTx(tenantctx.With(ctx, clinicC), func(tx pgx.Tx, tid uuid.UUID) error {
			return tx.QueryRow(ctx, "SELECT count(*) FROM workshop_registrations WHERE tenant_id=$1 AND workshop_id=$2", tid, wsCPaid).Scan(&holdsOnC)
		}); err != nil || holdsOnC != 0 {
			t.Fatalf("unenrolled paid attempt created %d registration holds (err=%v)", holdsOnC, err)
		}

		// 2. Clinic A initiates with merchantA1; check DB merchant_binding has no raw secret.
		recA := postReg(hostA, wsA, "09120001003")
		if recA.Code != http.StatusCreated {
			t.Fatalf("clinic A register: %d %s", recA.Code, recA.Body.String())
		}
		var respA struct {
			PaymentURL string `json:"payment_url"`
		}
		_ = json.Unmarshal(recA.Body.Bytes(), &respA)
		authA := strings.Split(respA.PaymentURL, "/StartPay/")[1]

		var storedBinding string
		if err := store.WithTenantTx(tenantctx.With(ctx, clinicA), func(tx pgx.Tx, tid uuid.UUID) error {
			return tx.QueryRow(ctx, "SELECT merchant_binding FROM payment_attempts WHERE tenant_id=$1 AND authority=$2", tid, authA).Scan(&storedBinding)
		}); err != nil || storedBinding == "" || strings.Contains(storedBinding, merchantA1) {
			t.Fatalf("invalid live merchant_binding %q (err=%v)", storedBinding, err)
		}

		// 3. Cross-tenant callback (hostB for authA) fails cleanly without verifying with gateway.
		cbWrong := httptest.NewRequest(http.MethodGet, "/callbacks/payments/zarinpal?Authority="+authA+"&Status=OK", nil)
		cbWrong.Host = hostB
		recWrong := httptest.NewRecorder()
		mux.ServeHTTP(recWrong, cbWrong)
		if recWrong.Code != http.StatusNotFound {
			t.Fatalf("wrong host callback returned %d: %s", recWrong.Code, recWrong.Body.String())
		}

		// 4. Rotate Clinic A active merchant A1 -> A2 mid-attempt; existing authA still verifies via A1.
		registry.EnrollTenant(clinicA, payments.NewZarinPalProvider(merchantA2, true, zp.Client(), payments.WithBaseURL(zp.URL)), merchantA2)
		cbA := httptest.NewRequest(http.MethodGet, "/callbacks/payments/zarinpal?Authority="+authA+"&Status=OK", nil)
		cbA.Host = hostA
		recCbA := httptest.NewRecorder()
		mux.ServeHTTP(recCbA, cbA)
		if recCbA.Code != http.StatusFound || !strings.Contains(recCbA.Header().Get("Location"), "payment_status=confirmed") {
			t.Fatalf("rotated in-flight callback failed: %d loc=%q body=%s", recCbA.Code, recCbA.Header().Get("Location"), recCbA.Body.String())
		}
		if gatewayLog[0].merchant != merchantA1 || gatewayLog[len(gatewayLog)-1].merchant != merchantA1 {
			t.Fatalf("unexpected merchants across initiate/verify: %+v", gatewayLog)
		}

		// 5. Legacy unbound row (merchant_binding IS NULL) rejects Verify 422 without hitting gateway.
		legacyPur, legacyAtt := uuid.New(), uuid.New()
		if err := store.WithTenantTx(tenantctx.With(ctx, clinicB), func(tx pgx.Tx, tid uuid.UUID) error {
			if _, err := tx.Exec(ctx, "INSERT INTO purchases (id,tenant_id,item_type,item_id,amount_rials,title_snapshot,status) VALUES ($1,$2,'workshop',$3,150000,'Legacy','pending')",
				legacyPur, tid, wsB); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, "INSERT INTO payment_attempts (id,tenant_id,purchase_id,provider,authority,amount_rials,status,idempotency_key) VALUES ($1,$2,$3,'zarinpal','ZP_LEGACY_NULL',150000,'initiated','legacy-live-key')",
				legacyAtt, tid, legacyPur)
			return err
		}); err != nil {
			t.Fatal(err)
		}
		if err := store.WithTenantTx(tenantctx.With(ctx, clinicB), func(tx pgx.Tx, tid uuid.UUID) error {
			_, err := tx.Exec(ctx, "INSERT INTO workshop_registrations (tenant_id,workshop_id,guest_name,guest_phone,status,expires_at,purchase_id,guest_lookup_hash) VALUES ($1,$2,'Legacy','09120001004','pending_payment',now()+interval '10 minutes',$3,'legacy-hash')",
				tid, wsB, legacyPur)
			return err
		}); err != nil {
			t.Fatal(err)
		}
		logsBeforeLegacy := len(gatewayLog)
		cbLegacy := httptest.NewRequest(http.MethodGet, "/callbacks/payments/zarinpal?Authority=ZP_LEGACY_NULL&Status=OK", nil)
		cbLegacy.Host = hostB
		recLegacy := httptest.NewRecorder()
		mux.ServeHTTP(recLegacy, cbLegacy)
		if recLegacy.Code != http.StatusUnprocessableEntity {
			t.Fatalf("expected 422 for unbound legacy attempt, got %d: %s", recLegacy.Code, recLegacy.Body.String())
		}
		if _, err := paySvc.ReconcileStalePayments(tenantctx.With(ctx, clinicB), payments.ReconcileStalePaymentsParams{TenantID: clinicB, OlderThan: time.Millisecond, Now: time.Now().Add(time.Minute)}); err != nil {
			t.Fatal(err)
		}
		if len(gatewayLog) != logsBeforeLegacy {
			t.Fatal("legacy unbound attempt triggered external gateway call")
		}
	})
}
