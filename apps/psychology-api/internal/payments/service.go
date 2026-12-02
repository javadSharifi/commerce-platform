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
	"psychology/api/internal/workshops/workshopsdb"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

type Querier interface {
	CreatePurchase(ctx context.Context, arg paymentsdb.CreatePurchaseParams) (paymentsdb.Purchase, error)
	GetPurchaseByID(ctx context.Context, arg paymentsdb.GetPurchaseByIDParams) (paymentsdb.Purchase, error)
	GetPurchaseByIDForUpdate(ctx context.Context, arg paymentsdb.GetPurchaseByIDForUpdateParams) (paymentsdb.Purchase, error)
	UpdatePurchaseStatus(ctx context.Context, arg paymentsdb.UpdatePurchaseStatusParams) (paymentsdb.Purchase, error)
	MarkPurchaseRefunded(ctx context.Context, arg paymentsdb.MarkPurchaseRefundedParams) (paymentsdb.Purchase, error)
	ListPurchases(ctx context.Context, arg paymentsdb.ListPurchasesParams) ([]paymentsdb.Purchase, error)
	CreatePaymentAttempt(ctx context.Context, arg paymentsdb.CreatePaymentAttemptParams) (paymentsdb.PaymentAttempt, error)
	GetPaymentAttemptByAuthority(ctx context.Context, arg paymentsdb.GetPaymentAttemptByAuthorityParams) (paymentsdb.PaymentAttempt, error)
	GetPaymentAttemptByID(ctx context.Context, arg paymentsdb.GetPaymentAttemptByIDParams) (paymentsdb.PaymentAttempt, error)
	GetPaymentAttemptByIDForUpdate(ctx context.Context, arg paymentsdb.GetPaymentAttemptByIDForUpdateParams) (paymentsdb.PaymentAttempt, error)
	GetPaymentAttemptByIdempotencyKey(ctx context.Context, arg paymentsdb.GetPaymentAttemptByIdempotencyKeyParams) (paymentsdb.PaymentAttempt, error)
	CompletePaymentAttemptInitiation(ctx context.Context, arg paymentsdb.CompletePaymentAttemptInitiationParams) (paymentsdb.PaymentAttempt, error)
	MarkPaymentAttemptInitiationUncertain(ctx context.Context, arg paymentsdb.MarkPaymentAttemptInitiationUncertainParams) (paymentsdb.PaymentAttempt, error)
	MarkPaymentAttemptInitiationFailed(ctx context.Context, arg paymentsdb.MarkPaymentAttemptInitiationFailedParams) (paymentsdb.PaymentAttempt, error)
	UpdatePaymentAttemptStatus(ctx context.Context, arg paymentsdb.UpdatePaymentAttemptStatusParams) (paymentsdb.PaymentAttempt, error)
	GetActivePaymentAttemptByPurchase(ctx context.Context, arg paymentsdb.GetActivePaymentAttemptByPurchaseParams) (paymentsdb.PaymentAttempt, error)
	GetVerifiedPaymentAttemptByPurchase(ctx context.Context, arg paymentsdb.GetVerifiedPaymentAttemptByPurchaseParams) (paymentsdb.PaymentAttempt, error)
	ListStalePaymentAttempts(ctx context.Context, arg paymentsdb.ListStalePaymentAttemptsParams) ([]paymentsdb.PaymentAttempt, error)
	ListPaymentAttemptsByPurchase(ctx context.Context, arg paymentsdb.ListPaymentAttemptsByPurchaseParams) ([]paymentsdb.PaymentAttempt, error)
	CreateRefund(ctx context.Context, arg paymentsdb.CreateRefundParams) (paymentsdb.Refund, error)
	GetRefundByReference(ctx context.Context, arg paymentsdb.GetRefundByReferenceParams) (paymentsdb.Refund, error)
	ListRefundsByPurchase(ctx context.Context, arg paymentsdb.ListRefundsByPurchaseParams) ([]paymentsdb.Refund, error)
}

type WorkshopQuerier interface {
	GetRegistrationByID(ctx context.Context, arg workshopsdb.GetRegistrationByIDParams) (workshopsdb.WorkshopRegistration, error)
	GetRegistrationByIDForUpdate(ctx context.Context, arg workshopsdb.GetRegistrationByIDForUpdateParams) (workshopsdb.WorkshopRegistration, error)
	GetRegistrationByPurchaseID(ctx context.Context, arg workshopsdb.GetRegistrationByPurchaseIDParams) (workshopsdb.WorkshopRegistration, error)
	GetRegistrationByPurchaseIDForUpdate(ctx context.Context, arg workshopsdb.GetRegistrationByPurchaseIDForUpdateParams) (workshopsdb.WorkshopRegistration, error)
	GetWorkshopByID(ctx context.Context, arg workshopsdb.GetWorkshopByIDParams) (workshopsdb.Workshop, error)
	GetWorkshopByIDForUpdate(ctx context.Context, arg workshopsdb.GetWorkshopByIDForUpdateParams) (workshopsdb.Workshop, error)
	UpdateRegistrationStatus(ctx context.Context, arg workshopsdb.UpdateRegistrationStatusParams) (workshopsdb.WorkshopRegistration, error)
	ExpirePendingRegistrations(ctx context.Context) (int64, error)
}

type CoursePaymentQuerier interface {
	GetCourseByID(ctx context.Context, arg coursesdb.GetCourseByIDParams) (coursesdb.Course, error)
	GetCourseByIDForUpdate(ctx context.Context, arg coursesdb.GetCourseByIDForUpdateParams) (coursesdb.Course, error)
	GetCourseBySlug(ctx context.Context, arg coursesdb.GetCourseBySlugParams) (coursesdb.Course, error)
	GetActiveCourseEntitlement(ctx context.Context, arg coursesdb.GetActiveCourseEntitlementParams) (coursesdb.CourseEntitlement, error)
	GetCourseEntitlementByPurchaseID(ctx context.Context, arg coursesdb.GetCourseEntitlementByPurchaseIDParams) (coursesdb.CourseEntitlement, error)
	GetCourseEntitlementByPurchaseIDForUpdate(ctx context.Context, arg coursesdb.GetCourseEntitlementByPurchaseIDForUpdateParams) (coursesdb.CourseEntitlement, error)
	CreateCourseEntitlement(ctx context.Context, arg coursesdb.CreateCourseEntitlementParams) (coursesdb.CourseEntitlement, error)
	ActivateCourseEntitlement(ctx context.Context, arg coursesdb.ActivateCourseEntitlementParams) (coursesdb.CourseEntitlement, error)
	RevokeCourseEntitlementByPurchaseID(ctx context.Context, arg coursesdb.RevokeCourseEntitlementByPurchaseIDParams) (coursesdb.CourseEntitlement, error)
	GetBuyerAccountByID(ctx context.Context, arg coursesdb.GetBuyerAccountByIDParams) (coursesdb.BuyerAccount, error)
}

