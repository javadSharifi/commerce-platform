package payments

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"psychology/api/internal/courses/coursesdb"
	"psychology/api/internal/payments/paymentsdb"
	"psychology/api/internal/platform/db"
	"psychology/api/internal/platform/tenantctx"
	"psychology/api/internal/workshops/workshopsdb"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

func (s *Service) InitiateWorkshopPayment(ctx context.Context, p InitiateWorkshopPaymentParams) (*InitiatePaymentResult, error) {
	if p.TenantID == uuid.Nil {
		return nil, errors.New("payments: tenant_id cannot be nil")
	}
	if p.RegistrationID == uuid.Nil {
		return nil, errors.New("payments: registration_id cannot be nil")
	}
	idempotencyKey := strings.TrimSpace(p.IdempotencyKey)
	if idempotencyKey == "" {
		return nil, ErrInvalidIdempotencyKey
	}
	callbackURL := strings.TrimSpace(p.CallbackURL)
	if callbackURL == "" {
		return nil, errors.New("payments: callback_url cannot be empty")
	}

	now := p.Now
	if now.IsZero() {
		now = time.Now()
	}

	plan, err := s.prepareCheckout(ctx, p.TenantID, func(scoped *Service) (checkoutPlan, error) {
		return scoped.prepareWorkshopCheckout(ctx, p, idempotencyKey, callbackURL, now)
	})
	if err != nil {
		return nil, err
	}
	return s.submitCheckout(ctx, p.TenantID, idempotencyKey, plan)
}

type InitiateCoursePaymentParams struct {
	TenantID       uuid.UUID
	BuyerID        uuid.UUID
	CourseID       uuid.UUID
	IdempotencyKey string
	CallbackURL    string
	Now            time.Time
}

// InitiateCoursePayment initiates a payment for purchasing a single course.
// Enforces:
// 1. Snapshotting current price and title in Backend.
// 2. Rejecting fresh payment initiation if the buyer already holds an active entitlement.
// 3. Network calls to the payment gateway are strictly kept outside any database transactions.
func (s *Service) InitiateCoursePayment(ctx context.Context, p InitiateCoursePaymentParams) (*InitiatePaymentResult, error) {
	if p.TenantID == uuid.Nil {
		return nil, errors.New("payments: tenant_id cannot be nil")
	}
	if p.BuyerID == uuid.Nil {
		return nil, errors.New("payments: buyer_id cannot be nil")
	}
	if p.CourseID == uuid.Nil {
		return nil, errors.New("payments: course_id cannot be nil")
	}
	if s.courseQueries == nil {
		return nil, errors.New("payments: course querier not initialized")
	}
	idempotencyKey := strings.TrimSpace(p.IdempotencyKey)
	if idempotencyKey == "" {
		return nil, ErrInvalidIdempotencyKey
	}
	callbackURL := strings.TrimSpace(p.CallbackURL)
	if callbackURL == "" {
		return nil, errors.New("payments: callback_url cannot be empty")
	}

	now := p.Now
	if now.IsZero() {
		now = time.Now()
	}

	plan, err := s.prepareCheckout(ctx, p.TenantID, func(scoped *Service) (checkoutPlan, error) {
		return scoped.prepareCourseCheckout(ctx, p, idempotencyKey, callbackURL, now)
	})
	if err != nil {
		return nil, err
	}
	return s.submitCheckout(ctx, p.TenantID, idempotencyKey, plan)
}

