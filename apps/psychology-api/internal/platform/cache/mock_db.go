package cache

import (
	"context"
	"encoding/json"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

type MockOutboxDB struct {
	mu     sync.Mutex
	events map[uuid.UUID]OutboxEvent
}

func NewMockOutboxDB() *MockOutboxDB {
	return &MockOutboxDB{
		events: make(map[uuid.UUID]OutboxEvent),
	}
}

func (m *MockOutboxDB) AddEvent(e OutboxEvent) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.events[e.ID] = e
}

func (m *MockOutboxDB) GetEvent(id uuid.UUID) (OutboxEvent, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	e, ok := m.events[id]
	return e, ok
}

func (m *MockOutboxDB) Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if strings.Contains(sql, "-- name: InsertOutboxEvent") {
		tenantPg := arguments[0].(pgtype.UUID)
		eventType := arguments[1].(string)
		payloadBytes := arguments[2].([]byte)
		var payload OutboxPayload
		if err := json.Unmarshal(payloadBytes, &payload); err != nil {
			return pgconn.CommandTag{}, err
		}
		id := uuid.New()
		m.events[id] = OutboxEvent{
			ID:        id,
			TenantID:  fromPgUUID(tenantPg),
			EventType: eventType,
			Payload:   payload,
			Status:    "pending",
			CreatedAt: time.Now().UTC(),
		}
		return pgconn.NewCommandTag("INSERT 0 1"), nil
	}

	if strings.Contains(sql, "-- name: CompleteClaimedOutboxEvent") {
		id := fromPgUUID(arguments[0].(pgtype.UUID))
		claimedBy := arguments[1].(string)
		now := time.Now().UTC()

		e, ok := m.events[id]
		if !ok || e.Status != "processing" || e.ClaimedBy == nil || *e.ClaimedBy != claimedBy {
			return pgconn.NewCommandTag("UPDATE 0"), nil
		}
		if e.LeaseExpiresAt != nil && !e.LeaseExpiresAt.After(now) {
			return pgconn.NewCommandTag("UPDATE 0"), nil
		}
		e.Status = "completed"
		e.ProcessedAt = &now
		e.ClaimedBy = nil
		e.LeaseExpiresAt = nil
		e.NextRetryAt = nil
		m.events[id] = e
		return pgconn.NewCommandTag("UPDATE 1"), nil
	}

	if strings.Contains(sql, "-- name: FailClaimedOutboxEvent") {
		nextStatus := arguments[0].(string)
		retry := int(arguments[1].(int32))
		lastErr := arguments[2].(string)
		nextRetryPg := arguments[3].(pgtype.Timestamptz)
		id := fromPgUUID(arguments[4].(pgtype.UUID))
		claimedBy := arguments[5].(string)
		now := time.Now().UTC()

		e, ok := m.events[id]
		if !ok || e.Status != "processing" || e.ClaimedBy == nil || *e.ClaimedBy != claimedBy {
			return pgconn.NewCommandTag("UPDATE 0"), nil
		}
		if e.LeaseExpiresAt != nil && !e.LeaseExpiresAt.After(now) {
			return pgconn.NewCommandTag("UPDATE 0"), nil
		}
		e.Status = nextStatus
		e.RetryCount = retry
		e.LastError = &lastErr
		e.ClaimedBy = nil
		e.LeaseExpiresAt = nil
		if nextRetryPg.Valid {
			t := nextRetryPg.Time
			e.NextRetryAt = &t
		} else {
			e.NextRetryAt = nil
		}
		m.events[id] = e
		return pgconn.NewCommandTag("UPDATE 1"), nil
	}

	return pgconn.NewCommandTag("UPDATE 0"), nil
}

func (m *MockOutboxDB) Query(ctx context.Context, sql string, arguments ...any) (pgx.Rows, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	limit := int(arguments[0].(int32))
	claimedBy := arguments[1].(string)
	leasePg := arguments[2].(pgtype.Timestamptz)
	now := time.Now().UTC()

	var candidates []OutboxEvent
	for _, e := range m.events {
		isPendingReady := e.Status == "pending" && (e.NextRetryAt == nil || !e.NextRetryAt.After(now))
		isExpiredProcessing := e.Status == "processing" && e.LeaseExpiresAt != nil && !e.LeaseExpiresAt.After(now)
		if isPendingReady || isExpiredProcessing {
			candidates = append(candidates, e)
		}
	}

	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].CreatedAt.Before(candidates[j].CreatedAt)
	})
	if limit > 0 && len(candidates) > limit {
		candidates = candidates[:limit]
	}

	claimed := make([]OutboxEvent, 0, len(candidates))
	for _, e := range candidates {
		owner := claimedBy
		lease := leasePg.Time
		e.Status = "processing"
		e.ClaimedBy = &owner
		e.LeaseExpiresAt = &lease
		m.events[e.ID] = e
		claimed = append(claimed, e)
	}

	return &MockOutboxRows{events: claimed, index: -1}, nil
}

