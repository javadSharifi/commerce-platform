package jobs

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"psychology/api/internal/platform/tenantctx"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.buf.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.buf.String()
}

type fakeTenantDiscovery struct {
	mu      sync.Mutex
	tenants []uuid.UUID
	err     error
}

func (f *fakeTenantDiscovery) ListTenantIDsForRetention(_ context.Context, afterID pgtype.UUID, limit int32) ([]uuid.UUID, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return nil, f.err
	}
	after := uuid.Nil
	if afterID.Valid {
		after = uuid.UUID(afterID.Bytes)
	}
	out := make([]uuid.UUID, 0, limit)
	for _, id := range f.tenants {
		if bytes.Compare(id[:], after[:]) > 0 {
			out = append(out, id)
			if int32(len(out)) >= limit {
				break
			}
		}
	}
	return out, nil
}

func sortedUUIDs(n int) []uuid.UUID {
	out := make([]uuid.UUID, n)
	for i := range n {
		var u uuid.UUID
		u[15] = byte(i + 1)
		out[i] = u
	}
	return out
}

func TestSupervisor_RunsAllTenantsAndProvidesManualRunAndStatus(t *testing.T) {
	tenants := sortedUUIDs(3)
	disc := &fakeTenantDiscovery{tenants: tenants}
	var logBuf syncBuffer
	logger := slog.New(slog.NewJSONHandler(&logBuf, nil))

	var seenMu sync.Mutex
	seenTenants := make([]uuid.UUID, 0, 3)

	sup := NewSupervisor(disc, WithLogger(logger), WithTenantPageSize(2))
	sup.Register(JobSpec{
		Name:     "appointment_expiry",
		Interval: 50 * time.Millisecond,
		Timeout:  2 * time.Second,
		RunTenant: func(ctx context.Context, tenantID uuid.UUID, _ time.Time) (int, int, error) {
			ctxID, ok := tenantctx.ID(ctx)
			if !ok || ctxID != tenantID {
				return 0, 0, errors.New("missing tenant context")
			}
			seenMu.Lock()
			seenTenants = append(seenTenants, tenantID)
			seenMu.Unlock()
			return 2, 0, nil
		},
	})

	reports, err := sup.RunOnce(context.Background(), "appointment_expiry")
	if err != nil {
		t.Fatalf("RunOnce failed: %v", err)
	}
	if len(reports) != 1 || reports[0].Outcome != OutcomeOK || reports[0].Processed != 6 || reports[0].TenantsScanned != 3 {
		t.Fatalf("unexpected report: %+v", reports)
	}
	if len(seenTenants) != 3 {
		t.Fatalf("expected 3 tenants visited, got %d", len(seenTenants))
	}

	statuses := sup.Status()
	if len(statuses) != 1 || statuses[0].LastOutcome != OutcomeOK || statuses[0].LastProcessed != 6 {
		t.Fatalf("unexpected status snapshot: %+v", statuses)
	}
}

func TestSupervisor_RetryAndObservableFailures(t *testing.T) {
	tenants := sortedUUIDs(2)
	disc := &fakeTenantDiscovery{tenants: tenants}
	var logBuf syncBuffer
	logger := slog.New(slog.NewJSONHandler(&logBuf, nil))

	var attempts atomic.Int32
	sup := NewSupervisor(disc, WithLogger(logger))
	sup.Register(JobSpec{
		Name:         "stale_payment_reconciliation",
		Interval:     5 * time.Second,
		RetryBackoff: 30 * time.Millisecond,
		Timeout:      2 * time.Second,
		RunOnStart:   true,
		RunTenant: func(_ context.Context, tenantID uuid.UUID, _ time.Time) (int, int, error) {
			n := attempts.Add(1)
			// Fail first sweep on tenant[1], then recover on automatic retry
			if n <= 2 && tenantID == tenants[1] {
				return 0, 0, errors.New("gateway temporarily unavailable")
			}
			return 1, 0, nil
		},
	})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	sup.Start(ctx)

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		st := sup.Status()
		if len(st) == 1 && st[0].LastOutcome == OutcomeOK && st[0].ConsecutiveFailures == 0 {
			break
		}
		time.Sleep(15 * time.Millisecond)
	}

	st := sup.Status()
	if st[0].LastOutcome != OutcomeOK {
		t.Fatalf("expected job to recover via fast retry backoff before 5s interval, got status=%+v logs=%s", st[0], logBuf.String())
	}
	if !strings.Contains(logBuf.String(), string(OutcomePartialFailure)) {
		t.Fatalf("expected partial_failure logged for failed tenant batch, logs=%s", logBuf.String())
	}

	cancel()
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer shutdownCancel()
	if err := sup.Wait(shutdownCtx); err != nil {
		t.Fatalf("Wait failed: %v", err)
	}
}

func TestSupervisor_CancellationDoesNotReportSuccessAndWaitsOnShutdown(t *testing.T) {
	tenants := sortedUUIDs(1)
	disc := &fakeTenantDiscovery{tenants: tenants}
	var logBuf syncBuffer
	logger := slog.New(slog.NewJSONHandler(&logBuf, nil))

	started := make(chan struct{})
	released := make(chan struct{})

	sup := NewSupervisor(disc, WithLogger(logger))
	sup.Register(JobSpec{
		Name:     "media_upload_cleanup",
		Interval: 20 * time.Millisecond,
		Timeout:  5 * time.Second,
		RunTenant: func(ctx context.Context, _ uuid.UUID, _ time.Time) (int, int, error) {
			select {
			case <-started:
			default:
				close(started)
			}
			<-ctx.Done()
			time.Sleep(50 * time.Millisecond)
			close(released)
			return 0, 0, ctx.Err()
		},
	})

	ctx, cancel := context.WithCancel(context.Background())
	sup.Start(ctx)
	<-started
	cancel()

	// Shutdown wait must block until the running job observes cancellation and finishes cleanup
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer shutdownCancel()
	if err := sup.Wait(shutdownCtx); err != nil {
		t.Fatalf("expected clean wait, got %v", err)
	}
	select {
	case <-released:
	default:
		t.Fatal("Wait returned before in-flight job completed cancellation cleanup")
	}

	st := sup.Status()
	if len(st) != 1 || st[0].LastOutcome != OutcomeCancelled {
		t.Fatalf("interrupted job must report cancelled outcome, never ok; got %+v", st)
	}
}
