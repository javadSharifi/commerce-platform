package settings

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"psychology/api/internal/domain/domaindb"
	"psychology/api/internal/media"
	"psychology/api/internal/platform/cache"
	"psychology/api/internal/platform/db"
	"psychology/api/internal/platform/tenantctx"
	"psychology/api/internal/settings/settingsdb"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

var (
	ErrInvalidColor      = errors.New("settings: invalid hex color format (must be #RRGGBB)")
	ErrEmptyTitle        = errors.New("settings: title cannot be empty")
	ErrClinicNotFound    = errors.New("settings: clinic not found or inactive")
	ErrInvalidTemplateID = errors.New("settings: invalid template_id (must match ^[a-z0-9-]{2,40}$)")
	ErrInvalidPaletteID  = errors.New("settings: invalid palette_id")
	ErrInvalidRadius     = errors.New("settings: invalid theme_radius (must be sm, md, or lg)")
	ErrInvalidScale      = errors.New("settings: invalid theme_scale (must be sm, md, or lg)")
)

var (
	hexColorRegex   = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
	templateIDRegex = regexp.MustCompile(`^[a-z0-9-]{2,40}$`)
)

const (
	defaultTemplateID = "family-clinic"
	defaultPaletteID  = "teal-emerald"
)

// activeTemplateVersions tracks the current active versions of supported templates.
var activeTemplateVersions = map[string]string{
	"family-clinic":  "1.0.0",
	"solo-therapist": "1.0.0",
	"minimal":        "1.0.0",
	"clinical":       "1.0.0",
	"mobile-app":     "1.0.0",
	"editorial":      "1.0.0",
}

// activePaletteIDs tracks supported color palettes.
var activePaletteIDs = map[string]bool{
	"teal-emerald":     true,
	"calm-sage":        true,
	"ocean-trust":      true,
	"warm-sand":        true,
	"royal-plum":       true,
	"stitch-editorial": true,
}

// ActiveTemplateVersions returns a copy of supported template IDs mapped to their active audit version.
func ActiveTemplateVersions() map[string]string {
	out := make(map[string]string, len(activeTemplateVersions))
	for k, v := range activeTemplateVersions {
		out[k] = v
	}
	return out
}

// ActivePaletteIDs returns a copy of supported palette IDs.
func ActivePaletteIDs() map[string]bool {
	out := make(map[string]bool, len(activePaletteIDs))
	for k, v := range activePaletteIDs {
		out[k] = v
	}
	return out
}

type PublicSiteProfile struct {
	HomeProfile     *HomeProfile `json:"home_profile,omitempty"`
	Name            string       `json:"name"`
	Title           string       `json:"title"`
	Description     string       `json:"description"`
	Phone           string       `json:"phone,omitempty"`
	Address         string       `json:"address,omitempty"`
	PrimaryColor    string       `json:"primary_color"`
	LogoURL         *string      `json:"logo_url,omitempty"`
	TemplateID      string       `json:"template_id"`
	TemplateVersion string       `json:"template_version"`
	ThemeRadius     string       `json:"theme_radius"`
	ThemeScale      string       `json:"theme_scale"`
	PaletteID       string       `json:"palette_id"`
}

type SiteSettings struct {
	HomeProfile     *HomeProfile `json:"home_profile,omitempty"`
	TenantID        uuid.UUID    `json:"tenant_id"`
	PrimaryDomain   string       `json:"primary_domain,omitempty"`
	Title           string       `json:"title"`
	Description     string       `json:"description"`
	Phone           string       `json:"phone"`
	Address         string       `json:"address"`
	PrimaryColor    string       `json:"primary_color"`
	LogoMediaID     *uuid.UUID   `json:"logo_media_id,omitempty"`
	TemplateID      string       `json:"template_id"`
	TemplateVersion string       `json:"template_version"`
	ThemeRadius     string       `json:"theme_radius"`
	ThemeScale      string       `json:"theme_scale"`
	PaletteID       string       `json:"palette_id"`
}

type SiteAppearance struct {
	TenantID        uuid.UUID `json:"tenant_id"`
	TemplateID      string    `json:"template_id"`
	TemplateVersion string    `json:"template_version"`
	PaletteID       string    `json:"palette_id"`
	ThemeRadius     string    `json:"theme_radius"`
	ThemeScale      string    `json:"theme_scale"`
}