type Service struct {
	checkoutStore             db.TenantTransactor
	queries                   Querier
	provider                  PaymentProvider
	merchantResolver          MerchantResolver
	workshopQueries           WorkshopQuerier
	courseQueries             CoursePaymentQuerier
	beforeGatewayRequestHook  func() error
	beforeCompleteAttemptHook func() error
	beforeCallbackCommitHook  func(stage string) error
}

func NewService(q Querier, provider PaymentProvider, wq WorkshopQuerier, cq ...CoursePaymentQuerier) *Service {
	s := &Service{
		queries:         q,
		provider:        provider,
		workshopQueries: wq,
	}
	if len(cq) > 0 {
		s.courseQueries = cq[0]
	}
	return s
}

func (s *Service) WithMerchantResolver(mr MerchantResolver) *Service {
	s.merchantResolver = mr
	return s
}

func (s *Service) HasPaymentSupport() bool {
	return s.provider != nil || s.merchantResolver != nil
}

func (s *Service) HasMerchant(ctx context.Context, tenantID uuid.UUID) bool {
	_, _, err := s.resolveInitiateMerchant(ctx, tenantID)
	return err == nil
}

func (s *Service) resolveInitiateMerchant(ctx context.Context, tenantID uuid.UUID) (PaymentProvider, string, error) {
	if s.merchantResolver != nil {
		return s.merchantResolver.ResolveForInitiate(ctx, tenantID)
	}
	if s.provider == nil {
		return nil, "", ErrMerchantUnavailable
	}
	return s.provider, ComputeMerchantBinding(tenantID, s.provider.Name(), "default"), nil
}

func (s *Service) resolveVerifyProvider(ctx context.Context, tenantID uuid.UUID, attempt paymentsdb.PaymentAttempt) (PaymentProvider, error) {
	binding := ""
	if attempt.MerchantBinding.Valid {
		binding = strings.TrimSpace(attempt.MerchantBinding.String)
	}
	if s.merchantResolver != nil {
		if binding == "" {
			return nil, ErrLegacyMerchantBindingMissing
		}
		return s.merchantResolver.ResolveForVerify(ctx, tenantID, attempt.Provider, binding)
	}
	if s.provider == nil {
		return nil, ErrMerchantUnavailable
	}
	if s.merchantResolver == nil && s.provider.Name() == "mock" && binding == "" {
		// Mock unit fixtures may insert attempts directly (even labeled "zarinpal") without Initiate*.
		return s.provider, nil
	}
	if attempt.Provider != "" && attempt.Provider != s.provider.Name() {
		return nil, ErrMerchantBindingMismatch
	}
	if binding == "" {
		return nil, ErrLegacyMerchantBindingMissing
	}
	expected := ComputeMerchantBinding(tenantID, s.provider.Name(), "default")
	if binding != expected {
		return nil, ErrMerchantBindingMismatch
	}
	return s.provider, nil
}

func (s *Service) SetCourseQueries(cq CoursePaymentQuerier) {
	s.courseQueries = cq
}

func toPgUUID(u uuid.UUID) pgtype.UUID {
	return pgtype.UUID{Bytes: u, Valid: true}
}

func fromPgUUID(p pgtype.UUID) uuid.UUID {
	var u uuid.UUID
	copy(u[:], p.Bytes[:])
	return u
}

func toPgTimestamptz(t time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: t, Valid: !t.IsZero()}
}

type InitiateWorkshopPaymentParams struct {
	TenantID       uuid.UUID
	RegistrationID uuid.UUID
	IdempotencyKey string
	CallbackURL    string
	Now            time.Time
}

type InitiatePaymentResult struct {
	PaymentAttemptID uuid.UUID  `json:"payment_attempt_id"`
	PurchaseID       uuid.UUID  `json:"purchase_id"`
	Authority        string     `json:"authority"`
	PaymentURL       string     `json:"payment_url"`
	AmountRials      int64      `json:"amount_rials"`
	Status           string     `json:"status"`
	ExpiresAt        *time.Time `json:"expires_at,omitempty"`
}

// InitiateWorkshopPayment initiates a payment for a workshop registration hold.
// Network calls to the payment gateway are strictly kept outside any database transactions.
type CallbackResult struct {
	Status         string    `json:"status"` // "confirmed", "refund_required", "failed"
	RegistrationID uuid.UUID `json:"registration_id,omitempty"`
	WorkshopID     uuid.UUID `json:"workshop_id,omitempty"`
	CourseID       uuid.UUID `json:"course_id,omitempty"`
	PurchaseID     uuid.UUID `json:"purchase_id"`
	AmountRials    int64     `json:"amount_rials"`
	RefID          string    `json:"ref_id,omitempty"`
	TrackingCode   string    `json:"tracking_code,omitempty"`
}

type callbackPlan struct {
	earlyResult    *CallbackResult
	attempt        paymentsdb.PaymentAttempt
	purchase       paymentsdb.Purchase
	purchaseID     uuid.UUID
	isCourse       bool
	courseID       uuid.UUID
	regID          uuid.UUID
	wsID           uuid.UUID
	userCanceled   bool
	amountMismatch bool
	verifyProvider PaymentProvider
}

func (p callbackPlan) baseResult(status string) *CallbackResult {
	res := &CallbackResult{
		Status:      status,
		PurchaseID:  p.purchaseID,
		AmountRials: p.attempt.AmountRials,
	}
	if p.isCourse {
		res.CourseID = p.courseID
	} else {
		res.RegistrationID = p.regID
		res.WorkshopID = p.wsID
	}
	return res
}

func terminalStatusFromPurchase(p paymentsdb.Purchase) string {
	switch p.Status {
	case "refund_required", "refunded":
		return p.Status
	default:
		return "confirmed"
	}
}

func (p callbackPlan) verifiedResultFrom(attempt paymentsdb.PaymentAttempt, purchase paymentsdb.Purchase) *CallbackResult {
	refID := ""
	if attempt.GatewayRefID.Valid {
		refID = attempt.GatewayRefID.String
	}
	res := p.baseResult(terminalStatusFromPurchase(purchase))
	res.RefID = refID
	res.TrackingCode = refID
	return res
}

