package main

import (
	"context"
	"encoding/json"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"psychology/api/internal/auth"
	"psychology/api/internal/auth/authdb"
	"psychology/api/internal/blog"
	"psychology/api/internal/booking"
	"psychology/api/internal/booking/bookingdb"
	"psychology/api/internal/courses"
	"psychology/api/internal/courses/coursesdb"
	"psychology/api/internal/domain"
	"psychology/api/internal/domain/domaindb"
	"psychology/api/internal/media"
	"psychology/api/internal/payments"
	"psychology/api/internal/payments/paymentsdb"
	"psychology/api/internal/platform/cache"
	"psychology/api/internal/platform/db"
	"psychology/api/internal/platform/jobs"
	"psychology/api/internal/platform/migrate"
	"psychology/api/internal/platform/retention"
	"psychology/api/internal/reports"
	"psychology/api/internal/settings"
	"psychology/api/internal/settings/settingsdb"
	"psychology/api/internal/workshops"
	"psychology/api/internal/workshops/workshopsdb"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func setupRouter(
	authHandler *auth.Handler,
	bookingHandler *booking.Handler,
	coursesHandler *courses.Handler,
	reportsHandler *reports.Handler,
	settingsHandler *settings.Handler,
	workshopsHandler *workshops.Handler,
	paymentsHandler *payments.Handler,
	blogHandler *blog.Handler,
	mediaHandler *media.Handler,
) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)

	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"status": "ok",
		})
	})

	// Unified standard: All API routes mounted under /v1 (AP-01 / PSY-5)
	r.Route("/v1", func(v1 chi.Router) {
		v1.Get("/health", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(map[string]string{
				"status": "ok",
			})
		})

		if authHandler != nil {
			authHandler.MountRoutes(v1)
		}
		if bookingHandler != nil {
			bookingHandler.MountRoutes(v1)
		}
		if coursesHandler != nil {
			coursesHandler.MountRoutes(v1)
		}
		if settingsHandler != nil {
			settingsHandler.MountRoutes(v1)
		}
		if workshopsHandler != nil {
			workshopsHandler.MountRoutes(v1)
		}
		if paymentsHandler != nil {
			paymentsHandler.MountRoutes(v1)
		}
		if blogHandler != nil {
			blogHandler.MountRoutes(v1)
		}
		if mediaHandler != nil {
			mediaHandler.MountRoutes(v1)
		}
		if reportsHandler != nil {
			reportsHandler.MountRoutes(v1)
		}
	})

	// Also support root callbacks for external payment gateways if contacted at /callbacks directly
	if paymentsHandler != nil {
		paymentsHandler.MountRoutes(r)
	}

	return r
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	if len(os.Args) > 1 && os.Args[1] == "migrate" {
		os.Exit(runMigrateCommand(os.Args[2:], logger))
	}
	if len(os.Args) > 1 && os.Args[1] == "jobs" {
		os.Exit(runJobsCommand(os.Args[2:], logger))
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := loadServerConfig(os.Getenv)
	if err != nil {
		logger.Error("invalid server configuration", "reason", err)
		os.Exit(1)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	var (
		authHandler      *auth.Handler
		bookingHandler   *booking.Handler
		coursesHandler   *courses.Handler
		reportsHandler   *reports.Handler
		settingsHandler  *settings.Handler
		workshopsHandler *workshops.Handler
		paymentsHandler  *payments.Handler
		blogHandler      *blog.Handler
		mediaHandler     *media.Handler
		pool             *pgxpool.Pool
		workerPool       *pgxpool.Pool
		jobSupervisor    *jobs.Supervisor
	)

	if cfg.database != nil {
		pool, err = pgxpool.NewWithConfig(ctx, cfg.database)
		if err != nil {
			logger.Error("failed to initialize application database pool")
			os.Exit(1)
		}
		defer pool.Close()

		store := db.NewStore(pool)
		domainResolver := domain.NewResolver(domaindb.New(pool))
		authService := auth.NewServiceWithStore(authdb.New(pool), store)
		authHandler = auth.NewHandler(authService)

		settingsService := settings.NewServiceWithStore(store)
		settingsHandler = settings.NewHandler(settingsService, domainResolver, authService)
		if cfg.appearanceOwner != uuid.Nil {
			settingsHandler.SetAppearanceOwnerUserID(cfg.appearanceOwner)
		}

		workshopsStore := workshopsdb.New(pool)
		workshopsService := workshops.NewService(workshopsStore).WithCatalogStore(store)
		if cfg.paymentMode == "disabled" {
			workshopsService.DisablePaidRegistration()
		}
		workshopsHandler = workshops.NewHandler(workshopsService, domainResolver, authService)

		paymentProvider, merchantResolver, err := buildPaymentRuntime(cfg)
		if err != nil {
			logger.Error("failed to initialize tenant merchants")
			os.Exit(1)
		}

		paymentsStore := paymentsdb.New(pool)
		coursesStore := coursesdb.New(pool)
		paymentsService := payments.NewService(paymentsStore, paymentProvider, workshopsStore, coursesStore).
			WithCheckoutStore(store).
			WithMerchantResolver(merchantResolver)
		paymentsHandler = payments.NewHandler(paymentsService, domainResolver, authService)
		if paymentsService.HasPaymentSupport() {
			workshopsHandler.SetPaymentService(paymentsService)
			workshopsService.SetPaidTenantCheck(paymentsService.HasMerchant)
		}

		blogService := blog.NewServiceWithStore(store)
		blogHandler = blog.NewHandler(blogService, domainResolver, authService)

		storageProvider := buildStorageProvider(cfg)
		mediaService := media.NewServiceWithStore(store, storageProvider)
		mediaHandler = media.NewHandler(mediaService, domainResolver, authService)

		bookingStore := bookingdb.New(pool)
		bookingService := booking.NewService(bookingStore).WithAppointmentStore(store)
		bookingHandler = booking.NewHandler(bookingService, domainResolver, authService).WithPublicStore(store)

		var otpSender courses.OTPSender
		if cfg.otpMode == "mock" {
			otpSender = courses.NewMockOTPSender()
		}
		var signer courses.MediaStreamSigner
		if storageProvider != nil {
			signer = mediaService
		}
		buyerSvc := courses.NewBuyerServiceWithStore(store, otpSender, signer)
		adminSvc := courses.NewAdminCourseServiceWithStore(store)
		coursesHandler = courses.NewHandler(buyerSvc, adminSvc, domainResolver, authService)
		if paymentProvider != nil && otpSender != nil {
			coursesHandler.SetPaymentService(paymentsService)
		}

		reportsService := reports.NewServiceWithStore(store)
		reportsHandler = reports.NewHandler(reportsService, domainResolver, authService)

		if cfg.outboxMode != "disabled" {
			workerPool, err = pgxpool.NewWithConfig(ctx, cfg.worker)
			if err != nil {
				logger.Error("failed to initialize outbox database pool")
				os.Exit(1)
			}
			defer workerPool.Close()
			var purger cache.CDNPurger
			if cfg.outboxMode == "mock" {
				purger = cache.NewProxyPurger(cache.NewEdgeCacheProxy(time.Minute))
			} else {
				purger = cache.NewArvanCloudPurger(cfg.outboxKey, nil)
			}
			outboxWorker := cache.NewOutboxWorker(workerPool, purger, cache.WithLogger(logger))
			go outboxWorker.Run(ctx, 3*time.Second)
		}

		// Start background Data Retention cleaner (90-day anonymization, legacy note scrub & OTP/session cleanup)
		retentionCleaner := retention.NewCleanerWithStore(store, pool, retention.WithLogger(logger))
		go func() {
			logger.Info("starting background data retention cleaner")
			retentionCleaner.RunPeriodic(ctx, 1*time.Hour, retention.DefaultRetentionDays)
		}()

		jobSupervisor = buildJobSupervisor(
			pool,
			cfg,
			bookingService,
			workshopsService,
			paymentsService,
			mediaService,
			storageProvider != nil,
			logger,
		)
		if !cfg.jobsDisabled {
			jobSupervisor.Start(ctx)
		}
	}

	router := setupRouter(
		authHandler,
		bookingHandler,
		coursesHandler,
		reportsHandler,
		settingsHandler,
		workshopsHandler,
		paymentsHandler,
		blogHandler,
		mediaHandler,
	)

	srv := &http.Server{
		Addr:              net.JoinHostPort(os.Getenv("HOST"), port),
		Handler:           runtimeHandler(router, cfg, pool, workerPool),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	expectedVersion := expectedMigrationVersion()
	dbRole := "unconfigured"
	if cfg.database != nil && cfg.database.ConnConfig.User != "" {
		dbRole = cfg.database.ConnConfig.User
	}
	workerRole := "disabled"
	if cfg.outboxMode != "disabled" && cfg.worker != nil && cfg.worker.ConnConfig.User != "" {
		workerRole = cfg.worker.ConnConfig.User
	}
	schemaStatus, schemaVersion := "unconfigured", "unmigrated"
	if pool != nil {
		probeCtx, probeCancel := context.WithTimeout(ctx, 2*time.Second)
		schemaStatus, schemaVersion = checkDatabaseAndMigrations(probeCtx, pool, settingsdb.New(pool).CheckRuntimeSchema, expectedVersion)
		probeCancel()
	}

	listener, err := net.Listen("tcp", srv.Addr)
	if err != nil {
		logger.Error("server failed to listen", "error", err)
		os.Exit(1)
	}
	serverErr := make(chan error, 1)
	go func() {
		logger.Info("starting psychology API server with unified /v1 routing and standard timeouts",
			"port", port,
			"address", listener.Addr().String(),
			"database_role", dbRole,
			"worker_role", workerRole,
			"database_status", schemaStatus,
			"schema_version", schemaVersion,
			"expected_schema_version", migrate.FormatVersion(expectedVersion),
		)
		if err := srv.Serve(listener); err != nil && err != http.ErrServerClosed {
			serverErr <- err
		}
	}()

	select {
	case err := <-serverErr:
		logger.Error("server failed to start", "error", err)
		os.Exit(1)
	case <-ctx.Done():
		logger.Info("shutting down psychology API server gracefully...")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			logger.Error("server forced to shutdown", "error", err)
			os.Exit(1)
		}
		if jobSupervisor != nil {
			if err := jobSupervisor.Wait(shutdownCtx); err != nil {
				logger.Error("background job supervisor forced to stop", "error", err)
				os.Exit(1)
			}
		}
		logger.Info("psychology API server shutdown cleanly")
	}
}
