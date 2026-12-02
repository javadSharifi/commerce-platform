package cache

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"psychology/api/internal/platform/cache/cachedb"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

const (
	DefaultClaimLease    = 30 * time.Second
	DefaultRetryCooldown = 15 * time.Second
	DefaultMaxRetries    = 3
)

var (
	ErrClaimLost      = errors.New("outbox event claim ownership lost or lease expired")
	ErrMissingPurger  = errors.New("outbox cdn purger is not configured")
	ErrInvalidClaimID = errors.New("outbox claim owner cannot be empty")
)

type OutboxPayload struct {
	Host   string   `json:"host"`
	Paths  []string `json:"paths"`
	Reason string   `json:"reason,omitempty"`
}

type OutboxEvent struct {
	ID             uuid.UUID
	TenantID       uuid.UUID
	EventType      string
	Payload        OutboxPayload
	Status         string
	RetryCount     int
	LastError      *string
	CreatedAt      time.Time
	ProcessedAt    *time.Time
	ClaimedBy      *string
	LeaseExpiresAt *time.Time
	NextRetryAt    *time.Time
}

type OutboxMetrics struct {
	PendingCount                int64
	ProcessingCount             int64
	FailedCount                 int64
	OldestUnprocessedAgeSeconds int64
}

type OutboxDBTX interface {
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, arguments ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, arguments ...any) pgx.Row
}

func toPgUUID(id uuid.UUID) pgtype.UUID {
	return pgtype.UUID{Bytes: id, Valid: id != uuid.Nil}
}

func fromPgUUID(id pgtype.UUID) uuid.UUID {
	if !id.Valid {
		return uuid.Nil
	}
	return uuid.UUID(id.Bytes)
}

func toPgTimestamptz(t *time.Time) pgtype.Timestamptz {
	if t == nil {
		return pgtype.Timestamptz{}
	}
	return pgtype.Timestamptz{Time: t.UTC(), Valid: true}
}

func toOutboxEvent(row cachedb.OutboxEvent) (OutboxEvent, error) {
	e := OutboxEvent{
		ID:         fromPgUUID(row.ID),
		TenantID:   fromPgUUID(row.TenantID),
		EventType:  row.EventType,
		Status:     row.Status,
		RetryCount: int(row.RetryCount),
	}
	if row.LastError.Valid {
		s := row.LastError.String
		e.LastError = &s
	}
	if row.CreatedAt.Valid {
		e.CreatedAt = row.CreatedAt.Time
	}
	if row.ProcessedAt.Valid {
		t := row.ProcessedAt.Time
		e.ProcessedAt = &t
	}
	if row.ClaimedBy.Valid {
		s := row.ClaimedBy.String
		e.ClaimedBy = &s
	}
	if row.LeaseExpiresAt.Valid {
		t := row.LeaseExpiresAt.Time
		e.LeaseExpiresAt = &t
	}
	if row.NextRetryAt.Valid {
		t := row.NextRetryAt.Time
		e.NextRetryAt = &t
	}
	if len(row.Payload) > 0 {
		if err := json.Unmarshal(row.Payload, &e.Payload); err != nil {
			return OutboxEvent{}, fmt.Errorf("failed to unmarshal payload for event %s: %w", e.ID, err)
		}
	}
	return e, nil
}

// NormalizeInvalidationPaths canonicalizes and deduplicates route paths while preserving order.
func NormalizeInvalidationPaths(paths []string) []string {
	out := make([]string, 0, len(paths))
	seen := make(map[string]struct{}, len(paths))
	for _, p := range paths {
		clean := strings.TrimSpace(p)
		if clean == "" {
			continue
		}
		if clean != "*" {
			if !strings.HasPrefix(clean, "/") {
				clean = "/" + clean
			}
			if len(clean) > 1 {
				clean = strings.TrimSuffix(clean, "/")
			}
		}
		if _, dup := seen[clean]; dup {
			continue
		}
		seen[clean] = struct{}{}
		out = append(out, clean)
	}
	if len(out) == 0 {
		return []string{"/"}
	}
	return out
}

// NormalizeInvalidationHosts canonicalizes and deduplicates host names while preserving order.
func NormalizeInvalidationHosts(hosts []string) []string {
	out := make([]string, 0, len(hosts))
	seen := make(map[string]struct{}, len(hosts))
	for _, h := range hosts {
		clean := strings.TrimSpace(strings.ToLower(h))
		if clean == "" {
			continue
		}
		if _, dup := seen[clean]; dup {
			continue
		}
		seen[clean] = struct{}{}
		out = append(out, clean)
	}
	return out
}

// SiteRouteFamilyPaths returns the complete clinic-wide public route family combined with optional detail paths.
func SiteRouteFamilyPaths(detailPaths ...string) []string {
	base := []string{"/", "/about", "/contact", "/courses", "/workshops", "/blog", "/booking", "/therapists", "/sitemap.xml"}
	combined := make([]string, 0, len(base)+len(detailPaths))
	combined = append(combined, base...)
	combined = append(combined, detailPaths...)
	return NormalizeInvalidationPaths(combined)
}

