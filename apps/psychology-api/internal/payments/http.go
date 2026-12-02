package payments

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"psychology/api/internal/auth"
	"psychology/api/internal/domain"
	"psychology/api/internal/platform/tenantctx"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type Handler struct {
	service        *Service
	domainResolver *domain.Resolver
	authService    *auth.Service
}

func NewHandler(s *Service, dr *domain.Resolver, as *auth.Service) *Handler {
	return &Handler{
		service:        s,
		domainResolver: dr,
		authService:    as,
	}
}

func writeJSONError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"code":    code,
		"message": message,
	})
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func (h *Handler) MountRoutes(r chi.Router) {
	// Public payment callback (resolved by Host domain)
	r.Get("/callbacks/payments/zarinpal", h.handleZarinpalCallback)

	// Admin payment routes (strictly owner only)
	if h.authService != nil {
		r.Group(func(admin chi.Router) {
			admin.Use(auth.Authenticate(h.authService))
			admin.Use(auth.RequireTenantMembership(h.authService))
			admin.Use(auth.RequireRole("owner"))

			admin.Get("/admin/payments", h.handleListAdminPayments)

			admin.Group(func(mutating chi.Router) {
				mutating.Use(auth.CSRFProtection())
				mutating.Post("/admin/payments/{purchase_id}/refund", h.handleRecordAdminRefund)
			})
		})
	}
}

func (h *Handler) handleZarinpalCallback(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	if !h.service.HasPaymentSupport() {
		writeJSONError(w, http.StatusServiceUnavailable, "PAYMENT_UNAVAILABLE", "درگاه پرداخت در حال حاضر در دسترس نیست.")
		return
	}
	tenantID, err := h.domainResolver.Resolve(r.Context(), r.Host)
	if err != nil {
		http.Error(w, "Clinic domain not found", http.StatusNotFound)
		return
	}

	authority := r.URL.Query().Get("Authority")
	if authority == "" {
		http.Error(w, "Missing Authority parameter", http.StatusBadRequest)
		return
	}

	status := r.URL.Query().Get("Status")
	ctx := tenantctx.With(r.Context(), tenantID)

	res, err := h.service.HandleCallbackAndVerify(ctx, tenantID, authority, status, time.Now())
	if err != nil {
		if errors.Is(err, ErrMerchantUnavailable) {
			writeJSONError(w, http.StatusServiceUnavailable, "MERCHANT_UNAVAILABLE", "پذیرندهٔ پرداخت برای این مطب پیکربندی نشده است.")
			return
		}
		if errors.Is(err, ErrLegacyMerchantBindingMissing) {
			writeJSONError(w, http.StatusUnprocessableEntity, "LEGACY_PAYMENT_UNBOUND", "تراکنش قدیمی فاقد شناسهٔ اتصال پذیرنده است و به‌صورت خودکار تأیید نمی‌شود.")
			return
		}
		if errors.Is(err, ErrMerchantBindingMismatch) {
			writeJSONError(w, http.StatusConflict, "MERCHANT_BINDING_MISMATCH", "پذیرندهٔ ثبت‌شدهٔ این تراکنش با مطب فعلی هم‌خوانی ندارد.")
			return
		}
		if errors.Is(err, ErrPaymentAttemptNotFound) {
			http.Error(w, "Payment attempt not found", http.StatusNotFound)
			return
		}
		if errors.Is(err, ErrAmountMismatch) {
			http.Error(w, "Payment amount mismatch", http.StatusBadRequest)
			return
		}
		if errors.Is(err, ErrGatewayTimeout) || errors.Is(err, ErrGatewayUnavailable) || errors.Is(err, ErrInitiationUncertain) {
			// Safe resume outcome for transient gateway outages or uncertain initiation.
			// Background jobs.Supervisor authoritatively reconciles the attempt.
			regID, rErr := h.service.ResolveRegistrationIDByAuthority(ctx, tenantID, authority)
			if rErr == nil && regID != uuid.Nil {
				if c, cErr := r.Cookie("workshop_reg_" + regID.String()); cErr == nil && c.Value != "" {
					http.SetCookie(w, &http.Cookie{
						Name:     c.Name,
						Value:    c.Value,
						Path:     "/",
						SameSite: http.SameSiteLaxMode,
						HttpOnly: true,
						Secure:   r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https",
						MaxAge:   86400 * 30,
					})
				}
				http.Redirect(w, r, "/workshops/registrations/"+regID.String(), http.StatusFound)
				return
			}
		}
		http.Error(w, "Internal payment processing error", http.StatusInternalServerError)
		return
	}

	if res.RegistrationID != uuid.Nil {
		if c, cErr := r.Cookie("workshop_reg_" + res.RegistrationID.String()); cErr == nil && c.Value != "" {
			http.SetCookie(w, &http.Cookie{
				Name:     c.Name,
				Value:    c.Value,
				Path:     "/",
				SameSite: http.SameSiteLaxMode,
				HttpOnly: true,
				Secure:   r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https",
				MaxAge:   86400 * 30,
			})
		}
	}

	redirectURL := "/workshops/registrations/" + res.RegistrationID.String() + "?payment_status=" + res.Status
	if res.CourseID != uuid.Nil {
		redirectURL = "/account/courses?payment_status=" + res.Status + "&purchase_id=" + res.PurchaseID.String()
	}
	if res.RefID != "" {
		redirectURL += "&ref_id=" + res.RefID
	}

	http.Redirect(w, r, redirectURL, http.StatusFound)
}

