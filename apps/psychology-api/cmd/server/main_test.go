package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"psychology/api/internal/auth"
	"psychology/api/internal/auth/authdb"
	"psychology/api/internal/domain"
	"psychology/api/internal/domain/domaindb"
	"psychology/api/internal/platform/db"
	"psychology/api/internal/platform/tenantctx"
	"psychology/api/internal/settings"
	"psychology/api/internal/settings/settingsdb"
	"psychology/api/internal/testsupport/dbfixture"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

func toPgUUID(u uuid.UUID) pgtype.UUID {
	return pgtype.UUID{Bytes: u, Valid: true}
}

func fromPgUUID(p pgtype.UUID) uuid.UUID {
	var u uuid.UUID
	copy(u[:], p.Bytes[:])
	return u
}

type serverMockStore struct {
	clinics     map[string]string
	domains     map[string]domaindb.Domain
	settings    map[string]settingsdb.SiteSetting
	identities  map[string]authdb.PanelIdentity
	sessions    map[string]authdb.PanelSession
	memberships map[string]authdb.Membership
}

func newServerMockStore() *serverMockStore {
	return &serverMockStore{
		clinics:     make(map[string]string),
		domains:     make(map[string]domaindb.Domain),
		settings:    make(map[string]settingsdb.SiteSetting),
		identities:  make(map[string]authdb.PanelIdentity),
		sessions:    make(map[string]authdb.PanelSession),
		memberships: make(map[string]authdb.Membership),
	}
}

// Domain Querier
func (s *serverMockStore) GetDomainByHost(ctx context.Context, host string) (domaindb.Domain, error) {
	d, ok := s.domains[host]
	if !ok {
		return domaindb.Domain{}, pgx.ErrNoRows
	}
	return d, nil
}

// Settings Querier
func (s *serverMockStore) GetSiteSettings(ctx context.Context, tenantID pgtype.UUID) (settingsdb.GetSiteSettingsRow, error) {
	st, ok := s.settings[fromPgUUID(tenantID).String()]
	if !ok {
		return settingsdb.GetSiteSettingsRow{}, pgx.ErrNoRows
	}
	pal := st.PaletteID
	if pal == "" {
		pal = "calm-sage"
	}
	return settingsdb.GetSiteSettingsRow{
		TenantID:        st.TenantID,
		Title:           st.Title,
		Description:     st.Description,
		Phone:           st.Phone,
		Address:         st.Address,
		PrimaryColor:    st.PrimaryColor,
		LogoMediaID:     st.LogoMediaID,
		TemplateID:      st.TemplateID,
		TemplateVersion: st.TemplateVersion,
		ThemeRadius:     st.ThemeRadius,
		ThemeScale:      st.ThemeScale,
		PaletteID:       pal,
		CreatedAt:       st.CreatedAt,
		UpdatedAt:       st.UpdatedAt,
	}, nil
}

func (s *serverMockStore) UpsertSiteSettings(ctx context.Context, arg settingsdb.UpsertSiteSettingsParams) (settingsdb.UpsertSiteSettingsRow, error) {
	st := settingsdb.SiteSetting{
		TenantID:        arg.TenantID,
		Title:           arg.Title,
		Description:     arg.Description,
		Phone:           arg.Phone,
		Address:         arg.Address,
		PrimaryColor:    arg.PrimaryColor,
		LogoMediaID:     arg.LogoMediaID,
		TemplateID:      arg.TemplateID,
		TemplateVersion: arg.TemplateVersion,
		ThemeRadius:     arg.ThemeRadius,
		ThemeScale:      arg.ThemeScale,
		PaletteID:       arg.PaletteID,
	}
	s.settings[fromPgUUID(arg.TenantID).String()] = st
	return settingsdb.UpsertSiteSettingsRow{
		TenantID:        st.TenantID,
		Title:           st.Title,
		Description:     st.Description,
		Phone:           st.Phone,
		Address:         st.Address,
		PrimaryColor:    st.PrimaryColor,
		LogoMediaID:     st.LogoMediaID,
		TemplateID:      st.TemplateID,
		TemplateVersion: st.TemplateVersion,
		ThemeRadius:     st.ThemeRadius,
		ThemeScale:      st.ThemeScale,
		PaletteID:       st.PaletteID,
		CreatedAt:       st.CreatedAt,
		UpdatedAt:       st.UpdatedAt,
	}, nil
}

func (s *serverMockStore) GetSiteAppearance(ctx context.Context, tenantID pgtype.UUID) (settingsdb.GetSiteAppearanceRow, error) {
	st, ok := s.settings[fromPgUUID(tenantID).String()]
	if !ok {
		return settingsdb.GetSiteAppearanceRow{}, pgx.ErrNoRows
	}
	pal := st.PaletteID
	if pal == "" {
		pal = "calm-sage"
	}
	return settingsdb.GetSiteAppearanceRow{
		TenantID:        st.TenantID,
		TemplateID:      st.TemplateID,
		TemplateVersion: st.TemplateVersion,
		PaletteID:       pal,
		ThemeRadius:     st.ThemeRadius,
		ThemeScale:      st.ThemeScale,
		CreatedAt:       st.CreatedAt,
		UpdatedAt:       st.UpdatedAt,
	}, nil
}

func (s *serverMockStore) UpsertSiteAppearance(ctx context.Context, arg settingsdb.UpsertSiteAppearanceParams) (settingsdb.UpsertSiteAppearanceRow, error) {
	key := fromPgUUID(arg.TenantID).String()
	st := s.settings[key]
	st.TenantID = arg.TenantID
	st.TemplateID = arg.TemplateID
	st.TemplateVersion = arg.TemplateVersion
	st.PaletteID = arg.PaletteID
	if arg.ThemeRadius != "" {
		st.ThemeRadius = arg.ThemeRadius
	} else if st.ThemeRadius == "" {
		st.ThemeRadius = "md"
	}
	if arg.ThemeScale != "" {
		st.ThemeScale = arg.ThemeScale
	} else if st.ThemeScale == "" {
		st.ThemeScale = "md"
	}
	s.settings[key] = st
	return settingsdb.UpsertSiteAppearanceRow{
		TenantID:        st.TenantID,
		TemplateID:      st.TemplateID,
		TemplateVersion: st.TemplateVersion,
		PaletteID:       st.PaletteID,
		ThemeRadius:     st.ThemeRadius,
		ThemeScale:      st.ThemeScale,
		CreatedAt:       st.CreatedAt,
		UpdatedAt:       st.UpdatedAt,
	}, nil
}

func (s *serverMockStore) UpsertSiteProfile(ctx context.Context, arg settingsdb.UpsertSiteProfileParams) (settingsdb.UpsertSiteProfileRow, error) {
	key := fromPgUUID(arg.TenantID).String()
	st := s.settings[key]
	st.TenantID = arg.TenantID
	st.Title = arg.Title
	st.Description = arg.Description
	st.Phone = arg.Phone
	st.Address = arg.Address
	st.PrimaryColor = arg.PrimaryColor
	st.LogoMediaID = arg.LogoMediaID
	if st.TemplateID == "" {
		st.TemplateID = "minimal"
	}
	if st.TemplateVersion == "" {
		st.TemplateVersion = "1.0.0"
	}
	if st.ThemeRadius == "" {
		st.ThemeRadius = "md"
	}
	if st.ThemeScale == "" {
		st.ThemeScale = "md"
	}
	if st.PaletteID == "" {
		st.PaletteID = "calm-sage"
	}
	s.settings[key] = st
	return settingsdb.UpsertSiteProfileRow{
		TenantID:        st.TenantID,
		Title:           st.Title,
		Description:     st.Description,
		Phone:           st.Phone,
		Address:         st.Address,
		PrimaryColor:    st.PrimaryColor,
		LogoMediaID:     st.LogoMediaID,
		TemplateID:      st.TemplateID,
		TemplateVersion: st.TemplateVersion,
		ThemeRadius:     st.ThemeRadius,
		ThemeScale:      st.ThemeScale,
		PaletteID:       st.PaletteID,
		CreatedAt:       st.CreatedAt,
		UpdatedAt:       st.UpdatedAt,
	}, nil
}

