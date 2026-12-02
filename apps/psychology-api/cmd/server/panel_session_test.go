package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func checkPanelSessionLifecycle(t *testing.T, serve func(http.ResponseWriter, *http.Request), email, password string) {
	t.Helper()
	t.Run("panel cookie issuance and revocation on the running API", func(t *testing.T) {
		body, err := json.Marshal(map[string]string{"email": email, "password": password})
		if err != nil {
			t.Fatal(err)
		}
		login := httptest.NewRequest(http.MethodPost, "/v1/admin/auth/login", bytes.NewReader(body))
		login.Header.Set("Content-Type", "application/json")
		response := httptest.NewRecorder()
		serve(response, login)
		cookies := response.Result().Cookies()
		if response.Code != http.StatusOK || len(cookies) != 1 || cookies[0].Name != "session_token" ||
			cookies[0].Domain != "" || cookies[0].Path != "/" || !cookies[0].HttpOnly ||
			response.Header().Get("Cache-Control") != "private, no-store" {
			t.Fatalf("session issuance returned %d or incorrect headers", response.Code)
		}
		var payload map[string]json.RawMessage
		if err := json.Unmarshal(response.Body.Bytes(), &payload); err != nil {
			t.Fatal(err)
		}
		if _, present := payload["token"]; present || bytes.Contains(response.Body.Bytes(), []byte(cookies[0].Value)) {
			t.Fatal("login body exposed the session token")
		}
		for _, tc := range []struct {
			method, path string
			code         int
		}{
			{http.MethodGet, "/v1/admin/auth/me", http.StatusOK},
			{http.MethodPost, "/v1/admin/auth/logout", http.StatusOK},
			{http.MethodGet, "/v1/admin/auth/me", http.StatusUnauthorized},
		} {
			req := httptest.NewRequest(tc.method, tc.path, nil)
			req.Header.Set("Content-Type", "application/json")
			req.AddCookie(cookies[0])
			rec := httptest.NewRecorder()
			serve(rec, req)
			if rec.Code != tc.code || rec.Header().Get("Cache-Control") != "private, no-store" {
				t.Errorf("%s: got %d, want %d plus no-store", tc.path, rec.Code, tc.code)
			}
		}
	})
}
