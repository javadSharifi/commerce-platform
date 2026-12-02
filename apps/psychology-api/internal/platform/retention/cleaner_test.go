package retention

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"sort"
	"strings"
	"testing"
	"time"

	"psychology/api/internal/platform/retention/retentiondb"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

type mockRegistration struct {
	ID              uuid.UUID
	TenantID        uuid.UUID
	WorkshopID      uuid.UUID
	GuestName       string
	GuestPhone      string
	GuestLookupHash string
	Status          string
	PurchaseID      *uuid.UUID
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type mockWorkshop struct {
	ID         uuid.UUID
	TenantID   uuid.UUID
	EndsAt     time.Time
	PriceRials int64
}

type mockPurchase struct {
	ID            uuid.UUID
	TenantID      uuid.UUID
	AmountRials   int64
	TitleSnapshot string
	Status        string
}

type mockAppointment struct {
	ID              uuid.UUID
	TenantID        uuid.UUID
	SlotID          uuid.UUID
	GuestName       string
	GuestPhone      string
	GuestLookupHash string
	Notes           string
	Status          string
	CancelledAt     *time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type mockSlot struct {
	ID       uuid.UUID
	TenantID uuid.UUID
	StartsAt time.Time
}

type mockOTP struct {
	ID         uuid.UUID
	TenantID   uuid.UUID
	ExpiresAt  time.Time
	ConsumedAt *time.Time
	CreatedAt  time.Time
}

type mockSession struct {
	ID        uuid.UUID
	TenantID  uuid.UUID
	ExpiresAt time.Time
	CreatedAt time.Time
}

type inMemoryRetentionDB struct {
	tenants       []uuid.UUID
	registrations map[uuid.UUID]mockRegistration
	workshops     map[uuid.UUID]mockWorkshop
	purchases     map[uuid.UUID]mockPurchase
	appointments  map[uuid.UUID]mockAppointment
	slots         map[uuid.UUID]mockSlot
	otps          map[uuid.UUID]mockOTP
	sessions      map[uuid.UUID]mockSession
	failTenant    uuid.UUID
	failErr       error
}

func newInMemoryRetentionDB(tenants ...uuid.UUID) *inMemoryRetentionDB {
	sorted := append([]uuid.UUID(nil), tenants...)
	sort.Slice(sorted, func(i, j int) bool {
		return bytes.Compare(sorted[i][:], sorted[j][:]) < 0
	})
	return &inMemoryRetentionDB{
		tenants:       sorted,
		registrations: make(map[uuid.UUID]mockRegistration),
		workshops:     make(map[uuid.UUID]mockWorkshop),
		purchases:     make(map[uuid.UUID]mockPurchase),
		appointments:  make(map[uuid.UUID]mockAppointment),
		slots:         make(map[uuid.UUID]mockSlot),
		otps:          make(map[uuid.UUID]mockOTP),
		sessions:      make(map[uuid.UUID]mockSession),
	}
}

func toPgUUID(id uuid.UUID) pgtype.UUID {
	return pgtype.UUID{Bytes: id, Valid: true}
}

func (m *inMemoryRetentionDB) ListTenantIDsForRetention(_ context.Context, arg retentiondb.ListTenantIDsForRetentionParams) ([]pgtype.UUID, error) {
	after := uuid.UUID(arg.AfterID.Bytes)
	var out []pgtype.UUID
	for _, tid := range m.tenants {
		if bytes.Compare(tid[:], after[:]) <= 0 {
			continue
		}
		out = append(out, toPgUUID(tid))
		if int32(len(out)) >= arg.BatchLimit {
			break
		}
	}
	return out, nil
}

func (m *inMemoryRetentionDB) eligibleRegistrations(tenantID uuid.UUID, cutoff time.Time) []uuid.UUID {
	var ids []uuid.UUID
	for id, r := range m.registrations {
		if r.TenantID != tenantID {
			continue
		}
		w, ok := m.workshops[r.WorkshopID]
		if !ok || w.TenantID != r.TenantID {
			continue
		}
		if !w.EndsAt.Before(cutoff) && !(r.Status == "cancelled" && r.UpdatedAt.Before(cutoff)) {
			continue
		}
		if r.GuestPhone == "" && r.GuestName == "مهمان" && r.GuestLookupHash == "" {
			continue
		}
		if r.PurchaseID != nil {
			p, pok := m.purchases[*r.PurchaseID]
			if !pok || (p.Status != "completed" && p.Status != "refunded" && p.Status != "failed") {
				continue
			}
		}
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i].String() < ids[j].String() })
	return ids
}

