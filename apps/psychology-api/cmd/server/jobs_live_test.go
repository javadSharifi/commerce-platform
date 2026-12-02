package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"psychology/api/internal/booking"
	"psychology/api/internal/booking/bookingdb"
	"psychology/api/internal/courses/coursesdb"
	"psychology/api/internal/media"
	"psychology/api/internal/payments"
	"psychology/api/internal/payments/paymentsdb"
	"psychology/api/internal/platform/db"
	"psychology/api/internal/platform/jobs"
	"psychology/api/internal/platform/tenantctx"
	"psychology/api/internal/testsupport/dbfixture"
	"psychology/api/internal/workshops"
	"psychology/api/internal/workshops/workshopsdb"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func TestScheduledJobs_LiveExecutableRecoveryCancellationAndIsolation(t *testing.T) {
	ctx, testCancel := context.WithTimeout(context.Background(), 35*time.Second)
	defer testCancel()
	appPool := dbfixture.Connect(t, dbfixture.AppDSN, "app_user")
	workerPool := dbfixture.Connect(t, dbfixture.WorkerDSN, "worker_user")
	store := db.NewStore(appPool)

	clinicA, clinicB := uuid.New(), uuid.New()
	ownerA := uuid.New()
	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_, _ = appPool.Exec(cleanupCtx, "DELETE FROM tenants WHERE id IN ($1, $2)", clinicA, clinicB)
		_, _ = appPool.Exec(cleanupCtx, "DELETE FROM panel_identities WHERE id = $1", ownerA)
	})

	for _, clinic := range []uuid.UUID{clinicA, clinicB} {
		if _, err := appPool.Exec(ctx, "INSERT INTO tenants (id, name, slug) VALUES ($1, 'Jobs Fixture', $2)", clinic, clinic.String()); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := appPool.Exec(ctx,
		"INSERT INTO panel_identities (id, email, password_hash, full_name) VALUES ($1, $2, 'hash', 'Jobs Owner')",
		ownerA, ownerA.String()+"@clinic.test",
	); err != nil {
		t.Fatal(err)
	}

	now := time.Now().UTC()
	therapistA, therapistB := uuid.New(), uuid.New()
	slotAExp, slotAActive, slotBExp, slotBActive := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	appAExp, appAActive, appBExp, appBActive := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	wsA, regAExp, regAActive := uuid.New(), uuid.New(), uuid.New()
	purchaseA, attemptA := uuid.New(), uuid.New()
	uploadAExp, uploadBActive := uuid.New(), uuid.New()
	stagingKeyA := "tenants/" + clinicA.String() + "/staging/" + uploadAExp.String() + ".png"
	stagingKeyB := "tenants/" + clinicB.String() + "/staging/" + uploadBActive.String() + ".png"

	// Seed Clinic A fixtures (expired appointment, active appointment, expired workshop hold, stale payment, expired upload)
	if err := store.WithTenantTx(tenantctx.With(ctx, clinicA), func(tx pgx.Tx, tid uuid.UUID) error {
		if _, err := tx.Exec(ctx, `INSERT INTO domains (tenant_id, host, is_primary, is_verified, verified_at) VALUES ($1, $2, true, true, now())`,
			tid, clinicA.String()+".jobs.test"); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO therapists (id, tenant_id, name, slug) VALUES ($1, $2, 'Dr A', 'dr-jobs-a')`, therapistA, tid); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO appointment_slots (id, tenant_id, therapist_id, starts_at, ends_at, status) VALUES
			($1, $2, $3, $4, $5, 'reserved'),
			($6, $2, $3, $7, $8, 'reserved')`,
			slotAExp, tid, therapistA, now.Add(24*time.Hour), now.Add(25*time.Hour),
			slotAActive, now.Add(26*time.Hour), now.Add(27*time.Hour)); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO appointments (id, tenant_id, therapist_id, slot_id, status, guest_name, guest_phone, guest_lookup_hash, expires_at) VALUES
			($1, $2, $3, $4, 'pending', 'بیمار منقضی', '09121111111', 'jobs-a-exp', $5),
			($6, $2, $3, $7, 'pending', 'بیمار فعال', '09122222222', 'jobs-a-act', $8)`,
			appAExp, tid, therapistA, slotAExp, now.Add(-10*time.Minute),
			appAActive, slotAActive, now.Add(20*time.Minute)); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO workshops
			(id, tenant_id, title, slug, instructor_name, starts_at, ends_at, location, registration_deadline, capacity, price_rials, status)
			VALUES ($1, $2, 'Jobs Workshop A', 'jobs-ws-a', 'Dr A', $3, $4, 'Tehran', $3, 10, 500000, 'published')`,
			wsA, tid, now.Add(48*time.Hour), now.Add(52*time.Hour)); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO workshop_registrations
			(id, tenant_id, workshop_id, guest_name, guest_phone, status, expires_at, guest_lookup_hash) VALUES
			($1, $2, $3, 'شرکت‌کننده فعال', '09124444444', 'pending_payment', $4, 'ws-a-act')`,
			regAActive, tid, wsA, now.Add(15*time.Minute)); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO purchases
			(id, tenant_id, item_type, item_id, amount_rials, title_snapshot, status)
			VALUES ($1, $2, 'workshop', $3, 500000, 'Jobs Workshop Purchase', 'pending')`,
			purchaseA, tid, regAActive); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE workshop_registrations SET purchase_id = $1 WHERE tenant_id = $2 AND id = $3`,
			purchaseA, tid, regAActive); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO payment_attempts
			(id, tenant_id, purchase_id, provider, authority, amount_rials, status, idempotency_key, created_at)
			VALUES ($1, $2, $3, 'mock', $4, 500000, 'initiated', $5, $6)`,
			attemptA, tid, purchaseA, "mock-stale-"+attemptA.String(), "idem-"+attemptA.String(), now.Add(-30*time.Minute)); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO media_uploads
			(id, tenant_id, staging_key, original_name, access_class, expected_mime_type, expected_size_bytes, expires_at, status, initiated_by)
			VALUES ($1, $2, $3, 'expired.png', 'public', 'image/png', 1024, $4, 'reserved', $5)`,
			uploadAExp, tid, stagingKeyA, now.Add(-1*time.Hour), ownerA); err != nil {
			return err
		}
		return nil
	}); err != nil {
		t.Fatalf("seed clinic A: %v", err)
	}

	// Seed Clinic B fixtures (expired appointment, non-expired appointment, non-expired upload control)
	if err := store.WithTenantTx(tenantctx.With(ctx, clinicB), func(tx pgx.Tx, tid uuid.UUID) error {
		if _, err := tx.Exec(ctx, `INSERT INTO therapists (id, tenant_id, name, slug) VALUES ($1, $2, 'Dr B', 'dr-jobs-b')`, therapistB, tid); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO appointment_slots (id, tenant_id, therapist_id, starts_at, ends_at, status) VALUES
			($1, $2, $3, $4, $5, 'reserved'),
			($6, $2, $3, $7, $8, 'reserved')`,
			slotBExp, tid, therapistB, now.Add(24*time.Hour), now.Add(25*time.Hour),
			slotBActive, now.Add(26*time.Hour), now.Add(27*time.Hour)); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO appointments (id, tenant_id, therapist_id, slot_id, status, guest_name, guest_phone, guest_lookup_hash, expires_at) VALUES
			($1, $2, $3, $4, 'pending', 'بیمار منقضی ب', '09125555555', 'jobs-b-exp', $5),
			($6, $2, $3, $7, 'pending', 'بیمار فعال ب', '09126666666', 'jobs-b-act', $8)`,
			appBExp, tid, therapistB, slotBExp, now.Add(-10*time.Minute),
			appBActive, slotBActive, now.Add(20*time.Minute)); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO media_uploads
			(id, tenant_id, staging_key, original_name, access_class, expected_mime_type, expected_size_bytes, expires_at, status, initiated_by)
			VALUES ($1, $2, $3, 'active.png', 'public', 'image/png', 1024, $4, 'reserved', $5)`,
			uploadBActive, tid, stagingKeyB, now.Add(1*time.Hour), ownerA); err != nil {
			return err
		}
		return nil
	}); err != nil {
		t.Fatalf("seed clinic B: %v", err)
	}

	// Build real executable once for CLI recovery + live supervised server tests.
	dir := t.TempDir()
	binary := filepath.Join(dir, "psychology-api")
	buildCtx, buildCancel := context.WithTimeout(ctx, 45*time.Second)
	defer buildCancel()
	if out, err := exec.CommandContext(buildCtx, "go", "build", "-o", binary, ".").CombinedOutput(); err != nil {
		t.Fatalf("build executable: %v\n%s", err, out)
	}

	baseEnv := []string{
		"ENV=test", "HOST=127.0.0.1", "PORT=0",
		"PAYMENT_MODE=mock", "STORAGE_MODE=mock", "BUYER_OTP_MODE=mock", "OUTBOX_MODE=disabled",
		"DATABASE_URL=" + os.Getenv(dbfixture.AppDSN),
		"WORKER_DATABASE_URL=" + os.Getenv(dbfixture.WorkerDSN),
		"APPEARANCE_OWNER_USER_ID=" + ownerA.String(),
	}

	// 1. Verify manual CLI subcommand `jobs run` recovers stale payments & fails cleanly on invalid job/missing DB.
	var stdout, stderr bytes.Buffer
	cliCmd := exec.CommandContext(ctx, binary, "jobs", "run", "--job=stale_payment_reconciliation")
	cliCmd.Env = baseEnv
	cliCmd.Stdout, cliCmd.Stderr = &stdout, &stderr
	if err := cliCmd.Run(); err != nil {
		t.Fatalf("manual jobs run failed: %v\nstdout=%s\nstderr=%s", err, stdout.String(), stderr.String())
	}
	var cliOut struct {
		Reports []jobs.JobReport `json:"reports"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &cliOut); err != nil {
		t.Fatalf("decode jobs run output %q: %v", stdout.String(), err)
	}
	if len(cliOut.Reports) != 1 || cliOut.Reports[0].Job != "stale_payment_reconciliation" ||
		cliOut.Reports[0].Outcome != jobs.OutcomeOK || cliOut.Reports[0].Processed < 1 {
		t.Fatalf("unexpected stale_payment_reconciliation report: %+v", cliOut.Reports)
	}

	badJob := exec.CommandContext(ctx, binary, "jobs", "run", "--job=does_not_exist")
	badJob.Env = baseEnv
	if err := badJob.Run(); err == nil {
		t.Fatal("expected unknown --job to exit non-zero")
	}
	noDB := exec.CommandContext(ctx, binary, "jobs", "run")
	noDB.Env = []string{"ENV=test"}
	if err := noDB.Run(); err == nil {
		t.Fatal("expected missing DATABASE_URL to exit non-zero")
	}

	// Verify stale payment reconciliation updated Clinic A's attempt/purchase via manual run.
	if err := store.WithTenantTx(tenantctx.With(ctx, clinicA), func(tx pgx.Tx, tid uuid.UUID) error {
		var attStatus, purStatus string
		if err := tx.QueryRow(ctx, "SELECT status FROM payment_attempts WHERE tenant_id = $1 AND id = $2", tid, attemptA).Scan(&attStatus); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, "SELECT status FROM purchases WHERE tenant_id = $1 AND id = $2", tid, purchaseA).Scan(&purStatus); err != nil {
			return err
		}
		if attStatus != "verified" || purStatus != "completed" {
			t.Fatalf("expected manual reconciliation verified/completed, got attempt=%q purchase=%q", attStatus, purStatus)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	// Seed expired workshop hold right before starting live server so workshop_hold_cleanup (not manual payment reconcile) owns its expiry + outbox event.
	if err := store.WithTenantTx(tenantctx.With(ctx, clinicA), func(tx pgx.Tx, tid uuid.UUID) error {
		_, err := tx.Exec(ctx, `INSERT INTO workshop_registrations
			(id, tenant_id, workshop_id, guest_name, guest_phone, status, expires_at, guest_lookup_hash)
			VALUES ($1, $2, $3, 'شرکت‌کننده منقضی', '09123333333', 'pending_payment', $4, 'ws-a-exp')`,
			regAExp, tid, wsA, now.Add(-5*time.Minute))
		return err
	}); err != nil {
		t.Fatalf("seed expired workshop hold: %v", err)
	}

	// 2. Start live API binary with accelerated supervised interval and verify unattended recovery + outbox + shutdown.
	logPath := filepath.Join(dir, "server.log")
	logFile, err := os.Create(logPath)
	if err != nil {
		t.Fatal(err)
	}
	defer logFile.Close()

	srvCmd := exec.Command(binary)
	srvCmd.Env = append(append([]string(nil), baseEnv...), "JOBS_INTERVAL=40ms", "JOBS_TIMEOUT=5s")
	srvCmd.Stdout, srvCmd.Stderr = logFile, logFile
	if err := srvCmd.Start(); err != nil {
		t.Fatalf("start API executable: %v", err)
	}
	exited := make(chan struct{})
	var exitErr error
	go func() {
		exitErr = srvCmd.Wait()
		close(exited)
	}()
	t.Cleanup(func() {
		select {
		case <-exited:
			return
		default:
			_ = srvCmd.Process.Kill()
			<-exited
		}
	})

	deadline := time.Now().Add(8 * time.Second)
	for time.Now().Before(deadline) {
		var readyA, readyB bool
		_ = store.WithTenantTx(tenantctx.With(ctx, clinicA), func(tx pgx.Tx, tid uuid.UUID) error {
			var appStatus, regStatus, upStatus string
			if err := tx.QueryRow(ctx, "SELECT status FROM appointments WHERE tenant_id = $1 AND id = $2", tid, appAExp).Scan(&appStatus); err != nil {
				return nil
			}
			if err := tx.QueryRow(ctx, "SELECT status FROM workshop_registrations WHERE tenant_id = $1 AND id = $2", tid, regAExp).Scan(&regStatus); err != nil {
				return nil
			}
			if err := tx.QueryRow(ctx, "SELECT status FROM media_uploads WHERE tenant_id = $1 AND id = $2", tid, uploadAExp).Scan(&upStatus); err != nil {
				return nil
			}
			readyA = appStatus == "expired" && regStatus == "expired" && upStatus == "expired"
			return nil
		})
		_ = store.WithTenantTx(tenantctx.With(ctx, clinicB), func(tx pgx.Tx, tid uuid.UUID) error {
			var appStatus string
			if err := tx.QueryRow(ctx, "SELECT status FROM appointments WHERE tenant_id = $1 AND id = $2", tid, appBExp).Scan(&appStatus); err != nil {
				return nil
			}
			readyB = appStatus == "expired"
			return nil
		})
		if readyA && readyB {
			break
		}
		time.Sleep(40 * time.Millisecond)
	}

	// Graceful SIGTERM shutdown must wait for supervisor and exit cleanly.
	if err := srvCmd.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	select {
	case <-exited:
		if exitErr != nil {
			rawLogs, _ := os.ReadFile(logPath)
			t.Fatalf("expected clean SIGTERM exit, got %v\nlogs:\n%s", exitErr, rawLogs)
		}
	case <-time.After(6 * time.Second):
		t.Fatal("executable did not shut down within 6s")
	}

	rawLogs, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	logsStr := string(rawLogs)
	for _, want := range []string{
		"appointment_expiry",
		"workshop_hold_cleanup",
		"stale_payment_reconciliation",
		"media_upload_cleanup",
		"psychology API server shutdown cleanly",
	} {
		if !strings.Contains(logsStr, want) {
			t.Fatalf("expected log substring %q in live server logs:\n%s", want, logsStr)
		}
	}

	// Assert final Clinic A & Clinic B states (scoped cleanup + non-expired controls untouched + transactional outbox emitted).
	if err := store.WithTenantTx(tenantctx.With(ctx, clinicA), func(tx pgx.Tx, tid uuid.UUID) error {
		var sAExp, sAActive, slotExpStatus, slotActStatus string
		var regExpStatus, regActStatus, upExpStatus string
		var cleanedAtSet bool
		if err := tx.QueryRow(ctx, "SELECT status FROM appointments WHERE tenant_id = $1 AND id = $2", tid, appAExp).Scan(&sAExp); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, "SELECT status FROM appointments WHERE tenant_id = $1 AND id = $2", tid, appAActive).Scan(&sAActive); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, "SELECT status FROM appointment_slots WHERE tenant_id = $1 AND id = $2", tid, slotAExp).Scan(&slotExpStatus); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, "SELECT status FROM appointment_slots WHERE tenant_id = $1 AND id = $2", tid, slotAActive).Scan(&slotActStatus); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, "SELECT status FROM workshop_registrations WHERE tenant_id = $1 AND id = $2", tid, regAExp).Scan(&regExpStatus); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, "SELECT status FROM workshop_registrations WHERE tenant_id = $1 AND id = $2", tid, regAActive).Scan(&regActStatus); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, "SELECT status, staging_cleaned_at IS NOT NULL FROM media_uploads WHERE tenant_id = $1 AND id = $2", tid, uploadAExp).Scan(&upExpStatus, &cleanedAtSet); err != nil {
			return err
		}
		if sAExp != "expired" || slotExpStatus != "available" || sAActive != "pending" || slotActStatus != "reserved" {
			t.Fatalf("clinic A appointment state mismatch: exp=(%s,%s) active=(%s,%s)", sAExp, slotExpStatus, sAActive, slotActStatus)
		}
		if regExpStatus != "expired" || regActStatus != "confirmed" {
			t.Fatalf("clinic A workshop state mismatch: exp=%s active=%s", regExpStatus, regActStatus)
		}
		if upExpStatus != "expired" || !cleanedAtSet {
			t.Fatalf("clinic A upload cleanup mismatch: status=%s staging_cleaned_at=%v", upExpStatus, cleanedAtSet)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	if err := store.WithTenantTx(tenantctx.With(ctx, clinicB), func(tx pgx.Tx, tid uuid.UUID) error {
		var sBExp, sBActive, slotBExpStatus, slotBActStatus, upBStatus string
		var cleanedAtSet bool
		if err := tx.QueryRow(ctx, "SELECT status FROM appointments WHERE tenant_id = $1 AND id = $2", tid, appBExp).Scan(&sBExp); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, "SELECT status FROM appointments WHERE tenant_id = $1 AND id = $2", tid, appBActive).Scan(&sBActive); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, "SELECT status FROM appointment_slots WHERE tenant_id = $1 AND id = $2", tid, slotBExp).Scan(&slotBExpStatus); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, "SELECT status FROM appointment_slots WHERE tenant_id = $1 AND id = $2", tid, slotBActive).Scan(&slotBActStatus); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, "SELECT status, staging_cleaned_at IS NOT NULL FROM media_uploads WHERE tenant_id = $1 AND id = $2", tid, uploadBActive).Scan(&upBStatus, &cleanedAtSet); err != nil {
			return err
		}
		if sBExp != "expired" || slotBExpStatus != "available" || sBActive != "pending" || slotBActStatus != "reserved" {
			t.Fatalf("clinic B appointment state mismatch: exp=(%s,%s) active=(%s,%s)", sBExp, slotBExpStatus, sBActive, slotBActStatus)
		}
		if upBStatus != "reserved" || cleanedAtSet {
			t.Fatalf("clinic B active upload must stay reserved, got status=%s cleaned=%v", upBStatus, cleanedAtSet)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	var outboxCount int
	if err := workerPool.QueryRow(ctx, "SELECT count(*) FROM outbox_events WHERE tenant_id = $1", clinicA).Scan(&outboxCount); err != nil {
		t.Fatal(err)
	}
	if outboxCount < 1 {
		t.Fatalf("expected transactional outbox event from workshop hold expiry for clinic A, got %d", outboxCount)
	}

	// 3. Verify concurrent duplicate worker invocations converge cleanly against live DB without panics or races.
	cfg := serverConfig{jobsInterval: 50 * time.Millisecond, jobsTimeout: 5 * time.Second, paymentMode: "mock", storageMode: "mock"}
	wsSvc := workshops.NewService(workshopsdb.New(appPool)).WithCatalogStore(store)
	paySvc := payments.NewService(paymentsdb.New(appPool), payments.NewMockPaymentProvider(), workshopsdb.New(appPool), coursesdb.New(appPool)).WithCheckoutStore(store)
	mediaSvc := media.NewServiceWithStore(store, media.NewMockStorageProvider())
	bookSvc := booking.NewService(bookingdb.New(appPool)).WithAppointmentStore(store)
	sup := buildJobSupervisor(appPool, cfg, bookSvc, wsSvc, paySvc, mediaSvc, true, slog.New(slog.NewJSONHandler(io.Discard, nil)))

	t.Log("step 3: running concurrent duplicate RunOnce passes")
	var wg sync.WaitGroup
	errs := make(chan error, 2)
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			reports, err := sup.RunOnce(ctx, "all")
			if err != nil {
				errs <- err
				return
			}
			for _, r := range reports {
				if r.Outcome != jobs.OutcomeOK && r.Outcome != jobs.OutcomeSkipped {
					errs <- errors.New("unexpected non-ok concurrent report: " + r.Job + ":" + string(r.Outcome))
					return
				}
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}
	t.Log("step 4: completed all scheduled job assertions cleanly")
}
