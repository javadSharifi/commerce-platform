package workshops

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"psychology/api/internal/education"
	"psychology/api/internal/platform/db"
	"psychology/api/internal/platform/tenantctx"
	"regexp"
	"strings"
	"sync"
	"time"

	"psychology/api/internal/workshops/workshopsdb"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

var (
	ErrWorkshopNotFound                = errors.New("workshops: workshop not found")
	ErrWorkshopNotPublished            = errors.New("workshops: workshop is not open for registration")
	ErrRegistrationDeadlinePassed      = errors.New("workshops: registration deadline has passed")
	ErrCapacityFull                    = errors.New("workshops: workshop capacity is full (0 seats available)")
	ErrDuplicateActiveRegistration     = errors.New("workshops: active registration already exists for this phone number")
	ErrCannotReduceCapacityBelowActive = errors.New("workshops: cannot reduce capacity below currently booked seats")
	ErrInvalidDates                    = errors.New("workshops: ends_at must be after starts_at and registration_deadline <= starts_at")
	ErrRegistrationNotFound            = errors.New("workshops: registration not found")
	ErrCannotModifyActiveWorkshop      = errors.New("workshops: cannot change price or schedule after registrations exist")
	ErrInvalidPhone                    = errors.New("workshops: invalid Iranian phone format (must be 09XXXXXXXXX)")
)

var phoneRegex = regexp.MustCompile(`^09[0-9]{9}$`)

// NormalizePhone normalizes Iranian phone numbers to standard 11-digit format: 09XXXXXXXXX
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

func HashLookupToken(token string) string {
	h := sha256.Sum256([]byte(token))
	return hex.EncodeToString(h[:])
}

type Querier interface {
	CreateWorkshop(ctx context.Context, arg workshopsdb.CreateWorkshopParams) (workshopsdb.Workshop, error)
	GetWorkshopByID(ctx context.Context, arg workshopsdb.GetWorkshopByIDParams) (workshopsdb.Workshop, error)
	GetWorkshopByIDForUpdate(ctx context.Context, arg workshopsdb.GetWorkshopByIDForUpdateParams) (workshopsdb.Workshop, error)
	GetWorkshopBySlug(ctx context.Context, arg workshopsdb.GetWorkshopBySlugParams) (workshopsdb.Workshop, error)
	ListWorkshops(ctx context.Context, arg workshopsdb.ListWorkshopsParams) ([]workshopsdb.Workshop, error)
	ListPublishedWorkshops(ctx context.Context, tenantID pgtype.UUID) ([]workshopsdb.Workshop, error)
	UpdateWorkshop(ctx context.Context, arg workshopsdb.UpdateWorkshopParams) (workshopsdb.Workshop, error)
	UpdateWorkshopStatus(ctx context.Context, arg workshopsdb.UpdateWorkshopStatusParams) (workshopsdb.Workshop, error)
	UpdateWorkshopCapacity(ctx context.Context, arg workshopsdb.UpdateWorkshopCapacityParams) (workshopsdb.Workshop, error)
	CountActiveRegistrations(ctx context.Context, arg workshopsdb.CountActiveRegistrationsParams) (int64, error)
	CountConfirmedRegistrations(ctx context.Context, arg workshopsdb.CountConfirmedRegistrationsParams) (int64, error)
	CreateRegistration(ctx context.Context, arg workshopsdb.CreateRegistrationParams) (workshopsdb.WorkshopRegistration, error)
	GetRegistrationByID(ctx context.Context, arg workshopsdb.GetRegistrationByIDParams) (workshopsdb.WorkshopRegistration, error)
	GetRegistrationByIDForUpdate(ctx context.Context, arg workshopsdb.GetRegistrationByIDForUpdateParams) (workshopsdb.WorkshopRegistration, error)
	GetRegistrationByPurchaseID(ctx context.Context, arg workshopsdb.GetRegistrationByPurchaseIDParams) (workshopsdb.WorkshopRegistration, error)
	GetRegistrationByPurchaseIDForUpdate(ctx context.Context, arg workshopsdb.GetRegistrationByPurchaseIDForUpdateParams) (workshopsdb.WorkshopRegistration, error)
	GetRegistrationByLookupHash(ctx context.Context, arg workshopsdb.GetRegistrationByLookupHashParams) (workshopsdb.WorkshopRegistration, error)
	GetActiveRegistrationByPhone(ctx context.Context, arg workshopsdb.GetActiveRegistrationByPhoneParams) (workshopsdb.WorkshopRegistration, error)
	ListRegistrationsByWorkshop(ctx context.Context, arg workshopsdb.ListRegistrationsByWorkshopParams) ([]workshopsdb.WorkshopRegistration, error)
	UpdateRegistrationStatus(ctx context.Context, arg workshopsdb.UpdateRegistrationStatusParams) (workshopsdb.WorkshopRegistration, error)
	ExpirePendingRegistrations(ctx context.Context) (int64, error)
}

