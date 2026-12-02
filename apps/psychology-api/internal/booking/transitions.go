package booking

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"psychology/api/internal/booking/bookingdb"
	"psychology/api/internal/platform/db"
	"psychology/api/internal/platform/tenantctx"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

var (
	ErrCannotConfirm       = errors.New("booking: only pending appointments can be confirmed")
	ErrConfirmDeadline     = errors.New("booking: appointment has expired or started and cannot be confirmed")
	ErrCannotReschedule    = errors.New("booking: only confirmed or pending appointments can be rescheduled")
	ErrSameRescheduleSlot  = errors.New("booking: new slot must be different from current slot")
	ErrRescheduleTherapist = errors.New("booking: new slot must belong to the same therapist")
	ErrRescheduleDeadline  = errors.New("booking: the pending hold expired or the new slot started")
	errTransitionGuard     = errors.New("booking: appointment transition guard rejected update")
)

type appointmentTx struct {
	queries *bookingdb.Queries
	tenant  uuid.UUID
}

func runAppointmentTx[T any](ctx context.Context, s *Service, tenantID uuid.UUID, run func(appointmentTx) (T, error)) (T, error) {
	var result T
	if id, ok := tenantctx.ID(ctx); !ok || id != tenantID {
		return result, db.ErrNoTenant
	}
	err := s.appointmentStore.WithTenantTx(ctx, func(tx pgx.Tx, id uuid.UUID) error {
		var err error
		result, err = run(appointmentTx{queries: bookingdb.New(tx), tenant: id})
		return err
	})
	if err != nil {
		var empty T
		return empty, err
	}
	return result, nil
}

func (tx appointmentTx) lockAppointment(ctx context.Context, id uuid.UUID) (bookingdb.Appointment, error) {
	app, err := tx.queries.GetAppointmentByIDForUpdate(ctx, bookingdb.GetAppointmentByIDForUpdateParams{
		TenantID: toPgUUID(tx.tenant), ID: toPgUUID(id),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return bookingdb.Appointment{}, ErrAppointmentNotFound
	}
	return app, err
}

func (tx appointmentTx) lockSlot(ctx context.Context, app bookingdb.Appointment) (bookingdb.AppointmentSlot, error) {
	slot, err := tx.queries.GetAppointmentSlotByIDForUpdate(ctx, bookingdb.GetAppointmentSlotByIDForUpdateParams{
		TenantID: toPgUUID(tx.tenant), ID: app.SlotID,
	})
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && slot.TherapistID != app.TherapistID) {
		return bookingdb.AppointmentSlot{}, ErrSlotNotFound
	}
	return slot, err
}

type transition struct {
	next, actor, reason string
	actorID             pgtype.UUID
}

// apply requires the appointment lock followed by its slot lock.
func (tx appointmentTx) apply(ctx context.Context, app bookingdb.Appointment, event transition, now time.Time) (bookingdb.Appointment, error) {
	tenant := toPgUUID(tx.tenant)
	updated, err := tx.queries.TransitionAppointment(ctx, bookingdb.TransitionAppointmentParams{
		TenantID: tenant, ID: app.ID, ExpectedStatus: app.Status, NextStatus: event.next,
		Reason: event.reason, RequestedAt: toPgTimestamptz(now),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return bookingdb.Appointment{}, errTransitionGuard
		}
		return bookingdb.Appointment{}, fmt.Errorf("transition appointment: %w", err)
	}

	expectedSlot, nextSlot := "reserved", "available"
	if app.Status == "confirmed" {
		expectedSlot = "booked"
	}
	if event.next == "confirmed" {
		nextSlot = "booked"
	}
	rows, err := tx.queries.TransitionAppointmentSlot(ctx, bookingdb.TransitionAppointmentSlotParams{
		TenantID: tenant, ID: app.SlotID, TherapistID: app.TherapistID,
		ExpectedStatus: expectedSlot, NextStatus: nextSlot,
	})
	if err != nil {
		return bookingdb.Appointment{}, fmt.Errorf("transition appointment slot: %w", err)
	}
	if rows != 1 {
		return bookingdb.Appointment{}, ErrSlotNotAvailable
	}

	if _, err := tx.queries.CreateAppointmentStatusHistory(ctx, bookingdb.CreateAppointmentStatusHistoryParams{
		TenantID: tenant, AppointmentID: app.ID, ToStatus: event.next, Action: event.next,
		FromStatus: pgtype.Text{String: app.Status, Valid: true},
		ActorType:  event.actor, ActorID: event.actorID, Reason: event.reason, Metadata: []byte("{}"),
	}); err != nil {
		return bookingdb.Appointment{}, fmt.Errorf("record appointment transition: %w", err)
	}
	return updated, nil
}