// HandleCallbackAndVerify processes the payment gateway return callback.
// Network calls to verify the payment are executed outside database transactions.
// Result reconciliation follows strict lock hierarchy: Workshop -> Registration -> Purchase -> PaymentAttempt.
func (s *Service) HandleCallbackAndVerify(ctx context.Context, tenantID uuid.UUID, authority, statusParam string, now time.Time) (*CallbackResult, error) {
	if tenantID == uuid.Nil {
		return nil, errors.New("payments: tenant_id cannot be nil")
	}
	authority = strings.TrimSpace(authority)
	if authority == "" {
		return nil, ErrInvalidAuthority
	}

	if now.IsZero() {
		now = time.Now()
	}

	var plan callbackPlan
	if err := s.withCheckoutTx(ctx, tenantID, func(scoped *Service) error {
		var err error
		plan, err = scoped.prepareCallbackVerification(ctx, tenantID, authority, statusParam)
		return err
	}); err != nil {
		return nil, err
	}
	if plan.earlyResult != nil {
		return plan.earlyResult, nil
	}
	if plan.userCanceled {
		var cancelRes *CallbackResult
		if err := s.withCheckoutTx(ctx, tenantID, func(scoped *Service) error {
			var err error
			cancelRes, err = scoped.failCallbackUnderLock(ctx, tenantID, plan, "canceled by user on payment gateway")
			return err
		}); err != nil {
			return nil, err
		}
		return cancelRes, nil
	}
	if plan.amountMismatch {
		var mismatchErr error
		if err := s.withCheckoutTx(ctx, tenantID, func(scoped *Service) error {
			mismatchErr = scoped.markMismatchUnderLock(ctx, tenantID, plan)
			return nil
		}); err != nil {
			return nil, err
		}
		return nil, mismatchErr
	}

	// EXTERNAL NETWORK CALL OUTSIDE DATABASE TRANSACTION:
	// Verify with the bound tenant merchant and stored amount before acquiring write locks.
	verifyResp, verifyErr := plan.verifyProvider.VerifyPayment(ctx, VerifyRequest{
		Authority:   authority,
		AmountRials: plan.attempt.AmountRials,
	})
	if verifyErr != nil && (errors.Is(verifyErr, ErrGatewayTimeout) || errors.Is(verifyErr, ErrGatewayUnavailable)) {
		// Transient network/gateway error: do NOT mark as failed, return error for retry
		return nil, verifyErr
	}

	var finalRes *CallbackResult
	if err := s.withCheckoutTx(ctx, tenantID, func(scoped *Service) error {
		var err error
		if verifyErr != nil {
			finalRes, err = scoped.failCallbackUnderLock(ctx, tenantID, plan, verifyErr.Error())
			return err
		}
		if plan.isCourse {
			finalRes, err = scoped.reconcileCourseCallback(ctx, tenantID, plan, verifyResp.RefID, now)
			return err
		}
		finalRes, err = scoped.reconcileWorkshopCallback(ctx, tenantID, plan, verifyResp.RefID, now)
		return err
	}); err != nil {
		return nil, err
	}
	return finalRes, nil
}

// ResolveRegistrationIDByAuthority finds the workshop registration ID associated with an authority.
func (s *Service) ResolveRegistrationIDByAuthority(ctx context.Context, tenantID uuid.UUID, authority string) (uuid.UUID, error) {
	authority = strings.TrimSpace(authority)
	if authority == "" {
		return uuid.Nil, ErrInvalidAuthority
	}
	var regID uuid.UUID
	err := s.withCheckoutTx(ctx, tenantID, func(scoped *Service) error {
		if scoped.queries == nil || scoped.workshopQueries == nil {
			return errors.New("payments: queriers not initialized")
		}
		attempt, err := scoped.queries.GetPaymentAttemptByAuthority(ctx, paymentsdb.GetPaymentAttemptByAuthorityParams{
			TenantID:  toPgUUID(tenantID),
			Authority: authority,
		})
		if err != nil {
			return err
		}
		purchase, err := scoped.queries.GetPurchaseByID(ctx, paymentsdb.GetPurchaseByIDParams{
			TenantID: toPgUUID(tenantID),
			ID:       attempt.PurchaseID,
		})
		if err != nil {
			return err
		}
		if purchase.ItemType != "workshop" {
			return nil
		}
		reg, err := scoped.workshopQueries.GetRegistrationByPurchaseID(ctx, workshopsdb.GetRegistrationByPurchaseIDParams{
			TenantID:   toPgUUID(tenantID),
			PurchaseID: attempt.PurchaseID,
		})
		if err != nil {
			return err
		}
		regID = fromPgUUID(reg.ID)
		return nil
	})
	if err != nil {
		return uuid.Nil, err
	}
	return regID, nil
}

func (s *Service) prepareCallbackVerification(ctx context.Context, tenantID uuid.UUID, authority, statusParam string) (callbackPlan, error) {
	// 1. Fetch payment attempt by Authority in the current Tenant
	attempt, err := s.queries.GetPaymentAttemptByAuthority(ctx, paymentsdb.GetPaymentAttemptByAuthorityParams{
		TenantID:  toPgUUID(tenantID),
		Authority: authority,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return callbackPlan{}, ErrPaymentAttemptNotFound
		}
		return callbackPlan{}, err
	}

	purchaseID := fromPgUUID(attempt.PurchaseID)
	purchase, err := s.queries.GetPurchaseByID(ctx, paymentsdb.GetPurchaseByIDParams{
		TenantID: toPgUUID(tenantID),
		ID:       attempt.PurchaseID,
	})
	if err != nil {
		return callbackPlan{}, err
	}

	plan := callbackPlan{
		attempt:    attempt,
		purchase:   purchase,
		purchaseID: purchaseID,
		isCourse:   purchase.ItemType == "course",
	}
	if plan.isCourse {
		if s.courseQueries == nil {
			return callbackPlan{}, errors.New("payments: course querier not initialized")
		}
		plan.courseID = fromPgUUID(purchase.ItemID)
	} else {
		reg, err := s.workshopQueries.GetRegistrationByPurchaseID(ctx, workshopsdb.GetRegistrationByPurchaseIDParams{
			TenantID:   toPgUUID(tenantID),
			PurchaseID: attempt.PurchaseID,
		})
		if err != nil {
			return callbackPlan{}, err
		}
		plan.regID = fromPgUUID(reg.ID)
		plan.wsID = fromPgUUID(reg.WorkshopID)
	}

	// 2. Idempotency Check: if callback is retried on an already verified/refunded/failed attempt
	if attempt.Status == "verified" {
		plan.earlyResult = plan.verifiedResultFrom(attempt, purchase)
		return plan, nil
	}
	if attempt.Status == "failed" {
		plan.earlyResult = plan.baseResult("failed")
		return plan, nil
	}
	if attempt.Status == "initiating" || attempt.Status == "initiation_uncertain" {
		return callbackPlan{}, ErrInitiationUncertain
	}

	// 3. User canceled on gateway (Status != "OK") -> handled atomically under write lock
	if strings.ToUpper(strings.TrimSpace(statusParam)) != "OK" {
		plan.userCanceled = true
		return plan, nil
	}

	// 4. Mismatch check -> persisted atomically under write lock
	if attempt.AmountRials != purchase.AmountRials {
		plan.amountMismatch = true
		return plan, nil
	}

	verifyProvider, err := s.resolveVerifyProvider(ctx, tenantID, attempt)
	if err != nil {
		return callbackPlan{}, err
	}
	plan.verifyProvider = verifyProvider
	return plan, nil
}