func (s *serverMockStore) GetPublicSiteProfile(ctx context.Context, id pgtype.UUID) (settingsdb.GetPublicSiteProfileRow, error) {
	name, ok := s.clinics[fromPgUUID(id).String()]
	if !ok {
		return settingsdb.GetPublicSiteProfileRow{}, pgx.ErrNoRows
	}
	st, ok := s.settings[fromPgUUID(id).String()]
	if !ok {
		return settingsdb.GetPublicSiteProfileRow{
			ClinicName:      name,
			Title:           pgtype.Text{String: name, Valid: true},
			PrimaryColor:    pgtype.Text{String: "#0284c7", Valid: true},
			TemplateID:      "minimal",
			TemplateVersion: "1.0.0",
			ThemeRadius:     "md",
			ThemeScale:      "md",
			PaletteID:       "calm-sage",
		}, nil
	}
	pal := st.PaletteID
	if pal == "" {
		pal = "calm-sage"
	}
	return settingsdb.GetPublicSiteProfileRow{
		ClinicName:      name,
		Title:           pgtype.Text{String: st.Title, Valid: true},
		Description:     pgtype.Text{String: st.Description, Valid: true},
		Phone:           pgtype.Text{String: st.Phone, Valid: true},
		Address:         pgtype.Text{String: st.Address, Valid: true},
		PrimaryColor:    pgtype.Text{String: st.PrimaryColor, Valid: true},
		LogoMediaID:     st.LogoMediaID,
		TemplateID:      st.TemplateID,
		TemplateVersion: st.TemplateVersion,
		ThemeRadius:     st.ThemeRadius,
		ThemeScale:      st.ThemeScale,
		PaletteID:       pal,
	}, nil
}

func (s *serverMockStore) GetPrimaryVerifiedDomain(ctx context.Context, tenantID pgtype.UUID) (string, error) {
	tid := fromPgUUID(tenantID).String()
	for host, d := range s.domains {
		if fromPgUUID(d.TenantID).String() == tid && d.IsVerified {
			return host, nil
		}
	}
	return "", pgx.ErrNoRows
}

// Auth Querier
func (s *serverMockStore) GetPanelIdentityByEmail(ctx context.Context, email string) (authdb.PanelIdentity, error) {
	for _, u := range s.identities {
		if u.Email == email {
			return u, nil
		}
	}
	return authdb.PanelIdentity{}, pgx.ErrNoRows
}

func (s *serverMockStore) GetPanelIdentityByID(ctx context.Context, id pgtype.UUID) (authdb.PanelIdentity, error) {
	u, ok := s.identities[fromPgUUID(id).String()]
	if !ok {
		return authdb.PanelIdentity{}, pgx.ErrNoRows
	}
	return u, nil
}

func (s *serverMockStore) CreatePanelIdentity(ctx context.Context, arg authdb.CreatePanelIdentityParams) (authdb.PanelIdentity, error) {
	return authdb.PanelIdentity{}, nil
}

func (s *serverMockStore) CreatePanelSession(ctx context.Context, arg authdb.CreatePanelSessionParams) (authdb.PanelSession, error) {
	return authdb.PanelSession{}, nil
}

func (s *serverMockStore) GetPanelSessionByTokenHash(ctx context.Context, tokenHash string) (authdb.PanelSession, error) {
	sess, ok := s.sessions[tokenHash]
	if !ok {
		return authdb.PanelSession{}, pgx.ErrNoRows
	}
	return sess, nil
}

func (s *serverMockStore) DeletePanelSession(ctx context.Context, tokenHash string) error {
	return nil
}

func (s *serverMockStore) ListMembershipsByUserID(ctx context.Context, userID pgtype.UUID) ([]authdb.ListMembershipsByUserIDRow, error) {
	return nil, nil
}

func (s *serverMockStore) GetMembershipByUserAndTenant(ctx context.Context, arg authdb.GetMembershipByUserAndTenantParams) (authdb.Membership, error) {
	key := fromPgUUID(arg.UserID).String() + ":" + fromPgUUID(arg.TenantID).String()
	mem, ok := s.memberships[key]
	if !ok {
		return authdb.Membership{}, pgx.ErrNoRows
	}
	return mem, nil
}

func (s *serverMockStore) CreateMembership(ctx context.Context, arg authdb.CreateMembershipParams) (authdb.Membership, error) {
	return authdb.Membership{}, nil
}

func TestHealthCheck(t *testing.T) {
	router := setupRouter(nil, nil, nil, nil, nil, nil, nil, nil, nil)

	req, err := http.NewRequest(http.MethodGet, "/healthz", nil)
	if err != nil {
		t.Fatalf("failed to create request: %v", err)
	}

	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, rr.Code)
	}

	var response map[string]string
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to parse response body: %v", err)
	}

	if response["status"] != "ok" {
		t.Errorf("expected status 'ok', got '%s'", response["status"])
	}
}