func (h *Handler) handleListAdminPayments(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	tenantID, ok := tenantctx.ID(r.Context())
	if !ok {
		writeJSONError(w, http.StatusBadRequest, "NO_TENANT", "شناسه کلینیک یافت نشد.")
		return
	}

	var statusPtr *string
	if statusQ := r.URL.Query().Get("status"); statusQ != "" {
		statusPtr = &statusQ
	}

	items, err := h.service.ListAdminPurchases(r.Context(), tenantID, statusPtr)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "خطا در دریافت لیست پرداخت‌ها.")
		return
	}

	writeJSON(w, http.StatusOK, items)
}

type recordRefundReq struct {
	ReferenceNumber string `json:"reference_number"`
	Reason          string `json:"reason"`
	AmountRials     int64  `json:"amount_rials"`
}

func (h *Handler) handleRecordAdminRefund(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	tenantID, ok := tenantctx.ID(r.Context())
	if !ok {
		writeJSONError(w, http.StatusBadRequest, "NO_TENANT", "شناسه کلینیک یافت نشد.")
		return
	}

	user, ok := auth.UserFromContext(r.Context())
	if !ok || user == nil {
		writeJSONError(w, http.StatusUnauthorized, "UNAUTHORIZED", "کاربر احراز هویت نشده است.")
		return
	}

	purchaseIDStr := chi.URLParam(r, "purchase_id")
	purchaseID, err := uuid.Parse(purchaseIDStr)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "INVALID_ID", "شناسه خرید نامعتبر است.")
		return
	}

	var req recordRefundReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "INVALID_JSON", "فرمت داده‌های ارسالی نامعتبر است.")
		return
	}

	if len(strings.TrimSpace(req.ReferenceNumber)) < 3 {
		writeJSONError(w, http.StatusBadRequest, "VALIDATION_ERROR", "شماره مرجع بازپرداخت باید حداقل ۳ کاراکتر باشد.")
		return
	}
	if strings.TrimSpace(req.Reason) == "" {
		writeJSONError(w, http.StatusBadRequest, "VALIDATION_ERROR", "دلیل ثبت بازپرداخت الزامی است.")
		return
	}
	if req.AmountRials <= 0 {
		writeJSONError(w, http.StatusBadRequest, "VALIDATION_ERROR", "مبلغ بازپرداخت باید بزرگتر از صفر باشد.")
		return
	}

	resp, err := h.service.RecordRefund(r.Context(), RecordRefundParams{
		TenantID:        tenantID,
		PurchaseID:      purchaseID,
		ReferenceNumber: req.ReferenceNumber,
		Reason:          req.Reason,
		AmountRials:     req.AmountRials,
		RegisteredBy:    user.ID,
		Now:             time.Now(),
	})
	if err != nil {
		if errors.Is(err, ErrPurchaseNotFound) {
			writeJSONError(w, http.StatusNotFound, "NOT_FOUND", "خرید مورد نظر یافت نشد.")
			return
		}
		if errors.Is(err, ErrPurchaseAlreadyRefunded) {
			writeJSONError(w, http.StatusConflict, "ALREADY_REFUNDED", "این خرید قبلاً با شماره مرجع دیگری بازپرداخت شده است.")
			return
		}
		if errors.Is(err, ErrInvalidPurchaseStatusForRefund) {
			writeJSONError(w, http.StatusBadRequest, "INVALID_STATUS", "این خرید در وضعیت مجاز برای ثبت بازپرداخت نیست.")
			return
		}
		if errors.Is(err, ErrAmountMismatch) || errors.Is(err, ErrInvalidAmount) {
			writeJSONError(w, http.StatusBadRequest, "AMOUNT_MISMATCH", "مبلغ بازپرداخت با مبلغ خرید همخوانی ندارد.")
			return
		}
		if errors.Is(err, ErrDuplicateRefundReference) {
			writeJSONError(w, http.StatusConflict, "DUPLICATE_REFERENCE", "این شماره مرجع بازپرداخت قبلاً برای پرداخت دیگری ثبت شده است.")
			return
		}
		writeJSONError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "خطا در ثبت بازپرداخت.")
		return
	}

	writeJSON(w, http.StatusOK, resp)
}
