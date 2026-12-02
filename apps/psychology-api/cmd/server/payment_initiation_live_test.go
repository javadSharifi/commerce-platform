package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"psychology/api/internal/courses"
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

func checkDurablePaymentInitiation(t *testing.T, store *db.Store) {
	t.Helper()
	t.Run("durable pre-IO payment initiation survives timeouts and blocks duplicates across PostgreSQL", func(t *testing.T) {
		ctx := context.Background()
		admin := dbfixture.Connect(t, dbfixture.AdminDSN, "phase1_admin")
		clinicID := uuid.New()
		buyerID := uuid.New()
		wsID := uuid.New()
		courseID := uuid.New()
		host := "init-" + clinicID.String()[:8] + ".test"
		buyerToken := uuid.NewString()

		t.Cleanup(func() {
			_, _ = admin.Exec(context.Background(), "DELETE FROM tenants WHERE id = $1", clinicID)
		})

		if _, err := admin.Exec(ctx, "INSERT INTO tenants (id, name, slug) VALUES ($1, $2, $2)", clinicID, clinicID.String()); err != nil {
			t.Fatal(err)
		}
		if _, err := admin.Exec(ctx, "INSERT INTO domains (tenant_id, host, is_verified, verified_at) VALUES ($1, $2, true, now())", clinicID, host); err != nil {
			t.Fatal(err)
		}

		if err := store.WithTenantTx(tenantctx.With(ctx, clinicID), func(tx pgx.Tx, tid uuid.UUID) error {
			if _, err := tx.Exec(ctx, `INSERT INTO workshops
				(id,tenant_id,title,slug,instructor_name,location,starts_at,ends_at,registration_deadline,capacity,price_rials,status)
				VALUES ($1,$2,'کارگاه مقاوم در برابر خطا',$3,'Instructor','Tehran',now()+interval '2 days',now()+interval '3 days',now()+interval '1 day',5,250000,'published')`,
				wsID, tid, wsID.String()); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `INSERT INTO courses (id,tenant_id,title,slug,instructor_name,price_rials,status)
				VALUES ($1,$2,'دوره مقاوم در برابر خطا',$3,'Instructor',450000,'published')`,
				courseID, tid, "durable-course-"+courseID.String()[:8]); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `INSERT INTO buyer_accounts (id,tenant_id,phone,full_name,status)
				VALUES ($1,$2,'09120007788','مراجع تست','active')`, buyerID, tid); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, `INSERT INTO buyer_sessions (tenant_id,buyer_id,token_hash,expires_at)
				VALUES ($1,$2,$3,now()+interval '1 hour')`, tid, buyerID, courses.HashToken(buyerToken))
			return err
		}); err != nil {
			t.Fatal(err)
		}

		var requestMode atomic.Int32 // 0 = success, 1 = timeout
		var gatewayCalls atomic.Int32
		zp := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			if strings.HasSuffix(r.URL.Path, "/request.json") {
				n := gatewayCalls.Add(1)
				if requestMode.Load() == 1 {
					time.Sleep(120 * time.Millisecond)
					return
				}
				_ = json.NewEncoder(w).Encode(map[string]any{
					"data": map[string]any{"code": 100, "authority": "ZP_LIVE_DUR_" + uuid.NewString()[:8], "fee": 0},
				})
				_ = n
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{"code": 100, "ref_id": 889900},
			})
		}))
		defer zp.Close()

		zpClient := zp.Client()
		zpClient.Timeout = 40 * time.Millisecond
		merchantID := "cccccccc-0000-0000-0000-000000000001"
		rawCfg := `{"` + clinicID.String() + `":"` + merchantID + `"}`
		registry, err := payments.NewTenantMerchantRegistryFromJSON(rawCfg, true, zpClient, payments.WithBaseURL(zp.URL))
		if err != nil {
			t.Fatal(err)
		}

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
		buyerSvc := courses.NewBuyerServiceWithStore(store, courses.NewMockOTPSender(), nil)
		adminCourseSvc := courses.NewAdminCourseServiceWithStore(store)
		coursesHandler := courses.NewHandler(buyerSvc, adminCourseSvc, domainResolver, nil, paySvc)

		mux := setupRouter(nil, nil, coursesHandler, nil, nil, wsHandler, payHandler, nil, nil)

		// 1. Workshop HTTP timeout leaves visible payment_status="initiation_uncertain" + persisted DB row (authority IS NULL).
		requestMode.Store(1)
		regReq := httptest.NewRequest(http.MethodPost, "/v1/public/workshops/"+wsID.String()+"/register",
			strings.NewReader(`{"guest_name":"آزاده محمدی","guest_phone":"09123334455"}`))
		regReq.Host = host
		regReq.Header.Set("Content-Type", "application/json")
		regRec := httptest.NewRecorder()
		mux.ServeHTTP(regRec, regReq)
		if regRec.Code != http.StatusCreated {
			t.Fatalf("workshop register expected 201, got %d: %s", regRec.Code, regRec.Body.String())
		}
		var regBody struct {
			RegistrationID string  `json:"registration_id"`
			LookupToken    string  `json:"lookup_token"`
			PaymentStatus  string  `json:"payment_status"`
			PaymentURL     *string `json:"payment_url"`
		}
		_ = json.Unmarshal(regRec.Body.Bytes(), &regBody)
		if regBody.PaymentStatus != "initiation_uncertain" || regBody.PaymentURL != nil {
			t.Fatalf("expected payment_status=initiation_uncertain and nil payment_url, got %+v", regBody)
		}

		// Verify DB persisted 'initiation_uncertain' with NULL authority, and DB unique index blocks duplicate active attempts!
		var attID, purID uuid.UUID
		var attStatus string
		var authValid bool
		if err := store.WithTenantTx(tenantctx.With(ctx, clinicID), func(tx pgx.Tx, tid uuid.UUID) error {
			var auth *string
			if err := tx.QueryRow(ctx, "SELECT id, purchase_id, status, authority FROM payment_attempts WHERE tenant_id=$1 AND idempotency_key=$2",
				tid, "reg_"+regBody.RegistrationID).Scan(&attID, &purID, &attStatus, &auth); err != nil {
				return err
			}
			authValid = auth != nil
			return nil
		}); err != nil {
			t.Fatal(err)
		}
		if err := store.WithTenantTx(tenantctx.With(ctx, clinicID), func(tx pgx.Tx, tid uuid.UUID) error {
			_, dupErr := tx.Exec(ctx, "INSERT INTO payment_attempts (tenant_id,purchase_id,provider,amount_rials,status,idempotency_key) VALUES ($1,$2,'zarinpal',250000,'initiating','second-active-raw')", tid, purID)
			return dupErr
		}); err == nil {
			t.Fatal("expected partial unique index payment_attempts_one_active_per_purchase_uq to reject second active attempt")
		}
		if attStatus != "initiation_uncertain" || authValid {
			t.Fatalf("expected initiation_uncertain with NULL authority in DB, got status=%q authValid=%v", attStatus, authValid)
		}

		// Recover gateway; retrying registration with guest token does NOT fire a duplicate RequestPayment (because ZarinPal lacks correlation).
		requestMode.Store(0)
		callsBeforeReplay := gatewayCalls.Load()
		dupRegReq := httptest.NewRequest(http.MethodPost, "/v1/public/workshops/"+wsID.String()+"/register",
			strings.NewReader(`{"guest_name":"آزاده محمدی","guest_phone":"09123334455"}`))
		dupRegReq.Host = host
		dupRegReq.Header.Set("Content-Type", "application/json")
		dupRegReq.Header.Set("X-Guest-Token", regBody.LookupToken)
		dupRegRec := httptest.NewRecorder()
		mux.ServeHTTP(dupRegRec, dupRegReq)
		if dupRegRec.Code != http.StatusCreated {
			t.Fatalf("replay register expected 201, got %d: %s", dupRegRec.Code, dupRegRec.Body.String())
		}
		var dupBody struct {
			PaymentStatus string `json:"payment_status"`
		}
		_ = json.Unmarshal(dupRegRec.Body.Bytes(), &dupBody)
		if dupBody.PaymentStatus != "initiation_uncertain" || gatewayCalls.Load() != callsBeforeReplay {
			t.Fatalf("expected replay to preserve initiation_uncertain with 0 gateway calls, got status=%q calls=%d->%d",
				dupBody.PaymentStatus, callsBeforeReplay, gatewayCalls.Load())
		}

		// Operator resolves uncertain initiation with evidence -> fresh key now succeeds and completes payment!
		if err := paySvc.ResolveUncertainInitiation(tenantctx.With(ctx, clinicID), payments.ResolveUncertainInitiationParams{
			TenantID: clinicID, AttemptID: attID, ResolvedBy: uuid.New(), Evidence: "checked zarinpal merchant log: no authority allocated",
		}); err != nil {
			t.Fatalf("ResolveUncertainInitiation live failed: %v", err)
		}
		regUUID := uuid.MustParse(regBody.RegistrationID)
		freshRes, err := paySvc.InitiateWorkshopPayment(tenantctx.With(ctx, clinicID), payments.InitiateWorkshopPaymentParams{
			TenantID: clinicID, RegistrationID: regUUID, IdempotencyKey: "reg_resolved_" + uuid.NewString()[:8],
			CallbackURL: "https://" + host + "/callbacks/payments/zarinpal",
		})
		if err != nil || freshRes.Authority == "" {
			t.Fatalf("expected clean initiation after evidence resolution, got res=%+v err=%v", freshRes, err)
		}

		// 2. Course HTTP timeout (504 INITIATION_UNCERTAIN) + replay (409 INITIATION_UNCERTAIN) + concurrent duplicate starts (only 1 gateway call).
		requestMode.Store(1)
		courseSlug := "durable-course-" + courseID.String()[:8]
		cTimeoutReq := httptest.NewRequest(http.MethodPost, "/v1/public/courses/"+courseSlug+"/checkout",
			strings.NewReader(`{"idempotency_key":"live-course-timeout-1"}`))
		cTimeoutReq.Host = host
		cTimeoutReq.Header.Set("Content-Type", "application/json")
		cTimeoutReq.AddCookie(&http.Cookie{Name: "buyer_session_token", Value: buyerToken})
		cTimeoutRec := httptest.NewRecorder()
		mux.ServeHTTP(cTimeoutRec, cTimeoutReq)
		if cTimeoutRec.Code != http.StatusGatewayTimeout || !strings.Contains(cTimeoutRec.Body.String(), "INITIATION_UNCERTAIN") {
			t.Fatalf("expected 504 INITIATION_UNCERTAIN on course checkout timeout, got %d: %s", cTimeoutRec.Code, cTimeoutRec.Body.String())
		}

		requestMode.Store(0)
		callsBeforeCourseReplay := gatewayCalls.Load()
		cReplayReq := httptest.NewRequest(http.MethodPost, "/v1/public/courses/"+courseSlug+"/checkout",
			strings.NewReader(`{"idempotency_key":"live-course-timeout-1"}`))
		cReplayReq.Host = host
		cReplayReq.Header.Set("Content-Type", "application/json")
		cReplayReq.AddCookie(&http.Cookie{Name: "buyer_session_token", Value: buyerToken})
		cReplayRec := httptest.NewRecorder()
		mux.ServeHTTP(cReplayRec, cReplayReq)
		if cReplayRec.Code != http.StatusConflict || !strings.Contains(cReplayRec.Body.String(), "INITIATION_UNCERTAIN") {
			t.Fatalf("expected 409 INITIATION_UNCERTAIN on course replay, got %d: %s", cReplayRec.Code, cReplayRec.Body.String())
		}
		if gatewayCalls.Load() != callsBeforeCourseReplay {
			t.Fatal("course checkout replay fired duplicate RequestPayment despite initiation_uncertain")
		}

		// Concurrent course checkout with same new key fires at most 1 outbound gateway request.
		callsBeforeConc := gatewayCalls.Load()
		var wg sync.WaitGroup
		concKey := "live-course-conc-" + uuid.NewString()[:8]
		codes := make([]int, 2)
		for i := 0; i < 2; i++ {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				req := httptest.NewRequest(http.MethodPost, "/v1/public/courses/"+courseSlug+"/checkout",
					strings.NewReader(`{"idempotency_key":"`+concKey+`"}`))
				req.Host = host
				req.Header.Set("Content-Type", "application/json")
				req.AddCookie(&http.Cookie{Name: "buyer_session_token", Value: buyerToken})
				rec := httptest.NewRecorder()
				mux.ServeHTTP(rec, req)
				codes[idx] = rec.Code
			}(i)
		}
		wg.Wait()
		if gatewayCalls.Load()-callsBeforeConc != 1 {
			t.Fatalf("concurrent duplicate course checkout expected 1 gateway call, got %d (statuses=%v)", gatewayCalls.Load()-callsBeforeConc, codes)
		}
	})
}
