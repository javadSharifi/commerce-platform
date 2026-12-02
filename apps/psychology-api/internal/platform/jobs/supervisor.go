package jobs

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"psychology/api/internal/platform/tenantctx"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

type JobOutcome string

const (
	OutcomeOK             JobOutcome = "ok"
	OutcomePartialFailure JobOutcome = "partial_failure"
	OutcomeFailed         JobOutcome = "failed"
	OutcomeCancelled      JobOutcome = "cancelled"
	OutcomeSkipped        JobOutcome = "skipped"

	defaultInterval       = 1 * time.Minute
	defaultTimeout        = 30 * time.Second
	defaultRetryBackoff   = 5 * time.Second
	defaultTenantPageSize = int32(100)
)

// TenantDiscovery enumerates tenant IDs in deterministic pages.
type TenantDiscovery interface {
	ListTenantIDsForRetention(ctx context.Context, afterID pgtype.UUID, limit int32) ([]uuid.UUID, error)
}

// TenantFailure captures a per-tenant job failure without leaking PII.
type TenantFailure struct {
	TenantID uuid.UUID `json:"tenant_id"`
	Err      string    `json:"error"`
}

// JobReport describes a single sweep of one registered background job.
type JobReport struct {
	Job             string          `json:"job"`
	StartedAt       time.Time       `json:"started_at"`
	CompletedAt     time.Time       `json:"completed_at"`
	DurationMs      int64           `json:"duration_ms"`
	TenantsScanned  int             `json:"tenants_scanned"`
	Processed       int             `json:"processed"`
	RetryableErrors int             `json:"retryable_errors"`
	BlockedTenants  []TenantFailure `json:"blocked_tenants,omitempty"`
	Outcome         JobOutcome      `json:"outcome"`
	Error           string          `json:"error,omitempty"`
}

// JobStatus provides an observable snapshot of the latest run for one job.
type JobStatus struct {
	Name                string     `json:"name"`
	Running             bool       `json:"running"`
	LastStartedAt       time.Time  `json:"last_started_at,omitempty"`
	LastCompletedAt     time.Time  `json:"last_completed_at,omitempty"`
	LastOutcome         JobOutcome `json:"last_outcome,omitempty"`
	LastError           string     `json:"last_error,omitempty"`
	LastProcessed       int        `json:"last_processed"`
	LastRetryableErrors int        `json:"last_retryable_errors"`
	LastBlockedCount    int        `json:"last_blocked_count"`
	ConsecutiveFailures int        `json:"consecutive_failures"`
}

// JobSpec configures one independent periodic background job.
type JobSpec struct {
	Name         string
	Interval     time.Duration
	RetryBackoff time.Duration
	Timeout      time.Duration
	RunOnStart   bool
	SkipReason   func() string
	RunTenant    func(ctx context.Context, tenantID uuid.UUID, now time.Time) (processed int, retryableErrors int, err error)
}

type jobEntry struct {
	spec   JobSpec
	runMu  sync.Mutex
	status JobStatus
}

// Option customizes a Supervisor.
type Option func(*Supervisor)

func WithLogger(logger *slog.Logger) Option {
	return func(s *Supervisor) {
		if logger != nil {
			s.logger = logger
		}
	}
}

func WithClock(now func() time.Time) Option {
	return func(s *Supervisor) {
		if now != nil {
			s.now = now
		}
	}
}

func WithTenantPageSize(limit int32) Option {
	return func(s *Supervisor) {
		if limit > 0 {
			s.tenantPageSize = limit
		}
	}
}

// Supervisor schedules, runs, observes, and cleanly shuts down independent tenant-scoped jobs.
type Supervisor struct {
	discovery      TenantDiscovery
	logger         *slog.Logger
	now            func() time.Time
	tenantPageSize int32

	mu      sync.RWMutex
	entries []*jobEntry
	started bool
	wg      sync.WaitGroup
}

