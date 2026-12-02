package booking

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"

	"psychology/api/internal/booking/bookingdb"
	"psychology/api/internal/domain/domaindb"
	"psychology/api/internal/platform/cache"
	"psychology/api/internal/platform/db"
	"psychology/api/internal/platform/tenantctx"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

var (
	ErrTherapistNotFound     = errors.New("booking: therapist not found")
	ErrSlotNotFound          = errors.New("booking: appointment slot not found")
	ErrSlotNotAvailable      = errors.New("booking: appointment slot is not available")
	ErrSlotInThePast         = errors.New("booking: cannot book or generate slot in the past")
	ErrInvalidDateRange      = errors.New("booking: end date precedes start date")
	ErrDateRangeTooLarge     = errors.New("booking: date range exceeds maximum allowed 30 days")
	ErrInvalidWorkingHours   = errors.New("booking: start_time must be strictly before end_time")
	ErrExceptionNotFound     = errors.New("booking: schedule exception not found")
	ErrTherapistInactive     = errors.New("booking: therapist is inactive")
	ErrUnauthorizedTherapist = errors.New("booking: unauthorized to manage this therapist calendar")
	ErrAppointmentNotFound   = errors.New("booking: appointment not found")
	ErrInvalidGuestName      = errors.New("booking: guest name cannot be empty")
	ErrInvalidPhone          = errors.New("booking: invalid iranian mobile phone number")
	ErrCannotCancel             = errors.New("booking: appointment cannot be cancelled in its current state")
	ErrCannotCancelPastSlot     = errors.New("booking: cannot cancel appointment after session start time")
	ErrRateLimitExceeded        = errors.New("booking: rate limit exceeded, please try again later")
	ErrInvalidSessionMode       = errors.New("booking: invalid session mode (must be in_person or online)")
	ErrOnlineSessionNotSupported = errors.New("booking: therapist does not offer online sessions")
	ErrInvalidSpecialtyCategory  = errors.New("booking: invalid specialty_category")
	ErrInvalidReviewRating       = errors.New("booking: rating must be between 1 and 5")
	ErrInvalidReviewComment      = errors.New("booking: review comment cannot be empty")
	ErrInvalidReviewStatus       = errors.New("booking: review status must be approved or rejected")
	ErrReviewNotFound            = errors.New("booking: therapist review not found")
	ErrReviewsUnsupported        = errors.New("booking: therapist reviews querier unavailable")
)

func NormalizeSpecialtyCategory(raw string) (string, error) {
	cat := strings.TrimSpace(raw)
	switch cat {
	case "", "family", "child", "individual":
		return cat, nil
	default:
		return "", ErrInvalidSpecialtyCategory
	}
}

func NormalizeSessionMode(raw string) (string, error) {
	mode := strings.TrimSpace(raw)
	if mode == "" {
		return "in_person", nil
	}
	switch mode {
	case "in_person", "online":
		return mode, nil
	default:
		return "", ErrInvalidSessionMode
	}
}

var phoneRegex = regexp.MustCompile(`^09[0-9]{9}$`)

func NormalizePhone(phone string) (string, error) {
	cleaned := strings.Map(func(r rune) rune {
		if r >= '۰' && r <= '۹' {
			return r - '۰' + '0'
		}
		if r >= '٠' && r <= '٩' {
			return r - '٠' + '0'
		}
		if (r >= '0' && r <= '9') || r == '+' {
			return r
		}
		return -1
	}, phone)

	if strings.HasPrefix(cleaned, "+98") {
		cleaned = "0" + cleaned[3:]
	} else if strings.HasPrefix(cleaned, "0098") {
		cleaned = "0" + cleaned[4:]
	} else if strings.HasPrefix(cleaned, "98") && len(cleaned) == 12 {
		cleaned = "0" + cleaned[2:]
	} else if strings.HasPrefix(cleaned, "9") && len(cleaned) == 10 {
		cleaned = "0" + cleaned
	}

	if !phoneRegex.MatchString(cleaned) {
		return "", ErrInvalidPhone
	}
	return cleaned, nil
}

func GenerateLookupHash() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

type Querier interface {
	CreateTherapist(ctx context.Context, arg bookingdb.CreateTherapistParams) (bookingdb.Therapist, error)
	GetTherapistByID(ctx context.Context, arg bookingdb.GetTherapistByIDParams) (bookingdb.Therapist, error)
	GetTherapistBySlug(ctx context.Context, arg bookingdb.GetTherapistBySlugParams) (bookingdb.Therapist, error)
	GetTherapistByUserID(ctx context.Context, arg bookingdb.GetTherapistByUserIDParams) (bookingdb.Therapist, error)
	ListTherapists(ctx context.Context, tenantID pgtype.UUID) ([]bookingdb.Therapist, error)
	ListActiveTherapists(ctx context.Context, tenantID pgtype.UUID) ([]bookingdb.Therapist, error)
	UpdateTherapist(ctx context.Context, arg bookingdb.UpdateTherapistParams) (bookingdb.Therapist, error)
	SoftDeleteTherapist(ctx context.Context, arg bookingdb.SoftDeleteTherapistParams) error

	ListWorkingHoursByTherapist(ctx context.Context, arg bookingdb.ListWorkingHoursByTherapistParams) ([]bookingdb.TherapistWorkingHour, error)
	DeleteWorkingHoursByTherapist(ctx context.Context, arg bookingdb.DeleteWorkingHoursByTherapistParams) error
	CreateWorkingHour(ctx context.Context, arg bookingdb.CreateWorkingHourParams) (bookingdb.TherapistWorkingHour, error)

	ListScheduleExceptionsByTherapist(ctx context.Context, arg bookingdb.ListScheduleExceptionsByTherapistParams) ([]bookingdb.TherapistScheduleException, error)
	GetScheduleExceptionByID(ctx context.Context, arg bookingdb.GetScheduleExceptionByIDParams) (bookingdb.TherapistScheduleException, error)
	CreateScheduleException(ctx context.Context, arg bookingdb.CreateScheduleExceptionParams) (bookingdb.TherapistScheduleException, error)
	DeleteScheduleException(ctx context.Context, arg bookingdb.DeleteScheduleExceptionParams) error

	CreateAppointmentSlot(ctx context.Context, arg bookingdb.CreateAppointmentSlotParams) (bookingdb.AppointmentSlot, error)
	GetAppointmentSlotByID(ctx context.Context, arg bookingdb.GetAppointmentSlotByIDParams) (bookingdb.AppointmentSlot, error)
	GetAppointmentSlotByIDForUpdate(ctx context.Context, arg bookingdb.GetAppointmentSlotByIDForUpdateParams) (bookingdb.AppointmentSlot, error)
	ListSlotsByTherapist(ctx context.Context, arg bookingdb.ListSlotsByTherapistParams) ([]bookingdb.AppointmentSlot, error)
	ListAvailableSlots(ctx context.Context, arg bookingdb.ListAvailableSlotsParams) ([]bookingdb.AppointmentSlot, error)
	DeleteFutureAvailableSlots(ctx context.Context, arg bookingdb.DeleteFutureAvailableSlotsParams) error
	UpdateSlotStatus(ctx context.Context, arg bookingdb.UpdateSlotStatusParams) (bookingdb.AppointmentSlot, error)

	CreateAppointment(ctx context.Context, arg bookingdb.CreateAppointmentParams) (bookingdb.Appointment, error)
	GetAppointmentByID(ctx context.Context, arg bookingdb.GetAppointmentByIDParams) (bookingdb.Appointment, error)
	GetAppointmentByIDForUpdate(ctx context.Context, arg bookingdb.GetAppointmentByIDForUpdateParams) (bookingdb.Appointment, error)
	GetAppointmentBySlotID(ctx context.Context, arg bookingdb.GetAppointmentBySlotIDParams) (bookingdb.Appointment, error)
	GetAppointmentDetail(ctx context.Context, arg bookingdb.GetAppointmentDetailParams) (bookingdb.GetAppointmentDetailRow, error)
	ListAdminAppointments(ctx context.Context, arg bookingdb.ListAdminAppointmentsParams) ([]bookingdb.ListAdminAppointmentsRow, error)
	UpdateAppointmentStatus(ctx context.Context, arg bookingdb.UpdateAppointmentStatusParams) (bookingdb.Appointment, error)
	UpdateAppointmentSlot(ctx context.Context, arg bookingdb.UpdateAppointmentSlotParams) (bookingdb.Appointment, error)
	ListAppointmentsByTherapist(ctx context.Context, arg bookingdb.ListAppointmentsByTherapistParams) ([]bookingdb.Appointment, error)
	ListExpiredPendingAppointments(ctx context.Context, arg bookingdb.ListExpiredPendingAppointmentsParams) ([]bookingdb.Appointment, error)

	CreateAppointmentStatusHistory(ctx context.Context, arg bookingdb.CreateAppointmentStatusHistoryParams) (bookingdb.AppointmentStatusHistory, error)
	ListAppointmentHistory(ctx context.Context, arg bookingdb.ListAppointmentHistoryParams) ([]bookingdb.AppointmentStatusHistory, error)
}

type Service struct {
	appointmentStore db.TenantTransactor
	scoped           bool
	queries          Querier
	tehranLoc        *time.Location
	rateLimiter      *RateLimiter
	slotLocks        sync.Map
}

