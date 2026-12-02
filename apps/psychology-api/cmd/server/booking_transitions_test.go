package main

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"psychology/api/internal/auth"
	"psychology/api/internal/booking"
	"psychology/api/internal/booking/bookingdb"
	"psychology/api/internal/platform/db"
	"psychology/api/internal/platform/tenantctx"
	"psychology/api/internal/testsupport/dbfixture"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func checkBookingTransitions(t *testing.T, store *db.Store, clinicA, clinicB, ownerA, ownerB uuid.UUID, host, address, tokenA string) {
	t.Helper()
	t.Run("appointment transitions are atomic", func(t *testing.T) {
		ctx := context.Background()
		scope := tenantctx.With(ctx, clinicA)
		admin := dbfixture.Connect(t, dbfixture.AdminDSN, "phase1_admin")
		second, _ := startFixtureServer(t, ownerA.String())
		service := booking.NewService(bookingdb.New(store.Pool())).WithAppointmentStore(store)
		therapist, otherStaff := uuid.New(), uuid.New()
		if _, err := store.Pool().Exec(ctx, `INSERT INTO panel_identities (id,email,password_hash,full_name)
			VALUES ($1,$2,'fixture','Other therapist')`, otherStaff, otherStaff.String()+"@example.test"); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if _, err := store.Pool().Exec(ctx, "DELETE FROM panel_identities WHERE id=$1", otherStaff); err != nil {
				t.Error(err)
			}
		})
		tokenB, therapistToken, lookup := uuid.NewString(), uuid.NewString(), uuid.NewString()
		for _, person := range []struct {
			user  uuid.UUID
			token string
		}{{ownerB, tokenB}, {otherStaff, therapistToken}} {
			if _, err := store.Pool().Exec(ctx, `INSERT INTO panel_sessions (user_id,token_hash,expires_at)
				VALUES ($1,$2,now()+interval '1 hour')`, person.user, auth.HashToken(person.token)); err != nil {
				t.Fatal(err)
			}
		}
		if err := store.WithTenantTx(scope, func(tx pgx.Tx, tid uuid.UUID) error {
			if _, err := tx.Exec(ctx, "INSERT INTO memberships (tenant_id,user_id,role) VALUES ($1,$2,'therapist')", tid, otherStaff); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, `INSERT INTO therapists (id,tenant_id,user_id,name,slug,is_active) VALUES
				($1,$2,$3,'Appointment owner','transitions-owner',true),
				($4,$2,$5,'Other therapist','transitions-other',true)`, therapist, tid, ownerA, uuid.New(), otherStaff)
			return err
		}); err != nil {
			t.Fatal(err)
		}
		start := time.Now().Add(48 * time.Hour)
		seed := func(t *testing.T, n int, expires time.Time) (uuid.UUID, uuid.UUID) {
			t.Helper()
			app, slot := uuid.New(), uuid.New()
			if err := store.WithTenantTx(scope, func(tx pgx.Tx, tid uuid.UUID) error {
				slotStart := start.Add(time.Duration(n) * time.Hour)
				if _, err := tx.Exec(ctx, `INSERT INTO appointment_slots (id,tenant_id,therapist_id,starts_at,ends_at,status)
					VALUES ($1,$2,$3,$4,$5,'reserved')`, slot, tid, therapist, slotStart, slotStart.Add(45*time.Minute)); err != nil {
					return err
				}
				if _, err := tx.Exec(ctx, `INSERT INTO appointments (id,tenant_id,therapist_id,slot_id,guest_name,guest_phone,guest_lookup_hash,expires_at)
					VALUES ($1,$2,$3,$4,'Fixture guest','09120001093',$5,$6)`, app, tid, therapist, slot, lookup, expires); err != nil {
					return err
				}
				_, err := tx.Exec(ctx, `INSERT INTO appointment_status_history (tenant_id,appointment_id,to_status,action,actor_type)
					VALUES ($1,$2,'pending','created','guest')`, tid, app)
				return err
			}); err != nil {
				t.Fatal(err)
			}
			return app, slot
		}
		type snapshot struct{ appointment, slot, history string }
		state := func(t *testing.T, app uuid.UUID) snapshot {
			t.Helper()
			var result snapshot
			err := store.WithTenantTx(scope, func(tx pgx.Tx, tid uuid.UUID) error {
				return tx.QueryRow(ctx, `SELECT a.status,s.status,
					(SELECT string_agg(action,',' ORDER BY created_at,id) FROM appointment_status_history
					 WHERE tenant_id=a.tenant_id AND appointment_id=a.id)
					FROM appointments a JOIN appointment_slots s ON s.tenant_id=a.tenant_id AND s.id=a.slot_id
					WHERE a.tenant_id=$1 AND a.id=$2`, tid, app).Scan(&result.appointment, &result.slot, &result.history)
			})
			if err != nil {
				t.Fatal(err)
			}
			return result
		}
		client := &http.Client{Timeout: 8 * time.Second}
		t.Cleanup(client.CloseIdleConnections)
		type result struct {
			status int
			err    error
		}
		request := func(method, target, path string, clinic uuid.UUID, token, body string) result {
			r, err := http.NewRequest(method, "http://"+target+path, strings.NewReader(body))
			if err != nil {
				return result{err: err}
			}
			r.Host = host
			r.Header.Set("Content-Type", "application/json")
			if token != "" {
				r.Header.Set("X-Tenant-ID", clinic.String())
				r.AddCookie(&http.Cookie{Name: "session_token", Value: token})
			} else {
				r.Header.Set("X-Guest-Lookup-Hash", lookup)
			}
			res, err := client.Do(r)
			if err != nil {
				return result{err: err}
			}
			return result{status: res.StatusCode, err: res.Body.Close()}
		}
		adminPath := func(app uuid.UUID, action string) string {
			return "/v1/admin/appointments/" + app.String() + "/" + action
		}
		publicPath := func(app uuid.UUID) string { return "/v1/public/appointments/" + app.String() }
		want := func(t *testing.T, result result, status int) {
			t.Helper()
			if result.err != nil || result.status != status {
				t.Errorf("status=%d (%v); want %d", result.status, result.err, status)
			}
		}
		now := time.Now()
		t.Run("rescheduling is atomic across API processes", func(t *testing.T) {
			newSlot := func(n int) uuid.UUID {
				t.Helper()
				id := uuid.New()
				starts := start.Add(time.Duration(n) * time.Hour)
				if err := store.WithTenantTx(scope, func(tx pgx.Tx, tid uuid.UUID) error {
					_, err := tx.Exec(ctx, `INSERT INTO appointment_slots (id,tenant_id,therapist_id,starts_at,ends_at)
						VALUES ($1,$2,$3,$4,$5)`, id, tid, therapist, starts, starts.Add(45*time.Minute))
					return err
				}); err != nil {
					t.Fatal(err)
				}
				return id
			}
			slotStatus := func(id uuid.UUID) string {
				t.Helper()
				var status string
				if err := store.WithTenantTx(scope, func(tx pgx.Tx, tid uuid.UUID) error {
					return tx.QueryRow(ctx, "SELECT status FROM appointment_slots WHERE tenant_id=$1 AND id=$2", tid, id).Scan(&status)
				}); err != nil {
					t.Fatal(err)
				}
				return status
			}
			move := func(target string, app, slot, clinic uuid.UUID, token string) result {
				return request(http.MethodPost, target, adminPath(app, "reschedule"), clinic, token, `{"new_slot_id":"`+slot.String()+`"}`)
			}
			a, oldA := seed(t, 10, now.Add(time.Hour))
			b, oldB := seed(t, 11, now.Add(time.Hour))
			dest := newSlot(12)
			want(t, move(address, a, oldA, clinicA, tokenA), http.StatusBadRequest)
			want(t, move(address, a, dest, clinicA, therapistToken), http.StatusForbidden)
			want(t, move(address, a, dest, clinicB, tokenB), http.StatusNotFound)
			first, other := make(chan result, 1), make(chan result, 1)
			ready := make(chan struct{})
			go func() { <-ready; first <- move(address, a, dest, clinicA, tokenA) }()
			go func() { <-ready; other <- move(second, b, dest, clinicA, tokenA) }()
			close(ready)
			ra, rb := <-first, <-other
			if rb.status == http.StatusOK {
				ra, rb = rb, ra
				a, b, oldA, oldB = b, a, oldB, oldA
			}
			want(t, ra, http.StatusOK)
			want(t, rb, http.StatusConflict)
			if got := state(t, a); got != (snapshot{"confirmed", "booked", "created,rescheduled"}) || slotStatus(oldA) != "available" || slotStatus(dest) != "booked" {
				t.Errorf("winning move: %+v", got)
			}
			if got := state(t, b); got != (snapshot{"pending", "reserved", "created"}) || slotStatus(oldB) != "reserved" {
				t.Errorf("rejected move: %+v", got)
			}
			// Even a legacy destination with a stale available status must reject the active-slot unique conflict atomically.
			if _, err := admin.Exec(ctx, "UPDATE appointment_slots SET status='available' WHERE tenant_id=$1 AND id=$2", clinicA, dest); err != nil {
				t.Fatal(err)
			}
			want(t, move(second, b, dest, clinicA, tokenA), http.StatusConflict)
			if got := state(t, b); got != (snapshot{"pending", "reserved", "created"}) || slotStatus(dest) != "available" {
				t.Errorf("mid-operation conflict changed a slot or appointment: %+v", got)
			}
			if _, err := admin.Exec(ctx, "UPDATE appointment_slots SET status='booked' WHERE tenant_id=$1 AND id=$2", clinicA, dest); err != nil {
				t.Fatal(err)
			}
			cancelDest := newSlot(13)
			go func() { first <- move(address, b, cancelDest, clinicA, tokenA) }()
			go func() { other <- request(http.MethodPost, second, adminPath(b, "cancel"), clinicA, tokenA, "{}") }()
			moved := <-first
			want(t, <-other, http.StatusOK)
			history := "created,cancelled"
			if moved.status == http.StatusOK {
				history = "created,rescheduled,cancelled"
			} else {
				want(t, moved, http.StatusBadRequest)
			}
			if got := state(t, b); got != (snapshot{"cancelled", "available", history}) || slotStatus(oldB) != "available" || slotStatus(cancelDest) != "available" {
				t.Errorf("reschedule and cancel: %+v", got)
			}

			expired, expiredSlot := seed(t, 14, now.Add(-time.Minute))
			want(t, move(address, expired, cancelDest, clinicA, tokenA), http.StatusBadRequest)
			if got := state(t, expired); got != (snapshot{"pending", "reserved", "created"}) || slotStatus(expiredSlot) != "reserved" || slotStatus(cancelDest) != "available" {
				t.Errorf("expired hold move: %+v", got)
			}
			want(t, request(http.MethodPost, address, adminPath(expired, "cancel"), clinicA, tokenA, "{}"), http.StatusOK)

			t.Run("history deadlock retries are bounded and roll back the move", func(t *testing.T) {
				if _, err := admin.Exec(ctx, `
					CREATE SEQUENCE fixture_reschedule_attempts;
					CREATE FUNCTION fixture_reschedule_history() RETURNS trigger LANGUAGE plpgsql SECURITY DEFINER
					SET search_path = pg_catalog AS $$
					BEGIN
						IF nextval('public.fixture_reschedule_attempts') = 1 OR NEW.reason = 'fixture-always-fail' THEN
							RAISE deadlock_detected USING MESSAGE = 'fixture history failure';
						END IF;
						RETURN NEW;
					END $$;
					CREATE TRIGGER fixture_reschedule_history BEFORE INSERT ON appointment_status_history
					FOR EACH ROW WHEN (NEW.action = 'rescheduled' AND NEW.reason IN ('fixture-retry','fixture-always-fail'))
					EXECUTE FUNCTION fixture_reschedule_history();`); err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() {
					if _, err := admin.Exec(ctx, `DROP TRIGGER fixture_reschedule_history ON appointment_status_history;
						DROP FUNCTION fixture_reschedule_history(); DROP SEQUENCE fixture_reschedule_attempts;`); err != nil {
						t.Error(err)
					}
				})
				app, old := seed(t, 15, now.Add(time.Hour))
				dest := newSlot(16)
				moveWithReason := func(reason string, slot uuid.UUID) result {
					return request(http.MethodPost, second, adminPath(app, "reschedule"), clinicA, tokenA,
						`{"new_slot_id":"`+slot.String()+`","reason":"`+reason+`"}`)
				}
				want(t, moveWithReason("fixture-retry", dest), http.StatusOK)
				var previous, next, actor string
				if err := admin.QueryRow(ctx, `SELECT metadata->>'previous_slot_id',metadata->>'new_slot_id',actor_id::text
					FROM appointment_status_history WHERE tenant_id=$1 AND appointment_id=$2 AND action='rescheduled'`, clinicA, app).
					Scan(&previous, &next, &actor); err != nil {
					t.Fatal(err)
				}
				if previous != old.String() || next != dest.String() || actor != ownerA.String() {
					t.Fatalf("unexpected audit fields: previous=%s next=%s actor=%s", previous, next, actor)
				}
				want(t, moveWithReason("fixture-always-fail", old), http.StatusInternalServerError)
				var attempts int
				if err := admin.QueryRow(ctx, "SELECT last_value FROM fixture_reschedule_attempts").Scan(&attempts); err != nil {
					t.Fatal(err)
				}
				if got := state(t, app); attempts != 5 || got != (snapshot{"confirmed", "booked", "created,rescheduled"}) || slotStatus(old) != "available" || slotStatus(dest) != "booked" {
					t.Errorf("history retry or rollback: attempts=%d state=%+v", attempts, got)
				}
			})
		})
		t.Run("confirm races with guest cancellation and cannot regain a reused slot", func(t *testing.T) {
			app, slot := seed(t, 0, now.Add(time.Hour))
			want(t, request(http.MethodPost, address, adminPath(app, "confirm"), clinicB, tokenB, ""), http.StatusNotFound)
			want(t, request(http.MethodPost, address, adminPath(app, "confirm"), clinicA, therapistToken, ""), http.StatusForbidden)
			started := make(chan struct{})
			confirm, cancel := make(chan result, 1), make(chan result, 1)
			go func() {
				<-started
				confirm <- request(http.MethodPost, address, adminPath(app, "confirm"), clinicA, tokenA, "")
			}()
			go func() {
				<-started
				cancel <- request(http.MethodPost, second, publicPath(app)+"/cancel", uuid.Nil, "", "{}")
			}()
			close(started)
			confirmed := <-confirm
			want(t, <-cancel, http.StatusOK)
			if confirmed.err != nil || (confirmed.status != http.StatusOK && confirmed.status != http.StatusBadRequest) {
				t.Errorf("confirm race: %+v", confirmed)
			}
			history := "created,cancelled"
			if confirmed.status == http.StatusOK {
				history = "created,confirmed,cancelled"
			}
			if got := state(t, app); got != (snapshot{"cancelled", "available", history}) {
				t.Errorf("cancel race: %+v", got)
			}
			body := `{"therapist_id":"` + therapist.String() + `","slot_id":"` + slot.String() + `","guest_name":"New guest","guest_phone":"09120001094"}`
			want(t, request(http.MethodPost, second, "/v1/public/appointments", uuid.Nil, "", body), http.StatusCreated)
			want(t, request(http.MethodPost, address, adminPath(app, "confirm"), clinicA, tokenA, ""), http.StatusBadRequest)
			want(t, request(http.MethodPost, address, adminPath(app, "cancel"), clinicA, tokenA, "{}"), http.StatusBadRequest)
			if got := state(t, app); got != (snapshot{"cancelled", "reserved", history}) {
				t.Errorf("old appointment altered a new hold: %+v", got)
			}
		})
		t.Run("late confirmation cannot beat expiry", func(t *testing.T) {
			app, _ := seed(t, 1, now.Add(time.Hour))
			waitCtx, stop := context.WithTimeout(ctx, 6*time.Second)
			defer stop()
			gate, err := admin.Begin(waitCtx)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if err := gate.Rollback(ctx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
					t.Error(err)
				}
			})
			if _, err := gate.Exec(waitCtx, "SELECT id FROM appointments WHERE id=$1 FOR UPDATE", app); err != nil {
				t.Fatal(err)
			}
			confirmed := make(chan result, 1)
			go func() {
				confirmed <- request(http.MethodPost, address, adminPath(app, "confirm"), clinicA, tokenA, "")
			}()
			for {
				var waiting bool
				if err := gate.QueryRow(waitCtx, `SELECT EXISTS (SELECT FROM pg_locks WHERE NOT granted
					AND pg_backend_pid()=ANY(pg_blocking_pids(pid)))`).Scan(&waiting); err != nil {
					t.Fatal(err)
				}
				if waiting {
					break
				}
				select {
				case early := <-confirmed:
					t.Fatalf("confirmation returned before the appointment lock: %+v", early)
				case <-waitCtx.Done():
					t.Fatal("confirmation did not wait for the appointment lock")
				case <-time.After(10 * time.Millisecond):
				}
			}
			if _, err := gate.Exec(waitCtx, "UPDATE appointments SET expires_at=clock_timestamp() WHERE id=$1", app); err != nil {
				t.Fatal(err)
			}
			expiry := make(chan result, 1)
			go func() { expiry <- request(http.MethodGet, second, publicPath(app), uuid.Nil, "", "") }()
			if err := gate.Commit(waitCtx); err != nil {
				t.Fatal(err)
			}
			want(t, <-expiry, http.StatusOK)
			want(t, <-confirmed, http.StatusBadRequest)
			if got := state(t, app); got != (snapshot{"expired", "available", "created,expired"}) {
				t.Errorf("expire race: %+v", got)
			}
		})
		t.Run("expiry sweep reuses the same transition", func(t *testing.T) {
			app, _ := seed(t, 2, now.Add(-time.Minute))
			for _, expected := range []int{1, 0} {
				count, err := service.ExpirePendingAppointments(scope, clinicA, time.Now())
				if err != nil || count != expected {
					t.Errorf("expire count=%d (%v); want %d", count, err, expected)
				}
			}
			if got := state(t, app); got != (snapshot{"expired", "available", "created,expired"}) {
				t.Errorf("expiry sweep: %+v", got)
			}
		})
		t.Run("history failure rolls back confirmation", func(t *testing.T) {
			app, _ := seed(t, 3, now.Add(time.Hour))
			waitCtx, end := context.WithTimeout(scope, 6*time.Second)
			defer end()
			gate, err := admin.Begin(waitCtx)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if err := gate.Rollback(ctx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
					t.Error(err)
				}
			})
			if _, err := gate.Exec(waitCtx, "LOCK TABLE appointment_status_history IN SHARE MODE"); err != nil {
				t.Fatal(err)
			}
			opCtx, stop := context.WithCancel(waitCtx)
			defer stop()
			confirmation := make(chan error, 1)
			go func() {
				_, err := service.ConfirmAdminAppointment(opCtx, clinicA, app, "owner", ownerA, time.Now())
				confirmation <- err
			}()
			wait := func(wanted bool) {
				t.Helper()
				for {
					var waiting bool
					if err := gate.QueryRow(waitCtx, `SELECT EXISTS (SELECT FROM pg_locks WHERE NOT granted
						AND pg_backend_pid()=ANY(pg_blocking_pids(pid)))`).Scan(&waiting); err != nil {
						t.Fatal(err)
					}
					if waiting == wanted {
						return
					}
					select {
					case err := <-confirmation:
						t.Fatalf("confirmation ended before history lock: %v", err)
					case <-waitCtx.Done():
						t.Fatal("history lock wait expired")
					case <-time.After(10 * time.Millisecond):
					}
				}
			}
			wait(true)
			stop()
			if err := <-confirmation; err == nil {
				t.Fatal("canceled confirmation succeeded")
			}
			wait(false)
			if err := gate.Rollback(waitCtx); err != nil {
				t.Fatal(err)
			}
			if got := state(t, app); got != (snapshot{"pending", "reserved", "created"}) {
				t.Errorf("history rollback: %+v", got)
			}
			want(t, request(http.MethodPost, second, adminPath(app, "cancel"), clinicA, tokenA, "{}"), http.StatusOK)
			if got := state(t, app); got != (snapshot{"cancelled", "available", "created,cancelled"}) {
				t.Errorf("staff cancellation after rollback: %+v", got)
			}
		})
	})
}