type UpdateSettingsParams struct {
	Title        string
	Description  string
	Phone        string
	Address      string
	PrimaryColor string
	LogoMediaID  *uuid.UUID
	TemplateID   string
	ThemeRadius  string
	ThemeScale   string
	PaletteID    string
}

type UpdateProfileParams struct {
	HomeProfile  *HomeProfile
	Title        string
	Description  string
	Phone        string
	Address      string
	PrimaryColor string
	LogoMediaID  *uuid.UUID
}

type UpdateAppearanceParams struct {
	TemplateID  string
	PaletteID   string
	ThemeRadius string
	ThemeScale  string
}

type SettingsQuerier interface {
	GetSiteSettings(ctx context.Context, tenantID pgtype.UUID) (settingsdb.GetSiteSettingsRow, error)
	UpsertSiteSettings(ctx context.Context, arg settingsdb.UpsertSiteSettingsParams) (settingsdb.UpsertSiteSettingsRow, error)
	GetSiteAppearance(ctx context.Context, tenantID pgtype.UUID) (settingsdb.GetSiteAppearanceRow, error)
	UpsertSiteAppearance(ctx context.Context, arg settingsdb.UpsertSiteAppearanceParams) (settingsdb.UpsertSiteAppearanceRow, error)
	UpsertSiteProfile(ctx context.Context, arg settingsdb.UpsertSiteProfileParams) (settingsdb.UpsertSiteProfileRow, error)
	GetPublicSiteProfile(ctx context.Context, id pgtype.UUID) (settingsdb.GetPublicSiteProfileRow, error)
	GetPrimaryVerifiedDomain(ctx context.Context, tenantID pgtype.UUID) (string, error)
}

type Service struct {
	store   db.TenantTransactor
	queries SettingsQuerier
}

// NewService creates a settings Service backed by a direct SettingsQuerier (useful for mock/unit tests).
func NewService(q SettingsQuerier) *Service {
	return &Service{queries: q}
}

// NewServiceWithStore creates a settings Service that executes operations inside Store.WithTenantTx.
func NewServiceWithStore(store db.TenantTransactor) *Service {
	return &Service{store: store}
}

func toPgUUID(u uuid.UUID) pgtype.UUID {
	return pgtype.UUID{Bytes: u, Valid: true}
}

func fromPgUUID(p pgtype.UUID) uuid.UUID {
	var u uuid.UUID
	copy(u[:], p.Bytes[:])
	return u
}