func (s *Service) WithAppointmentStore(store db.TenantTransactor) *Service {
	s.appointmentStore = store
	return s
}

func NewService(q Querier) *Service {
	loc, err := time.LoadLocation("Asia/Tehran")
	if err != nil {
		loc = time.FixedZone("Asia/Tehran", 3*3600+30*60)
	}
	return &Service{
		queries:     q,
		tehranLoc:   loc,
		rateLimiter: NewRateLimiter(10, 1*time.Minute),
	}
}

func (s *Service) SetRateLimiter(rl *RateLimiter) {
	s.rateLimiter = rl
}

func (s *Service) getSlotLock(slotID uuid.UUID) *sync.Mutex {
	v, _ := s.slotLocks.LoadOrStore(slotID, &sync.Mutex{})
	return v.(*sync.Mutex)
}

func toPgUUID(u uuid.UUID) pgtype.UUID {
	return pgtype.UUID{Bytes: u, Valid: true}
}

func fromPgUUID(p pgtype.UUID) uuid.UUID {
	var u uuid.UUID
	copy(u[:], p.Bytes[:])
	return u
}

func toPgTimestamptz(t time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: t.UTC(), Valid: true}
}

func parseMicrosecondsToTime(micros int64) (hour, min, sec int) {
	totalSeconds := micros / 1000000
	hour = int(totalSeconds / 3600)
	min = int((totalSeconds % 3600) / 60)
	sec = int(totalSeconds % 60)
	return
}

func formatTimeHMS(h, m, sec int) string {
	return fmt.Sprintf("%02d:%02d:%02d", h, m, sec)
}

func timeStringToMicroseconds(value string) (int64, error) {
	if strings.Count(value, ":") == 1 {
		value += ":00"
	}
	parsed, err := time.Parse("15:04:05", value)
	if err != nil || parsed.Nanosecond() != 0 {
		return 0, ErrInvalidWorkingHours
	}
	hour, minute, second := parsed.Clock()
	return int64(hour*3600+minute*60+second) * 1000000, nil
}

func scheduleTimes(start, end string) (pgtype.Time, pgtype.Time, error) {
	startMicros, err := timeStringToMicroseconds(start)
	if err != nil {
		return pgtype.Time{}, pgtype.Time{}, err
	}
	endMicros, err := timeStringToMicroseconds(end)
	if err != nil || startMicros >= endMicros {
		return pgtype.Time{}, pgtype.Time{}, ErrInvalidWorkingHours
	}
	return pgtype.Time{Microseconds: startMicros, Valid: true}, pgtype.Time{Microseconds: endMicros, Valid: true}, nil
}

// GoWeekdayToDayOfWeek maps standard Go weekday (Sunday=0..Saturday=6) to Iran week order (Saturday=0..Friday=6)
func GoWeekdayToDayOfWeek(w time.Weekday) int16 {
	switch w {
	case time.Saturday:
		return 0
	case time.Sunday:
		return 1
	case time.Monday:
		return 2
	case time.Tuesday:
		return 3
	case time.Wednesday:
		return 4
	case time.Thursday:
		return 5
	case time.Friday:
		return 6
	}
	return 0
}

// ----------------------------------------------------
// Therapist Profile Management
// ----------------------------------------------------

type TherapistProfileDetails struct {
	YearsExperience int      `json:"years_experience,omitempty"`
	SpecialtyTags   []string `json:"specialty_tags,omitempty"`
	ExpertiseAreas  []string `json:"expertise_areas,omitempty"`
	Education       []string `json:"education,omitempty"`
	Credentials     []string `json:"credentials,omitempty"`
	Publications    []string `json:"publications,omitempty"`
}

