package workshops

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"psychology/api/internal/education"
	"psychology/api/internal/workshops/workshopsdb"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

var (
	ErrInvalidCapacity   = errors.New("workshops: capacity must fit a positive PostgreSQL integer")
	ErrWorkshopCancelled = errors.New("workshops: cancelled workshop cannot be reopened")
)

type lockedWorkshop struct {
	row     workshopsdb.Workshop
	queries Querier
	bound   *workshopsdb.Queries
	tx      pgx.Tx
}

func withLockedWorkshop[T any](ctx context.Context, s *Service, tenantID, id uuid.UUID, run func(lockedWorkshop) (T, error)) (T, error) {
	var empty T
	mutate := func(tx pgx.Tx) (T, error) {
		w := lockedWorkshop{queries: s.queries, tx: tx}
		if tx != nil {
			w.bound = workshopsdb.New(tx)
			w.queries = w.bound
		}
		row, err := w.queries.GetWorkshopByIDForUpdate(ctx, workshopsdb.GetWorkshopByIDForUpdateParams{
			TenantID: toPgUUID(tenantID), ID: toPgUUID(id),
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return empty, ErrWorkshopNotFound
		}
		if err != nil {
			return empty, fmt.Errorf("lock workshop: %w", err)
		}
		w.row = row
		return run(w)
	}
	if s.catalogStore == nil {
		mu := s.getWorkshopLock(id)
		mu.Lock()
		defer mu.Unlock()
		return mutate(nil)
	}
	result, err := education.WriteCatalog(ctx, s.catalogStore, tenantID, mutate)
	if err != nil {
		return empty, err
	}
	return result, nil
}

func validWorkshopCapacity(capacity int) bool {
	return capacity >= 1 && capacity <= math.MaxInt32
}

func (w lockedWorkshop) checkCapacity(ctx context.Context, capacity int) error {
	active, err := w.queries.CountActiveRegistrations(ctx, workshopsdb.CountActiveRegistrationsParams{
		TenantID: w.row.TenantID, WorkshopID: w.row.ID,
	})
	if err != nil {
		return fmt.Errorf("count active workshop registrations: %w", err)
	}
	if int64(capacity) < active {
		return ErrCannotReduceCapacityBelowActive
	}
	return nil
}

func (w lockedWorkshop) hasConfirmedRegistration(ctx context.Context) (bool, error) {
	if w.bound != nil {
		return w.bound.WorkshopHasConfirmedRegistration(ctx, workshopsdb.WorkshopHasConfirmedRegistrationParams{
			TenantID: w.row.TenantID, WorkshopID: w.row.ID,
		})
	}
	count, err := w.queries.CountConfirmedRegistrations(ctx, workshopsdb.CountConfirmedRegistrationsParams{
		TenantID: w.row.TenantID, WorkshopID: w.row.ID,
	})
	return count > 0, err
}

func (s *Service) UpdateWorkshopCapacity(ctx context.Context, tenantID, id uuid.UUID, newCapacity int) (*Workshop, error) {
	if !validWorkshopCapacity(newCapacity) {
		return nil, ErrInvalidCapacity
	}
	return withLockedWorkshop(ctx, s, tenantID, id, func(w lockedWorkshop) (*Workshop, error) {
		if err := w.checkCapacity(ctx, newCapacity); err != nil {
			return nil, err
		}
		if int(w.row.Capacity) == newCapacity {
			return mapWorkshop(w.row), nil
		}
		updated, err := w.queries.UpdateWorkshopCapacity(ctx, workshopsdb.UpdateWorkshopCapacityParams{
			TenantID: w.row.TenantID, ID: w.row.ID, Capacity: int32(newCapacity),
		})
		if err != nil {
			return nil, fmt.Errorf("update workshop capacity: %w", err)
		}
		if w.tx != nil && w.row.Status == "published" {
			if err := invalidateWorkshopSeats(ctx, w.tx, tenantID, id); err != nil {
				return nil, err
			}
		}
		return mapWorkshop(updated), nil
	})
}

func (s *Service) PublishWorkshop(ctx context.Context, tenantID, id uuid.UUID) (*AdminWorkshopDetail, error) {
	return s.changeWorkshopStatus(ctx, tenantID, id, "published")
}

func (s *Service) CloseWorkshop(ctx context.Context, tenantID, id uuid.UUID) (*AdminWorkshopDetail, error) {
	return s.changeWorkshopStatus(ctx, tenantID, id, "closed")
}

func (s *Service) CancelWorkshop(ctx context.Context, tenantID, id uuid.UUID) (*AdminWorkshopDetail, error) {
	return s.changeWorkshopStatus(ctx, tenantID, id, "cancelled")
}

func (s *Service) changeWorkshopStatus(ctx context.Context, tenantID, id uuid.UUID, status string) (*AdminWorkshopDetail, error) {
	return withLockedWorkshop(ctx, s, tenantID, id, func(w lockedWorkshop) (*AdminWorkshopDetail, error) {
		if w.row.Status == "cancelled" && status != "cancelled" {
			return nil, ErrWorkshopCancelled
		}
		var cancelled bool
		if status == "cancelled" {
			var err error
			cancelled, err = w.cancelRegistrations(ctx, pgtype.UUID{})
			if err != nil {
				return nil, err
			}
		}
		if w.row.Status != status {
			if _, err := w.queries.UpdateWorkshopStatus(ctx, workshopsdb.UpdateWorkshopStatusParams{
				TenantID: w.row.TenantID, ID: w.row.ID, Status: status,
			}); err != nil {
				return nil, fmt.Errorf("update workshop status: %w", err)
			}
		}
		if w.tx != nil && (cancelled || (w.row.Status != status && (w.row.Status == "published" || status == "published"))) {
			if err := invalidateWorkshopSeats(ctx, w.tx, tenantID, id); err != nil {
				return nil, err
			}
		}
		return s.getAdminWorkshopDetail(ctx, w.queries, tenantID, id)
	})
}

func (s *Service) CancelRegistrationByAdmin(ctx context.Context, tenantID, workshopID, registrationID uuid.UUID) error {
	_, err := withLockedWorkshop(ctx, s, tenantID, workshopID, func(w lockedWorkshop) (bool, error) {
		changed, err := w.cancelRegistrations(ctx, toPgUUID(registrationID))
		if err != nil {
			return false, err
		}
		if changed && w.tx != nil && w.row.Status == "published" {
			return true, invalidateWorkshopSeats(ctx, w.tx, tenantID, workshopID)
		}
		return changed, nil
	})
	return err
}

func (w lockedWorkshop) cancelRegistrations(ctx context.Context, id pgtype.UUID) (bool, error) {
	if w.bound != nil {
		if id.Valid {
			_, err := w.bound.LockWorkshopRegistration(ctx, workshopsdb.LockWorkshopRegistrationParams{
				TenantID: w.row.TenantID, WorkshopID: w.row.ID, ID: id,
			})
			if errors.Is(err, pgx.ErrNoRows) {
				return false, ErrRegistrationNotFound
			}
			if err != nil {
				return false, fmt.Errorf("lock workshop registration: %w", err)
			}
		}
		count, err := w.bound.CancelWorkshopRegistrations(ctx, workshopsdb.CancelWorkshopRegistrationsParams{
			TenantID: w.row.TenantID, WorkshopID: w.row.ID, RegistrationID: id,
		})
		if err != nil {
			return false, fmt.Errorf("cancel workshop registrations: %w", err)
		}
		return count > 0, nil
	}
	return w.cancelWithoutStore(ctx, id)
}

func (w lockedWorkshop) cancelWithoutStore(ctx context.Context, id pgtype.UUID) (bool, error) {
	var rows []workshopsdb.WorkshopRegistration
	if id.Valid {
		reg, err := w.queries.GetRegistrationByIDForUpdate(ctx, workshopsdb.GetRegistrationByIDForUpdateParams{TenantID: w.row.TenantID, ID: id})
		if errors.Is(err, pgx.ErrNoRows) || (err == nil && reg.WorkshopID != w.row.ID) {
			return false, ErrRegistrationNotFound
		}
		if err != nil {
			return false, err
		}
		rows = []workshopsdb.WorkshopRegistration{reg}
	} else {
		var err error
		rows, err = w.queries.ListRegistrationsByWorkshop(ctx, workshopsdb.ListRegistrationsByWorkshopParams{TenantID: w.row.TenantID, WorkshopID: w.row.ID})
		if err != nil {
			return false, err
		}
	}
	var changed bool
	now := time.Now()
	for _, reg := range rows {
		if reg.Status != "confirmed" && reg.Status != "pending_payment" {
			continue
		}
		status := "cancelled"
		if reg.Status == "pending_payment" && (!reg.ExpiresAt.Valid || !reg.ExpiresAt.Time.After(now)) {
			status = "expired"
		}
		if _, err := w.queries.UpdateRegistrationStatus(ctx, workshopsdb.UpdateRegistrationStatusParams{
			TenantID: w.row.TenantID, ID: reg.ID, Status: status, PurchaseID: reg.PurchaseID,
		}); err != nil {
			return false, err
		}
		changed = true
	}
	return changed, nil
}
