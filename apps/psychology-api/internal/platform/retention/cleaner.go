package retention

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"psychology/api/internal/platform/db"
	"psychology/api/internal/platform/retention/retentiondb"
	"psychology/api/internal/platform/tenantctx"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

const (
	DefaultRetentionDays  = 90
	DefaultAuthRetention  = 24 * time.Hour
	DefaultBatchSize      = int32(500)
	DefaultTenantPageSize = int32(100)
)

// RetentionQuerier defines the sqlc-backed tenant-scoped operations used by Cleaner.
type RetentionQuerier interface {
	AnonymizeExpiredWorkshopRegistrations(ctx context.Context, arg retentiondb.AnonymizeExpiredWorkshopRegistrationsParams) (int64, error)
	CountPendingExpiredWorkshopRegistrations(ctx context.Context, arg retentiondb.CountPendingExpiredWorkshopRegistrationsParams) (int64, error)
	ScrubLegacyAppointmentNotes(ctx context.Context, arg retentiondb.ScrubLegacyAppointmentNotesParams) (int64, error)
	CountPendingLegacyAppointmentNotes(ctx context.Context, tenantID pgtype.UUID) (int64, error)
	AnonymizeExpiredAppointments(ctx context.Context, arg retentiondb.AnonymizeExpiredAppointmentsParams) (int64, error)
	CountPendingExpiredAppointments(ctx context.Context, arg retentiondb.CountPendingExpiredAppointmentsParams) (int64, error)
	PurgeExpiredBuyerOTPs(ctx context.Context, arg retentiondb.PurgeExpiredBuyerOTPsParams) (int64, error)
	CountPendingExpiredBuyerOTPs(ctx context.Context, arg retentiondb.CountPendingExpiredBuyerOTPsParams) (int64, error)
	PurgeExpiredBuyerSessions(ctx context.Context, arg retentiondb.PurgeExpiredBuyerSessionsParams) (int64, error)
	CountPendingExpiredBuyerSessions(ctx context.Context, arg retentiondb.CountPendingExpiredBuyerSessionsParams) (int64, error)
}

// TenantDiscovery lists tenant IDs for authorized per-tenant retention sweeps.
type TenantDiscovery interface {
	ListTenantIDsForRetention(ctx context.Context, arg retentiondb.ListTenantIDsForRetentionParams) ([]pgtype.UUID, error)
}

// BatchFailure records a failed retention batch for a single tenant and operation without PII.
type BatchFailure struct {
	TenantID  uuid.UUID
	Operation string
	Err       error
}

// SweepReport summarizes one retention sweep across discovered tenants.
type SweepReport struct {
	TenantsScanned          int
	RegistrationsAnonymized int64
	LegacyNotesScrubbed     int64
	AppointmentsAnonymized  int64
	OTPsPurged              int64
	SessionsPurged          int64
	BacklogRemaining        int64
	BlockedBatches          []BatchFailure
}

// Option configures optional Cleaner dependencies.
type Option func(*Cleaner)

// WithLogger sets the structured logger used for sweep summaries and batch failures.
func WithLogger(logger *slog.Logger) Option {
	return func(c *Cleaner) {
		if logger != nil {
			c.logger = logger
		}
	}
}

// WithClock overrides the UTC clock source for deterministic tests.
func WithClock(now func() time.Time) Option {
	return func(c *Cleaner) {
		if now != nil {
			c.now = now
		}
	}
}

// WithBatchSize bounds how many rows each tenant operation processes per sweep.
func WithBatchSize(limit int32) Option {
	return func(c *Cleaner) {
		if limit > 0 {
			c.batchSize = limit
		}
	}
}

// WithTenantPageSize bounds how many tenant IDs are fetched per discovery page.
func WithTenantPageSize(limit int32) Option {
	return func(c *Cleaner) {
		if limit > 0 {
			c.tenantPageSize = limit
		}
	}
}

type Cleaner struct {
	store          db.TenantTransactor
	discovery      TenantDiscovery
	querier        RetentionQuerier
	logger         *slog.Logger
	now            func() time.Time
	batchSize      int32
	tenantPageSize int32
}