func (s *Service) lockCallbackEntitiesForWorkshop(ctx context.Context, tenantID uuid.UUID, plan callbackPlan) (workshopsdb.Workshop, workshopsdb.WorkshopRegistration, paymentsdb.Purchase, paymentsdb.PaymentAttempt, error) {
	// Approved Lock order: Workshop -> Registration -> Purchase -> PaymentAttempt
	ws, err := s.workshopQueries.GetWorkshopByIDForUpdate(ctx, workshopsdb.GetWorkshopByIDForUpdateParams{
		TenantID: toPgUUID(tenantID),
		ID:       toPgUUID(plan.wsID),
	})
	if err != nil {
		return workshopsdb.Workshop{}, workshopsdb.WorkshopRegistration{}, paymentsdb.Purchase{}, paymentsdb.PaymentAttempt{}, err
	}

	lockedReg, err := s.workshopQueries.GetRegistrationByPurchaseIDForUpdate(ctx, workshopsdb.GetRegistrationByPurchaseIDForUpdateParams{
		TenantID:   toPgUUID(tenantID),
		PurchaseID: plan.attempt.PurchaseID,
	})
	if err != nil {
		return workshopsdb.Workshop{}, workshopsdb.WorkshopRegistration{}, paymentsdb.Purchase{}, paymentsdb.PaymentAttempt{}, err
	}

	lockedPurchase, err := s.queries.GetPurchaseByIDForUpdate(ctx, paymentsdb.GetPurchaseByIDForUpdateParams{
		TenantID: toPgUUID(tenantID),
		ID:       plan.attempt.PurchaseID,
	})
	if err != nil {
		return workshopsdb.Workshop{}, workshopsdb.WorkshopRegistration{}, paymentsdb.Purchase{}, paymentsdb.PaymentAttempt{}, err
	}

	lockedAttempt, err := s.queries.GetPaymentAttemptByIDForUpdate(ctx, paymentsdb.GetPaymentAttemptByIDForUpdateParams{
		TenantID: toPgUUID(tenantID),
		ID:       plan.attempt.ID,
	})
	if err != nil {
		return workshopsdb.Workshop{}, workshopsdb.WorkshopRegistration{}, paymentsdb.Purchase{}, paymentsdb.PaymentAttempt{}, err
	}
	return ws, lockedReg, lockedPurchase, lockedAttempt, nil
}

func (s *Service) lockCallbackEntitiesForCourse(ctx context.Context, tenantID uuid.UUID, plan callbackPlan) (coursesdb.Course, bool, coursesdb.CourseEntitlement, paymentsdb.Purchase, paymentsdb.PaymentAttempt, error) {
	// Strict Lock order: Course -> Entitlement -> Purchase -> PaymentAttempt
	courseDeleted := false
	lockedCourse, err := s.courseQueries.GetCourseByIDForUpdate(ctx, coursesdb.GetCourseByIDForUpdateParams{
		TenantID: toPgUUID(tenantID),
		ID:       plan.purchase.ItemID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			courseDeleted = true
		} else {
			return coursesdb.Course{}, false, coursesdb.CourseEntitlement{}, paymentsdb.Purchase{}, paymentsdb.PaymentAttempt{}, err
		}
	}

	ent, err := s.courseQueries.GetCourseEntitlementByPurchaseIDForUpdate(ctx, coursesdb.GetCourseEntitlementByPurchaseIDForUpdateParams{
		TenantID:   toPgUUID(tenantID),
		PurchaseID: plan.attempt.PurchaseID,
	})
	if err != nil {
		return coursesdb.Course{}, false, coursesdb.CourseEntitlement{}, paymentsdb.Purchase{}, paymentsdb.PaymentAttempt{}, err
	}

	lockedPurchase, err := s.queries.GetPurchaseByIDForUpdate(ctx, paymentsdb.GetPurchaseByIDForUpdateParams{
		TenantID: toPgUUID(tenantID),
		ID:       plan.attempt.PurchaseID,
	})
	if err != nil {
		return coursesdb.Course{}, false, coursesdb.CourseEntitlement{}, paymentsdb.Purchase{}, paymentsdb.PaymentAttempt{}, err
	}

	lockedAttempt, err := s.queries.GetPaymentAttemptByIDForUpdate(ctx, paymentsdb.GetPaymentAttemptByIDForUpdateParams{
		TenantID: toPgUUID(tenantID),
		ID:       plan.attempt.ID,
	})
	if err != nil {
		return coursesdb.Course{}, false, coursesdb.CourseEntitlement{}, paymentsdb.Purchase{}, paymentsdb.PaymentAttempt{}, err
	}
	return lockedCourse, courseDeleted, ent, lockedPurchase, lockedAttempt, nil
}

func (s *Service) lockCallbackAttemptAndPurchase(ctx context.Context, tenantID uuid.UUID, plan callbackPlan) (paymentsdb.Purchase, paymentsdb.PaymentAttempt, error) {
	if !plan.isCourse {
		_, _, pur, att, err := s.lockCallbackEntitiesForWorkshop(ctx, tenantID, plan)
		return pur, att, err
	}
	_, _, _, pur, att, err := s.lockCallbackEntitiesForCourse(ctx, tenantID, plan)
	return pur, att, err
}

func (s *Service) markMismatchUnderLock(ctx context.Context, tenantID uuid.UUID, plan callbackPlan) error {
	lockedPurchase, lockedAttempt, err := s.lockCallbackAttemptAndPurchase(ctx, tenantID, plan)
	if err != nil {
		return err
	}
	if lockedAttempt.Status == "verified" {
		return nil
	}
	if lockedAttempt.AmountRials == lockedPurchase.AmountRials {
		return nil
	}
	if lockedAttempt.Status != "failed" {
		if _, err := s.queries.UpdatePaymentAttemptStatus(ctx, paymentsdb.UpdatePaymentAttemptStatusParams{
			TenantID:     toPgUUID(tenantID),
			ID:           lockedAttempt.ID,
			Status:       "failed",
			ErrorMessage: pgtype.Text{String: "amount mismatch between attempt and purchase", Valid: true},
		}); err != nil {
			return err
		}
	}
	return ErrAmountMismatch
}

func (s *Service) failCallbackUnderLock(ctx context.Context, tenantID uuid.UUID, plan callbackPlan, errMsg string) (*CallbackResult, error) {
	lockedPurchase, lockedAttempt, err := s.lockCallbackAttemptAndPurchase(ctx, tenantID, plan)
	if err != nil {
		return nil, err
	}
	// Never overwrite a concurrent verified or refunded outcome.
	if lockedAttempt.Status == "verified" {
		return plan.verifiedResultFrom(lockedAttempt, lockedPurchase), nil
	}
	if lockedAttempt.Status == "failed" {
		return plan.baseResult("failed"), nil
	}
	if _, err := s.queries.UpdatePaymentAttemptStatus(ctx, paymentsdb.UpdatePaymentAttemptStatusParams{
		TenantID:     toPgUUID(tenantID),
		ID:           lockedAttempt.ID,
		Status:       "failed",
		ErrorMessage: pgtype.Text{String: errMsg, Valid: true},
	}); err != nil {
		return nil, err
	}
	if _, err := s.queries.UpdatePurchaseStatus(ctx, paymentsdb.UpdatePurchaseStatusParams{
		TenantID: toPgUUID(tenantID),
		ID:       lockedPurchase.ID,
		Status:   "failed",
	}); err != nil {
		return nil, err
	}
	return plan.baseResult("failed"), nil
}

