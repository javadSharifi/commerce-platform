package main

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"psychology/api/internal/platform/migrate"
	"psychology/api/internal/settings/settingsdb"
	"psychology/api/migrations"

	"github.com/jackc/pgx/v5/pgxpool"
)

func expectedMigrationVersion() int64 {
	list, err := migrate.Load(migrations.Files)
	if err != nil {
		return 0
	}
	return migrate.LatestVersion(list)
}

func runtimeHandler(router http.Handler, cfg serverConfig, database, worker *pgxpool.Pool) http.Handler {
	expectedVersion := expectedMigrationVersion()
	dbRole := "unconfigured"
	if cfg.database != nil && cfg.database.ConnConfig.User != "" {
		dbRole = cfg.database.ConnConfig.User
	}
	workerRole := "disabled"
	if cfg.outboxMode != "disabled" && cfg.worker != nil && cfg.worker.ConnConfig.User != "" {
		workerRole = cfg.worker.ConnConfig.User
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		dbStatus := "unconfigured"
		schemaVersion := "unmigrated"
		if database != nil {
			dbStatus, schemaVersion = checkDatabaseAndMigrations(ctx, database, settingsdb.New(database).CheckRuntimeSchema, expectedVersion)
		}
		workerStatus := "disabled"
		if cfg.outboxMode != "disabled" {
			workerStatus = "unavailable"
			if worker != nil && worker.Ping(ctx) == nil {
				workerStatus = "ready"
			}
		}
		status, name := http.StatusOK, "ready"
		if dbStatus != "ready" || workerStatus == "unavailable" {
			status, name = http.StatusServiceUnavailable, "not_ready"
		}
		checkout := "disabled"
		if cfg.paymentMode != "disabled" && cfg.otpMode != "disabled" {
			checkout = cfg.paymentMode
		}
		writeRuntimeJSON(w, status, map[string]string{
			"status":                  name,
			"database":                dbStatus,
			"database_role":           dbRole,
			"schema_version":          schemaVersion,
			"expected_schema_version": migrate.FormatVersion(expectedVersion),
			"outbox_worker":           workerStatus,
			"worker_role":             workerRole,
			"payment":                 cfg.paymentMode,
			"buyer_otp":               cfg.otpMode,
			"storage":                 cfg.storageMode,
			"course_checkout":         checkout,
		})
	})
	mux.Handle("/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if database == nil && r.URL.Path != "/v1/health" &&
			(strings.HasPrefix(r.URL.Path, "/v1/") || strings.HasPrefix(r.URL.Path, "/callbacks/")) {
			writeRuntimeJSON(w, http.StatusServiceUnavailable, map[string]string{
				"code": "DATABASE_UNAVAILABLE", "message": "پایگاه دادهٔ سرویس در دسترس نیست.",
			})
			return
		}
		router.ServeHTTP(w, r)
	}))
	return mux
}

func checkDatabase(ctx context.Context, ping func(context.Context) error, checkSchema func(context.Context) (bool, error)) string {
	if err := ping(ctx); err != nil {
		return "unavailable"
	}
	compatible, err := checkSchema(ctx)
	if err != nil || !compatible {
		return "schema_incompatible"
	}
	return "ready"
}

func checkDatabaseAndMigrations(ctx context.Context, pool *pgxpool.Pool, checkSchema func(context.Context) (bool, error), expectedVersion int64) (string, string) {
	if err := pool.Ping(ctx); err != nil {
		return "unavailable", "unavailable"
	}
	migStatus, err := migrate.ReadStatus(ctx, pool, expectedVersion)
	if err != nil {
		return "schema_incompatible", "unknown"
	}
	versionLabel := "unmigrated"
	if migStatus.Exists {
		versionLabel = migrate.FormatVersion(migStatus.Version)
		if migStatus.Dirty {
			versionLabel += "-dirty"
		}
	}
	if !migStatus.Compatible {
		return "schema_incompatible", versionLabel
	}
	compatible, err := checkSchema(ctx)
	if err != nil || !compatible {
		return "schema_incompatible", versionLabel
	}
	return "ready", versionLabel
}

func writeRuntimeJSON(w http.ResponseWriter, status int, body map[string]string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "private, no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