// InsertCacheInvalidationEvent inserts an outbox event in the SAME transaction that modified the data (AP-11).
// This guarantees that if the transaction rolls back, no rogue purge event is emitted,
// and if it commits, the worker will reliably purge the affected URLs with retries.
func InsertCacheInvalidationEvent(ctx context.Context, tx pgx.Tx, tenantID uuid.UUID, eventType, host string, paths []string) error {
	if tenantID == uuid.Nil {
		return fmt.Errorf("tenant_id cannot be nil")
	}
	cleanHost := strings.TrimSpace(strings.ToLower(host))
	if cleanHost == "" {
		return fmt.Errorf("host cannot be empty")
	}
	normalizedPaths := NormalizeInvalidationPaths(paths)

	payload := OutboxPayload{
		Host:  cleanHost,
		Paths: normalizedPaths,
	}
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal outbox payload: %w", err)
	}

	q := cachedb.New(tx)
	if err := q.InsertOutboxEvent(ctx, cachedb.InsertOutboxEventParams{
		TenantID:  toPgUUID(tenantID),
		EventType: eventType,
		Payload:   payloadBytes,
	}); err != nil {
		return fmt.Errorf("failed to insert outbox event: %w", err)
	}
	return nil
}

// InsertCacheInvalidationEventsForHosts inserts one outbox event per unique verified host in the SAME transaction.
func InsertCacheInvalidationEventsForHosts(ctx context.Context, tx pgx.Tx, tenantID uuid.UUID, eventType string, hosts []string, paths []string) error {
	for _, h := range hosts {
		if strings.TrimSpace(h) == "" {
			return fmt.Errorf("host cannot be empty")
		}
	}
	cleanHosts := NormalizeInvalidationHosts(hosts)
	if len(cleanHosts) == 0 {
		return nil
	}
	normalizedPaths := NormalizeInvalidationPaths(paths)
	for _, host := range cleanHosts {
		if err := InsertCacheInvalidationEvent(ctx, tx, tenantID, eventType, host, normalizedPaths); err != nil {
			return err
		}
	}
	return nil
}

// ClaimPendingEvents atomically claims up to limit claimable outbox events with a lease owned by claimOwner.
func ClaimPendingEvents(ctx context.Context, db OutboxDBTX, limit int, claimOwner string, leaseDuration time.Duration) ([]OutboxEvent, error) {
	if limit <= 0 {
		limit = 50
	}
	claimOwner = strings.TrimSpace(claimOwner)
	if claimOwner == "" {
		return nil, ErrInvalidClaimID
	}
	if leaseDuration <= 0 {
		leaseDuration = DefaultClaimLease
	}

	leaseUntil := time.Now().UTC().Add(leaseDuration)
	rows, err := cachedb.New(db).ClaimOutboxEvents(ctx, cachedb.ClaimOutboxEventsParams{
		Limit:          int32(limit),
		ClaimedBy:      claimOwner,
		LeaseExpiresAt: pgtype.Timestamptz{Time: leaseUntil, Valid: true},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to claim pending outbox events: %w", err)
	}

	events := make([]OutboxEvent, 0, len(rows))
	for _, row := range rows {
		e, err := toOutboxEvent(row)
		if err != nil {
			return nil, err
		}
		events = append(events, e)
	}
	return events, nil
}

// FetchPendingEvents claims up to limit pending outbox events with a default transient lease.
func FetchPendingEvents(ctx context.Context, db OutboxDBTX, limit int) ([]OutboxEvent, error) {
	return ClaimPendingEvents(ctx, db, limit, "fetch:"+uuid.NewString(), DefaultClaimLease)
}

// MarkClaimedEventCompleted marks the claimed outbox event completed only if claimOwner still owns the active lease.
func MarkClaimedEventCompleted(ctx context.Context, db OutboxDBTX, eventID uuid.UUID, claimOwner string) error {
	rows, err := cachedb.New(db).CompleteClaimedOutboxEvent(ctx, cachedb.CompleteClaimedOutboxEventParams{
		ID:        toPgUUID(eventID),
		ClaimedBy: strings.TrimSpace(claimOwner),
	})
	if err != nil {
		return fmt.Errorf("failed to mark outbox event %s completed: %w", eventID, err)
	}
	if rows == 0 {
		return ErrClaimLost
	}
	return nil
}

// MarkClaimedEventFailed updates a claimed outbox event with error details, retry count, and cooldown or permanent failure.
func MarkClaimedEventFailed(
	ctx context.Context,
	db OutboxDBTX,
	eventID uuid.UUID,
	claimOwner string,
	lastErr string,
	retryCount int,
	maxRetries int,
	nextRetryAt *time.Time,
) error {
	nextStatus := "pending"
	var nextRetry pgtype.Timestamptz
	if retryCount >= maxRetries {
		nextStatus = "failed"
	} else if nextRetryAt != nil {
		nextRetry = toPgTimestamptz(nextRetryAt)
	}
	if len(lastErr) > 512 {
		lastErr = lastErr[:512]
	}

	rows, err := cachedb.New(db).FailClaimedOutboxEvent(ctx, cachedb.FailClaimedOutboxEventParams{
		NextStatus:  nextStatus,
		RetryCount:  int32(retryCount),
		LastError:   lastErr,
		NextRetryAt: nextRetry,
		ID:          toPgUUID(eventID),
		ClaimedBy:   strings.TrimSpace(claimOwner),
	})
	if err != nil {
		return fmt.Errorf("failed to update failed outbox event %s: %w", eventID, err)
	}
	if rows == 0 {
		return ErrClaimLost
	}
	return nil
}

// GetOutboxHealthMetrics reports queue backlog, active claimed count, failed count, and oldest unprocessed event age.
func GetOutboxHealthMetrics(ctx context.Context, db OutboxDBTX) (OutboxMetrics, error) {
	row, err := cachedb.New(db).GetOutboxMetrics(ctx)
	if err != nil {
		return OutboxMetrics{}, fmt.Errorf("failed to query outbox metrics: %w", err)
	}
	return OutboxMetrics{
		PendingCount:                row.PendingCount,
		ProcessingCount:             row.ProcessingCount,
		FailedCount:                 row.FailedCount,
		OldestUnprocessedAgeSeconds: row.OldestUnprocessedAgeSeconds,
	}, nil
}