func (s *Service) staffAppointmentTransition(ctx context.Context, tenantID, appointmentID uuid.UUID, role string,
	userID uuid.UUID, next, reason string, now time.Time) (*AdminAppointmentDetail, error) {
	return runAppointmentTx(ctx, s, tenantID, func(tx appointmentTx) (*AdminAppointmentDetail, error) {
		app, err := tx.lockAppointment(ctx, appointmentID)
		if err != nil {
			return nil, err
		}
		bound := &Service{queries: tx.queries}
		if err := bound.checkTherapistRoleAccess(ctx, tx.tenant, role, userID, fromPgUUID(app.TherapistID)); err != nil {
			return nil, err
		}
		if next == "confirmed" && app.Status != "pending" {
			return nil, ErrCannotConfirm
		}
		if next == "cancelled" && !canCancelAppointment(app) {
			return nil, ErrCannotCancel
		}
		if _, err := tx.lockSlot(ctx, app); err != nil {
			return nil, err
		}
		_, err = tx.apply(ctx, app, transition{next: next, actor: "staff", actorID: toPgUUID(userID), reason: reason}, now)
		if errors.Is(err, errTransitionGuard) {
			if next == "confirmed" {
				return nil, ErrConfirmDeadline
			}
			return nil, ErrCannotCancelPastSlot
		}
		if err != nil {
			return nil, err
		}
		return bound.GetAdminAppointment(ctx, tx.tenant, appointmentID, role, userID)
	})
}

func canCancelAppointment(app bookingdb.Appointment) bool {
	return app.Status == "pending" || app.Status == "confirmed"
}

func (s *Service) rescheduleAppointment(ctx context.Context, tenantID, appointmentID, newSlotID uuid.UUID,
	role string, userID uuid.UUID, reason string, now time.Time) (*AdminAppointmentDetail, error) {
	const maxAttempts = 3
	for attempt := 1; ; attempt++ {
		detail, err := runAppointmentTx(ctx, s, tenantID, func(tx appointmentTx) (*AdminAppointmentDetail, error) {
			app, err := tx.lockAppointment(ctx, appointmentID)
			if err != nil {
				return nil, err
			}
			bound := &Service{queries: tx.queries}
			if err := bound.checkTherapistRoleAccess(ctx, tx.tenant, role, userID, fromPgUUID(app.TherapistID)); err != nil {
				return nil, err
			}
			if !canCancelAppointment(app) {
				return nil, ErrCannotReschedule
			}
			if app.SlotID == toPgUUID(newSlotID) {
				return nil, ErrSameRescheduleSlot
			}
			if err := tx.moveAppointment(ctx, app, toPgUUID(newSlotID), now); err != nil {
				return nil, err
			}
			if err := bound.recordReschedule(ctx, app.TenantID, app.ID, app.SlotID, toPgUUID(newSlotID), toPgUUID(userID), app.Status, reason); err != nil {
				return nil, err
			}
			return bound.GetAdminAppointment(ctx, tx.tenant, appointmentID, role, userID)
		})
		// These PostgreSQL errors guarantee rollback, so retry the whole transaction.
		var pgErr *pgconn.PgError
		if attempt == maxAttempts || ctx.Err() != nil || !errors.As(err, &pgErr) || (pgErr.Code != "40P01" && pgErr.Code != "40001") {
			return detail, err
		}
	}
}

func (tx appointmentTx) moveAppointment(ctx context.Context, app bookingdb.Appointment, newID pgtype.UUID, now time.Time) error {
	tenant := toPgUUID(tx.tenant)
	// Competing moves acquire shared slots in the same order, regardless of which is the destination.
	slots, err := tx.queries.LockRescheduleSlots(ctx, bookingdb.LockRescheduleSlotsParams{
		TenantID: tenant, OldSlotID: app.SlotID, NewSlotID: newID,
	})
	if err != nil {
		return fmt.Errorf("lock reschedule slots: %w", err)
	}
	if len(slots) != 2 {
		return ErrSlotNotFound
	}
	oldSlot, newSlot := slots[0], slots[1]
	if oldSlot.ID != app.SlotID {
		oldSlot, newSlot = newSlot, oldSlot
	}
	if oldSlot.TherapistID != app.TherapistID {
		return ErrSlotNotFound
	}
	if newSlot.TherapistID != app.TherapistID {
		return ErrRescheduleTherapist
	}
	if !newSlot.StartsAt.Time.After(now) {
		return ErrSlotInThePast
	}
	if newSlot.Status != "available" {
		return ErrSlotNotAvailable
	}
	oldStatus := "reserved"
	if app.Status == "confirmed" {
		oldStatus = "booked"
	}
	for _, change := range []bookingdb.TransitionAppointmentSlotParams{
		{TenantID: tenant, ID: newID, TherapistID: app.TherapistID, ExpectedStatus: "available", NextStatus: "booked"},
		{TenantID: tenant, ID: oldSlot.ID, TherapistID: app.TherapistID, ExpectedStatus: oldStatus, NextStatus: "available"},
	} {
		rows, err := tx.queries.TransitionAppointmentSlot(ctx, change)
		if err != nil {
			return fmt.Errorf("change reschedule slot: %w", err)
		}
		if rows != 1 {
			return ErrSlotNotAvailable
		}
	}
	rows, err := tx.queries.MoveAppointment(ctx, bookingdb.MoveAppointmentParams{
		TenantID: tenant, ID: app.ID, ExpectedStatus: app.Status, NewSlotID: newID, RequestedAt: toPgTimestamptz(now),
	})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "appointments_active_slot_uq" {
		return ErrSlotNotAvailable
	}
	if err != nil {
		return fmt.Errorf("move appointment: %w", err)
	}
	if rows != 1 {
		return ErrRescheduleDeadline
	}
	return nil
}

