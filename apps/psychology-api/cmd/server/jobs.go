package main

import (
	"context"
	"encoding/json"
	"flag"
	"io"
	"log/slog"
	"net/http"
	"os"
	"time"

	"psychology/api/internal/booking"
	"psychology/api/internal/booking/bookingdb"
	"psychology/api/internal/courses/coursesdb"
	"psychology/api/internal/media"
	"psychology/api/internal/payments"
	"psychology/api/internal/payments/paymentsdb"
	"psychology/api/internal/platform/db"
	"psychology/api/internal/platform/jobs"
	"psychology/api/internal/platform/retention/retentiondb"
	"psychology/api/internal/workshops"
	"psychology/api/internal/workshops/workshopsdb"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	defaultJobBatchLimit   = int32(50)
	defaultStalePaymentAge = 15 * time.Minute
)

type pgTenantDiscovery struct {
	queries *retentiondb.Queries
}

func (d pgTenantDiscovery) ListTenantIDsForRetention(ctx context.Context, afterID pgtype.UUID, limit int32) ([]uuid.UUID, error) {
	raw, err := d.queries.ListTenantIDsForRetention(ctx, retentiondb.ListTenantIDsForRetentionParams{
		AfterID:    afterID,
		BatchLimit: limit,
	})
	if err != nil {
		return nil, err
	}
	out := make([]uuid.UUID, 0, len(raw))
	for _, id := range raw {
		if id.Valid {
			out = append(out, uuid.UUID(id.Bytes))
		}
	}
	return out, nil
}

func buildPaymentRuntime(cfg serverConfig) (payments.PaymentProvider, payments.MerchantResolver, error) {
	switch cfg.paymentMode {
	case "mock":
		return payments.NewMockPaymentProvider(), nil, nil
	case "sandbox":
		if cfg.tenantMerchants != "" {
			resolver, err := payments.NewTenantMerchantRegistryFromJSON(cfg.tenantMerchants, true, http.DefaultClient)
			if err != nil {
				return nil, nil, err
			}
			return nil, resolver, nil
		}
		return nil, payments.NewSingleMerchantRegistry(cfg.merchantID, true, http.DefaultClient), nil
	default:
		return nil, nil, nil
	}
}

func buildStorageProvider(cfg serverConfig) media.StorageProvider {
	switch cfg.storageMode {
	case "mock":
		return media.NewMockStorageProvider()
	case "s3":
		return media.NewS3StorageProvider(cfg.storage)
	default:
		return nil
	}
}

func buildJobSupervisor(
	pool *pgxpool.Pool,
	cfg serverConfig,
	bookingService *booking.Service,
	workshopsService *workshops.Service,
	paymentsService *payments.Service,
	mediaService *media.Service,
	hasStorage bool,
	logger *slog.Logger,
) *jobs.Supervisor {
	retryBackoff := min(5*time.Second, cfg.jobsInterval)
	sup := jobs.NewSupervisor(
		pgTenantDiscovery{queries: retentiondb.New(pool)},
		jobs.WithLogger(logger),
	)

	sup.Register(jobs.JobSpec{
		Name:         "appointment_expiry",
		Interval:     cfg.jobsInterval,
		RetryBackoff: retryBackoff,
		Timeout:      cfg.jobsTimeout,
		RunTenant: func(ctx context.Context, tenantID uuid.UUID, now time.Time) (int, int, error) {
			expired, err := bookingService.ExpirePendingAppointments(ctx, tenantID, now)
			return expired, 0, err
		},
	})

	sup.Register(jobs.JobSpec{
		Name:         "workshop_hold_cleanup",
		Interval:     cfg.jobsInterval,
		RetryBackoff: retryBackoff,
		Timeout:      cfg.jobsTimeout,
		RunTenant: func(ctx context.Context, tenantID uuid.UUID, now time.Time) (int, int, error) {
			expired, err := workshopsService.ExpirePendingHolds(ctx, tenantID, now, defaultJobBatchLimit)
			return expired, 0, err
		},
	})

	sup.Register(jobs.JobSpec{
		Name:         "stale_payment_reconciliation",
		Interval:     cfg.jobsInterval,
		RetryBackoff: retryBackoff,
		Timeout:      cfg.jobsTimeout,
		SkipReason: func() string {
			if paymentsService == nil || !paymentsService.HasPaymentSupport() {
				return "payment gateway disabled"
			}
			return ""
		},
		RunTenant: func(ctx context.Context, tenantID uuid.UUID, now time.Time) (int, int, error) {
			res, err := paymentsService.ReconcileStalePayments(ctx, payments.ReconcileStalePaymentsParams{
				TenantID:  tenantID,
				OlderThan: defaultStalePaymentAge,
				Limit:     defaultJobBatchLimit,
				Now:       now,
			})
			if res == nil {
				return 0, 0, err
			}
			resolved := res.ConfirmedCount + res.RefundRequired + res.FailedCount
			retryable := max(res.TransientError, res.UncertainReviewCount)
			return resolved, retryable, err
		},
	})

	sup.Register(jobs.JobSpec{
		Name:         "media_upload_cleanup",
		Interval:     cfg.jobsInterval,
		RetryBackoff: retryBackoff,
		Timeout:      cfg.jobsTimeout,
		SkipReason: func() string {
			if !hasStorage || mediaService == nil {
				return "media storage disabled"
			}
			return ""
		},
		RunTenant: func(ctx context.Context, _ uuid.UUID, _ time.Time) (int, int, error) {
			purged, err := mediaService.PurgeExpiredUploads(ctx, defaultJobBatchLimit)
			return purged, 0, err
		},
	})

	return sup
}

