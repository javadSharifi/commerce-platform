package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"psychology/api/internal/auth"
	"psychology/api/internal/platform/db"
	"psychology/api/internal/platform/tenantctx"
	"psychology/api/internal/testsupport/dbfixture"
	"psychology/api/internal/workshops"
	"psychology/api/internal/workshops/workshopsdb"

	"github.com/google/uuid"
)

func checkWorkshopMutations(t *testing.T, store *db.Store, tenant, otherTenant, owner uuid.UUID, host, address, token string) {
	t.Helper()
	t.Run("workshop changes share the reservation lock", func(t *testing.T) {
		ctx := context.Background()
		scope := tenantctx.With(ctx, tenant)
		admin := dbfixture.Connect(t, dbfixture.AdminDSN, "phase1_admin")
		second, _ := startFixtureServer(t, owner.String())
		service := workshops.NewService(workshopsdb.New(store.Pool())).WithCatalogStore(store)
		client := &http.Client{Timeout: 8 * time.Second}
		t.Cleanup(client.CloseIdleConnections)
		receptionist, receptionToken := uuid.New(), uuid.NewString()
		if _, err := admin.Exec(ctx, "INSERT INTO panel_identities (id,email,password_hash,full_name) VALUES ($1,$2,'fixture','Receptionist')", receptionist, receptionist.String()+"@example.test"); err != nil {
			t.Fatal(err)
		}
		if _, err := admin.Exec(ctx, "INSERT INTO memberships (tenant_id,user_id,role) VALUES ($1,$2,'receptionist')", tenant, receptionist); err != nil {
			t.Fatal(err)
		}
		if _, err := admin.Exec(ctx, "INSERT INTO panel_sessions (user_id,token_hash,expires_at) VALUES ($1,$2,now()+interval '1 hour')", receptionist, auth.HashToken(receptionToken)); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if _, err := admin.Exec(ctx, "DELETE FROM panel_identities WHERE id=$1", receptionist); err != nil {
				t.Error(err)
			}
		})
		seed := func(t *testing.T, capacity int, price int, status string) uuid.UUID {
			t.Helper()
			id := uuid.New()
			if _, err := admin.Exec(ctx, `INSERT INTO workshops (id,tenant_id,title,slug,instructor_name,location,starts_at,ends_at,
				registration_deadline,capacity,price_rials,status) VALUES ($1,$2,'Workshop mutation',$3,'Instructor','Tehran',
				now()+interval '2 days',now()+interval '3 days',now()+interval '1 day',$4,$5,$6)`, id, tenant, id.String(), capacity, price, status); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				_, _ = admin.Exec(context.Background(), "DELETE FROM outbox_events WHERE tenant_id=$1 AND aggregate_id=$2", tenant, id)
				_, _ = admin.Exec(context.Background(), "DELETE FROM workshop_registrations WHERE tenant_id=$1 AND workshop_id=$2", tenant, id)
				_, _ = admin.Exec(context.Background(), "DELETE FROM purchases WHERE tenant_id=$1 AND item_id=$2", tenant, id)
				_, _ = admin.Exec(context.Background(), "DELETE FROM workshops WHERE tenant_id=$1 AND id=$2", tenant, id)
			})
			return id
		}
		seedPaid := func(t *testing.T, ws uuid.UUID, phone, status, purchaseStatus string) (uuid.UUID, uuid.UUID) {
			t.Helper()
			reg, purchase := uuid.New(), uuid.New()
			if _, err := admin.Exec(ctx, `INSERT INTO purchases (id,tenant_id,item_type,item_id,amount_rials,title_snapshot,status)
				VALUES ($1,$2,'workshop',$3,10000,'Workshop mutation',$4)`, purchase, tenant, ws, purchaseStatus); err != nil {
				t.Fatal(err)
			}
			if _, err := admin.Exec(ctx, `INSERT INTO workshop_registrations (id,tenant_id,workshop_id,guest_name,guest_phone,
				status,expires_at,purchase_id,guest_lookup_hash) VALUES ($1,$2,$3,'Fixture attendee',$4,$5,now()+interval '10 minutes',$6,$1::uuid::text)`,
				reg, tenant, ws, phone, status, purchase); err != nil {
				t.Fatal(err)
			}
			return reg, purchase
		}
		type response struct {
			status int
			Code   string `json:"code"`
			err    error
		}
		request := func(target, method, path, credential, body string) response {
			req, err := http.NewRequest(method, "http://"+target+"/v1/"+path, strings.NewReader(body))
			if err != nil {
				return response{err: err}
			}
			req.Host = host
			req.Header.Set("Content-Type", "application/json")
			if credential != "" {
				req.Header.Set("X-Tenant-ID", tenant.String())
				req.AddCookie(&http.Cookie{Name: "session_token", Value: credential})
			}
			res, err := client.Do(req)
			if err != nil {
				return response{err: err}
			}
			defer res.Body.Close()
			out := response{status: res.StatusCode}
			out.err = json.NewDecoder(res.Body).Decode(&out)
			return out
		}
		want := func(t *testing.T, r response, status int, code string) {
			t.Helper()
			if r.err != nil || r.status != status || (code != "" && r.Code != code) {
				t.Errorf("HTTP=%d code=%q err=%v; want %d %q", r.status, r.Code, r.err, status, code)
			}
		}
		path := func(ws uuid.UUID) string { return "admin/workshops/" + ws.String() }
		register := func(ws uuid.UUID, phone string) response {
			return request(second, http.MethodPost, "public/workshops/"+ws.String()+"/register", "",
				`{"guest_name":"Fixture guest","guest_phone":"`+phone+`"}`)
		}
		view := func(t *testing.T, ws uuid.UUID, status string, capacity, active int) {
			t.Helper()
			var gotStatus string
			var gotCapacity, gotActive int
			if err := admin.QueryRow(ctx, `SELECT status,capacity,(SELECT count(*) FROM workshop_registrations r
				WHERE r.tenant_id=w.tenant_id AND r.workshop_id=w.id AND r.status IN ('confirmed','pending_payment'))
				FROM workshops w WHERE w.tenant_id=$1 AND w.id=$2`, tenant, ws).Scan(&gotStatus, &gotCapacity, &gotActive); err != nil {
				t.Fatal(err)
			}
			if gotStatus != status || gotCapacity != capacity || gotActive != active {
				t.Errorf("workshop status=%s capacity=%d active=%d; want %s/%d/%d", gotStatus, gotCapacity, gotActive, status, capacity, active)
			}
		}
		viewPaid := func(t *testing.T, reg, purchase uuid.UUID, regStatus, purchaseStatus string) {
			t.Helper()
			var rs, ps string
			if err := admin.QueryRow(ctx, `SELECT r.status,p.status FROM workshop_registrations r JOIN purchases p
				ON p.tenant_id=r.tenant_id AND p.id=r.purchase_id WHERE r.tenant_id=$1 AND r.id=$2 AND p.id=$3`, tenant, reg, purchase).Scan(&rs, &ps); err != nil {
				t.Fatal(err)
			}
			if rs != regStatus || ps != purchaseStatus {
				t.Errorf("registration=%s purchase=%s; want %s/%s", rs, ps, regStatus, purchaseStatus)
			}
		}
		t.Run("capacity race and confirmed workshop restrictions", func(t *testing.T) {
			ws := seed(t, 2, 0, "published")
			want(t, register(ws, "09120001070"), http.StatusCreated, "")
			start := make(chan struct{})
			edit, hold := make(chan response, 1), make(chan response, 1)
			go func() { <-start; edit <- request(address, http.MethodPut, path(ws), token, `{"capacity":1}`) }()
			go func() { <-start; hold <- register(ws, "09120001071") }()
			close(start)
			edited, held := <-edit, <-hold
			if edited.status == http.StatusOK {
				want(t, held, http.StatusConflict, "CAPACITY_FULL")
				view(t, ws, "published", 1, 1)
				if _, err := service.UpdateWorkshopCapacity(scope, tenant, ws, 2); err != nil {
					t.Error(err)
				}
				want(t, register(ws, "09120001071"), http.StatusCreated, "")
			} else {
				want(t, edited, http.StatusBadRequest, "CAPACITY_BELOW_ACTIVE")
				want(t, held, http.StatusCreated, "")
			}
			if _, err := service.UpdateWorkshopCapacity(scope, tenant, ws, 1); !errors.Is(err, workshops.ErrCannotReduceCapacityBelowActive) {
				t.Errorf("capacity below active: %v", err)
			}
			want(t, request(second, http.MethodPut, path(ws), token, `{"location":"new location","price_rials":1000}`), http.StatusConflict, "CANNOT_MODIFY_ACTIVE")
			_, err := service.UpdateWorkshopCapacity(tenantctx.With(ctx, otherTenant), otherTenant, ws, 5)
			if !errors.Is(err, workshops.ErrWorkshopNotFound) {
				t.Errorf("foreign capacity change: %v", err)
			}
			view(t, ws, "published", 2, 2)
		})
		t.Run("whole workshop cancellation and outbox rollback", func(t *testing.T) {
			ws := seed(t, 3, 10000, "published")
			confirmed, completed := seedPaid(t, ws, "09120001072", "confirmed", "completed")
			held, pending := seedPaid(t, ws, "09120001073", "pending_payment", "pending")
			want(t, request(address, http.MethodPost, path(ws)+"/cancel", receptionToken, ""), http.StatusForbidden, "")
			if _, err := admin.Exec(ctx, `CREATE FUNCTION fixture_workshop_cancel_outbox() RETURNS trigger LANGUAGE plpgsql AS $$
				BEGIN
					IF NEW.event_type='education.updated' THEN RAISE check_violation USING MESSAGE='fixture cancellation outbox failure'; END IF;
					RETURN NEW;
				END $$;
				CREATE TRIGGER fixture_workshop_cancel_outbox BEFORE INSERT ON outbox_events
				FOR EACH ROW EXECUTE FUNCTION fixture_workshop_cancel_outbox();`); err != nil {
				t.Fatal(err)
			}
			clear := func() {
				if _, err := admin.Exec(ctx, `DROP TRIGGER IF EXISTS fixture_workshop_cancel_outbox ON outbox_events;
					DROP FUNCTION IF EXISTS fixture_workshop_cancel_outbox();`); err != nil {
					t.Error(err)
				}
			}
			t.Cleanup(clear)
			want(t, request(address, http.MethodPost, path(ws)+"/cancel", token, ""), http.StatusInternalServerError, "INTERNAL_ERROR")
			view(t, ws, "published", 3, 2)
			viewPaid(t, confirmed, completed, "confirmed", "completed")
			viewPaid(t, held, pending, "pending_payment", "pending")
			clear()
			start := make(chan struct{})
			cancel, booking := make(chan response, 1), make(chan response, 1)
			go func() { <-start; cancel <- request(address, http.MethodPost, path(ws)+"/cancel", token, "") }()
			go func() { <-start; booking <- register(ws, "09120001074") }()
			close(start)
			want(t, <-cancel, http.StatusOK, "")
			if booked := <-booking; booked.status != http.StatusCreated {
				want(t, booked, http.StatusNotFound, "WORKSHOP_NOT_FOUND")
			}
			view(t, ws, "cancelled", 3, 0)
			viewPaid(t, confirmed, completed, "cancelled", "refund_required")
			viewPaid(t, held, pending, "cancelled", "pending")
			want(t, request(second, http.MethodPost, path(ws)+"/cancel", token, ""), http.StatusOK, "")
			want(t, request(second, http.MethodPost, path(ws)+"/publish", token, ""), http.StatusConflict, "WORKSHOP_CANCELLED")
			want(t, register(ws, "09120001074"), http.StatusNotFound, "WORKSHOP_NOT_FOUND")
		})
		t.Run("attendee cancellation preserves paid and closed workshop rules", func(t *testing.T) {
			ws := seed(t, 2, 10000, "published")
			other := seed(t, 2, 10000, "draft")
			confirmed, completed := seedPaid(t, ws, "09120001075", "confirmed", "completed")
			held, pending := seedPaid(t, ws, "09120001076", "pending_payment", "pending")
			attendee := func(id uuid.UUID) string { return "/registrations/" + id.String() + "/cancel" }
			want(t, request(address, http.MethodPost, path(other)+"/publish", token, ""), http.StatusOK, "")
			want(t, request(address, http.MethodPost, path(other)+attendee(confirmed), receptionToken, ""), http.StatusNotFound, "NOT_FOUND")
			viewPaid(t, confirmed, completed, "confirmed", "completed")
			want(t, request(address, http.MethodPost, path(ws)+"/close", token, ""), http.StatusOK, "")
			viewPaid(t, held, pending, "pending_payment", "pending")
			want(t, register(ws, "09120001077"), http.StatusNotFound, "WORKSHOP_NOT_FOUND")
			want(t, request(second, http.MethodPost, path(ws)+attendee(confirmed), receptionToken, ""), http.StatusOK, "")
			viewPaid(t, confirmed, completed, "cancelled", "refund_required")
			want(t, request(second, http.MethodPost, path(ws)+attendee(confirmed), receptionToken, ""), http.StatusOK, "")
			want(t, request(second, http.MethodPut, path(ws), token, `{"location":"new location"}`), http.StatusConflict, "CANNOT_MODIFY_ACTIVE")
			view(t, ws, "closed", 2, 1)
		})
		t.Run("repeated cancellation queues an older paid cancellation", func(t *testing.T) {
			ws := seed(t, 1, 10000, "published")
			reg, purchase := seedPaid(t, ws, "09120001078", "cancelled", "completed")
			cancel := path(ws) + "/registrations/" + reg.String() + "/cancel"
			want(t, request(second, http.MethodPost, cancel, receptionToken, ""), http.StatusOK, "")
			viewPaid(t, reg, purchase, "cancelled", "refund_required")
			want(t, request(address, http.MethodPut, path(ws), token, `{"price_rials":15000}`), http.StatusConflict, "CANNOT_MODIFY_ACTIVE")
		})
	})
}