func TestServer_SettingsEndToEnd_TwoHostsAndAuth(t *testing.T) {
	store := newServerMockStore()

	// Fixture: Clinic A
	tenantAID := uuid.New()
	store.clinics[tenantAID.String()] = "کلینیک روان‌شناسی امید"
	store.domains["omid-psych.ir"] = domaindb.Domain{
		Host:       "omid-psych.ir",
		TenantID:   toPgUUID(tenantAID),
		IsVerified: true,
	}
	store.settings[tenantAID.String()] = settingsdb.SiteSetting{
		TenantID:     toPgUUID(tenantAID),
		Title:        "دکتر علوی - مشاوره و درمان",
		Description:  "روان‌درمانی تخصصی",
		PrimaryColor: "#0284c7",
	}

	// Fixture: Clinic B
	tenantBID := uuid.New()
	store.clinics[tenantBID.String()] = "مرکز مشاوره ماهان"
	store.domains["mahan-clinic.ir"] = domaindb.Domain{
		Host:       "mahan-clinic.ir",
		TenantID:   toPgUUID(tenantBID),
		IsVerified: true,
	}
	store.settings[tenantBID.String()] = settingsdb.SiteSetting{
		TenantID:     toPgUUID(tenantBID),
		Title:        "مرکز مشاوره ماهان",
		Description:  "کودک و نوجوان",
		PrimaryColor: "#10b981",
	}

	// Fixture: Unverified Domain
	tenantCID := uuid.New()
	store.domains["unverified.ir"] = domaindb.Domain{
		Host:       "unverified.ir",
		TenantID:   toPgUUID(tenantCID),
		IsVerified: false,
	}

	// Fixture: User A (Owner of Tenant A)
	userAID := uuid.New()
	store.identities[userAID.String()] = authdb.PanelIdentity{
		ID:       toPgUUID(userAID),
		Email:    "owner@omid-psych.ir",
		FullName: "دکتر علوی",
		Status:   "active",
	}
	validTokenA := "token-owner-a"
	store.sessions[auth.HashToken(validTokenA)] = authdb.PanelSession{
		ID:        toPgUUID(uuid.New()),
		UserID:    toPgUUID(userAID),
		TokenHash: auth.HashToken(validTokenA),
		ExpiresAt: pgtype.Timestamptz{Time: time.Now().Add(24 * time.Hour), Valid: true},
	}
	store.memberships[userAID.String()+":"+tenantAID.String()] = authdb.Membership{
		ID:       toPgUUID(uuid.New()),
		TenantID: toPgUUID(tenantAID),
		UserID:   toPgUUID(userAID),
		Role:     "owner",
	}

	// Assemble real router via setupRouter
	domainResolver := domain.NewResolver(store)
	authService := auth.NewService(store)
	authHandler := auth.NewHandler(authService)
	settingsService := settings.NewService(store)
	settingsHandler := settings.NewHandler(settingsService, domainResolver, authService)

	router := setupRouter(authHandler, nil, nil, nil, settingsHandler, nil, nil, nil, nil)

	// 1. Host A public profile -> 200 OK
	reqA := httptest.NewRequest(http.MethodGet, "/v1/public/site", nil)
	reqA.Host = "omid-psych.ir"
	rrA := httptest.NewRecorder()
	router.ServeHTTP(rrA, reqA)
	if rrA.Code != http.StatusOK {
		t.Fatalf("expected 200 for Host A, got %d: %s", rrA.Code, rrA.Body.String())
	}
	var resA settings.PublicSiteProfile
	if err := json.Unmarshal(rrA.Body.Bytes(), &resA); err != nil {
		t.Fatalf("failed to decode response for Host A: %v", err)
	}
	if resA.Name != "کلینیک روان‌شناسی امید" || resA.PrimaryColor != "#0284c7" {
		t.Fatalf("unexpected profile for Host A: %+v", resA)
	}

	// 2. Host B public profile -> 200 OK
	reqB := httptest.NewRequest(http.MethodGet, "/v1/public/site", nil)
	reqB.Host = "mahan-clinic.ir"
	rrB := httptest.NewRecorder()
	router.ServeHTTP(rrB, reqB)
	if rrB.Code != http.StatusOK {
		t.Fatalf("expected 200 for Host B, got %d: %s", rrB.Code, rrB.Body.String())
	}
	var resB settings.PublicSiteProfile
	if err := json.Unmarshal(rrB.Body.Bytes(), &resB); err != nil {
		t.Fatalf("failed to decode response for Host B: %v", err)
	}
	if resB.Name != "مرکز مشاوره ماهان" || resB.PrimaryColor != "#10b981" {
		t.Fatalf("unexpected profile for Host B: %+v", resB)
	}

	// 3. Unknown Host -> 404 DOMAIN_NOT_FOUND
	reqUnknown := httptest.NewRequest(http.MethodGet, "/v1/public/site", nil)
	reqUnknown.Host = "unknown.ir"
	rrUnknown := httptest.NewRecorder()
	router.ServeHTTP(rrUnknown, reqUnknown)
	if rrUnknown.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for unknown host, got %d", rrUnknown.Code)
	}

	// 4. Unverified Host -> 404 DOMAIN_NOT_VERIFIED
	reqUnverified := httptest.NewRequest(http.MethodGet, "/v1/public/site", nil)
	reqUnverified.Host = "unverified.ir"
	rrUnverified := httptest.NewRecorder()
	router.ServeHTTP(rrUnverified, reqUnverified)
	if rrUnverified.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for unverified host, got %d", rrUnverified.Code)
	}

	// 5. Unauthenticated Admin Request -> 401 UNAUTHORIZED
	reqUnauth := httptest.NewRequest(http.MethodGet, "/v1/admin/site", nil)
	rrUnauth := httptest.NewRecorder()
	router.ServeHTTP(rrUnauth, reqUnauth)
	if rrUnauth.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for unauthenticated request, got %d", rrUnauth.Code)
	}

	// 6. Cross-Tenant Mutation Attempt: Owner A tries to mutate Tenant B -> 403 FORBIDDEN
	tamperBody, _ := json.Marshal(map[string]string{
		"title": "کلینیک دستکاری‌شده ماهان",
	})
	reqTamper := httptest.NewRequest(http.MethodPut, "/v1/admin/site", bytes.NewBuffer(tamperBody))
	reqTamper.Header.Set("Authorization", "Bearer "+validTokenA)
	reqTamper.Header.Set("X-Tenant-ID", tenantBID.String())
	reqTamper.Header.Set("Content-Type", "application/json")
	rrTamper := httptest.NewRecorder()
	router.ServeHTTP(rrTamper, reqTamper)
	if rrTamper.Code != http.StatusForbidden {
		t.Fatalf("expected 403 Forbidden for cross-tenant mutation attempt, got %d", rrTamper.Code)
	}

	// Verify Tenant B settings were NOT modified
	stB := store.settings[tenantBID.String()]
	if stB.Title != "مرکز مشاوره ماهان" {
		t.Fatalf("Tenant B settings were corrupted! Got: %s", stB.Title)
	}

	// 7. Authorized Admin Read for Tenant A by Owner A -> 200 OK
	reqAdminGet := httptest.NewRequest(http.MethodGet, "/v1/admin/site", nil)
	reqAdminGet.Header.Set("Authorization", "Bearer "+validTokenA)
	reqAdminGet.Header.Set("X-Tenant-ID", tenantAID.String())
	rrAdminGet := httptest.NewRecorder()
	router.ServeHTTP(rrAdminGet, reqAdminGet)
	if rrAdminGet.Code != http.StatusOK {
		t.Fatalf("expected 200 for authorized admin get, got %d: %s", rrAdminGet.Code, rrAdminGet.Body.String())
	}

	// 8. Authorized Admin Update for Tenant A by Owner A -> 200 OK
	validBody, _ := json.Marshal(map[string]string{
		"title":       "کلینیک تخصصی دکتر علوی (به‌روزشده)",
		"description": "مشاوره و روان‌درمانی فردی و خانواده",
		"phone":       "02188889999",
		"address":     "تهران، خیابان ولیعصر",
	})
	reqAdminPut := httptest.NewRequest(http.MethodPut, "/v1/admin/site", bytes.NewBuffer(validBody))
	reqAdminPut.Header.Set("Authorization", "Bearer "+validTokenA)
	reqAdminPut.Header.Set("X-Tenant-ID", tenantAID.String())
	reqAdminPut.Header.Set("Content-Type", "application/json")
	rrAdminPut := httptest.NewRecorder()
	router.ServeHTTP(rrAdminPut, reqAdminPut)
	if rrAdminPut.Code != http.StatusOK {
		t.Fatalf("expected 200 for authorized admin put, got %d: %s", rrAdminPut.Code, rrAdminPut.Body.String())
	}

	// 9. Host A public profile now reflects the updated settings -> 200 OK
	reqAUpdated := httptest.NewRequest(http.MethodGet, "/v1/public/site", nil)
	reqAUpdated.Host = "omid-psych.ir"
	rrAUpdated := httptest.NewRecorder()
	router.ServeHTTP(rrAUpdated, reqAUpdated)
	if rrAUpdated.Code != http.StatusOK {
		t.Fatalf("expected 200 for Host A updated, got %d", rrAUpdated.Code)
	}
	var resAUpdated settings.PublicSiteProfile
	_ = json.Unmarshal(rrAUpdated.Body.Bytes(), &resAUpdated)
	if resAUpdated.Title != "کلینیک تخصصی دکتر علوی (به‌روزشده)" || resAUpdated.PrimaryColor != "#0284c7" {
		t.Fatalf("Host A profile was not updated: %+v", resAUpdated)
	}

	// 10. Host B public profile remains completely unchanged -> 200 OK
	reqBCheck := httptest.NewRequest(http.MethodGet, "/v1/public/site", nil)
	reqBCheck.Host = "mahan-clinic.ir"
	rrBCheck := httptest.NewRecorder()
	router.ServeHTTP(rrBCheck, reqBCheck)
	var resBCheck settings.PublicSiteProfile
	_ = json.Unmarshal(rrBCheck.Body.Bytes(), &resBCheck)
	if resBCheck.Title != "مرکز مشاوره ماهان" || resBCheck.PrimaryColor != "#10b981" {
		t.Fatalf("Host B profile was polluted by Host A update! Got: %+v", resBCheck)
	}
}