func (s *Service) recordReschedule(ctx context.Context, tenant, app, oldSlot, newSlot, actor pgtype.UUID, from, reason string) error {
	if reason == "" {
		reason = "جابه‌جایی نوبت به سانس جدید توسط پرسنل کلینیک"
	}
	metadata, err := json.Marshal(map[string]string{
		"previous_slot_id": fromPgUUID(oldSlot).String(),
		"new_slot_id":      fromPgUUID(newSlot).String(),
	})
	if err != nil {
		return fmt.Errorf("encode reschedule history: %w", err)
	}
	if _, err := s.queries.CreateAppointmentStatusHistory(ctx, bookingdb.CreateAppointmentStatusHistoryParams{
		TenantID: tenant, AppointmentID: app, FromStatus: pgtype.Text{String: from, Valid: true},
		ToStatus: "confirmed", Action: "rescheduled", ActorType: "staff", ActorID: actor, Reason: reason, Metadata: metadata,
	}); err != nil {
		return fmt.Errorf("record reschedule history: %w", err)
	}
	return nil
}

func (s *Service) guestAppointmentTransition(ctx context.Context, tenantID, appointmentID uuid.UUID,
	lookupHash string, cancel bool, reason string, now time.Time) (*AppointmentResult, error) {
	return runAppointmentTx(ctx, s, tenantID, func(tx appointmentTx) (*AppointmentResult, error) {
		app, err := tx.lockAppointment(ctx, appointmentID)
		if err != nil {
			return nil, err
		}
		if app.GuestLookupHash != lookupHash {
			return nil, ErrAppointmentNotFound
		}
		if cancel && !canCancelAppointment(app) {
			return nil, ErrCannotCancel
		}
		slot, err := tx.lockSlot(ctx, app)
		if err != nil {
			return nil, err
		}
		if cancel {
			app, err = tx.apply(ctx, app, transition{next: "cancelled", actor: "guest", reason: reason}, now)
			if errors.Is(err, errTransitionGuard) {
				return nil, ErrCannotCancelPastSlot
			}
		} else if app.Status == "pending" {
			event := transition{next: "expired", actor: "system", reason: "انقضای مهلت ۲ ساعته تأیید نوبت"}
			var updated bookingdb.Appointment
			updated, err = tx.apply(ctx, app, event, now)
			if err == nil {
				app = updated
			} else if errors.Is(err, errTransitionGuard) {
				err = nil // The hold has not expired.
			}
		}
		if err != nil {
			return nil, err
		}
		return &AppointmentResult{
			ID: fromPgUUID(app.ID), TherapistID: fromPgUUID(app.TherapistID), SlotID: fromPgUUID(app.SlotID),
			GuestName: app.GuestName, GuestLookupHash: app.GuestLookupHash, Status: app.Status,
			SessionMode: app.SessionMode, ExpiresAt: app.ExpiresAt.Time, StartsAt: slot.StartsAt.Time, EndsAt: slot.EndsAt.Time,
		}, nil
	})
}

func (s *Service) expireTenantAppointments(ctx context.Context, tenantID uuid.UUID, now time.Time) (int, error) {
	const maxExpiredAppointmentsPerBatch = 50
	candidates, err := runAppointmentTx(ctx, s, tenantID, func(tx appointmentTx) ([]bookingdb.Appointment, error) {
		return tx.queries.ListExpiredPendingAppointments(ctx, bookingdb.ListExpiredPendingAppointmentsParams{
			TenantID: toPgUUID(tx.tenant), ExpiresAt: toPgTimestamptz(now),
		})
	})
	if err != nil {
		return 0, err
	}
	if len(candidates) > maxExpiredAppointmentsPerBatch {
		candidates = candidates[:maxExpiredAppointmentsPerBatch]
	}
	count := 0
	for _, candidate := range candidates {
		if ctx.Err() != nil {
			return count, ctx.Err()
		}
		applied, err := runAppointmentTx(ctx, s, tenantID, func(tx appointmentTx) (bool, error) {
			app, err := tx.lockAppointment(ctx, fromPgUUID(candidate.ID))
			if errors.Is(err, ErrAppointmentNotFound) {
				return false, nil
			}
			if err != nil || app.Status != "pending" {
				return false, err
			}
			if _, err := tx.lockSlot(ctx, app); err != nil {
				return false, err
			}
			event := transition{next: "expired", actor: "system", reason: "انقضای مهلت ۲ ساعته توسط Worker"}
			_, err = tx.apply(ctx, app, event, now)
			if errors.Is(err, errTransitionGuard) {
				return false, nil
			}
			return err == nil, err
		})
		if err != nil {
			return count, err
		}
		if applied {
			count++
		}
	}
	return count, nil
}
