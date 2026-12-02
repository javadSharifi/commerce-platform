package settings

import (
	"encoding/json"
	"errors"
	"net/url"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

var (
	ErrInvalidHomeProfile = errors.New("settings: invalid home profile")
	ErrInvalidPortrait    = errors.New("settings: portrait must be a verified public image of this clinic")
	ErrInvalidAboutMedia  = errors.New("settings: about media must be a verified public image of this clinic")
)

var allowedHomeSpecialtyIcons = map[string]bool{
	"family":     true,
	"couple":     true,
	"child":      true,
	"individual": true,
	"academic":   true,
	"medical":    true,
	"psychology": true,
}

type HomeSpecialtyCard struct {
	Title       string   `json:"title"`
	Description string   `json:"description,omitempty"`
	Icon        string   `json:"icon,omitempty"`
	Badge       string   `json:"badge,omitempty"`
	Tags        []string `json:"tags,omitempty"`
	Topic       string   `json:"topic,omitempty"`
	Featured    bool     `json:"featured,omitempty"`
}

type HomeStatItem struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

type HomeProfile struct {
	Introduction     string              `json:"introduction,omitempty"`
	Specialties      []string            `json:"specialties,omitempty"`
	Credentials      []string            `json:"credentials,omitempty"`
	OfficeHours      string              `json:"office_hours,omitempty"`
	PortraitMediaID  *uuid.UUID          `json:"portrait_media_id,omitempty"`
	HeroBadge        string              `json:"hero_badge,omitempty"`
	HeroHighlights   []string            `json:"hero_highlights,omitempty"`
	AboutHeading     string              `json:"about_heading,omitempty"`
	AboutMediaID     *uuid.UUID          `json:"about_media_id,omitempty"`
	SpecialtyCards   []HomeSpecialtyCard `json:"specialty_cards,omitempty"`
	Stats            []HomeStatItem      `json:"stats,omitempty"`
	CtaHeading       string              `json:"cta_heading,omitempty"`
	CtaDescription   string              `json:"cta_description,omitempty"`
	MobilePhone      string              `json:"mobile_phone,omitempty"`
	Whatsapp         string              `json:"whatsapp,omitempty"`
	AboutHeroBadge   string              `json:"about_hero_badge,omitempty"`
	WorkingDaysBadge string              `json:"working_days_badge,omitempty"`
	AddressHint      string              `json:"address_hint,omitempty"`
	VideoDuration    string              `json:"video_duration,omitempty"`
	VideoCaption     string              `json:"video_caption,omitempty"`
	WazeURL          string              `json:"waze_url,omitempty"`
	GoogleMapsURL    string              `json:"google_maps_url,omitempty"`
	NeshanURL        string              `json:"neshan_url,omitempty"`
}

func encodeHomeProfile(home *HomeProfile) (pgtype.Text, pgtype.UUID, pgtype.UUID, error) {
	if home == nil {
		return pgtype.Text{}, pgtype.UUID{}, pgtype.UUID{}, nil
	}
	clean := HomeProfile{
		Introduction:     strings.TrimSpace(home.Introduction),
		OfficeHours:      strings.TrimSpace(home.OfficeHours),
		HeroBadge:        strings.TrimSpace(home.HeroBadge),
		AboutHeading:     strings.TrimSpace(home.AboutHeading),
		CtaHeading:       strings.TrimSpace(home.CtaHeading),
		CtaDescription:   strings.TrimSpace(home.CtaDescription),
		MobilePhone:      strings.TrimSpace(home.MobilePhone),
		AboutHeroBadge:   strings.TrimSpace(home.AboutHeroBadge),
		WorkingDaysBadge: strings.TrimSpace(home.WorkingDaysBadge),
		AddressHint:      strings.TrimSpace(home.AddressHint),
		VideoDuration:    strings.TrimSpace(home.VideoDuration),
		VideoCaption:     strings.TrimSpace(home.VideoCaption),
	}
	if utf8.RuneCountInString(clean.Introduction) > 2000 ||
		utf8.RuneCountInString(clean.OfficeHours) > 240 ||
		utf8.RuneCountInString(clean.HeroBadge) > 160 ||
		utf8.RuneCountInString(clean.AboutHeading) > 160 ||
		utf8.RuneCountInString(clean.CtaHeading) > 160 ||
		utf8.RuneCountInString(clean.CtaDescription) > 500 ||
		utf8.RuneCountInString(clean.MobilePhone) > 32 ||
		utf8.RuneCountInString(clean.AboutHeroBadge) > 160 ||
		utf8.RuneCountInString(clean.WorkingDaysBadge) > 60 ||
		utf8.RuneCountInString(clean.AddressHint) > 80 ||
		utf8.RuneCountInString(clean.VideoDuration) > 20 ||
		utf8.RuneCountInString(clean.VideoCaption) > 100 {
		return pgtype.Text{}, pgtype.UUID{}, pgtype.UUID{}, ErrInvalidHomeProfile
	}
	var err error
	if clean.MobilePhone, err = cleanPhoneContact(home.MobilePhone); err != nil {
		return pgtype.Text{}, pgtype.UUID{}, pgtype.UUID{}, err
	}
	if clean.Whatsapp, err = cleanWhatsappContact(home.Whatsapp); err != nil {
		return pgtype.Text{}, pgtype.UUID{}, pgtype.UUID{}, err
	}
	if clean.WazeURL, err = cleanSafeHTTPSURL(home.WazeURL, "waze.com"); err != nil {
		return pgtype.Text{}, pgtype.UUID{}, pgtype.UUID{}, err
	}
	if clean.GoogleMapsURL, err = cleanSafeHTTPSURL(home.GoogleMapsURL, "google.com", "goo.gl", "maps.app.goo.gl", "google.ir"); err != nil {
		return pgtype.Text{}, pgtype.UUID{}, pgtype.UUID{}, err
	}
	if clean.NeshanURL, err = cleanSafeHTTPSURL(home.NeshanURL, "neshan.org", "nshn.ir"); err != nil {
		return pgtype.Text{}, pgtype.UUID{}, pgtype.UUID{}, err
	}
	clean.Specialties, err = cleanProfileItems(home.Specialties, 8, 120)
	if err != nil {
		return pgtype.Text{}, pgtype.UUID{}, pgtype.UUID{}, err
	}
	clean.Credentials, err = cleanProfileItems(home.Credentials, 8, 120)
	if err != nil {
		return pgtype.Text{}, pgtype.UUID{}, pgtype.UUID{}, err
	}
	clean.HeroHighlights, err = cleanProfileItems(home.HeroHighlights, 6, 80)
	if err != nil {
		return pgtype.Text{}, pgtype.UUID{}, pgtype.UUID{}, err
	}
	clean.SpecialtyCards, err = cleanSpecialtyCards(home.SpecialtyCards)
	if err != nil {
		return pgtype.Text{}, pgtype.UUID{}, pgtype.UUID{}, err
	}
	clean.Stats, err = cleanStatItems(home.Stats)
	if err != nil {
		return pgtype.Text{}, pgtype.UUID{}, pgtype.UUID{}, err
	}
	var portrait pgtype.UUID
	if home.PortraitMediaID != nil {
		if *home.PortraitMediaID == uuid.Nil {
			return pgtype.Text{}, pgtype.UUID{}, pgtype.UUID{}, ErrInvalidPortrait
		}
		portrait = toPgUUID(*home.PortraitMediaID)
	}
	var aboutMedia pgtype.UUID
	if home.AboutMediaID != nil {
		if *home.AboutMediaID == uuid.Nil {
			return pgtype.Text{}, pgtype.UUID{}, pgtype.UUID{}, ErrInvalidAboutMedia
		}
		aboutMedia = toPgUUID(*home.AboutMediaID)
	}
	data, err := json.Marshal(clean)
	return pgtype.Text{String: string(data), Valid: err == nil}, portrait, aboutMedia, err
}

func cleanProfileItems(items []string, maxItems int, maxRunes int) ([]string, error) {
	if len(items) > maxItems {
		return nil, ErrInvalidHomeProfile
	}
	var clean []string
	for _, item := range items {
		item = strings.TrimSpace(item)
		if utf8.RuneCountInString(item) > maxRunes {
			return nil, ErrInvalidHomeProfile
		}
		if item != "" {
			clean = append(clean, item)
		}
	}
	return clean, nil
}

func cleanSpecialtyCards(cards []HomeSpecialtyCard) ([]HomeSpecialtyCard, error) {
	if len(cards) > 6 {
		return nil, ErrInvalidHomeProfile
	}
	var clean []HomeSpecialtyCard
	for _, card := range cards {
		title := strings.TrimSpace(card.Title)
		desc := strings.TrimSpace(card.Description)
		icon := strings.TrimSpace(card.Icon)
		badge := strings.TrimSpace(card.Badge)
		topic := strings.TrimSpace(card.Topic)
		tags, err := cleanProfileItems(card.Tags, 4, 40)
		if err != nil {
			return nil, err
		}
		if title == "" && desc == "" && len(tags) == 0 {
			continue
		}
		if title == "" || utf8.RuneCountInString(title) > 100 ||
			utf8.RuneCountInString(desc) > 320 ||
			utf8.RuneCountInString(badge) > 40 ||
			utf8.RuneCountInString(topic) > 80 {
			return nil, ErrInvalidHomeProfile
		}
		if icon != "" && !allowedHomeSpecialtyIcons[icon] {
			return nil, ErrInvalidHomeProfile
		}
		if icon == "" {
			icon = "psychology"
		}
		clean = append(clean, HomeSpecialtyCard{
			Title:       title,
			Description: desc,
			Icon:        icon,
			Badge:       badge,
			Tags:        tags,
			Topic:       topic,
			Featured:    card.Featured,
		})
	}
	return clean, nil
}

func cleanStatItems(stats []HomeStatItem) ([]HomeStatItem, error) {
	if len(stats) > 3 {
		return nil, ErrInvalidHomeProfile
	}
	var clean []HomeStatItem
	for _, stat := range stats {
		value := strings.TrimSpace(stat.Value)
		label := strings.TrimSpace(stat.Label)
		if value == "" && label == "" {
			continue
		}
		if value == "" || label == "" ||
			utf8.RuneCountInString(value) > 40 ||
			utf8.RuneCountInString(label) > 80 {
			return nil, ErrInvalidHomeProfile
		}
		clean = append(clean, HomeStatItem{Value: value, Label: label})
	}
	return clean, nil
}

func decodeHomeProfile(raw string, portrait pgtype.UUID, aboutMedia pgtype.UUID) (*HomeProfile, error) {
	var home HomeProfile
	if raw != "" && raw != "{}" {
		if err := json.Unmarshal([]byte(raw), &home); err != nil {
			return nil, err
		}
	}
	if portrait.Valid {
		id := fromPgUUID(portrait)
		home.PortraitMediaID = &id
	}
	if aboutMedia.Valid {
		id := fromPgUUID(aboutMedia)
		home.AboutMediaID = &id
	}
	if home.Introduction == "" && home.OfficeHours == "" && len(home.Specialties) == 0 &&
		len(home.Credentials) == 0 && home.PortraitMediaID == nil &&
		home.HeroBadge == "" && len(home.HeroHighlights) == 0 &&
		home.AboutHeading == "" && home.AboutMediaID == nil &&
		len(home.SpecialtyCards) == 0 && len(home.Stats) == 0 &&
		home.CtaHeading == "" && home.CtaDescription == "" &&
		home.MobilePhone == "" && home.Whatsapp == "" &&
		home.AboutHeroBadge == "" && home.WorkingDaysBadge == "" &&
		home.AddressHint == "" && home.VideoDuration == "" && home.VideoCaption == "" &&
		home.WazeURL == "" && home.GoogleMapsURL == "" && home.NeshanURL == "" {
		return nil, nil
	}
	return &home, nil
}

func cleanSafeHTTPSURL(raw string, allowedDomains ...string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", nil
	}
	if utf8.RuneCountInString(trimmed) > 500 {
		return "", ErrInvalidHomeProfile
	}
	u, err := url.Parse(trimmed)
	if err != nil || !strings.EqualFold(u.Scheme, "https") || u.User != nil {
		return "", ErrInvalidHomeProfile
	}
	host := strings.ToLower(strings.TrimSpace(u.Hostname()))
	if host == "" {
		return "", ErrInvalidHomeProfile
	}
	if len(allowedDomains) > 0 {
		matched := false
		for _, d := range allowedDomains {
			if host == d || strings.HasSuffix(host, "."+d) {
				matched = true
				break
			}
		}
		if !matched {
			return "", ErrInvalidHomeProfile
		}
	}
	return trimmed, nil
}

func cleanPhoneContact(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", nil
	}
	if utf8.RuneCountInString(trimmed) > 32 {
		return "", ErrInvalidHomeProfile
	}
	digits := 0
	for _, r := range trimmed {
		switch {
		case r >= '0' && r <= '9', r >= '۰' && r <= '۹', r >= '٠' && r <= '٩':
			digits++
		case r == '+', r == '-', r == ' ', r == '(', r == ')', r == '\u200c':
		default:
			return "", ErrInvalidHomeProfile
		}
	}
	if digits < 7 {
		return "", ErrInvalidHomeProfile
	}
	return trimmed, nil
}

func cleanWhatsappContact(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", nil
	}
	lower := strings.ToLower(trimmed)
	if strings.Contains(lower, ":") || strings.HasPrefix(lower, "//") {
		return cleanSafeHTTPSURL(trimmed, "wa.me", "whatsapp.com")
	}
	return cleanPhoneContact(trimmed)
}