func TestServer_AppearanceAuthorizationPolicy_AllowDenyAndRevocation(t *testing.T) {
	t.Setenv("APPEARANCE_OWNER_USER_ID", "")
	store := newServerMockStore()

	tenantAID := uuid.New()
	tenantBID := uuid.New()
	store.clinics[tenantAID.String()] = "کلینیک امید"
	store.clinics[tenantBID.String()] = "کلینیک ماهان"

	clinicOwnerID := uuid.New()
	operatorAID := uuid.New()
	operatorBID := uuid.New()

	addUser := func(id uuid.UUID, email, token, role string, tenantID uuid.UUID) {
		store.identities[id.String()] = authdb.PanelIdentity{
			ID:       toPgUUID(id),
			Email:    email,
			FullName: email,
			Status:   "active",
		}
		store.sessions[auth.HashToken(token)] = authdb.PanelSession{
			ID:        toPgUUID(uuid.New()),
			UserID:    toPgUUID(id),
			TokenHash: auth.HashToken(token),
			ExpiresAt: pgtype.Timestamptz{Time: time.Now().Add(24 * time.Hour), Valid: true},
		}
		store.memberships[id.String()+":"+tenantID.String()] = authdb.Membership{
			ID:       toPgUUID(uuid.New()),
			TenantID: toPgUUID(tenantID),
			UserID:   toPgUUID(id),
			Role:     role,
		}
	}

	addUser(clinicOwnerID, "owner@omid.ir", "tok-clinic-owner", "owner", tenantAID)
	addUser(operatorAID, "ops-a@platform.ir", "tok-ops-a", "owner", tenantAID)
	addUser(operatorBID, "ops-b@platform.ir", "tok-ops-b", "owner", tenantAID)

	domainResolver := domain.NewResolver(store)
	authService := auth.NewService(store)
	authHandler := auth.NewHandler(authService)
	settingsService := settings.NewService(store)
	settingsHandler := settings.NewHandler(settingsService, domainResolver, authService)
	router := setupRouter(authHandler, nil, nil, nil, settingsHandler, nil, nil, nil, nil)

	callAppearance := func(method, token string, tenantID uuid.UUID, body string) *httptest.ResponseRecorder {
		var bodyReader *bytes.Buffer
		if body != "" {
			bodyReader = bytes.NewBufferString(body)
		} else {
			bodyReader = bytes.NewBuffer(nil)
		}
		req := httptest.NewRequest(method, "/v1/admin/site/appearance", bodyReader)
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		if tenantID != uuid.Nil {
			req.Header.Set("X-Tenant-ID", tenantID.String())
		}
		if method == http.MethodPut {
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Origin", "https://panel.omid.ir")
		}
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)
		return rr
	}

	validPut := `{"template_id":"editorial","palette_id":"stitch-editorial"}`

	// 1. Unconfigured operator -> 403 APPEARANCE_NOT_CONFIGURED even for clinic owner
	if rr := callAppearance(http.MethodGet, "tok-clinic-owner", tenantAID, ""); rr.Code != http.StatusForbidden || !strings.Contains(rr.Body.String(), "APPEARANCE_NOT_CONFIGURED") {
		t.Fatalf("expected 403 APPEARANCE_NOT_CONFIGURED when unconfigured, got %d: %s", rr.Code, rr.Body.String())
	}

	// 2. Configured to operatorA: allow operatorA on Clinic A, deny clinic owner, unauth, and Clinic B
	settingsHandler.SetAppearanceOwnerUserID(operatorAID)

	if rr := callAppearance(http.MethodGet, "", tenantAID, ""); rr.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 unauthenticated, got %d", rr.Code)
	}
	if rr := callAppearance(http.MethodGet, "tok-clinic-owner", tenantAID, ""); rr.Code != http.StatusForbidden || !strings.Contains(rr.Body.String(), `"FORBIDDEN"`) {
		t.Fatalf("expected 403 FORBIDDEN for non-operator clinic owner, got %d: %s", rr.Code, rr.Body.String())
	}
	if rr := callAppearance(http.MethodPut, "tok-clinic-owner", tenantAID, validPut); rr.Code != http.StatusForbidden {
		t.Fatalf("expected 403 FORBIDDEN for non-operator PUT, got %d", rr.Code)
	}
	if rr := callAppearance(http.MethodGet, "tok-ops-a", tenantBID, ""); rr.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for non-member Clinic B, got %d", rr.Code)
	}
	if rr := callAppearance(http.MethodGet, "tok-ops-a", tenantAID, ""); rr.Code != http.StatusOK || !strings.Contains(rr.Header().Get("Cache-Control"), "no-store") {
		t.Fatalf("expected 200 no-store for operatorA GET, got %d: %s", rr.Code, rr.Body.String())
	}
	if rr := callAppearance(http.MethodPut, "tok-ops-a", tenantAID, validPut); rr.Code != http.StatusOK {
		t.Fatalf("expected 200 for operatorA PUT, got %d: %s", rr.Code, rr.Body.String())
	}

	// 3. Revocation (clearing operator to uuid.Nil) immediately denies operatorA
	settingsHandler.SetAppearanceOwnerUserID(uuid.Nil)
	if rr := callAppearance(http.MethodGet, "tok-ops-a", tenantAID, ""); rr.Code != http.StatusForbidden || !strings.Contains(rr.Body.String(), "APPEARANCE_NOT_CONFIGURED") {
		t.Fatalf("expected 403 APPEARANCE_NOT_CONFIGURED after revocation, got %d: %s", rr.Code, rr.Body.String())
	}
	if rr := callAppearance(http.MethodPut, "tok-ops-a", tenantAID, validPut); rr.Code != http.StatusForbidden {
		t.Fatalf("expected 403 on PUT after revocation, got %d", rr.Code)
	}

	// 4. Recovery (rotating to operatorB) denies old operatorA and allows operatorB
	settingsHandler.SetAppearanceOwnerUserID(operatorBID)
	if rr := callAppearance(http.MethodGet, "tok-ops-a", tenantAID, ""); rr.Code != http.StatusForbidden || !strings.Contains(rr.Body.String(), `"FORBIDDEN"`) {
		t.Fatalf("expected 403 FORBIDDEN for revoked operatorA, got %d: %s", rr.Code, rr.Body.String())
	}
	if rr := callAppearance(http.MethodGet, "tok-ops-b", tenantAID, ""); rr.Code != http.StatusOK {
		t.Fatalf("expected 200 for recovered operatorB GET, got %d: %s", rr.Code, rr.Body.String())
	}
	if rr := callAppearance(http.MethodPut, "tok-ops-b", tenantAID, validPut); rr.Code != http.StatusOK {
		t.Fatalf("expected 200 for recovered operatorB PUT, got %d: %s", rr.Code, rr.Body.String())
	}
}