type Service struct {
	paidRegistrationDisabled bool
	paidTenantCheck          func(ctx context.Context, tenantID uuid.UUID) bool
	catalogStore             *db.Store
	queries                  Querier
	wsLocks                  sync.Map
}

func (s *Service) getWorkshopLock(id uuid.UUID) *sync.Mutex {
	val, _ := s.wsLocks.LoadOrStore(id, &sync.Mutex{})
	return val.(*sync.Mutex)
}

func NewService(q Querier) *Service {
	return &Service{queries: q}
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
	return pgtype.Timestamptz{Time: t, Valid: !t.IsZero()}
}

type CreateWorkshopParams struct {
	Topic                string
	Title                string
	Slug                 string
	Description          string
	InstructorName       string
	StartsAt             time.Time
	EndsAt               time.Time
	Location             string
	RegistrationDeadline time.Time
	Capacity             int
	PriceRials           int64
}

type Workshop struct {
	Topic                string
	ID                   uuid.UUID
	TenantID             uuid.UUID
	Title                string
	Slug                 string
	Description          string
	InstructorName       string
	StartsAt             time.Time
	EndsAt               time.Time
	Location             string
	RegistrationDeadline time.Time
	Capacity             int
	PriceRials           int64
	Status               string
	CreatedAt            time.Time
	UpdatedAt            time.Time
}

type WorkshopDetail struct {
	Workshop
	ActiveRegistrations int64
	RemainingCapacity   int64
	IsRegistrationOpen  bool
}

type PublicWorkshopItem struct {
	Topic              string    `json:"topic,omitempty"`
	ID                 uuid.UUID `json:"id"`
	Title              string    `json:"title"`
	Slug               string    `json:"slug"`
	InstructorName     string    `json:"instructor_name"`
	StartsAt           time.Time `json:"starts_at"`
	EndsAt             time.Time `json:"ends_at"`
	Location           string    `json:"location"`
	PriceRials         int64     `json:"price_rials"`
	RemainingCapacity  int64     `json:"remaining_capacity"`
	IsRegistrationOpen bool      `json:"is_registration_open"`
}

type PublicWorkshopDetail struct {
	PublicWorkshopItem
	Description          string    `json:"description"`
	RegistrationDeadline time.Time `json:"registration_deadline"`
}

type AdminWorkshopItem struct {
	Topic          string    `json:"topic,omitempty"`
	ID             uuid.UUID `json:"id"`
	Title          string    `json:"title"`
	Slug           string    `json:"slug"`
	InstructorName string    `json:"instructor_name"`
	StartsAt       time.Time `json:"starts_at"`
	EndsAt         time.Time `json:"ends_at"`
	Capacity       int       `json:"capacity"`
	ConfirmedCount int64     `json:"confirmed_count"`
	PendingCount   int64     `json:"pending_count"`
	PriceRials     int64     `json:"price_rials"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
}

type AdminWorkshopDetail struct {
	AdminWorkshopItem
	Description          string    `json:"description"`
	Location             string    `json:"location"`
	RegistrationDeadline time.Time `json:"registration_deadline"`
	UpdatedAt            time.Time `json:"updated_at"`
}

type UpdateWorkshopParams struct {
	Topic                *string
	Title                *string
	Slug                 *string
	Description          *string
	InstructorName       *string
	StartsAt             *time.Time
	EndsAt               *time.Time
	Location             *string
	RegistrationDeadline *time.Time
	Capacity             *int
	PriceRials           *int64
}

type RegistrationResult struct {
	RegistrationID uuid.UUID  `json:"registration_id"`
	WorkshopID     uuid.UUID  `json:"workshop_id"`
	Status         string     `json:"status"`
	ExpiresAt      *time.Time `json:"expires_at,omitempty"`
	LookupToken    string     `json:"lookup_token"`
	IsFree         bool       `json:"is_free"`
}

type RegistrationStatusResponse struct {
	RegistrationID uuid.UUID  `json:"registration_id"`
	WorkshopID     uuid.UUID  `json:"workshop_id"`
	WorkshopTitle  string     `json:"workshop_title"`
	GuestName      string     `json:"guest_name"`
	Status         string     `json:"status"`
	ExpiresAt      *time.Time `json:"expires_at,omitempty"`
}

type AdminRegistrationItem struct {
	ID         uuid.UUID  `json:"id"`
	GuestName  string     `json:"guest_name"`
	GuestPhone string     `json:"guest_phone"`
	Status     string     `json:"status"`
	PurchaseID *uuid.UUID `json:"purchase_id,omitempty"`
	ExpiresAt  *time.Time `json:"expires_at,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
}

