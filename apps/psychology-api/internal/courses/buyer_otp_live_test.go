package courses_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"psychology/api/internal/courses"
	"psychology/api/internal/platform/db"
	"psychology/api/internal/platform/tenantctx"
	"psychology/api/internal/testsupport/dbfixture"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type unavailableOTPSender struct{}

func (unavailableOTPSender) SendOTP(context.Context, string, string) error {
	return errors.New("fixture delivery failure")
}

func TestBuyerOTP_LiveSingleUseAndRollback(t *testing.T) {
	ctx := context.Background()
	pool := dbfixture.Connect(t, dbfixture.AppDSN, "app_user")
	admin := dbfixture.Connect(t, dbfixture.AdminDSN, "phase1_admin")
	store := db.NewStore(pool)
	clinicA, clinicB := uuid.New(), uuid.New()
	scopeA, scopeB := tenantctx.With(ctx, clinicA), tenantctx.With(ctx, clinicB)
	t.Cleanup(func() {
		if _, err := pool.Exec(ctx, "DELETE FROM tenants WHERE id IN ($1,$2)", clinicA, clinicB); err != nil {
			t.Error(err)
		}
	})
	for _, clinic := range []uuid.UUID{clinicA, clinicB} {
		if _, err := pool.Exec(ctx, "INSERT INTO tenants (id,name,slug) VALUES ($1,'OTP fixture',$2)", clinic, clinic.String()); err != nil {
			t.Fatal(err)
		}
	}
	sender := courses.NewMockOTPSender()
	service := courses.NewBuyerServiceWithStore(store, sender, nil)
	seed := func(t *testing.T, scope context.Context, phone, code string, created, expires time.Time, consumed bool) uuid.UUID {
		t.Helper()
		id := uuid.New()
		if err := store.WithTenantTx(scope, func(tx pgx.Tx, tid uuid.UUID) error {
			_, err := tx.Exec(scope, `INSERT INTO buyer_otp_codes (id,tenant_id,phone,code_hash,created_at,expires_at,consumed_at)
				VALUES ($1,$2,$3,$4,$5,$6,CASE WHEN $7 THEN clock_timestamp() END)`,
				id, tid, phone, courses.HashToken(code), created, expires, consumed)
			return err
		}); err != nil {
			t.Fatal(err)
		}
		return id
	}
	state := func(t *testing.T, scope context.Context, id uuid.UUID, phone string) (bool, int, int) {
		t.Helper()
		var consumed bool
		var attempts, sessions int
		if err := store.WithTenantTx(scope, func(tx pgx.Tx, tid uuid.UUID) error {
			return tx.QueryRow(scope, `SELECT o.consumed_at IS NOT NULL, o.attempts,
				(SELECT count(*) FROM buyer_sessions s JOIN buyer_accounts b
				 ON b.tenant_id=s.tenant_id AND b.id=s.buyer_id WHERE b.tenant_id=$1 AND b.phone=$3)
				FROM buyer_otp_codes o WHERE o.tenant_id=$1 AND o.id=$2`, tid, id, phone).
				Scan(&consumed, &attempts, &sessions)
		}); err != nil {
			t.Fatal(err)
		}
		return consumed, attempts, sessions
	}
	now := time.Now()

	t.Run("two valid requests commit exactly one session in their clinic", func(t *testing.T) {
		const phone, code = "09120001081", "470281"
		id := seed(t, scopeA, phone, code, now, now.Add(time.Hour), false)
		otherID := seed(t, scopeB, phone, "470282", now, now.Add(time.Hour), false)
		start := make(chan struct{})
		results := make(chan error, 2)
		for range 2 {
			go func() {
				<-start
				requestCtx, cancel := context.WithTimeout(scopeA, 8*time.Second)
				defer cancel()
				_, err := service.VerifyOTP(requestCtx, clinicA, phone, code, "")
				results <- err
			}()
		}
		close(start)
		success := 0
		for range 2 {
			err := <-results
			if err == nil {
				success++
			} else if !errors.Is(err, courses.ErrOTPNotFoundOrExpired) {
				t.Errorf("unexpected concurrent verification result: %v", err)
			}
		}
		if consumed, attempts, sessions := state(t, scopeA, id, phone); success != 1 || !consumed || attempts != 0 || sessions != 1 {
			t.Errorf("successful requests=%d, consumed=%v, attempts=%d, sessions=%d", success, consumed, attempts, sessions)
		}
		if consumed, attempts, sessions := state(t, scopeB, otherID, phone); consumed || attempts != 0 || sessions != 0 {
			t.Errorf("another clinic changed: consumed=%v, attempts=%d, sessions=%d", consumed, attempts, sessions)
		}
	})

	t.Run("expired and superseded codes cannot log in", func(t *testing.T) {
		const phone, oldCode = "09120001082", "470283"
		old := seed(t, scopeA, phone, oldCode, now.Add(-time.Minute), now.Add(time.Hour), false)
		// Reproduce legacy rows left active by overlapping sends.
		seed(t, scopeA, phone, "470284", now, now.Add(time.Hour), true)
		if _, err := service.VerifyOTP(scopeA, clinicA, phone, oldCode, ""); !errors.Is(err, courses.ErrOTPNotFoundOrExpired) {
			t.Errorf("superseded OTP verification: %v", err)
		}
		if consumed, attempts, sessions := state(t, scopeA, old, phone); consumed || attempts != 0 || sessions != 0 {
			t.Errorf("superseded row changed: consumed=%v, attempts=%d, sessions=%d", consumed, attempts, sessions)
		}
		seed(t, scopeA, "09120001083", "470285", now.Add(-time.Hour), now.Add(-time.Minute), false)
		if _, err := service.VerifyOTP(scopeA, clinicA, "09120001083", "470285", ""); !errors.Is(err, courses.ErrOTPNotFoundOrExpired) {
			t.Errorf("expired OTP verification: %v", err)
		}
	})

	t.Run("simultaneous sends leave one active code per clinic", func(t *testing.T) {
		const phone = "09120001086"
		other := seed(t, scopeB, phone, "470291", now, now.Add(time.Hour), false)
		start := make(chan struct{})
		results := make(chan error, 2)
		for range 2 {
			go func() {
				<-start
				requestCtx, cancel := context.WithTimeout(scopeA, 8*time.Second)
				defer cancel()
				_, err := service.SendOTP(requestCtx, clinicA, phone)
				results <- err
			}()
		}
		close(start)
		for range 2 {
			if err := <-results; err != nil {
				t.Fatal(err)
			}
		}
		var total, active int
		if err := store.WithTenantTx(scopeA, func(tx pgx.Tx, tid uuid.UUID) error {
			return tx.QueryRow(scopeA, `SELECT count(*), count(*) FILTER (WHERE consumed_at IS NULL)
				FROM buyer_otp_codes WHERE tenant_id=$1 AND phone=$2`, tid, phone).Scan(&total, &active)
		}); err != nil {
			t.Fatal(err)
		}
		if total != 2 || active != 1 {
			t.Errorf("simultaneous issuance persisted %d rows with %d active", total, active)
		}
		if consumed, attempts, sessions := state(t, scopeB, other, phone); consumed || attempts != 0 || sessions != 0 {
			t.Errorf("issuing for clinic A changed clinic B: consumed=%v, attempts=%d, sessions=%d", consumed, attempts, sessions)
		}
	})

	t.Run("delivery failure is reported and a retry replaces its code", func(t *testing.T) {
		const phone = "09120001087"
		unavailable := courses.NewBuyerServiceWithStore(store, unavailableOTPSender{}, nil)
		if result, err := unavailable.SendOTP(scopeA, clinicA, phone); err == nil || result != nil {
			t.Fatalf("failed delivery unexpectedly succeeded: %v", err)
		}
		var failedCode uuid.UUID
		if err := store.WithTenantTx(scopeA, func(tx pgx.Tx, tid uuid.UUID) error {
			return tx.QueryRow(scopeA, "SELECT id FROM buyer_otp_codes WHERE tenant_id=$1 AND phone=$2", tid, phone).Scan(&failedCode)
		}); err != nil {
			t.Fatal(err)
		}
		if _, err := service.SendOTP(scopeA, clinicA, phone); err != nil {
			t.Fatal(err)
		}
		if consumed, _, _ := state(t, scopeA, failedCode, phone); !consumed {
			t.Error("retry left the previous code active")
		}
		if _, err := service.VerifyOTP(scopeA, clinicA, phone, sender.GetLastCode(phone), ""); err != nil {
			t.Fatalf("verify delivered retry: %v", err)
		}
	})

	t.Run("wrong guesses commit and the attempt limit still applies", func(t *testing.T) {
		const phone, code = "09120001084", "470286"
		id := seed(t, scopeA, phone, code, now, now.Add(time.Hour), false)
		for range 5 {
			if _, err := service.VerifyOTP(scopeA, clinicA, phone, "470287", ""); !errors.Is(err, courses.ErrOTPInvalid) {
				t.Errorf("wrong guess: %v", err)
			}
		}
		if _, err := service.VerifyOTP(scopeA, clinicA, phone, code, ""); !errors.Is(err, courses.ErrOTPExceededAttempts) {
			t.Errorf("locked code verification: %v", err)
		}
		if consumed, attempts, sessions := state(t, scopeA, id, phone); consumed || attempts != 5 || sessions != 0 {
			t.Errorf("attempt accounting: consumed=%v, attempts=%d, sessions=%d", consumed, attempts, sessions)
		}
	})

	t.Run("session insert failure rolls back code consumption", func(t *testing.T) {
		const phone, code = "09120001085", "470288"
		id := seed(t, scopeA, phone, code, now, now.Add(time.Hour), false)
		testCtx, cancel := context.WithTimeout(scopeA, 8*time.Second)
		defer cancel()
		lock, err := admin.Begin(testCtx)
		if err != nil {
			t.Fatal(err)
		}
		defer func() {
			if err := lock.Rollback(ctx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
				t.Error(err)
			}
		}()
		if _, err := lock.Exec(testCtx, "LOCK TABLE buyer_sessions IN SHARE MODE"); err != nil {
			t.Fatal(err)
		}
		requestCtx, stop := context.WithCancel(testCtx)
		defer stop()
		result := make(chan error, 1)
		go func() {
			_, err := service.VerifyOTP(requestCtx, clinicA, phone, code, "")
			result <- err
		}()
		ticker := time.NewTicker(10 * time.Millisecond)
		defer ticker.Stop()
		for {
			var waiting bool
			if err := lock.QueryRow(testCtx, `SELECT EXISTS (SELECT FROM pg_locks
				WHERE relation='buyer_sessions'::regclass AND NOT granted AND mode='RowExclusiveLock'
				AND pg_backend_pid()=ANY(pg_blocking_pids(pid)))`).Scan(&waiting); err != nil {
				t.Fatalf("wait for session insert: %v", err)
			}
			if waiting {
				break
			}
			select {
			case <-ticker.C:
			case <-testCtx.Done():
				t.Fatal("verification never reached the session insert")
			}
		}
		stop()
		if err := <-result; err == nil {
			t.Fatal("canceled session insert returned success")
		}
		if err := lock.Rollback(testCtx); err != nil {
			t.Fatal(err)
		}
		if consumed, attempts, sessions := state(t, scopeA, id, phone); consumed || attempts != 0 || sessions != 0 {
			t.Errorf("failed verification persisted changes: consumed=%v, attempts=%d, sessions=%d", consumed, attempts, sessions)
		}
		if _, err := service.VerifyOTP(testCtx, clinicA, phone, code, ""); err != nil {
			t.Fatalf("retry after rollback: %v", err)
		}
		if consumed, attempts, sessions := state(t, scopeA, id, phone); !consumed || attempts != 0 || sessions != 1 {
			t.Errorf("retry result: consumed=%v, attempts=%d, sessions=%d", consumed, attempts, sessions)
		}
	})
}
