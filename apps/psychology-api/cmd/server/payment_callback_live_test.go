package main

import (
	"context"
	"encoding/json"
	"errors"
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

type errPgxRow struct{ err error }

func (r errPgxRow) Scan(...any) error { return r.err }

type faultInjectTx struct {
	pgx.Tx
	failOnSQL string
}

func (tx *faultInjectTx) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	if tx.failOnSQL != "" && strings.Contains(sql, tx.failOnSQL) {
		return errPgxRow{err: errors.New("injected DB failure on " + tx.failOnSQL)}
	}
	return tx.Tx.QueryRow(ctx, sql, args...)
}

type faultInjectStore struct {
	base      db.TenantTransactor
	failOnSQL atomic.Value
}

func (s *faultInjectStore) WithTenantTx(ctx context.Context, fn func(pgx.Tx, uuid.UUID) error) error {
	target, _ := s.failOnSQL.Load().(string)
	return s.base.WithTenantTx(ctx, func(tx pgx.Tx, tid uuid.UUID) error {
		if target == "" {
			return fn(tx, tid)
		}
		return fn(&faultInjectTx{Tx: tx, failOnSQL: target}, tid)
	})
}

func checkWorkshopCallbackConvergence(t *testing.T, store *db.Store) {
	t.Helper()
	t.Run("workshop callback converges atomically across concurrent callbacks, expiry, cancel, refund and write failures", func(t *testing.T) {
		ctx := context.Background()
		admin := dbfixture.Connect(t, dbfixture.AdminDSN, "phase1_admin")
		clinicID := uuid.New()
		ownerID := uuid.New()
		wsActiveID := uuid.New()
		wsCancelledID := uuid.New()
		host := "cb-" + clinicID.String()[:8] + ".test"

		t.Cleanup(func() {
			_, _ = admin.Exec(context.Background(), "DELETE FROM tenants WHERE id = $1", clinicID)
			_, _ = admin.Exec(context.Background(), "DELETE FROM panel_identities WHERE id = $1", ownerID)
		})

		if _, err := admin.Exec(ctx, "INSERT INTO panel_identities (id, email, password_hash, full_name, status) VALUES ($1, $2, 'hash', 'Owner Callback', 'active')",
			ownerID, "owner-cb-"+ownerID.String()[:8]+"@test.local"); err != nil {
			t.Fatal(err)
		}
		if _, err := admin.Exec(ctx, "INSERT INTO tenants (id, name, slug) VALUES ($1, $2, $2)", clinicID, clinicID.String()); err != nil {
			t.Fatal(err)
		}
		if _, err := admin.Exec(ctx, "INSERT INTO domains (tenant_id, host, is_verified, verified_at) VALUES ($1, $2, true, now())", clinicID, host); err != nil {
			t.Fatal(err)
		}

		if err := store.WithTenantTx(tenantctx.With(ctx, clinicID), func(tx pgx.Tx, tid uuid.UUID) error {
			if _, err := tx.Exec(ctx, `INSERT INTO workshops
				(id,tenant_id,title,slug,instructor_name,location,starts_at,ends_at,registration_deadline,capacity,price_rials,status)
				VALUES ($1,$3,'کارگاه همگرایی',$4,'Instructor','Tehran',now()+interval '2 days',now()+interval '3 days',now()+interval '1 day',1,300000,'published'),
				       ($2,$3,'کارگاه لغو شده',$5,'Instructor','Tehran',now()+interval '2 days',now()+interval '3 days',now()+interval '1 day',2,300000,'published')`,
				wsActiveID, wsCancelledID, tid, wsActiveID.String(), wsCancelledID.String()); err != nil {
				return err
			}
			return nil
		}); err != nil {
			t.Fatal(err)
		}

		var verifyDelay atomic.Bool
		var verifyHits atomic.Int32
		zp := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			if strings.HasSuffix(r.URL.Path, "/request.json") {
				_ = json.NewEncoder(w).Encode(map[string]any{
					"data": map[string]any{"code": 100, "authority": "ZPCB_" + uuid.NewString()[:8], "fee": 0},
				})
				return
			}
			if verifyDelay.Load() {
				// Let concurrent callbacks enter VerifyPayment simultaneously before acquiring DB locks.
				time.Sleep(40 * time.Millisecond)
			}
			verifyHits.Add(1)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{"code": 100, "ref_id": 771122},
			})
		}))
		defer zp.Close()

		merchantID := "dddddddd-0000-0000-0000-000000000001"
		registry, err := payments.NewTenantMerchantRegistryFromJSON(`{"`+clinicID.String()+`":"`+merchantID+`"}`, true, zp.Client(), payments.WithBaseURL(zp.URL))
		if err != nil {
			t.Fatal(err)
		}

		faultStore := &faultInjectStore{base: store}
		faultStore.failOnSQL.Store("")
		appPool := dbfixture.Connect(t, dbfixture.AppDSN, "app_user")
		wsSvc := workshops.NewService(workshopsdb.New(appPool)).WithCatalogStore(store)
		paySvc := payments.NewService(paymentsdb.New(appPool), nil, workshopsdb.New(appPool), coursesdb.New(appPool)).
			WithCheckoutStore(faultStore).
			WithMerchantResolver(registry)
		wsSvc.SetPaidTenantCheck(paySvc.HasMerchant)

		domainResolver := domain.NewResolver(domaindb.New(appPool))
		wsHandler := workshops.NewHandler(wsSvc, domainResolver, nil)
		wsHandler.SetPaymentService(paySvc)
		payHandler := payments.NewHandler(paySvc, domainResolver, nil)
		mux := setupRouter(nil, nil, nil, nil, nil, wsHandler, payHandler, nil, nil)

		registerPaid := func(wid uuid.UUID, phone string) (uuid.UUID, uuid.UUID, string) {
			req := httptest.NewRequest(http.MethodPost, "/v1/public/workshops/"+wid.String()+"/register",
				strings.NewReader(`{"guest_name":"مراجع همگرایی","guest_phone":"`+phone+`"}`))
			req.Host = host
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			if rec.Code != http.StatusCreated {
				t.Fatalf("register %s failed: %d %s", phone, rec.Code, rec.Body.String())
			}
			var body struct {
				RegistrationID string `json:"registration_id"`
				PaymentURL     string `json:"payment_url"`
			}
			_ = json.Unmarshal(rec.Body.Bytes(), &body)
			parts := strings.Split(body.PaymentURL, "/StartPay/")
			if len(parts) != 2 {
				t.Fatalf("missing StartPay authority in %+v", body)
			}
			regUUID := uuid.MustParse(body.RegistrationID)
			var purUUID uuid.UUID
			_ = store.WithTenantTx(tenantctx.With(ctx, clinicID), func(tx pgx.Tx, tid uuid.UUID) error {
				return tx.QueryRow(ctx, "SELECT purchase_id FROM workshop_registrations WHERE tenant_id=$1 AND id=$2", tid, regUUID).Scan(&purUUID)
			})
			return regUUID, purUUID, parts[1]
		}

		// 1. Register guest on capacity-1 workshop, test write-failure rollback at EVERY SQL write, then retry convergence!
		reg1ID, pur1ID, auth1 := registerPaid(wsActiveID, "09121000001")
		for _, sqlNeedle := range []string{"UPDATE workshop_registrations", "UPDATE purchases", "UPDATE payment_attempts"} {
			faultStore.failOnSQL.Store(sqlNeedle)
			cbFail := httptest.NewRequest(http.MethodGet, "/callbacks/payments/zarinpal?Authority="+auth1+"&Status=OK", nil)
			cbFail.Host = host
			recFail := httptest.NewRecorder()
			mux.ServeHTTP(recFail, cbFail)
			if recFail.Code != http.StatusInternalServerError {
				t.Fatalf("expected 500 on injected write failure %q, got %d: %s", sqlNeedle, recFail.Code, recFail.Body.String())
			}
			// Verify PostgreSQL rolled back ALL 3 rows atomically!
			var regSt, purSt, attSt string
			if err := store.WithTenantTx(tenantctx.With(ctx, clinicID), func(tx pgx.Tx, tid uuid.UUID) error {
				if err := tx.QueryRow(ctx, "SELECT status FROM workshop_registrations WHERE tenant_id=$1 AND id=$2", tid, reg1ID).Scan(&regSt); err != nil {
					return err
				}
				if err := tx.QueryRow(ctx, "SELECT status FROM purchases WHERE tenant_id=$1 AND id=$2", tid, pur1ID).Scan(&purSt); err != nil {
					return err
				}
				return tx.QueryRow(ctx, "SELECT status FROM payment_attempts WHERE tenant_id=$1 AND authority=$2", tid, auth1).Scan(&attSt)
			}); err != nil {
				t.Fatal(err)
			}
			if regSt != "pending_payment" || purSt != "pending" || attSt != "initiated" {
				t.Fatalf("partial commit leaked on %q failure: reg=%q pur=%q att=%q", sqlNeedle, regSt, purSt, attSt)
			}
		}
		faultStore.failOnSQL.Store("")

		// 2. Now launch 2 CONCURRENT callbacks after retry: both must converge on confirmed with NO refund_required overwrite!
		verifyDelay.Store(true)
		var wg sync.WaitGroup
		locs := make([]string, 2)
		codes := make([]int, 2)
		for i := 0; i < 2; i++ {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				req := httptest.NewRequest(http.MethodGet, "/callbacks/payments/zarinpal?Authority="+auth1+"&Status=OK", nil)
				req.Host = host
				rec := httptest.NewRecorder()
				mux.ServeHTTP(rec, req)
				codes[idx] = rec.Code
				locs[idx] = rec.Header().Get("Location")
			}(i)
		}
		wg.Wait()
		verifyDelay.Store(false)
		for i := 0; i < 2; i++ {
			if codes[i] != http.StatusFound || !strings.Contains(locs[i], "payment_status=confirmed") {
				t.Fatalf("concurrent callback %d failed to converge on confirmed: code=%d loc=%q", i, codes[i], locs[i])
			}
		}
		// Check PostgreSQL state: confirmed with NULL expires_at, purchase completed, attempt verified!
		var regSt, purSt, attSt string
		var hasExpiry bool
		if err := store.WithTenantTx(tenantctx.With(ctx, clinicID), func(tx pgx.Tx, tid uuid.UUID) error {
			var exp *time.Time
			if err := tx.QueryRow(ctx, "SELECT status, expires_at FROM workshop_registrations WHERE tenant_id=$1 AND id=$2", tid, reg1ID).Scan(&regSt, &exp); err != nil {
				return err
			}
			hasExpiry = exp != nil
			if err := tx.QueryRow(ctx, "SELECT status FROM purchases WHERE tenant_id=$1 AND id=$2", tid, pur1ID).Scan(&purSt); err != nil {
				return err
			}
			return tx.QueryRow(ctx, "SELECT status FROM payment_attempts WHERE tenant_id=$1 AND authority=$2", tid, auth1).Scan(&attSt)
		}); err != nil {
			t.Fatal(err)
		}
		if regSt != "confirmed" || hasExpiry || purSt != "completed" || attSt != "verified" {
			t.Fatalf("unexpected converged state: reg=%q hasExpiry=%v pur=%q att=%q", regSt, hasExpiry, purSt, attSt)
		}

		// 3. Genuine late payment after hold expiry routes to refund_required without taking a seat; post-refund replay returns refunded.
		reg2ID, pur2ID, auth2 := registerPaid(wsCancelledID, "09121000002")
		if err := store.WithTenantTx(tenantctx.With(ctx, clinicID), func(tx pgx.Tx, tid uuid.UUID) error {
			_, err := tx.Exec(ctx, "UPDATE workshop_registrations SET expires_at = now() - interval '5 minutes' WHERE tenant_id=$1 AND id=$2", tid, reg2ID)
			return err
		}); err != nil {
			t.Fatal(err)
		}
		lateReq := httptest.NewRequest(http.MethodGet, "/callbacks/payments/zarinpal?Authority="+auth2+"&Status=OK", nil)
		lateReq.Host = host
		lateRec := httptest.NewRecorder()
		mux.ServeHTTP(lateRec, lateReq)
		if lateRec.Code != http.StatusFound || !strings.Contains(lateRec.Header().Get("Location"), "payment_status=refund_required") {
			t.Fatalf("late callback expected refund_required, got %d loc=%q body=%s", lateRec.Code, lateRec.Header().Get("Location"), lateRec.Body.String())
		}
		// Ensure expired registration did not take a confirmed seat.
		var reg2St string
		_ = store.WithTenantTx(tenantctx.With(ctx, clinicID), func(tx pgx.Tx, tid uuid.UUID) error {
			return tx.QueryRow(ctx, "SELECT status FROM workshop_registrations WHERE tenant_id=$1 AND id=$2", tid, reg2ID).Scan(&reg2St)
		})
		if reg2St != "expired" {
			t.Fatalf("expected expired status on late paid reg, got %q", reg2St)
		}

		// Record refund and verify repeated callback returns 'refunded'.
		if _, err := paySvc.RecordRefund(tenantctx.With(ctx, clinicID), payments.RecordRefundParams{
			TenantID: clinicID, PurchaseID: pur2ID, ReferenceNumber: "LIVE-REF-1",
			Reason: "expired hold refund", AmountRials: 300000, RegisteredBy: ownerID,
		}); err != nil {
			t.Fatal(err)
		}
		hitsBefore := verifyHits.Load()
		refundReplay := httptest.NewRequest(http.MethodGet, "/callbacks/payments/zarinpal?Authority="+auth2+"&Status=OK", nil)
		refundReplay.Host = host
		refundRec := httptest.NewRecorder()
		mux.ServeHTTP(refundRec, refundReplay)
		if refundRec.Code != http.StatusFound || !strings.Contains(refundRec.Header().Get("Location"), "payment_status=refunded") {
			t.Fatalf("post-refund callback expected payment_status=refunded, got %d loc=%q", refundRec.Code, refundRec.Header().Get("Location"))
		}
		if verifyHits.Load() != hitsBefore {
			t.Fatal("post-refund replay must not invoke external gateway Verify")
		}

		// 4. Cancelled workshop routes verified payment to refund_required without taking a seat.
		reg3ID, _, auth3 := registerPaid(wsCancelledID, "09121000003")
		if err := store.WithTenantTx(tenantctx.With(ctx, clinicID), func(tx pgx.Tx, tid uuid.UUID) error {
			if _, err := tx.Exec(ctx, "UPDATE workshops SET status='cancelled' WHERE tenant_id=$1 AND id=$2", tid, wsCancelledID); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, "UPDATE workshop_registrations SET status='cancelled' WHERE tenant_id=$1 AND id=$2", tid, reg3ID)
			return err
		}); err != nil {
			t.Fatal(err)
		}
		cancelCb := httptest.NewRequest(http.MethodGet, "/callbacks/payments/zarinpal?Authority="+auth3+"&Status=OK", nil)
		cancelCb.Host = host
		cancelRec := httptest.NewRecorder()
		mux.ServeHTTP(cancelRec, cancelCb)
		if cancelRec.Code != http.StatusFound || !strings.Contains(cancelRec.Header().Get("Location"), "payment_status=refund_required") {
			t.Fatalf("cancelled workshop callback expected refund_required, got %d loc=%q", cancelRec.Code, cancelRec.Header().Get("Location"))
		}
		var confirmedOnCancelled int
		_ = store.WithTenantTx(tenantctx.With(ctx, clinicID), func(tx pgx.Tx, tid uuid.UUID) error {
			return tx.QueryRow(ctx, "SELECT count(*) FROM workshop_registrations WHERE tenant_id=$1 AND workshop_id=$2 AND status='confirmed'", tid, wsCancelledID).Scan(&confirmedOnCancelled)
		})
		if confirmedOnCancelled != 0 {
			t.Fatalf("cancelled workshop must have 0 confirmed seats, got %d", confirmedOnCancelled)
		}
	})
}

