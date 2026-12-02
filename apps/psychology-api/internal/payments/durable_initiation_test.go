package payments_test

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"psychology/api/internal/courses"
	"psychology/api/internal/courses/coursesdb"
	"psychology/api/internal/payments"
	"psychology/api/internal/payments/paymentsdb"
	"psychology/api/internal/workshops/workshopsdb"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

func TestProviderCapabilities_RecordedDefaults(t *testing.T) {
	zp := payments.NewZarinPalProvider("00000000-0000-0000-0000-000000000001", true, http.DefaultClient)
	if zp.Capabilities().CorrelatesInitiation {
		t.Fatal("ZarinPalProvider must declare CorrelatesInitiation=false because v4 request.json lacks verified correlation lookup")
	}
	if _, ok := payments.SupportsInitiationCorrelation(zp); ok {
		t.Fatal("SupportsInitiationCorrelation must return false for ZarinPalProvider")
	}

	mockProv := payments.NewMockPaymentProvider()
	if mockProv.Capabilities().CorrelatesInitiation {
		t.Fatal("MockPaymentProvider must default to CorrelatesInitiation=false")
	}
	mockProv.SupportsCorrelation = true
	if _, ok := payments.SupportsInitiationCorrelation(mockProv); !ok {
		t.Fatal("SupportsInitiationCorrelation must return true when mock explicitly enables verified correlation")
	}
}