// GetPublicProfile returns only the public, publishable profile fields for a clinic.
func (s *Service) GetPublicProfile(ctx context.Context, tenantID uuid.UUID) (*PublicSiteProfile, error) {
	if s.store != nil {
		ctx = tenantctx.With(ctx, tenantID)
		var profile *PublicSiteProfile
		err := s.store.WithTenantTx(ctx, func(tx pgx.Tx, tid uuid.UUID) error {
			row, err := settingsdb.New(tx).GetPublicSiteProfile(ctx, toPgUUID(tid))
			if err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					return ErrClinicNotFound
				}
				return err
			}

			primaryColor := row.PrimaryColor.String
			if !row.PrimaryColor.Valid || primaryColor == "" {
				primaryColor = "#0284c7"
			}

			title := row.Title.String
			if !row.Title.Valid || title == "" {
				title = row.ClinicName
			}

			tplID := row.TemplateID
			if tplID == "" {
				tplID = defaultTemplateID
			}
			tplVer := row.TemplateVersion
			if tplVer == "" {
				tplVer = "1.0.0"
			}
			radius := row.ThemeRadius
			if radius == "" {
				radius = "md"
			}
			scale := row.ThemeScale
			if scale == "" {
				scale = "md"
			}
			paletteID := row.PaletteID
			if paletteID == "" {
				paletteID = defaultPaletteID
			}

			home, err := decodeHomeProfile(row.HomeProfile, row.PortraitMediaID, row.AboutMediaID)
			if err != nil {
				return err
			}
			profile = &PublicSiteProfile{
				HomeProfile:     home,
				Name:            row.ClinicName,
				Title:           title,
				Description:     row.Description.String,
				Phone:           row.Phone.String,
				Address:         row.Address.String,
				PrimaryColor:    primaryColor,
				TemplateID:      tplID,
				TemplateVersion: tplVer,
				ThemeRadius:     radius,
				ThemeScale:      scale,
				PaletteID:       paletteID,
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
		return profile, nil
	}

	row, err := s.queries.GetPublicSiteProfile(ctx, toPgUUID(tenantID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrClinicNotFound
		}
		return nil, err
	}

	primaryColor := row.PrimaryColor.String
	if !row.PrimaryColor.Valid || primaryColor == "" {
		primaryColor = "#0284c7"
	}

	title := row.Title.String
	if !row.Title.Valid || title == "" {
		title = row.ClinicName
	}

	tplID := row.TemplateID
	if tplID == "" {
		tplID = defaultTemplateID
	}
	tplVer := row.TemplateVersion
	if tplVer == "" {
		tplVer = "1.0.0"
	}
	radius := row.ThemeRadius
	if radius == "" {
		radius = "md"
	}
	scale := row.ThemeScale
	if scale == "" {
		scale = "md"
	}
	paletteID := row.PaletteID
	if paletteID == "" {
		paletteID = defaultPaletteID
	}

	home, err := decodeHomeProfile(row.HomeProfile, row.PortraitMediaID, row.AboutMediaID)
	if err != nil {
		return nil, err
	}
	return &PublicSiteProfile{
		HomeProfile:     home,
		Name:            row.ClinicName,
		Title:           title,
		Description:     row.Description.String,
		Phone:           row.Phone.String,
		Address:         row.Address.String,
		PrimaryColor:    primaryColor,
		TemplateID:      tplID,
		TemplateVersion: tplVer,
		ThemeRadius:     radius,
		ThemeScale:      scale,
		PaletteID:       paletteID,
	}, nil
}

// GetSettings returns full settings for the clinic admin panel.
func (s *Service) GetSettings(ctx context.Context, tenantID uuid.UUID) (*SiteSettings, error) {
	if s.store != nil {
		ctx = tenantctx.With(ctx, tenantID)
		var siteSettings *SiteSettings
		err := s.store.WithTenantTx(ctx, func(tx pgx.Tx, tid uuid.UUID) error {
			row, err := settingsdb.New(tx).GetSiteSettings(ctx, toPgUUID(tid))
			primaryDomain, _ := settingsdb.New(tx).GetPrimaryVerifiedDomain(ctx, toPgUUID(tid))

			if err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					siteSettings = &SiteSettings{
						TenantID:        tid,
						PrimaryDomain:   primaryDomain,
						Title:           "",
						Description:     "",
						Phone:           "",
						Address:         "",
						PrimaryColor:    "#0284c7",
						TemplateID:      defaultTemplateID,
						TemplateVersion: "1.0.0",
						ThemeRadius:     "md",
						ThemeScale:      "md",
						PaletteID:       defaultPaletteID,
					}
					return nil
				}
				return err
			}

			var logoID *uuid.UUID
			if row.LogoMediaID.Valid {
				id := fromPgUUID(row.LogoMediaID)
				logoID = &id
			}

			tplID := row.TemplateID
			if tplID == "" {
				tplID = defaultTemplateID
			}
			tplVer := row.TemplateVersion
			if tplVer == "" {
				tplVer = "1.0.0"
			}
			radius := row.ThemeRadius
			if radius == "" {
				radius = "md"
			}
			scale := row.ThemeScale
			if scale == "" {
				scale = "md"
			}
			paletteID := row.PaletteID
			if paletteID == "" {
				paletteID = defaultPaletteID
			}

			home, err := decodeHomeProfile(row.HomeProfile, row.PortraitMediaID, row.AboutMediaID)
			if err != nil {
				return err
			}
			siteSettings = &SiteSettings{
				HomeProfile:     home,
				TenantID:        fromPgUUID(row.TenantID),
				PrimaryDomain:   primaryDomain,
				Title:           row.Title,
				Description:     row.Description,
				Phone:           row.Phone,
				Address:         row.Address,
				PrimaryColor:    row.PrimaryColor,
				LogoMediaID:     logoID,
				TemplateID:      tplID,
				TemplateVersion: tplVer,
				ThemeRadius:     radius,
				ThemeScale:      scale,
				PaletteID:       paletteID,
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
		return siteSettings, nil
	}

	primaryDomain, _ := s.queries.GetPrimaryVerifiedDomain(ctx, toPgUUID(tenantID))

	row, err := s.queries.GetSiteSettings(ctx, toPgUUID(tenantID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			// Return default settings if none saved yet
			return &SiteSettings{
				TenantID:        tenantID,
				PrimaryDomain:   primaryDomain,
				Title:           "",
				Description:     "",
				Phone:           "",
				Address:         "",
				PrimaryColor:    "#0284c7",
				TemplateID:      defaultTemplateID,
				TemplateVersion: "1.0.0",
				ThemeRadius:     "md",
				ThemeScale:      "md",
				PaletteID:       defaultPaletteID,
			}, nil
		}
		return nil, err
	}

	var logoID *uuid.UUID
	if row.LogoMediaID.Valid {
		id := fromPgUUID(row.LogoMediaID)
		logoID = &id
	}

	tplID := row.TemplateID
	if tplID == "" {
		tplID = defaultTemplateID
	}
	tplVer := row.TemplateVersion
	if tplVer == "" {
		tplVer = "1.0.0"
	}
	radius := row.ThemeRadius
	if radius == "" {
		radius = "md"
	}
	scale := row.ThemeScale
	if scale == "" {
		scale = "md"
	}
	paletteID := row.PaletteID
	if paletteID == "" {
		paletteID = defaultPaletteID
	}

	home, err := decodeHomeProfile(row.HomeProfile, row.PortraitMediaID, row.AboutMediaID)
	if err != nil {
		return nil, err
	}
	return &SiteSettings{
		HomeProfile:     home,
		TenantID:        fromPgUUID(row.TenantID),
		PrimaryDomain:   primaryDomain,
		Title:           row.Title,
		Description:     row.Description,
		Phone:           row.Phone,
		Address:         row.Address,
		PrimaryColor:    row.PrimaryColor,
		LogoMediaID:     logoID,
		TemplateID:      tplID,
		TemplateVersion: tplVer,
		ThemeRadius:     radius,
		ThemeScale:      scale,
		PaletteID:       paletteID,
	}, nil
}

// GetAppearance returns the appearance settings for the clinic.
func (s *Service) GetAppearance(ctx context.Context, tenantID uuid.UUID) (*SiteAppearance, error) {
	if s.store != nil {
		ctx = tenantctx.With(ctx, tenantID)
		var appearance *SiteAppearance
		err := s.store.WithTenantTx(ctx, func(tx pgx.Tx, tid uuid.UUID) error {
			row, err := settingsdb.New(tx).GetSiteAppearance(ctx, toPgUUID(tid))
			if err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					appearance = &SiteAppearance{
						TenantID:        tid,
						TemplateID:      defaultTemplateID,
						TemplateVersion: "1.0.0",
						PaletteID:       defaultPaletteID,
						ThemeRadius:     "md",
						ThemeScale:      "md",
					}
					return nil
				}
				return err
			}

			tplID := row.TemplateID
			if tplID == "" {
				tplID = defaultTemplateID
			}
			tplVer := row.TemplateVersion
			if tplVer == "" {
				tplVer = "1.0.0"
			}
			paletteID := row.PaletteID
			if paletteID == "" {
				paletteID = defaultPaletteID
			}
			radius := row.ThemeRadius
			if radius == "" {
				radius = "md"
			}
			scale := row.ThemeScale
			if scale == "" {
				scale = "md"
			}

			appearance = &SiteAppearance{
				TenantID:        fromPgUUID(row.TenantID),
				TemplateID:      tplID,
				TemplateVersion: tplVer,
				PaletteID:       paletteID,
				ThemeRadius:     radius,
				ThemeScale:      scale,
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
		return appearance, nil
	}

	row, err := s.queries.GetSiteAppearance(ctx, toPgUUID(tenantID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return &SiteAppearance{
				TenantID:        tenantID,
				TemplateID:      defaultTemplateID,
				TemplateVersion: "1.0.0",
				PaletteID:       defaultPaletteID,
				ThemeRadius:     "md",
				ThemeScale:      "md",
			}, nil
		}
		return nil, err
	}

	tplID := row.TemplateID
	if tplID == "" {
		tplID = defaultTemplateID
	}
	tplVer := row.TemplateVersion
	if tplVer == "" {
		tplVer = "1.0.0"
	}
	paletteID := row.PaletteID
	if paletteID == "" {
		paletteID = defaultPaletteID
	}
	radius := row.ThemeRadius
	if radius == "" {
		radius = "md"
	}
	scale := row.ThemeScale
	if scale == "" {
		scale = "md"
	}

	return &SiteAppearance{
		TenantID:        fromPgUUID(row.TenantID),
		TemplateID:      tplID,
		TemplateVersion: tplVer,
		PaletteID:       paletteID,
		ThemeRadius:     radius,
		ThemeScale:      scale,
	}, nil
}

// UpdateSettings validates and updates the clinic site settings (legacy/monolithic).
func (s *Service) UpdateSettings(ctx context.Context, tenantID uuid.UUID, params UpdateSettingsParams) (*SiteSettings, error) {
	title := strings.TrimSpace(params.Title)
	if title == "" {
		return nil, ErrEmptyTitle
	}

	primaryColor := strings.TrimSpace(params.PrimaryColor)
	if !hexColorRegex.MatchString(primaryColor) {
		return nil, ErrInvalidColor
	}

	templateID := strings.TrimSpace(params.TemplateID)
	if templateID == "" {
		templateID = defaultTemplateID
	} else if !templateIDRegex.MatchString(templateID) {
		return nil, ErrInvalidTemplateID
	}

	templateVersion, ok := activeTemplateVersions[templateID]
	if !ok {
		templateVersion = "1.0.0"
	}

	themeRadius := strings.TrimSpace(params.ThemeRadius)
	if themeRadius == "" {
		themeRadius = "md"
	} else if themeRadius != "sm" && themeRadius != "md" && themeRadius != "lg" {
		return nil, ErrInvalidRadius
	}

	themeScale := strings.TrimSpace(params.ThemeScale)
	if themeScale == "" {
		themeScale = "md"
	} else if themeScale != "sm" && themeScale != "md" && themeScale != "lg" {
		return nil, ErrInvalidScale
	}

	paletteID := strings.TrimSpace(params.PaletteID)
	if paletteID == "" {
		paletteID = defaultPaletteID
	} else if !activePaletteIDs[paletteID] {
		return nil, ErrInvalidPaletteID
	}

	if s.store != nil {
		ctx = tenantctx.With(ctx, tenantID)
		var updated *SiteSettings
		err := s.store.WithTenantTx(ctx, func(tx pgx.Tx, tid uuid.UUID) error {
			var logoMediaID pgtype.UUID
			if params.LogoMediaID != nil {
				logoMediaID = toPgUUID(*params.LogoMediaID)
			}

			q := settingsdb.New(tx)
			row, err := q.UpsertSiteSettings(ctx, settingsdb.UpsertSiteSettingsParams{
				TenantID:        toPgUUID(tid),
				Title:           title,
				Description:     strings.TrimSpace(params.Description),
				Phone:           strings.TrimSpace(params.Phone),
				Address:         strings.TrimSpace(params.Address),
				PrimaryColor:    primaryColor,
				LogoMediaID:     logoMediaID,
				TemplateID:      templateID,
				TemplateVersion: templateVersion,
				ThemeRadius:     themeRadius,
				ThemeScale:      themeScale,
				PaletteID:       paletteID,
			})
			if err != nil {
				return err
			}

			// Record Outbox cache invalidation events across all verified hosts & affected routes within the SAME transaction (AP-11 / P7-T04)
			host, err := s.invalidatePublishedSite(ctx, tx, tid)
			if err != nil {
				return err
			}

			var savedLogoID *uuid.UUID
			if row.LogoMediaID.Valid {
				id := fromPgUUID(row.LogoMediaID)
				savedLogoID = &id
			}

			updated = &SiteSettings{
				TenantID:        fromPgUUID(row.TenantID),
				PrimaryDomain:   host,
				Title:           row.Title,
				Description:     row.Description,
				Phone:           row.Phone,
				Address:         row.Address,
				PrimaryColor:    row.PrimaryColor,
				LogoMediaID:     savedLogoID,
				TemplateID:      row.TemplateID,
				TemplateVersion: row.TemplateVersion,
				ThemeRadius:     row.ThemeRadius,
				ThemeScale:      row.ThemeScale,
				PaletteID:       row.PaletteID,
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
		return updated, nil
	}

	primaryDomain, _ := s.queries.GetPrimaryVerifiedDomain(ctx, toPgUUID(tenantID))

	var logoMediaID pgtype.UUID
	if params.LogoMediaID != nil {
		logoMediaID = toPgUUID(*params.LogoMediaID)
	}

	row, err := s.queries.UpsertSiteSettings(ctx, settingsdb.UpsertSiteSettingsParams{
		TenantID:        toPgUUID(tenantID),
		Title:           title,
		Description:     strings.TrimSpace(params.Description),
		Phone:           strings.TrimSpace(params.Phone),
		Address:         strings.TrimSpace(params.Address),
		PrimaryColor:    primaryColor,
		LogoMediaID:     logoMediaID,
		TemplateID:      templateID,
		TemplateVersion: templateVersion,
		ThemeRadius:     themeRadius,
		ThemeScale:      themeScale,
		PaletteID:       paletteID,
	})
	if err != nil {
		return nil, err
	}

	var savedLogoID *uuid.UUID
	if row.LogoMediaID.Valid {
		id := fromPgUUID(row.LogoMediaID)
		savedLogoID = &id
	}

	return &SiteSettings{
		TenantID:        fromPgUUID(row.TenantID),
		PrimaryDomain:   primaryDomain,
		Title:           row.Title,
		Description:     row.Description,
		Phone:           row.Phone,
		Address:         row.Address,
		PrimaryColor:    row.PrimaryColor,
		LogoMediaID:     savedLogoID,
		TemplateID:      row.TemplateID,
		TemplateVersion: row.TemplateVersion,
		ThemeRadius:     row.ThemeRadius,
		ThemeScale:      row.ThemeScale,
		PaletteID:       row.PaletteID,
	}, nil
}

// UpdateProfile validates and updates only content/profile fields without modifying appearance.
func (s *Service) UpdateProfile(ctx context.Context, tenantID uuid.UUID, params UpdateProfileParams) (*SiteSettings, error) {
	title := strings.TrimSpace(params.Title)
	if title == "" {
		return nil, ErrEmptyTitle
	}

	primaryColor := strings.TrimSpace(params.PrimaryColor)
	if primaryColor == "" {
		primaryColor = "#0284c7"
	}
	if !hexColorRegex.MatchString(primaryColor) {
		return nil, ErrInvalidColor
	}

	homeText, portrait, aboutMedia, err := encodeHomeProfile(params.HomeProfile)
	if err != nil {
		return nil, err
	}

	if s.store != nil {
		ctx = tenantctx.With(ctx, tenantID)
		var updated *SiteSettings
		err := s.store.WithTenantTx(ctx, func(tx pgx.Tx, tid uuid.UUID) error {
			var logoMediaID pgtype.UUID
			if params.LogoMediaID != nil {
				logoMediaID = toPgUUID(*params.LogoMediaID)
			}

			if err := validateOptionalHomeMedia(ctx, tx, tid, portrait, ErrInvalidPortrait); err != nil {
				return err
			}
			if err := validateOptionalHomeMedia(ctx, tx, tid, aboutMedia, ErrInvalidAboutMedia); err != nil {
				return err
			}
			q := settingsdb.New(tx)
			row, err := q.UpsertSiteProfile(ctx, settingsdb.UpsertSiteProfileParams{
				TenantID:        toPgUUID(tid),
				Title:           title,
				Description:     strings.TrimSpace(params.Description),
				Phone:           strings.TrimSpace(params.Phone),
				Address:         strings.TrimSpace(params.Address),
				PrimaryColor:    primaryColor,
				LogoMediaID:     logoMediaID,
				HomeProfile:     homeText,
				PortraitMediaID: portrait,
				AboutMediaID:    aboutMedia,
			})
			if err != nil {
				return err
			}

			// Record Outbox cache invalidation events across all verified hosts & affected routes within the SAME transaction (AP-11 / P7-T04)
			host, err := s.invalidatePublishedSite(ctx, tx, tid)
			if err != nil {
				return err
			}

			var savedLogoID *uuid.UUID
			if row.LogoMediaID.Valid {
				id := fromPgUUID(row.LogoMediaID)
				savedLogoID = &id
			}

			home, err := decodeHomeProfile(row.HomeProfile, row.PortraitMediaID, row.AboutMediaID)
			if err != nil {
				return err
			}
			updated = &SiteSettings{
				HomeProfile:     home,
				TenantID:        fromPgUUID(row.TenantID),
				PrimaryDomain:   host,
				Title:           row.Title,
				Description:     row.Description,
				Phone:           row.Phone,
				Address:         row.Address,
				PrimaryColor:    row.PrimaryColor,
				LogoMediaID:     savedLogoID,
				TemplateID:      row.TemplateID,
				TemplateVersion: row.TemplateVersion,
				ThemeRadius:     row.ThemeRadius,
				ThemeScale:      row.ThemeScale,
				PaletteID:       row.PaletteID,
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
		return updated, nil
	}

	if portrait.Valid {
		return nil, ErrInvalidPortrait
	}
	if aboutMedia.Valid {
		return nil, ErrInvalidAboutMedia
	}
	primaryDomain, _ := s.queries.GetPrimaryVerifiedDomain(ctx, toPgUUID(tenantID))

	var logoMediaID pgtype.UUID
	if params.LogoMediaID != nil {
		logoMediaID = toPgUUID(*params.LogoMediaID)
	}

	row, err := s.queries.UpsertSiteProfile(ctx, settingsdb.UpsertSiteProfileParams{
		TenantID:        toPgUUID(tenantID),
		Title:           title,
		Description:     strings.TrimSpace(params.Description),
		Phone:           strings.TrimSpace(params.Phone),
		Address:         strings.TrimSpace(params.Address),
		PrimaryColor:    primaryColor,
		LogoMediaID:     logoMediaID,
		HomeProfile:     homeText,
		PortraitMediaID: portrait,
		AboutMediaID:    aboutMedia,
	})
	if err != nil {
		return nil, err
	}

	var savedLogoID *uuid.UUID
	if row.LogoMediaID.Valid {
		id := fromPgUUID(row.LogoMediaID)
		savedLogoID = &id
	}

	home, err := decodeHomeProfile(row.HomeProfile, row.PortraitMediaID, row.AboutMediaID)
	if err != nil {
		return nil, err
	}
	return &SiteSettings{
		HomeProfile:     home,
		TenantID:        fromPgUUID(row.TenantID),
		PrimaryDomain:   primaryDomain,
		Title:           row.Title,
		Description:     row.Description,
		Phone:           row.Phone,
		Address:         row.Address,
		PrimaryColor:    row.PrimaryColor,
		LogoMediaID:     savedLogoID,
		TemplateID:      row.TemplateID,
		TemplateVersion: row.TemplateVersion,
		ThemeRadius:     row.ThemeRadius,
		ThemeScale:      row.ThemeScale,
		PaletteID:       row.PaletteID,
	}, nil
}

// UpdateAppearance validates and updates only appearance fields without modifying content.
func (s *Service) UpdateAppearance(ctx context.Context, tenantID uuid.UUID, params UpdateAppearanceParams) (*SiteAppearance, error) {
	templateID := strings.TrimSpace(params.TemplateID)
	if templateID == "" || !templateIDRegex.MatchString(templateID) {
		return nil, ErrInvalidTemplateID
	}
	templateVersion, ok := activeTemplateVersions[templateID]
	if !ok {
		return nil, ErrInvalidTemplateID
	}

	paletteID := strings.TrimSpace(params.PaletteID)
	if !activePaletteIDs[paletteID] {
		return nil, ErrInvalidPaletteID
	}

	themeRadius := strings.TrimSpace(params.ThemeRadius)
	if themeRadius != "" && themeRadius != "sm" && themeRadius != "md" && themeRadius != "lg" {
		return nil, ErrInvalidRadius
	}

	themeScale := strings.TrimSpace(params.ThemeScale)
	if themeScale != "" && themeScale != "sm" && themeScale != "md" && themeScale != "lg" {
		return nil, ErrInvalidScale
	}

	if s.store != nil {
		ctx = tenantctx.With(ctx, tenantID)
		var appearance *SiteAppearance
		err := s.store.WithTenantTx(ctx, func(tx pgx.Tx, tid uuid.UUID) error {
			q := settingsdb.New(tx)

			row, err := q.UpsertSiteAppearance(ctx, settingsdb.UpsertSiteAppearanceParams{
				TenantID:        toPgUUID(tid),
				TemplateID:      templateID,
				TemplateVersion: templateVersion,
				PaletteID:       paletteID,
				ThemeRadius:     themeRadius,
				ThemeScale:      themeScale,
			})
			if err != nil {
				return err
			}

			// Record Outbox cache invalidation events across all verified hosts & affected routes within the SAME transaction (P7-T04)
			if _, err := s.invalidatePublishedSite(ctx, tx, tid); err != nil {
				return err
			}

			appearance = &SiteAppearance{
				TenantID:        fromPgUUID(row.TenantID),
				TemplateID:      row.TemplateID,
				TemplateVersion: row.TemplateVersion,
				PaletteID:       row.PaletteID,
				ThemeRadius:     row.ThemeRadius,
				ThemeScale:      row.ThemeScale,
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
		return appearance, nil
	}

	row, err := s.queries.UpsertSiteAppearance(ctx, settingsdb.UpsertSiteAppearanceParams{
		TenantID:        toPgUUID(tenantID),
		TemplateID:      templateID,
		TemplateVersion: templateVersion,
		PaletteID:       paletteID,
		ThemeRadius:     themeRadius,
		ThemeScale:      themeScale,
	})
	if err != nil {
		return nil, err
	}

	return &SiteAppearance{
		TenantID:        fromPgUUID(row.TenantID),
		TemplateID:      row.TemplateID,
		TemplateVersion: row.TemplateVersion,
		PaletteID:       row.PaletteID,
		ThemeRadius:     row.ThemeRadius,
		ThemeScale:      row.ThemeScale,
	}, nil
}

func (s *Service) invalidatePublishedSite(ctx context.Context, tx pgx.Tx, tid uuid.UUID) (string, error) {
	domains, err := domaindb.New(tx).ListDomainsByTenant(ctx, toPgUUID(tid))
	if err != nil {
		return "", fmt.Errorf("resolve publication hosts: %w", err)
	}
	var primaryHost string
	verifiedHosts := make([]string, 0, len(domains))
	for _, d := range domains {
		if !d.IsVerified {
			continue
		}
		verifiedHosts = append(verifiedHosts, d.Host)
		if d.IsPrimary || primaryHost == "" {
			primaryHost = d.Host
		}
	}
	if len(verifiedHosts) == 0 {
		return "", nil
	}

	routes, err := settingsdb.New(tx).ListPublishedContentRoutes(ctx, toPgUUID(tid))
	if err != nil {
		return "", fmt.Errorf("list published clinic routes: %w", err)
	}
	detailPaths := make([]string, 0, len(routes))
	for _, route := range routes {
		escaped := url.PathEscape(route.RouteKey)
		switch route.Kind {
		case "blog":
			detailPaths = append(detailPaths, "/blog/"+escaped)
		case "course":
			detailPaths = append(detailPaths, "/courses/"+escaped)
		case "workshop":
			detailPaths = append(detailPaths, "/workshops/"+escaped)
		}
	}

	paths := cache.SiteRouteFamilyPaths(detailPaths...)
	if err := cache.InsertCacheInvalidationEventsForHosts(ctx, tx, tid, "site.updated", verifiedHosts, paths); err != nil {
		return "", fmt.Errorf("failed to record cache invalidation event: %w", err)
	}
	return primaryHost, nil
}

func validateOptionalHomeMedia(ctx context.Context, tx pgx.Tx, tid uuid.UUID, assetID pgtype.UUID, invalidErr error) error {
	if !assetID.Valid {
		return nil
	}
	if err := media.ValidatePublicImage(ctx, tx, tid, fromPgUUID(assetID)); err != nil {
		switch {
		case errors.Is(err, media.ErrMediaNotFound), errors.Is(err, media.ErrMediaNotPublic),
			errors.Is(err, media.ErrMediaNotVerified), errors.Is(err, media.ErrInvalidMimeType),
			errors.Is(err, media.ErrFileSizeExceeded):
			return invalidErr
		default:
			return err
		}
	}
	return nil
}
