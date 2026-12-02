package cache

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
)

var (
	ErrMissingProviderConfig = errors.New("arvancloud api key is not configured")
	ErrInvalidPurgeHost      = errors.New("cdn purge host is empty or invalid")
)

type CDNPurger interface {
	Purge(ctx context.Context, host string, paths []string) error
}

// ProxyPurger connects an in-memory EdgeCacheProxy to the CDNPurger interface.
type ProxyPurger struct {
	proxy *EdgeCacheProxy
}

func NewProxyPurger(proxy *EdgeCacheProxy) *ProxyPurger {
	return &ProxyPurger{proxy: proxy}
}

func (p *ProxyPurger) Purge(ctx context.Context, host string, paths []string) error {
	p.proxy.Purge(host, paths)
	return nil
}

// ArvanCloudPurger sends cache invalidation requests to ArvanCloud's API for the tenant's domain.
type ArvanCloudPurger struct {
	apiKey     string
	httpClient *http.Client
	apiBaseURL string
}

func NewArvanCloudPurger(apiKey string, client *http.Client) *ArvanCloudPurger {
	if client == nil {
		client = &http.Client{Timeout: 5 * time.Second}
	}
	return &ArvanCloudPurger{
		apiKey:     apiKey,
		httpClient: client,
		apiBaseURL: "https://napi.arvancloud.ir/cdn/4.0",
	}
}

func (a *ArvanCloudPurger) Purge(ctx context.Context, host string, paths []string) error {
	if strings.TrimSpace(a.apiKey) == "" {
		return ErrMissingProviderConfig
	}
	cleanHost := strings.TrimSpace(strings.ToLower(host))
	if cleanHost == "" || strings.ContainsAny(cleanHost, "/\\?#@ ") {
		return ErrInvalidPurgeHost
	}

	urls := make([]string, 0, len(paths))
	for _, p := range paths {
		urls = append(urls, CanonicalURL(cleanHost, p))
	}

	payload := map[string]any{
		"purge": "individual",
		"urls":  urls,
	}

	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal arvancloud purge request: %w", err)
	}

	endpoint := fmt.Sprintf("%s/domains/%s/caching/purge", a.apiBaseURL, cleanHost)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return fmt.Errorf("failed to create arvancloud purge request: %w", err)
	}

	req.Header.Set("Authorization", a.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := a.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("arvancloud purge request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("arvancloud purge returned error status %d", resp.StatusCode)
	}

	return nil
}

type OutboxWorkerOption func(*OutboxWorker)

func WithWorkerID(id string) OutboxWorkerOption {
	return func(w *OutboxWorker) {
		if trimmed := strings.TrimSpace(id); trimmed != "" {
			w.workerID = trimmed
		}
	}
}

func WithLeaseDuration(d time.Duration) OutboxWorkerOption {
	return func(w *OutboxWorker) {
		if d > 0 {
			w.leaseDuration = d
		}
	}
}

func WithRetryCooldown(d time.Duration) OutboxWorkerOption {
	return func(w *OutboxWorker) {
		if d >= 0 {
			w.retryCooldown = d
		}
	}
}

func WithMaxRetries(n int) OutboxWorkerOption {
	return func(w *OutboxWorker) {
		if n > 0 {
			w.maxRetries = n
		}
	}
}

func WithLogger(logger *slog.Logger) OutboxWorkerOption {
	return func(w *OutboxWorker) {
		if logger != nil {
			w.logger = logger
		}
	}
}

type BatchReport struct {
	Claimed            int
	Completed          int
	FailedAttempts     int
	ClaimLost          int
	PendingCount       int64
	ProcessingCount    int64
	PermanentFailed    int64
	OldestAgeSeconds   int64
}

// OutboxWorker processes pending outbox events asynchronously using leased ownership.
type OutboxWorker struct {
	db            OutboxDBTX
	purger        CDNPurger
	maxRetries    int
	workerID      string
	leaseDuration time.Duration
	retryCooldown time.Duration
	logger        *slog.Logger
}

func NewOutboxWorker(db OutboxDBTX, purger CDNPurger, opts ...OutboxWorkerOption) *OutboxWorker {
	w := &OutboxWorker{
		db:            db,
		purger:        purger,
		maxRetries:    DefaultMaxRetries,
		workerID:      "worker-" + uuid.NewString()[:8],
		leaseDuration: DefaultClaimLease,
		retryCooldown: DefaultRetryCooldown,
		logger:        slog.Default(),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(w)
		}
	}
	return w
}