func (s *Service) CreateWorkshop(ctx context.Context, tenantID uuid.UUID, p CreateWorkshopParams) (*Workshop, error) {
	if s.catalogStore == nil {
		return s.createWorkshop(ctx, s.queries, tenantID, p)
	}
	return education.WriteCatalog(ctx, s.catalogStore, tenantID, func(tx pgx.Tx) (*Workshop, error) {
		return s.createWorkshop(ctx, workshopsdb.New(tx), tenantID, p)
	})
}

func (s *Service) createWorkshop(ctx context.Context, q Querier, tenantID uuid.UUID, p CreateWorkshopParams) (*Workshop, error) {
	topic, err := education.NormalizeTopic(p.Topic)
	if err != nil {
		return nil, err
	}

	if !p.EndsAt.After(p.StartsAt) || p.RegistrationDeadline.After(p.StartsAt) {
		return nil, ErrInvalidDates
	}
	if p.Capacity < 1 {
		p.Capacity = 1
	}

	w, err := q.CreateWorkshop(ctx, workshopsdb.CreateWorkshopParams{
		TenantID:             toPgUUID(tenantID),
		Title:                p.Title,
		Topic:                topic,
		Slug:                 p.Slug,
		Description:          p.Description,
		InstructorName:       p.InstructorName,
		StartsAt:             toPgTimestamptz(p.StartsAt),
		EndsAt:               toPgTimestamptz(p.EndsAt),
		Location:             p.Location,
		RegistrationDeadline: toPgTimestamptz(p.RegistrationDeadline),
		Capacity:             int32(p.Capacity),
		PriceRials:           p.PriceRials,
		Status:               "draft",
	})
	if err != nil {
		return nil, err
	}

	return mapWorkshop(w), nil
}

func (s *Service) GetWorkshop(ctx context.Context, tenantID, id uuid.UUID) (*WorkshopDetail, error) {
	w, err := s.queries.GetWorkshopByID(ctx, workshopsdb.GetWorkshopByIDParams{
		TenantID: toPgUUID(tenantID),
		ID:       toPgUUID(id),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrWorkshopNotFound
		}
		return nil, err
	}

	activeCount, err := s.queries.CountActiveRegistrations(ctx, workshopsdb.CountActiveRegistrationsParams{
		TenantID:   toPgUUID(tenantID),
		WorkshopID: toPgUUID(id),
	})
	if err != nil {
		return nil, err
	}

	remaining := int64(w.Capacity) - activeCount
	if remaining < 0 {
		remaining = 0
	}

	isOpen := w.Status == "published" && time.Now().Before(w.RegistrationDeadline.Time) && remaining > 0

	return &WorkshopDetail{
		Workshop:            *mapWorkshop(w),
		ActiveRegistrations: activeCount,
		RemainingCapacity:   remaining,
		IsRegistrationOpen:  isOpen,
	}, nil
}