func checkCourseCallbackConvergence(t *testing.T, store *db.Store) {
	t.Helper()
	t.Run("course callback and entitlement activation converge atomically across PostgreSQL races, archiving and write faults", func(t *testing.T) {
		ctx := context.Background()
		admin := dbfixture.Connect(t, dbfixture.AdminDSN, "phase1_admin")
		clinicID := uuid.New()
		ownerID := uuid.New()
		buyerID := uuid.New()
		courseLiveID := uuid.New()
		courseArchID := uuid.New()
		host := "ccb-" + clinicID.String()[:8] + ".test"
		buyerToken := uuid.NewString()

		t.Cleanup(func() {
			_, _ = admin.Exec(context.Background(), "DELETE FROM tenants WHERE id = $1", clinicID)
			_, _ = admin.Exec(context.Background(), "DELETE FROM panel_identities WHERE id = $1", ownerID)
		})

		if _, err := admin.Exec(ctx, "INSERT INTO panel_identities (id, email, password_hash, full_name, status) VALUES ($1, $2, 'hash', 'Owner Course CB', 'active')",
			ownerID, "owner-ccb-"+ownerID.String()[:8]+"@test.local"); err != nil {
			t.Fatal(err)
		}
		if _, err := admin.Exec(ctx, "INSERT INTO tenants (id, name, slug) VALUES ($1, $2, $2)", clinicID, clinicID.String()); err != nil {
			t.Fatal(err)
		}
		if _, err := admin.Exec(ctx, "INSERT INTO domains (tenant_id, host, is_verified, verified_at) VALUES ($1, $2, true, now())", clinicID, host); err != nil {
			t.Fatal(err)
		}

		slugLive := "live-c-" + courseLiveID.String()[:8]
		slugArch := "arch-c-" + courseArchID.String()[:8]
		if err := store.WithTenantTx(tenantctx.With(ctx, clinicID), func(tx pgx.Tx, tid uuid.UUID) error {
			if _, err := tx.Exec(ctx, `INSERT INTO courses (id,tenant_id,title,slug,instructor_name,price_rials,status)
				VALUES ($1,$3,'دوره اصلی همگرایی',$4,'Instructor',500000,'published'),
				       ($2,$3,'دوره آرشیوی حین تسویه',$5,'Instructor',600000,'published')`,
				courseLiveID, courseArchID, tid, slugLive, slugArch); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `INSERT INTO buyer_accounts (id,tenant_id,phone,full_name,status)
				VALUES ($1,$2,'09120008899','خریدار همگرایی','active')`, buyerID, tid); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, `INSERT INTO buyer_sessions (tenant_id,buyer_id,token_hash,expires_at)
				VALUES ($1,$2,$3,now()+interval '1 hour')`, tid, buyerID, courses.HashToken(buyerToken))
			return err
		}); err != nil {
			t.Fatal(err)
		}

		var verifyDelay atomic.Bool
		zp := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			if strings.HasSuffix(r.URL.Path, "/request.json") {
				_ = json.NewEncoder(w).Encode(map[string]any{
					"data": map[string]any{"code": 100, "authority": "ZPCCB_" + uuid.NewString()[:8], "fee": 0},
				})
				return
			}
			if verifyDelay.Load() {
				time.Sleep(40 * time.Millisecond)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{"code": 100, "ref_id": 994411},
			})
		}))
		defer zp.Close()

		merchantID := "eeeeeeee-0000-0000-0000-000000000001"
		registry, err := payments.NewTenantMerchantRegistryFromJSON(`{"`+clinicID.String()+`":"`+merchantID+`"}`, true, zp.Client(), payments.WithBaseURL(zp.URL))
		if err != nil {
			t.Fatal(err)
		}

		faultStore := &faultInjectStore{base: store}
		faultStore.failOnSQL.Store("")
		appPool := dbfixture.Connect(t, dbfixture.AppDSN, "app_user")
		paySvc := payments.NewService(paymentsdb.New(appPool), nil, workshopsdb.New(appPool), coursesdb.New(appPool)).
			WithCheckoutStore(faultStore).
			WithMerchantResolver(registry)
		domainResolver := domain.NewResolver(domaindb.New(appPool))
		payHandler := payments.NewHandler(paySvc, domainResolver, nil)
		buyerSvc := courses.NewBuyerServiceWithStore(store, courses.NewMockOTPSender(), nil)
		adminCourseSvc := courses.NewAdminCourseServiceWithStore(store)
		coursesHandler := courses.NewHandler(buyerSvc, adminCourseSvc, domainResolver, nil, paySvc)
		mux := setupRouter(nil, nil, coursesHandler, nil, nil, nil, payHandler, nil, nil)

		startCourseCheckout := func(slug, key string) (uuid.UUID, string) {
			req := httptest.NewRequest(http.MethodPost, "/v1/public/courses/"+slug+"/checkout",
				strings.NewReader(`{"idempotency_key":"`+key+`"}`))
			req.Host = host
			req.Header.Set("Content-Type", "application/json")
			req.AddCookie(&http.Cookie{Name: "buyer_session_token", Value: buyerToken})
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				t.Fatalf("course checkout %s (%s) failed: %d %s", slug, key, rec.Code, rec.Body.String())
			}
			var res payments.InitiatePaymentResult
			_ = json.Unmarshal(rec.Body.Bytes(), &res)
			return res.PurchaseID, res.Authority
		}

		// Initiate TWO distinct simultaneous purchases before either settles, PLUS one for soon-archived course.
		pur1ID, auth1 := startCourseCheckout(slugLive, "k-ccb-sim-1")
		pur2ID, auth2 := startCourseCheckout(slugLive, "k-ccb-sim-2")
		purArchID, authArch := startCourseCheckout(slugArch, "k-ccb-arch-1")

		// 1. SQL fault at EVERY write during course settlement rolls back all 3 tables cleanly (zero orphan active entitlement!).
		for _, sqlNeedle := range []string{"UPDATE course_entitlements", "UPDATE purchases", "UPDATE payment_attempts"} {
			faultStore.failOnSQL.Store(sqlNeedle)
			cbFail := httptest.NewRequest(http.MethodGet, "/callbacks/payments/zarinpal?Authority="+auth1+"&Status=OK", nil)
			cbFail.Host = host
			recFail := httptest.NewRecorder()
			mux.ServeHTTP(recFail, cbFail)
			if recFail.Code != http.StatusInternalServerError {
				t.Fatalf("expected 500 on fault %q, got %d: %s", sqlNeedle, recFail.Code, recFail.Body.String())
			}
			var entSt, purSt, attSt string
			if err := store.WithTenantTx(tenantctx.With(ctx, clinicID), func(tx pgx.Tx, tid uuid.UUID) error {
				if err := tx.QueryRow(ctx, "SELECT status FROM course_entitlements WHERE tenant_id=$1 AND purchase_id=$2", tid, pur1ID).Scan(&entSt); err != nil {
					return err
				}
				if err := tx.QueryRow(ctx, "SELECT status FROM purchases WHERE tenant_id=$1 AND id=$2", tid, pur1ID).Scan(&purSt); err != nil {
					return err
				}
				return tx.QueryRow(ctx, "SELECT status FROM payment_attempts WHERE tenant_id=$1 AND authority=$2", tid, auth1).Scan(&attSt)
			}); err != nil {
				t.Fatal(err)
			}
			if entSt != "pending" || purSt != "pending" || attSt != "initiated" {
				t.Fatalf("partial course settlement commit leaked on %q: ent=%q pur=%q att=%q", sqlNeedle, entSt, purSt, attSt)
			}
		}
		faultStore.failOnSQL.Store("")

		// 2. Race TWO duplicate callbacks for pur1 concurrently AND settle pur2 simultaneously!
		verifyDelay.Store(true)
		var wg sync.WaitGroup
		dup1Locs := make([]string, 2)
		dup1Codes := make([]int, 2)
		var sim2Loc string
		var sim2Code int
		for i := 0; i < 2; i++ {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				req := httptest.NewRequest(http.MethodGet, "/callbacks/payments/zarinpal?Authority="+auth1+"&Status=OK", nil)
				req.Host = host
				rec := httptest.NewRecorder()
				mux.ServeHTTP(rec, req)
				dup1Codes[idx] = rec.Code
				dup1Locs[idx] = rec.Header().Get("Location")
			}(i)
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			time.Sleep(15 * time.Millisecond)
			req := httptest.NewRequest(http.MethodGet, "/callbacks/payments/zarinpal?Authority="+auth2+"&Status=OK", nil)
			req.Host = host
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			sim2Code = rec.Code
			sim2Loc = rec.Header().Get("Location")
		}()
		wg.Wait()
		verifyDelay.Store(false)

		for i := 0; i < 2; i++ {
			if dup1Codes[i] != http.StatusFound || !strings.Contains(dup1Locs[i], "payment_status=confirmed") {
				t.Fatalf("duplicate callback %d for pur1 must converge on confirmed, got code=%d loc=%q", i, dup1Codes[i], dup1Locs[i])
			}
		}
		if sim2Code != http.StatusFound || !strings.Contains(sim2Loc, "payment_status=refund_required") {
			t.Fatalf("simultaneous duplicate purchase pur2 must route to refund_required, got code=%d loc=%q", sim2Code, sim2Loc)
		}

		// Verify Postgres: exactly 1 active entitlement on (clinicID, buyerID, courseLiveID); pur1 completed, pur2 refund_required.
		var activeCount int
		var pur1St, pur2St, ent2St string
		_ = store.WithTenantTx(tenantctx.With(ctx, clinicID), func(tx pgx.Tx, tid uuid.UUID) error {
			if err := tx.QueryRow(ctx, "SELECT count(*) FROM course_entitlements WHERE tenant_id=$1 AND buyer_id=$2 AND course_id=$3 AND status='active'", tid, buyerID, courseLiveID).Scan(&activeCount); err != nil {
				return err
			}
			if err := tx.QueryRow(ctx, "SELECT status FROM purchases WHERE tenant_id=$1 AND id=$2", tid, pur1ID).Scan(&pur1St); err != nil {
				return err
			}
			if err := tx.QueryRow(ctx, "SELECT status FROM purchases WHERE tenant_id=$1 AND id=$2", tid, pur2ID).Scan(&pur2St); err != nil {
				return err
			}
			return tx.QueryRow(ctx, "SELECT status FROM course_entitlements WHERE tenant_id=$1 AND purchase_id=$2", tid, pur2ID).Scan(&ent2St)
		})
		if activeCount != 1 || pur1St != "completed" || pur2St != "refund_required" || ent2St != "pending" {
			t.Fatalf("unexpected course simultaneous outcome: active=%d pur1=%q pur2=%q ent2=%q", activeCount, pur1St, pur2St, ent2St)
		}

		// 3. Archive courseArchID DURING settlement -> callback routes purArchID to refund_required with pending entitlement.
		if err := store.WithTenantTx(tenantctx.With(ctx, clinicID), func(tx pgx.Tx, tid uuid.UUID) error {
			_, err := tx.Exec(ctx, "UPDATE courses SET status='archived' WHERE tenant_id=$1 AND id=$2", tid, courseArchID)
			return err
		}); err != nil {
			t.Fatal(err)
		}
		archReq := httptest.NewRequest(http.MethodGet, "/callbacks/payments/zarinpal?Authority="+authArch+"&Status=OK", nil)
		archReq.Host = host
		archRec := httptest.NewRecorder()
		mux.ServeHTTP(archRec, archReq)
		if archRec.Code != http.StatusFound || !strings.Contains(archRec.Header().Get("Location"), "payment_status=refund_required") {
			t.Fatalf("archived settlement expected refund_required, got code=%d loc=%q", archRec.Code, archRec.Header().Get("Location"))
		}
		var archEntSt, archPurSt string
		_ = store.WithTenantTx(tenantctx.With(ctx, clinicID), func(tx pgx.Tx, tid uuid.UUID) error {
			if err := tx.QueryRow(ctx, "SELECT status FROM course_entitlements WHERE tenant_id=$1 AND purchase_id=$2", tid, purArchID).Scan(&archEntSt); err != nil {
				return err
			}
			return tx.QueryRow(ctx, "SELECT status FROM purchases WHERE tenant_id=$1 AND id=$2", tid, purArchID).Scan(&archPurSt)
		})
		if archPurSt != "refund_required" || archEntSt != "pending" {
			t.Fatalf("archived course settlement leaked entitlement or status: pur=%q ent=%q", archPurSt, archEntSt)
		}
	})
}