func (m *inMemoryRetentionDB) AnonymizeExpiredWorkshopRegistrations(_ context.Context, arg retentiondb.AnonymizeExpiredWorkshopRegistrationsParams) (int64, error) {
	tid := uuid.UUID(arg.TenantID.Bytes)
	if m.failErr != nil && m.failTenant == tid {
		return 0, m.failErr
	}
	ids := m.eligibleRegistrations(tid, arg.Cutoff.Time)
	var affected int64
	for _, id := range ids {
		if affected >= int64(arg.BatchLimit) {
			break
		}
		r := m.registrations[id]
		r.GuestName = "مهمان"
		r.GuestPhone = ""
		r.GuestLookupHash = ""
		m.registrations[id] = r
		affected++
	}
	return affected, nil
}

func (m *inMemoryRetentionDB) CountPendingExpiredWorkshopRegistrations(_ context.Context, arg retentiondb.CountPendingExpiredWorkshopRegistrationsParams) (int64, error) {
	return int64(len(m.eligibleRegistrations(uuid.UUID(arg.TenantID.Bytes), arg.Cutoff.Time))), nil
}

func (m *inMemoryRetentionDB) eligibleNotes(tenantID uuid.UUID) []uuid.UUID {
	var ids []uuid.UUID
	for id, a := range m.appointments {
		if a.TenantID == tenantID && a.Notes != "" {
			ids = append(ids, id)
		}
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i].String() < ids[j].String() })
	return ids
}

func (m *inMemoryRetentionDB) ScrubLegacyAppointmentNotes(_ context.Context, arg retentiondb.ScrubLegacyAppointmentNotesParams) (int64, error) {
	tid := uuid.UUID(arg.TenantID.Bytes)
	ids := m.eligibleNotes(tid)
	var affected int64
	for _, id := range ids {
		if affected >= int64(arg.BatchLimit) {
			break
		}
		a := m.appointments[id]
		a.Notes = ""
		m.appointments[id] = a
		affected++
	}
	return affected, nil
}

func (m *inMemoryRetentionDB) CountPendingLegacyAppointmentNotes(_ context.Context, tenantID pgtype.UUID) (int64, error) {
	return int64(len(m.eligibleNotes(uuid.UUID(tenantID.Bytes)))), nil
}

func (m *inMemoryRetentionDB) eligibleAppointments(tenantID uuid.UUID, cutoff time.Time) []uuid.UUID {
	var ids []uuid.UUID
	for id, a := range m.appointments {
		if a.TenantID != tenantID {
			continue
		}
		s, ok := m.slots[a.SlotID]
		if !ok || s.TenantID != a.TenantID {
			continue
		}
		cancelTime := a.UpdatedAt
		if a.CancelledAt != nil {
			cancelTime = *a.CancelledAt
		}
		if !s.StartsAt.Before(cutoff) && !(a.Status == "cancelled" && cancelTime.Before(cutoff)) {
			continue
		}
		if a.GuestPhone == "" && a.GuestName == "مراجع" && a.GuestLookupHash == "" && a.Notes == "" {
			continue
		}
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i].String() < ids[j].String() })
	return ids
}