func (s *Service) reconcileWorkshopCallback(ctx context.Context, tenantID uuid.UUID, plan callbackPlan, refID string, now time.Time) (*CallbackResult, error) {
	// Strict Lock order: Workshop -> Registration -> Purchase -> PaymentAttempt
	ws, lockedReg, lockedPurchase, lockedAttempt, err := s.lockCallbackEntitiesForWorkshop(ctx, tenantID, plan)
	if err != nil {
		return nil, err
	}

	// Re-check terminal state under locks to converge concurrent callbacks onto a single outcome.
	if lockedAttempt.Status == "verified" {
		return plan.verifiedResultFrom(lockedAttempt, lockedPurchase), nil
	}
	if lockedAttempt.Status == "failed" {
		return plan.baseResult("failed"), nil
	}
	if lockedAttempt.AmountRials != lockedPurchase.AmountRials {
		if _, err := s.queries.UpdatePaymentAttemptStatus(ctx, paymentsdb.UpdatePaymentAttemptStatusParams{
			TenantID:     toPgUUID(tenantID),
			ID:           lockedAttempt.ID,
			Status:       "failed",
			ErrorMessage: pgtype.Text{String: "amount mismatch between attempt and purchase", Valid: true},
		}); err != nil {
			return nil, err
		}
		return nil, ErrAmountMismatch
	}

	isWorkshopActive := ws.Status == "published"
	isHoldActive := lockedReg.Status == "pending_payment" && lockedReg.ExpiresAt.Valid && lockedReg.ExpiresAt.Time.After(now)

	if isWorkshopActive && isHoldActive {
		if _, err = s.workshopQueries.UpdateRegistrationStatus(ctx, workshopsdb.UpdateRegistrationStatusParams{
			TenantID:   toPgUUID(tenantID),
			ID:         lockedReg.ID,
			Status:     "confirmed",
			PurchaseID: lockedPurchase.ID,
		}); err != nil {
			return nil, err
		}
		if s.beforeCallbackCommitHook != nil {
			if err := s.beforeCallbackCommitHook("after_registration"); err != nil {
				return nil, err
			}
		}

		if _, err = s.queries.UpdatePurchaseStatus(ctx, paymentsdb.UpdatePurchaseStatusParams{
			TenantID: toPgUUID(tenantID),
			ID:       lockedPurchase.ID,
			Status:   "completed",
		}); err != nil {
			return nil, err
		}
		if s.beforeCallbackCommitHook != nil {
			if err := s.beforeCallbackCommitHook("after_purchase"); err != nil {
				return nil, err
			}
		}

		if _, err = s.queries.UpdatePaymentAttemptStatus(ctx, paymentsdb.UpdatePaymentAttemptStatusParams{
			TenantID:     toPgUUID(tenantID),
			ID:           lockedAttempt.ID,
			Status:       "verified",
			GatewayRefID: pgtype.Text{String: refID, Valid: true},
			TrackingCode: pgtype.Text{String: refID, Valid: true},
		}); err != nil {
			return nil, err
		}
		if s.beforeCallbackCommitHook != nil {
			if err := s.beforeCallbackCommitHook("after_attempt"); err != nil {
				return nil, err
			}
		}

		res := plan.baseResult("confirmed")
		res.RefID = refID
		res.TrackingCode = refID
		return res, nil
	}

	// Genuine late payment (hold expired) or cancelled registration/workshop: transition to refund_required without taking a seat.
	if lockedReg.Status == "pending_payment" {
		if _, err = s.workshopQueries.UpdateRegistrationStatus(ctx, workshopsdb.UpdateRegistrationStatusParams{
			TenantID:   toPgUUID(tenantID),
			ID:         lockedReg.ID,
			Status:     "expired",
			PurchaseID: lockedPurchase.ID,
		}); err != nil {
			return nil, err
		}
	}
	if s.beforeCallbackCommitHook != nil {
		if err := s.beforeCallbackCommitHook("after_registration"); err != nil {
			return nil, err
		}
	}

	if _, err = s.queries.UpdatePurchaseStatus(ctx, paymentsdb.UpdatePurchaseStatusParams{
		TenantID: toPgUUID(tenantID),
		ID:       lockedPurchase.ID,
		Status:   "refund_required",
	}); err != nil {
		return nil, err
	}
	if s.beforeCallbackCommitHook != nil {
		if err := s.beforeCallbackCommitHook("after_purchase"); err != nil {
			return nil, err
		}
	}

	if _, err = s.queries.UpdatePaymentAttemptStatus(ctx, paymentsdb.UpdatePaymentAttemptStatusParams{
		TenantID:     toPgUUID(tenantID),
		ID:           lockedAttempt.ID,
		Status:       "verified",
		GatewayRefID: pgtype.Text{String: refID, Valid: true},
		TrackingCode: pgtype.Text{String: refID, Valid: true},
	}); err != nil {
		return nil, err
	}
	if s.beforeCallbackCommitHook != nil {
		if err := s.beforeCallbackCommitHook("after_attempt"); err != nil {
			return nil, err
		}
	}

	res := plan.baseResult("refund_required")
	res.RefID = refID
	res.TrackingCode = refID
	return res, nil
}