func (m *MockOutboxDB) QueryRow(ctx context.Context, sql string, arguments ...any) pgx.Row {
	m.mu.Lock()
	defer m.mu.Unlock()

	now := time.Now().UTC()
	var pending, processing, failed int64
	var oldest time.Time
	hasOldest := false
	for _, e := range m.events {
		switch e.Status {
		case "pending":
			pending++
			if !hasOldest || e.CreatedAt.Before(oldest) {
				oldest = e.CreatedAt
				hasOldest = true
			}
		case "processing":
			processing++
			if !hasOldest || e.CreatedAt.Before(oldest) {
				oldest = e.CreatedAt
				hasOldest = true
			}
		case "failed":
			failed++
		}
	}
	var ageSec int64
	if hasOldest && !now.Before(oldest) {
		ageSec = int64(now.Sub(oldest).Seconds())
	}
	return &mockMetricsRow{
		pending:    pending,
		processing: processing,
		failed:     failed,
		ageSec:     ageSec,
	}
}

type mockMetricsRow struct {
	pending    int64
	processing int64
	failed     int64
	ageSec     int64
}

func (r *mockMetricsRow) Scan(dest ...any) error {
	*dest[0].(*int64) = r.pending
	*dest[1].(*int64) = r.processing
	*dest[2].(*int64) = r.failed
	*dest[3].(*int64) = r.ageSec
	return nil
}

type MockOutboxRows struct {
	events []OutboxEvent
	index  int
}

func (r *MockOutboxRows) Close() {}
func (r *MockOutboxRows) Err() error {
	return nil
}
func (r *MockOutboxRows) CommandTag() pgconn.CommandTag {
	return pgconn.NewCommandTag("")
}
func (r *MockOutboxRows) FieldDescriptions() []pgconn.FieldDescription {
	return nil
}
func (r *MockOutboxRows) Next() bool {
	r.index++
	return r.index < len(r.events)
}
func (r *MockOutboxRows) Values() ([]any, error) {
	return nil, nil
}
func (r *MockOutboxRows) RawValues() [][]byte {
	return nil
}
func (r *MockOutboxRows) TypeMap() *pgtype.Map {
	return pgtype.NewMap()
}
func (r *MockOutboxRows) Conn() *pgx.Conn {
	return nil
}
func (r *MockOutboxRows) Scan(dest ...any) error {
	e := r.events[r.index]
	*dest[0].(*pgtype.UUID) = toPgUUID(e.ID)
	*dest[1].(*pgtype.UUID) = toPgUUID(e.TenantID)
	*dest[2].(*string) = e.EventType

	payloadBytes, _ := json.Marshal(e.Payload)
	*dest[3].(*[]byte) = payloadBytes

	*dest[4].(*string) = e.Status
	*dest[5].(*int32) = int32(e.RetryCount)

	var lastErr pgtype.Text
	if e.LastError != nil {
		lastErr = pgtype.Text{String: *e.LastError, Valid: true}
	}
	*dest[6].(*pgtype.Text) = lastErr
	*dest[7].(*pgtype.Timestamptz) = pgtype.Timestamptz{Time: e.CreatedAt, Valid: true}
	*dest[8].(*pgtype.Timestamptz) = toPgTimestamptz(e.ProcessedAt)

	var claimedBy pgtype.Text
	if e.ClaimedBy != nil {
		claimedBy = pgtype.Text{String: *e.ClaimedBy, Valid: true}
	}
	*dest[9].(*pgtype.Text) = claimedBy
	*dest[10].(*pgtype.Timestamptz) = toPgTimestamptz(e.LeaseExpiresAt)
	*dest[11].(*pgtype.Timestamptz) = toPgTimestamptz(e.NextRetryAt)
	return nil
}