func (m *inMemoryRetentionDB) AnonymizeExpiredAppointments(_ context.Context, arg retentiondb.AnonymizeExpiredAppointmentsParams) (int64, error) {
	tid := uuid.UUID(arg.TenantID.Bytes)
	ids := m.eligibleAppointments(tid, arg.Cutoff.Time)
	var affected int64
	for _, id := range ids {
		if affected >= int64(arg.BatchLimit) {
			break
		}
		a := m.appointments[id]
		a.GuestName = "مراجع"
		a.GuestPhone = ""
		a.GuestLookupHash = ""
		a.Notes = ""
		m.appointments[id] = a
		affected++
	}
	return affected, nil
}

func (m *inMemoryRetentionDB) CountPendingExpiredAppointments(_ context.Context, arg retentiondb.CountPendingExpiredAppointmentsParams) (int64, error) {
	return int64(len(m.eligibleAppointments(uuid.UUID(arg.TenantID.Bytes), arg.Cutoff.Time))), nil
}

func (m *inMemoryRetentionDB) eligibleOTPs(tenantID uuid.UUID, cutoff time.Time) []uuid.UUID {
	var ids []uuid.UUID
	for id, otp := range m.otps {
		if otp.TenantID != tenantID {
			continue
		}
		if otp.ExpiresAt.Before(cutoff) || (otp.ConsumedAt != nil && otp.ConsumedAt.Before(cutoff)) {
			ids = append(ids, id)
		}
	}
	return ids
}

func (m *inMemoryRetentionDB) PurgeExpiredBuyerOTPs(_ context.Context, arg retentiondb.PurgeExpiredBuyerOTPsParams) (int64, error) {
	ids := m.eligibleOTPs(uuid.UUID(arg.TenantID.Bytes), arg.Cutoff.Time)
	var affected int64
	for _, id := range ids {
		if affected >= int64(arg.BatchLimit) {
			break
		}
		delete(m.otps, id)
		affected++
	}
	return affected, nil
}

func (m *inMemoryRetentionDB) CountPendingExpiredBuyerOTPs(_ context.Context, arg retentiondb.CountPendingExpiredBuyerOTPsParams) (int64, error) {
	return int64(len(m.eligibleOTPs(uuid.UUID(arg.TenantID.Bytes), arg.Cutoff.Time))), nil
}

func (m *inMemoryRetentionDB) eligibleSessions(tenantID uuid.UUID, cutoff time.Time) []uuid.UUID {
	var ids []uuid.UUID
	for id, sess := range m.sessions {
		if sess.TenantID == tenantID && sess.ExpiresAt.Before(cutoff) {
			ids = append(ids, id)
		}
	}
	return ids
}

func (m *inMemoryRetentionDB) PurgeExpiredBuyerSessions(_ context.Context, arg retentiondb.PurgeExpiredBuyerSessionsParams) (int64, error) {
	ids := m.eligibleSessions(uuid.UUID(arg.TenantID.Bytes), arg.Cutoff.Time)
	var affected int64
	for _, id := range ids {
		if affected >= int64(arg.BatchLimit) {
			break
		}
		delete(m.sessions, id)
		affected++
	}
	return affected, nil
}

func (m *inMemoryRetentionDB) CountPendingExpiredBuyerSessions(_ context.Context, arg retentiondb.CountPendingExpiredBuyerSessionsParams) (int64, error) {
	return int64(len(m.eligibleSessions(uuid.UUID(arg.TenantID.Bytes), arg.Cutoff.Time))), nil
}