func (s *Service) prepareWorkshopCheckout(ctx context.Context, p InitiateWorkshopPaymentParams, idempotencyKey, callbackURL string, now time.Time) (checkoutPlan, error) {
	existing, err := s.lookupCheckoutAttempt(ctx, p.TenantID, idempotencyKey, func(purchase paymentsdb.Purchase) (bool, error) {
		reg, err := s.workshopQueries.GetRegistrationByID(ctx, workshopsdb.GetRegistrationByIDParams{
			TenantID: toPgUUID(p.TenantID), ID: toPgUUID(p.RegistrationID),
		})
		return purchase.ItemType == "workshop" && reg.PurchaseID == purchase.ID && reg.WorkshopID == purchase.ItemID, err
	})
	if err != nil {
		return checkoutPlan{}, err
	}

	// 2. Fetch and Validate Workshop Registration (checked before any replay so expiry yields ErrRegistrationExpired).
	reg, err := s.workshopQueries.GetRegistrationByID(ctx, workshopsdb.GetRegistrationByIDParams{
		TenantID: toPgUUID(p.TenantID),
		ID:       toPgUUID(p.RegistrationID),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return checkoutPlan{}, ErrRegistrationNotFound
		}
		return checkoutPlan{}, err
	}

	// Lock the workshop before re-reading the registration under that lock.
	ws, err := s.workshopQueries.GetWorkshopByIDForUpdate(ctx, workshopsdb.GetWorkshopByIDForUpdateParams{
		TenantID: toPgUUID(p.TenantID),
		ID:       reg.WorkshopID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return checkoutPlan{}, ErrWorkshopNotFound
		}
		return checkoutPlan{}, err
	}

	reg, err = s.workshopQueries.GetRegistrationByIDForUpdate(ctx, workshopsdb.GetRegistrationByIDForUpdateParams{
		TenantID: toPgUUID(p.TenantID), ID: toPgUUID(p.RegistrationID),
	})
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && reg.WorkshopID != ws.ID) {
		return checkoutPlan{}, ErrRegistrationNotFound
	}
	if err != nil {
		return checkoutPlan{}, err
	}

	if reg.Status != "pending_payment" {
		return checkoutPlan{}, ErrInvalidRegistrationStatus
	}

	if reg.ExpiresAt.Valid && !reg.ExpiresAt.Time.After(now) {
		return checkoutPlan{}, ErrRegistrationExpired
	}

	if ws.Status != "published" {
		return checkoutPlan{}, ErrWorkshopNotPublished
	}

	if ws.PriceRials <= 0 {
		return checkoutPlan{}, ErrZeroOrNegativeAmount
	}

	var expires *time.Time
	if reg.ExpiresAt.Valid {
		expires = &reg.ExpiresAt.Time
	}

	if existing != nil {
		return s.planFromExistingAttempt(ctx, p.TenantID, existing, expires)
	}

	provider, binding, err := s.resolveInitiateMerchant(ctx, p.TenantID)
	if err != nil {
		return checkoutPlan{}, err
	}

	// 4. Create or reuse Purchase record with accurate Rials snapshot
	var purchase paymentsdb.Purchase
	if reg.PurchaseID.Valid {
		existingPurchase, err := s.queries.GetPurchaseByID(ctx, paymentsdb.GetPurchaseByIDParams{
			TenantID: toPgUUID(p.TenantID),
			ID:       reg.PurchaseID,
		})
		if err != nil {
			return checkoutPlan{}, err
		}
		purchase = existingPurchase
	}

	if !purchase.ID.Valid {
		newPurchase, err := s.queries.CreatePurchase(ctx, paymentsdb.CreatePurchaseParams{
			TenantID:      toPgUUID(p.TenantID),
			ItemType:      "workshop",
			ItemID:        ws.ID,
			AmountRials:   ws.PriceRials, // Snapshot from backend DB in Rials!
			TitleSnapshot: ws.Title,      // Snapshot from backend DB!
			Status:        "pending",
		})
		if err != nil {
			return checkoutPlan{}, err
		}
		purchase = newPurchase

		// Associate purchase with registration
		_, err = s.workshopQueries.UpdateRegistrationStatus(ctx, workshopsdb.UpdateRegistrationStatusParams{
			TenantID:   toPgUUID(p.TenantID),
			ID:         reg.ID,
			Status:     reg.Status,
			PurchaseID: purchase.ID,
		})
		if err != nil {
			return checkoutPlan{}, err
		}
	}

	// 5. Prevent duplicate uncoordinated attempts on the same purchase:
	// "تا زمان تعیین تکلیف تلاش قبلی، همان خرید دوباره به درگاه فرستاده نمی‌شود."
	activeAttempt, err := s.queries.GetActivePaymentAttemptByPurchase(ctx, paymentsdb.GetActivePaymentAttemptByPurchaseParams{
		TenantID:   toPgUUID(p.TenantID),
		PurchaseID: purchase.ID,
	})
	if err == nil {
		if activeAttempt.Status == "initiation_uncertain" {
			return checkoutPlan{}, ErrInitiationUncertain
		}
		return checkoutPlan{}, ErrActiveAttemptInProgress
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return checkoutPlan{}, err
	}

	// 6. Persist durable local initiation and idempotency owner BEFORE outbound gateway I/O.
	attempt, err := s.queries.CreatePaymentAttempt(ctx, paymentsdb.CreatePaymentAttemptParams{
		TenantID:        toPgUUID(p.TenantID),
		PurchaseID:      purchase.ID,
		Provider:        provider.Name(),
		Authority:       pgtype.Text{Valid: false},
		AmountRials:     purchase.AmountRials,
		Status:          "initiating",
		IdempotencyKey:  idempotencyKey,
		MerchantBinding: pgtype.Text{String: binding, Valid: binding != ""},
	})
	if err != nil {
		return checkoutPlan{}, err
	}

	return checkoutPlan{purchase: purchase, attempt: attempt, expires: expires, provider: provider, binding: binding, request: PaymentRequest{
		ClientReference: fromPgUUID(attempt.ID).String(),
		AmountRials:     purchase.AmountRials,
		Description:     "ثبت‌نام در کارگاه: " + purchase.TitleSnapshot,
		CallbackURL:     callbackURL,
		Mobile:          reg.GuestPhone,
	}}, nil
}

