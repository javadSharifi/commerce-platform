package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"psychology/api/internal/platform/db"
	"psychology/api/internal/platform/tenantctx"
	"psychology/api/internal/testsupport/dbfixture"
	"psychology/api/internal/workshops"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func checkWorkshopReservations(t *testing.T, store *db.Store, tenant, owner uuid.UUID, host, otherHost, address string) {
	t.Helper()
	t.Run("workshop reservations are atomic across API processes", func(t *testing.T) {
		ctx := context.Background()
		scope := tenantctx.With(ctx, tenant)
		admin := dbfixture.Connect(t, dbfixture.AdminDSN, "phase1_admin")
		second, _ := startFixtureServer(t, owner.String())
		client := &http.Client{Timeout: 8 * time.Second}
		t.Cleanup(client.CloseIdleConnections)
		seed := func(t *testing.T, capacity int, amount int64, deadline time.Time) uuid.UUID {
			t.Helper()
			id := uuid.New()
			if _, err := admin.Exec(ctx, `INSERT INTO workshops
				(id,tenant_id,title,slug,instructor_name,location,starts_at,ends_at,registration_deadline,capacity,price_rials,status)
				VALUES ($1,$2,'Workshop fixture',$3,'Instructor','Tehran',$4,$5,$6,$7,$8,'published')`,
				id, tenant, id.String(), deadline.Add(time.Hour), deadline.Add(2*time.Hour), deadline, capacity, amount); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				_, _ = admin.Exec(context.Background(), "DELETE FROM payment_attempts WHERE tenant_id=$1 AND purchase_id IN (SELECT id FROM purchases WHERE tenant_id=$1 AND item_id=$2)", tenant, id)
				_, _ = admin.Exec(context.Background(), "DELETE FROM workshop_registrations WHERE tenant_id=$1 AND workshop_id=$2", tenant, id)
				_, _ = admin.Exec(context.Background(), "DELETE FROM purchases WHERE tenant_id=$1 AND item_id=$2", tenant, id)
				_, _ = admin.Exec(context.Background(), "DELETE FROM workshops WHERE tenant_id=$1 AND id=$2", tenant, id)
			})
			return id
		}
		type result struct {
			ID        string     `json:"registration_id"`
			Token     string     `json:"lookup_token"`
			Status    string     `json:"status"`
			Code      string     `json:"code"`
			ExpiresAt *time.Time `json:"expires_at"`
			status    int
			cache     string
			err       error
		}
		request := func(method, target, name, path, token, body string) result {
			req, err := http.NewRequest(method, "http://"+target+"/v1/public/workshops/"+path, strings.NewReader(body))
			if err != nil {
				return result{err: err}
			}
			req.Host = name
			req.Header.Set("X-Guest-Token", token)
			req.Header.Set("X-Tenant-ID", tenant.String())
			req.Header.Set("Content-Type", "application/json")
			resp, err := client.Do(req)
			if err != nil {
				return result{err: err}
			}
			defer resp.Body.Close()
			out := result{status: resp.StatusCode, cache: resp.Header.Get("Cache-Control")}
			out.err = json.NewDecoder(resp.Body).Decode(&out)
			return out
		}
		register := func(target, name string, ws uuid.UUID, guest, phone, token string) result {
			body, err := json.Marshal(map[string]string{"guest_name": guest, "guest_phone": phone})
			if err != nil {
				return result{err: err}
			}
			return request(http.MethodPost, target, name, ws.String()+"/register", token, string(body))
		}
		status := func(name, id, token string) result {
			return request(http.MethodGet, second, name, "registrations/"+id+"?lookup_token="+url.QueryEscape(token), "", "")
		}
		want := func(t *testing.T, got result, expected int, code string) {
			t.Helper()
			if got.err != nil || got.status != expected || got.Code != code || got.cache != "private, no-store" {
				t.Errorf("response HTTP=%d code=%q cache=%q err=%v; want %d %q private, no-store", got.status, got.Code, got.cache, got.err, expected, code)
			}
			if expected >= 400 && (got.ID != "" || got.Token != "") {
				t.Error("error response disclosed registration credentials")
			}
		}
		rows := func(t *testing.T, workshopID uuid.UUID, expectedLive, expectedExpired int) {
			t.Helper()
			var live, expired int
			if err := store.WithTenantTx(scope, func(tx pgx.Tx, id uuid.UUID) error {
				return tx.QueryRow(ctx, `SELECT count(*) FILTER (WHERE status IN ('confirmed','pending_payment')),
					count(*) FILTER (WHERE status='expired') FROM workshop_registrations WHERE tenant_id=$1 AND workshop_id=$2`,
					id, workshopID).Scan(&live, &expired)
			}); err != nil {
				t.Fatal(err)
			}
			if live != expectedLive || expired != expectedExpired {
				t.Errorf("registrations live=%d expired=%d; want %d,%d", live, expired, expectedLive, expectedExpired)
			}
		}
		contend := func(ws uuid.UUID, phones [2]string) (result, result, string) {
			responses := [2]chan result{make(chan result, 1), make(chan result, 1)}
			start := make(chan struct{})
			for i, target := range []string{address, second} {
				go func() {
					<-start
					responses[i] <- register(target, host, ws, "Fixture guest", phones[i], "client-supplied")
				}()
			}
			close(start)
			winner, loser := <-responses[0], <-responses[1]
			phone := phones[0]
			if loser.status == http.StatusCreated {
				winner, loser, phone = loser, winner, phones[1]
			}
			return winner, loser, phone
		}
		t.Run("last free seat and authorized retry", func(t *testing.T) {
			ws := seed(t, 1, 0, time.Now().Add(time.Hour))
			winner, loser, phone := contend(ws, [2]string{"09120001061", "09120001062"})
			want(t, winner, http.StatusCreated, "")
			want(t, loser, http.StatusConflict, "CAPACITY_FULL")
			if winner.Status != "confirmed" || winner.ExpiresAt != nil || winner.Token == "client-supplied" || winner.Token == "" {
				t.Error("free registration did not return confirmation with a new lookup credential")
			}
			want(t, register(second, host, ws, "Other caller", phone, "client-supplied"), http.StatusConflict, "DUPLICATE_REGISTRATION")
			retry := register(second, host, ws, "Fixture guest", "+98"+phone[1:], winner.Token)
			want(t, retry, http.StatusCreated, "")
			if retry.ID != winner.ID || retry.Token != winner.Token {
				t.Error("authorized retry created a different registration")
			}
			want(t, status(host, winner.ID, winner.Token), http.StatusOK, "")
			want(t, status(host, winner.ID, "client-supplied"), http.StatusNotFound, "NOT_FOUND")
			want(t, status(otherHost, winner.ID, winner.Token), http.StatusNotFound, "NOT_FOUND")
			want(t, register(second, otherHost, ws, "Fixture guest", phone, winner.Token), http.StatusNotFound, "WORKSHOP_NOT_FOUND")
			rows(t, ws, 1, 0)
			var events int
			if err := admin.QueryRow(ctx, `SELECT count(*) FROM outbox_events WHERE tenant_id=$1 AND event_type='education.updated'
				AND payload->>'host'=$2 AND (payload->'paths') ? $3`, tenant, host, "/workshops/"+ws.String()).Scan(&events); err != nil {
				t.Fatal(err)
			}
			if events != 1 {
				t.Errorf("expected one availability event across registration and retry, got %d", events)
			}
		})
		t.Run("normalized phone races share one paid hold", func(t *testing.T) {
			ws := seed(t, 2, 10000, time.Now().Add(time.Hour))
			latestClock := func() time.Time {
				t.Helper()
				var databaseTime time.Time
				if err := admin.QueryRow(ctx, "SELECT clock_timestamp()").Scan(&databaseTime); err != nil {
					t.Fatal(err)
				}
				appTime := time.Now().Truncate(time.Microsecond)
				if databaseTime.After(appTime) {
					return databaseTime
				}
				return appTime
			}
			before := latestClock()
			winner, loser, _ := contend(ws, [2]string{"09120001064", "+989120001064"})
			after := latestClock()
			want(t, winner, http.StatusCreated, "")
			want(t, loser, http.StatusConflict, "DUPLICATE_REGISTRATION")
			if winner.Status != "pending_payment" || winner.ExpiresAt == nil ||
				winner.ExpiresAt.Before(before.Add(15*time.Minute)) || winner.ExpiresAt.After(after.Add(15*time.Minute)) {
				t.Error("paid registration was not a single 15-minute hold")
			}
			rows(t, ws, 1, 0)
		})
		t.Run("deadline is rechecked after waiting for the workshop lock", func(t *testing.T) {
			ws := seed(t, 1, 0, time.Now().Add(time.Hour))
			waitCtx, stop := context.WithTimeout(ctx, 6*time.Second)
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
			if _, err := gate.Exec(waitCtx, "SELECT id FROM workshops WHERE tenant_id=$1 AND id=$2 FOR UPDATE", tenant, ws); err != nil {
				t.Fatal(err)
			}
			response := make(chan result, 1)
			go func() { response <- register(second, host, ws, "Late guest", "09120001065", "") }()
			for {
				var waiting bool
				if err := gate.QueryRow(waitCtx, `SELECT EXISTS(SELECT FROM pg_locks WHERE NOT granted
					AND pg_backend_pid()=ANY(pg_blocking_pids(pid)))`).Scan(&waiting); err != nil {
					t.Fatal(err)
				}
				if waiting {
					break
				}
				select {
				case res := <-response:
					t.Fatalf("registration returned %d before waiting for the parent lock", res.status)
				case <-waitCtx.Done():
					t.Fatal("workshop lock wait expired")
				case <-time.After(10 * time.Millisecond):
				}
			}
			if _, err := gate.Exec(waitCtx, "UPDATE workshops SET registration_deadline=clock_timestamp() WHERE tenant_id=$1 AND id=$2", tenant, ws); err != nil {
				t.Fatal(err)
			}
			if err := gate.Commit(waitCtx); err != nil {
				t.Fatal(err)
			}
			want(t, <-response, http.StatusBadRequest, "DEADLINE_PASSED")
			rows(t, ws, 0, 0)
		})
		t.Run("expired paid hold permits the same phone with a distinct credential", func(t *testing.T) {
			deadline := time.Now().Add(8 * time.Minute).Truncate(time.Microsecond)
			ws := seed(t, 1, 10000, deadline)
			phone := "09120001063"
			first := register(address, host, ws, "First guest", phone, "")
			want(t, first, http.StatusCreated, "")
			if first.status != http.StatusCreated {
				return
			}
			if first.Status != "pending_payment" || first.ExpiresAt == nil || !first.ExpiresAt.Equal(deadline) {
				t.Error("paid hold did not respect the registration deadline")
			}

			var purchase, attempt string
			if err := admin.QueryRow(ctx, `SELECT p.status,a.status FROM workshop_registrations r
				JOIN purchases p ON p.tenant_id=r.tenant_id AND p.id=r.purchase_id
				JOIN payment_attempts a ON a.tenant_id=p.tenant_id AND a.purchase_id=p.id
				WHERE r.tenant_id=$1 AND r.id=$2 AND p.item_id=$3 AND p.amount_rials=10000 AND a.amount_rials=10000`,
				tenant, first.ID, ws).Scan(&purchase, &attempt); err != nil || purchase != "pending" || attempt != "initiated" {
				t.Fatalf("workshop checkout did not persist the linked purchase and attempt: %s/%s (%v)", purchase, attempt, err)
			}
			if _, err := admin.Exec(ctx, "UPDATE workshop_registrations SET expires_at=clock_timestamp() WHERE tenant_id=$1 AND id=$2", tenant, first.ID); err != nil {
				t.Fatal(err)
			}
			elapsed := status(host, first.ID, first.Token)
			want(t, elapsed, http.StatusOK, "")
			if elapsed.Status != "expired" {
				t.Error("elapsed paid hold still appeared active in tracking")
			}
			if _, err := admin.Exec(ctx, `CREATE FUNCTION fixture_workshop_reservation_failure() RETURNS trigger LANGUAGE plpgsql AS $$
				BEGIN
					IF NEW.guest_name='fixture-write-failure' THEN RAISE check_violation USING MESSAGE='fixture registration insert failure'; END IF;
					RETURN NEW;
				END $$;
				CREATE TRIGGER fixture_workshop_reservation_failure BEFORE INSERT ON workshop_registrations
				FOR EACH ROW EXECUTE FUNCTION fixture_workshop_reservation_failure();`); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if _, err := admin.Exec(ctx, `DROP TRIGGER fixture_workshop_reservation_failure ON workshop_registrations;
					DROP FUNCTION fixture_workshop_reservation_failure();`); err != nil {
					t.Error(err)
				}
			})
			want(t, register(second, host, ws, "fixture-write-failure", phone, first.Token), http.StatusInternalServerError, "INTERNAL_ERROR")
			rows(t, ws, 1, 0)
			next := register(second, host, ws, "New guest", phone, first.Token)
			want(t, next, http.StatusCreated, "")
			if next.ID == first.ID || next.Token == first.Token || next.Token == "" {
				t.Error("retry after expiry reused the previous registration or lookup credential")
			}
			want(t, status(host, next.ID, first.Token), http.StatusNotFound, "NOT_FOUND")
			rows(t, ws, 1, 1)
			var savedHash string
			if err := admin.QueryRow(ctx, "SELECT guest_lookup_hash FROM workshop_registrations WHERE tenant_id=$1 AND id=$2", tenant, next.ID).Scan(&savedHash); err != nil {
				t.Fatal(err)
			}
			if savedHash == next.Token || savedHash != workshops.HashLookupToken(next.Token) {
				t.Error("registration did not persist the hash of the issued lookup credential")
			}
		})
	})
}