func cleanProfileStringList(items []string, maxItems int) []string {
	if len(items) == 0 {
		return nil
	}
	out := make([]string, 0, len(items))
	for _, raw := range items {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			continue
		}
		out = append(out, trimmed)
		if len(out) >= maxItems {
			break
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func NormalizeProfileDetails(in *TherapistProfileDetails) (TherapistProfileDetails, []byte) {
	if in == nil {
		return TherapistProfileDetails{}, []byte("{}")
	}
	years := in.YearsExperience
	if years < 0 {
		years = 0
	}
	if years > 80 {
		years = 80
	}
	normalized := TherapistProfileDetails{
		YearsExperience: years,
		SpecialtyTags:   cleanProfileStringList(in.SpecialtyTags, 12),
		ExpertiseAreas:  cleanProfileStringList(in.ExpertiseAreas, 16),
		Education:       cleanProfileStringList(in.Education, 12),
		Credentials:     cleanProfileStringList(in.Credentials, 16),
		Publications:    cleanProfileStringList(in.Publications, 24),
	}
	raw, err := json.Marshal(normalized)
	if err != nil {
		return TherapistProfileDetails{}, []byte("{}")
	}
	return normalized, raw
}

func ParseProfileDetails(raw []byte) TherapistProfileDetails {
	if len(raw) == 0 {
		return TherapistProfileDetails{}
	}
	var parsed TherapistProfileDetails
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return TherapistProfileDetails{}
	}
	normalized, _ := NormalizeProfileDetails(&parsed)
	return normalized
}

type CreateTherapistInput struct {
	UserID                 *uuid.UUID
	Name                   string
	Slug                   string
	Title                  string
	Bio                    string
	AvatarAssetID          *uuid.UUID
	SessionDurationMinutes int32
	IsActive               bool
	SpecialtyCategory      string
	SupportsOnline         *bool
	SupportsPhone          *bool
	LicenseNumber          string
	ProfileDetails         *TherapistProfileDetails
}

func (s *Service) CreateTherapist(ctx context.Context, tenantID uuid.UUID, in CreateTherapistInput) (*bookingdb.Therapist, error) {
	if in.SessionDurationMinutes <= 0 {
		in.SessionDurationMinutes = 45
	}
	cat, err := NormalizeSpecialtyCategory(in.SpecialtyCategory)
	if err != nil {
		return nil, err
	}
	supportsOnline := true
	if in.SupportsOnline != nil {
		supportsOnline = *in.SupportsOnline
	}
	supportsPhone := false
	if in.SupportsPhone != nil {
		supportsPhone = *in.SupportsPhone
	}
	_, profileBytes := NormalizeProfileDetails(in.ProfileDetails)
	var uid pgtype.UUID
	if in.UserID != nil {
		uid = toPgUUID(*in.UserID)
	}
	var avatarID pgtype.UUID
	if in.AvatarAssetID != nil {
		avatarID = toPgUUID(*in.AvatarAssetID)
	}

	th, err := s.queries.CreateTherapist(ctx, bookingdb.CreateTherapistParams{
		TenantID:               toPgUUID(tenantID),
		UserID:                 uid,
		Name:                   in.Name,
		Slug:                   in.Slug,
		Title:                  in.Title,
		Bio:                    in.Bio,
		AvatarAssetID:          avatarID,
		SessionDurationMinutes: in.SessionDurationMinutes,
		IsActive:               in.IsActive,
		SpecialtyCategory:      cat,
		SupportsOnline:         supportsOnline,
		LicenseNumber:          strings.TrimSpace(in.LicenseNumber),
		SupportsPhone:          supportsPhone,
		ProfileDetails:         profileBytes,
	})
	if err != nil {
		return nil, fmt.Errorf("create therapist: %w", err)
	}
	return &th, nil
}

func (s *Service) GetTherapistByID(ctx context.Context, tenantID, therapistID uuid.UUID) (*bookingdb.Therapist, error) {
	th, err := s.queries.GetTherapistByID(ctx, bookingdb.GetTherapistByIDParams{
		TenantID: toPgUUID(tenantID),
		ID:       toPgUUID(therapistID),
	})
	if err != nil {
		return nil, ErrTherapistNotFound
	}
	return &th, nil
}

func (s *Service) GetTherapistBySlug(ctx context.Context, tenantID uuid.UUID, slug string) (*bookingdb.Therapist, error) {
	th, err := s.queries.GetTherapistBySlug(ctx, bookingdb.GetTherapistBySlugParams{
		TenantID: toPgUUID(tenantID),
		Slug:     slug,
	})
	if err != nil {
		return nil, ErrTherapistNotFound
	}
	return &th, nil
}

func (s *Service) ListTherapists(ctx context.Context, tenantID uuid.UUID) ([]bookingdb.Therapist, error) {
	return s.queries.ListTherapists(ctx, toPgUUID(tenantID))
}

func (s *Service) ListActiveTherapists(ctx context.Context, tenantID uuid.UUID) ([]bookingdb.Therapist, error) {
	return s.queries.ListActiveTherapists(ctx, toPgUUID(tenantID))
}

type NextSlotTherapistLister interface {
	ListActiveTherapistsWithNextSlot(ctx context.Context, tenantID pgtype.UUID) ([]bookingdb.ListActiveTherapistsWithNextSlotRow, error)
}

type PublicTherapistSummary struct {
	ID                     uuid.UUID
	Name                   string
	Slug                   string
	Title                  string
	AvatarAssetID          *uuid.UUID
	SessionDurationMinutes int32
	SpecialtyCategory      string
	SupportsOnline         bool
	SupportsPhone          bool
	LicenseNumber          string
	NextAvailableSlotAt    *time.Time
}

func (s *Service) ListActiveTherapistsWithNextSlot(ctx context.Context, tenantID uuid.UUID) ([]PublicTherapistSummary, error) {
	if lister, ok := s.queries.(NextSlotTherapistLister); ok {
		rows, err := lister.ListActiveTherapistsWithNextSlot(ctx, toPgUUID(tenantID))
		if err != nil {
			return nil, err
		}
		res := make([]PublicTherapistSummary, 0, len(rows))
		for _, r := range rows {
			item := PublicTherapistSummary{
				ID:                     fromPgUUID(r.ID),
				Name:                   r.Name,
				Slug:                   r.Slug,
				Title:                  r.Title,
				SessionDurationMinutes: r.SessionDurationMinutes,
				SpecialtyCategory:      r.SpecialtyCategory,
				SupportsOnline:         r.SupportsOnline,
				SupportsPhone:          r.SupportsPhone,
				LicenseNumber:          r.LicenseNumber,
			}
			if r.AvatarAssetID.Valid {
				id := fromPgUUID(r.AvatarAssetID)
				item.AvatarAssetID = &id
			}
			if r.NextAvailableSlotAt.Valid {
				t := r.NextAvailableSlotAt.Time
				item.NextAvailableSlotAt = &t
			}
			res = append(res, item)
		}
		return res, nil
	}

	rows, err := s.queries.ListActiveTherapists(ctx, toPgUUID(tenantID))
	if err != nil {
		return nil, err
	}
	res := make([]PublicTherapistSummary, 0, len(rows))
	for _, r := range rows {
		item := PublicTherapistSummary{
			ID:                     fromPgUUID(r.ID),
			Name:                   r.Name,
			Slug:                   r.Slug,
			Title:                  r.Title,
			SessionDurationMinutes: r.SessionDurationMinutes,
			SpecialtyCategory:      r.SpecialtyCategory,
			SupportsOnline:         r.SupportsOnline,
			SupportsPhone:          r.SupportsPhone,
			LicenseNumber:          r.LicenseNumber,
		}
		if r.AvatarAssetID.Valid {
			id := fromPgUUID(r.AvatarAssetID)
			item.AvatarAssetID = &id
		}
		res = append(res, item)
	}
	return res, nil
}

type UpdateTherapistInput struct {
	UserID                 *uuid.UUID
	Name                   string
	Slug                   string
	Title                  string
	Bio                    string
	AvatarAssetID          *uuid.UUID
	SessionDurationMinutes int32
	IsActive               bool
	SpecialtyCategory      string
	SupportsOnline         *bool
	SupportsPhone          *bool
	LicenseNumber          string
	ProfileDetails         *TherapistProfileDetails
}

func (s *Service) UpdateTherapist(ctx context.Context, tenantID, therapistID uuid.UUID, in UpdateTherapistInput) (*bookingdb.Therapist, error) {
	if in.SessionDurationMinutes <= 0 {
		in.SessionDurationMinutes = 45
	}
	cat, err := NormalizeSpecialtyCategory(in.SpecialtyCategory)
	if err != nil {
		return nil, err
	}
	supportsOnline := true
	if in.SupportsOnline != nil {
		supportsOnline = *in.SupportsOnline
	}
	supportsPhone := false
	if in.SupportsPhone != nil {
		supportsPhone = *in.SupportsPhone
	}
	_, profileBytes := NormalizeProfileDetails(in.ProfileDetails)
	var uid pgtype.UUID
	if in.UserID != nil {
		uid = toPgUUID(*in.UserID)
	}
	var avatarID pgtype.UUID
	if in.AvatarAssetID != nil {
		avatarID = toPgUUID(*in.AvatarAssetID)
	}

	th, err := s.queries.UpdateTherapist(ctx, bookingdb.UpdateTherapistParams{
		TenantID:               toPgUUID(tenantID),
		ID:                     toPgUUID(therapistID),
		UserID:                 uid,
		Name:                   in.Name,
		Slug:                   in.Slug,
		Title:                  in.Title,
		Bio:                    in.Bio,
		AvatarAssetID:          avatarID,
		SessionDurationMinutes: in.SessionDurationMinutes,
		IsActive:               in.IsActive,
		SpecialtyCategory:      cat,
		SupportsOnline:         supportsOnline,
		LicenseNumber:          strings.TrimSpace(in.LicenseNumber),
		SupportsPhone:          supportsPhone,
		ProfileDetails:         profileBytes,
	})
	if err != nil {
		return nil, ErrTherapistNotFound
	}
	return &th, nil
}

type TherapistReviewQuerier interface {
	CreateTherapistReview(ctx context.Context, arg bookingdb.CreateTherapistReviewParams) (bookingdb.TherapistReview, error)
	ListApprovedTherapistReviews(ctx context.Context, arg bookingdb.ListApprovedTherapistReviewsParams) ([]bookingdb.ListApprovedTherapistReviewsRow, error)
	GetTherapistRatingSummary(ctx context.Context, arg bookingdb.GetTherapistRatingSummaryParams) (bookingdb.GetTherapistRatingSummaryRow, error)
	ListAdminTherapistReviews(ctx context.Context, arg bookingdb.ListAdminTherapistReviewsParams) ([]bookingdb.ListAdminTherapistReviewsRow, error)
	UpdateTherapistReviewStatus(ctx context.Context, arg bookingdb.UpdateTherapistReviewStatusParams) (bookingdb.TherapistReview, error)
}

type TherapistRatingSummary struct {
	AverageRating float64 `json:"average_rating"`
	ReviewCount   int64   `json:"review_count"`
}

type PublicTherapistReview struct {
	ID         uuid.UUID `json:"id"`
	AuthorName string    `json:"author_name"`
	Rating     int16     `json:"rating"`
	Comment    string    `json:"comment"`
	CreatedAt  time.Time `json:"created_at"`
}

type CreateTherapistReviewInput struct {
	TherapistID   uuid.UUID
	TherapistSlug string
	AuthorName    string
	AuthorPhone   string
	Rating        int16
	Comment       string
	ClientIP      string
}

func (s *Service) GetPublicTherapistReviewsAndSummary(ctx context.Context, tenantID, therapistID uuid.UUID, limit int32) (TherapistRatingSummary, []PublicTherapistReview, error) {
	rq, ok := s.queries.(TherapistReviewQuerier)
	if !ok {
		return TherapistRatingSummary{}, nil, nil
	}
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	summaryRow, err := rq.GetTherapistRatingSummary(ctx, bookingdb.GetTherapistRatingSummaryParams{
		TenantID:    toPgUUID(tenantID),
		TherapistID: toPgUUID(therapistID),
	})
	if err != nil {
		return TherapistRatingSummary{}, nil, err
	}
	rows, err := rq.ListApprovedTherapistReviews(ctx, bookingdb.ListApprovedTherapistReviewsParams{
		TenantID:    toPgUUID(tenantID),
		TherapistID: toPgUUID(therapistID),
		Limit:       limit,
	})
	if err != nil {
		return TherapistRatingSummary{}, nil, err
	}
	reviews := make([]PublicTherapistReview, 0, len(rows))
	for _, r := range rows {
		reviews = append(reviews, PublicTherapistReview{
			ID:         fromPgUUID(r.ID),
			AuthorName: r.AuthorName,
			Rating:     r.Rating,
			Comment:    r.Comment,
			CreatedAt:  r.CreatedAt.Time,
		})
	}
	return TherapistRatingSummary{
		AverageRating: summaryRow.AverageRating,
		ReviewCount:   summaryRow.ReviewCount,
	}, reviews, nil
}

func (s *Service) CreatePublicTherapistReview(ctx context.Context, tenantID uuid.UUID, in CreateTherapistReviewInput, now time.Time) (*bookingdb.TherapistReview, error) {
	if in.ClientIP != "" && s.rateLimiter != nil {
		rateKey := tenantID.String() + ":review:" + in.ClientIP
		if !s.rateLimiter.Allow(rateKey, now) {
			return nil, ErrRateLimitExceeded
		}
	}

	name := strings.TrimSpace(in.AuthorName)
	if name == "" || len([]rune(name)) > 120 {
		return nil, ErrInvalidGuestName
	}
	phone, err := NormalizePhone(in.AuthorPhone)
	if err != nil {
		return nil, err
	}
	if in.Rating < 1 || in.Rating > 5 {
		return nil, ErrInvalidReviewRating
	}
	comment := strings.TrimSpace(in.Comment)
	if comment == "" || len([]rune(comment)) > 2000 {
		return nil, ErrInvalidReviewComment
	}

	run := func(bound *Service) (*bookingdb.TherapistReview, error) {
		rq, ok := bound.queries.(TherapistReviewQuerier)
		if !ok {
			return nil, ErrReviewsUnsupported
		}
		var th *bookingdb.Therapist
		var err error
		if in.TherapistID != uuid.Nil {
			th, err = bound.GetTherapistByID(ctx, tenantID, in.TherapistID)
		} else if slug := strings.TrimSpace(in.TherapistSlug); slug != "" {
			th, err = bound.GetTherapistBySlug(ctx, tenantID, slug)
		} else {
			return nil, ErrTherapistNotFound
		}
		if err != nil || !th.IsActive {
			return nil, ErrTherapistNotFound
		}
		row, err := rq.CreateTherapistReview(ctx, bookingdb.CreateTherapistReviewParams{
			TenantID:    toPgUUID(tenantID),
			TherapistID: th.ID,
			AuthorName:  name,
			AuthorPhone: phone,
			Rating:      in.Rating,
			Comment:     comment,
		})
		if err != nil {
			return nil, err
		}
		return &row, nil
	}

	if s.appointmentStore == nil {
		return run(s)
	}
	if id, ok := tenantctx.ID(ctx); !ok || id != tenantID {
		return nil, db.ErrNoTenant
	}
	var created *bookingdb.TherapistReview
	err = s.appointmentStore.WithTenantTx(ctx, func(tx pgx.Tx, id uuid.UUID) error {
		bound := &Service{queries: bookingdb.New(tx), scoped: true}
		var err error
		created, err = run(bound)
		return err
	})
	if err != nil {
		return nil, err
	}
	return created, nil
}

func (s *Service) ListAdminTherapistReviews(ctx context.Context, tenantID uuid.UUID, therapistID *uuid.UUID, status string, limit int32) ([]bookingdb.ListAdminTherapistReviewsRow, error) {
	rq, ok := s.queries.(TherapistReviewQuerier)
	if !ok {
		return nil, ErrReviewsUnsupported
	}
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	var tid pgtype.UUID
	if therapistID != nil {
		tid = toPgUUID(*therapistID)
	}
	return rq.ListAdminTherapistReviews(ctx, bookingdb.ListAdminTherapistReviewsParams{
		TenantID: toPgUUID(tenantID),
		Column2:  tid,
		Column3:  strings.TrimSpace(status),
		Limit:    limit,
	})
}

func (s *Service) ModerateTherapistReview(ctx context.Context, tenantID, reviewID uuid.UUID, status string) (*bookingdb.TherapistReview, error) {
	cleanStatus := strings.TrimSpace(status)
	if cleanStatus != "approved" && cleanStatus != "rejected" {
		return nil, ErrInvalidReviewStatus
	}

	run := func(bound *Service, tx pgx.Tx) (*bookingdb.TherapistReview, error) {
		rq, ok := bound.queries.(TherapistReviewQuerier)
		if !ok {
			return nil, ErrReviewsUnsupported
		}
		updated, err := rq.UpdateTherapistReviewStatus(ctx, bookingdb.UpdateTherapistReviewStatusParams{
			TenantID: toPgUUID(tenantID),
			ID:       toPgUUID(reviewID),
			Status:   cleanStatus,
		})
		if err != nil {
			return nil, ErrReviewNotFound
		}
		if tx != nil {
			th, thErr := bound.GetTherapistByID(ctx, tenantID, fromPgUUID(updated.TherapistID))
			if thErr == nil {
				paths := []string{
					"/",
					"/therapists",
					"/therapists/" + fromPgUUID(th.ID).String(),
					"/therapists/" + url.PathEscape(th.Slug),
				}
				domains, dErr := domaindb.New(tx).ListDomainsByTenant(ctx, toPgUUID(tenantID))
				if dErr != nil {
					return nil, dErr
				}
				hosts := make([]string, 0, len(domains))
				for _, d := range domains {
					if d.IsVerified {
						hosts = append(hosts, d.Host)
					}
				}
				if err := cache.InsertCacheInvalidationEventsForHosts(ctx, tx, tenantID, "therapist.review.updated", hosts, paths); err != nil {
					return nil, err
				}
			}
		}
		return &updated, nil
	}

	if s.appointmentStore == nil {
		return run(s, nil)
	}
	if id, ok := tenantctx.ID(ctx); !ok || id != tenantID {
		return nil, db.ErrNoTenant
	}
	var updated *bookingdb.TherapistReview
	err := s.appointmentStore.WithTenantTx(ctx, func(tx pgx.Tx, _ uuid.UUID) error {
		bound := &Service{queries: bookingdb.New(tx), scoped: true}
		var err error
		updated, err = run(bound, tx)
		return err
	})
	if err != nil {
		return nil, err
	}
	return updated, nil
}

func (s *Service) DeleteTherapist(ctx context.Context, tenantID, therapistID uuid.UUID) error {
	return s.queries.SoftDeleteTherapist(ctx, bookingdb.SoftDeleteTherapistParams{
		TenantID: toPgUUID(tenantID),
		ID:       toPgUUID(therapistID),
	})
}

// ----------------------------------------------------
// Working Hours & Schedule Exceptions
// ----------------------------------------------------

type WorkingHourInput struct {
	DayOfWeek int16
	StartTime string // "09:00:00"
	EndTime   string // "17:00:00"
	IsActive  bool
}

func (s *Service) ListWorkingHours(ctx context.Context, tenantID, therapistID uuid.UUID) ([]bookingdb.TherapistWorkingHour, error) {
	return withCalendar(ctx, s, tenantID, therapistID, false, func(c calendar) ([]bookingdb.TherapistWorkingHour, error) {
		return c.ListWorkingHoursByTherapist(ctx, bookingdb.ListWorkingHoursByTherapistParams{
			TenantID: c.therapist.TenantID, TherapistID: c.therapist.ID,
		})
	})
}

func (s *Service) SetWorkingHours(ctx context.Context, tenantID, therapistID uuid.UUID, items []WorkingHourInput) ([]bookingdb.TherapistWorkingHour, error) {
	hours := make([]bookingdb.CreateWorkingHourParams, 0, len(items))
	for _, item := range items {
		start, end, err := scheduleTimes(item.StartTime, item.EndTime)
		if err != nil || item.DayOfWeek < 0 || item.DayOfWeek > 6 {
			return nil, ErrInvalidWorkingHours
		}
		hours = append(hours, bookingdb.CreateWorkingHourParams{
			TenantID: toPgUUID(tenantID), TherapistID: toPgUUID(therapistID), DayOfWeek: item.DayOfWeek,
			StartTime: start, EndTime: end, IsActive: item.IsActive,
		})
	}
	return withCalendar(ctx, s, tenantID, therapistID, true, func(c calendar) ([]bookingdb.TherapistWorkingHour, error) {
		if err := c.DeleteWorkingHoursByTherapist(ctx, bookingdb.DeleteWorkingHoursByTherapistParams{
			TenantID: c.therapist.TenantID, TherapistID: c.therapist.ID,
		}); err != nil {
			return nil, fmt.Errorf("delete working hours: %w", err)
		}
		results := make([]bookingdb.TherapistWorkingHour, 0, len(hours))
		for _, params := range hours {
			hour, err := c.CreateWorkingHour(ctx, params)
			if err != nil {
				return nil, fmt.Errorf("create working hour: %w", err)
			}
			results = append(results, hour)
		}
		if err := c.invalidateSlots(ctx, pgtype.Timestamptz{}, pgtype.Timestamptz{}); err != nil {
			return nil, err
		}
		return results, nil
	})
}

type ScheduleExceptionInput struct {
	Date          time.Time
	IsUnavailable bool
	StartTime     string // optional
	EndTime       string // optional
	Reason        string
}

func (s *Service) ListScheduleExceptions(ctx context.Context, tenantID, therapistID uuid.UUID) ([]bookingdb.TherapistScheduleException, error) {
	return withCalendar(ctx, s, tenantID, therapistID, false, func(c calendar) ([]bookingdb.TherapistScheduleException, error) {
		return c.ListScheduleExceptionsByTherapist(ctx, bookingdb.ListScheduleExceptionsByTherapistParams{
			TenantID: c.therapist.TenantID, TherapistID: c.therapist.ID,
		})
	})
}

func (s *Service) CreateScheduleException(ctx context.Context, tenantID, therapistID uuid.UUID, in ScheduleExceptionInput) (*bookingdb.TherapistScheduleException, error) {
	var start, end pgtype.Time
	if !in.IsUnavailable || in.StartTime != "" || in.EndTime != "" {
		var err error
		start, end, err = scheduleTimes(in.StartTime, in.EndTime)
		if err != nil {
			return nil, err
		}
	}
	return withCalendar(ctx, s, tenantID, therapistID, true, func(c calendar) (*bookingdb.TherapistScheduleException, error) {
		ex, err := c.CreateScheduleException(ctx, bookingdb.CreateScheduleExceptionParams{
			TenantID: c.therapist.TenantID, TherapistID: c.therapist.ID,
			Date: pgtype.Date{Time: in.Date, Valid: true}, IsUnavailable: in.IsUnavailable,
			StartTime: start, EndTime: end, Reason: in.Reason,
		})
		if err != nil {
			return nil, fmt.Errorf("create schedule exception: %w", err)
		}
		if err := c.invalidateExceptionDay(ctx, ex.Date.Time, s.tehranLoc); err != nil {
			return nil, err
		}
		return &ex, nil
	})
}

func (s *Service) DeleteScheduleException(ctx context.Context, tenantID, therapistID, exceptionID uuid.UUID) error {
	_, err := withCalendar(ctx, s, tenantID, therapistID, true, func(c calendar) (struct{}, error) {
		ex, err := c.GetScheduleExceptionByID(ctx, bookingdb.GetScheduleExceptionByIDParams{
			TenantID: c.therapist.TenantID, ID: toPgUUID(exceptionID),
		})
		if errors.Is(err, pgx.ErrNoRows) || (err == nil && ex.TherapistID != c.therapist.ID) {
			return struct{}{}, ErrExceptionNotFound
		}
		if err != nil {
			return struct{}{}, fmt.Errorf("load schedule exception: %w", err)
		}
		if err := c.DeleteScheduleException(ctx, bookingdb.DeleteScheduleExceptionParams{
			TenantID: c.therapist.TenantID, ID: ex.ID,
		}); err != nil {
			return struct{}{}, fmt.Errorf("delete schedule exception: %w", err)
		}
		return struct{}{}, c.invalidateExceptionDay(ctx, ex.Date.Time, s.tehranLoc)
	})
	return err
}

// ----------------------------------------------------
// Slot Generation & Calendar Query
// ----------------------------------------------------

type GenerateSlotsResult struct {
	GeneratedCount int `json:"generated_count"`
	SkippedCount   int `json:"skipped_count"`
}

func (s *Service) GenerateSlots(ctx context.Context, tenantID, therapistID uuid.UUID, fromDate, toDate time.Time) (*GenerateSlotsResult, error) {
	from := calendarTime(fromDate.In(s.tehranLoc), 0)
	to := calendarTime(toDate.In(s.tehranLoc), 0)
	if to.Before(from) {
		return nil, ErrInvalidDateRange
	}
	if to.After(from.AddDate(0, 0, 29)) {
		return nil, ErrDateRangeTooLarge
	}
	return withCalendar(ctx, s, tenantID, therapistID, true, func(c calendar) (*GenerateSlotsResult, error) {
		if !c.therapist.IsActive {
			return nil, ErrTherapistInactive
		}
		return c.generate(ctx, from, to)
	})
}

func (s *Service) ListAvailableSlots(ctx context.Context, tenantID, therapistID uuid.UUID, fromDate time.Time) ([]bookingdb.AppointmentSlot, error) {
	nowUTC := time.Now().UTC()
	start := fromDate.UTC()
	if start.Before(nowUTC) {
		start = nowUTC
	}
	end := start.AddDate(0, 0, 30)

	return s.queries.ListAvailableSlots(ctx, bookingdb.ListAvailableSlotsParams{
		TenantID:    toPgUUID(tenantID),
		TherapistID: toPgUUID(therapistID),
		StartsAt:    toPgTimestamptz(start),
		StartsAt_2:  toPgTimestamptz(end),
	})
}

func (s *Service) ListSlots(ctx context.Context, tenantID, therapistID uuid.UUID, from, to time.Time) ([]bookingdb.AppointmentSlot, error) {
	return withCalendar(ctx, s, tenantID, therapistID, false, func(c calendar) ([]bookingdb.AppointmentSlot, error) {
		return c.ListSlotsByTherapist(ctx, bookingdb.ListSlotsByTherapistParams{
			TenantID: c.therapist.TenantID, TherapistID: c.therapist.ID,
			StartsAt: toPgTimestamptz(from), EndsAt: toPgTimestamptz(to),
		})
	})
}

// ----------------------------------------------------
// Public Appointments Booking (PSY-2.3)
// ----------------------------------------------------

type CreatePublicAppointmentInput struct {
	TherapistID uuid.UUID
	SlotID      uuid.UUID
	GuestName   string
	GuestPhone  string
	SessionMode string
	Notes       string // Legacy callers can still send this field. It is ignored.
	ClientIP    string
}

type AppointmentResult struct {
	ID              uuid.UUID `json:"id"`
	TherapistID     uuid.UUID `json:"therapist_id"`
	SlotID          uuid.UUID `json:"slot_id"`
	GuestName       string    `json:"guest_name"`
	GuestLookupHash string    `json:"guest_lookup_hash"`
	Status          string    `json:"status"`
	SessionMode     string    `json:"session_mode"`
	ExpiresAt       time.Time `json:"expires_at"`
	StartsAt        time.Time `json:"starts_at"`
	EndsAt          time.Time `json:"ends_at"`
}

func (s *Service) CreatePublicAppointment(ctx context.Context, tenantID uuid.UUID, in CreatePublicAppointmentInput, now time.Time) (*AppointmentResult, error) {
	// Rate limiting check
	if in.ClientIP != "" && s.rateLimiter != nil {
		rateKey := tenantID.String() + ":" + in.ClientIP
		if !s.rateLimiter.Allow(rateKey, now) {
			return nil, ErrRateLimitExceeded
		}
	}

	name := strings.TrimSpace(in.GuestName)
	if name == "" {
		return nil, ErrInvalidGuestName
	}

	phone, err := NormalizePhone(in.GuestPhone)
	if err != nil {
		return nil, err
	}
	mode, err := NormalizeSessionMode(in.SessionMode)
	if err != nil {
		return nil, err
	}
	in.GuestName, in.GuestPhone, in.SessionMode = name, phone, mode

	if s.appointmentStore == nil {
		return s.createPublicAppointment(ctx, tenantID, in, now, nil)
	}
	if id, ok := tenantctx.ID(ctx); !ok || id != tenantID {
		return nil, db.ErrNoTenant
	}
	var result *AppointmentResult
	err = s.appointmentStore.WithTenantTx(ctx, func(tx pgx.Tx, id uuid.UUID) error {
		q := bookingdb.New(tx)
		bound := &Service{queries: q, scoped: true}
		var err error
		result, err = bound.createPublicAppointment(ctx, id, in, now, q.ReserveFutureAppointmentSlot)
		return err
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (s *Service) createPublicAppointment(ctx context.Context, tenantID uuid.UUID, in CreatePublicAppointmentInput, now time.Time,
	reserve func(context.Context, bookingdb.ReserveFutureAppointmentSlotParams) (bookingdb.AppointmentSlot, error),
) (*AppointmentResult, error) {
	// Verify therapist exists and is active
	th, err := s.GetTherapistByID(ctx, tenantID, in.TherapistID)
	if err != nil {
		return nil, ErrTherapistNotFound
	}
	if !th.IsActive {
		return nil, ErrTherapistInactive
	}
	mode, err := NormalizeSessionMode(in.SessionMode)
	if err != nil {
		return nil, err
	}
	if mode == "online" && !th.SupportsOnline {
		return nil, ErrOnlineSessionNotSupported
	}

	if !s.scoped {
		slotMu := s.getSlotLock(in.SlotID)
		slotMu.Lock()
		defer slotMu.Unlock()
	}

	// 1. Lock slot row in database
	slot, err := s.queries.GetAppointmentSlotByIDForUpdate(ctx, bookingdb.GetAppointmentSlotByIDForUpdateParams{
		TenantID: toPgUUID(tenantID),
		ID:       toPgUUID(in.SlotID),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrSlotNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("lock slot: %w", err)
	}
	if fromPgUUID(slot.TherapistID) != in.TherapistID {
		return nil, ErrSlotNotFound
	}

	// 2. Validate slot start time is in the future
	if !slot.StartsAt.Time.After(now) {
		return nil, ErrSlotInThePast
	}

	// 3. Ensure slot is currently available (zero oversell guarantee)
	if slot.Status != "available" {
		return nil, ErrSlotNotAvailable
	}

	lookupHash, err := GenerateLookupHash()
	if err != nil {
		return nil, fmt.Errorf("generate lookup hash: %w", err)
	}

	holdAt := now
	if reserve != nil {
		var held bookingdb.AppointmentSlot
		held, err = reserve(ctx, bookingdb.ReserveFutureAppointmentSlotParams{
			TenantID: toPgUUID(tenantID), ID: slot.ID, TherapistID: slot.TherapistID,
			RequestedAt: toPgTimestamptz(now),
		})
		// The locked slot was available. Its start can still pass while the request waits.
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrSlotInThePast
		}
		if err == nil && held.UpdatedAt.Time.After(holdAt) {
			holdAt = held.UpdatedAt.Time
		}
	} else {
		_, err = s.queries.UpdateSlotStatus(ctx, bookingdb.UpdateSlotStatusParams{
			TenantID: toPgUUID(tenantID), ID: slot.ID, Status: "reserved",
		})
	}
	if err != nil {
		return nil, fmt.Errorf("reserve slot: %w", err)
	}
	if !slot.StartsAt.Time.After(holdAt) {
		return nil, ErrSlotInThePast
	}
	expiresAt := holdAt.Add(2 * time.Hour)
	if expiresAt.After(slot.StartsAt.Time) {
		expiresAt = slot.StartsAt.Time
	}

	// 7. Insert appointment record
	app, err := s.queries.CreateAppointment(ctx, bookingdb.CreateAppointmentParams{
		TenantID:        toPgUUID(tenantID),
		TherapistID:     toPgUUID(in.TherapistID),
		SlotID:          toPgUUID(in.SlotID),
		Status:          "pending",
		GuestName:       in.GuestName,
		GuestPhone:      in.GuestPhone,
		GuestLookupHash: lookupHash,
		Notes:           "",
		ExpiresAt:       toPgTimestamptz(expiresAt),
		SessionMode:     mode,
	})
	if err != nil {
		if s.scoped {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "appointments_active_slot_uq" {
				return nil, ErrSlotNotAvailable
			}
			return nil, fmt.Errorf("create appointment: %w", err)
		}
		_, releaseErr := s.queries.UpdateSlotStatus(ctx, bookingdb.UpdateSlotStatusParams{
			TenantID: toPgUUID(tenantID),
			ID:       toPgUUID(in.SlotID),
			Status:   "available",
		})
		return nil, fmt.Errorf("create appointment: %w", errors.Join(err, releaseErr))
	}

	// 8. Record audit status history
	_, err = s.queries.CreateAppointmentStatusHistory(ctx, bookingdb.CreateAppointmentStatusHistoryParams{
		TenantID:      toPgUUID(tenantID),
		AppointmentID: app.ID,
		FromStatus:    pgtype.Text{Valid: false},
		ToStatus:      "pending",
		Action:        "created",
		ActorType:     "guest",
		ActorID:       pgtype.UUID{Valid: false},
		Reason:        "ثبت درخواست نوبت توسط مراجع",
		Metadata:      []byte("{}"),
	})

	if err != nil {
		return nil, fmt.Errorf("record appointment creation: %w", err)
	}
	return &AppointmentResult{
		ID:              fromPgUUID(app.ID),
		TherapistID:     in.TherapistID,
		SlotID:          in.SlotID,
		GuestName:       app.GuestName,
		GuestLookupHash: app.GuestLookupHash,
		Status:          app.Status,
		SessionMode:     app.SessionMode,
		ExpiresAt:       app.ExpiresAt.Time,
		StartsAt:        slot.StartsAt.Time,
		EndsAt:          slot.EndsAt.Time,
	}, nil
}

func (s *Service) publicAppointment(ctx context.Context, tenantID, appointmentID uuid.UUID) (bookingdb.Appointment, error) {
	params := bookingdb.GetAppointmentByIDParams{TenantID: toPgUUID(tenantID), ID: toPgUUID(appointmentID)}
	var app bookingdb.Appointment
	var err error
	if s.scoped {
		app, err = s.queries.GetAppointmentByIDForUpdate(ctx, bookingdb.GetAppointmentByIDForUpdateParams(params))
	} else {
		app, err = s.queries.GetAppointmentByID(ctx, params)
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return app, ErrAppointmentNotFound
	}
	return app, err
}

func (s *Service) GetPublicAppointmentStatus(ctx context.Context, tenantID, appointmentID uuid.UUID, lookupHash string, now time.Time) (*AppointmentResult, error) {
	if s.appointmentStore != nil {
		return s.guestAppointmentTransition(ctx, tenantID, appointmentID, lookupHash, false, "", now)
	}
	app, err := s.publicAppointment(ctx, tenantID, appointmentID)
	if err != nil {
		return nil, err
	}

	if app.GuestLookupHash != lookupHash {
		return nil, ErrAppointmentNotFound
	}

	slotID := fromPgUUID(app.SlotID)

	// If pending and expired, transition status and release slot
	if app.Status == "pending" && (now.After(app.ExpiresAt.Time) || now.Equal(app.ExpiresAt.Time)) {
		slotMu := s.getSlotLock(slotID)
		slotMu.Lock()
		defer slotMu.Unlock()

		updatedApp, err := s.queries.UpdateAppointmentStatus(ctx, bookingdb.UpdateAppointmentStatusParams{
			TenantID: toPgUUID(tenantID),
			ID:       app.ID,
			Status:   "expired",
		})
		if err != nil {
			return nil, fmt.Errorf("expire appointment: %w", err)
		}
		app = updatedApp

		_, err = s.queries.UpdateSlotStatus(ctx, bookingdb.UpdateSlotStatusParams{
			TenantID: toPgUUID(tenantID),
			ID:       app.SlotID,
			Status:   "available",
		})

		if err != nil {
			return nil, fmt.Errorf("release expired slot: %w", err)
		}
		_, err = s.queries.CreateAppointmentStatusHistory(ctx, bookingdb.CreateAppointmentStatusHistoryParams{
			TenantID:      toPgUUID(tenantID),
			AppointmentID: app.ID,
			FromStatus:    pgtype.Text{String: "pending", Valid: true},
			ToStatus:      "expired",
			Action:        "expired",
			ActorType:     "system",
			ActorID:       pgtype.UUID{Valid: false},
			Reason:        "انقضای مهلت ۲ ساعته تأیید نوبت",
			Metadata:      []byte("{}"),
		})

		if err != nil {
			return nil, fmt.Errorf("record appointment expiration: %w", err)
		}
	}

	slot, err := s.queries.GetAppointmentSlotByID(ctx, bookingdb.GetAppointmentSlotByIDParams{
		TenantID: toPgUUID(tenantID),
		ID:       app.SlotID,
	})
	if err != nil {
		return nil, fmt.Errorf("get slot: %w", err)
	}

	return &AppointmentResult{
		ID:              fromPgUUID(app.ID),
		TherapistID:     fromPgUUID(app.TherapistID),
		SlotID:          slotID,
		GuestName:       app.GuestName,
		GuestLookupHash: app.GuestLookupHash,
		Status:          app.Status,
		SessionMode:     app.SessionMode,
		ExpiresAt:       app.ExpiresAt.Time,
		StartsAt:        slot.StartsAt.Time,
		EndsAt:          slot.EndsAt.Time,
	}, nil
}

func (s *Service) CancelPublicAppointment(ctx context.Context, tenantID, appointmentID uuid.UUID, lookupHash, reason string, now time.Time) (*AppointmentResult, error) {
	if reason == "" {
		reason = "لغو نوبت توسط مراجع"
	}
	if s.appointmentStore != nil {
		return s.guestAppointmentTransition(ctx, tenantID, appointmentID, lookupHash, true, reason, now)
	}
	app, err := s.publicAppointment(ctx, tenantID, appointmentID)
	if err != nil {
		return nil, err
	}

	if app.GuestLookupHash != lookupHash {
		return nil, ErrAppointmentNotFound
	}

	if app.Status != "pending" && app.Status != "confirmed" {
		return nil, ErrCannotCancel
	}

	slotID := fromPgUUID(app.SlotID)
	slotMu := s.getSlotLock(slotID)
	slotMu.Lock()
	defer slotMu.Unlock()

	slot, err := s.queries.GetAppointmentSlotByIDForUpdate(ctx, bookingdb.GetAppointmentSlotByIDForUpdateParams{
		TenantID: toPgUUID(tenantID),
		ID:       app.SlotID,
	})
	if err != nil {
		return nil, ErrSlotNotFound
	}

	// Cancellation allowed only before session start time
	if !slot.StartsAt.Time.After(now) {
		return nil, ErrCannotCancelPastSlot
	}

	updatedApp, err := s.queries.UpdateAppointmentStatus(ctx, bookingdb.UpdateAppointmentStatusParams{
		TenantID:           toPgUUID(tenantID),
		ID:                 app.ID,
		Status:             "cancelled",
		CancellationReason: reason,
	})
	if err != nil {
		return nil, fmt.Errorf("cancel appointment: %w", err)
	}

	// Release slot back to available
	_, err = s.queries.UpdateSlotStatus(ctx, bookingdb.UpdateSlotStatusParams{
		TenantID: toPgUUID(tenantID),
		ID:       app.SlotID,
		Status:   "available",
	})
	if err != nil {
		return nil, fmt.Errorf("release slot: %w", err)
	}

	// Record audit history
	_, err = s.queries.CreateAppointmentStatusHistory(ctx, bookingdb.CreateAppointmentStatusHistoryParams{
		TenantID:      toPgUUID(tenantID),
		AppointmentID: app.ID,
		FromStatus:    pgtype.Text{String: app.Status, Valid: true},
		ToStatus:      "cancelled",
		Action:        "cancelled",
		ActorType:     "guest",
		ActorID:       pgtype.UUID{Valid: false},
		Reason:        reason,
		Metadata:      []byte("{}"),
	})

	if err != nil {
		return nil, fmt.Errorf("record appointment cancellation: %w", err)
	}

	return &AppointmentResult{
		ID:              fromPgUUID(updatedApp.ID),
		TherapistID:     fromPgUUID(updatedApp.TherapistID),
		SlotID:          slotID,
		GuestName:       updatedApp.GuestName,
		GuestLookupHash: updatedApp.GuestLookupHash,
		Status:          updatedApp.Status,
		SessionMode:     updatedApp.SessionMode,
		ExpiresAt:       updatedApp.ExpiresAt.Time,
		StartsAt:        slot.StartsAt.Time,
		EndsAt:          slot.EndsAt.Time,
	}, nil
}

func (s *Service) ExpirePendingAppointments(ctx context.Context, tenantID uuid.UUID, now time.Time) (int, error) {
	if s.appointmentStore != nil {
		return s.expireTenantAppointments(ctx, tenantID, now)
	}
	expiredList, err := s.queries.ListExpiredPendingAppointments(ctx, bookingdb.ListExpiredPendingAppointmentsParams{
		TenantID:  toPgUUID(tenantID),
		ExpiresAt: toPgTimestamptz(now),
	})
	if err != nil {
		return 0, err
	}

	count := 0
	for _, app := range expiredList {
		slotID := fromPgUUID(app.SlotID)
		slotMu := s.getSlotLock(slotID)
		slotMu.Lock()

		_, err := s.queries.UpdateAppointmentStatus(ctx, bookingdb.UpdateAppointmentStatusParams{
			TenantID: toPgUUID(tenantID),
			ID:       app.ID,
			Status:   "expired",
		})
		if err == nil {
			_, _ = s.queries.UpdateSlotStatus(ctx, bookingdb.UpdateSlotStatusParams{
				TenantID: toPgUUID(tenantID),
				ID:       app.SlotID,
				Status:   "available",
			})

			_, err = s.queries.CreateAppointmentStatusHistory(ctx, bookingdb.CreateAppointmentStatusHistoryParams{
				TenantID:      toPgUUID(tenantID),
				AppointmentID: app.ID,
				FromStatus:    pgtype.Text{String: "pending", Valid: true},
				ToStatus:      "expired",
				Action:        "expired",
				ActorType:     "system",
				ActorID:       pgtype.UUID{Valid: false},
				Reason:        "انقضای مهلت ۲ ساعته توسط Worker",
				Metadata:      []byte("{}"),
			})
			count++
		}

		slotMu.Unlock()
	}

	return count, nil
}

// ----------------------------------------------------
// Admin Appointments Management (PSY-2.4)
// ----------------------------------------------------

type AdminAppointmentDetail struct {
	ID                 uuid.UUID  `json:"id"`
	TherapistID        uuid.UUID  `json:"therapist_id"`
	TherapistName      string     `json:"therapist_name"`
	SlotID             uuid.UUID  `json:"slot_id"`
	StartsAt           time.Time  `json:"starts_at"`
	EndsAt             time.Time  `json:"ends_at"`
	GuestName          string     `json:"guest_name"`
	GuestPhone         string     `json:"guest_phone"`
	Notes              string     `json:"notes"`
	Status             string     `json:"status"`
	SessionMode        string     `json:"session_mode"`
	ExpiresAt          time.Time  `json:"expires_at"`
	ConfirmedAt        *time.Time `json:"confirmed_at,omitempty"`
	CancelledAt        *time.Time `json:"cancelled_at,omitempty"`
	CancellationReason string     `json:"cancellation_reason,omitempty"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
}

type AdminAppointmentListItem struct {
	ID            uuid.UUID `json:"id"`
	TherapistID   uuid.UUID `json:"therapist_id"`
	TherapistName string    `json:"therapist_name"`
	SlotID        uuid.UUID `json:"slot_id"`
	StartsAt      time.Time `json:"starts_at"`
	EndsAt        time.Time `json:"ends_at"`
	GuestName     string    `json:"guest_name"`
	GuestPhone    string    `json:"guest_phone"`
	Status        string    `json:"status"`
	SessionMode   string    `json:"session_mode"`
	CreatedAt     time.Time `json:"created_at"`
}

func (s *Service) GetTherapistByUserID(ctx context.Context, tenantID, userID uuid.UUID) (*bookingdb.Therapist, error) {
	th, err := s.queries.GetTherapistByUserID(ctx, bookingdb.GetTherapistByUserIDParams{
		TenantID: toPgUUID(tenantID),
		UserID:   toPgUUID(userID),
	})
	if err != nil {
		return nil, ErrTherapistNotFound
	}
	return &th, nil
}

func (s *Service) checkTherapistRoleAccess(ctx context.Context, tenantID uuid.UUID, callerRole string, callerUserID uuid.UUID, targetTherapistID uuid.UUID) error {
	if callerRole == "therapist" {
		ownTh, err := s.GetTherapistByUserID(ctx, tenantID, callerUserID)
		if err != nil || fromPgUUID(ownTh.ID) != targetTherapistID {
			return ErrUnauthorizedTherapist
		}
	}
	return nil
}

func (s *Service) ListAdminAppointments(ctx context.Context, tenantID uuid.UUID, callerRole string, callerUserID uuid.UUID, filterTherapistID *uuid.UUID, filterStatus string) ([]AdminAppointmentListItem, error) {
	var targetTherapistID pgtype.UUID

	if callerRole == "therapist" {
		ownTh, err := s.GetTherapistByUserID(ctx, tenantID, callerUserID)
		if err != nil {
			return nil, ErrUnauthorizedTherapist
		}
		ownID := fromPgUUID(ownTh.ID)
		if filterTherapistID != nil && *filterTherapistID != ownID {
			return nil, ErrUnauthorizedTherapist
		}
		targetTherapistID = toPgUUID(ownID)
	} else if filterTherapistID != nil {
		targetTherapistID = toPgUUID(*filterTherapistID)
	}

	var statusParam pgtype.Text
	if filterStatus != "" {
		statusParam = pgtype.Text{String: filterStatus, Valid: true}
	}

	rows, err := s.queries.ListAdminAppointments(ctx, bookingdb.ListAdminAppointmentsParams{
		TenantID:    toPgUUID(tenantID),
		TherapistID: targetTherapistID,
		Status:      statusParam,
	})
	if err != nil {
		return nil, err
	}

	res := make([]AdminAppointmentListItem, 0, len(rows))
	for _, r := range rows {
		res = append(res, AdminAppointmentListItem{
			ID:            fromPgUUID(r.ID),
			TherapistID:   fromPgUUID(r.TherapistID),
			TherapistName: r.TherapistName,
			SlotID:        fromPgUUID(r.SlotID),
			StartsAt:      r.StartsAt.Time,
			EndsAt:        r.EndsAt.Time,
			GuestName:     r.GuestName,
			GuestPhone:    r.GuestPhone,
			Status:        r.Status,
			SessionMode:   r.SessionMode,
			CreatedAt:     r.CreatedAt.Time,
		})
	}
	return res, nil
}

func (s *Service) GetAdminAppointment(ctx context.Context, tenantID, appointmentID uuid.UUID, callerRole string, callerUserID uuid.UUID) (*AdminAppointmentDetail, error) {
	row, err := s.queries.GetAppointmentDetail(ctx, bookingdb.GetAppointmentDetailParams{
		TenantID: toPgUUID(tenantID),
		ID:       toPgUUID(appointmentID),
	})
	if err != nil {
		return nil, ErrAppointmentNotFound
	}

	therapistID := fromPgUUID(row.TherapistID)
	if err := s.checkTherapistRoleAccess(ctx, tenantID, callerRole, callerUserID, therapistID); err != nil {
		return nil, err
	}

	var confirmedAt, cancelledAt *time.Time
	if row.ConfirmedAt.Valid {
		t := row.ConfirmedAt.Time
		confirmedAt = &t
	}
	if row.CancelledAt.Valid {
		t := row.CancelledAt.Time
		cancelledAt = &t
	}

	return &AdminAppointmentDetail{
		ID:                 fromPgUUID(row.ID),
		TherapistID:        therapistID,
		TherapistName:      row.TherapistName,
		SlotID:             fromPgUUID(row.SlotID),
		StartsAt:           row.StartsAt.Time,
		EndsAt:             row.EndsAt.Time,
		GuestName:          row.GuestName,
		GuestPhone:         row.GuestPhone,
		Notes:              row.Notes,
		Status:             row.Status,
		SessionMode:        row.SessionMode,
		ExpiresAt:          row.ExpiresAt.Time,
		ConfirmedAt:        confirmedAt,
		CancelledAt:        cancelledAt,
		CancellationReason: row.CancellationReason,
		CreatedAt:          row.CreatedAt.Time,
		UpdatedAt:          row.UpdatedAt.Time,
	}, nil
}

func (s *Service) ConfirmAdminAppointment(ctx context.Context, tenantID, appointmentID uuid.UUID, callerRole string, callerUserID uuid.UUID, now time.Time) (*AdminAppointmentDetail, error) {
	const reason = "تأیید نوبت پس از هماهنگی تلفنی توسط پرسنل کلینیک"
	if s.appointmentStore != nil {
		return s.staffAppointmentTransition(ctx, tenantID, appointmentID, callerRole, callerUserID, "confirmed", reason, now)
	}
	detail, err := s.GetAdminAppointment(ctx, tenantID, appointmentID, callerRole, callerUserID)
	if err != nil {
		return nil, err
	}

	if detail.Status != "pending" {
		return nil, ErrCannotConfirm
	}

	if now.After(detail.ExpiresAt) || now.Equal(detail.ExpiresAt) {
		return nil, ErrConfirmDeadline
	}

	if !detail.StartsAt.After(now) {
		return nil, ErrConfirmDeadline
	}

	slotMu := s.getSlotLock(detail.SlotID)
	slotMu.Lock()
	defer slotMu.Unlock()

	slot, err := s.queries.GetAppointmentSlotByIDForUpdate(ctx, bookingdb.GetAppointmentSlotByIDForUpdateParams{
		TenantID: toPgUUID(tenantID),
		ID:       toPgUUID(detail.SlotID),
	})
	if err != nil {
		return nil, ErrSlotNotFound
	}
	if slot.Status != "reserved" {
		return nil, ErrSlotNotAvailable
	}

	// Update slot to booked
	_, err = s.queries.UpdateSlotStatus(ctx, bookingdb.UpdateSlotStatusParams{
		TenantID: toPgUUID(tenantID),
		ID:       slot.ID,
		Status:   "booked",
	})
	if err != nil {
		return nil, fmt.Errorf("update slot to booked: %w", err)
	}

	// Update appointment to confirmed
	_, err = s.queries.UpdateAppointmentStatus(ctx, bookingdb.UpdateAppointmentStatusParams{
		TenantID: toPgUUID(tenantID),
		ID:       toPgUUID(appointmentID),
		Status:   "confirmed",
	})
	if err != nil {
		return nil, fmt.Errorf("confirm appointment: %w", err)
	}

	// Record audit history
	_, err = s.queries.CreateAppointmentStatusHistory(ctx, bookingdb.CreateAppointmentStatusHistoryParams{
		TenantID:      toPgUUID(tenantID),
		AppointmentID: toPgUUID(appointmentID),
		FromStatus:    pgtype.Text{String: "pending", Valid: true},
		ToStatus:      "confirmed",
		Action:        "confirmed",
		ActorType:     "staff",
		ActorID:       toPgUUID(callerUserID),
		Reason:        reason,
		Metadata:      []byte("{}"),
	})
	if err != nil {
		return nil, fmt.Errorf("record appointment confirmation: %w", err)
	}

	return s.GetAdminAppointment(ctx, tenantID, appointmentID, callerRole, callerUserID)
}

func (s *Service) CancelAdminAppointment(ctx context.Context, tenantID, appointmentID uuid.UUID, callerRole string, callerUserID uuid.UUID, reason string, now time.Time) (*AdminAppointmentDetail, error) {
	if reason == "" {
		reason = "لغو نوبت توسط پرسنل کلینیک"
	}
	if s.appointmentStore != nil {
		return s.staffAppointmentTransition(ctx, tenantID, appointmentID, callerRole, callerUserID, "cancelled", reason, now)
	}
	detail, err := s.GetAdminAppointment(ctx, tenantID, appointmentID, callerRole, callerUserID)
	if err != nil {
		return nil, err
	}

	if detail.Status != "pending" && detail.Status != "confirmed" {
		return nil, ErrCannotCancel
	}

	slotMu := s.getSlotLock(detail.SlotID)
	slotMu.Lock()
	defer slotMu.Unlock()

	slot, err := s.queries.GetAppointmentSlotByIDForUpdate(ctx, bookingdb.GetAppointmentSlotByIDForUpdateParams{
		TenantID: toPgUUID(tenantID),
		ID:       toPgUUID(detail.SlotID),
	})
	if err != nil {
		return nil, ErrSlotNotFound
	}

	if !slot.StartsAt.Time.After(now) {
		return nil, ErrCannotCancelPastSlot
	}

	// Update appointment status to cancelled
	_, err = s.queries.UpdateAppointmentStatus(ctx, bookingdb.UpdateAppointmentStatusParams{
		TenantID:           toPgUUID(tenantID),
		ID:                 toPgUUID(appointmentID),
		Status:             "cancelled",
		CancellationReason: reason,
	})
	if err != nil {
		return nil, fmt.Errorf("cancel appointment: %w", err)
	}

	// Release slot back to available
	_, err = s.queries.UpdateSlotStatus(ctx, bookingdb.UpdateSlotStatusParams{
		TenantID: toPgUUID(tenantID),
		ID:       slot.ID,
		Status:   "available",
	})
	if err != nil {
		return nil, fmt.Errorf("release slot: %w", err)
	}

	// Record audit history
	_, err = s.queries.CreateAppointmentStatusHistory(ctx, bookingdb.CreateAppointmentStatusHistoryParams{
		TenantID:      toPgUUID(tenantID),
		AppointmentID: toPgUUID(appointmentID),
		FromStatus:    pgtype.Text{String: detail.Status, Valid: true},
		ToStatus:      "cancelled",
		Action:        "cancelled",
		ActorType:     "staff",
		ActorID:       toPgUUID(callerUserID),
		Reason:        reason,
		Metadata:      []byte("{}"),
	})
	if err != nil {
		return nil, fmt.Errorf("record appointment cancellation: %w", err)
	}

	return s.GetAdminAppointment(ctx, tenantID, appointmentID, callerRole, callerUserID)
}

func (s *Service) RescheduleAdminAppointment(ctx context.Context, tenantID, appointmentID, newSlotID uuid.UUID, callerRole string, callerUserID uuid.UUID, reason string, now time.Time) (*AdminAppointmentDetail, error) {
	if s.appointmentStore != nil {
		return s.rescheduleAppointment(ctx, tenantID, appointmentID, newSlotID, callerRole, callerUserID, reason, now)
	}

	detail, err := s.GetAdminAppointment(ctx, tenantID, appointmentID, callerRole, callerUserID)
	if err != nil {
		return nil, err
	}

	if detail.Status != "confirmed" && detail.Status != "pending" {
		return nil, ErrCannotReschedule
	}

	if detail.SlotID == newSlotID {
		return nil, ErrSameRescheduleSlot
	}

	// Strict Lock Ordering: lock slots in deterministic UUID order to prevent deadlocks
	firstID, secondID := detail.SlotID, newSlotID
	if bytes.Compare(firstID[:], secondID[:]) > 0 {
		firstID, secondID = secondID, firstID
	}
	mu1 := s.getSlotLock(firstID)
	mu1.Lock()
	defer mu1.Unlock()

	mu2 := s.getSlotLock(secondID)
	mu2.Lock()
	defer mu2.Unlock()

	// 1. Fetch old slot
	oldSlot, err := s.queries.GetAppointmentSlotByIDForUpdate(ctx, bookingdb.GetAppointmentSlotByIDForUpdateParams{
		TenantID: toPgUUID(tenantID),
		ID:       toPgUUID(detail.SlotID),
	})
	if err != nil {
		return nil, ErrSlotNotFound
	}

	// 2. Fetch new slot
	newSlot, err := s.queries.GetAppointmentSlotByIDForUpdate(ctx, bookingdb.GetAppointmentSlotByIDForUpdateParams{
		TenantID: toPgUUID(tenantID),
		ID:       toPgUUID(newSlotID),
	})
	if err != nil {
		return nil, ErrSlotNotFound
	}

	// Verify new slot belongs to the same therapist
	if fromPgUUID(newSlot.TherapistID) != detail.TherapistID {
		return nil, ErrRescheduleTherapist
	}

	// Verify new slot is in the future
	if !newSlot.StartsAt.Time.After(now) {
		return nil, ErrSlotInThePast
	}

	// Verify new slot is available (Zero-Oversell / Preemption protection)
	// If new slot is full, the previous appointment remains completely intact!
	if newSlot.Status != "available" {
		return nil, ErrSlotNotAvailable
	}

	// 3. Atomically switch slots
	// Mark new slot as booked
	_, err = s.queries.UpdateSlotStatus(ctx, bookingdb.UpdateSlotStatusParams{
		TenantID: toPgUUID(tenantID),
		ID:       toPgUUID(newSlotID),
		Status:   "booked",
	})
	if err != nil {
		return nil, fmt.Errorf("reserve new slot: %w", err)
	}

	// Release previous slot to available
	_, err = s.queries.UpdateSlotStatus(ctx, bookingdb.UpdateSlotStatusParams{
		TenantID: toPgUUID(tenantID),
		ID:       oldSlot.ID,
		Status:   "available",
	})
	if err != nil {
		// Rollback new slot
		_, releaseErr := s.queries.UpdateSlotStatus(ctx, bookingdb.UpdateSlotStatusParams{
			TenantID: toPgUUID(tenantID),
			ID:       toPgUUID(newSlotID),
			Status:   "available",
		})
		return nil, fmt.Errorf("release old slot: %w", errors.Join(err, releaseErr))
	}

	// Update appointment slot_id
	_, err = s.queries.UpdateAppointmentSlot(ctx, bookingdb.UpdateAppointmentSlotParams{
		TenantID: toPgUUID(tenantID),
		ID:       toPgUUID(appointmentID),
		SlotID:   toPgUUID(newSlotID),
	})
	if err != nil {
		return nil, fmt.Errorf("update appointment slot: %w", err)
	}

	// Ensure appointment is marked confirmed
	if detail.Status == "pending" {
		if _, err := s.queries.UpdateAppointmentStatus(ctx, bookingdb.UpdateAppointmentStatusParams{
			TenantID: toPgUUID(tenantID),
			ID:       toPgUUID(appointmentID),
			Status:   "confirmed",
		}); err != nil {
			return nil, fmt.Errorf("confirm moved appointment: %w", err)
		}
	}

	if err := s.recordReschedule(ctx, toPgUUID(tenantID), toPgUUID(appointmentID), oldSlot.ID, newSlot.ID,
		toPgUUID(callerUserID), detail.Status, reason); err != nil {
		return nil, err
	}

	return s.GetAdminAppointment(ctx, tenantID, appointmentID, callerRole, callerUserID)
}

func (s *Service) GetAdminAppointmentHistory(ctx context.Context, tenantID, appointmentID uuid.UUID, callerRole string, callerUserID uuid.UUID) ([]bookingdb.AppointmentStatusHistory, error) {
	_, err := s.GetAdminAppointment(ctx, tenantID, appointmentID, callerRole, callerUserID)
	if err != nil {
		return nil, err
	}

	return s.queries.ListAppointmentHistory(ctx, bookingdb.ListAppointmentHistoryParams{
		TenantID:      toPgUUID(tenantID),
		AppointmentID: toPgUUID(appointmentID),
	})
}