func runJobsCommand(args []string, _ *slog.Logger) int {
	errLogger := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	if len(args) == 0 || args[0] != "run" {
		errLogger.Error("missing or unknown jobs subcommand",
			"usage", "jobs run [--job=all|appointment_expiry|workshop_hold_cleanup|stale_payment_reconciliation|media_upload_cleanup]",
		)
		return 1
	}

	fs := flag.NewFlagSet("jobs run", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	jobName := fs.String("job", "all", "job name or all")
	if err := fs.Parse(args[1:]); err != nil || fs.NArg() > 0 {
		errLogger.Error("invalid jobs run flags",
			"usage", "jobs run [--job=all|appointment_expiry|workshop_hold_cleanup|stale_payment_reconciliation|media_upload_cleanup]",
		)
		return 1
	}

	cfg, err := loadServerConfig(os.Getenv)
	if err != nil {
		errLogger.Error("invalid server configuration", "reason", err)
		return 1
	}
	if cfg.database == nil {
		errLogger.Error("DATABASE_URL is required to run scheduled jobs")
		return 1
	}

	ctx, cancel := context.WithTimeout(context.Background(), max(2*time.Minute, cfg.jobsTimeout*4))
	defer cancel()

	pool, err := pgxpool.NewWithConfig(ctx, cfg.database)
	if err != nil {
		errLogger.Error("failed to initialize application database pool")
		return 1
	}
	defer pool.Close()

	store := db.NewStore(pool)
	workshopsStore := workshopsdb.New(pool)
	workshopsService := workshops.NewService(workshopsStore).WithCatalogStore(store)
	if cfg.paymentMode == "disabled" {
		workshopsService.DisablePaidRegistration()
	}

	paymentProvider, merchantResolver, err := buildPaymentRuntime(cfg)
	if err != nil {
		errLogger.Error("failed to initialize tenant merchants")
		return 1
	}
	paymentsStore := paymentsdb.New(pool)
	coursesStore := coursesdb.New(pool)
	paymentsService := payments.NewService(paymentsStore, paymentProvider, workshopsStore, coursesStore).
		WithCheckoutStore(store).
		WithMerchantResolver(merchantResolver)
	if paymentsService.HasPaymentSupport() {
		workshopsService.SetPaidTenantCheck(paymentsService.HasMerchant)
	}

	storageProvider := buildStorageProvider(cfg)
	mediaService := media.NewServiceWithStore(store, storageProvider)
	bookingService := booking.NewService(bookingdb.New(pool)).WithAppointmentStore(store)

	sup := buildJobSupervisor(
		pool,
		cfg,
		bookingService,
		workshopsService,
		paymentsService,
		mediaService,
		storageProvider != nil,
		errLogger,
	)

	reports, runErr := sup.RunOnce(ctx, *jobName)
	if reports != nil {
		enc := json.NewEncoder(os.Stdout)
		enc.SetEscapeHTML(false)
		if encErr := enc.Encode(map[string]any{"reports": reports}); encErr != nil {
			errLogger.Error("failed to encode job reports", "error", encErr)
			return 1
		}
	}
	if runErr != nil {
		errLogger.Error("manual job run completed with errors", "job", *jobName, "error", runErr)
		return 1
	}
	return 0
}