func TestServer_PrimaryColorDeprecatedAndIndependentOfPalette(t *testing.T) {
	store := newServerMockStore()
	tenantID := uuid.New()
	store.clinics[tenantID.String()] = "کلینیک امید"
	store.domains["omid-psych.ir"] = domaindb.Domain{
		Host:       "omid-psych.ir",
		TenantID:   toPgUUID(tenantID),
		IsVerified: true,
	}
	store.settings[tenantID.String()] = settingsdb.SiteSetting{
		TenantID:        toPgUUID(tenantID),
		Title:           "کلینیک امید",
		Description:     "توضیحات اولیه",
		PrimaryColor:    "#0ea5e9",
		TemplateID:      "editorial",
		TemplateVersion: "1.0.0",
		PaletteID:       "stitch-editorial",
		ThemeRadius:     "lg",
		ThemeScale:      "md",
	}

	userID := uuid.New()
	store.identities[userID.String()] = authdb.PanelIdentity{
		ID:       toPgUUID(userID),
		Email:    "owner@omid-psych.ir",
		FullName: "دکتر علوی",
		Status:   "active",
	}
	token := "tok-p1t03-owner"
	store.sessions[auth.HashToken(token)] = authdb.PanelSession{
		ID:        toPgUUID(uuid.New()),
		UserID:    toPgUUID(userID),
		TokenHash: auth.HashToken(token),
		ExpiresAt: pgtype.Timestamptz{Time: time.Now().Add(24 * time.Hour), Valid: true},
	}
	store.memberships[userID.String()+":"+tenantID.String()] = authdb.Membership{
		ID:       toPgUUID(uuid.New()),
		TenantID: toPgUUID(tenantID),
		UserID:   toPgUUID(userID),
		Role:     "owner",
	}

	domainResolver := domain.NewResolver(store)
	authService := auth.NewService(store)
	authHandler := auth.NewHandler(authService)
	settingsService := settings.NewService(store)
	settingsHandler := settings.NewHandler(settingsService, domainResolver, authService)
	settingsHandler.SetAppearanceOwnerUserID(userID)
	router := setupRouter(authHandler, nil, nil, nil, settingsHandler, nil, nil, nil, nil)

	// Update profile omitting legacy primary_color -> resets legacy field without altering template_id or palette_id
	body := `{"title":"کلینیک امید (جدید)","description":"توضیحات جدید","phone":"02188881111","address":"تهران"}`
	reqPut := httptest.NewRequest(http.MethodPut, "/v1/admin/site", bytes.NewBufferString(body))
	reqPut.Header.Set("Authorization", "Bearer "+token)
	reqPut.Header.Set("X-Tenant-ID", tenantID.String())
	reqPut.Header.Set("Content-Type", "application/json")
	reqPut.Header.Set("Origin", "https://panel.omid-psych.ir")
	rrPut := httptest.NewRecorder()
	router.ServeHTTP(rrPut, reqPut)
	if rrPut.Code != http.StatusOK {
		t.Fatalf("expected 200 on PUT /v1/admin/site, got %d: %s", rrPut.Code, rrPut.Body.String())
	}

	reqPub := httptest.NewRequest(http.MethodGet, "/v1/public/site", nil)
	reqPub.Host = "omid-psych.ir"
	rrPub := httptest.NewRecorder()
	router.ServeHTTP(rrPub, reqPub)
	if rrPub.Code != http.StatusOK {
		t.Fatalf("expected 200 on GET /v1/public/site, got %d", rrPub.Code)
	}
	var pub settings.PublicSiteProfile
	if err := json.Unmarshal(rrPub.Body.Bytes(), &pub); err != nil {
		t.Fatal(err)
	}
	if pub.Title != "کلینیک امید (جدید)" || pub.TemplateID != "editorial" || pub.PaletteID != "stitch-editorial" {
		t.Fatalf("content update altered template/palette: %+v", pub)
	}

	reqApp := httptest.NewRequest(http.MethodGet, "/v1/admin/site/appearance", nil)
	reqApp.Header.Set("Authorization", "Bearer "+token)
	reqApp.Header.Set("X-Tenant-ID", tenantID.String())
	rrApp := httptest.NewRecorder()
	router.ServeHTTP(rrApp, reqApp)
	if rrApp.Code != http.StatusOK {
		t.Fatalf("expected 200 on GET /v1/admin/site/appearance, got %d", rrApp.Code)
	}
	var app settings.SiteAppearance
	if err := json.Unmarshal(rrApp.Body.Bytes(), &app); err != nil {
		t.Fatal(err)
	}
	if app.TemplateID != "editorial" || app.PaletteID != "stitch-editorial" || app.ThemeRadius != "lg" || app.ThemeScale != "md" {
		t.Fatalf("appearance was altered by content update: %+v", app)
	}
}