func (s *Service) prepareCourseCheckout(ctx context.Context, p InitiateCoursePaymentParams, idempotencyKey, callbackURL string, now time.Time) (checkoutPlan, error) {
	existing, err := s.lookupCheckoutAttempt(ctx, p.TenantID, idempotencyKey, func(purchase paymentsdb.Purchase) (bool, error) {
		ent, err := s.courseQueries.GetCourseEntitlementByPurchaseID(ctx, coursesdb.GetCourseEntitlementByPurchaseIDParams{
			TenantID: toPgUUID(p.TenantID), PurchaseID: purchase.ID,
		})
		return purchase.ItemType == "course" && purchase.ItemID == toPgUUID(p.CourseID) &&
			ent.BuyerID == toPgUUID(p.BuyerID) && ent.CourseID == purchase.ItemID, err
	})
	if err != nil {
		return checkoutPlan{}, err
	}

	// 2. Validate buyer account
	buyer, err := s.courseQueries.GetBuyerAccountByID(ctx, coursesdb.GetBuyerAccountByIDParams{
		TenantID: toPgUUID(p.TenantID),
		ID:       toPgUUID(p.BuyerID),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return checkoutPlan{}, errors.New("payments: حساب کاربری خریدار یافت نشد")
		}
		return checkoutPlan{}, err
	}
	if buyer.Status != "active" {
		return checkoutPlan{}, errors.New("payments: حساب کاربری شما مسدود شده است")
	}

	// 3. Validate course
	course, err := s.courseQueries.GetCourseByID(ctx, coursesdb.GetCourseByIDParams{
		TenantID: toPgUUID(p.TenantID),
		ID:       toPgUUID(p.CourseID),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return checkoutPlan{}, errors.New("payments: دوره آموزشی یافت نشد")
		}
		return checkoutPlan{}, err
	}
	if course.Status != "published" {
		return checkoutPlan{}, errors.New("payments: دوره مورد نظر در وضعیت انتشار قرار ندارد")
	}
	if course.PriceRials <= 0 {
		return checkoutPlan{}, errors.New("payments: مبلغ دوره نامعتبر است")
	}

	if existing != nil {
		return s.planFromExistingAttempt(ctx, p.TenantID, existing, nil)
	}

	// 4. Check if buyer already holds an active entitlement for this course
	_, err = s.courseQueries.GetActiveCourseEntitlement(ctx, coursesdb.GetActiveCourseEntitlementParams{
		TenantID: toPgUUID(p.TenantID),
		BuyerID:  toPgUUID(p.BuyerID),
		CourseID: toPgUUID(p.CourseID),
	})
	if err == nil {
		return checkoutPlan{}, ErrCourseAlreadyEntitled
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return checkoutPlan{}, err
	}

	provider, binding, err := s.resolveInitiateMerchant(ctx, p.TenantID)
	if err != nil {
		return checkoutPlan{}, err
	}
	// 5. Create Purchase record (snapshots course title and price in Rials)
	purchase, err := s.queries.CreatePurchase(ctx, paymentsdb.CreatePurchaseParams{
		TenantID:      toPgUUID(p.TenantID),
		ItemType:      "course",
		ItemID:        course.ID,
		AmountRials:   course.PriceRials,
		TitleSnapshot: course.Title,
		Status:        "pending",
	})
	if err != nil {
		return checkoutPlan{}, err
	}

	// 6. Create pending Course Entitlement record linked to purchase
	_, err = s.courseQueries.CreateCourseEntitlement(ctx, coursesdb.CreateCourseEntitlementParams{
		TenantID:            toPgUUID(p.TenantID),
		BuyerID:             toPgUUID(p.BuyerID),
		CourseID:            course.ID,
		PurchaseID:          purchase.ID,
		Status:              "pending",
		CourseTitleSnapshot: course.Title,
		PriceRialsSnapshot:  course.PriceRials,
		GrantedAt:           pgtype.Timestamptz{Valid: false},
	})
	if err != nil {
		return checkoutPlan{}, err
	}

	// 7. Persist durable local initiation and idempotency owner BEFORE outbound gateway I/O.
	attempt, err := s.queries.CreatePaymentAttempt(ctx, paymentsdb.CreatePaymentAttemptParams{
		TenantID:        toPgUUID(p.TenantID),
		PurchaseID:      purchase.ID,
		Provider:        provider.Name(),
		Authority:       pgtype.Text{Valid: false},
		AmountRials:     purchase.AmountRials,
		Status:          "initiating",
		IdempotencyKey:  idempotencyKey,
		MerchantBinding: pgtype.Text{String: binding, Valid: binding != ""},
	})
	if err != nil {
		return checkoutPlan{}, err
	}

	expires := now.Add(15 * time.Minute)
	return checkoutPlan{purchase: purchase, attempt: attempt, expires: &expires, provider: provider, binding: binding, request: PaymentRequest{
		ClientReference: fromPgUUID(attempt.ID).String(),
		AmountRials:     purchase.AmountRials,
		Description:     "خرید دوره: " + purchase.TitleSnapshot,
		CallbackURL:     callbackURL,
	}}, nil
}

