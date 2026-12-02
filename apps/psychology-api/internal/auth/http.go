package auth

import (
	"encoding/json"
	"net/http"
	"os"
	"strings"

	"github.com/go-chi/chi/v5"
)

type Handler struct {
	service      *Service
	cookieSecure bool
}

// SessionCookieSecure applies the panel and buyer cookie policy.
func SessionCookieSecure() bool {
	switch strings.ToLower(os.Getenv("ENV")) {
	case "development", "dev", "test":
		return os.Getenv("COOKIE_SECURE") == "true" || os.Getenv("COOKIE_SECURE") == "1"
	default:
		return true
	}
}

func NewHandler(s *Service) *Handler {
	return &Handler{
		service:      s,
		cookieSecure: SessionCookieSecure(),
	}
}

func (h *Handler) SetCookieSecure(secure bool) {
	h.cookieSecure = secure
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginResponse struct {
	User PanelUser `json:"user"`
}

type meResponse struct {
	User        PanelUser    `json:"user"`
	Memberships []Membership `json:"memberships"`
}

func privatePanelAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "private, no-store")
		next.ServeHTTP(w, r)
	})
}

func protectCookieLogout(next http.Handler) http.Handler {
	protected := CSRFProtection()(next)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		credential, _ := r.Context().Value(credentialContextKey{}).(panelCredential)
		if credential.cookie {
			protected.ServeHTTP(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (h *Handler) MountRoutes(r chi.Router) {
	r.With(privatePanelAuth, CSRFProtection()).Post("/admin/auth/login", h.handleLogin)
	r.With(privatePanelAuth, Authenticate(h.service), protectCookieLogout).Post("/admin/auth/logout", h.handleLogout)
	r.With(privatePanelAuth, Authenticate(h.service)).Get("/admin/auth/me", h.handleMe)
}

func (h *Handler) handleLogin(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "INVALID_REQUEST", "فرمت درخواست نامعتبر است.")
		return
	}

	if req.Email == "" || req.Password == "" {
		writeJSONError(w, http.StatusBadRequest, "MISSING_FIELDS", "ایمیل و رمز عبور الزامی است.")
		return
	}

	sess, err := h.service.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		if err == ErrInvalidCredentials {
			writeJSONError(w, http.StatusUnauthorized, "INVALID_CREDENTIALS", "ایمیل یا رمز عبور اشتباه است.")
			return
		}
		if err == ErrUserInactive {
			writeJSONError(w, http.StatusForbidden, "ACCOUNT_INACTIVE", "حساب کاربری غیرفعال است.")
			return
		}
		writeJSONError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "خطای داخلی سرور رخ داد.")
		return
	}

	// Set session cookie
	http.SetCookie(w, &http.Cookie{
		Name:     "session_token",
		Value:    sess.Token,
		Path:     "/",
		Expires:  sess.ExpiresAt,
		HttpOnly: true,
		Secure:   h.cookieSecure,
		SameSite: http.SameSiteLaxMode,
	})

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(loginResponse{
		User: sess.User,
	})
}

func (h *Handler) handleLogout(w http.ResponseWriter, r *http.Request) {
	credential, ok := r.Context().Value(credentialContextKey{}).(panelCredential)
	if !ok {
		writeJSONError(w, http.StatusUnauthorized, "UNAUTHORIZED", "نشست احراز هویت الزامی است.")
		return
	}
	if err := h.service.Logout(r.Context(), credential.token); err != nil {
		writeJSONError(w, http.StatusInternalServerError, "LOGOUT_FAILED", "خروج انجام نشد. دوباره تلاش کنید.")
		return
	}

	if credential.cookie {
		http.SetCookie(w, &http.Cookie{
			Name: "session_token", Path: "/", MaxAge: -1, HttpOnly: true,
			Secure: h.cookieSecure, SameSite: http.SameSiteLaxMode,
		})
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]string{
		"message": "خروج با موفقیت انجام شد.",
	})
}

func (h *Handler) handleMe(w http.ResponseWriter, r *http.Request) {
	user, ok := UserFromContext(r.Context())
	if !ok {
		writeJSONError(w, http.StatusUnauthorized, "UNAUTHORIZED", "کاربر احراز هویت نشده است.")
		return
	}

	memberships, err := h.service.ListMemberships(r.Context(), user.ID)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "خطا در دریافت لیست عضویت‌ها.")
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(meResponse{
		User:        *user,
		Memberships: memberships,
	})
}