func TestRetentionCleaner_PersonalDataScrubbing(t *testing.T) {
	tenantA := uuid.New()
	tenantB := uuid.New()
	db := newInMemoryRetentionDB(tenantA, tenantB)
	now := time.Date(2026, 11, 26, 12, 0, 0, 0, time.UTC)

	var logBuf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logBuf, nil))
	cleaner := NewCleanerWithQuerier(db, db, WithLogger(logger), WithClock(func() time.Time { return now }))

	// 1. Two old confirmed attendees in the SAME workshop -> both must be scrubbed cleanly
	wsOldFree := mockWorkshop{ID: uuid.New(), TenantID: tenantA, EndsAt: now.Add(-100 * 24 * time.Hour)}
	db.workshops[wsOldFree.ID] = wsOldFree

	reg1 := mockRegistration{
		ID: uuid.New(), TenantID: tenantA, WorkshopID: wsOldFree.ID,
		GuestName: "علی رضایی", GuestPhone: "09121111111", GuestLookupHash: "hash123",
		Status: "confirmed", UpdatedAt: now.Add(-100 * 24 * time.Hour),
	}
	reg2 := mockRegistration{
		ID: uuid.New(), TenantID: tenantA, WorkshopID: wsOldFree.ID,
		GuestName: "مریم کاظمی", GuestPhone: "09129998877", GuestLookupHash: "hash124",
		Status: "confirmed", UpdatedAt: now.Add(-100 * 24 * time.Hour),
	}
	db.registrations[reg1.ID] = reg1
	db.registrations[reg2.ID] = reg2

	// 2. Recent free workshop -> MUST NOT be scrubbed
	wsRecent := mockWorkshop{ID: uuid.New(), TenantID: tenantA, EndsAt: now.Add(-30 * 24 * time.Hour)}
	db.workshops[wsRecent.ID] = wsRecent
	regRecent := mockRegistration{
		ID: uuid.New(), TenantID: tenantA, WorkshopID: wsRecent.ID,
		GuestName: "سارا احمدی", GuestPhone: "09122222222", GuestLookupHash: "hash456",
		Status: "confirmed", UpdatedAt: now.Add(-30 * 24 * time.Hour),
	}
	db.registrations[regRecent.ID] = regRecent

	// 3. Old paid workshop with COMPLETED purchase -> MUST be scrubbed while purchase stays intact
	wsOldPaid := mockWorkshop{ID: uuid.New(), TenantID: tenantB, EndsAt: now.Add(-120 * 24 * time.Hour), PriceRials: 5000000}
	db.workshops[wsOldPaid.ID] = wsOldPaid
	pCompleted := mockPurchase{ID: uuid.New(), TenantID: tenantB, AmountRials: 5000000, TitleSnapshot: "کارگاه تحلیلی", Status: "completed"}
	db.purchases[pCompleted.ID] = pCompleted
	regPaidCompleted := mockRegistration{
		ID: uuid.New(), TenantID: tenantB, WorkshopID: wsOldPaid.ID,
		GuestName: "مهدی کریمی", GuestPhone: "09123333333", GuestLookupHash: "hash789",
		Status: "confirmed", PurchaseID: &pCompleted.ID, UpdatedAt: now.Add(-120 * 24 * time.Hour),
	}
	db.registrations[regPaidCompleted.ID] = regPaidCompleted

	// 4. Old paid workshop with REFUND_REQUIRED (open dispute) -> MUST NOT be scrubbed
	pDisputed := mockPurchase{ID: uuid.New(), TenantID: tenantB, AmountRials: 5000000, TitleSnapshot: "کارگاه تحلیلی", Status: "refund_required"}
	db.purchases[pDisputed.ID] = pDisputed
	regDisputed := mockRegistration{
		ID: uuid.New(), TenantID: tenantB, WorkshopID: wsOldPaid.ID,
		GuestName: "نرگس حسینی", GuestPhone: "09124444444", GuestLookupHash: "hash999",
		Status: "confirmed", PurchaseID: &pDisputed.ID, UpdatedAt: now.Add(-120 * 24 * time.Hour),
	}
	db.registrations[regDisputed.ID] = regDisputed

	// 5. Recent appointment WITH legacy notes -> notes scrubbed immediately, contact info preserved
	slotRecent := mockSlot{ID: uuid.New(), TenantID: tenantA, StartsAt: now.Add(-10 * 24 * time.Hour)}
	db.slots[slotRecent.ID] = slotRecent
	appRecentWithNotes := mockAppointment{
		ID: uuid.New(), TenantID: tenantA, SlotID: slotRecent.ID,
		GuestName: "بیمار دو", GuestPhone: "09124445566", GuestLookupHash: "hash-app-2",
		Notes: "یادداشت قدیمی ارزیابی", Status: "confirmed", UpdatedAt: now.Add(-10 * 24 * time.Hour),
	}
	db.appointments[appRecentWithNotes.ID] = appRecentWithNotes

	// 6. Old cancelled appointment -> scrubbed completely
	slotFuture := mockSlot{ID: uuid.New(), TenantID: tenantB, StartsAt: now.Add(20 * 24 * time.Hour)}
	db.slots[slotFuture.ID] = slotFuture
	cancelledAt := now.Add(-120 * 24 * time.Hour)
	appCancelledOld := mockAppointment{
		ID: uuid.New(), TenantID: tenantB, SlotID: slotFuture.ID,
		GuestName: "بیمار سه", GuestPhone: "09127778899", GuestLookupHash: "hash-app-3",
		Notes: "یادداشت لغو", Status: "cancelled", CancelledAt: &cancelledAt, UpdatedAt: cancelledAt,
	}
	db.appointments[appCancelledOld.ID] = appCancelledOld

	// 7. OTPs & buyer sessions
	otpExp := mockOTP{ID: uuid.New(), TenantID: tenantA, ExpiresAt: now.Add(-48 * time.Hour)}
	otpActive := mockOTP{ID: uuid.New(), TenantID: tenantA, ExpiresAt: now.Add(10 * time.Minute)}
	sessExp := mockSession{ID: uuid.New(), TenantID: tenantB, ExpiresAt: now.Add(-72 * time.Hour)}
	sessActive := mockSession{ID: uuid.New(), TenantID: tenantB, ExpiresAt: now.Add(7 * 24 * time.Hour)}
	db.otps[otpExp.ID] = otpExp
	db.otps[otpActive.ID] = otpActive
	db.sessions[sessExp.ID] = sessExp
	db.sessions[sessActive.ID] = sessActive

	report, err := cleaner.RunSweep(context.Background(), DefaultRetentionDays)
	if err != nil {
		t.Fatalf("RunSweep failed: %v", err)
	}
	if report.TenantsScanned != 2 || report.RegistrationsAnonymized != 3 ||
		report.LegacyNotesScrubbed != 2 || report.AppointmentsAnonymized != 1 ||
		report.OTPsPurged != 1 || report.SessionsPurged != 1 || report.BacklogRemaining != 0 {
		t.Fatalf("unexpected sweep report: %+v", report)
	}

	if db.registrations[reg1.ID].GuestPhone != "" || db.registrations[reg2.ID].GuestPhone != "" {
		t.Errorf("both old attendees in the same workshop must be anonymized")
	}
	if db.registrations[regRecent.ID].GuestPhone != "09122222222" {
		t.Errorf("recent registration should not be scrubbed")
	}
	if db.registrations[regDisputed.ID].GuestPhone != "09124444444" {
		t.Errorf("open dispute registration must not be scrubbed")
	}
	if db.purchases[pCompleted.ID].AmountRials != 5000000 {
		t.Errorf("financial snapshot altered")
	}
	gotRecentApp := db.appointments[appRecentWithNotes.ID]
	if gotRecentApp.Notes != "" || gotRecentApp.GuestPhone != "09124445566" || gotRecentApp.GuestName != "بیمار دو" {
		t.Errorf("recent appointment should scrub legacy notes only while preserving contact until 90d: %+v", gotRecentApp)
	}
	if db.appointments[appCancelledOld.ID].GuestPhone != "" {
		t.Errorf("old cancelled appointment should be anonymized")
	}
	if _, ok := db.otps[otpExp.ID]; ok {
		t.Errorf("expired OTP not purged")
	}
	if _, ok := db.otps[otpActive.ID]; !ok {
		t.Errorf("active OTP purged")
	}
	if _, ok := db.sessions[sessExp.ID]; ok {
		t.Errorf("expired session not purged")
	}
	if _, ok := db.sessions[sessActive.ID]; !ok {
		t.Errorf("active session purged")
	}

	// Replay idempotency: second sweep does 0 work
	replay, err := cleaner.RunSweep(context.Background(), DefaultRetentionDays)
	if err != nil {
		t.Fatalf("replay RunSweep failed: %v", err)
	}
	if replay.RegistrationsAnonymized != 0 || replay.LegacyNotesScrubbed != 0 || replay.AppointmentsAnonymized != 0 || replay.OTPsPurged != 0 || replay.SessionsPurged != 0 {
		t.Fatalf("replay should make zero changes: %+v", replay)
	}

	// Logs must contain no PII
	logs := logBuf.String()
	for _, secret := range []string{"09121111111", "09129998877", "علی رضایی", "hash123", "یادداشت قدیمی ارزیابی"} {
		if strings.Contains(logs, secret) {
			t.Fatalf("retention logs leaked PII %q: %s", secret, logs)
		}
	}
}