type checkoutPlan struct {
	purchase  paymentsdb.Purchase
	attempt   paymentsdb.PaymentAttempt
	request   PaymentRequest
	expires   *time.Time
	provider  PaymentProvider
	binding   string
	replay    *InitiatePaymentResult
	correlate bool
}

type existingCheckoutAttempt struct {
	attempt  paymentsdb.PaymentAttempt
	purchase paymentsdb.Purchase
}

func (s *Service) WithCheckoutStore(store db.TenantTransactor) *Service {
	s.checkoutStore = store
	return s
}

func (s *Service) withCheckoutTx(ctx context.Context, tenantID uuid.UUID, work func(*Service) error) error {
	if s.checkoutStore == nil {
		return work(s)
	}
	if id, ok := tenantctx.ID(ctx); !ok || id != tenantID {
		return db.ErrNoTenant
	}
	return s.checkoutStore.WithTenantTx(ctx, func(tx pgx.Tx, _ uuid.UUID) error {
		scoped := NewService(paymentsdb.New(tx), s.provider, workshopsdb.New(tx), coursesdb.New(tx)).WithMerchantResolver(s.merchantResolver)
		scoped.beforeCallbackCommitHook = s.beforeCallbackCommitHook
		return work(scoped)
	})
}

func (s *Service) prepareCheckout(ctx context.Context, tenantID uuid.UUID, prepare func(*Service) (checkoutPlan, error)) (checkoutPlan, error) {
	var plan checkoutPlan
	err := s.withCheckoutTx(ctx, tenantID, func(scoped *Service) error {
		var err error
		plan, err = prepare(scoped)
		return err
	})
	return plan, err
}

var ErrCheckoutKeyConflict = errors.New("payments: checkout key belongs to a different request")

func (s *Service) lookupCheckoutAttempt(ctx context.Context, tenantID uuid.UUID, key string, owns func(paymentsdb.Purchase) (bool, error)) (*existingCheckoutAttempt, error) {
	tenant := toPgUUID(tenantID)
	attempt, err := s.queries.GetPaymentAttemptByIdempotencyKey(ctx, paymentsdb.GetPaymentAttemptByIdempotencyKeyParams{TenantID: tenant, IdempotencyKey: key})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	purchase, err := s.queries.GetPurchaseByID(ctx, paymentsdb.GetPurchaseByIDParams{TenantID: tenant, ID: attempt.PurchaseID})
	if err != nil {
		return nil, err
	}
	allowed, err := owns(purchase)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && !allowed) {
		return nil, ErrCheckoutKeyConflict
	}
	if err != nil {
		return nil, err
	}
	return &existingCheckoutAttempt{attempt: attempt, purchase: purchase}, nil
}

