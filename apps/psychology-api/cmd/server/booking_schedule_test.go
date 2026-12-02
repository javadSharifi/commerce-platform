package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"sync"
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

func checkBookingSchedule(t *testing.T, store *db.Store, tenant, otherTenant, owner uuid.UUID, host, address, token string) {
	t.Helper()
	t.Run("schedule changes and generation are consistent", func(t *testing.T) {
		ctx := context.Background()
		scope := tenantctx.With(ctx, tenant)
		admin := dbfixture.Connect(t, dbfixture.AdminDSN, "phase1_admin")
		loc, err := time.LoadLocation("Asia/Tehran")
		if err != nil {
			t.Fatal(err)
		}
		date := time.Now().In(loc).AddDate(0, 0, 5)
		day := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, loc)
		therapist, booked, available := uuid.New(), uuid.New(), uuid.New()
		dow := booking.GoWeekdayToDayOfWeek(day.Weekday())
		if err := store.WithTenantTx(scope, func(tx pgx.Tx, tid uuid.UUID) error {
			if _, err := tx.Exec(ctx, `INSERT INTO therapists (id,tenant_id,user_id,name,slug,session_duration_minutes,is_active)
				VALUES ($1,$2,$3,'Schedule fixture','schedule-fixture',60,true)`, therapist, tid, owner); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `INSERT INTO therapist_working_hours (tenant_id,therapist_id,day_of_week,start_time,end_time)
				VALUES ($1,$2,$3,'09:00','12:00')`, tid, therapist, dow); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, `INSERT INTO appointment_slots (id,tenant_id,therapist_id,starts_at,ends_at,status)
				VALUES ($1,$3,$4,$5,$6,'booked'),($2,$3,$4,$7,$8,'available')`, booked, available, tid, therapist,
				day.Add(9*time.Hour+30*time.Minute), day.Add(10*time.Hour+30*time.Minute), day.Add(11*time.Hour), day.Add(12*time.Hour))
			return err
		}); err != nil {
			t.Fatal(err)
		}
		api := "/v1/admin/therapists/" + therapist.String()
		client := &http.Client{Timeout: 8 * time.Second}
		t.Cleanup(client.CloseIdleConnections)
		request := func(target, method, path string, body any, status int, out any) {
			t.Helper()
			payload, err := json.Marshal(body)
			if err != nil {
				t.Error(err)
				return
			}
			req, err := http.NewRequest(method, "http://"+target+api+path, strings.NewReader(string(payload)))
			if err != nil {
				t.Error(err)
				return
			}
			req.Host = host
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("X-Tenant-ID", tenant.String())
			req.AddCookie(&http.Cookie{Name: "session_token", Value: token})
			res, err := client.Do(req)
			if err != nil {
				t.Error(err)
				return
			}
			defer res.Body.Close()
			if res.StatusCode != status {
				t.Errorf("%s %s: status %d, want %d", method, path, res.StatusCode, status)
				return
			}
			if out != nil {
				if err := json.NewDecoder(res.Body).Decode(out); err != nil {
					t.Error(err)
				}
			}
		}
		hours := map[string]any{"hours": []map[string]any{
			{"day_of_week": dow, "start_time": "09:00", "end_time": "12:00", "is_active": true},
			{"day_of_week": dow, "start_time": "10:30", "end_time": "12:30", "is_active": true},
		}}
		counts := func(t *testing.T, wantHours, wantExceptions, wantAvailable int) {
			t.Helper()
			var h, e, a, b int
			if err := store.WithTenantTx(scope, func(tx pgx.Tx, tid uuid.UUID) error {
				return tx.QueryRow(ctx, `SELECT
					(SELECT count(*) FROM therapist_working_hours WHERE tenant_id=$1 AND therapist_id=$2),
					(SELECT count(*) FROM therapist_schedule_exceptions WHERE tenant_id=$1 AND therapist_id=$2),
					(SELECT count(*) FROM appointment_slots WHERE tenant_id=$1 AND therapist_id=$2 AND status='available'),
					(SELECT count(*) FROM appointment_slots WHERE tenant_id=$1 AND therapist_id=$2 AND id=$3 AND status='booked')`,
					tid, therapist, booked).Scan(&h, &e, &a, &b)
			}); err != nil {
				t.Fatal(err)
			}
			if h != wantHours || e != wantExceptions || a != wantAvailable || b != 1 {
				t.Errorf("hours=%d exceptions=%d available=%d booked=%d; want %d,%d,%d,1", h, e, a, b, wantHours, wantExceptions, wantAvailable)
			}
		}
		clearFault := func() {
			t.Helper()
			if _, err := admin.Exec(ctx, `DROP TRIGGER IF EXISTS fixture_schedule_cleanup ON appointment_slots;
				DROP FUNCTION IF EXISTS fixture_schedule_cleanup();`); err != nil {
				t.Error(err)
			}
		}
		enableFault := func() {
			t.Helper()
			if _, err := admin.Exec(ctx, `CREATE FUNCTION fixture_schedule_cleanup() RETURNS trigger LANGUAGE plpgsql AS $$
			BEGIN
				IF EXISTS (SELECT FROM therapists WHERE tenant_id=OLD.tenant_id AND id=OLD.therapist_id AND slug='schedule-fixture') THEN
					RAISE check_violation USING MESSAGE='fixture slot cleanup failure';
				END IF;
				RETURN OLD;
			END $$;
			CREATE TRIGGER fixture_schedule_cleanup BEFORE DELETE ON appointment_slots FOR EACH ROW EXECUTE FUNCTION fixture_schedule_cleanup();`); err != nil {
				t.Fatal(err)
			}
		}
		t.Cleanup(clearFault)
		enableFault()
		request(address, http.MethodPut, "/working-hours", hours, http.StatusInternalServerError, nil)
		counts(t, 1, 0, 1)
		clearFault()
		request(address, http.MethodPut, "/working-hours", hours, http.StatusOK, nil)
		counts(t, 2, 0, 0)

		historical, unaffected := uuid.New(), uuid.New()
		addSlot := func(id uuid.UUID, start time.Time) {
			t.Helper()
			if _, err := admin.Exec(ctx, `INSERT INTO appointment_slots (id,tenant_id,therapist_id,starts_at,ends_at)
				VALUES ($1,$2,$3,$4,$5)`, id, tenant, therapist, start, start.Add(time.Hour)); err != nil {
				t.Fatal(err)
			}
		}
		addSlot(available, day.Add(13*time.Hour))
		addSlot(historical, day.Add(11*time.Hour))
		addSlot(unaffected, day.AddDate(0, 0, 1).Add(11*time.Hour))
		if _, err := admin.Exec(ctx, `INSERT INTO appointments (tenant_id,therapist_id,slot_id,status,guest_name,guest_phone,guest_lookup_hash,expires_at)
			VALUES ($1,$2,$3,'cancelled','Fixture guest','09120001078','fixture-schedule',now())`, tenant, therapist, historical); err != nil {
			t.Fatal(err)
		}
		civilDay := day.Format(time.DateOnly)
		exception := map[string]any{"date": civilDay, "is_unavailable": true, "start_time": "11:20", "end_time": "11:40"}
		enableFault()
		request(address, http.MethodPost, "/exceptions", exception, http.StatusInternalServerError, nil)
		counts(t, 2, 0, 3)
		clearFault()
		var saved struct {
			ID    string `json:"id"`
			Start string `json:"start_time"`
			End   string `json:"end_time"`
		}
		request(address, http.MethodPost, "/exceptions", exception, http.StatusCreated, &saved)
		counts(t, 2, 1, 1)
		if saved.Start != "11:20:00" || saved.End != "11:40:00" {
			t.Errorf("partial exception times: %+v", saved)
		}
		generate := map[string]string{"from_date": civilDay, "to_date": civilDay}
		var duringException booking.GenerateSlotsResult
		request(address, http.MethodPost, "/slots/generate", generate, http.StatusOK, &duringException)
		if duringException.GeneratedCount != 0 || duringException.SkippedCount != 5 {
			t.Errorf("generation during partial exception: %+v", duringException)
		}
		addSlot(available, day.Add(13*time.Hour))
		enableFault()
		request(address, http.MethodDelete, "/exceptions/"+saved.ID, nil, http.StatusInternalServerError, nil)
		counts(t, 2, 1, 2)
		clearFault()
		request(address, http.MethodDelete, "/exceptions/"+saved.ID, nil, http.StatusOK, nil)
		counts(t, 2, 0, 1)

		second, _ := startFixtureServer(t, owner.String())
		var results [2]booking.GenerateSlotsResult
		var wg sync.WaitGroup
		for i, target := range []string{address, second} {
			wg.Add(1)
			go func() {
				defer wg.Done()
				request(target, http.MethodPost, "/slots/generate", generate, http.StatusOK, &results[i])
			}()
		}
		wg.Wait()
		if total := results[0].GeneratedCount + results[1].GeneratedCount; total != 1 {
			t.Errorf("concurrent generation: %+v", results)
		}
		counts(t, 2, 0, 2)
		var startsAt time.Time
		if err := admin.QueryRow(ctx, "SELECT starts_at FROM appointment_slots WHERE tenant_id=$1 AND id=$2 AND status='available'", tenant, historical).Scan(&startsAt); err != nil {
			t.Error(err)
		} else if want := day.Add(11 * time.Hour); !startsAt.Equal(want) {
			t.Errorf("Tehran slot start %s, want %s", startsAt, want)
		}
		var repeated booking.GenerateSlotsResult
		request(address, http.MethodPost, "/slots/generate", generate, http.StatusOK, &repeated)
		if repeated.GeneratedCount != 0 || repeated.SkippedCount != 5 {
			t.Errorf("repeated generation: %+v", repeated)
		}
		request(address, http.MethodPost, "/slots/generate", map[string]string{
			"from_date": civilDay, "to_date": day.AddDate(0, 0, 30).Format(time.DateOnly),
		}, http.StatusBadRequest, nil)
		request(address, http.MethodPost, "/slots/generate", map[string]string{
			"from_date": day.AddDate(0, 0, 1).Format(time.DateOnly), "to_date": civilDay,
		}, http.StatusBadRequest, nil)

		service := booking.NewService(bookingdb.New(store.Pool())).WithAppointmentStore(store)
		foreign := tenantctx.With(ctx, otherTenant)
		if _, err := service.GenerateSlots(foreign, otherTenant, therapist, day, day); !errors.Is(err, booking.ErrTherapistNotFound) {
			t.Errorf("another clinic generated slots: %v", err)
		}
		otherTherapist := auth.WithUser(auth.WithRole(scope, "therapist"), &auth.PanelUser{ID: uuid.New()})
		if _, err := service.SetWorkingHours(otherTherapist, tenant, therapist, nil); !errors.Is(err, booking.ErrUnauthorizedTherapist) {
			t.Errorf("another therapist replaced hours: %v", err)
		}

		if _, err := admin.Exec(ctx, `CREATE FUNCTION fixture_schedule_insert() RETURNS trigger LANGUAGE plpgsql AS $$
			BEGIN
				IF (NEW.starts_at AT TIME ZONE 'Asia/Tehran')::time = '10:00' AND EXISTS (
					SELECT FROM therapists WHERE tenant_id=NEW.tenant_id AND id=NEW.therapist_id AND slug='schedule-fixture'
				) THEN
					RAISE check_violation USING MESSAGE='fixture slot insert failure';
				END IF;
				RETURN NEW;
			END $$;
			CREATE TRIGGER fixture_schedule_insert BEFORE INSERT ON appointment_slots FOR EACH ROW EXECUTE FUNCTION fixture_schedule_insert();`); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if _, err := admin.Exec(ctx, `DROP TRIGGER fixture_schedule_insert ON appointment_slots;
				DROP FUNCTION fixture_schedule_insert();`); err != nil {
				t.Error(err)
			}
		})
		nextWeek := day.AddDate(0, 0, 7).Format(time.DateOnly)
		request(address, http.MethodPost, "/slots/generate", map[string]string{
			"from_date": nextWeek, "to_date": nextWeek,
		}, http.StatusInternalServerError, nil)
		counts(t, 2, 0, 2)

		t.Run("calendar replacement preserves a reservation already holding the slot lock", func(t *testing.T) {
			slot := uuid.New()
			addSlot(slot, day.AddDate(0, 0, 2).Add(11*time.Hour))
			waitCtx, stop := context.WithTimeout(scope, 6*time.Second)
			defer stop()
			gate, err := admin.Begin(waitCtx)
			if err != nil {
				t.Fatal(err)
			}
			defer func() {
				if err := gate.Rollback(ctx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
					t.Error(err)
				}
			}()
			if _, err := gate.Exec(waitCtx, "LOCK TABLE appointment_status_history IN SHARE MODE"); err != nil {
				t.Fatal(err)
			}
			reserved := make(chan error, 1)
			go func() {
				_, err := service.CreatePublicAppointment(waitCtx, tenant, booking.CreatePublicAppointmentInput{
					TherapistID: therapist, SlotID: slot, GuestName: "Concurrent guest", GuestPhone: "09120001081",
				}, time.Now())
				reserved <- err
			}()
			waitFor := func(query string) {
				t.Helper()
				for {
					var waiting bool
					if err := gate.QueryRow(waitCtx, query).Scan(&waiting); err != nil {
						t.Fatal(err)
					}
					if waiting {
						return
					}
					select {
					case err := <-reserved:
						t.Fatalf("reservation finished before observing lock wait: %v", err)
					case <-waitCtx.Done():
						t.Fatal("calendar lock wait expired")
					case <-time.After(10 * time.Millisecond):
					}
				}
			}
			waitFor(`SELECT EXISTS(SELECT FROM pg_locks WHERE NOT granted AND pg_backend_pid()=ANY(pg_blocking_pids(pid)))`)
			updated := make(chan struct{})
			go func() {
				defer close(updated)
				request(second, http.MethodPut, "/working-hours", hours, http.StatusOK, nil)
			}()
			waitFor(`SELECT EXISTS(SELECT FROM pg_locks reservation JOIN pg_locks edit ON reservation.pid=ANY(pg_blocking_pids(edit.pid))
				WHERE NOT reservation.granted AND NOT edit.granted AND pg_backend_pid()=ANY(pg_blocking_pids(reservation.pid)))`)
			if err := gate.Commit(waitCtx); err != nil {
				t.Fatal(err)
			}
			if err := <-reserved; err != nil {
				t.Fatal(err)
			}
			<-updated
			var slotState, appointmentState string
			if err := admin.QueryRow(ctx, `SELECT s.status,a.status FROM appointment_slots s JOIN appointments a
				ON a.tenant_id=s.tenant_id AND a.slot_id=s.id WHERE s.tenant_id=$1 AND s.id=$2`, tenant, slot).
				Scan(&slotState, &appointmentState); err != nil {
				t.Fatal(err)
			}
			if slotState != "reserved" || appointmentState != "pending" {
				t.Errorf("calendar replacement changed reservation: slot=%s appointment=%s", slotState, appointmentState)
			}
		})
	})
}