func (s *Service) reconcileCourseCallback(ctx context.Context, tenantID uuid.UUID, plan callbackPlan, refID string, now time.Time) (*CallbackResult, error) {
	// Strict Lock order: Course -> Entitlement -> Purchase -> PaymentAttempt
	lockedCourse, courseDeleted, ent, lockedPurchase, lockedAttempt, err := s.lockCallbackEntitiesForCourse(ctx, tenantID, plan)
	if err != nil {
		return nil, err
	}

	// Re-check terminal state under locks to converge concurrent callbacks onto a single outcome.
	if lockedAttempt.Status == "verified" {
		return plan.verifiedResultFrom(lockedAttempt, lockedPurchase), nil
	}
	if lockedAttempt.Status == "failed" {
		return plan.baseResult("failed"), nil
	}
	if lockedAttempt.AmountRials != lockedPurchase.AmountRials {
		if _, err := s.queries.UpdatePaymentAttemptStatus(ctx, paymentsdb.UpdatePaymentAttemptStatusParams{
			TenantID:     toPgUUID(tenantID),
			ID:           lockedAttempt.ID,
			Status:       "failed",
			ErrorMessage: pgtype.Text{String: "amount mismatch between attempt and purchase", Valid: true},
		}); err != nil {
			return nil, err
		}
		return nil, ErrAmountMismatch
	}

	existingActive, err := s.courseQueries.GetActiveCourseEntitlement(ctx, coursesdb.GetActiveCourseEntitlementParams{
		TenantID: toPgUUID(tenantID),
		BuyerID:  ent.BuyerID,
		CourseID: ent.CourseID,
	})
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	hasDuplicateActive := (err == nil && fromPgUUID(existingActive.ID) != fromPgUUID(ent.ID))
	isCourseActive := !courseDeleted && lockedCourse.Status == "published"

	if isCourseActive && !hasDuplicateActive && ent.Status == "pending" {
		if _, err = s.courseQueries.ActivateCourseEntitlement(ctx, coursesdb.ActivateCourseEntitlementParams{
			TenantID:  toPgUUID(tenantID),
			ID:        ent.ID,
			GrantedAt: toPgTimestamptz(now),
		}); err != nil {
			return nil, err
		}
		if s.beforeCallbackCommitHook != nil {
			if err := s.beforeCallbackCommitHook("after_entitlement"); err != nil {
				return nil, err
			}
		}

		if _, err = s.queries.UpdatePurchaseStatus(ctx, paymentsdb.UpdatePurchaseStatusParams{
			TenantID: toPgUUID(tenantID),
			ID:       lockedPurchase.ID,
			Status:   "completed",
		}); err != nil {
			return nil, err
		}
		if s.beforeCallbackCommitHook != nil {
			if err := s.beforeCallbackCommitHook("after_purchase"); err != nil {
				return nil, err
			}
		}

		if _, err = s.queries.UpdatePaymentAttemptStatus(ctx, paymentsdb.UpdatePaymentAttemptStatusParams{
			TenantID:     toPgUUID(tenantID),
			ID:           lockedAttempt.ID,
			Status:       "verified",
			GatewayRefID: pgtype.Text{String: refID, Valid: true},
			TrackingCode: pgtype.Text{String: refID, Valid: true},
		}); err != nil {
			return nil, err
		}
		if s.beforeCallbackCommitHook != nil {
			if err := s.beforeCallbackCommitHook("after_attempt"); err != nil {
				return nil, err
			}
		}

		res := plan.baseResult("confirmed")
		res.RefID = refID
		res.TrackingCode = refID
		return res, nil
	}

	if _, err = s.queries.UpdatePurchaseStatus(ctx, paymentsdb.UpdatePurchaseStatusParams{
		TenantID: toPgUUID(tenantID),
		ID:       lockedPurchase.ID,
		Status:   "refund_required",
	}); err != nil {
		return nil, err
	}
	if s.beforeCallbackCommitHook != nil {
		if err := s.beforeCallbackCommitHook("after_purchase"); err != nil {
			return nil, err
		}
	}

	if _, err = s.queries.UpdatePaymentAttemptStatus(ctx, paymentsdb.UpdatePaymentAttemptStatusParams{
		TenantID:     toPgUUID(tenantID),
		ID:           lockedAttempt.ID,
		Status:       "verified",
		GatewayRefID: pgtype.Text{String: refID, Valid: true},
		TrackingCode: pgtype.Text{String: refID, Valid: true},
	}); err != nil {
		return nil, err
	}
	if s.beforeCallbackCommitHook != nil {
		if err := s.beforeCallbackCommitHook("after_attempt"); err != nil {
			return nil, err
		}
	}

	res := plan.baseResult("refund_required")
	res.RefID = refID
	res.TrackingCode = refID
	return res, nil
}

type ReconcileStalePaymentsParams struct {
	TenantID  uuid.UUID
	OlderThan time.Duration
	Limit     int32
	Now       time.Time
}

type ReconcileResult struct {
	ProcessedCount       int `json:"processed_count"`
	ConfirmedCount       int `json:"confirmed_count"`
	RefundRequired       int `json:"refund_required_count"`
	FailedCount          int `json:"failed_count"`
	TransientError       int `json:"transient_error_count"`
	UncertainReviewCount int `json:"uncertain_review_count"`
}

type ResolveUncertainInitiationParams struct {
	TenantID   uuid.UUID
	AttemptID  uuid.UUID
	ResolvedBy uuid.UUID
	Evidence   string
}

