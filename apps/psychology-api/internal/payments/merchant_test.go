package payments_test

import (
	"context"
	"encoding/json"
	"errors"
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
	"psychology/api/internal/workshops/workshopsdb"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

func pgUUID(u uuid.UUID) pgtype.UUID {
	return pgtype.UUID{Bytes: u, Valid: u != uuid.Nil}
}

func TestTenantMerchantBinding_InitiationRotationLegacyAndIsolation(t *testing.T) {
	ctx := context.Background()
	tenantA := uuid.New()
	tenantB := uuid.New()
	tenantC := uuid.New()

	merchantA1 := "11111111-1111-1111-1111-1111111111a1"
	merchantA2 := "11111111-1111-1111-1111-1111111111a2"
	merchantB1 := "22222222-2222-2222-2222-2222222222b1"

	var mu sync.Mutex
	var recordedCalls []struct {
		endpoint   string
		merchantID string
		authority  string
	}
	authorityCounter := 0

	fakeZarinpal := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		merchantID, _ := body["merchant_id"].(string)
		authority, _ := body["authority"].(string)

		mu.Lock()
		defer mu.Unlock()
		recordedCalls = append(recordedCalls, struct {
			endpoint   string
			merchantID string
			authority  string
		}{endpoint: r.URL.Path, merchantID: merchantID, authority: authority})

		w.Header().Set("Content-Type", "application/json")
		if strings.HasSuffix(r.URL.Path, "/request.json") {
			authorityCounter++
			authCode := "A0000000000000000000000000000000000" + string(rune('0'+authorityCounter))
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{"code": 100, "authority": authCode, "fee": 0},
			})
			return
		}
		if strings.HasSuffix(r.URL.Path, "/verify.json") {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{"code": 100, "ref_id": 99887766},
			})
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer fakeZarinpal.Close()

	// Build strict per-tenant merchant registry with A1 (retired for rotation test) & B1.
	cfgJSON := `{"` + tenantA.String() + `":{"active":"` + merchantA1 + `"},"` + tenantB.String() + `":"` + merchantB1 + `"}`
	registry, err := payments.NewTenantMerchantRegistryFromJSON(cfgJSON, true, fakeZarinpal.Client(), payments.WithBaseURL(fakeZarinpal.URL))
	if err != nil {
		t.Fatalf("build merchant registry: %v", err)
	}

	payMock := newMockPaymentsQuerier()
	wsMock := newMockWorkshopQuerier()
	courseMock := &merchantTestCourseQuerier{
		buyers: make(map[string]coursesdb.BuyerAccount),
		courses: make(map[string]coursesdb.Course),
		ents: make(map[string]coursesdb.CourseEntitlement),
	}

	svc := payments.NewService(payMock, nil, wsMock, courseMock).WithMerchantResolver(registry)

	wsA := uuid.New()
	regA := uuid.New()
	wsB := uuid.New()
	regB := uuid.New()
	wsC := uuid.New()
	regC := uuid.New()
	now := time.Now().UTC()

	for _, item := range []struct {
		tid, wid, rid uuid.UUID
		title         string
	}{
		{tenantA, wsA, regA, "Clinic A Workshop"},
		{tenantB, wsB, regB, "Clinic B Workshop"},
		{tenantC, wsC, regC, "Unenrolled Clinic Workshop"},
	} {
		wsMock.workshops[item.wid.String()] = workshopsdb.Workshop{
			ID: pgUUID(item.wid), TenantID: pgUUID(item.tid), Title: item.title, Status: "published", PriceRials: 250000, Capacity: 5,
		}
		wsMock.registrations[item.rid.String()] = workshopsdb.WorkshopRegistration{
			ID: pgUUID(item.rid), TenantID: pgUUID(item.tid), WorkshopID: pgUUID(item.wid),
			GuestName: "مراجع", GuestPhone: "09120001122", Status: "pending_payment",
			ExpiresAt: pgtype.Timestamptz{Time: now.Add(15 * time.Minute), Valid: true},
		}
	}

	// 1. Clinic C without configured merchant fails eligibility cleanly with zero gateway calls or purchases.
	if svc.HasMerchant(ctx, tenantC) {
		t.Fatal("expected unenrolled Clinic C HasMerchant == false")
	}
	if _, err := svc.InitiateWorkshopPayment(ctx, payments.InitiateWorkshopPaymentParams{
		TenantID: tenantC, RegistrationID: regC, IdempotencyKey: "k-c", CallbackURL: "https://c.test/cb", Now: now,
	}); !errors.Is(err, payments.ErrMerchantUnavailable) {
		t.Fatalf("expected ErrMerchantUnavailable for unenrolled clinic, got %v", err)
	}
	if len(payMock.purchases) != 0 {
		t.Fatalf("expected zero purchases persisted on unconfigured merchant, got %d", len(payMock.purchases))
	}

	// 2. Clinic A initiates with merchantA1 and stores a non-secret tenant binding.
	initA, err := svc.InitiateWorkshopPayment(ctx, payments.InitiateWorkshopPaymentParams{
		TenantID: tenantA, RegistrationID: regA, IdempotencyKey: "k-a", CallbackURL: "https://a.test/cb", Now: now,
	})
	if err != nil {
		t.Fatalf("Clinic A initiate failed: %v", err)
	}
	attemptA, _ := payMock.GetPaymentAttemptByAuthority(ctx, paymentsdb.GetPaymentAttemptByAuthorityParams{
		TenantID: pgUUID(tenantA), Authority: initA.Authority,
	})
	if !attemptA.MerchantBinding.Valid || attemptA.MerchantBinding.String == "" || strings.Contains(attemptA.MerchantBinding.String, merchantA1) {
		t.Fatalf("expected non-secret merchant_binding, got %+v", attemptA.MerchantBinding)
	}

	// 3. Clinic B initiates with merchantB1; bindings differ and merchant_id sent matches B1.
	initB, err := svc.InitiateWorkshopPayment(ctx, payments.InitiateWorkshopPaymentParams{
		TenantID: tenantB, RegistrationID: regB, IdempotencyKey: "k-b", CallbackURL: "https://b.test/cb", Now: now,
	})
	if err != nil {
		t.Fatalf("Clinic B initiate failed: %v", err)
	}
	if recordedCalls[0].merchantID != merchantA1 || recordedCalls[1].merchantID != merchantB1 {
		t.Fatalf("unexpected initiate merchant routing: %+v", recordedCalls)
	}

	// 4. Wrong-tenant callback (Clinic B trying to verify Clinic A's authority) must fail without hitting gateway.
	callsBeforeWrong := len(recordedCalls)
	if _, err := svc.HandleCallbackAndVerify(ctx, tenantB, initA.Authority, "OK", now.Add(time.Minute)); !errors.Is(err, payments.ErrPaymentAttemptNotFound) {
		t.Fatalf("expected ErrPaymentAttemptNotFound on wrong tenant callback, got %v", err)
	}
	if len(recordedCalls) != callsBeforeWrong {
		t.Fatal("wrong-tenant callback called external gateway")
	}

	// 5. Rotate Clinic A active merchant from A1 -> A2 mid-attempt; A's in-flight attempt STILL verifies using A1!
	registry.EnrollTenant(tenantA, payments.NewZarinPalProvider(merchantA2, true, fakeZarinpal.Client(), payments.WithBaseURL(fakeZarinpal.URL)), merchantA2)
	cbA, err := svc.HandleCallbackAndVerify(ctx, tenantA, initA.Authority, "OK", now.Add(time.Minute))
	if err != nil || cbA.Status != "confirmed" {
		t.Fatalf("expected rotated in-flight attempt A to confirm cleanly, got res=%+v err=%v", cbA, err)
	}
	lastVerify := recordedCalls[len(recordedCalls)-1]
	if lastVerify.merchantID != merchantA1 {
		t.Fatalf("in-flight verify used %q instead of original bound merchant %q", lastVerify.merchantID, merchantA1)
	}

	// Verify Clinic B callback uses B1.
	cbB, err := svc.HandleCallbackAndVerify(ctx, tenantB, initB.Authority, "OK", now.Add(time.Minute))
	if err != nil || cbB.Status != "confirmed" {
		t.Fatalf("expected Clinic B callback to confirm, got res=%+v err=%v", cbB, err)
	}
	if recordedCalls[len(recordedCalls)-1].merchantID != merchantB1 {
		t.Fatalf("Clinic B verify used %q instead of %q", recordedCalls[len(recordedCalls)-1].merchantID, merchantB1)
	}

	// A new attempt for Clinic A uses rotated merchantA2.
	regA2 := uuid.New()
	wsMock.registrations[regA2.String()] = workshopsdb.WorkshopRegistration{
		ID: pgUUID(regA2), TenantID: pgUUID(tenantA), WorkshopID: pgUUID(wsA),
		GuestName: "مراجع دوم", GuestPhone: "09120001199", Status: "pending_payment",
		ExpiresAt: pgtype.Timestamptz{Time: now.Add(15 * time.Minute), Valid: true},
	}
	if _, err := svc.InitiateWorkshopPayment(ctx, payments.InitiateWorkshopPaymentParams{
		TenantID: tenantA, RegistrationID: regA2, IdempotencyKey: "k-a2", CallbackURL: "https://a.test/cb", Now: now,
	}); err != nil {
		t.Fatalf("Clinic A rotated initiation failed: %v", err)
	}
	if recordedCalls[len(recordedCalls)-1].merchantID != merchantA2 {
		t.Fatalf("new initiation for Clinic A used %q instead of rotated %q", recordedCalls[len(recordedCalls)-1].merchantID, merchantA2)
	}

	// 6. Legacy unbound attempt (merchant_binding NULL) must fail closed without calling gateway!
	legacyPurID := uuid.New()
	legacyAttID := uuid.New()
	legacyRegID := uuid.New()
	wsMock.registrations[legacyRegID.String()] = workshopsdb.WorkshopRegistration{
		ID: pgUUID(legacyRegID), TenantID: pgUUID(tenantA), WorkshopID: pgUUID(wsA), PurchaseID: pgUUID(legacyPurID),
		GuestName: "مراجع قدیمی", GuestPhone: "09120009988", Status: "pending_payment",
		ExpiresAt: pgtype.Timestamptz{Time: now.Add(15 * time.Minute), Valid: true},
	}
	payMock.purchases[legacyPurID.String()] = paymentsdb.Purchase{
		ID: pgUUID(legacyPurID), TenantID: pgUUID(tenantA), ItemType: "workshop", ItemID: pgUUID(wsA),
		AmountRials: 250000, TitleSnapshot: "Legacy", Status: "pending",
	}
	payMock.paymentAttempts[legacyAttID.String()] = paymentsdb.PaymentAttempt{
		ID: pgUUID(legacyAttID), TenantID: pgUUID(tenantA), PurchaseID: pgUUID(legacyPurID),
		Provider: "zarinpal", Authority: pgtype.Text{String: "legacy-no-binding", Valid: true}, AmountRials: 250000,
		Status: "initiated", IdempotencyKey: "legacy-key",
		CreatedAt: pgtype.Timestamptz{Time: now.Add(-time.Hour), Valid: true},
	}

	callsBeforeLegacy := len(recordedCalls)
	if _, err := svc.HandleCallbackAndVerify(ctx, tenantA, "legacy-no-binding", "OK", now); !errors.Is(err, payments.ErrLegacyMerchantBindingMissing) {
		t.Fatalf("expected ErrLegacyMerchantBindingMissing, got %v", err)
	}
	recRes, err := svc.ReconcileStalePayments(ctx, payments.ReconcileStalePaymentsParams{TenantID: tenantA, OlderThan: 15 * time.Minute, Now: now})
	if err != nil || recRes.TransientError < 1 || recRes.ConfirmedCount != 0 {
		t.Fatalf("expected legacy reconcile to skip safely without confirming, got res=%+v err=%v", recRes, err)
	}
	if len(recordedCalls) != callsBeforeLegacy {
		t.Fatal("legacy unbound attempt called external gateway instead of failing closed")
	}

	// Verify Handler returns 422 on unbound legacy row and keeps Cache-Control private, no-store.
	domQ := &mockDomainQuerier{domains: map[string]domaindb.Domain{
		"a.test": {TenantID: pgUUID(tenantA), Host: "a.test", IsVerified: true},
		"c.test": {TenantID: pgUUID(tenantC), Host: "c.test", IsVerified: true},
	}}
	h := payments.NewHandler(svc, domain.NewResolver(domQ), nil)
	r := chi.NewRouter()
	h.MountRoutes(r)
	legacyReq := httptest.NewRequest(http.MethodGet, "/callbacks/payments/zarinpal?Authority=legacy-no-binding&Status=OK", nil)
	legacyReq.Host = "a.test"
	legacyRec := httptest.NewRecorder()
	r.ServeHTTP(legacyRec, legacyReq)
	if legacyRec.Code != http.StatusUnprocessableEntity || !strings.Contains(legacyRec.Body.String(), "LEGACY_PAYMENT_UNBOUND") ||
		legacyRec.Header().Get("Cache-Control") != "private, no-store" {
		t.Fatalf("unexpected legacy callback HTTP response: %d cc=%q body=%s", legacyRec.Code, legacyRec.Header().Get("Cache-Control"), legacyRec.Body.String())
	}
}

