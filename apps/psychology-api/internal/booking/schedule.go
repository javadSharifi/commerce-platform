package booking

import (
	"context"
	"errors"
	"fmt"
	"time"

	"psychology/api/internal/auth"
	"psychology/api/internal/booking/bookingdb"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type calendar struct {
	Querier
	tx        *bookingdb.Queries
	therapist bookingdb.Therapist
}

func withCalendar[T any](ctx context.Context, s *Service, tenantID, therapistID uuid.UUID, write bool, work func(calendar) (T, error)) (T, error) {
	use := func(q Querier, tx *bookingdb.Queries) (T, error) {
		var empty T
		var th bookingdb.Therapist
		var err error
		tenant, id := toPgUUID(tenantID), toPgUUID(therapistID)
		if tx != nil && write {
			// Booking inserts also reference the therapist. NO KEY UPDATE lets their FK checks proceed.
			th, err = tx.LockScheduleTherapist(ctx, bookingdb.LockScheduleTherapistParams{TenantID: tenant, ID: id})
		} else {
			th, err = q.GetTherapistByID(ctx, bookingdb.GetTherapistByIDParams{TenantID: tenant, ID: id})
		}
		if errors.Is(err, pgx.ErrNoRows) {
			return empty, ErrTherapistNotFound
		}
		if err != nil {
			return empty, fmt.Errorf("load schedule therapist: %w", err)
		}
		if role, _ := auth.RoleFromContext(ctx); role == "therapist" {
			if user, ok := auth.UserFromContext(ctx); !ok || th.UserID != toPgUUID(user.ID) {
				return empty, ErrUnauthorizedTherapist
			}
		}
		return work(calendar{Querier: q, tx: tx, therapist: th})
	}
	if s.appointmentStore == nil {
		return use(s.queries, nil)
	}
	return runAppointmentTx(ctx, s, tenantID, func(tx appointmentTx) (T, error) {
		return use(tx.queries, tx.queries)
	})
}

func (c calendar) invalidateSlots(ctx context.Context, from, until pgtype.Timestamptz) error {
	var err error
	if c.tx != nil {
		err = c.tx.InvalidateScheduleSlots(ctx, bookingdb.InvalidateScheduleSlotsParams{
			TenantID: c.therapist.TenantID, TherapistID: c.therapist.ID, RangeStart: from, RangeEnd: until,
		})
	} else {
		err = c.DeleteFutureAvailableSlots(ctx, bookingdb.DeleteFutureAvailableSlotsParams{
			TenantID: c.therapist.TenantID, TherapistID: c.therapist.ID, StartsAt: toPgTimestamptz(time.Now()),
		})
	}
	if err != nil {
		return fmt.Errorf("invalidate schedule slots: %w", err)
	}
	return nil
}

func (c calendar) invalidateExceptionDay(ctx context.Context, date time.Time, loc *time.Location) error {
	year, month, day := date.Date()
	start := time.Date(year, month, day, 0, 0, 0, 0, loc)
	return c.invalidateSlots(ctx, toPgTimestamptz(start), toPgTimestamptz(start.AddDate(0, 0, 1)))
}

func calendarTime(day time.Time, micros int64) time.Time {
	hour, minute, second := parseMicrosecondsToTime(micros)
	return time.Date(day.Year(), day.Month(), day.Day(), hour, minute, second, 0, day.Location())
}

type slotRange struct{ start, end time.Time }

func (r slotRange) overlaps(other slotRange) bool {
	return r.start.Before(other.end) && r.end.After(other.start)
}

func overlapsAny(slot slotRange, ranges []slotRange) bool {
	for _, other := range ranges {
		if slot.overlaps(other) {
			return true
		}
	}
	return false
}

func (c calendar) generate(ctx context.Context, from, to time.Time) (*GenerateSlotsResult, error) {
	tenant, therapist := c.therapist.TenantID, c.therapist.ID
	hours, err := c.ListWorkingHoursByTherapist(ctx, bookingdb.ListWorkingHoursByTherapistParams{TenantID: tenant, TherapistID: therapist})
	if err != nil {
		return nil, fmt.Errorf("list working hours: %w", err)
	}
	hoursByDay := make(map[int16][]bookingdb.TherapistWorkingHour)
	for _, hour := range hours {
		if hour.IsActive {
			hoursByDay[hour.DayOfWeek] = append(hoursByDay[hour.DayOfWeek], hour)
		}
	}
	exceptions, err := c.ListScheduleExceptionsByTherapist(ctx, bookingdb.ListScheduleExceptionsByTherapistParams{TenantID: tenant, TherapistID: therapist})
	if err != nil {
		return nil, fmt.Errorf("list exceptions: %w", err)
	}
	closedDays := make(map[string]bool)
	blocks := make(map[string][]slotRange)
	for _, ex := range exceptions {
		key := ex.Date.Time.Format(time.DateOnly)
		year, month, day := ex.Date.Time.Date()
		date := time.Date(year, month, day, 0, 0, 0, 0, from.Location())
		if ex.StartTime.Valid && ex.EndTime.Valid {
			blocks[key] = append(blocks[key], slotRange{calendarTime(date, ex.StartTime.Microseconds), calendarTime(date, ex.EndTime.Microseconds)})
		} else if ex.IsUnavailable {
			closedDays[key] = true
		}
	}
	insert := c.generateSlot
	if c.tx == nil {
		insert, err = c.generateWithoutStore(ctx, from, to.AddDate(0, 0, 1))
		if err != nil {
			return nil, err
		}
	}
	duration := time.Duration(c.therapist.SessionDurationMinutes) * time.Minute
	if duration <= 0 {
		duration = 45 * time.Minute
	}
	result := &GenerateSlotsResult{}
	now := time.Now()
	for day := from; !day.After(to); day = day.AddDate(0, 0, 1) {
		key := day.Format(time.DateOnly)
		if closedDays[key] {
			continue
		}
		for _, hour := range hoursByDay[GoWeekdayToDayOfWeek(day.Weekday())] {
			end := calendarTime(day, hour.EndTime.Microseconds)
			for start := calendarTime(day, hour.StartTime.Microseconds); !start.Add(duration).After(end); start = start.Add(duration) {
				slot := slotRange{start, start.Add(duration)}
				if !start.After(now) || overlapsAny(slot, blocks[key]) {
					result.SkippedCount++
					continue
				}
				created, err := insert(ctx, slot)
				if err != nil {
					return nil, fmt.Errorf("generate schedule slot: %w", err)
				}
				if created {
					result.GeneratedCount++
				} else {
					result.SkippedCount++
				}
			}
		}
	}
	return result, nil
}

func (c calendar) generateSlot(ctx context.Context, slot slotRange) (bool, error) {
	rows, err := c.tx.GenerateScheduleSlot(ctx, bookingdb.GenerateScheduleSlotParams{
		TenantID: c.therapist.TenantID, TherapistID: c.therapist.ID,
		StartsAt: toPgTimestamptz(slot.start), EndsAt: toPgTimestamptz(slot.end),
	})
	return rows == 1, err
}

func (c calendar) generateWithoutStore(ctx context.Context, from, to time.Time) (func(context.Context, slotRange) (bool, error), error) {
	slots, err := c.ListSlotsByTherapist(ctx, bookingdb.ListSlotsByTherapistParams{
		TenantID: c.therapist.TenantID, TherapistID: c.therapist.ID,
		StartsAt: toPgTimestamptz(from), EndsAt: toPgTimestamptz(to),
	})
	if err != nil {
		return nil, fmt.Errorf("list existing slots: %w", err)
	}
	existing := make([]slotRange, 0, len(slots))
	for _, slot := range slots {
		existing = append(existing, slotRange{slot.StartsAt.Time, slot.EndsAt.Time})
	}
	return func(ctx context.Context, slot slotRange) (bool, error) {
		if overlapsAny(slot, existing) {
			return false, nil
		}
		_, err := c.CreateAppointmentSlot(ctx, bookingdb.CreateAppointmentSlotParams{
			TenantID: c.therapist.TenantID, TherapistID: c.therapist.ID,
			StartsAt: toPgTimestamptz(slot.start), EndsAt: toPgTimestamptz(slot.end), Status: "available",
		})
		if err != nil {
			return false, err
		}
		existing = append(existing, slot)
		return true, nil
	}, nil
}
