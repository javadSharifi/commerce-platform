import type { PublicAppointmentResponse, PublicAppointmentSlot } from '@psychology/api-client';
import { tehranDay } from './booking-date';

export interface SlotsSnapshot {
  therapistId: string;
  fromDate: string;
  items: PublicAppointmentSlot[];
}

export interface SlotsRequestScope {
  requestId: number;
  therapistId: string;
  fromDate: string;
}

export function isMatchingSlotsScope(
  snapshot: SlotsSnapshot,
  therapistId: string,
  fromDate: string,
): boolean {
  return Boolean(therapistId && fromDate) &&
    snapshot.therapistId === therapistId &&
    snapshot.fromDate === fromDate;
}

export function shouldAcceptSlotsResponse(
  activeRequest: SlotsRequestScope | null,
  responseScope: SlotsRequestScope,
): boolean {
  if (!activeRequest) return false;
  return (
    activeRequest.requestId === responseScope.requestId &&
    activeRequest.therapistId === responseScope.therapistId &&
    activeRequest.fromDate === responseScope.fromDate
  );
}

export function deriveSlotViews(
  snapshot: SlotsSnapshot,
  therapistId: string,
  selectedDate: string,
  filterByDate: boolean,
  nowMs: number = Date.now(),
): {
  currentSlots: PublicAppointmentSlot[];
  dateFilteredSlots: PublicAppointmentSlot[];
  displayedSlots: PublicAppointmentSlot[];
} {
  if (!isMatchingSlotsScope(snapshot, therapistId, selectedDate)) {
    return { currentSlots: [], dateFilteredSlots: [], displayedSlots: [] };
  }
  const currentSlots = snapshot.items.filter(
    (slot) =>
      slot.therapist_id === therapistId &&
      Number.isFinite(Date.parse(slot.starts_at)) &&
      Date.parse(slot.starts_at) > nowMs,
  );
  const dateFilteredSlots = currentSlots.filter(
    (slot) => tehranDay(new Date(slot.starts_at)) === selectedDate,
  );
  return {
    currentSlots,
    dateFilteredSlots,
    displayedSlots: filterByDate ? dateFilteredSlots : currentSlots,
  };
}

export function isSlotAvailableInList(
  slot: PublicAppointmentSlot | null,
  displayedSlots: PublicAppointmentSlot[],
): boolean {
  if (!slot) return false;
  return displayedSlots.some((item) => item.id === slot.id && item.status === 'available');
}

export function isValidPendingAppointment(
  data: Partial<PublicAppointmentResponse> | null | undefined,
  expectedTherapistId: string,
  expectedSlotId: string,
): data is PublicAppointmentResponse {
  return Boolean(
    data &&
      data.status === 'pending' &&
      typeof data.id === 'string' &&
      data.id.length > 0 &&
      data.slot_id === expectedSlotId &&
      data.therapist_id === expectedTherapistId,
  );
}