type merchantTestCourseQuerier struct {
	buyers  map[string]coursesdb.BuyerAccount
	courses map[string]coursesdb.Course
	ents    map[string]coursesdb.CourseEntitlement
}

func (m *merchantTestCourseQuerier) GetCourseByID(_ context.Context, _ coursesdb.GetCourseByIDParams) (coursesdb.Course, error) {
	return coursesdb.Course{}, nil
}
func (m *merchantTestCourseQuerier) GetCourseByIDForUpdate(_ context.Context, _ coursesdb.GetCourseByIDForUpdateParams) (coursesdb.Course, error) {
	return coursesdb.Course{}, nil
}
func (m *merchantTestCourseQuerier) GetCourseBySlug(_ context.Context, _ coursesdb.GetCourseBySlugParams) (coursesdb.Course, error) {
	return coursesdb.Course{}, nil
}
func (m *merchantTestCourseQuerier) GetActiveCourseEntitlement(_ context.Context, _ coursesdb.GetActiveCourseEntitlementParams) (coursesdb.CourseEntitlement, error) {
	return coursesdb.CourseEntitlement{}, nil
}
func (m *merchantTestCourseQuerier) GetCourseEntitlementByPurchaseID(_ context.Context, _ coursesdb.GetCourseEntitlementByPurchaseIDParams) (coursesdb.CourseEntitlement, error) {
	return coursesdb.CourseEntitlement{}, nil
}
func (m *merchantTestCourseQuerier) GetCourseEntitlementByPurchaseIDForUpdate(_ context.Context, _ coursesdb.GetCourseEntitlementByPurchaseIDForUpdateParams) (coursesdb.CourseEntitlement, error) {
	return coursesdb.CourseEntitlement{}, nil
}
func (m *merchantTestCourseQuerier) CreateCourseEntitlement(_ context.Context, _ coursesdb.CreateCourseEntitlementParams) (coursesdb.CourseEntitlement, error) {
	return coursesdb.CourseEntitlement{}, nil
}
func (m *merchantTestCourseQuerier) ActivateCourseEntitlement(_ context.Context, _ coursesdb.ActivateCourseEntitlementParams) (coursesdb.CourseEntitlement, error) {
	return coursesdb.CourseEntitlement{}, nil
}
func (m *merchantTestCourseQuerier) RevokeCourseEntitlementByPurchaseID(_ context.Context, _ coursesdb.RevokeCourseEntitlementByPurchaseIDParams) (coursesdb.CourseEntitlement, error) {
	return coursesdb.CourseEntitlement{}, nil
}
func (m *merchantTestCourseQuerier) GetBuyerAccountByID(_ context.Context, _ coursesdb.GetBuyerAccountByIDParams) (coursesdb.BuyerAccount, error) {
	return coursesdb.BuyerAccount{}, nil
}