func (s *Service) ListAdminRegistrations(ctx context.Context, tenantID, workshopID uuid.UUID) ([]AdminRegistrationItem, error) {
	rows, err := db.ReadTenant(ctx, s.catalogStore, tenantID, s.queries,
		func(tx pgx.Tx) Querier { return workshopsdb.New(tx) },
		func(q Querier) ([]workshopsdb.WorkshopRegistration, error) {
			return q.ListRegistrationsByWorkshop(ctx, workshopsdb.ListRegistrationsByWorkshopParams{
				TenantID: toPgUUID(tenantID), WorkshopID: toPgUUID(workshopID),
			})
		})

	if err != nil {
		return nil, err
	}

	res := make([]AdminRegistrationItem, 0, len(rows))
	for _, r := range rows {
		var exp *time.Time
		if r.ExpiresAt.Valid {
			t := r.ExpiresAt.Time
			exp = &t
		}
		var pID *uuid.UUID
		if r.PurchaseID.Valid {
			u := fromPgUUID(r.PurchaseID)
			pID = &u
		}

		res = append(res, AdminRegistrationItem{
			ID:         fromPgUUID(r.ID),
			GuestName:  r.GuestName,
			GuestPhone: r.GuestPhone,
			Status:     r.Status,
			PurchaseID: pID,
			ExpiresAt:  exp,
			CreatedAt:  r.CreatedAt.Time,
		})
	}
	return res, nil
}

func mapWorkshop(w workshopsdb.Workshop) *Workshop {
	return &Workshop{
		ID:                   fromPgUUID(w.ID),
		TenantID:             fromPgUUID(w.TenantID),
		Title:                w.Title,
		Topic:                w.Topic,
		Slug:                 w.Slug,
		Description:          w.Description,
		InstructorName:       w.InstructorName,
		StartsAt:             w.StartsAt.Time,
		EndsAt:               w.EndsAt.Time,
		Location:             w.Location,
		RegistrationDeadline: w.RegistrationDeadline.Time,
		Capacity:             int(w.Capacity),
		PriceRials:           w.PriceRials,
		Status:               w.Status,
		CreatedAt:            w.CreatedAt.Time,
		UpdatedAt:            w.UpdatedAt.Time,
	}
}

func (s *Service) WithCatalogStore(store *db.Store) *Service {
	s.catalogStore = store
	return s
}

func (s *Service) ListPublishedWorkshops(ctx context.Context, tenantID uuid.UUID) ([]PublicWorkshopItem, error) {
	if s.catalogStore != nil {
		ctx = tenantctx.With(ctx, tenantID)
		if _, ok := tenantctx.ID(ctx); !ok {
			return nil, db.ErrNoTenant
		}
		var res []PublicWorkshopItem
		err := s.catalogStore.WithTenantTx(ctx, func(tx pgx.Tx, tid uuid.UUID) error {
			rows, err := workshopsdb.New(tx).ListPublishedWorkshopsWithCounts(ctx, toPgUUID(tid))
			if err != nil {
				return err
			}
			res = make([]PublicWorkshopItem, 0, len(rows))
			now := time.Now()
			for _, w := range rows {
				remaining := int64(w.Capacity) - w.ActiveRegistrations
				if remaining < 0 {
					remaining = 0
				}
				res = append(res, PublicWorkshopItem{
					ID:                 fromPgUUID(w.ID),
					Title:              w.Title,
					Topic:              w.Topic,
					Slug:               w.Slug,
					InstructorName:     w.InstructorName,
					StartsAt:           w.StartsAt.Time,
					EndsAt:             w.EndsAt.Time,
					Location:           w.Location,
					PriceRials:         w.PriceRials,
					RemainingCapacity:  remaining,
					IsRegistrationOpen: remaining > 0 && now.Before(w.RegistrationDeadline.Time),
				})
			}
			return nil
		})
		return res, err
	}

	return db.ReadTenant(ctx, s.catalogStore, tenantID, s.queries,
		func(tx pgx.Tx) Querier { return workshopsdb.New(tx) },
		func(q Querier) ([]PublicWorkshopItem, error) {
			rows, err := q.ListPublishedWorkshops(ctx, toPgUUID(tenantID))
			if err != nil {
				return nil, err
			}

			res := make([]PublicWorkshopItem, 0, len(rows))
			now := time.Now()
			for _, w := range rows {
				activeCount, err := q.CountActiveRegistrations(ctx, workshopsdb.CountActiveRegistrationsParams{
					TenantID:   w.TenantID,
					WorkshopID: w.ID,
				})
				if err != nil {
					return nil, err
				}

				remaining := int64(w.Capacity) - activeCount
				if remaining < 0 {
					remaining = 0
				}

				isOpen := remaining > 0 && now.Before(w.RegistrationDeadline.Time)

				res = append(res, PublicWorkshopItem{
					ID:                 fromPgUUID(w.ID),
					Title:              w.Title,
					Topic:              w.Topic,
					Slug:               w.Slug,
					InstructorName:     w.InstructorName,
					StartsAt:           w.StartsAt.Time,
					EndsAt:             w.EndsAt.Time,
					Location:           w.Location,
					PriceRials:         w.PriceRials,
					RemainingCapacity:  remaining,
					IsRegistrationOpen: isOpen,
				})
			}

			return res, nil
		},
	)
}