// ResolveUncertainInitiation marks an 'initiating' or 'initiation_uncertain' attempt as failed
// after operator verification with external gateway evidence, unlocking subsequent payment attempts.
func (s *Service) ResolveUncertainInitiation(ctx context.Context, p ResolveUncertainInitiationParams) error {
	if p.TenantID == uuid.Nil || p.AttemptID == uuid.Nil || p.ResolvedBy == uuid.Nil {
		return errors.New("payments: tenant_id, attempt_id, and resolved_by are required")
	}
	evidence := strings.TrimSpace(p.Evidence)
	if len(evidence) < 5 {
		return ErrEvidenceRequired
	}
	return s.withCheckoutTx(ctx, p.TenantID, func(scoped *Service) error {
		_, err := scoped.queries.MarkPaymentAttemptInitiationFailed(ctx, paymentsdb.MarkPaymentAttemptInitiationFailedParams{
			TenantID:     toPgUUID(p.TenantID),
			ID:           toPgUUID(p.AttemptID),
			ErrorMessage: pgtype.Text{String: fmt.Sprintf("resolved_by=%s: %s", p.ResolvedBy.String(), evidence), Valid: true},
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrPaymentAttemptNotFound
		}
		return err
	})
}

// ReconcileStalePayments processes un-reconciled initiated payment attempts in bounded PostgreSQL batches.
// Crash recovery: Any remaining un-reconciled attempts are safely picked up on the next cycle or restart.
func (s *Service) ReconcileStalePayments(ctx context.Context, p ReconcileStalePaymentsParams) (*ReconcileResult, error) {
	if p.TenantID == uuid.Nil {
		return nil, errors.New("payments: tenant_id cannot be nil")
	}
	now := p.Now
	if now.IsZero() {
		now = time.Now()
	}
	olderThan := p.OlderThan
	if olderThan <= 0 {
		olderThan = 15 * time.Minute
	}
	limit := p.Limit
	if limit <= 0 {
		limit = 50
	}

	// 1. Fetch stale attempts inside tenant transaction (outside external Verify/Correlate calls)
	cutoff := now.Add(-olderThan)
	var staleAttempts []paymentsdb.PaymentAttempt
	if err := s.withCheckoutTx(ctx, p.TenantID, func(scoped *Service) error {
		var err error
		staleAttempts, err = scoped.queries.ListStalePaymentAttempts(ctx, paymentsdb.ListStalePaymentAttemptsParams{
			TenantID:  toPgUUID(p.TenantID),
			CreatedAt: toPgTimestamptz(cutoff),
			Limit:     limit,
		})
		return err
	}); err != nil {
		return nil, err
	}

	res := &ReconcileResult{
		ProcessedCount: len(staleAttempts),
	}

	for _, att := range staleAttempts {
		if ctx.Err() != nil {
			return res, ctx.Err()
		}
		if att.Status == "initiating" || !att.Authority.Valid || strings.TrimSpace(att.Authority.String) == "" {
			recovered, handled := s.reconcileInterruptedInitiation(ctx, p.TenantID, att, res)
			if !handled {
				continue
			}
			att = recovered
		}

		// Reconcile via HandleCallbackAndVerify
		cbRes, err := s.HandleCallbackAndVerify(ctx, p.TenantID, att.Authority.String, "OK", now)
		if err != nil {
			if errors.Is(err, ErrGatewayTimeout) || errors.Is(err, ErrGatewayUnavailable) ||
				errors.Is(err, ErrMerchantUnavailable) || errors.Is(err, ErrLegacyMerchantBindingMissing) || errors.Is(err, ErrMerchantBindingMismatch) {
				// Transient outage, unconfigured merchant, or unbound legacy row: preserve attempt state without guessing ownership
				res.TransientError++
				continue
			}
			// Mismatch or non-retryable error: fail the attempt
			_ = s.withCheckoutTx(ctx, p.TenantID, func(scoped *Service) error {
				_, _ = scoped.queries.UpdatePaymentAttemptStatus(ctx, paymentsdb.UpdatePaymentAttemptStatusParams{
					TenantID:     att.TenantID,
					ID:           att.ID,
					Status:       "failed",
					ErrorMessage: pgtype.Text{String: err.Error(), Valid: true},
				})
				return nil
			})
			res.FailedCount++
			continue
		}

		switch cbRes.Status {
		case "confirmed":
			res.ConfirmedCount++
		case "refund_required":
			res.RefundRequired++
		default:
			res.FailedCount++
		}
	}

	return res, nil
}

func (s *Service) reconcileInterruptedInitiation(ctx context.Context, tenantID uuid.UUID, att paymentsdb.PaymentAttempt, res *ReconcileResult) (paymentsdb.PaymentAttempt, bool) {
	provider, err := s.resolveVerifyProvider(ctx, tenantID, att)
	if err != nil {
		res.TransientError++
		return att, false
	}
	corrProv, ok := SupportsInitiationCorrelation(provider)
	if !ok {
		_ = s.withCheckoutTx(ctx, tenantID, func(scoped *Service) error {
			_, _ = scoped.queries.MarkPaymentAttemptInitiationUncertain(ctx, paymentsdb.MarkPaymentAttemptInitiationUncertainParams{
				TenantID:     att.TenantID,
				ID:           att.ID,
				ErrorMessage: pgtype.Text{String: "initiation interrupted before gateway authority persisted; review required", Valid: true},
			})
			return nil
		})
		res.UncertainReviewCount++
		res.TransientError++
		return att, false
	}

	resp, corrErr := corrProv.CorrelateInitiation(ctx, fromPgUUID(att.ID).String(), att.AmountRials)
	if corrErr != nil {
		if errors.Is(corrErr, ErrGatewayAttemptNotCreated) {
			_ = s.withCheckoutTx(ctx, tenantID, func(scoped *Service) error {
				_, _ = scoped.queries.MarkPaymentAttemptInitiationFailed(ctx, paymentsdb.MarkPaymentAttemptInitiationFailedParams{
					TenantID:     att.TenantID,
					ID:           att.ID,
					ErrorMessage: pgtype.Text{String: corrErr.Error(), Valid: true},
				})
				return nil
			})
			res.FailedCount++
			return att, false
		}
		res.TransientError++
		return att, false
	}

	var updated paymentsdb.PaymentAttempt
	err = s.withCheckoutTx(ctx, tenantID, func(scoped *Service) error {
		var uErr error
		updated, uErr = scoped.queries.CompletePaymentAttemptInitiation(ctx, paymentsdb.CompletePaymentAttemptInitiationParams{
			TenantID:  att.TenantID,
			ID:        att.ID,
			Authority: resp.Authority,
		})
		return uErr
	})
	if err != nil {
		res.TransientError++
		return att, false
	}
	return updated, true
}

type AdminPurchaseItem struct {
	ID            uuid.UUID `json:"id"`
	ItemType      string    `json:"item_type"`
	ItemID        uuid.UUID `json:"item_id"`
	TitleSnapshot string    `json:"title_snapshot"`
	AmountRials   int64     `json:"amount_rials"`
	Status        string    `json:"status"`
	TrackingCode  *string   `json:"tracking_code,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
}

func (s *Service) ListAdminPurchases(ctx context.Context, tenantID uuid.UUID, statusFilter *string) ([]AdminPurchaseItem, error) {
	if tenantID == uuid.Nil {
		return nil, errors.New("payments: tenant_id cannot be nil")
	}

	var statusParam pgtype.Text
	if statusFilter != nil && *statusFilter != "" {
		statusParam = pgtype.Text{String: *statusFilter, Valid: true}
	}

	var res []AdminPurchaseItem
	if err := s.withCheckoutTx(ctx, tenantID, func(scoped *Service) error {
		rows, err := scoped.queries.ListPurchases(ctx, paymentsdb.ListPurchasesParams{
			TenantID: toPgUUID(tenantID),
			Status:   statusParam,
		})
		if err != nil {
			return err
		}

		res = make([]AdminPurchaseItem, 0, len(rows))
		for _, r := range rows {
			var tracking *string
			attempts, err := scoped.queries.ListPaymentAttemptsByPurchase(ctx, paymentsdb.ListPaymentAttemptsByPurchaseParams{
				TenantID:   r.TenantID,
				PurchaseID: r.ID,
			})
			if err == nil && len(attempts) > 0 {
				for _, att := range attempts {
					if att.TrackingCode.Valid && att.TrackingCode.String != "" {
						code := att.TrackingCode.String
						tracking = &code
						break
					}
				}
			}

			res = append(res, AdminPurchaseItem{
				ID:            fromPgUUID(r.ID),
				ItemType:      r.ItemType,
				ItemID:        fromPgUUID(r.ItemID),
				TitleSnapshot: r.TitleSnapshot,
				AmountRials:   r.AmountRials,
				Status:        r.Status,
				TrackingCode:  tracking,
				CreatedAt:     r.CreatedAt.Time,
			})
		}
		return nil
	}); err != nil {
		return nil, err
	}
	return res, nil
}

type RecordRefundParams struct {
	TenantID        uuid.UUID
	PurchaseID      uuid.UUID
	ReferenceNumber string
	Reason          string
	AmountRials     int64
	RegisteredBy    uuid.UUID
	Now             time.Time
}

type RefundResponse struct {
	RefundID        uuid.UUID `json:"refund_id"`
	PurchaseID      uuid.UUID `json:"purchase_id"`
	ReferenceNumber string    `json:"reference_number"`
	AmountRials     int64     `json:"amount_rials"`
	RegisteredAt    time.Time `json:"registered_at"`
}

// RecordRefund records a manual refund performed by the clinic owner for a refund_required purchase.
// Idempotency: "ثبت دوبارهٔ همان مرجع اثر تازه ندارد."
func (s *Service) RecordRefund(ctx context.Context, p RecordRefundParams) (*RefundResponse, error) {
	if p.TenantID == uuid.Nil {
		return nil, errors.New("payments: tenant_id cannot be nil")
	}
	if p.PurchaseID == uuid.Nil {
		return nil, errors.New("payments: purchase_id cannot be nil")
	}
	if p.RegisteredBy == uuid.Nil {
		return nil, errors.New("payments: registered_by cannot be nil")
	}
	refNum := strings.TrimSpace(p.ReferenceNumber)
	if len(refNum) < 3 {
		return nil, errors.New("payments: reference_number must be at least 3 characters")
	}
	reason := strings.TrimSpace(p.Reason)
	if reason == "" {
		return nil, errors.New("payments: reason cannot be empty")
	}
	if p.AmountRials <= 0 {
		return nil, ErrInvalidAmount
	}

	now := p.Now
	if now.IsZero() {
		now = time.Now()
	}

	var res *RefundResponse
	if err := s.withCheckoutTx(ctx, p.TenantID, func(scoped *Service) error {
		// 1. Lock purchase
		purchase, err := scoped.queries.GetPurchaseByIDForUpdate(ctx, paymentsdb.GetPurchaseByIDForUpdateParams{
			TenantID: toPgUUID(p.TenantID),
			ID:       toPgUUID(p.PurchaseID),
		})
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrPurchaseNotFound
			}
			return err
		}

		// 2. Check if already refunded (idempotent replay validates reference + amount ownership)
		if purchase.Status == "refunded" {
			existingRefund, err := scoped.queries.GetRefundByReference(ctx, paymentsdb.GetRefundByReferenceParams{
				TenantID:        toPgUUID(p.TenantID),
				ReferenceNumber: refNum,
			})
			if err == nil {
				if fromPgUUID(existingRefund.PurchaseID) == p.PurchaseID {
					if p.AmountRials != existingRefund.AmountRials {
						return ErrAmountMismatch
					}
					res = &RefundResponse{
						RefundID:        fromPgUUID(existingRefund.ID),
						PurchaseID:      fromPgUUID(existingRefund.PurchaseID),
						ReferenceNumber: existingRefund.ReferenceNumber,
						AmountRials:     existingRefund.AmountRials,
						RegisteredAt:    existingRefund.RegisteredAt.Time,
					}
					return nil
				}
				return ErrDuplicateRefundReference
			}
			if !errors.Is(err, pgx.ErrNoRows) {
				return err
			}
			return ErrPurchaseAlreadyRefunded
		}

		if purchase.ItemType == "course" {
			if purchase.Status != "refund_required" && purchase.Status != "completed" {
				return ErrInvalidPurchaseStatusForRefund
			}
			if scoped.courseQueries == nil {
				return errors.New("payments: course querier not initialized")
			}
		} else {
			if purchase.Status != "refund_required" {
				return ErrInvalidPurchaseStatusForRefund
			}
		}

		if p.AmountRials != purchase.AmountRials {
			return ErrAmountMismatch
		}

		// 3. Check reference number uniqueness across tenant
		existingRef, err := scoped.queries.GetRefundByReference(ctx, paymentsdb.GetRefundByReferenceParams{
			TenantID:        toPgUUID(p.TenantID),
			ReferenceNumber: refNum,
		})
		if err == nil {
			_ = existingRef
			return ErrDuplicateRefundReference
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}

		// 4. If course purchase, lock linked entitlement before mutating so refund + revoke commit together.
		var linkedEnt coursesdb.CourseEntitlement
		var hasLinkedEnt bool
		if purchase.ItemType == "course" {
			linkedEnt, err = scoped.courseQueries.GetCourseEntitlementByPurchaseIDForUpdate(ctx, coursesdb.GetCourseEntitlementByPurchaseIDForUpdateParams{
				TenantID:   toPgUUID(p.TenantID),
				PurchaseID: purchase.ID,
			})
			if err == nil {
				hasLinkedEnt = true
			} else if !errors.Is(err, pgx.ErrNoRows) {
				return err
			}
		}

		// 5. Find verified payment attempt for reference link
		var paymentAttemptID pgtype.UUID
		att, err := scoped.queries.GetVerifiedPaymentAttemptByPurchase(ctx, paymentsdb.GetVerifiedPaymentAttemptByPurchaseParams{
			TenantID:   toPgUUID(p.TenantID),
			PurchaseID: purchase.ID,
		})
		if err == nil {
			paymentAttemptID = att.ID
		}

		// 6. Create refund record (concurrent duplicate reference violates refunds_tenant_reference_uq -> 23505)
		refund, err := scoped.queries.CreateRefund(ctx, paymentsdb.CreateRefundParams{
			TenantID:         toPgUUID(p.TenantID),
			PurchaseID:       purchase.ID,
			PaymentAttemptID: paymentAttemptID,
			AmountRials:      p.AmountRials,
			Reason:           reason,
			ReferenceNumber:  refNum,
			RegisteredBy:     toPgUUID(p.RegisteredBy),
		})
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				return ErrDuplicateRefundReference
			}
			return err
		}

		// 7. Guarded transition of purchase status to 'refunded'
		if _, err = scoped.queries.MarkPurchaseRefunded(ctx, paymentsdb.MarkPurchaseRefundedParams{
			TenantID: toPgUUID(p.TenantID),
			ID:       purchase.ID,
		}); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrInvalidPurchaseStatusForRefund
			}
			return err
		}

		// 8. If course purchase: revoke ONLY the linked entitlement atomically in this same transaction
		if purchase.ItemType == "course" && hasLinkedEnt && linkedEnt.Status != "revoked" {
			if _, err = scoped.courseQueries.RevokeCourseEntitlementByPurchaseID(ctx, coursesdb.RevokeCourseEntitlementByPurchaseIDParams{
				TenantID:         toPgUUID(p.TenantID),
				PurchaseID:       purchase.ID,
				RevokedAt:        toPgTimestamptz(now),
				RevocationReason: pgtype.Text{String: reason, Valid: true},
			}); err != nil {
				return err
			}
			if scoped.beforeCallbackCommitHook != nil {
				if err := scoped.beforeCallbackCommitHook("after_refund_revoke"); err != nil {
					return err
				}
			}
		}

		res = &RefundResponse{
			RefundID:        fromPgUUID(refund.ID),
			PurchaseID:      fromPgUUID(refund.PurchaseID),
			ReferenceNumber: refund.ReferenceNumber,
			AmountRials:     refund.AmountRials,
			RegisteredAt:    refund.RegisteredAt.Time,
		}
		return nil
	}); err != nil {
		return nil, err
	}
	return res, nil
}