func TestWorkshopDurableInitiation_FaultRecoveryAndDistinctOutcomes(t *testing.T) {
	ctx := context.Background()
	tenantID := uuid.New()
	wsID := uuid.New()
	reg1 := uuid.New()
	reg2 := uuid.New()
	now := time.Now()

	payMock := newMockPaymentsQuerier()
	wsMock := newMockWorkshopQuerier()
	prov := payments.NewMockPaymentProvider()
	svc := payments.NewService(payMock, prov, wsMock)

	wsMock.workshops[wsID.String()] = workshopsdb.Workshop{
		ID: toPgUUID(wsID), TenantID: toPgUUID(tenantID),
		Title: "کارگاه تاب‌آوری", PriceRials: 400000, Status: "published",
	}
	wsMock.registrations[reg1.String()] = workshopsdb.WorkshopRegistration{
		ID: toPgUUID(reg1), TenantID: toPgUUID(tenantID), WorkshopID: toPgUUID(wsID),
		GuestName: "کاربر اول", GuestPhone: "09120001111", Status: "pending_payment",
		ExpiresAt: pgtype.Timestamptz{Time: now.Add(15 * time.Minute), Valid: true},
	}
	wsMock.registrations[reg2.String()] = workshopsdb.WorkshopRegistration{
		ID: toPgUUID(reg2), TenantID: toPgUUID(tenantID), WorkshopID: toPgUUID(wsID),
		GuestName: "کاربر دوم", GuestPhone: "09120002222", Status: "pending_payment",
		ExpiresAt: pgtype.Timestamptz{Time: now.Add(15 * time.Minute), Valid: true},
	}

	// 1. Crash BEFORE outbound gateway call -> durable 'initiating' owner persisted; zero gateway calls.
	svc.SetInitiationTestHooks(func() error { return errors.New("simulated worker crash before gateway I/O") }, nil)
	_, err := svc.InitiateWorkshopPayment(ctx, payments.InitiateWorkshopPaymentParams{
		TenantID: tenantID, RegistrationID: reg1, IdempotencyKey: "k-ws-crash-before",
		CallbackURL: "https://clinic.ir/callbacks/payments/zarinpal", Now: now,
	})
	if !errors.Is(err, payments.ErrInitiationUncertain) {
		t.Fatalf("expected ErrInitiationUncertain on pre-gateway crash, got %v", err)
	}
	if len(prov.RequestCalls) != 0 {
		t.Fatalf("expected 0 gateway calls after pre-I/O crash, got %d", len(prov.RequestCalls))
	}
	att1, err := payMock.GetPaymentAttemptByIdempotencyKey(ctx, paymentsdb.GetPaymentAttemptByIdempotencyKeyParams{
		TenantID: toPgUUID(tenantID), IdempotencyKey: "k-ws-crash-before",
	})
	if err != nil || att1.Status != "initiating" || att1.Authority.Valid {
		t.Fatalf("expected persisted initiating attempt with NULL authority, got att=%+v err=%v", att1, err)
	}

	svc.SetInitiationTestHooks(nil, nil)

	// 2. Distinct outcome: SAME idempotency key on a DIFFERENT registration returns ErrCheckoutKeyConflict.
	if _, err := svc.InitiateWorkshopPayment(ctx, payments.InitiateWorkshopPaymentParams{
		TenantID: tenantID, RegistrationID: reg2, IdempotencyKey: "k-ws-crash-before",
		CallbackURL: "https://clinic.ir/callbacks/payments/zarinpal", Now: now,
	}); !errors.Is(err, payments.ErrCheckoutKeyConflict) {
		t.Fatalf("expected ErrCheckoutKeyConflict when reusing key on another purchase, got %v", err)
	}

	// 3. Retry with SAME key on reg1 without correlation returns ErrInitiationUncertain (no silent duplicate).
	if _, err := svc.InitiateWorkshopPayment(ctx, payments.InitiateWorkshopPaymentParams{
		TenantID: tenantID, RegistrationID: reg1, IdempotencyKey: "k-ws-crash-before",
		CallbackURL: "https://clinic.ir/callbacks/payments/zarinpal", Now: now.Add(time.Minute),
	}); !errors.Is(err, payments.ErrInitiationUncertain) {
		t.Fatalf("expected ErrInitiationUncertain on un-correlated retry, got %v", err)
	}
	if len(prov.RequestCalls) != 0 {
		t.Fatalf("must not fire blind duplicate RequestPayment")
	}

	// 4. Distinct outcome: if hold expires later, retry with SAME key returns ErrRegistrationExpired (not ErrInitiationUncertain).
	if _, err := svc.InitiateWorkshopPayment(ctx, payments.InitiateWorkshopPaymentParams{
		TenantID: tenantID, RegistrationID: reg1, IdempotencyKey: "k-ws-crash-before",
		CallbackURL: "https://clinic.ir/callbacks/payments/zarinpal", Now: now.Add(20 * time.Minute),
	}); !errors.Is(err, payments.ErrRegistrationExpired) {
		t.Fatalf("expected ErrRegistrationExpired after hold expiry, got %v", err)
	}

	// 5. ReconcileStalePayments marks stale un-correlated 'initiating' rows as 'initiation_uncertain' for review.
	// Backdate att1 so ReconcileStalePayments picks it up cleanly.
	att1.CreatedAt = pgtype.Timestamptz{Time: now.Add(-20 * time.Minute), Valid: true}
	payMock.paymentAttempts[uuid.Must(uuid.FromBytes(att1.ID.Bytes[:])).String()] = att1
	recRes, err := svc.ReconcileStalePayments(ctx, payments.ReconcileStalePaymentsParams{
		TenantID: tenantID, OlderThan: 15 * time.Minute, Now: now,
	})
	if err != nil || recRes.UncertainReviewCount != 1 {
		t.Fatalf("expected 1 UncertainReviewCount from stale initiating attempt, got res=%+v err=%v", recRes, err)
	}
	att1Reload, _ := payMock.GetPaymentAttemptByIdempotencyKey(ctx, paymentsdb.GetPaymentAttemptByIdempotencyKeyParams{
		TenantID: toPgUUID(tenantID), IdempotencyKey: "k-ws-crash-before",
	})
	if att1Reload.Status != "initiation_uncertain" {
		t.Fatalf("expected initiation_uncertain status, got %q", att1Reload.Status)
	}

	// 6. Correlating provider recovery after process crash AFTER gateway response BEFORE persistence:
	prov2 := payments.NewMockPaymentProvider()
	prov2.SupportsCorrelation = true
	svc2 := payments.NewService(payMock, prov2, wsMock)

	// Crash right after gateway responded with an Authority before DB update runs.
	svc2.SetInitiationTestHooks(nil, func() error { return errors.New("process killed before persisting authority") })
	_, err = svc2.InitiateWorkshopPayment(ctx, payments.InitiateWorkshopPaymentParams{
		TenantID: tenantID, RegistrationID: reg2, IdempotencyKey: "k-ws-crash-after",
		CallbackURL: "https://clinic.ir/callbacks/payments/zarinpal", Now: now,
	})
	if !errors.Is(err, payments.ErrInitiationUncertain) {
		t.Fatalf("expected ErrInitiationUncertain on crash-after-response, got %v", err)
	}
	if len(prov2.RequestCalls) != 1 {
		t.Fatalf("expected 1 gateway RequestPayment before crash, got %d", len(prov2.RequestCalls))
	}
	svc2.SetInitiationTestHooks(nil, nil)

	// Retry recovers exact gateway authority via CorrelateInitiation with ZERO second RequestPayment calls!
	recovered, err := svc2.InitiateWorkshopPayment(ctx, payments.InitiateWorkshopPaymentParams{
		TenantID: tenantID, RegistrationID: reg2, IdempotencyKey: "k-ws-crash-after",
		CallbackURL: "https://clinic.ir/callbacks/payments/zarinpal", Now: now.Add(time.Minute),
	})
	if err != nil {
		t.Fatalf("correlated recovery failed: %v", err)
	}
	if recovered.Authority == "" || len(prov2.RequestCalls) != 1 || len(prov2.CorrelateCalls) != 1 {
		t.Fatalf("expected 1 RequestPayment + 1 CorrelateInitiation recovery, got auth=%q reqs=%d corrs=%d",
			recovered.Authority, len(prov2.RequestCalls), len(prov2.CorrelateCalls))
	}
	// Guard check: attempting to re-complete an already-initiated attempt fails cleanly with pgx.ErrNoRows.
	if _, guardErr := payMock.CompletePaymentAttemptInitiation(ctx, paymentsdb.CompletePaymentAttemptInitiationParams{
		TenantID: toPgUUID(tenantID), ID: toPgUUID(recovered.PaymentAttemptID), Authority: "OVERWRITE_ATTEMPT",
	}); guardErr == nil {
		t.Fatal("guarded CompletePaymentAttemptInitiation must reject overwriting an already-initiated attempt")
	}
}