func checkRefundAndRevokeAtomicity(t *testing.T, store *db.Store) {
	t.Helper()
	t.Run("RecordRefund commits refund, purchase status, and linked revocation atomically across concurrent refs and failures", func(t *testing.T) {
		ctx := context.Background()
		admin := dbfixture.Connect(t, dbfixture.AdminDSN, "phase1_admin")
		clinicA := uuid.New()
		clinicB := uuid.New()
		ownerID := uuid.New()
		buyer1 := uuid.New()
		buyer2 := uuid.New()
		courseID := uuid.New()

		t.Cleanup(func() {
			_, _ = admin.Exec(context.Background(), "DELETE FROM tenants WHERE id IN ($1, $2)", clinicA, clinicB)
			_, _ = admin.Exec(context.Background(), "DELETE FROM panel_identities WHERE id = $1", ownerID)
		})

		if _, err := admin.Exec(ctx, "INSERT INTO panel_identities (id, email, password_hash, full_name, status) VALUES ($1, $2, 'hash', 'Owner Refund Live', 'active')",
			ownerID, "owner-ref-"+ownerID.String()[:8]+"@test.local"); err != nil {
			t.Fatal(err)
		}
		if _, err := admin.Exec(ctx, "INSERT INTO tenants (id, name, slug) VALUES ($1, $3, $3), ($2, $4, $4)",
			clinicA, clinicB, clinicA.String(), clinicB.String()); err != nil {
			t.Fatal(err)
		}

		// Seed completed course purchases for buyer1 & buyer2 (same course!) plus one duplicate refund_required purchase.
		pur1, pur2, pur3 := uuid.New(), uuid.New(), uuid.New()
		ent1, ent2, ent3 := uuid.New(), uuid.New(), uuid.New()
		if err := store.WithTenantTx(tenantctx.With(ctx, clinicA), func(tx pgx.Tx, tid uuid.UUID) error {
			if _, err := tx.Exec(ctx, `INSERT INTO courses (id,tenant_id,title,slug,instructor_name,price_rials,status)
				VALUES ($1,$2,'دوره بازپرداخت اتمیک',$3,'Instructor',700000,'published')`,
				courseID, tid, "ref-live-"+courseID.String()[:8]); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `INSERT INTO buyer_accounts (id,tenant_id,phone,full_name,status)
				VALUES ($1,$3,'09124001001','خریدار ۱','active'),($2,$3,'09124001002','خریدار ۲','active')`,
				buyer1, buyer2, tid); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `INSERT INTO purchases (id,tenant_id,item_type,item_id,amount_rials,title_snapshot,status)
				VALUES ($1,$4,'course',$5,700000,'دوره بازپرداخت اتمیک','completed'),
				       ($2,$4,'course',$5,700000,'دوره بازپرداخت اتمیک','completed'),
				       ($3,$4,'course',$5,700000,'دوره بازپرداخت اتمیک','refund_required')`,
				pur1, pur2, pur3, tid, courseID); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, `INSERT INTO course_entitlements (id,tenant_id,buyer_id,course_id,purchase_id,status,course_title_snapshot,price_rials_snapshot,granted_at)
				VALUES ($1,$4,$5,$7,$8,'active','دوره بازپرداخت اتمیک',700000,now()),
				       ($2,$4,$6,$7,$9,'active','دوره بازپرداخت اتمیک',700000,now()),
				       ($3,$4,$5,$7,$10,'pending','دوره بازپرداخت اتمیک',700000,NULL)`,
				ent1, ent2, ent3, tid, buyer1, buyer2, courseID, pur1, pur2, pur3)
			return err
		}); err != nil {
			t.Fatal(err)
		}

		faultStore := &faultInjectStore{base: store}
		faultStore.failOnSQL.Store("")
		appPool := dbfixture.Connect(t, dbfixture.AppDSN, "app_user")
		paySvc := payments.NewService(paymentsdb.New(appPool), nil, workshopsdb.New(appPool), coursesdb.New(appPool)).
			WithCheckoutStore(faultStore)

		// 1. Wrong tenant + incorrect amount checks.
		if _, err := paySvc.RecordRefund(tenantctx.With(ctx, clinicB), payments.RecordRefundParams{
			TenantID: clinicB, PurchaseID: pur1, ReferenceNumber: "LIVE-WT-1",
			Reason: "wrong tenant", AmountRials: 700000, RegisteredBy: ownerID,
		}); !errors.Is(err, payments.ErrPurchaseNotFound) {
			t.Fatalf("expected ErrPurchaseNotFound on wrong tenant, got %v", err)
		}
		if _, err := paySvc.RecordRefund(tenantctx.With(ctx, clinicA), payments.RecordRefundParams{
			TenantID: clinicA, PurchaseID: pur1, ReferenceNumber: "LIVE-WA-1",
			Reason: "wrong amount", AmountRials: 123000, RegisteredBy: ownerID,
		}); !errors.Is(err, payments.ErrAmountMismatch) {
			t.Fatalf("expected ErrAmountMismatch on wrong amount, got %v", err)
		}

		// 2. Rollback after failed revocation inside REAL PostgreSQL TX:
		// Zero refunds row inserted, pur1 stays 'completed', ent1 stays 'active'!
		faultStore.failOnSQL.Store("UPDATE course_entitlements")
		if _, err := paySvc.RecordRefund(tenantctx.With(ctx, clinicA), payments.RecordRefundParams{
			TenantID: clinicA, PurchaseID: pur1, ReferenceNumber: "LIVE-RB-1",
			Reason: "failed revoke rollback", AmountRials: 700000, RegisteredBy: ownerID,
		}); err == nil {
			t.Fatal("expected error when course entitlement revocation fails")
		}
		faultStore.failOnSQL.Store("")

		var refundCount int
		var pur1St, ent1St string
		_ = store.WithTenantTx(tenantctx.With(ctx, clinicA), func(tx pgx.Tx, tid uuid.UUID) error {
			if err := tx.QueryRow(ctx, "SELECT count(*) FROM refunds WHERE tenant_id=$1 AND purchase_id=$2", tid, pur1).Scan(&refundCount); err != nil {
				return err
			}
			if err := tx.QueryRow(ctx, "SELECT status FROM purchases WHERE tenant_id=$1 AND id=$2", tid, pur1).Scan(&pur1St); err != nil {
				return err
			}
			return tx.QueryRow(ctx, "SELECT status FROM course_entitlements WHERE tenant_id=$1 AND id=$2", tid, ent1).Scan(&ent1St)
		})
		if refundCount != 0 || pur1St != "completed" || ent1St != "active" {
			t.Fatalf("revocation failure leaked partial refund state: refunds=%d pur=%q ent=%q", refundCount, pur1St, ent1St)
		}

		// 3. Concurrent duplicate reference on pur1 vs pur2: exactly 1 succeeds, 1 returns ErrDuplicateRefundReference (409)!
		var wg sync.WaitGroup
		errs := make([]error, 2)
		sharedRef := "LIVE-CONC-REF-99"
		for i, targetPur := range []uuid.UUID{pur1, pur2} {
			wg.Add(1)
			go func(idx int, pid uuid.UUID) {
				defer wg.Done()
				_, errs[idx] = paySvc.RecordRefund(tenantctx.With(ctx, clinicA), payments.RecordRefundParams{
					TenantID: clinicA, PurchaseID: pid, ReferenceNumber: sharedRef,
					Reason: "concurrent duplicate reference", AmountRials: 700000, RegisteredBy: ownerID,
				})
			}(i, targetPur)
		}
		wg.Wait()

		okCount, dupCount := 0, 0
		for _, err := range errs {
			switch {
			case err == nil:
				okCount++
			case errors.Is(err, payments.ErrDuplicateRefundReference):
				dupCount++
			default:
				t.Fatalf("unexpected error in concurrent duplicate reference race: %v", err)
			}
		}
		if okCount != 1 || dupCount != 1 {
			t.Fatalf("expected 1 success + 1 ErrDuplicateRefundReference, got errs=%v", errs)
		}

		// Verify the winning purchase was refunded & ONLY its linked entitlement revoked, while the loser stayed completed & active!
		// Now also refund pur3 (duplicate pending purchase) -> pur3 refunded, ent3 revoked, leaving loser active.
		if _, err := paySvc.RecordRefund(tenantctx.With(ctx, clinicA), payments.RecordRefundParams{
			TenantID: clinicA, PurchaseID: pur3, ReferenceNumber: "LIVE-REF-PUR3",
			Reason: "duplicate purchase refund", AmountRials: 700000, RegisteredBy: ownerID,
		}); err != nil {
			t.Fatalf("refund of duplicate refund_required course purchase failed: %v", err)
		}

		var stP1, stP2, stE1, stE2, stE3 string
		_ = store.WithTenantTx(tenantctx.With(ctx, clinicA), func(tx pgx.Tx, tid uuid.UUID) error {
			_ = tx.QueryRow(ctx, "SELECT status FROM purchases WHERE tenant_id=$1 AND id=$2", tid, pur1).Scan(&stP1)
			_ = tx.QueryRow(ctx, "SELECT status FROM purchases WHERE tenant_id=$1 AND id=$2", tid, pur2).Scan(&stP2)
			_ = tx.QueryRow(ctx, "SELECT status FROM course_entitlements WHERE tenant_id=$1 AND id=$2", tid, ent1).Scan(&stE1)
			_ = tx.QueryRow(ctx, "SELECT status FROM course_entitlements WHERE tenant_id=$1 AND id=$2", tid, ent2).Scan(&stE2)
			return tx.QueryRow(ctx, "SELECT status FROM course_entitlements WHERE tenant_id=$1 AND id=$2", tid, ent3).Scan(&stE3)
		})
		validWin1 := stP1 == "refunded" && stE1 == "revoked" && stP2 == "completed" && stE2 == "active"
		validWin2 := stP2 == "refunded" && stE2 == "revoked" && stP1 == "completed" && stE1 == "active"
		if !(validWin1 || validWin2) || stE3 != "revoked" {
			t.Fatalf("inconsistent live refund+revoke state: p1=%q e1=%q p2=%q e2=%q e3=%q", stP1, stE1, stP2, stE2, stE3)
		}
	})
}