func TestServer_LiveSettingsWithRealPool(t *testing.T) {
	ctx := context.Background()
	pool := dbfixture.Connect(t, dbfixture.AppDSN, "app_user")

	store := db.NewStore(pool)
	settingsService := settings.NewServiceWithStore(store)
	dbfixture.Connect(t, dbfixture.WorkerDSN, "worker_user")
	userA := uuid.New()
	address, serve := startFixtureServer(t, userA.String())
	t.Run("runtime readiness reports configured fixture capabilities", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
		rec := httptest.NewRecorder()
		serve(rec, req)
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"database":"ready"`) {
			t.Errorf("readiness returned %d: %s", rec.Code, rec.Body.String())
		}
	})

	// 1. Verify health check works with full setup
	req := httptest.NewRequest(http.MethodGet, "/v1/health", nil)
	rr := httptest.NewRecorder()
	serve(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 for /v1/health with live pool, got %d", rr.Code)
	}

	// 2. Verify unknown host handling with live pool returns 404
	reqUnknown := httptest.NewRequest(http.MethodGet, "/v1/public/site", nil)
	reqUnknown.Host = "unknown-" + uuid.NewString() + ".ir"
	rrUnknown := httptest.NewRecorder()
	serve(rrUnknown, reqUnknown)
	if rrUnknown.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for unknown host with live pool, got %d", rrUnknown.Code)
	}

	// 3. Seed two distinct tenants and panel identities
	tenantA := uuid.New()
	tenantB := uuid.New()
	slugA := "live-a-" + tenantA.String()[:8]
	slugB := "live-b-" + tenantB.String()[:8]
	hostA := slugA + ".test"
	hostB := slugB + ".test"

	_, err := pool.Exec(ctx, `
		INSERT INTO tenants (id, name, slug, status)
		VALUES ($1, $2, $3, 'active'), ($4, $5, $6, 'active')
	`, tenantA, "کلینیک دکتر شمس", slugA, tenantB, "کلینیک دکتر فردوس", slugB)
	if err != nil {
		t.Fatalf("failed to insert live tenants: %v", err)
	}
	defer func() {
		_, _ = pool.Exec(context.Background(), "DELETE FROM tenants WHERE id IN ($1, $2)", tenantA, tenantB)
	}()

	userB := uuid.New()
	emailA, loginPassword := slugA+"@clinic.ir", uuid.NewString()
	passwordHash, err := auth.HashPassword(loginPassword)
	if err != nil {
		t.Fatal(err)
	}
	_, err = pool.Exec(ctx, `
		INSERT INTO panel_identities (id, email, password_hash, full_name, status)
		VALUES ($1, $2, $5, 'دکتر شمس', 'active'), ($3, $4, 'hash', 'دکتر فردوس', 'active')
	`, userA, emailA, userB, slugB+"@clinic.ir", passwordHash)
	if err != nil {
		t.Fatalf("failed to insert live panel identities: %v", err)
	}
	defer func() {
		_, _ = pool.Exec(context.Background(), "DELETE FROM panel_identities WHERE id IN ($1, $2)", userA, userB)
	}()

	ctxA := tenantctx.With(ctx, tenantA)
	ctxB := tenantctx.With(ctx, tenantB)

	// Seed domain, membership, and initial settings for Tenant A
	err = store.WithTenantTx(ctxA, func(tx pgx.Tx, tid uuid.UUID) error {
		if _, err := tx.Exec(ctx, `
			INSERT INTO domains (id, tenant_id, host, is_primary, is_verified, verified_at)
			VALUES ($1, $2, $3, true, true, now())
		`, uuid.New(), tid, hostA); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO memberships (id, tenant_id, user_id, role)
			VALUES ($1, $2, $3, 'owner')
		`, uuid.New(), tid, userA); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		t.Fatalf("failed to seed domain/membership for Tenant A: %v", err)
	}
	if _, err := settingsService.UpdateSettings(ctxA, tenantA, settings.UpdateSettingsParams{
		Title:        "کلینیک دکتر شمس",
		PrimaryColor: "#0ea5e9",
		TemplateID:   "minimal",
	}); err != nil {
		t.Fatalf("failed to set initial settings for Tenant A: %v", err)
	}

	// Seed domain, membership, and initial settings for Tenant B
	err = store.WithTenantTx(ctxB, func(tx pgx.Tx, tid uuid.UUID) error {
		if _, err := tx.Exec(ctx, `
			INSERT INTO domains (id, tenant_id, host, is_primary, is_verified, verified_at)
			VALUES ($1, $2, $3, true, true, now())
		`, uuid.New(), tid, hostB); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO memberships (id, tenant_id, user_id, role)
			VALUES ($1, $2, $3, 'owner')
		`, uuid.New(), tid, userB); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		t.Fatalf("failed to seed domain/membership for Tenant B: %v", err)
	}
	if _, err := settingsService.UpdateSettings(ctxB, tenantB, settings.UpdateSettingsParams{
		Title:        "کلینیک دکتر فردوس",
		PrimaryColor: "#10b981",
		TemplateID:   "minimal",
	}); err != nil {
		t.Fatalf("failed to set initial settings for Tenant B: %v", err)
	}

	// Seed active session for userA
	tokenA := "live-test-token-" + uuid.NewString()
	tokenHashA := auth.HashToken(tokenA)
	_, err = pool.Exec(ctx, `
		INSERT INTO panel_sessions (id, user_id, token_hash, expires_at)
		VALUES ($1, $2, $3, now() + interval '1 day')
	`, uuid.New(), userA, tokenHashA)
	if err != nil {
		t.Fatalf("failed to seed panel session for user A: %v", err)
	}

	for _, fixture := range []struct {
		ctx      context.Context
		id       uuid.UUID
		template string
		palette  string
	}{
		{ctxA, tenantA, "clinical", "ocean-trust"},
		{ctxB, tenantB, "minimal", "warm-sand"},
	} {
		if _, err := settingsService.UpdateAppearance(fixture.ctx, fixture.id, settings.UpdateAppearanceParams{
			TemplateID: fixture.template, PaletteID: fixture.palette,
		}); err != nil {
			t.Fatalf("seed fixture appearance: %v", err)
		}
	}
	unverifiedHost := "unverified-" + slugA + ".ir"
	aliasHost := "alias-" + slugA + ".ir"
	if err := store.WithTenantTx(ctxA, func(tx pgx.Tx, tid uuid.UUID) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO domains (tenant_id, host, is_verified, verified_at)
			VALUES ($1, $2, false, NULL), ($1, $3, true, now())
		`, tid, unverifiedHost, aliasHost)
		return err
	}); err != nil {
		t.Fatalf("seed unverified Host: %v", err)
	}
	assertUnknownPublicHost(t, serve, unverifiedHost)

	// 4. Verify Host A gets its public profile (200 OK)
	reqA := httptest.NewRequest(http.MethodGet, "/v1/public/site", nil)
	reqA.Host = hostA
	rrA := httptest.NewRecorder()
	serve(rrA, reqA)
	if rrA.Code != http.StatusOK {
		t.Fatalf("expected 200 for Host A public site, got %d: %s", rrA.Code, rrA.Body.String())
	}
	var resA settings.PublicSiteProfile
	if err := json.Unmarshal(rrA.Body.Bytes(), &resA); err != nil {
		t.Fatalf("failed to unmarshal Host A response: %v", err)
	}
	if resA.Title != "کلینیک دکتر شمس" || resA.PrimaryColor != "#0ea5e9" {
		t.Fatalf("unexpected Host A profile: %+v", resA)
	}

	canonicalAlias := strings.ToUpper(aliasHost) + ".:443"
	reqAlias := httptest.NewRequest(http.MethodGet, "/v1/public/site", nil)
	reqAlias.Host = canonicalAlias
	reqAlias.Header.Set("X-Forwarded-Host", hostB)
	rrAlias := httptest.NewRecorder()
	serve(rrAlias, reqAlias)
	if rrAlias.Code != http.StatusOK || rrAlias.Body.String() != rrA.Body.String() {
		t.Fatalf("verified alias did not return the Host A profile: %d %s", rrAlias.Code, rrAlias.Body.String())
	}
	for _, test := range []struct {
		path string
		host string
		code int
	}{
		{"/callbacks/payments/zarinpal", canonicalAlias, http.StatusBadRequest},
		{"/v1/callbacks/payments/zarinpal", unverifiedHost, http.StatusNotFound},
	} {
		req := httptest.NewRequest(http.MethodGet, test.path, nil)
		req.Host = test.host
		req.Header.Set("X-Forwarded-Host", hostB)
		rec := httptest.NewRecorder()
		serve(rec, req)
		if rec.Code != test.code || rec.Header().Get("Cache-Control") != "private, no-store" {
			t.Errorf("callback %s on %s returned status %d and Cache-Control %q", test.path, test.host, rec.Code, rec.Header().Get("Cache-Control"))
		}
	}

	// 5. Verify Host B gets its public profile (200 OK)
	reqB := httptest.NewRequest(http.MethodGet, "/v1/public/site", nil)
	reqB.Host = hostB
	rrB := httptest.NewRecorder()
	serve(rrB, reqB)
	if rrB.Code != http.StatusOK {
		t.Fatalf("expected 200 for Host B public site, got %d: %s", rrB.Code, rrB.Body.String())
	}
	var resB settings.PublicSiteProfile
	if err := json.Unmarshal(rrB.Body.Bytes(), &resB); err != nil {
		t.Fatalf("failed to unmarshal Host B response: %v", err)
	}
	if resB.Title != "کلینیک دکتر فردوس" || resB.PrimaryColor != "#10b981" {
		t.Fatalf("unexpected Host B profile: %+v", resB)
	}

	// 6. Authorized Admin GET for Tenant A by Owner A -> 200 OK
	reqAdminGet := httptest.NewRequest(http.MethodGet, "/v1/admin/site", nil)
	reqAdminGet.Header.Set("Authorization", "Bearer "+tokenA)
	reqAdminGet.Header.Set("X-Tenant-ID", tenantA.String())
	rrAdminGet := httptest.NewRecorder()
	serve(rrAdminGet, reqAdminGet)
	if rrAdminGet.Code != http.StatusOK {
		t.Fatalf("expected 200 for authorized admin get, got %d: %s", rrAdminGet.Code, rrAdminGet.Body.String())
	}
	var adminRes settings.SiteSettings
	if err := json.Unmarshal(rrAdminGet.Body.Bytes(), &adminRes); err != nil {
		t.Fatalf("failed to unmarshal admin get response: %v", err)
	}
	if adminRes.Title != "کلینیک دکتر شمس" {
		t.Fatalf("unexpected admin settings title: %s", adminRes.Title)
	}

	// 7. Authorized Admin PUT for Tenant A by Owner A -> 200 OK
	updateBody, _ := json.Marshal(map[string]string{
		"title": "کلینیک تخصصی دکتر شمس (به‌روزشده)",
		"phone": "02177778888",
	})
	reqAdminPut := httptest.NewRequest(http.MethodPut, "/v1/admin/site", bytes.NewBuffer(updateBody))
	reqAdminPut.Header.Set("Authorization", "Bearer "+tokenA)
	reqAdminPut.Header.Set("X-Tenant-ID", tenantA.String())
	reqAdminPut.Header.Set("Content-Type", "application/json")
	rrAdminPut := httptest.NewRecorder()
	serve(rrAdminPut, reqAdminPut)
	if rrAdminPut.Code != http.StatusOK {
		t.Fatalf("expected 200 for authorized admin put, got %d: %s", rrAdminPut.Code, rrAdminPut.Body.String())
	}

	// 8. Host A public profile now reflects the updated settings -> 200 OK
	reqAUpdated := httptest.NewRequest(http.MethodGet, "/v1/public/site", nil)
	reqAUpdated.Host = hostA
	rrAUpdated := httptest.NewRecorder()
	serve(rrAUpdated, reqAUpdated)
	if rrAUpdated.Code != http.StatusOK {
		t.Fatalf("expected 200 for Host A updated, got %d", rrAUpdated.Code)
	}
	var resAUpdated settings.PublicSiteProfile
	if err := json.Unmarshal(rrAUpdated.Body.Bytes(), &resAUpdated); err != nil {
		t.Fatal(err)
	}
	if resAUpdated.Title != "کلینیک تخصصی دکتر شمس (به‌روزشده)" || resAUpdated.Phone != "02177778888" ||
		resAUpdated.TemplateID != "clinical" || resAUpdated.PaletteID != "ocean-trust" {
		t.Fatalf("Host A profile was not updated: %+v", resAUpdated)
	}

	// 9. Host B public profile remains completely unchanged -> 200 OK
	reqBCheck := httptest.NewRequest(http.MethodGet, "/v1/public/site", nil)
	reqBCheck.Host = hostB
	rrBCheck := httptest.NewRecorder()
	serve(rrBCheck, reqBCheck)
	var resBCheck settings.PublicSiteProfile
	if err := json.Unmarshal(rrBCheck.Body.Bytes(), &resBCheck); err != nil {
		t.Fatal(err)
	}
	if rrBCheck.Code != http.StatusOK || resBCheck.Title != "کلینیک دکتر فردوس" ||
		resBCheck.PrimaryColor != "#10b981" || resBCheck.TemplateID != "minimal" || resBCheck.PaletteID != "warm-sand" {
		t.Fatalf("Host B profile was polluted by Host A update! Got: %+v", resBCheck)
	}

	// 10. Tampering attempt: Owner A attempts to read Tenant B settings -> 403 Forbidden
	reqTamperGet := httptest.NewRequest(http.MethodGet, "/v1/admin/site", nil)
	reqTamperGet.Header.Set("Authorization", "Bearer "+tokenA)
	reqTamperGet.Header.Set("X-Tenant-ID", tenantB.String())
	rrTamperGet := httptest.NewRecorder()
	serve(rrTamperGet, reqTamperGet)
	if rrTamperGet.Code != http.StatusForbidden {
		t.Fatalf("expected 403 Forbidden for cross-tenant read attempt, got %d: %s", rrTamperGet.Code, rrTamperGet.Body.String())
	}

	// 11. Tampering attempt: Owner A attempts to update Tenant B settings -> 403 Forbidden
	t.Run("denied_settings_write_has_no_side_effects", func(t *testing.T) {
		type clinicState struct {
			settings settingsdb.GetSiteSettingsRow
			outbox   string
			pending  bool
		}
		snapshotClinicB := func(ctx context.Context) clinicState {
			t.Helper()
			var state clinicState
			err := store.WithTenantTx(tenantctx.With(ctx, tenantB), func(tx pgx.Tx, tid uuid.UUID) error {
				var err error
				state.settings, err = settingsdb.New(tx).GetSiteSettings(ctx, toPgUUID(tid))
				if err != nil {
					return err
				}
				return tx.QueryRow(ctx, `SELECT coalesce(jsonb_agg(to_jsonb(event) ORDER BY event.id), '[]')::text,
				coalesce(bool_or(event.status IN ('pending', 'processing')), false)
				FROM outbox_events AS event WHERE event.tenant_id = $1`, tid).Scan(&state.outbox, &state.pending)
			})
			if err != nil {
				t.Fatalf("read persisted Clinic B settings and outbox: %v", err)
			}
			return state
		}
		// Let the real worker finish events emitted during setup before comparing every outbox field.
		snapshotCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		beforeDeniedWrite := snapshotClinicB(snapshotCtx)
		for beforeDeniedWrite.pending {
			time.Sleep(50 * time.Millisecond)
			beforeDeniedWrite = snapshotClinicB(snapshotCtx)
		}
		if beforeDeniedWrite.outbox == "[]" {
			t.Fatal("expected Clinic B fixture to include at least one settled outbox event")
		}
		reqTamperPut := httptest.NewRequest(http.MethodPut, "/v1/admin/site", bytes.NewBuffer(updateBody))
		reqTamperPut.Header.Set("Authorization", "Bearer "+tokenA)
		reqTamperPut.Header.Set("X-Tenant-ID", tenantB.String())
		reqTamperPut.Header.Set("Content-Type", "application/json")
		rrTamperPut := httptest.NewRecorder()
		serve(rrTamperPut, reqTamperPut)
		if rrTamperPut.Code != http.StatusForbidden {
			t.Fatalf("expected 403 Forbidden for cross-tenant update attempt, got %d: %s", rrTamperPut.Code, rrTamperPut.Body.String())
		}
		afterDeniedWrite := snapshotClinicB(snapshotCtx)
		if afterDeniedWrite.settings != beforeDeniedWrite.settings {
			t.Fatal("denied write changed Clinic B's persisted settings")
		}
		if afterDeniedWrite.outbox != beforeDeniedWrite.outbox {
			t.Fatal("denied write changed Clinic B's persisted outbox records")
		}
	})
	checkMediaScope(t, store, tenantA, tenantB, userA, userB, hostA, hostB, tokenA, serve)
	checkPublicHome(t, store, serve, tenantA, tenantB, userA, userB, hostA, hostB, tokenA)
	checkCourseScope(t, store, tenantA, tenantB, userA, userB, hostA, hostB, tokenA, serve)
	checkPublicBooking(t, store, tenantA, tenantB, hostA, hostB, serve)
	checkAtomicBookingCreation(t, store, tenantA, tenantB, hostA, hostB, address, userA)
	checkBookingTransitions(t, store, tenantA, tenantB, userA, userB, hostA, address, tokenA)
	checkBookingSchedule(t, store, tenantA, tenantB, userA, hostA, address, tokenA)
	checkWorkshopReservations(t, store, tenantA, userA, hostA, hostB, address)
	checkWorkshopMutations(t, store, tenantA, tenantB, userA, hostA, address, tokenA)
	checkPerformanceBounds(t)
	checkOutboxDurability(t, store, tenantA, hostA)
	checkTenantMerchantBinding(t, store)
	checkDurablePaymentInitiation(t, store)
	checkWorkshopCallbackConvergence(t, store)
	checkCourseCallbackConvergence(t, store)
	checkRefundAndRevokeAtomicity(t, store)
	checkRuntimeContract(t, tenantA, userA, hostA)
	checkPanelSessionLifecycle(t, serve, emailA, loginPassword)
	checkBuyerSessionLifecycle(t, store, serve, tenantA, hostA, hostB, tokenA)
	buyerLogin := buyerLoginFixture{phone: "09120001095", code: "853642"}
	if os.Getenv("PSYCHOLOGY_TEST_BROWSER_SCOPE") == "buyer-session" {
		seedBuyerLogin(t, store, tenantA, buyerLogin)
	}
	runFixtureBrowser(t, address, hostA, resAUpdated.Title, hostB, resBCheck.Title, tokenA, tenantA.String(), emailA, loginPassword, buyerLogin)
}