func (s *Service) GetPublicWorkshopDetail(ctx context.Context, tenantID, id uuid.UUID) (*PublicWorkshopDetail, error) {
	return db.ReadTenant(ctx, s.catalogStore, tenantID, s.queries,
		func(tx pgx.Tx) Querier { return workshopsdb.New(tx) },
		func(q Querier) (*PublicWorkshopDetail, error) {
			w, err := q.GetWorkshopByID(ctx, workshopsdb.GetWorkshopByIDParams{
				TenantID: toPgUUID(tenantID),
				ID:       toPgUUID(id),
			})
			if err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					return nil, ErrWorkshopNotFound
				}
				return nil, err
			}

			if w.Status != "published" {
				return nil, ErrWorkshopNotFound
			}

			activeCount, err := q.CountActiveRegistrations(ctx, workshopsdb.CountActiveRegistrationsParams{
				TenantID:   toPgUUID(tenantID),
				WorkshopID: toPgUUID(id),
			})
			if err != nil {
				return nil, err
			}

			remaining := int64(w.Capacity) - activeCount
			if remaining < 0 {
				remaining = 0
			}

			isOpen := remaining > 0 && time.Now().Before(w.RegistrationDeadline.Time)

			return &PublicWorkshopDetail{
				PublicWorkshopItem: PublicWorkshopItem{
					ID:                 fromPgUUID(w.ID),
					Title:              w.Title,
					Topic:              w.Topic,
					Slug:               w.Slug,
					InstructorName:     w.InstructorName,
					StartsAt:           w.StartsAt.Time,
					EndsAt:             w.EndsAt.Time,
					Location:           w.Location,
					PriceRials:         w.PriceRials,
					RemainingCapacity:  remaining,
					IsRegistrationOpen: isOpen,
				},
				Description:          w.Description,
				RegistrationDeadline: w.RegistrationDeadline.Time,
			}, nil
		},
	)
}

func (s *Service) ListAdminWorkshops(ctx context.Context, tenantID uuid.UUID, status *string) ([]AdminWorkshopItem, error) {
	if s.catalogStore != nil {
		ctx = tenantctx.With(ctx, tenantID)
		if _, ok := tenantctx.ID(ctx); !ok {
			return nil, db.ErrNoTenant
		}
		var statusArg pgtype.Text
		if status != nil && *status != "" {
			statusArg = pgtype.Text{String: *status, Valid: true}
		}
		var res []AdminWorkshopItem
		err := s.catalogStore.WithTenantTx(ctx, func(tx pgx.Tx, tid uuid.UUID) error {
			rows, err := workshopsdb.New(tx).ListWorkshopsWithCounts(ctx, workshopsdb.ListWorkshopsWithCountsParams{
				TenantID: toPgUUID(tid),
				Status:   statusArg,
			})
			if err != nil {
				return err
			}
			res = make([]AdminWorkshopItem, 0, len(rows))
			for _, w := range rows {
				pendingCount := w.ActiveCount - w.ConfirmedCount
				if pendingCount < 0 {
					pendingCount = 0
				}
				res = append(res, AdminWorkshopItem{
					ID:             fromPgUUID(w.ID),
					Title:          w.Title,
					Topic:          w.Topic,
					Slug:           w.Slug,
					InstructorName: w.InstructorName,
					StartsAt:       w.StartsAt.Time,
					EndsAt:         w.EndsAt.Time,
					Capacity:       int(w.Capacity),
					ConfirmedCount: w.ConfirmedCount,
					PendingCount:   pendingCount,
					PriceRials:     w.PriceRials,
					Status:         w.Status,
					CreatedAt:      w.CreatedAt.Time,
				})
			}
			return nil
		})
		return res, err
	}

	return db.ReadTenant(ctx, s.catalogStore, tenantID, s.queries,
		func(tx pgx.Tx) Querier { return workshopsdb.New(tx) },
		func(q Querier) ([]AdminWorkshopItem, error) { return s.listAdminWorkshops(ctx, q, tenantID, status) },
	)
}