func TestRetentionCleaner_BoundedBatchBacklogAndBlockedBatchReporting(t *testing.T) {
	tenantA := uuid.New()
	tenantB := uuid.New()
	db := newInMemoryRetentionDB(tenantA, tenantB)
	now := time.Date(2026, 11, 26, 12, 0, 0, 0, time.UTC)

	wsA := mockWorkshop{ID: uuid.New(), TenantID: tenantA, EndsAt: now.Add(-100 * 24 * time.Hour)}
	wsB := mockWorkshop{ID: uuid.New(), TenantID: tenantB, EndsAt: now.Add(-100 * 24 * time.Hour)}
	db.workshops[wsA.ID] = wsA
	db.workshops[wsB.ID] = wsB

	for i := 0; i < 3; i++ {
		id := uuid.New()
		db.registrations[id] = mockRegistration{
			ID: id, TenantID: tenantA, WorkshopID: wsA.ID,
			GuestName: "مراجع قدیمی", GuestPhone: "0912000000" + string(rune('1'+i)), GuestLookupHash: "h",
			Status: "confirmed", UpdatedAt: now.Add(-100 * 24 * time.Hour),
		}
	}
	idB := uuid.New()
	db.registrations[idB] = mockRegistration{
		ID: idB, TenantID: tenantB, WorkshopID: wsB.ID,
		GuestName: "مراجع ب", GuestPhone: "09128887766", GuestLookupHash: "hb",
		Status: "confirmed", UpdatedAt: now.Add(-100 * 24 * time.Hour),
	}

	var logBuf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logBuf, nil))
	db.failTenant = tenantB
	db.failErr = errors.New("simulated batch lock failure")

	cleaner := NewCleanerWithQuerier(db, db,
		WithLogger(logger),
		WithClock(func() time.Time { return now }),
		WithBatchSize(2),
		WithTenantPageSize(1),
	)

	report, err := cleaner.RunSweep(context.Background(), DefaultRetentionDays)
	if err == nil {
		t.Fatalf("expected error from blocked tenant B batch")
	}
	if report.TenantsScanned != 2 || report.RegistrationsAnonymized != 2 || report.BacklogRemaining != 1 || len(report.BlockedBatches) != 1 {
		t.Fatalf("unexpected bounded/blocked report: %+v", report)
	}
	if report.BlockedBatches[0].TenantID != tenantB || report.BlockedBatches[0].Operation != "workshop_registrations" {
		t.Fatalf("unexpected blocked batch details: %+v", report.BlockedBatches[0])
	}

	// Clear error and run second sweep to drain remaining backlog on A and B
	db.failErr = nil
	report2, err := cleaner.RunSweep(context.Background(), DefaultRetentionDays)
	if err != nil {
		t.Fatalf("second sweep failed: %v", err)
	}
	if report2.RegistrationsAnonymized != 2 || report2.BacklogRemaining != 0 || len(report2.BlockedBatches) != 0 {
		t.Fatalf("expected remaining backlog drained cleanly: %+v", report2)
	}
	if strings.Contains(logBuf.String(), "09128887766") || strings.Contains(logBuf.String(), "مراجع ب") {
		t.Fatalf("blocked batch error log leaked PII: %s", logBuf.String())
	}
}