func TestCourseDurableInitiation_UnavailableCrashCorrelationAndHTTP(t *testing.T) {
	ctx := context.Background()
	tenantID := uuid.New()
	buyerID := uuid.New()
	course1 := uuid.New()
	course2 := uuid.New()
	now := time.Now()

	pq := newMockPaymentsQuerier()
	cq := newMockCoursePaymentQuerier()
	prov := payments.NewMockPaymentProvider()
	svc := payments.NewService(pq, prov, nil, cq)

	cq.buyers[buyerID.String()] = coursesdb.BuyerAccount{
		ID: toPgUUID(buyerID), TenantID: toPgUUID(tenantID), Phone: "09123456789", FullName: "مریم", Status: "active",
	}
	cq.courses[course1.String()] = coursesdb.Course{
		ID: toPgUUID(course1), TenantID: toPgUUID(tenantID), Title: "دوره یک", Slug: "c-one", PriceRials: 500000, Status: "published",
	}
	cq.courses[course2.String()] = coursesdb.Course{
		ID: toPgUUID(course2), TenantID: toPgUUID(tenantID), Title: "دوره دو", Slug: "c-two", PriceRials: 600000, Status: "published",
	}

	// 1. Provider unavailable during course initiation -> durable 'initiation_uncertain' persisted.
	prov.SimulateNetworkError = true
	_, err := svc.InitiateCoursePayment(ctx, payments.InitiateCoursePaymentParams{
		TenantID: tenantID, BuyerID: buyerID, CourseID: course1,
		IdempotencyKey: "k-course-unavail", CallbackURL: "https://clinic.ir/callbacks/payments/zarinpal", Now: now,
	})
	if !errors.Is(err, payments.ErrGatewayUnavailable) || !errors.Is(err, payments.ErrInitiationUncertain) {
		t.Fatalf("expected ErrGatewayUnavailable+ErrInitiationUncertain, got %v", err)
	}
	att, err := pq.GetPaymentAttemptByIdempotencyKey(ctx, paymentsdb.GetPaymentAttemptByIdempotencyKeyParams{
		TenantID: toPgUUID(tenantID), IdempotencyKey: "k-course-unavail",
	})
	if err != nil || att.Status != "initiation_uncertain" || att.Authority.Valid {
		t.Fatalf("expected initiation_uncertain with NULL authority, got att=%+v err=%v", att, err)
	}

	// Same key on different course -> ErrCheckoutKeyConflict.
	if _, err := svc.InitiateCoursePayment(ctx, payments.InitiateCoursePaymentParams{
		TenantID: tenantID, BuyerID: buyerID, CourseID: course2,
		IdempotencyKey: "k-course-unavail", CallbackURL: "https://clinic.ir/callbacks/payments/zarinpal", Now: now,
	}); !errors.Is(err, payments.ErrCheckoutKeyConflict) {
		t.Fatalf("expected ErrCheckoutKeyConflict on second course, got %v", err)
	}

	// 2. Retry same key without correlation on course -> ErrInitiationUncertain without duplicate RequestPayment.
	callsBeforeCourseReplay := len(prov.RequestCalls)
	if _, err := svc.InitiateCoursePayment(ctx, payments.InitiateCoursePaymentParams{
		TenantID: tenantID, BuyerID: buyerID, CourseID: course1,
		IdempotencyKey: "k-course-unavail", CallbackURL: "https://clinic.ir/callbacks/payments/zarinpal", Now: now,
	}); !errors.Is(err, payments.ErrInitiationUncertain) {
		t.Fatalf("expected ErrInitiationUncertain on course replay, got %v", err)
	}
	if len(prov.RequestCalls) != callsBeforeCourseReplay {
		t.Fatal("course un-correlated replay fired duplicate RequestPayment")
	}

	// 3. Explicit gateway business rejection marks attempt AND course purchase failed cleanly.
	prov.SimulateNetworkError = false
	prov.SimulateGatewayRejection = true
	_, err = svc.InitiateCoursePayment(ctx, payments.InitiateCoursePaymentParams{
		TenantID: tenantID, BuyerID: buyerID, CourseID: course2,
		IdempotencyKey: "k-course-reject", CallbackURL: "https://clinic.ir/callbacks/payments/zarinpal", Now: now,
	})
	if !errors.Is(err, payments.ErrGatewayRejected) {
		t.Fatalf("expected ErrGatewayRejected, got %v", err)
	}
	rejAtt, _ := pq.GetPaymentAttemptByIdempotencyKey(ctx, paymentsdb.GetPaymentAttemptByIdempotencyKeyParams{
		TenantID: toPgUUID(tenantID), IdempotencyKey: "k-course-reject",
	})
	rejPur, _ := pq.GetPurchaseByID(ctx, paymentsdb.GetPurchaseByIDParams{TenantID: toPgUUID(tenantID), ID: rejAtt.PurchaseID})
	if rejAtt.Status != "failed" || rejPur.Status != "failed" {
		t.Fatalf("expected failed attempt and purchase after gateway rejection, got att=%s pur=%s", rejAtt.Status, rejPur.Status)
	}
	if _, err := svc.InitiateCoursePayment(ctx, payments.InitiateCoursePaymentParams{
		TenantID: tenantID, BuyerID: buyerID, CourseID: course2,
		IdempotencyKey: "k-course-reject", CallbackURL: "https://clinic.ir/callbacks/payments/zarinpal", Now: now,
	}); !errors.Is(err, payments.ErrPreviousAttemptFailed) {
		t.Fatalf("expected ErrPreviousAttemptFailed on rejected key replay, got %v", err)
	}

	// 4. Correlating course provider recovery after post-send timeout -> zero duplicate RequestPayment.
	prov.SimulateGatewayRejection = false
	prov.SupportsCorrelation = true
	prov.SimulatePostSendTimeout = true
	_, err = svc.InitiateCoursePayment(ctx, payments.InitiateCoursePaymentParams{
		TenantID: tenantID, BuyerID: buyerID, CourseID: course2,
		IdempotencyKey: "k-course-correlate", CallbackURL: "https://clinic.ir/callbacks/payments/zarinpal", Now: now,
	})
	if !errors.Is(err, payments.ErrInitiationUncertain) || !errors.Is(err, payments.ErrGatewayTimeout) {
		t.Fatalf("expected ErrInitiationUncertain+ErrGatewayTimeout, got %v", err)
	}
	reqsBeforeCorr := len(prov.RequestCalls)
	prov.SimulatePostSendTimeout = false
	recCourse, err := svc.InitiateCoursePayment(ctx, payments.InitiateCoursePaymentParams{
		TenantID: tenantID, BuyerID: buyerID, CourseID: course2,
		IdempotencyKey: "k-course-correlate", CallbackURL: "https://clinic.ir/callbacks/payments/zarinpal", Now: now,
	})
	if err != nil {
		t.Fatalf("correlated course retry failed: %v", err)
	}
	if recCourse.Authority == "" || len(prov.RequestCalls) != reqsBeforeCorr {
		t.Fatalf("expected recovery without duplicate RequestPayment, reqs=%d vs %d auth=%q",
			len(prov.RequestCalls), reqsBeforeCorr, recCourse.Authority)
	}

	// Keep unused import check clean in packages
	_ = courses.ErrCourseNotFound
}