func (s *Service) listAdminWorkshops(ctx context.Context, q Querier, tenantID uuid.UUID, status *string) ([]AdminWorkshopItem, error) {
	var statusArg pgtype.Text
	if status != nil && *status != "" {
		statusArg = pgtype.Text{String: *status, Valid: true}
	}

	rows, err := q.ListWorkshops(ctx, workshopsdb.ListWorkshopsParams{
		TenantID: toPgUUID(tenantID),
		Status:   statusArg,
	})
	if err != nil {
		return nil, err
	}

	res := make([]AdminWorkshopItem, 0, len(rows))
	for _, w := range rows {
		confirmedCount, err := q.CountConfirmedRegistrations(ctx, workshopsdb.CountConfirmedRegistrationsParams{
			TenantID:   w.TenantID,
			WorkshopID: w.ID,
		})
		if err != nil {
			return nil, err
		}

		activeCount, err := q.CountActiveRegistrations(ctx, workshopsdb.CountActiveRegistrationsParams{
			TenantID:   w.TenantID,
			WorkshopID: w.ID,
		})
		if err != nil {
			return nil, err
		}

		pendingCount := activeCount - confirmedCount
		if pendingCount < 0 {
			pendingCount = 0
		}

		res = append(res, AdminWorkshopItem{
			ID:             fromPgUUID(w.ID),
			Title:          w.Title,
			Topic:          w.Topic,
			Slug:           w.Slug,
			InstructorName: w.InstructorName,
			StartsAt:       w.StartsAt.Time,
			EndsAt:         w.EndsAt.Time,
			Capacity:       int(w.Capacity),
			ConfirmedCount: confirmedCount,
			PendingCount:   pendingCount,
			PriceRials:     w.PriceRials,
			Status:         w.Status,
			CreatedAt:      w.CreatedAt.Time,
		})
	}

	return res, nil
}

func (s *Service) GetAdminWorkshopDetail(ctx context.Context, tenantID, id uuid.UUID) (*AdminWorkshopDetail, error) {
	return db.ReadTenant(ctx, s.catalogStore, tenantID, s.queries,
		func(tx pgx.Tx) Querier { return workshopsdb.New(tx) },
		func(q Querier) (*AdminWorkshopDetail, error) { return s.getAdminWorkshopDetail(ctx, q, tenantID, id) },
	)
}

func (s *Service) getAdminWorkshopDetail(ctx context.Context, q Querier, tenantID, id uuid.UUID) (*AdminWorkshopDetail, error) {
	w, err := q.GetWorkshopByID(ctx, workshopsdb.GetWorkshopByIDParams{
		TenantID: toPgUUID(tenantID),
		ID:       toPgUUID(id),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrWorkshopNotFound
		}
		return nil, err
	}

	confirmedCount, err := q.CountConfirmedRegistrations(ctx, workshopsdb.CountConfirmedRegistrationsParams{
		TenantID:   toPgUUID(tenantID),
		WorkshopID: toPgUUID(id),
	})
	if err != nil {
		return nil, err
	}

	activeCount, err := q.CountActiveRegistrations(ctx, workshopsdb.CountActiveRegistrationsParams{
		TenantID:   toPgUUID(tenantID),
		WorkshopID: toPgUUID(id),
	})
	if err != nil {
		return nil, err
	}

	pendingCount := activeCount - confirmedCount
	if pendingCount < 0 {
		pendingCount = 0
	}

	return &AdminWorkshopDetail{
		AdminWorkshopItem: AdminWorkshopItem{
			ID:             fromPgUUID(w.ID),
			Title:          w.Title,
			Topic:          w.Topic,
			Slug:           w.Slug,
			InstructorName: w.InstructorName,
			StartsAt:       w.StartsAt.Time,
			EndsAt:         w.EndsAt.Time,
			Capacity:       int(w.Capacity),
			ConfirmedCount: confirmedCount,
			PendingCount:   pendingCount,
			PriceRials:     w.PriceRials,
			Status:         w.Status,
			CreatedAt:      w.CreatedAt.Time,
		},
		Description:          w.Description,
		Location:             w.Location,
		RegistrationDeadline: w.RegistrationDeadline.Time,
		UpdatedAt:            w.UpdatedAt.Time,
	}, nil
}

