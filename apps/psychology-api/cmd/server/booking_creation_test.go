package main

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"psychology/api/internal/booking/bookingdb"
	"psychology/api/internal/platform/db"
	"psychology/api/internal/platform/tenantctx"
	"psychology/api/internal/testsupport/dbfixture"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

func checkAtomicBookingCreation(t *testing.T, store *db.Store, tenantA, tenantB uuid.UUID, hostA, hostB, address string, owner uuid.UUID) {
	t.Helper()
	t.Run("appointment creation is atomic across API processes", func(t *testing.T) {
		ctx := context.Background()
		admin := dbfixture.Connect(t, dbfixture.AdminDSN, "phase1_admin")
		secondAddress, _ := startFixtureServer(t, owner.String())
		client := &http.Client{Timeout: 8 * time.Second}
		t.Cleanup(client.CloseIdleConnections)
		start := time.Now().Add(24 * time.Hour)
		seed := func(t *testing.T, clinic uuid.UUID, slug string, count int) (uuid.UUID, []uuid.UUID) {
			t.Helper()
			var therapist uuid.UUID
			slots := make([]uuid.UUID, 0, count)
			err := store.WithTenantTx(tenantctx.With(ctx, clinic), func(tx pgx.Tx, tid uuid.UUID) error {
				q := bookingdb.New(tx)
				th, err := q.CreateTherapist(ctx, bookingdb.CreateTherapistParams{
					TenantID: toPgUUID(tid), Name: slug, Slug: slug, SessionDurationMinutes: 45, IsActive: true,
				})
				if err != nil {
					return err
				}
				therapist = uuid.UUID(th.ID.Bytes)
				for i := range count {
					slotStart := start.Add(time.Duration(i) * time.Hour)
					slot, err := q.CreateAppointmentSlot(ctx, bookingdb.CreateAppointmentSlotParams{
						TenantID: toPgUUID(tid), TherapistID: th.ID, Status: "available",
						StartsAt: pgtype.Timestamptz{Time: slotStart, Valid: true},
						EndsAt:   pgtype.Timestamptz{Time: slotStart.Add(45 * time.Minute), Valid: true},
					})
					if err != nil {
						return err
					}
					slots = append(slots, uuid.UUID(slot.ID.Bytes))
				}
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
			return therapist, slots
		}
		therapist, slots := seed(t, tenantA, "atomic-booking-a", 5)
		_, differentTherapistSlots := seed(t, tenantA, "atomic-booking-other-therapist", 1)
		_, otherSlots := seed(t, tenantB, "atomic-booking-b", 1)

		type response struct {
			status int
			body   string
			cache  string
			err    error
		}
		request := func(requestCtx context.Context, target, host string, slot uuid.UUID) response {
			body := `{"therapist_id":"` + therapist.String() + `","slot_id":"` + slot.String() +
				`","guest_name":"Fixture guest","guest_phone":"09120001091","notes":"discard this legacy marker"}`
			r, err := http.NewRequestWithContext(requestCtx, http.MethodPost, "http://"+target+"/v1/public/appointments", strings.NewReader(body))
			if err != nil {
				return response{err: err}
			}
			r.Host = host
			r.Header.Set("Content-Type", "application/json")
			res, err := client.Do(r)
			if err != nil {
				return response{err: err}
			}
			defer res.Body.Close()
			bytes, err := io.ReadAll(res.Body)
			return response{status: res.StatusCode, body: string(bytes), cache: res.Header.Get("Cache-Control"), err: err}
		}
		assertState := func(t *testing.T, clinic, slot uuid.UUID, wantState string, wantCount int) {
			t.Helper()
			var status string
			var appointments, history, notes int
			err := store.WithTenantTx(tenantctx.With(ctx, clinic), func(tx pgx.Tx, tid uuid.UUID) error {
				return tx.QueryRow(ctx, `SELECT s.status,
					(SELECT count(*) FROM appointments a WHERE a.tenant_id=s.tenant_id AND a.slot_id=s.id),
					(SELECT count(*) FROM appointment_status_history h JOIN appointments a
					 ON a.tenant_id=h.tenant_id AND a.id=h.appointment_id
					 WHERE a.tenant_id=s.tenant_id AND a.slot_id=s.id AND h.action='created' AND h.to_status='pending'),
					(SELECT count(*) FROM appointments a WHERE a.tenant_id=s.tenant_id AND a.slot_id=s.id AND a.notes<>'')
					FROM appointment_slots s WHERE s.tenant_id=$1 AND s.id=$2`, tid, slot).
					Scan(&status, &appointments, &history, &notes)
			})
			if err != nil || status != wantState || appointments != wantCount || history != wantCount || notes != 0 {
				t.Errorf("slot=%q appointments=%d history=%d non-empty notes=%d (%v); want %q and %d records", status, appointments, history, notes, err, wantState, wantCount)
			}
		}
		waitForWaiter := func(t *testing.T, waitCtx context.Context, gate pgx.Tx, want bool) {
			t.Helper()
			ticker := time.NewTicker(10 * time.Millisecond)
			defer ticker.Stop()
			for {
				var waiting bool
				if err := gate.QueryRow(waitCtx, `SELECT EXISTS (SELECT FROM pg_locks
					WHERE NOT granted AND pg_backend_pid()=ANY(pg_blocking_pids(pid)))`).Scan(&waiting); err != nil {
					t.Fatalf("observe database waiter: %v", err)
				}
				if waiting == want {
					return
				}
				select {
				case <-waitCtx.Done():
					t.Fatalf("database waiter did not reach state %v", want)
				case <-ticker.C:
				}
			}
		}
		beginGate := func(t *testing.T, gateCtx context.Context) pgx.Tx {
			t.Helper()
			tx, err := admin.Begin(gateCtx)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if err := tx.Rollback(ctx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
					t.Error(err)
				}
			})
			return tx
		}

		t.Run("two processes only reserve once and discard legacy notes", func(t *testing.T) {
			slot := slots[0]
			for _, cross := range []struct {
				host string
				slot uuid.UUID
			}{{hostA, otherSlots[0]}, {hostB, slot}, {hostA, differentTherapistSlots[0]}} {
				if res := request(ctx, address, cross.host, cross.slot); res.err != nil || res.status != http.StatusNotFound {
					t.Errorf("foreign booking: %d (%v)", res.status, res.err)
				}
			}
			assertState(t, tenantB, otherSlots[0], "available", 0)
			assertState(t, tenantA, differentTherapistSlots[0], "available", 0)
			results := make(chan response, 2)
			barrier := make(chan struct{})
			for _, target := range []string{address, secondAddress} {
				go func() {
					<-barrier
					results <- request(ctx, target, hostA, slot)
				}()
			}
			close(barrier)
			var created, conflicts int
			for range 2 {
				res := <-results
				if res.err != nil || !strings.Contains(res.cache, "no-store") {
					t.Errorf("reservation response %d, cache=%q (%v)", res.status, res.cache, res.err)
				}
				switch res.status {
				case http.StatusCreated:
					created++
					if strings.Contains(res.body, "discard this legacy marker") {
						t.Error("creation response exposed legacy notes")
					}
				case http.StatusConflict:
					conflicts++
				}
			}
			if created != 1 || conflicts != 1 {
				t.Errorf("created=%d conflicts=%d; want one each", created, conflicts)
			}
			assertState(t, tenantA, slot, "reserved", 1)
		})

		t.Run("slot that starts while waiting on its row lock is rejected", func(t *testing.T) {
			slot := slots[1]
			gateCtx, cancel := context.WithTimeout(ctx, 6*time.Second)
			defer cancel()
			gate := beginGate(t, gateCtx)
			if _, err := gate.Exec(gateCtx, "SELECT id FROM appointment_slots WHERE id=$1 FOR UPDATE", slot); err != nil {
				t.Fatal(err)
			}
			result := make(chan response, 1)
			go func() { result <- request(gateCtx, address, hostA, slot) }()
			waitForWaiter(t, gateCtx, gate, true)
			// Move the start across the current request's clock while it waits.
			if _, err := gate.Exec(gateCtx, "UPDATE appointment_slots SET starts_at=clock_timestamp() WHERE id=$1", slot); err != nil {
				t.Fatal(err)
			}
			if err := gate.Commit(gateCtx); err != nil {
				t.Fatal(err)
			}
			res := <-result
			if res.err != nil || res.status != http.StatusBadRequest || !strings.Contains(res.body, "SLOT_IN_PAST") {
				t.Errorf("booking after slot start: %d (%v)", res.status, res.err)
			}
			assertState(t, tenantA, slot, "available", 0)
		})

		for i, fixture := range []struct{ name, lockSQL string }{
			{"appointment insert", "LOCK TABLE appointments IN SHARE MODE"},
			{"history insert", "LOCK TABLE appointment_status_history IN SHARE MODE"},
		} {
			t.Run(fixture.name+" cancellation rolls back the hold", func(t *testing.T) {
				slot := slots[i+2]
				gateCtx, cancel := context.WithTimeout(ctx, 6*time.Second)
				defer cancel()
				gate := beginGate(t, gateCtx)
				if _, err := gate.Exec(gateCtx, fixture.lockSQL); err != nil {
					t.Fatal(err)
				}
				requestCtx, stop := context.WithCancel(gateCtx)
				defer stop()
				result := make(chan response, 1)
				go func() { result <- request(requestCtx, address, hostA, slot) }()
				waitForWaiter(t, gateCtx, gate, true)
				stop()
				if res := <-result; !errors.Is(res.err, context.Canceled) {
					t.Fatalf("expected canceled request: %d (%v)", res.status, res.err)
				}
				waitForWaiter(t, gateCtx, gate, false)
				if err := gate.Rollback(gateCtx); err != nil {
					t.Fatal(err)
				}
				assertState(t, tenantA, slot, "available", 0)
				if res := request(ctx, secondAddress, hostA, slot); res.err != nil || res.status != http.StatusCreated {
					t.Errorf("retry after rollback: %d (%v)", res.status, res.err)
				}
				assertState(t, tenantA, slot, "reserved", 1)
			})
		}

		t.Run("legacy available slot with an active booking still conflicts", func(t *testing.T) {
			slot := slots[4]
			if err := store.WithTenantTx(tenantctx.With(ctx, tenantA), func(tx pgx.Tx, tid uuid.UUID) error {
				_, err := tx.Exec(ctx, `WITH existing AS (INSERT INTO appointments
					(tenant_id,therapist_id,slot_id,guest_name,guest_phone,guest_lookup_hash,expires_at)
					VALUES ($1,$2,$3,'Fixture guest','09120001091','fixture',now()+interval '1 hour')
					RETURNING id)
					INSERT INTO appointment_status_history (tenant_id,appointment_id,to_status,action,actor_type)
					SELECT $1,id,'pending','created','guest' FROM existing`, tid, therapist, slot)
				return err
			}); err != nil {
				t.Fatal(err)
			}
			if res := request(ctx, secondAddress, hostA, slot); res.err != nil || res.status != http.StatusConflict {
				t.Errorf("active appointment conflict: %d (%v)", res.status, res.err)
			}
			assertState(t, tenantA, slot, "available", 1)
		})
	})
}
