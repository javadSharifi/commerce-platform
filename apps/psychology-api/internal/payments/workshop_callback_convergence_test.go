package payments_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"psychology/api/internal/payments"
	"psychology/api/internal/payments/paymentsdb"
	"psychology/api/internal/workshops/workshopsdb"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

func TestWorkshopCallback_PostRefundAndPostConfirmReplayPreserveState(t *testing.T) {
	ctx := context.Background()
	tenantID := uuid.New()
	wsID := uuid.New()
	regID := uuid.New()
	ownerID := uuid.New()
	now := time.Now()

	payMock := newMockPaymentsQuerier()
	wsMock := newMockWorkshopQuerier()
	prov := payments.NewMockPaymentProvider()
	svc := payments.NewService(payMock, prov, wsMock)

	wsMock.workshops[wsID.String()] = workshopsdb.Workshop{
		ID: toPgUUID(wsID), TenantID: toPgUUID(tenantID), Title: "کارگاه بازپرداخت", PriceRials: 300000, Status: "published",
	}
	// Expired hold so verified payment transitions to refund_required.
	wsMock.registrations[regID.String()] = workshopsdb.WorkshopRegistration{
		ID: toPgUUID(regID), TenantID: toPgUUID(tenantID), WorkshopID: toPgUUID(wsID),
		GuestName: "مریم", GuestPhone: "09123331122", Status: "pending_payment",
		ExpiresAt: pgtype.Timestamptz{Time: now.Add(-2 * time.Minute), Valid: true},
	}

	// Simulate initiated attempt on a hold that subsequently expired before payment returned.
	pur, _ := payMock.CreatePurchase(ctx, paymentsdb.CreatePurchaseParams{
		TenantID: toPgUUID(tenantID), ItemType: "workshop", ItemID: toPgUUID(wsID),
		AmountRials: 300000, TitleSnapshot: "کارگاه بازپرداخت", Status: "pending",
	})
	_, _ = wsMock.UpdateRegistrationStatus(ctx, workshopsdb.UpdateRegistrationStatusParams{
		TenantID: toPgUUID(tenantID), ID: toPgUUID(regID), Status: "pending_payment", PurchaseID: pur.ID,
	})
	att, _ := payMock.CreatePaymentAttempt(ctx, paymentsdb.CreatePaymentAttemptParams{
		TenantID: toPgUUID(tenantID), PurchaseID: pur.ID, Provider: "mock",
		Authority: pgtype.Text{String: "AUTH_REFUND_REPLAY", Valid: true}, AmountRials: 300000,
		Status: "initiated", IdempotencyKey: "k-refund-replay",
	})
	_ = att

	cb1, err := svc.HandleCallbackAndVerify(ctx, tenantID, "AUTH_REFUND_REPLAY", "OK", now)
	if err != nil || cb1.Status != "refund_required" {
		t.Fatalf("expected refund_required on late payment, got res=%+v err=%v", cb1, err)
	}

	// Owner records manual refund.
	if _, err := svc.RecordRefund(ctx, payments.RecordRefundParams{
		TenantID: tenantID, PurchaseID: uuid.Must(uuid.FromBytes(pur.ID.Bytes[:])),
		ReferenceNumber: "BANK-REF-1001", Reason: "بازپرداخت ثبت‌نام منقضی",
		AmountRials: 300000, RegisteredBy: ownerID, Now: now,
	}); err != nil {
		t.Fatalf("RecordRefund failed: %v", err)
	}

	verifyCallsBefore := len(prov.VerifyCalls)
	cbReplay, err := svc.HandleCallbackAndVerify(ctx, tenantID, "AUTH_REFUND_REPLAY", "OK", now.Add(time.Minute))
	if err != nil {
		t.Fatalf("post-refund replay failed: %v", err)
	}
	if cbReplay.Status != "refunded" || cbReplay.RefID != cb1.RefID {
		t.Fatalf("expected post-refund callback replay to preserve status='refunded' and RefID, got %+v", cbReplay)
	}
	if len(prov.VerifyCalls) != verifyCallsBefore {
		t.Fatal("post-refund replay must not call gateway verify again")
	}
}

func TestWorkshopCallback_ClearedExpiryAndWriteErrorPropagation(t *testing.T) {
	ctx := context.Background()
	tenantID := uuid.New()
	wsID := uuid.New()
	regID := uuid.New()
	now := time.Now()

	payMock := newMockPaymentsQuerier()
	wsMock := newMockWorkshopQuerier()
	prov := payments.NewMockPaymentProvider()
	svc := payments.NewService(payMock, prov, wsMock)

	wsMock.workshops[wsID.String()] = workshopsdb.Workshop{
		ID: toPgUUID(wsID), TenantID: toPgUUID(tenantID), Title: "کارگاه پایدار", PriceRials: 250000, Status: "published",
	}
	wsMock.registrations[regID.String()] = workshopsdb.WorkshopRegistration{
		ID: toPgUUID(regID), TenantID: toPgUUID(tenantID), WorkshopID: toPgUUID(wsID),
		GuestName: "آرش", GuestPhone: "09124445566", Status: "pending_payment",
		ExpiresAt: pgtype.Timestamptz{Time: now.Add(15 * time.Minute), Valid: true},
	}

	initRes, err := svc.InitiateWorkshopPayment(ctx, payments.InitiateWorkshopPaymentParams{
		TenantID: tenantID, RegistrationID: regID, IdempotencyKey: "k-ws-write-err",
		CallbackURL: "https://clinic.ir/callbacks/payments/zarinpal", Now: now,
	})
	if err != nil {
		t.Fatalf("initiate failed: %v", err)
	}

	for _, stage := range []string{"after_registration", "after_purchase", "after_attempt"} {
		svc.SetCallbackCommitHook(func(s string) error {
			if s == stage {
				return errors.New("injected write error at " + stage)
			}
			return nil
		})
		if _, err := svc.HandleCallbackAndVerify(ctx, tenantID, initRes.Authority, "OK", now.Add(time.Minute)); err == nil {
			t.Fatalf("expected error from injected hook at %s", stage)
		}
	}

	// Reset registration/purchase/attempt back to clean pre-commit state (live Postgres TX does this automatically via rollback).
	svc.SetCallbackCommitHook(nil)
	reg := wsMock.registrations[regID.String()]
	reg.Status = "pending_payment"
	reg.ExpiresAt = pgtype.Timestamptz{Time: now.Add(15 * time.Minute), Valid: true}
	wsMock.registrations[regID.String()] = reg
	pur := payMock.purchases[initRes.PurchaseID.String()]
	pur.Status = "pending"
	payMock.purchases[initRes.PurchaseID.String()] = pur
	att := payMock.paymentAttempts[initRes.PaymentAttemptID.String()]
	att.Status = "initiated"
	att.GatewayRefID = pgtype.Text{}
	payMock.paymentAttempts[initRes.PaymentAttemptID.String()] = att

	finalRes, err := svc.HandleCallbackAndVerify(ctx, tenantID, initRes.Authority, "OK", now.Add(time.Minute))
	if err != nil || finalRes.Status != "confirmed" {
		t.Fatalf("expected clean confirmation on retry, got res=%+v err=%v", finalRes, err)
	}
	if wsMock.registrations[regID.String()].ExpiresAt.Valid {
		t.Fatal("confirmed registration must clear expires_at")
	}
}
