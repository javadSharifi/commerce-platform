package workshops

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"psychology/api/internal/education"
	"psychology/api/internal/platform/db"
	"psychology/api/internal/workshops/workshopsdb"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

var ErrInvalidGuestName = errors.New("workshops: guest name cannot be empty")

var ErrPaidRegistrationUnavailable = errors.New("workshops: paid registration unavailable")

func (s *Service) DisablePaidRegistration() {
	s.paidRegistrationDisabled = true
}

// SetPaidTenantCheck configures a per-tenant payment eligibility predicate evaluated inside paid registration.
func (s *Service) SetPaidTenantCheck(check func(ctx context.Context, tenantID uuid.UUID) bool) {
	s.paidTenantCheck = check
}

func (s *Service) RegisterGuest(ctx context.Context, tenantID, workshopID uuid.UUID, guestName, rawPhone, callerToken string, now time.Time) (*RegistrationResult, error) {
	phone, err := NormalizePhone(rawPhone)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(guestName) == "" {
		return nil, ErrInvalidGuestName
	}
	reserve := func(tx pgx.Tx) (*RegistrationResult, error) {
		return s.reserveGuest(ctx, tx, tenantID, workshopID, guestName, phone, callerToken, now)
	}
	if s.catalogStore == nil {
		mu := s.getWorkshopLock(workshopID)
		mu.Lock()
		defer mu.Unlock()
		return reserve(nil)
	}
	result, err := education.WriteCatalog(ctx, s.catalogStore, tenantID, reserve)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (s *Service) reserveGuest(ctx context.Context, tx pgx.Tx, tenantID, workshopID uuid.UUID, guestName, phone, callerToken string, now time.Time) (*RegistrationResult, error) {
	q := s.queries
	var bound *workshopsdb.Queries
	if tx != nil {
		bound = workshopsdb.New(tx)
		q = bound
	}
	tenant, workshop := toPgUUID(tenantID), toPgUUID(workshopID)
	w, err := q.GetWorkshopByIDForUpdate(ctx, workshopsdb.GetWorkshopByIDForUpdateParams{TenantID: tenant, ID: workshop})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrWorkshopNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("lock workshop: %w", err)
	}
	if w.Status != "published" {
		return nil, ErrWorkshopNotPublished
	}
	if w.PriceRials > 0 && (s.paidRegistrationDisabled || (s.paidTenantCheck != nil && !s.paidTenantCheck(ctx, tenantID))) {
		return nil, ErrPaidRegistrationUnavailable
	}
	if bound != nil {
		// The transaction can wait on the parent lock. Check the clock after acquiring it.
		checkedAt, err := bound.WorkshopReservationTime(ctx, toPgTimestamptz(now))
		if err != nil {
			return nil, fmt.Errorf("read workshop reservation time: %w", err)
		}
		now = checkedAt.Time
	}
	if !now.Before(w.RegistrationDeadline.Time) {
		return nil, ErrRegistrationDeadlinePassed
	}

	var expired int64
	if bound != nil {
		expired, err = bound.ExpireWorkshopHolds(ctx, workshopsdb.ExpireWorkshopHoldsParams{
			TenantID: tenant, WorkshopID: workshop, Cutoff: toPgTimestamptz(now),
		})
		if err != nil {
			return nil, fmt.Errorf("expire workshop holds: %w", err)
		}
	}
	active, err := q.GetActiveRegistrationByPhone(ctx, workshopsdb.GetActiveRegistrationByPhoneParams{
		TenantID: tenant, WorkshopID: workshop, GuestPhone: phone,
	})
	if err == nil {
		if callerToken == "" || subtle.ConstantTimeCompare([]byte(HashLookupToken(callerToken)), []byte(active.GuestLookupHash)) != 1 {
			return nil, ErrDuplicateActiveRegistration
		}
		if expired > 0 {
			if err := invalidateWorkshopSeats(ctx, tx, tenantID, workshopID); err != nil {
				return nil, err
			}
		}
		return registrationResult(active, callerToken, w.PriceRials == 0), nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("find active workshop registration: %w", err)
	}
	count, err := q.CountActiveRegistrations(ctx, workshopsdb.CountActiveRegistrationsParams{TenantID: tenant, WorkshopID: workshop})
	if err != nil {
		return nil, fmt.Errorf("count active workshop registrations: %w", err)
	}
	if count >= int64(w.Capacity) {
		return nil, ErrCapacityFull
	}

	var tokenBytes [16]byte
	if _, err := rand.Read(tokenBytes[:]); err != nil {
		return nil, fmt.Errorf("generate workshop lookup token: %w", err)
	}
	token := "tok_" + hex.EncodeToString(tokenBytes[:])
	lookupHash := HashLookupToken(token)
	var reg workshopsdb.WorkshopRegistration
	if bound != nil {
		reg, err = bound.ReserveWorkshopSeat(ctx, workshopsdb.ReserveWorkshopSeatParams{
			TenantID: tenant, WorkshopID: workshop, GuestName: guestName, GuestPhone: phone,
			GuestLookupHash: lookupHash, RequestedAt: toPgTimestamptz(now),
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRegistrationDeadlinePassed
		}
	} else {
		status := "confirmed"
		var expiresAt pgtype.Timestamptz
		if w.PriceRials > 0 {
			status = "pending_payment"
			holdEnd := now.Add(15 * time.Minute)
			if holdEnd.After(w.RegistrationDeadline.Time) {
				holdEnd = w.RegistrationDeadline.Time
			}
			expiresAt = toPgTimestamptz(holdEnd)
		}
		reg, err = q.CreateRegistration(ctx, workshopsdb.CreateRegistrationParams{
			TenantID: tenant, WorkshopID: workshop, GuestName: guestName, GuestPhone: phone,
			Status: status, ExpiresAt: expiresAt, GuestLookupHash: lookupHash,
		})
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "workshop_registrations_active_phone_uq" {
		return nil, ErrDuplicateActiveRegistration
	}
	if err != nil {
		return nil, fmt.Errorf("create workshop registration: %w", err)
	}
	if tx != nil {
		if err := invalidateWorkshopSeats(ctx, tx, tenantID, workshopID); err != nil {
			return nil, err
		}
	}
	return registrationResult(reg, token, w.PriceRials == 0), nil
}

func invalidateWorkshopSeats(ctx context.Context, tx pgx.Tx, tenantID, workshopID uuid.UUID) error {
	if err := education.InvalidateCatalog(ctx, tx, tenantID, "/", "/workshops", "/workshops/"+workshopID.String(), "/sitemap.xml"); err != nil {
		return fmt.Errorf("invalidate workshop availability: %w", err)
	}
	return nil
}

func registrationResult(reg workshopsdb.WorkshopRegistration, token string, isFree bool) *RegistrationResult {
	return &RegistrationResult{
		RegistrationID: fromPgUUID(reg.ID), WorkshopID: fromPgUUID(reg.WorkshopID), Status: reg.Status,
		ExpiresAt: reservationExpiry(reg.ExpiresAt), LookupToken: token, IsFree: isFree,
	}
}

func reservationExpiry(expiry pgtype.Timestamptz) *time.Time {
	if !expiry.Valid {
		return nil
	}
	return &expiry.Time
}

func (s *Service) GetRegistrationStatus(ctx context.Context, tenantID, regID uuid.UUID, lookupToken string) (*RegistrationStatusResponse, error) {
	if lookupToken == "" {
		return nil, ErrRegistrationNotFound
	}
	tenant, id, hash := toPgUUID(tenantID), toPgUUID(regID), HashLookupToken(lookupToken)
	if s.catalogStore != nil {
		return db.ReadTenant(ctx, s.catalogStore, tenantID, (*workshopsdb.Queries)(nil),
			func(tx pgx.Tx) *workshopsdb.Queries { return workshopsdb.New(tx) },
			func(q *workshopsdb.Queries) (*RegistrationStatusResponse, error) {
				reg, err := q.GetGuestWorkshopRegistration(ctx, workshopsdb.GetGuestWorkshopRegistrationParams{
					TenantID: tenant, ID: id, GuestLookupHash: hash,
				})
				if errors.Is(err, pgx.ErrNoRows) {
					return nil, ErrRegistrationNotFound
				}
				if err != nil {
					return nil, fmt.Errorf("read guest workshop registration: %w", err)
				}
				return &RegistrationStatusResponse{
					RegistrationID: fromPgUUID(reg.ID), WorkshopID: fromPgUUID(reg.WorkshopID), WorkshopTitle: reg.WorkshopTitle,
					GuestName: reg.GuestName, Status: reg.Status, ExpiresAt: reservationExpiry(reg.ExpiresAt),
				}, nil
			})
	}
	reg, err := s.queries.GetRegistrationByID(ctx, workshopsdb.GetRegistrationByIDParams{TenantID: tenant, ID: id})
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && reg.GuestLookupHash != hash) {
		return nil, ErrRegistrationNotFound
	}
	if err != nil {
		return nil, err
	}
	w, err := s.queries.GetWorkshopByID(ctx, workshopsdb.GetWorkshopByIDParams{TenantID: tenant, ID: reg.WorkshopID})
	if err != nil {
		return nil, err
	}
	return &RegistrationStatusResponse{
		RegistrationID: fromPgUUID(reg.ID), WorkshopID: fromPgUUID(w.ID), WorkshopTitle: w.Title,
		GuestName: reg.GuestName, Status: reg.Status, ExpiresAt: reservationExpiry(reg.ExpiresAt),
	}, nil
}

// ExpirePendingHolds expires bounded batches of timed-out workshop seat holds for a single tenant
// and enqueues cache invalidation for affected workshops in the same transaction.
func (s *Service) ExpirePendingHolds(ctx context.Context, tenantID uuid.UUID, now time.Time, limit int32) (int, error) {
	if tenantID == uuid.Nil {
		return 0, errors.New("workshops: tenant_id cannot be nil")
	}
	if limit <= 0 {
		limit = 50
	}
	if now.IsZero() {
		now = time.Now().UTC()
	}
	if s.catalogStore == nil {
		rows, err := s.queries.ExpirePendingRegistrations(ctx)
		return int(rows), err
	}
	return education.WriteCatalog(ctx, s.catalogStore, tenantID, func(tx pgx.Tx) (int, error) {
		bound := workshopsdb.New(tx)
		affected, err := bound.ExpireTenantWorkshopHolds(ctx, workshopsdb.ExpireTenantWorkshopHoldsParams{
			TenantID:   toPgUUID(tenantID),
			Cutoff:     toPgTimestamptz(now),
			BatchLimit: limit,
		})
		if err != nil {
			return 0, fmt.Errorf("expire tenant workshop holds: %w", err)
		}
		total := 0
		for _, row := range affected {
			total += int(row.ExpiredCount)
			if err := invalidateWorkshopSeats(ctx, tx, tenantID, fromPgUUID(row.WorkshopID)); err != nil {
				return total, err
			}
		}
		return total, nil
	})
}
