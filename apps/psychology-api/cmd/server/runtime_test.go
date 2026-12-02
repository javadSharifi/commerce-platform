package main

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"psychology/api/internal/platform/migrate"
	"psychology/api/internal/settings/settingsdb"
	"psychology/api/internal/testsupport/dbfixture"
	"psychology/api/migrations"

	"github.com/google/uuid"
)

func checkRuntimeContract(t *testing.T, tenant, owner uuid.UUID, host string) {
	t.Helper()
	t.Run("missing or unreachable database keeps liveness independent", func(t *testing.T) {
		listener, err := net.Listen("tcp4", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		closedAddress := listener.Addr().String()
		if err := listener.Close(); err != nil {
			t.Fatal(err)
		}
		for _, tc := range []struct{ url, state string }{
			{"", "unconfigured"},
			{"postgres://fixture@" + closedAddress + "/fixture?sslmode=disable", "unavailable"},
		} {
			_, serve := startFixtureServer(t, owner.String(), "DATABASE_URL="+tc.url, "OUTBOX_MODE=disabled")
			for _, path := range []string{"/healthz", "/readyz"} {
				rec := httptest.NewRecorder()
				serve(rec, httptest.NewRequest(http.MethodGet, path, nil))
				if path == "/healthz" && rec.Code != http.StatusOK {
					t.Errorf("%s liveness: %d", tc.state, rec.Code)
				}
				if path == "/readyz" && (rec.Code != http.StatusServiceUnavailable || !strings.Contains(rec.Body.String(), `"database":"`+tc.state+`"`)) {
					t.Errorf("%s readiness: %d %s", tc.state, rec.Code, rec.Body)
				}
			}
		}
	})

	t.Run("runtime probe rejects the schema before membership discovery", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		pool := dbfixture.Connect(t, dbfixture.AdminDSN, "phase1_admin")
		tx, err := pool.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer func() {
			if err := tx.Rollback(context.Background()); err != nil {
				t.Error(err)
			}
		}()
		probe := settingsdb.New(tx).CheckRuntimeSchema
		if status := checkDatabase(ctx, tx.Conn().Ping, probe); status != "ready" {
			t.Fatalf("migrated schema: %s", status)
		}
		if _, err := tx.Exec(ctx, "DROP POLICY panel_membership_discovery ON memberships"); err != nil {
			t.Fatal(err)
		}
		if status := checkDatabase(ctx, tx.Conn().Ping, probe); status != "schema_incompatible" {
			t.Errorf("schema without the latest migration: %s", status)
		}
	})

	t.Run("readiness and logs expose schema version and roles without secrets", func(t *testing.T) {
		migrationsList, err := migrate.Load(migrations.Files)
		if err != nil {
			t.Fatal(err)
		}
		expected := migrate.LatestVersion(migrationsList)

		dir := t.TempDir()
		binary := filepath.Join(dir, "psychology-api")
		build := exec.Command("go", "build", "-o", binary, ".")
		if output, err := build.CombinedOutput(); err != nil {
			t.Fatalf("build API executable: %v\n%s", err, output)
		}

		// Runtime migrate subcommand must refuse runtime app_user credentials.
		cmdDeny := exec.Command(binary, "migrate", "up")
		cmdDeny.Env = []string{"MIGRATION_DATABASE_URL=" + os.Getenv(dbfixture.AppDSN)}
		if out, err := cmdDeny.CombinedOutput(); err == nil {
			t.Fatalf("expected migrate up as app_user to fail, got success:\n%s", out)
		}

		// Migrate status as release identity succeeds and exposes version without secrets.
		cmdStatus := exec.Command(binary, "migrate", "status")
		cmdStatus.Env = []string{"MIGRATION_DATABASE_URL=" + os.Getenv(dbfixture.AdminDSN)}
		out, err := cmdStatus.CombinedOutput()
		if err != nil {
			t.Fatalf("migrate status failed: %v\n%s", err, out)
		}
		statusLog := string(out)
		if !strings.Contains(statusLog, `"expected_version":`) || !strings.Contains(statusLog, `"role":"phase1_admin"`) {
			t.Fatalf("expected version and role in migrate status log, got:\n%s", statusLog)
		}
		if strings.Contains(statusLog, "postgres://") {
			t.Fatalf("migrate status leaked DSN:\n%s", statusLog)
		}

		// Readiness returns 200 and schema_version + database_role + worker_role when migrated.
		_, logPath, serve := startFixtureServerWithLog(t, owner.String())
		rec := httptest.NewRecorder()
		serve(rec, httptest.NewRequest(http.MethodGet, "/readyz", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("expected /readyz 200, got %d: %s", rec.Code, rec.Body.String())
		}
		var readyBody map[string]string
		if err := json.Unmarshal(rec.Body.Bytes(), &readyBody); err != nil {
			t.Fatal(err)
		}
		if readyBody["database"] != "ready" || readyBody["database_role"] != "app_user" ||
			readyBody["worker_role"] != "worker_user" || readyBody["expected_schema_version"] != migrate.FormatVersion(expected) ||
			readyBody["schema_version"] != migrate.FormatVersion(expected) {
			t.Fatalf("unexpected /readyz payload: %+v", readyBody)
		}
		logBytes, err := os.ReadFile(logPath)
		if err != nil {
			t.Fatal(err)
		}
		startupLog := string(logBytes)
		for _, want := range []string{
			`"database_role":"app_user"`,
			`"worker_role":"worker_user"`,
			`"schema_version":"` + migrate.FormatVersion(expected) + `"`,
			`"expected_schema_version":"` + migrate.FormatVersion(expected) + `"`,
		} {
			if !strings.Contains(startupLog, want) {
				t.Fatalf("startup log missing %s:\n%s", want, startupLog)
			}
		}
		if strings.Contains(startupLog, "postgres://") {
			t.Fatalf("startup log leaked DSN:\n%s", startupLog)
		}
	})

	t.Run("pilot reports disabled providers before creating a paid hold", func(t *testing.T) {
		ctx := context.Background()
		admin := dbfixture.Connect(t, dbfixture.AdminDSN, "phase1_admin")
		workshop := uuid.New()
		if _, err := admin.Exec(ctx, `INSERT INTO workshops (id,tenant_id,title,slug,instructor_name,location,
			starts_at,ends_at,registration_deadline,capacity,price_rials,status)
			VALUES ($1,$2,'Fixture paid workshop',$3,'Instructor','Tehran',now()+interval '2 days',
			now()+interval '3 days',now()+interval '1 day',1,90001,'published')`, workshop, tenant, workshop.String()); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			_, _ = admin.Exec(context.Background(), "DELETE FROM workshops WHERE tenant_id=$1 AND id=$2", tenant, workshop)
		})
		_, serve := startFixtureServer(t, owner.String(), "ENV=production", "PAYMENT_MODE=disabled", "OUTBOX_MODE=disabled",
			"BUYER_OTP_MODE=disabled", "STORAGE_MODE=disabled", "S3_ENDPOINT=", "S3_BUCKET=", "S3_REGION=", "S3_ACCESS_KEY=", "S3_SECRET_KEY=")
		for _, tc := range []struct{ method, path, body, code string }{
			{http.MethodPost, "/v1/account/auth/otp/send", `{"phone":"09120001080"}`, "BUYER_OTP_UNAVAILABLE"},
			{http.MethodPost, "/v1/account/auth/otp/verify", `{"phone":"09120001080","code":"123456"}`, "BUYER_OTP_UNAVAILABLE"},
			{http.MethodPost, "/v1/public/courses/fixture/checkout", `{}`, "PAYMENT_UNAVAILABLE"},
			{http.MethodPost, "/v1/public/workshops/" + workshop.String() + "/register", `{"guest_name":"Fixture guest","guest_phone":"09120001080"}`, "PAYMENT_UNAVAILABLE"},
			{http.MethodGet, "/callbacks/payments/zarinpal", "", "PAYMENT_UNAVAILABLE"},
			{http.MethodGet, "/v1/public/media/" + uuid.NewString() + "/image", "", "STORAGE_UNAVAILABLE"},
		} {
			req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
			req.Host = host
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			serve(rec, req)
			if rec.Code != http.StatusServiceUnavailable || !strings.Contains(rec.Body.String(), tc.code) ||
				!strings.Contains(rec.Header().Get("Cache-Control"), "no-store") {
				t.Errorf("%s: %d %s", tc.path, rec.Code, rec.Body)
			}
		}
		var registrations, challenges int
		if err := admin.QueryRow(ctx, `SELECT
			(SELECT count(*) FROM workshop_registrations WHERE tenant_id=$1 AND workshop_id=$2),
			(SELECT count(*) FROM buyer_otp_codes WHERE tenant_id=$1 AND phone='09120001080')`, tenant, workshop).
			Scan(&registrations, &challenges); err != nil || registrations != 0 || challenges != 0 {
			t.Fatalf("disabled capabilities left registrations=%d, OTP challenges=%d (%v)", registrations, challenges, err)
		}
	})
}
