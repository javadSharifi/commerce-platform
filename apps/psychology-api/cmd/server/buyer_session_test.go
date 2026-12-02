package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"psychology/api/internal/courses"
	"psychology/api/internal/platform/db"
	"psychology/api/internal/platform/tenantctx"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type buyerLoginFixture struct{ phone, code string }

func seedBuyerLogin(t *testing.T, store *db.Store, tenant uuid.UUID, fixture buyerLoginFixture) {
	t.Helper()
	ctx := tenantctx.With(context.Background(), tenant)
	if err := store.WithTenantTx(ctx, func(tx pgx.Tx, id uuid.UUID) error {
		_, err := tx.Exec(ctx, `INSERT INTO buyer_otp_codes (tenant_id,phone,code_hash,expires_at)
			VALUES ($1,$2,$3,now()+interval '10 minutes')`, id, fixture.phone, courses.HashToken(fixture.code))
		return err
	}); err != nil {
		t.Fatal(err)
	}
}

func checkBuyerSessionLifecycle(t *testing.T, store *db.Store, serve func(http.ResponseWriter, *http.Request),
	tenant uuid.UUID, hostA, hostB, panelToken string) {
	t.Helper()
	t.Run("buyer cookie issuance, host scope and revocation on the running API", func(t *testing.T) {
		fixture := buyerLoginFixture{phone: "09120001092", code: "794371"}
		seedBuyerLogin(t, store, tenant, fixture)
		payload, err := json.Marshal(map[string]string{"phone": fixture.phone, "code": fixture.code})
		if err != nil {
			t.Fatal(err)
		}
		call := func(method, host, path string, body []byte, cookies ...*http.Cookie) *httptest.ResponseRecorder {
			req := httptest.NewRequest(method, path, bytes.NewReader(body))
			req.Host = host
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("X-Tenant-ID", tenant.String())
			for _, cookie := range cookies {
				req.AddCookie(cookie)
			}
			rec := httptest.NewRecorder()
			serve(rec, req)
			if !strings.Contains(rec.Header().Get("Cache-Control"), "no-store") {
				t.Errorf("%s missing no-store", path)
			}
			return rec
		}
		const verify = "/v1/account/auth/otp/verify"
		const me = "/v1/account/auth/me"
		const panelMe = "/v1/admin/auth/me"
		if foreign := call(http.MethodPost, hostB, verify, payload); foreign.Code != http.StatusBadRequest {
			t.Errorf("foreign OTP verification returned %d", foreign.Code)
		}
		login := call(http.MethodPost, hostA, verify, payload)
		cookies := login.Result().Cookies()
		if login.Code != http.StatusOK || len(cookies) != 1 || cookies[0].Name != "buyer_session_token" ||
			cookies[0].Domain != "" || cookies[0].Path != "/" || !cookies[0].HttpOnly || cookies[0].SameSite != http.SameSiteLaxMode {
			t.Fatalf("buyer issuance returned %d or incorrect cookie attributes", login.Code)
		}
		buyer := cookies[0]
		if bytes.Contains(login.Body.Bytes(), []byte(buyer.Value)) || bytes.Contains(login.Body.Bytes(), []byte(`"session_token"`)) {
			t.Fatal("buyer token was returned in JSON")
		}
		panel := &http.Cookie{Name: "session_token", Value: panelToken}
		profile := call(http.MethodGet, hostA, me, nil, buyer)
		var identity map[string]string
		if err := json.Unmarshal(profile.Body.Bytes(), &identity); err != nil || profile.Code != http.StatusOK ||
			!strings.HasPrefix(profile.Header().Get("Content-Type"), "application/json") ||
			len(identity) != 4 || identity["phone"] != fixture.phone || identity["status"] != "active" {
			t.Fatalf("unexpected buyer profile: %d %s (%v)", profile.Code, profile.Body, err)
		}
		if _, err := uuid.Parse(identity["id"]); err != nil {
			t.Errorf("invalid buyer identity ID: %v", err)
		}
		if _, ok := identity["full_name"]; !ok {
			t.Error("buyer profile omitted full_name")
		}
		placeholder := httptest.NewRequest(http.MethodGet, "/v1/account/profile", nil)
		placeholder.Host = hostA
		placeholder.AddCookie(buyer)
		notMounted := httptest.NewRecorder()
		serve(notMounted, placeholder)
		if notMounted.Code != http.StatusNotFound {
			t.Errorf("obsolete buyer profile route returned %d", notMounted.Code)
		}
		for _, tc := range []struct {
			host string
			want int
			code string
		}{
			{hostB, http.StatusUnauthorized, "UNAUTHORIZED"},
			{"unknown-" + uuid.NewString() + ".test", http.StatusNotFound, "TENANT_NOT_FOUND"},
		} {
			rec := call(http.MethodGet, tc.host, me, nil, buyer)
			var failure map[string]string
			if err := json.Unmarshal(rec.Body.Bytes(), &failure); err != nil || rec.Code != tc.want ||
				!strings.HasPrefix(rec.Header().Get("Content-Type"), "application/json") ||
				failure["code"] != tc.code || failure["message"] == "" {
				t.Errorf("buyer profile on %s: %d %s (%v)", tc.host, rec.Code, rec.Body, err)
			}
		}
		for _, tc := range []struct {
			method, host, path string
			cookies            []*http.Cookie
			status             int
		}{
			{http.MethodGet, hostA, me, []*http.Cookie{panel}, 401},
			{http.MethodGet, hostA, panelMe, []*http.Cookie{buyer}, 401},
			{http.MethodGet, hostB, me, []*http.Cookie{buyer}, 401},
			{http.MethodGet, hostA, me, []*http.Cookie{buyer}, 200},
			{http.MethodPost, hostA, "/v1/account/auth/logout", []*http.Cookie{panel, buyer}, 200},
			{http.MethodGet, hostA, me, []*http.Cookie{buyer}, 401},
			{http.MethodGet, hostA, panelMe, []*http.Cookie{panel}, 200},
		} {
			if rec := call(tc.method, tc.host, tc.path, nil, tc.cookies...); rec.Code != tc.status {
				t.Errorf("%s on %s: status %d, want %d", tc.path, tc.host, rec.Code, tc.status)
			}
		}
	})
}