// NewCleanerWithStore constructs a production retention cleaner bound to Store.WithTenantTx
// for RLS-enforced tenant sweeps and authorized tenant discovery.
func NewCleanerWithStore(store db.TenantTransactor, discoveryDB retentiondb.DBTX, opts ...Option) *Cleaner {
	var discovery TenantDiscovery
	if discoveryDB != nil {
		discovery = retentiondb.New(discoveryDB)
	}
	c := &Cleaner{
		store:          store,
		discovery:      discovery,
		logger:         slog.Default(),
		now:            func() time.Time { return time.Now().UTC() },
		batchSize:      DefaultBatchSize,
		tenantPageSize: DefaultTenantPageSize,
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// NewCleanerWithQuerier constructs a retention cleaner backed by in-memory/mock interfaces for unit tests.
func NewCleanerWithQuerier(querier RetentionQuerier, discovery TenantDiscovery, opts ...Option) *Cleaner {
	c := &Cleaner{
		querier:        querier,
		discovery:      discovery,
		logger:         slog.Default(),
		now:            func() time.Time { return time.Now().UTC() },
		batchSize:      DefaultBatchSize,
		tenantPageSize: DefaultTenantPageSize,
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// RunSweep executes one bounded, tenant-scoped retention sweep across all discovered tenants.
func (c *Cleaner) RunSweep(ctx context.Context, retentionDays int) (SweepReport, error) {
	var report SweepReport
	if c.discovery == nil || (c.store == nil && c.querier == nil) {
		return report, errors.New("retention cleaner is missing store/querier or tenant discovery")
	}
	if retentionDays <= 0 {
		retentionDays = DefaultRetentionDays
	}

	now := c.now().UTC()
	dataCutoff := pgtype.Timestamptz{Time: now.AddDate(0, 0, -retentionDays), Valid: true}
	authCutoff := pgtype.Timestamptz{Time: now.Add(-DefaultAuthRetention), Valid: true}

	afterID := uuid.Nil
	for {
		page, err := c.discovery.ListTenantIDsForRetention(ctx, retentiondb.ListTenantIDsForRetentionParams{
			AfterID:    pgtype.UUID{Bytes: afterID, Valid: true},
			BatchLimit: c.tenantPageSize,
		})
		if err != nil {
			c.logger.ErrorContext(ctx, "retention tenant discovery failed",
				"operation", "discover_tenants",
				"error", err,
			)
			return report, fmt.Errorf("discover tenants for retention: %w", err)
		}
		if len(page) == 0 {
			break
		}

		for _, rawTenantID := range page {
			if !rawTenantID.Valid {
				continue
			}
			tenantID := uuid.UUID(rawTenantID.Bytes)
			if tenantID == uuid.Nil {
				continue
			}
			afterID = tenantID
			report.TenantsScanned++
			c.sweepTenant(ctx, tenantID, dataCutoff, authCutoff, &report)
		}

		if int32(len(page)) < c.tenantPageSize {
			break
		}
	}

	if len(report.BlockedBatches) > 0 {
		errs := make([]error, 0, len(report.BlockedBatches))
		for _, bf := range report.BlockedBatches {
			errs = append(errs, fmt.Errorf("tenant %s %s: %w", bf.TenantID, bf.Operation, bf.Err))
		}
		c.logger.ErrorContext(ctx, "retention sweep completed with blocked batches",
			"tenants_scanned", report.TenantsScanned,
			"registrations_anonymized", report.RegistrationsAnonymized,
			"legacy_notes_scrubbed", report.LegacyNotesScrubbed,
			"appointments_anonymized", report.AppointmentsAnonymized,
			"otps_purged", report.OTPsPurged,
			"sessions_purged", report.SessionsPurged,
			"backlog_remaining", report.BacklogRemaining,
			"blocked_batches", len(report.BlockedBatches),
		)
		return report, errors.Join(errs...)
	}

	c.logger.InfoContext(ctx, "retention sweep completed",
		"tenants_scanned", report.TenantsScanned,
		"registrations_anonymized", report.RegistrationsAnonymized,
		"legacy_notes_scrubbed", report.LegacyNotesScrubbed,
		"appointments_anonymized", report.AppointmentsAnonymized,
		"otps_purged", report.OTPsPurged,
		"sessions_purged", report.SessionsPurged,
		"backlog_remaining", report.BacklogRemaining,
	)
	return report, nil
}

func (c *Cleaner) sweepTenant(ctx context.Context, tenantID uuid.UUID, dataCutoff, authCutoff pgtype.Timestamptz, report *SweepReport) {
	tidPg := pgtype.UUID{Bytes: tenantID, Valid: true}

	c.runTenantOp(ctx, tenantID, "workshop_registrations", report, func(q RetentionQuerier) (int64, int64, error) {
		affected, err := q.AnonymizeExpiredWorkshopRegistrations(ctx, retentiondb.AnonymizeExpiredWorkshopRegistrationsParams{
			TenantID:   tidPg,
			Cutoff:     dataCutoff,
			BatchLimit: c.batchSize,
		})
		if err != nil {
			return 0, 0, err
		}
		remaining, err := q.CountPendingExpiredWorkshopRegistrations(ctx, retentiondb.CountPendingExpiredWorkshopRegistrationsParams{
			TenantID: tidPg,
			Cutoff:   dataCutoff,
		})
		return affected, remaining, err
	}, &report.RegistrationsAnonymized)

	c.runTenantOp(ctx, tenantID, "appointment_legacy_notes", report, func(q RetentionQuerier) (int64, int64, error) {
		affected, err := q.ScrubLegacyAppointmentNotes(ctx, retentiondb.ScrubLegacyAppointmentNotesParams{
			TenantID:   tidPg,
			BatchLimit: c.batchSize,
		})
		if err != nil {
			return 0, 0, err
		}
		remaining, err := q.CountPendingLegacyAppointmentNotes(ctx, tidPg)
		return affected, remaining, err
	}, &report.LegacyNotesScrubbed)

	c.runTenantOp(ctx, tenantID, "appointments", report, func(q RetentionQuerier) (int64, int64, error) {
		affected, err := q.AnonymizeExpiredAppointments(ctx, retentiondb.AnonymizeExpiredAppointmentsParams{
			TenantID:   tidPg,
			Cutoff:     dataCutoff,
			BatchLimit: c.batchSize,
		})
		if err != nil {
			return 0, 0, err
		}
		remaining, err := q.CountPendingExpiredAppointments(ctx, retentiondb.CountPendingExpiredAppointmentsParams{
			TenantID: tidPg,
			Cutoff:   dataCutoff,
		})
		return affected, remaining, err
	}, &report.AppointmentsAnonymized)

	c.runTenantOp(ctx, tenantID, "buyer_otp_codes", report, func(q RetentionQuerier) (int64, int64, error) {
		affected, err := q.PurgeExpiredBuyerOTPs(ctx, retentiondb.PurgeExpiredBuyerOTPsParams{
			TenantID:   tidPg,
			Cutoff:     authCutoff,
			BatchLimit: c.batchSize,
		})
		if err != nil {
			return 0, 0, err
		}
		remaining, err := q.CountPendingExpiredBuyerOTPs(ctx, retentiondb.CountPendingExpiredBuyerOTPsParams{
			TenantID: tidPg,
			Cutoff:   authCutoff,
		})
		return affected, remaining, err
	}, &report.OTPsPurged)

	c.runTenantOp(ctx, tenantID, "buyer_sessions", report, func(q RetentionQuerier) (int64, int64, error) {
		affected, err := q.PurgeExpiredBuyerSessions(ctx, retentiondb.PurgeExpiredBuyerSessionsParams{
			TenantID:   tidPg,
			Cutoff:     authCutoff,
			BatchLimit: c.batchSize,
		})
		if err != nil {
			return 0, 0, err
		}
		remaining, err := q.CountPendingExpiredBuyerSessions(ctx, retentiondb.CountPendingExpiredBuyerSessionsParams{
			TenantID: tidPg,
			Cutoff:   authCutoff,
		})
		return affected, remaining, err
	}, &report.SessionsPurged)
}

func (c *Cleaner) runTenantOp(
	ctx context.Context,
	tenantID uuid.UUID,
	operation string,
	report *SweepReport,
	fn func(RetentionQuerier) (affected int64, remaining int64, err error),
	counter *int64,
) {
	var affected, remaining int64
	var err error
	if c.store != nil {
		err = c.store.WithTenantTx(tenantctx.With(ctx, tenantID), func(tx pgx.Tx, _ uuid.UUID) error {
			var opErr error
			affected, remaining, opErr = fn(retentiondb.New(tx))
			return opErr
		})
	} else {
		affected, remaining, err = fn(c.querier)
	}

	if err != nil {
		report.BlockedBatches = append(report.BlockedBatches, BatchFailure{
			TenantID:  tenantID,
			Operation: operation,
			Err:       err,
		})
		c.logger.ErrorContext(ctx, "retention tenant batch failed",
			"tenant_id", tenantID.String(),
			"operation", operation,
			"error", err,
		)
		return
	}

	*counter += affected
	report.BacklogRemaining += remaining
}

// RunPeriodic starts a background loop that runs tenant-scoped retention sweeps periodically.
func (c *Cleaner) RunPeriodic(ctx context.Context, interval time.Duration, retentionDays int) {
	if interval <= 0 {
		interval = 1 * time.Hour
	}
	if retentionDays <= 0 {
		retentionDays = DefaultRetentionDays
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if _, err := c.RunSweep(ctx, retentionDays); err != nil && ctx.Err() == nil {
				c.logger.ErrorContext(ctx, "periodic retention sweep failed", "error", err)
			}
		}
	}
}