func (s *Service) UpdateWorkshop(ctx context.Context, tenantID, id uuid.UUID, p UpdateWorkshopParams) (*AdminWorkshopDetail, error) {
	if p.Capacity != nil && !validWorkshopCapacity(*p.Capacity) {
		return nil, ErrInvalidCapacity
	}
	var topic pgtype.Text
	if p.Topic != nil {
		value, err := education.NormalizeTopic(*p.Topic)
		if err != nil {
			return nil, err
		}
		topic = pgtype.Text{String: value, Valid: true}
	}
	return withLockedWorkshop(ctx, s, tenantID, id, func(workshop lockedWorkshop) (*AdminWorkshopDetail, error) {
		return s.updateWorkshop(ctx, workshop, p, topic)
	})
}

func (s *Service) updateWorkshop(ctx context.Context, locked lockedWorkshop, p UpdateWorkshopParams, topic pgtype.Text) (*AdminWorkshopDetail, error) {
	current, q := locked.row, locked.queries
	tenantID, id := fromPgUUID(current.TenantID), fromPgUUID(current.ID)
	if (p.PriceRials != nil && *p.PriceRials != current.PriceRials) ||
		(p.StartsAt != nil && !p.StartsAt.Equal(current.StartsAt.Time)) ||
		(p.EndsAt != nil && !p.EndsAt.Equal(current.EndsAt.Time)) ||
		(p.Location != nil && *p.Location != current.Location) {
		confirmed, err := locked.hasConfirmedRegistration(ctx)
		if err != nil {
			return nil, err
		}
		if confirmed {
			return nil, ErrCannotModifyActiveWorkshop
		}
	}

	// Calculate target values
	targetTitle := current.Title
	if p.Title != nil {
		targetTitle = *p.Title
	}
	targetSlug := current.Slug
	if p.Slug != nil {
		targetSlug = *p.Slug
	}
	targetDesc := current.Description
	if p.Description != nil {
		targetDesc = *p.Description
	}
	targetInstructor := current.InstructorName
	if p.InstructorName != nil {
		targetInstructor = *p.InstructorName
	}
	targetLocation := current.Location
	if p.Location != nil {
		targetLocation = *p.Location
	}
	targetStarts := current.StartsAt.Time
	if p.StartsAt != nil {
		targetStarts = *p.StartsAt
	}
	targetEnds := current.EndsAt.Time
	if p.EndsAt != nil {
		targetEnds = *p.EndsAt
	}
	targetDeadline := current.RegistrationDeadline.Time
	if p.RegistrationDeadline != nil {
		targetDeadline = *p.RegistrationDeadline
	}
	targetCapacity := current.Capacity
	if p.Capacity != nil {
		targetCapacity = int32(*p.Capacity)
	}
	targetPrice := current.PriceRials
	if p.PriceRials != nil {
		targetPrice = *p.PriceRials
	}

	// Validate date ordering
	if !targetEnds.After(targetStarts) || targetDeadline.After(targetStarts) {
		return nil, ErrInvalidDates
	}

	// Validate capacity against active registrations
	if err := locked.checkCapacity(ctx, int(targetCapacity)); err != nil {
		return nil, err
	}

	_, err := q.UpdateWorkshop(ctx, workshopsdb.UpdateWorkshopParams{
		TenantID:             toPgUUID(tenantID),
		ID:                   toPgUUID(id),
		Title:                targetTitle,
		Slug:                 targetSlug,
		Description:          targetDesc,
		InstructorName:       targetInstructor,
		StartsAt:             toPgTimestamptz(targetStarts),
		EndsAt:               toPgTimestamptz(targetEnds),
		Location:             targetLocation,
		RegistrationDeadline: toPgTimestamptz(targetDeadline),
		Capacity:             targetCapacity,
		PriceRials:           targetPrice,
		Topic:                topic,
	})
	if err != nil {
		return nil, err
	}

	if locked.tx != nil && current.Status == "published" {
		if err := education.InvalidateCatalog(ctx, locked.tx, tenantID, "/", "/courses", "/workshops", "/workshops/"+id.String(), "/sitemap.xml"); err != nil {
			return nil, err
		}
	}
	return s.getAdminWorkshopDetail(ctx, q, tenantID, id)
}