// ProcessBatch claims up to batchSize pending or expired-lease events and executes cache purges.
func (w *OutboxWorker) ProcessBatch(ctx context.Context, batchSize int) (int, error) {
	report, err := w.ProcessBatchDetailed(ctx, batchSize)
	return report.Completed, err
}

// ProcessBatchDetailed processes a batch and returns claimed, completed, failed, and queue age metrics.
func (w *OutboxWorker) ProcessBatchDetailed(ctx context.Context, batchSize int) (BatchReport, error) {
	var report BatchReport
	if w.purger == nil {
		return report, ErrMissingPurger
	}

	claimOwner := fmt.Sprintf("%s:%s", w.workerID, uuid.NewString())
	events, err := ClaimPendingEvents(ctx, w.db, batchSize, claimOwner, w.leaseDuration)
	if err != nil {
		return report, err
	}
	report.Claimed = len(events)

	for _, event := range events {
		purgeErr := w.purger.Purge(ctx, event.Payload.Host, event.Payload.Paths)
		if purgeErr != nil {
			newRetry := event.RetryCount + 1
			var nextRetryAt *time.Time
			if newRetry < w.maxRetries && w.retryCooldown > 0 {
				t := time.Now().UTC().Add(w.retryCooldown)
				nextRetryAt = &t
			}

			failErr := MarkClaimedEventFailed(
				ctx,
				w.db,
				event.ID,
				claimOwner,
				purgeErr.Error(),
				newRetry,
				w.maxRetries,
				nextRetryAt,
			)
			if errors.Is(failErr, ErrClaimLost) {
				report.ClaimLost++
				w.logger.Warn("outbox claim lost before recording failure",
					"event_id", event.ID.String(),
					"worker_id", w.workerID,
				)
				continue
			}
			if failErr != nil {
				return report, failErr
			}

			report.FailedAttempts++
			w.logger.Warn("outbox purge failed",
				"event_id", event.ID.String(),
				"event_type", event.EventType,
				"retry_count", newRetry,
				"max_retries", w.maxRetries,
				"permanent_failed", newRetry >= w.maxRetries,
				"error", purgeErr.Error(),
			)
			continue
		}

		completeErr := MarkClaimedEventCompleted(ctx, w.db, event.ID, claimOwner)
		if errors.Is(completeErr, ErrClaimLost) {
			report.ClaimLost++
			w.logger.Warn("outbox claim lost before marking completed",
				"event_id", event.ID.String(),
				"worker_id", w.workerID,
			)
			continue
		}
		if completeErr != nil {
			return report, completeErr
		}
		report.Completed++
	}

	if metrics, mErr := GetOutboxHealthMetrics(ctx, w.db); mErr == nil {
		report.PendingCount = metrics.PendingCount
		report.ProcessingCount = metrics.ProcessingCount
		report.PermanentFailed = metrics.FailedCount
		report.OldestAgeSeconds = metrics.OldestUnprocessedAgeSeconds
	}

	if report.Claimed > 0 || report.PendingCount > 0 || report.PermanentFailed > 0 {
		w.logger.Info("outbox batch status",
			"worker_id", w.workerID,
			"claimed", report.Claimed,
			"completed", report.Completed,
			"failed_attempts", report.FailedAttempts,
			"claim_lost", report.ClaimLost,
			"pending", report.PendingCount,
			"processing", report.ProcessingCount,
			"permanent_failed", report.PermanentFailed,
			"oldest_age_seconds", report.OldestAgeSeconds,
		)
	}

	return report, nil
}

// Run starts a background loop that processes pending outbox events every interval until ctx is cancelled.
func (w *OutboxWorker) Run(ctx context.Context, interval time.Duration) {
	if interval <= 0 {
		interval = 3 * time.Second
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			for {
				report, err := w.ProcessBatchDetailed(ctx, 50)
				if err != nil {
					w.logger.Error("outbox worker batch failed",
						"worker_id", w.workerID,
						"error", err.Error(),
					)
					break
				}
				if report.Completed == 0 {
					break
				}
			}
		}
	}
}