func paymentResultFromAttempt(attempt paymentsdb.PaymentAttempt, purchase paymentsdb.Purchase, expires *time.Time) *InitiatePaymentResult {
	authority := ""
	if attempt.Authority.Valid {
		authority = attempt.Authority.String
	}
	paymentURL := "https://payment.zarinpal.com/pg/StartPay/" + authority
	if attempt.Provider == "mock" {
		paymentURL = "https://test-pay.example.com/mock-gateway?authority=" + authority
	}
	return &InitiatePaymentResult{
		PaymentAttemptID: fromPgUUID(attempt.ID),
		PurchaseID:       fromPgUUID(purchase.ID),
		Authority:        authority,
		PaymentURL:       paymentURL,
		AmountRials:      purchase.AmountRials,
		Status:           attempt.Status,
		ExpiresAt:        expires,
	}
}

func (s *Service) planFromExistingAttempt(ctx context.Context, tenantID uuid.UUID, existing *existingCheckoutAttempt, expires *time.Time) (checkoutPlan, error) {
	att := existing.attempt
	switch att.Status {
	case "verified":
		return checkoutPlan{}, ErrPaymentAlreadyVerified
	case "initiated":
		if !att.Authority.Valid || strings.TrimSpace(att.Authority.String) == "" {
			return checkoutPlan{}, ErrInitiationUncertain
		}
		return checkoutPlan{replay: paymentResultFromAttempt(att, existing.purchase, expires)}, nil
	case "failed":
		return checkoutPlan{}, ErrPreviousAttemptFailed
	case "initiating", "initiation_uncertain":
		provider, err := s.resolveVerifyProvider(ctx, tenantID, att)
		if err != nil {
			return checkoutPlan{}, err
		}
		if corrProv, ok := SupportsInitiationCorrelation(provider); ok {
			return checkoutPlan{
				purchase:  existing.purchase,
				attempt:   att,
				expires:   expires,
				provider:  corrProv,
				correlate: true,
			}, nil
		}
		return checkoutPlan{}, ErrInitiationUncertain
	default:
		return checkoutPlan{}, ErrInitiationUncertain
	}
}