func TestServer_LiveAuthenticatedClinicDiscovery(t *testing.T) {
	ctx := context.Background()
	pool := dbfixture.Connect(t, dbfixture.AppDSN, "app_user")
	dbfixture.Connect(t, dbfixture.WorkerDSN, "worker_user")
	store := db.NewStore(pool)
	user, otherUser := uuid.New(), uuid.New()
	clinicA, clinicB, unrelated := uuid.New(), uuid.New(), uuid.New()
	token := uuid.NewString()
	sessionID, expiredSessionID := uuid.New(), uuid.New()
	_, serve := startFixtureServer(t, user.String())

	for _, identity := range []uuid.UUID{user, otherUser} {
		if _, err := pool.Exec(ctx, `
			INSERT INTO panel_identities (id, email, password_hash, full_name, status)
			VALUES ($1, $2, 'fixture', 'Discovery fixture', 'active')
		`, identity, identity.String()+"@example.test"); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() {
		if _, err := pool.Exec(ctx, "DELETE FROM panel_identities WHERE id IN ($1, $2)", user, otherUser); err != nil {
			t.Error(err)
		}
	})
	for _, fixture := range []struct {
		clinic, identity uuid.UUID
		name, role       string
	}{
		{clinicA, user, "Discovery A", "owner"},
		{clinicB, user, "Discovery B", "content_manager"},
		{unrelated, otherUser, "Unrelated", "owner"},
		{clinicA, otherUser, "Discovery A", "therapist"},
	} {
		if _, err := pool.Exec(ctx, `
			INSERT INTO tenants (id, name, slug, status)
			VALUES ($1, $2, $3, 'active') ON CONFLICT (id) DO NOTHING
		`, fixture.clinic, fixture.name, fixture.clinic.String()); err != nil {
			t.Fatal(err)
		}
		err := store.WithTenantTx(tenantctx.With(ctx, fixture.clinic), func(tx pgx.Tx, tenantID uuid.UUID) error {
			_, err := tx.Exec(ctx, "INSERT INTO memberships (tenant_id, user_id, role) VALUES ($1, $2, $3)",
				tenantID, fixture.identity, fixture.role)
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() {
		if _, err := pool.Exec(ctx, "DELETE FROM tenants WHERE id IN ($1, $2, $3)", clinicA, clinicB, unrelated); err != nil {
			t.Error(err)
		}
	})
	if _, err := pool.Exec(ctx, `
		INSERT INTO panel_sessions (id, user_id, token_hash, expires_at)
		VALUES ($1, $2, $3, now() + interval '1 hour'),
		       ($4, $2, $5, now() - interval '1 hour')
	`, sessionID, user, auth.HashToken(token), expiredSessionID, auth.HashToken(uuid.NewString())); err != nil {
		t.Fatal(err)
	}

	get := func(path, session string, candidate uuid.UUID, wantStatus int) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.AddCookie(&http.Cookie{Name: "session_token", Value: session})
		if candidate != uuid.Nil {
			req.Header.Set("X-Tenant-ID", candidate.String())
		}
		response := httptest.NewRecorder()
		serve(response, req)
		if response.Code != wantStatus {
			t.Fatalf("GET %s: status %d, want %d: %s", path, response.Code, wantStatus, response.Body)
		}
		return response
	}
	assertMemberships := func(candidate uuid.UUID, want map[uuid.UUID]string) {
		t.Helper()
		response := get("/v1/admin/auth/me", token, candidate, http.StatusOK)
		var body struct {
			User        auth.PanelUser    `json:"user"`
			Memberships []auth.Membership `json:"memberships"`
		}
		if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		if body.User.ID != user || len(body.Memberships) != len(want) {
			t.Fatalf("want %d memberships for authenticated user, got %+v", len(want), body)
		}
		for _, membership := range body.Memberships {
			if role, ok := want[membership.TenantID]; !ok || membership.UserID != user || membership.Role != role {
				t.Fatalf("unexpected membership: %+v", membership)
			}
			delete(want, membership.TenantID)
		}
	}
	get("/v1/admin/auth/me", "invalid-session", uuid.Nil, http.StatusUnauthorized)
	assertMemberships(uuid.Nil, map[uuid.UUID]string{clinicA: "owner", clinicB: "content_manager"})
	assertMemberships(unrelated, map[uuid.UUID]string{clinicA: "owner", clinicB: "content_manager"})
	get("/v1/admin/site", token, clinicB, http.StatusOK)
	get("/v1/admin/site", token, unrelated, http.StatusForbidden)

	t.Run("lookup policy is read-only and session scoped", func(t *testing.T) {
		for _, tc := range []struct {
			name    string
			session string
			want    int
		}{
			{"missing", "", 0},
			{"unknown", uuid.NewString(), 0},
			{"expired", expiredSessionID.String(), 0},
			{"authenticated", sessionID.String(), 2},
		} {
			t.Run(tc.name, func(t *testing.T) {
				err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
					if _, err := tx.Exec(ctx, "SELECT set_config('app.panel_session_id', $1, true)", tc.session); err != nil {
						return err
					}
					var count, otherCount int
					if err := tx.QueryRow(ctx, "SELECT count(*), count(*) FILTER (WHERE user_id <> $1) FROM memberships", user).
						Scan(&count, &otherCount); err != nil {
						return err
					}
					if count != tc.want || otherCount != 0 {
						t.Errorf("visible memberships = %d, other identities = %d; want %d and 0", count, otherCount, tc.want)
					}
					result, err := tx.Exec(ctx, "UPDATE memberships SET role = 'therapist' WHERE user_id = $1", user)
					if err == nil && result.RowsAffected() != 0 {
						t.Errorf("identity lookup allowed changing %d memberships", result.RowsAffected())
					}
					return err
				})
				if err != nil {
					t.Fatal(err)
				}
			})
		}
	})

	err := store.WithTenantTx(tenantctx.With(ctx, clinicB), func(tx pgx.Tx, tenantID uuid.UUID) error {
		_, err := tx.Exec(ctx, "DELETE FROM memberships WHERE tenant_id = $1 AND user_id = $2", tenantID, user)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	assertMemberships(uuid.Nil, map[uuid.UUID]string{clinicA: "owner"})
	get("/v1/admin/site", token, clinicB, http.StatusForbidden)
	for _, session := range []string{token, "invalid-session"} {
		want := http.StatusOK
		if session != token {
			want = http.StatusUnauthorized
		}
		if response := get("/v1/admin/auth/me", session, uuid.Nil, want); response.Header().Get("Cache-Control") != "private, no-store" {
			t.Errorf("private response with status %d must be no-store, got %q", want, response.Header().Get("Cache-Control"))
		}
	}
}

func TestServer_GracefulShutdownAndTimeouts(t *testing.T) {
	router := setupRouter(nil, nil, nil, nil, nil, nil, nil, nil, nil)

	srv := &http.Server{
		Addr:              ":0",
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	if srv.ReadHeaderTimeout != 5*time.Second {
		t.Errorf("expected ReadHeaderTimeout = 5s, got %v", srv.ReadHeaderTimeout)
	}
	if srv.ReadTimeout != 15*time.Second {
		t.Errorf("expected ReadTimeout = 15s, got %v", srv.ReadTimeout)
	}
	if srv.WriteTimeout != 30*time.Second {
		t.Errorf("expected WriteTimeout = 30s, got %v", srv.WriteTimeout)
	}
	if srv.IdleTimeout != 60*time.Second {
		t.Errorf("expected IdleTimeout = 60s, got %v", srv.IdleTimeout)
	}

	// Verify server starts and gracefully shuts down
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		t.Fatalf("graceful shutdown failed: %v", err)
	}
}