func NewSupervisor(discovery TenantDiscovery, opts ...Option) *Supervisor {
	s := &Supervisor{
		discovery:      discovery,
		logger:         slog.Default(),
		now:            func() time.Time { return time.Now().UTC() },
		tenantPageSize: defaultTenantPageSize,
	}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

func (s *Supervisor) Register(spec JobSpec) {
	if spec.Name == "" || spec.RunTenant == nil {
		return
	}
	if spec.Interval <= 0 {
		spec.Interval = defaultInterval
	}
	if spec.Timeout <= 0 {
		spec.Timeout = defaultTimeout
	}
	if spec.RetryBackoff <= 0 {
		spec.RetryBackoff = min(defaultRetryBackoff, spec.Interval)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.entries = append(s.entries, &jobEntry{
		spec:   spec,
		status: JobStatus{Name: spec.Name},
	})
}

// Start launches one supervised goroutine per registered job.
func (s *Supervisor) Start(ctx context.Context) {
	s.mu.Lock()
	if s.started {
		s.mu.Unlock()
		return
	}
	s.started = true
	entries := append([]*jobEntry(nil), s.entries...)
	s.mu.Unlock()

	for _, entry := range entries {
		s.wg.Add(1)
		go func(e *jobEntry) {
			defer s.wg.Done()
			s.runLoop(ctx, e)
		}(entry)
	}
}

// Wait blocks until all running job loops exit or shutdownCtx expires.
func (s *Supervisor) Wait(shutdownCtx context.Context) error {
	done := make(chan struct{})
	go func() {
		s.wg.Wait()
		close(done)
	}()
	select {
	case <-done:
		return nil
	case <-shutdownCtx.Done():
		return shutdownCtx.Err()
	}
}

func (s *Supervisor) runLoop(ctx context.Context, entry *jobEntry) {
	nextDelay := entry.spec.Interval
	if entry.spec.RunOnStart {
		nextDelay = 0
	}

	for {
		if nextDelay > 0 {
			timer := time.NewTimer(nextDelay)
			select {
			case <-ctx.Done():
				timer.Stop()
				return
			case <-timer.C:
			}
		} else if ctx.Err() != nil {
			return
		}

		report := s.executeEntry(ctx, entry)
		if ctx.Err() != nil {
			return
		}
		if report.Outcome != OutcomeOK && report.Outcome != OutcomeSkipped {
			failures := s.entryStatusSnapshot(entry).ConsecutiveFailures
			backoff := entry.spec.RetryBackoff
			for i := 1; i < failures && backoff < entry.spec.Interval; i++ {
				backoff *= 2
			}
			nextDelay = min(backoff, entry.spec.Interval)
		} else {
			nextDelay = entry.spec.Interval
		}
	}
}

func (s *Supervisor) entryStatusSnapshot(e *jobEntry) JobStatus {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return e.status
}

// Status returns a thread-safe snapshot of all registered job statuses.
func (s *Supervisor) Status() []JobStatus {
	s.mu.RLock()
	entries := append([]*jobEntry(nil), s.entries...)
	s.mu.RUnlock()

	out := make([]JobStatus, 0, len(entries))
	for _, entry := range entries {
		s.mu.RLock()
		out = append(out, entry.status)
		s.mu.RUnlock()
	}
	return out
}

// RunOnce executes a single named job (or "all") immediately for manual recovery or testing.
func (s *Supervisor) RunOnce(ctx context.Context, jobName string) ([]JobReport, error) {
	s.mu.RLock()
	entries := append([]*jobEntry(nil), s.entries...)
	s.mu.RUnlock()

	var selected []*jobEntry
	for _, entry := range entries {
		if jobName == "" || jobName == "all" || entry.spec.Name == jobName {
			selected = append(selected, entry)
		}
	}
	if len(selected) == 0 {
		return nil, fmt.Errorf("jobs: unknown job %q", jobName)
	}

	reports := make([]JobReport, 0, len(selected))
	var errs []error
	for _, entry := range selected {
		report := s.executeEntry(ctx, entry)
		reports = append(reports, report)
		if report.Outcome != OutcomeOK && report.Outcome != OutcomeSkipped {
			errs = append(errs, fmt.Errorf("%s (%s): %s", report.Job, report.Outcome, report.Error))
		}
	}
	return reports, errors.Join(errs...)
}

func (s *Supervisor) executeEntry(ctx context.Context, entry *jobEntry) JobReport {
	entry.runMu.Lock()
	defer entry.runMu.Unlock()

	startedAt := s.now().UTC()
	s.mu.Lock()
	entry.status.Running = true
	entry.status.LastStartedAt = startedAt
	s.mu.Unlock()

	report := JobReport{
		Job:       entry.spec.Name,
		StartedAt: startedAt,
		Outcome:   OutcomeOK,
	}

	if entry.spec.SkipReason != nil {
		if reason := entry.spec.SkipReason(); reason != "" {
			report.CompletedAt = s.now().UTC()
			report.DurationMs = report.CompletedAt.Sub(startedAt).Milliseconds()
			report.Outcome = OutcomeSkipped
			report.Error = reason
			s.recordReport(ctx, entry, report)
			return report
		}
	}

	if s.discovery == nil {
		report.CompletedAt = s.now().UTC()
		report.DurationMs = report.CompletedAt.Sub(startedAt).Milliseconds()
		report.Outcome = OutcomeFailed
		report.Error = "missing tenant discovery"
		s.recordReport(ctx, entry, report)
		return report
	}

	jobCtx, cancel := context.WithTimeout(ctx, entry.spec.Timeout)
	defer cancel()

	afterID := uuid.Nil
	for {
		if jobCtx.Err() != nil {
			report.Outcome = cancellationOutcome(ctx, jobCtx)
			report.Error = jobCtx.Err().Error()
			break
		}

		page, err := s.discovery.ListTenantIDsForRetention(
			jobCtx,
			pgtype.UUID{Bytes: afterID, Valid: true},
			s.tenantPageSize,
		)
		if err != nil {
			if jobCtx.Err() != nil {
				report.Outcome = cancellationOutcome(ctx, jobCtx)
				report.Error = jobCtx.Err().Error()
			} else {
				report.Outcome = OutcomeFailed
				report.Error = err.Error()
			}
			break
		}
		if len(page) == 0 {
			break
		}

		for _, tenantID := range page {
			if tenantID == uuid.Nil {
				continue
			}
			afterID = tenantID
			if jobCtx.Err() != nil {
				report.Outcome = cancellationOutcome(ctx, jobCtx)
				report.Error = jobCtx.Err().Error()
				break
			}
			report.TenantsScanned++
			tenantCtx := tenantctx.With(jobCtx, tenantID)
			processed, retryable, runErr := entry.spec.RunTenant(tenantCtx, tenantID, s.now().UTC())
			report.Processed += processed
			report.RetryableErrors += retryable
			if runErr != nil {
				if jobCtx.Err() != nil && ctx.Err() != nil {
					report.Outcome = OutcomeCancelled
					report.Error = ctx.Err().Error()
					break
				}
				report.BlockedTenants = append(report.BlockedTenants, TenantFailure{
					TenantID: tenantID,
					Err:      runErr.Error(),
				})
			}
		}

		if jobCtx.Err() != nil || int32(len(page)) < s.tenantPageSize {
			break
		}
	}

	if report.Outcome == OutcomeOK {
		if ctx.Err() != nil {
			report.Outcome = OutcomeCancelled
			report.Error = ctx.Err().Error()
		} else if jobCtx.Err() != nil {
			report.Outcome = OutcomeFailed
			report.Error = jobCtx.Err().Error()
		} else if len(report.BlockedTenants) > 0 || report.RetryableErrors > 0 {
			report.Outcome = OutcomePartialFailure
			if len(report.BlockedTenants) > 0 {
				report.Error = fmt.Sprintf("%d tenant batch(es) failed", len(report.BlockedTenants))
			} else {
				report.Error = fmt.Sprintf("%d retryable error(s) remaining", report.RetryableErrors)
			}
		}
	}

	report.CompletedAt = s.now().UTC()
	report.DurationMs = report.CompletedAt.Sub(startedAt).Milliseconds()
	s.recordReport(ctx, entry, report)
	return report
}

func cancellationOutcome(parentCtx, jobCtx context.Context) JobOutcome {
	if parentCtx.Err() != nil {
		return OutcomeCancelled
	}
	if errors.Is(jobCtx.Err(), context.DeadlineExceeded) {
		return OutcomeFailed
	}
	return OutcomeCancelled
}

func (s *Supervisor) recordReport(ctx context.Context, entry *jobEntry, report JobReport) {
	s.mu.Lock()
	entry.status.Running = false
	entry.status.LastCompletedAt = report.CompletedAt
	entry.status.LastOutcome = report.Outcome
	entry.status.LastError = report.Error
	entry.status.LastProcessed = report.Processed
	entry.status.LastRetryableErrors = report.RetryableErrors
	entry.status.LastBlockedCount = len(report.BlockedTenants)
	if report.Outcome == OutcomeOK || report.Outcome == OutcomeSkipped {
		entry.status.ConsecutiveFailures = 0
	} else {
		entry.status.ConsecutiveFailures++
	}
	s.mu.Unlock()

	attrs := []any{
		"job", report.Job,
		"outcome", report.Outcome,
		"tenants_scanned", report.TenantsScanned,
		"processed", report.Processed,
		"retryable_errors", report.RetryableErrors,
		"blocked_tenants", len(report.BlockedTenants),
		"duration_ms", report.DurationMs,
	}
	if report.Error != "" {
		attrs = append(attrs, "error", report.Error)
	}

	switch report.Outcome {
	case OutcomeOK, OutcomeSkipped:
		s.logger.InfoContext(ctx, "scheduled job sweep completed", attrs...)
	case OutcomeCancelled:
		s.logger.WarnContext(ctx, "scheduled job sweep interrupted by shutdown", attrs...)
	default:
		s.logger.ErrorContext(ctx, "scheduled job sweep finished with errors", attrs...)
	}
}