func (s *Service) submitCheckout(ctx context.Context, tenantID uuid.UUID, _ string, plan checkoutPlan) (*InitiatePaymentResult, error) {
	if plan.replay != nil {
		return plan.replay, nil
	}
	if plan.correlate {
		return s.recoverCorrelatedInitiation(ctx, tenantID, plan)
	}
	if s.beforeGatewayRequestHook != nil {
		if err := s.beforeGatewayRequestHook(); err != nil {
			return nil, fmt.Errorf("%w: %v", ErrInitiationUncertain, err)
		}
	}

	// Pre-I/O initiation owner is already committed. Run external request outside DB locks.
	response, reqErr := plan.provider.RequestPayment(ctx, plan.request)
	if reqErr != nil {
		if errors.Is(reqErr, ErrGatewayRejected) {
			writeErr := s.withCheckoutTx(ctx, tenantID, func(scoped *Service) error {
				if _, err := scoped.queries.MarkPaymentAttemptInitiationFailed(ctx, paymentsdb.MarkPaymentAttemptInitiationFailedParams{
					TenantID:     toPgUUID(tenantID),
					ID:           plan.attempt.ID,
					ErrorMessage: pgtype.Text{String: reqErr.Error(), Valid: true},
				}); err != nil {
					return err
				}
				if plan.purchase.ItemType == "course" {
					_, err := scoped.queries.UpdatePurchaseStatus(ctx, paymentsdb.UpdatePurchaseStatusParams{
						TenantID: toPgUUID(tenantID), ID: plan.purchase.ID, Status: "failed",
					})
					return err
				}
				return nil
			})
			return nil, errors.Join(reqErr, writeErr)
		}

		// Timeout, network error, or ambiguous gateway failure: retain visible reviewable uncertainty.
		_ = s.withCheckoutTx(ctx, tenantID, func(scoped *Service) error {
			_, _ = scoped.queries.MarkPaymentAttemptInitiationUncertain(ctx, paymentsdb.MarkPaymentAttemptInitiationUncertainParams{
				TenantID:     toPgUUID(tenantID),
				ID:           plan.attempt.ID,
				ErrorMessage: pgtype.Text{String: reqErr.Error(), Valid: true},
			})
			return nil
		})
		return nil, fmt.Errorf("%w: %w", ErrInitiationUncertain, reqErr)
	}

	if s.beforeCompleteAttemptHook != nil {
		if err := s.beforeCompleteAttemptHook(); err != nil {
			return nil, fmt.Errorf("%w: %v", ErrInitiationUncertain, err)
		}
	}

	var updated paymentsdb.PaymentAttempt
	persistErr := s.withCheckoutTx(ctx, tenantID, func(scoped *Service) error {
		var err error
		updated, err = scoped.queries.CompletePaymentAttemptInitiation(ctx, paymentsdb.CompletePaymentAttemptInitiationParams{
			TenantID:  toPgUUID(tenantID),
			ID:        plan.attempt.ID,
			Authority: response.Authority,
		})
		return err
	})
	if persistErr != nil {
		// Guard tripped or DB write interrupted: do not lose the durable pre-I/O attempt or silently duplicate.
		return nil, fmt.Errorf("%w: %v", ErrInitiationUncertain, persistErr)
	}

	return &InitiatePaymentResult{
		PaymentAttemptID: fromPgUUID(updated.ID),
		PurchaseID:       fromPgUUID(plan.purchase.ID),
		Authority:        response.Authority,
		PaymentURL:       response.PaymentURL,
		AmountRials:      plan.purchase.AmountRials,
		Status:           updated.Status,
		ExpiresAt:        plan.expires,
	}, nil
}

func (s *Service) recoverCorrelatedInitiation(ctx context.Context, tenantID uuid.UUID, plan checkoutPlan) (*InitiatePaymentResult, error) {
	corrProv, ok := SupportsInitiationCorrelation(plan.provider)
	if !ok {
		return nil, ErrInitiationUncertain
	}
	clientRef := fromPgUUID(plan.attempt.ID).String()
	resp, corrErr := corrProv.CorrelateInitiation(ctx, clientRef, plan.purchase.AmountRials)
	if corrErr != nil {
		if errors.Is(corrErr, ErrGatewayAttemptNotCreated) {
			_ = s.withCheckoutTx(ctx, tenantID, func(scoped *Service) error {
				_, _ = scoped.queries.MarkPaymentAttemptInitiationFailed(ctx, paymentsdb.MarkPaymentAttemptInitiationFailedParams{
					TenantID:     toPgUUID(tenantID),
					ID:           plan.attempt.ID,
					ErrorMessage: pgtype.Text{String: corrErr.Error(), Valid: true},
				})
				return nil
			})
			return nil, ErrGatewayAttemptNotCreated
		}
		_ = s.withCheckoutTx(ctx, tenantID, func(scoped *Service) error {
			_, _ = scoped.queries.MarkPaymentAttemptInitiationUncertain(ctx, paymentsdb.MarkPaymentAttemptInitiationUncertainParams{
				TenantID:     toPgUUID(tenantID),
				ID:           plan.attempt.ID,
				ErrorMessage: pgtype.Text{String: corrErr.Error(), Valid: true},
			})
			return nil
		})
		return nil, fmt.Errorf("%w: %w", ErrInitiationUncertain, corrErr)
	}

	var updated paymentsdb.PaymentAttempt
	persistErr := s.withCheckoutTx(ctx, tenantID, func(scoped *Service) error {
		var err error
		updated, err = scoped.queries.CompletePaymentAttemptInitiation(ctx, paymentsdb.CompletePaymentAttemptInitiationParams{
			TenantID:  toPgUUID(tenantID),
			ID:        plan.attempt.ID,
			Authority: resp.Authority,
		})
		return err
	})
	if persistErr != nil {
		return nil, fmt.Errorf("%w: %v", ErrInitiationUncertain, persistErr)
	}
	res := paymentResultFromAttempt(updated, plan.purchase, plan.expires)
	res.PaymentURL = resp.PaymentURL
	return res, nil
}
