package main

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"psychology/api/internal/platform/db"
	"psychology/api/internal/platform/retention"
	"psychology/api/internal/platform/tenantctx"
	"psychology/api/internal/testsupport/dbfixture"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestRetention_LiveTenantScopingAndCollisionFix(t *testing.T) {
	ctx := context.Background()
	appPool := dbfixture.Connect(t, dbfixture.AppDSN, "app_user")
	workerPool := dbfixture.Connect(t, dbfixture.WorkerDSN, "worker_user")
	store := db.NewStore(appPool)

	clinicA, clinicB := uuid.New(), uuid.New()
	ownerA := uuid.New()
	t.Cleanup(func() {
		_, _ = appPool.Exec(ctx, "DELETE FROM tenants WHERE id IN ($1, $2)", clinicA, clinicB)
		_, _ = appPool.Exec(ctx, "DELETE FROM panel_identities WHERE id = $1", ownerA)
	})

	for _, clinic := range []uuid.UUID{clinicA, clinicB} {
		if _, err := appPool.Exec(ctx, "INSERT INTO tenants (id, name, slug) VALUES ($1, 'Retention Fixture', $2)", clinic, clinic.String()); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := appPool.Exec(ctx,
		"INSERT INTO panel_identities (id, email, password_hash, full_name) VALUES ($1, $2, 'hash', 'Owner A')",
		ownerA, ownerA.String()+"@clinic.test",
	); err != nil {
		t.Fatal(err)
	}

	now := time.Now().UTC()
	wsOldA := uuid.New()
	wsOldB := uuid.New()
	purchaseCompleted := uuid.New()
	purchaseDisputed := uuid.New()
	regOld1, regOld2 := uuid.New(), uuid.New()
	regRecentActive1 := uuid.New()
	regPaidCompleted, regPaidDisputed := uuid.New(), uuid.New()
	therapistA := uuid.New()
	slotOld, slotRecent := uuid.New(), uuid.New()
	appOld, appRecentWithNotes := uuid.New(), uuid.New()
	buyerA := uuid.New()
	otpExpired, otpActive := uuid.New(), uuid.New()
	sessExpired, sessActive := uuid.New(), uuid.New()

	wsRecent := uuid.New()
	if err := store.WithTenantTx(tenantctx.With(ctx, clinicA), func(tx pgx.Tx, tid uuid.UUID) error {
		// Old workshop with TWO old confirmed attendees (previously caused 23505 on guest_phone='')
		if _, err := tx.Exec(ctx, `INSERT INTO workshops
			(id, tenant_id, title, slug, instructor_name, starts_at, ends_at, location, registration_deadline, capacity, price_rials, status)
			VALUES ($1, $2, 'Old Workshop', 'old-ws', 'Dr A', $3, $4, 'Tehran', $3, 10, 0, 'closed')`,
			wsOldA, tid, now.Add(-101*24*time.Hour), now.Add(-100*24*time.Hour)); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO workshop_registrations
			(id, tenant_id, workshop_id, guest_name, guest_phone, status, guest_lookup_hash) VALUES
			($1, $2, $3, 'مهمان اول', '09121111111', 'confirmed', 'hash-a1'),
			($4, $2, $3, 'مهمان دوم', '09122222222', 'confirmed', 'hash-a2')`,
			regOld1, tid, wsOldA, regOld2); err != nil {
			return err
		}

		// Recent active registration
		if _, err := tx.Exec(ctx, `INSERT INTO workshops
			(id, tenant_id, title, slug, instructor_name, starts_at, ends_at, location, registration_deadline, capacity, price_rials, status)
			VALUES ($1, $2, 'Recent Workshop', 'recent-ws', 'Dr A', $3, $4, 'Tehran', $3, 10, 0, 'published')`,
			wsRecent, tid, now.Add(-5*24*time.Hour), now.Add(-4*24*time.Hour)); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO workshop_registrations
			(id, tenant_id, workshop_id, guest_name, guest_phone, status, guest_lookup_hash)
			VALUES ($1, $2, $3, 'مهمان تازه', '09123333333', 'confirmed', 'hash-a3')`,
			regRecentActive1, tid, wsRecent); err != nil {
			return err
		}

		// Appointments: one old (>90d), one recent (<90d) with legacy notes
		if _, err := tx.Exec(ctx, `INSERT INTO therapists (id, tenant_id, name, slug) VALUES ($1, $2, 'Dr A', 'dr-a')`, therapistA, tid); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO appointment_slots (id, tenant_id, therapist_id, starts_at, ends_at, status) VALUES
			($1, $2, $3, $4, $5, 'booked'),
			($6, $2, $3, $7, $8, 'booked')`,
			slotOld, tid, therapistA, now.Add(-100*24*time.Hour), now.Add(-100*24*time.Hour+45*time.Minute),
			slotRecent, now.Add(-10*24*time.Hour), now.Add(-10*24*time.Hour+45*time.Minute)); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO appointments
			(id, tenant_id, therapist_id, slot_id, status, guest_name, guest_phone, guest_lookup_hash, notes, expires_at) VALUES
			($1, $2, $3, $4, 'completed', 'مراجع قدیمی', '09124444444', 'app-h1', 'یادداشت قدیمی منقضی', $5),
			($6, $2, $3, $7, 'confirmed', 'مراجع تازه', '09125555555', 'app-h2', 'یادداشت قدیمی نباید بماند', $8)`,
			appOld, tid, therapistA, slotOld, now.Add(-99*24*time.Hour),
			appRecentWithNotes, slotRecent, now.Add(-9*24*time.Hour)); err != nil {
			return err
		}

		// Buyer OTPs and sessions
		if _, err := tx.Exec(ctx, `INSERT INTO buyer_accounts (id, tenant_id, phone) VALUES ($1, $2, '09126666666')`, buyerA, tid); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO buyer_otp_codes (id, tenant_id, phone, code_hash, expires_at) VALUES
			($1, $2, '09126666666', 'old-otp', $3),
			($4, $2, '09126666666', 'active-otp', $5)`,
			otpExpired, tid, now.Add(-48*time.Hour),
			otpActive, now.Add(10*time.Minute)); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO buyer_sessions (id, tenant_id, buyer_id, token_hash, expires_at) VALUES
			($1, $2, $3, 'old-sess', $4),
			($5, $2, $3, 'active-sess', $6)`,
			sessExpired, tid, buyerA, now.Add(-48*time.Hour),
			sessActive, now.Add(24*time.Hour)); err != nil {
			return err
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	// Verify duplicate active non-empty phone in the same workshop is still rejected by unique index
	dupErr := store.WithTenantTx(tenantctx.With(ctx, clinicA), func(tx pgx.Tx, tid uuid.UUID) error {
		_, err := tx.Exec(ctx, `INSERT INTO workshop_registrations
			(id, tenant_id, workshop_id, guest_name, guest_phone, status, guest_lookup_hash)
			VALUES ($1, $2, $3, 'تکراری', '09123333333', 'confirmed', 'hash-dup')`,
			uuid.New(), tid, wsRecent)
		return err
	})
	var pgErr *pgconn.PgError
	if !errors.As(dupErr, &pgErr) || pgErr.Code != "23505" {
		t.Fatalf("expected 23505 duplicate active phone error, got %v", dupErr)
	}

	if err := store.WithTenantTx(tenantctx.With(ctx, clinicB), func(tx pgx.Tx, tid uuid.UUID) error {
		if _, err := tx.Exec(ctx, `INSERT INTO workshops
			(id, tenant_id, title, slug, instructor_name, starts_at, ends_at, location, registration_deadline, capacity, price_rials, status)
			VALUES ($1, $2, 'Paid Old Workshop', 'paid-old-ws', 'Dr B', $3, $4, 'Shiraz', $3, 10, 5000000, 'closed')`,
			wsOldB, tid, now.Add(-121*24*time.Hour), now.Add(-120*24*time.Hour)); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO purchases (id, tenant_id, item_type, item_id, amount_rials, title_snapshot, status) VALUES
			($1, $2, 'workshop', $3, 5000000, 'کارگاه پولی', 'completed'),
			($4, $2, 'workshop', $3, 5000000, 'کارگاه پولی', 'refund_required')`,
			purchaseCompleted, tid, wsOldB, purchaseDisputed); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO refunds (id, tenant_id, purchase_id, amount_rials, reason, reference_number, registered_by)
			VALUES ($1, $2, $3, 5000000, 'نمونه', 'REF-RET-1', $4)`,
			uuid.New(), tid, purchaseCompleted, ownerA); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO workshop_registrations
			(id, tenant_id, workshop_id, guest_name, guest_phone, status, purchase_id, guest_lookup_hash) VALUES
			($1, $2, $3, 'خریدار تسویه‌شده', '09127777777', 'confirmed', $4, 'hash-b1'),
			($5, $2, $3, 'خریدار با اختلاف مالی', '09128888888', 'confirmed', $6, 'hash-b2')`,
			regPaidCompleted, tid, wsOldB, purchaseCompleted, regPaidDisputed, purchaseDisputed); err != nil {
			return err
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	// Verify raw pool without tenant context sees 0 rows (FORCE RLS)
	var unScopedCount int
	if err := appPool.QueryRow(ctx, "SELECT count(*) FROM workshop_registrations").Scan(&unScopedCount); err != nil {
		t.Fatal(err)
	}
	if unScopedCount != 0 {
		t.Fatalf("FORCE RLS violated on raw pool: saw %d rows", unScopedCount)
	}

	// Role denial: worker_user cannot run retention discovery or scrub PII tables
	workerCleaner := retention.NewCleanerWithStore(db.NewStore(workerPool), workerPool)
	if _, err := workerCleaner.RunSweep(ctx, retention.DefaultRetentionDays); err == nil {
		t.Fatalf("expected worker_user retention sweep to be denied")
	}

	// Run authorized retention sweep with app_user + Store.WithTenantTx
	var logBuf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logBuf, nil))
	cleaner := retention.NewCleanerWithStore(store, appPool, retention.WithLogger(logger))
	report, err := cleaner.RunSweep(ctx, retention.DefaultRetentionDays)
	if err != nil {
		t.Fatalf("live RunSweep failed: %v", err)
	}
	if report.RegistrationsAnonymized < 3 || report.LegacyNotesScrubbed < 2 || report.AppointmentsAnonymized < 1 || report.OTPsPurged < 1 || report.SessionsPurged < 1 {
		t.Fatalf("unexpected live sweep report: %+v", report)
	}

	// Assert Clinic A outcomes
	if err := store.WithTenantTx(tenantctx.With(ctx, clinicA), func(tx pgx.Tx, tid uuid.UUID) error {
		var phone1, phone2, phoneRecent string
		if err := tx.QueryRow(ctx, "SELECT guest_phone FROM workshop_registrations WHERE id = $1", regOld1).Scan(&phone1); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, "SELECT guest_phone FROM workshop_registrations WHERE id = $1", regOld2).Scan(&phone2); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, "SELECT guest_phone FROM workshop_registrations WHERE id = $1", regRecentActive1).Scan(&phoneRecent); err != nil {
			return err
		}
		if phone1 != "" || phone2 != "" || phoneRecent != "09123333333" {
			t.Fatalf("clinicA registrations mismatch: old1=%q old2=%q recent=%q", phone1, phone2, phoneRecent)
		}

		var oldAppPhone, recentAppPhone, recentNotes string
		if err := tx.QueryRow(ctx, "SELECT guest_phone FROM appointments WHERE id = $1", appOld).Scan(&oldAppPhone); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, "SELECT guest_phone, notes FROM appointments WHERE id = $1", appRecentWithNotes).Scan(&recentAppPhone, &recentNotes); err != nil {
			return err
		}
		if oldAppPhone != "" || recentAppPhone != "09125555555" || recentNotes != "" {
			t.Fatalf("clinicA appointments mismatch: oldPhone=%q recentPhone=%q recentNotes=%q", oldAppPhone, recentAppPhone, recentNotes)
		}

		var otpCount, sessCount int
		if err := tx.QueryRow(ctx, "SELECT count(*) FROM buyer_otp_codes WHERE id IN ($1, $2)", otpExpired, otpActive).Scan(&otpCount); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, "SELECT count(*) FROM buyer_sessions WHERE id IN ($1, $2)", sessExpired, sessActive).Scan(&sessCount); err != nil {
			return err
		}
		if otpCount != 1 || sessCount != 1 {
			t.Fatalf("expected 1 active OTP and 1 active session left, got otp=%d sess=%d", otpCount, sessCount)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	// Assert Clinic B outcomes: completed paid anonymized while financial snapshot & refund_required dispute remain intact
	if err := store.WithTenantTx(tenantctx.With(ctx, clinicB), func(tx pgx.Tx, tid uuid.UUID) error {
		var pCompPhone, pDispPhone string
		if err := tx.QueryRow(ctx, "SELECT guest_phone FROM workshop_registrations WHERE id = $1", regPaidCompleted).Scan(&pCompPhone); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, "SELECT guest_phone FROM workshop_registrations WHERE id = $1", regPaidDisputed).Scan(&pDispPhone); err != nil {
			return err
		}
		if pCompPhone != "" || pDispPhone != "09128888888" {
			t.Fatalf("clinicB financial retention mismatch: completed=%q disputed=%q", pCompPhone, pDispPhone)
		}
		var amount int64
		if err := tx.QueryRow(ctx, "SELECT amount_rials FROM purchases WHERE id = $1", purchaseCompleted).Scan(&amount); err != nil || amount != 5000000 {
			t.Fatalf("financial snapshot corrupted: amount=%d err=%v", amount, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	// Replay sweep must report 0 changes for our seeded clinics
	replay, err := cleaner.RunSweep(ctx, retention.DefaultRetentionDays)
	if err != nil {
		t.Fatalf("replay RunSweep failed: %v", err)
	}
	if replay.RegistrationsAnonymized != 0 || replay.LegacyNotesScrubbed != 0 || replay.AppointmentsAnonymized != 0 || replay.OTPsPurged != 0 || replay.SessionsPurged != 0 {
		t.Fatalf("expected 0 rows affected on replay, got %+v", replay)
	}

	// Verify logs contain zero PII
	logs := logBuf.String()
	for _, secret := range []string{"09121111111", "09122222222", "09128888888", "یادداشت قدیمی", "مهمان اول"} {
		if strings.Contains(logs, secret) {
			t.Fatalf("retention logs leaked PII %q: %s", secret, logs)
		}
	}
}
