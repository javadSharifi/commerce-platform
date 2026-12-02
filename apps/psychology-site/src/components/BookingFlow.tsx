import React, { useState, useEffect, useRef } from 'react';
import { PersianDatePicker, formatPersianDate, Modal } from '@psychology/ui';

import type {
  PublicTherapistItem,
  PublicAppointmentSlot,
  PublicAppointmentResponse,
  SessionMode,
} from '@psychology/api-client';
import {
  deriveSlotViews,
  isSlotAvailableInList,
  isValidPendingAppointment,
  shouldAcceptSlotsResponse,
  type SlotsRequestScope,
  type SlotsSnapshot,
} from '../lib/booking-state';

type SlotItem = PublicAppointmentSlot;

export interface BookingFlowProps {
  therapists: PublicTherapistItem[];
  initialTherapistId?: string;
  hasPreselectedTherapist?: boolean;
  initialSlotId?: string;
  initialSessionMode?: SessionMode;
  initialSlots: SlotItem[];
  initialDate: string;
  today: string;
  initialSlotsUnavailable?: boolean;
  clinicAddress?: string;
  clinicPhone?: string;
  officeHours?: string;
}

const MEDIA_UUID_RE = /^[a-f0-9]{8}(?:-[a-f0-9]{4}){3}-[a-f0-9]{12}$/i;

function therapistAvatarUrl(id?: string | null): string | undefined {
  if (!id || !MEDIA_UUID_RE.test(id)) return undefined;
  return `/v1/public/media/${id}/image`;
}

function parseIsoCivilDate(isoDate: string): Date | null {
  const m = /^(\d{4})-(\d{2})-(\d{2})$/.exec(isoDate);
  if (!m) return null;
  const year = Number(m[1]);
  const month = Number(m[2]);
  const day = Number(m[3]);
  const d = new Date(Date.UTC(year, month - 1, day));
  if (d.getUTCFullYear() !== year || d.getUTCMonth() !== month - 1 || d.getUTCDate() !== day) {
    return null;
  }
  return d;
}

function addDaysToIsoDate(isoDate: string, days: number): string | null {
  const d = parseIsoCivilDate(isoDate);
  if (!d) return null;
  const next = new Date(Date.UTC(d.getUTCFullYear(), d.getUTCMonth(), d.getUTCDate() + days));
  const y = String(next.getUTCFullYear()).padStart(4, '0');
  const m = String(next.getUTCMonth() + 1).padStart(2, '0');
  const day = String(next.getUTCDate()).padStart(2, '0');
  return `${y}-${m}-${day}`;
}

function formatPersianWeekday(isoDate: string): string {
  const d = parseIsoCivilDate(isoDate);
  if (!d) return '';
  try {
    return new Intl.DateTimeFormat('fa-IR-u-ca-persian', {
      timeZone: 'UTC',
      weekday: 'long',
    }).format(d);
  } catch {
    return '';
  }
}

function formatPersianShortDay(isoDate: string): string {
  const d = parseIsoCivilDate(isoDate);
  if (!d) return '';
  try {
    return new Intl.DateTimeFormat('fa-IR-u-ca-persian', {
      timeZone: 'UTC',
      day: 'numeric',
      month: 'long',
    }).format(d);
  } catch {
    return '';
  }
}

function formatTehranDateStr(dateStr: string): string {
  const ts = Date.parse(dateStr);
  if (!Number.isFinite(ts)) return '';
  try {
    return new Intl.DateTimeFormat('fa-IR-u-ca-persian', {
      timeZone: 'Asia/Tehran',
      weekday: 'long',
      month: 'long',
      day: 'numeric',
    }).format(new Date(ts));
  } catch {
    return '';
  }
}

function formatTehranTimeStr(dateStr: string): string {
  const ts = Date.parse(dateStr);
  if (!Number.isFinite(ts)) return '';
  try {
    return new Intl.DateTimeFormat('fa-IR', {
      timeZone: 'Asia/Tehran',
      hour: '2-digit',
      minute: '2-digit',
    }).format(new Date(ts));
  } catch {
    return '';
  }
}

export const BookingFlow: React.FC<BookingFlowProps> = ({
  therapists,
  initialTherapistId: propInitialTherapistId,
  hasPreselectedTherapist = false,
  initialSlotId: propInitialSlotId,
  initialSessionMode: propInitialSessionMode,
  initialSlots,
  initialDate,
  today,
  initialSlotsUnavailable,
  clinicAddress,
  clinicPhone,
  officeHours,
}) => {
  const initialTherapist =
    therapists.find((th) => th.id === propInitialTherapistId) ?? therapists[0];
  const initialTherapistId = initialTherapist?.id ?? '';
  const initialSlotObj = propInitialSlotId
    ? initialSlots.find(
        (s) =>
          s.id === propInitialSlotId &&
          s.therapist_id === initialTherapistId &&
          s.status === 'available' &&
          Date.parse(s.starts_at) > Date.now(),
      ) ?? null
    : null;
  const [selectedTherapistId, setSelectedTherapistId] = useState(initialTherapistId);
  const [showAllTherapists, setShowAllTherapists] = useState(!hasPreselectedTherapist);
  const [sessionMode, setSessionMode] = useState<SessionMode>(
    propInitialSessionMode === 'online' && initialTherapist?.supports_online !== false
      ? 'online'
      : 'in_person'
  );
  const [selectedDate, setSelectedDate] = useState(initialDate);
  const [slotsSnapshot, setSlotsSnapshot] = useState<SlotsSnapshot>({
    therapistId: initialTherapistId,
    fromDate: initialDate,
    items: initialSlots,
  });
  const [loading, setLoading] = useState<boolean>(false);
  const [filterByDate, setFilterByDate] = useState<boolean>(true);

  // Modal State
  const [selectedSlot, setSelectedSlot] = useState<SlotItem | null>(initialSlotObj);
  const [isModalOpen, setIsModalOpen] = useState<boolean>(false);
  const [guestName, setGuestName] = useState<string>('');
  const [guestPhone, setGuestPhone] = useState<string>('');
  const [submitting, setSubmitting] = useState<boolean>(false);
  const [modalAlert, setModalAlert] = useState<string | null>(null);
  const [slotsUnavailable, setSlotsUnavailable] = useState(Boolean(initialSlotsUnavailable));
  const [rejected, setRejected] = useState(false);
  const [refresh, setRefresh] = useState(0);
  const inFlight = useRef(false);
  const slotsRequestSeq = useRef(0);
  const activeSlotsRequest = useRef<SlotsRequestScope | null>(null);
  const submitController = useRef<AbortController | null>(null);
  const continueButton = useRef<HTMLButtonElement>(null);

  const selectedTherapist = therapists.find(th => th.id === selectedTherapistId);
  const onlineSupported = selectedTherapist?.supports_online !== false;
  const sessionModeLabel = sessionMode === 'online' ? 'آنلاین (تصویری / صوتی)' : 'حضوری در کلینیک';

  useEffect(() => {
    return () => {
      submitController.current?.abort();
    };
  }, []);

  useEffect(() => {
    if (!selectedTherapistId || !selectedDate) {
      activeSlotsRequest.current = null;
      setLoading(false);
      setSlotsUnavailable(false);
      return;
    }
    const controller = new AbortController();
    const requestScope: SlotsRequestScope = {
      requestId: ++slotsRequestSeq.current,
      therapistId: selectedTherapistId,
      fromDate: selectedDate,
    };
    activeSlotsRequest.current = requestScope;
    setLoading(true);
    setSlotsUnavailable(false);
    const query = new URLSearchParams({ from_date: selectedDate });
    fetch(`/v1/public/therapists/${encodeURIComponent(selectedTherapistId)}/slots?${query}`, {
      signal: controller.signal, cache: 'no-store',
    }).then(async res => {
      const data = res.ok ? await res.json() : undefined;
      if (!Array.isArray(data)) throw new Error('Slot request unsuccessful');
      if (controller.signal.aborted || !shouldAcceptSlotsResponse(activeSlotsRequest.current, requestScope)) return;
      setSlotsSnapshot({
        therapistId: requestScope.therapistId,
        fromDate: requestScope.fromDate,
        items: data,
      });
    }).catch(err => {
      if (controller.signal.aborted || !shouldAcceptSlotsResponse(activeSlotsRequest.current, requestScope)) return;
      console.error('Public slots unavailable', err);
      setSlotsSnapshot({
        therapistId: requestScope.therapistId,
        fromDate: requestScope.fromDate,
        items: [],
      });
      setSlotsUnavailable(true);
    }).finally(() => {
      if (!controller.signal.aborted && shouldAcceptSlotsResponse(activeSlotsRequest.current, requestScope)) {
        setLoading(false);
      }
    });
    return () => controller.abort();
  }, [selectedTherapistId, selectedDate, refresh]);

  const { currentSlots, dateFilteredSlots, displayedSlots } = deriveSlotViews(
    slotsSnapshot,
    selectedTherapistId,
    selectedDate,
    filterByDate,
  );

  useEffect(() => {
    if (!isModalOpen && selectedSlot && !isSlotAvailableInList(selectedSlot, displayedSlots)) {
      setSelectedSlot(null);
      setRejected(false);
    }
  }, [displayedSlots, isModalOpen, selectedSlot]);

  const clearSelection = (nextTherapistId: string, nextDate: string) => {
    setSlotsSnapshot({ therapistId: nextTherapistId, fromDate: nextDate, items: [] });
    setSelectedSlot(null);
    setRejected(false);
    setModalAlert(null);
    setIsModalOpen(false);
    setSlotsUnavailable(false);
    setLoading(Boolean(nextTherapistId && nextDate));
  };
  const selectTherapist = (id: string) => {
    if (id === selectedTherapistId || inFlight.current) return;
    const nextTherapist = therapists.find((th) => th.id === id);
    if (nextTherapist?.supports_online === false && sessionMode === 'online') {
      setSessionMode('in_person');
    }
    clearSelection(id, selectedDate);
    setSelectedTherapistId(id);
  };

  const handleDateChange = (date: string) => {
    if (date === selectedDate || inFlight.current) return;
    clearSelection(selectedTherapistId, date);
    setSelectedDate(date);
    setFilterByDate(true);
  };

  const handleSlotClick = (slot: SlotItem) => {
    setSelectedSlot(slot);
    setModalAlert(null);
    setRejected(false);
  };

  const handleCloseModal = () => {
    if (inFlight.current) return;
    setIsModalOpen(false);
    if (rejected) setSelectedSlot(null);
    setGuestName('');
    setGuestPhone('');
    setModalAlert(null);
    requestAnimationFrame(() => {
      if (!continueButton.current?.disabled) continueButton.current?.focus();
      else document.querySelector<HTMLElement>('.therapist-card[aria-pressed="true"]')?.focus();
    });
  };

  const handleSubmitBooking = async (e: React.SyntheticEvent) => {
    e.preventDefault();
    if (!selectedSlot || inFlight.current || rejected ||
        !isSlotAvailableInList(selectedSlot, displayedSlots)) return;
    if (!guestName.trim()) {
      setModalAlert('نام و نام خانوادگی را وارد کنید.');
      return;
    }
    if (!guestPhone.trim()) {
      setModalAlert('شماره تلفن همراه را وارد کنید.');
      return;
    }
    const requestTherapistId = selectedTherapistId;
    const requestDate = selectedDate;
    const requestSlot = selectedSlot;
    inFlight.current = true;
    submitController.current?.abort();
    const controller = new AbortController();
    submitController.current = controller;

    setSubmitting(true);
    setModalAlert(null);

    try {
      const res = await fetch('/v1/public/appointments', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        signal: controller.signal,
        body: JSON.stringify({
          therapist_id: requestTherapistId,
          slot_id: requestSlot.id,
          guest_name: guestName.trim(),
          guest_phone: guestPhone.trim(),
          session_mode: sessionMode,
        }),
      });

      if (controller.signal.aborted) return;

      if (res.status === 201) {
        const data: Partial<PublicAppointmentResponse> = await res.json().catch(() => ({}));
        if (controller.signal.aborted) return;
        if (!isValidPendingAppointment(data, requestTherapistId, requestSlot.id)) {
          setModalAlert('نتیجهٔ ثبت نوبت قابل تأیید نیست.');
          setRejected(true);
          return;
        }
        if (data.guest_lookup_hash) {
          try {
            const secure = window.location.protocol === 'https:' ? '; Secure' : '';
            document.cookie = `appointment_lookup_${encodeURIComponent(data.id)}=${encodeURIComponent(data.guest_lookup_hash)}; Path=/; Max-Age=2592000; SameSite=Lax${secure}`;
            document.cookie = `appointment_lookup=${encodeURIComponent(data.guest_lookup_hash)}; Path=/; Max-Age=2592000; SameSite=Lax${secure}`;
          } catch (e) {
            console.warn('Could not store appointment continuation cookie', e);
          }
        }
        window.location.assign(`/appointments/${encodeURIComponent(data.id)}`);
        return;
      }

      const errData = await res.json().catch(() => ({}));
      if (controller.signal.aborted) return;
      if (res.status === 409 || errData.code === 'SLOT_IN_PAST' || errData.code === 'SLOT_NOT_FOUND') {
        setRejected(true);
        setSlotsSnapshot({ therapistId: requestTherapistId, fromDate: requestDate, items: [] });
        setRefresh(value => value + 1);
        setModalAlert(
          'متأسفانه این سانس هم‌اکنون رزرو شده یا در دست هماهنگی با متقاضی دیگری است. لطفاً سانس آزاد دیگری را انتخاب فرمایید.'
        );
      } else if (res.status === 429) {
        setModalAlert(
          'تعداد درخواست‌های شما بیش از حد مجاز است. لطفاً چند دقیقه بعد مجدداً تلاش کنید.'
        );
      } else if (errData.code === 'INVALID_PHONE') {
        setModalAlert(
          'شماره موبایل واردشده نامعتبر است. لطفاً شماره صحیح ۱۱ رقمی (مثلاً ۰۹۱۲۳۴۵۶۷۸۹) وارد کنید.'
        );
      } else {
        setModalAlert(errData.message || 'خطا در ثبت نوبت. لطفاً دوباره تلاش فرمایید.');
      }
    } catch (err) {
      if (controller.signal.aborted) return;
      console.error('Failed to submit appointment:', err);
      setModalAlert('خطای ارتباط با سرور. لطفاً اتصال اینترنت خود را بررسی کنید.');
    } finally {
      if (submitController.current === controller) {
        submitController.current = null;
      }
      inFlight.current = false;
      setSubmitting(false);
    }
  };

  const quickDays = [0, 1, 2, 3]
    .map((offset) => addDaysToIsoDate(today, offset))
    .filter((d): d is string => Boolean(d));

  return (
    <div className="grid w-full min-w-0 items-start gap-8 lg:grid-cols-12">
      <div className="min-w-0 flex flex-col gap-6 lg:col-span-8">
      {/* Step 1: Selected Therapist & Session Mode */}
      {(() => {
        const visibleTherapists = !showAllTherapists && selectedTherapist ? [selectedTherapist] : therapists;
        return (
          <section className="rounded-2xl bg-base-100 border border-base-300/60 p-5 sm:p-7 flex flex-col gap-5 shadow-xs">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <div className="flex items-center gap-2.5">
                <span className="inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-full bg-primary text-xs font-bold text-primary-content">
                  ۱
                </span>
                <h2 className="text-base sm:text-lg font-bold text-base-content">
                  {!showAllTherapists && selectedTherapist ? 'درمانگر انتخاب‌شده' : 'انتخاب درمانگر'}
                </h2>
              </div>
              {!showAllTherapists && therapists.length > 1 ? (
                <button
                  type="button"
                  id="change-therapist-btn"
                  onClick={() => setShowAllTherapists(true)}
                  className="inline-flex items-center gap-1.5 text-xs sm:text-sm font-semibold text-primary hover:text-secondary transition-colors cursor-pointer focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary rounded-md px-2 py-1"
                >
                  <svg xmlns="http://www.w3.org/2000/svg" className="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" aria-hidden="true">
                    <path strokeLinecap="round" strokeLinejoin="round" strokeWidth="2" d="M7.5 21 3 16.5m0 0L7.5 12M3 16.5h13.5m0-13.5L21 7.5m0 0L16.5 12M21 7.5H7.5" />
                  </svg>
                  <span>تغییر درمانگر ({therapists.length} درمانگر)</span>
                </button>
              ) : (
                <span className="text-xs text-base-content/60">
                  {therapists.length} درمانگر فعال
                </span>
              )}
            </div>

            <div
              className={`grid grid-cols-1 gap-3.5 ${visibleTherapists.length > 1 ? 'sm:grid-cols-2' : ''}`}
              id="therapist-list"
            >
              {visibleTherapists.map((th) => {
                const isSelected = th.id === selectedTherapistId;
                const avatarSrc = therapistAvatarUrl(th.avatar_asset_id);
                return (
                  <div
                    key={th.id}
                    role="button"
                    tabIndex={0}
                    aria-pressed={isSelected}
                    onClick={() => selectTherapist(th.id)}
                    onKeyDown={(e) => {
                      if (e.key === 'Enter' || e.key === ' ') {
                        e.preventDefault();
                        selectTherapist(th.id);
                      }
                    }}
                    className={`therapist-card rounded-xl border p-4 cursor-pointer transition-all duration-150 flex flex-wrap items-center justify-between gap-3 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary focus-visible:ring-offset-2 ${
                      isSelected
                        ? 'border-primary/50 bg-base-200/70 ring-1 ring-primary/40'
                        : 'border-base-300/60 bg-base-200/35 hover:border-primary/35 hover:bg-base-200/60'
                    }`}
                    data-id={th.id}
                    data-name={th.name}
                    data-duration={th.session_duration_minutes}
                  >
                    <div className="flex items-center gap-3.5 min-w-0">
                      {avatarSrc ? (
                        <img
                          src={avatarSrc}
                          alt={th.name}
                          className="h-14 w-14 shrink-0 rounded-xl border border-base-300/50 object-cover object-top"
                        />
                      ) : (
                        <div className="flex h-14 w-14 shrink-0 items-center justify-center rounded-xl bg-primary/10 text-base font-bold text-primary border border-primary/20" aria-hidden="true">
                          {th.name.replace(/^دکتر\s+/, '').slice(0, 1)}
                        </div>
                      )}
                      <div className="min-w-0">
                        <div className="flex flex-wrap items-center gap-2 mb-1">
                          <div className="font-bold text-base text-base-content">
                            {th.name}
                          </div>
                          {isSelected && (
                            <span className="badge badge-secondary badge-sm text-[11px] font-medium shrink-0">
                              انتخاب‌شده
                            </span>
                          )}
                        </div>
                        <div className="text-xs font-medium text-primary line-clamp-1">
                          {th.title}
                        </div>
                      </div>
                    </div>

                    <div className="inline-flex items-center gap-1.5 rounded-full bg-base-100 border border-base-300/50 px-3 py-1.5 text-xs text-base-content/80 shrink-0">
                      <svg xmlns="http://www.w3.org/2000/svg" className="h-3.5 w-3.5 text-primary" fill="none" viewBox="0 0 24 24" stroke="currentColor" aria-hidden="true">
                        <path strokeLinecap="round" strokeLinejoin="round" strokeWidth="2" d="M12 6v6h4.5m4.5 0a9 9 0 1 1-18 0 9 9 0 0 1 18 0Z" />
                      </svg>
                      <span>مدت هر جلسه: <strong>{th.session_duration_minutes} دقیقه</strong></span>
                    </div>
                  </div>
                );
              })}
            </div>

            {/* Session Mode Selector */}
            <div className="border-t border-base-300/40 pt-4 flex flex-col md:flex-row md:items-center justify-between gap-4">
              <div className="min-w-0">
                <span className="block font-bold text-base-content text-sm sm:text-base">
                  شیوه برگزاری جلسه
                </span>
                <p className="text-xs text-base-content/70 mt-0.5">
                  {onlineSupported
                    ? 'امکان انتخاب جلسه حضوری در کلینیک یا مشاوره آنلاین وجود دارد.'
                    : 'این درمانگر در حال حاضر فقط نوبت حضوری ارائه می‌دهد.'}
                </p>
              </div>
              <div
                className="grid grid-cols-2 sm:inline-flex sm:flex-nowrap shrink-0 items-center gap-1 rounded-full bg-base-200 border border-base-300/50 p-1 w-full sm:w-auto"
                role="group"
                aria-label="شیوه برگزاری جلسه"
              >
                <button
                  type="button"
                  onClick={() => setSessionMode('in_person')}
                  aria-pressed={sessionMode === 'in_person'}
                  className={`inline-flex items-center justify-center gap-1.5 whitespace-nowrap rounded-full px-3.5 py-2 text-xs font-semibold transition-all cursor-pointer focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary ${
                    sessionMode === 'in_person'
                      ? 'bg-primary text-primary-content shadow-xs'
                      : 'text-base-content/75 hover:text-primary'
                  }`}
                >
                  <svg xmlns="http://www.w3.org/2000/svg" className="h-3.5 w-3.5 shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor" aria-hidden="true">
                    <path strokeLinecap="round" strokeLinejoin="round" strokeWidth="2" d="M15 10.5a3 3 0 1 1-6 0 3 3 0 0 1 6 0Z" />
                    <path strokeLinecap="round" strokeLinejoin="round" strokeWidth="2" d="M19.5 10.5c0 7.142-7.5 11.25-7.5 11.25S4.5 17.642 4.5 10.5a7.5 7.5 0 1 1 15 0Z" />
                  </svg>
                  <span>حضوری در کلینیک</span>
                </button>
                <button
                  type="button"
                  disabled={!onlineSupported}
                  onClick={() => setSessionMode('online')}
                  aria-pressed={sessionMode === 'online'}
                  className={`inline-flex items-center justify-center gap-1.5 whitespace-nowrap rounded-full px-3.5 py-2 text-xs font-semibold transition-all cursor-pointer disabled:opacity-45 disabled:cursor-not-allowed focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary ${
                    sessionMode === 'online'
                      ? 'bg-secondary text-secondary-content shadow-xs'
                      : 'text-base-content/75 hover:text-primary'
                  }`}
                >
                  <svg xmlns="http://www.w3.org/2000/svg" className="h-3.5 w-3.5 shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor" aria-hidden="true">
                    <path strokeLinecap="round" strokeLinejoin="round" strokeWidth="2" d="m15.75 10.5 4.72-4.72a.75.75 0 0 1 1.28.53v11.38a.75.75 0 0 1-1.28.53l-4.72-4.72M4.5 18.75h9a2.25 2.25 0 0 0 2.25-2.25v-9a2.25 2.25 0 0 0-2.25-2.25h-9A2.25 2.25 0 0 0 2.25 7.5v9a2.25 2.25 0 0 0 2.25 2.25Z" />
                  </svg>
                  <span>آنلاین (تصویری / صوتی)</span>
                </button>
              </div>
            </div>
          </section>
        );
      })()}

      {/* Step 2: Persian Calendar Date Filter + Quick Day Strip */}
      <section className="rounded-2xl bg-base-100 border border-base-300/60 p-5 sm:p-7 flex flex-col gap-5 shadow-xs">
        <div className="flex flex-col sm:flex-row justify-between items-start sm:items-center gap-4">
          <div className="flex items-start gap-2.5">
            <span className="inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-full bg-primary text-xs font-bold text-primary-content mt-0.5">
              ۲
            </span>
            <div>
              <label className="block font-bold text-base-content text-base sm:text-lg mb-0.5">
                انتخاب تاریخ مشاوره (تقویم هجری شمسی)
              </label>
              <p className="text-xs text-base-content/70">
                روز مورد نظر خود را برای مشاهده سانس‌های آزاد انتخاب کنید.
              </p>
            </div>
          </div>
          <div className="w-full sm:w-72">
            <PersianDatePicker
              value={selectedDate}
              minValue={today}
              onChange={handleDateChange}
              aria-label="تاریخ مشاوره"
              name="booking_preferred_date"
            />
          </div>
        </div>

        {quickDays.length > 0 && (
          <div className="grid grid-cols-2 sm:grid-cols-4 gap-2.5">
            {quickDays.map((isoDay) => {
              const isDaySelected = selectedDate === isoDay && filterByDate;
              return (
                <button
                  key={isoDay}
                  type="button"
                  onClick={() => handleDateChange(isoDay)}
                  aria-pressed={isDaySelected}
                  className={`rounded-xl p-3 text-center flex flex-col items-center gap-1 transition-colors cursor-pointer border focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary ${
                    isDaySelected
                      ? 'bg-primary text-primary-content border-primary shadow-xs'
                      : 'bg-base-200/60 text-base-content border-base-300/40 hover:bg-base-200'
                  }`}
                >
                  <span className="text-xs font-bold">{formatPersianWeekday(isoDay)}</span>
                  <span className={`text-[11px] ${isDaySelected ? 'text-primary-content/90' : 'text-base-content/70'}`}>
                    {formatPersianShortDay(isoDay)}
                  </span>
                </button>
              );
            })}
          </div>
        )}
      </section>

      {/* Step 3: Available Slots Section */}
      <section className="rounded-2xl bg-base-100 border border-base-300/60 p-5 sm:p-7 flex flex-col gap-5 shadow-xs">
        <div className="flex flex-wrap justify-between items-center gap-3">
          <div className="flex flex-wrap items-center gap-2.5">
            <span className="inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-full bg-primary text-xs font-bold text-primary-content">
              ۳
            </span>
            <label className="font-bold text-base-content text-base sm:text-lg">
              انتخاب سانس آزاد (به وقت تهران)
            </label>
            {filterByDate && dateFilteredSlots.length > 0 && (
              <span className="rounded-full bg-base-200 px-3 py-1 text-xs font-medium text-primary">
                فیلتر روز: {formatPersianDate(selectedDate)}
              </span>
            )}
          </div>
          <div className="flex items-center gap-3">
            {currentSlots.length > 0 && (
              <button
                type="button"
                id="toggle-date-filter-btn"
                onClick={() => { setSelectedSlot(null); setRejected(false); setFilterByDate(!filterByDate); }}
                className="btn btn-ghost btn-xs text-primary"
              >
                {filterByDate ? 'نمایش همه سانس‌ها' : 'فقط روز انتخابی'}
              </button>
            )}
          </div>
        </div>

        <div
          id="slots-container"
          className="min-h-[120px]"
        >
          {loading ? <p role="status" className="text-sm text-base-content/75 py-4">در حال دریافت سانس‌ها…</p> : slotsUnavailable ? (
            <div role="status" className="rounded-xl bg-base-200/60 p-5 text-sm">
              <p>دریافت سانس‌ها موقتاً ممکن نیست.</p>
              <button type="button" className="btn btn-outline btn-sm mt-3" onClick={() => setRefresh(value => value + 1)}>تلاش دوباره</button>
            </div>
          ) : displayedSlots.length === 0 ? (
            <div id="no-slots-msg" className="text-center text-base-content/65 py-8 text-sm rounded-xl bg-base-200/40 border border-base-300/40 px-4">
              {filterByDate && currentSlots.length > 0 ? (
                <div>
                  <p className="mb-3">
                    در تاریخ انتخابی ({formatPersianDate(selectedDate)}) سانس آزادی ثبت نشده است.
                  </p>
                  <button
                    type="button"
                    id="show-all-days-btn"
                    onClick={() => { setSelectedSlot(null); setRejected(false); setFilterByDate(false); }}
                    className="btn btn-outline btn-primary btn-xs rounded-full"
                  >
                    مشاهده سانس‌های موجود در روزهای دیگر ({currentSlots.length} سانس)
                  </button>
                </div>
              ) : (
                'در حال حاضر سانس بازی برای این درمانگر ثبت نشده است. لطفاً روزهای دیگر را بررسی فرمایید.'
              )}
            </div>
          ) : (
            <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-3.5" id="slots-grid">
              {displayedSlots.map((s) => {
                const isAvailable = s.status === 'available';
                if (!isAvailable) {
                  return (
                    <button
                      key={s.id}
                      type="button"
                      disabled
                      aria-disabled="true"
                      className="slot-btn slot-btn-unavailable border border-base-300/40 bg-base-200/70 text-base-content/50 rounded-xl p-4 text-center cursor-not-allowed transition-all duration-150 line-through opacity-70"
                      data-slot-id={s.id}
                      data-starts={s.starts_at}
                      data-ends={s.ends_at}
                      data-status={s.status}
                    >
                      <div className="text-xs font-medium mb-1">
                        {formatTehranDateStr(s.starts_at)} (تکمیل‌شده)
                      </div>
                      <div className="text-sm font-bold font-mono" dir="ltr">
                        {formatTehranTimeStr(s.starts_at)} – {formatTehranTimeStr(s.ends_at)}
                      </div>
                    </button>
                  );
                }
                const isSlotSelected = selectedSlot?.id === s.id;
                return (
                  <button
                    key={s.id}
                    type="button"
                    onClick={() => handleSlotClick(s)}
                    aria-pressed={isSlotSelected}
                    className={`slot-btn rounded-xl p-4 text-center cursor-pointer transition-all duration-150 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary focus-visible:ring-offset-2 ${
                      isSlotSelected
                        ? 'bg-secondary/15 border-2 border-secondary shadow-xs'
                        : 'bg-base-200/50 border border-base-300/60 hover:border-secondary hover:bg-secondary/5'
                    }`}
                    data-slot-id={s.id}
                    data-starts={s.starts_at}
                    data-ends={s.ends_at}
                    data-status={s.status}
                  >
                    <div className={`text-xs font-semibold mb-1 ${isSlotSelected ? 'text-secondary font-bold' : 'text-secondary'}`}>
                      {isSlotSelected ? 'انتخاب‌شده · ' : ''}{formatTehranDateStr(s.starts_at)}
                    </div>
                    <div className="text-sm font-bold text-base-content font-mono" dir="ltr">
                      {formatTehranTimeStr(s.starts_at)} – {formatTehranTimeStr(s.ends_at)}
                    </div>
                  </button>
                );
              })}
            </div>
          )}
        </div>
      </section>

      </div>

      <aside className="min-w-0 space-y-5 lg:col-span-4 lg:sticky lg:top-24">
        <section id="booking-summary" aria-labelledby="booking-summary-title"
          className="rounded-2xl bg-base-100 border border-base-300/60 p-6 shadow-xs flex flex-col gap-4">
          <h2 id="booking-summary-title" className="text-lg font-bold border-b border-base-300/40 pb-3">خلاصه نوبت انتخابی</h2>
          <dl className="grid grid-cols-[auto_1fr] gap-x-4 gap-y-3 text-sm [&_dt]:text-base-content/70">
            <dt>شیوهٔ جلسه</dt><dd className="font-semibold text-end">{sessionModeLabel}</dd>
            <dt>درمانگر</dt><dd className="font-semibold text-end">{selectedTherapist?.name}</dd>
            <dt>تاریخ</dt><dd className="font-semibold text-end">{formatPersianDate(selectedSlot && !rejected ? selectedSlot.starts_at : selectedDate) || 'انتخاب نشده'}</dd>
            <dt>سانس</dt><dd className="font-semibold text-end text-secondary">{selectedSlot && !rejected
              ? `${formatTehranTimeStr(selectedSlot.starts_at)} تا ${formatTehranTimeStr(selectedSlot.ends_at)}` : 'انتخاب نشده'}</dd>
          </dl>
          <button type="button" id="booking-continue" ref={continueButton} className="btn btn-secondary w-full rounded-full font-bold hover:btn-primary"
            disabled={!selectedSlot || rejected || loading} onClick={() => setIsModalOpen(true)}>
            ادامه و ثبت درخواست
          </button>
        </section>
        <section className="rounded-2xl bg-base-200/80 border border-base-300/40 p-5 text-sm leading-relaxed space-y-3">
          <div className="flex items-center gap-2 text-primary">
            <svg xmlns="http://www.w3.org/2000/svg" className="h-5 w-5 shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor" aria-hidden="true">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth="2" d="M9 12.75 11.25 15 15 9.75m-3-7.036A11.959 11.959 0 0 1 3.598 6 11.99 11.99 0 0 0 3 9.749c0 5.592 3.824 10.29 9 11.623 5.176-1.332 9-6.03 9-11.622 0-1.31-.21-2.571-.598-3.751h-.152c-3.196 0-6.1-1.248-8.25-3.285Z" />
            </svg>
            <h2 className="font-bold text-base-content">اصول رازداری و هماهنگی</h2>
          </div>
          <p className="text-base-content/80">پذیرش از شمارهٔ تماس برای هماهنگی و تأیید درخواست استفاده می‌کند.</p>
          {(clinicAddress || clinicPhone || officeHours) && (
            <div className="border-t border-base-300/40 pt-3 space-y-1.5 text-xs text-base-content/75">
              {clinicAddress && <p>{clinicAddress}</p>}
              {clinicPhone && <p>{clinicPhone}</p>}
              {officeHours && <p className="whitespace-pre-line">{officeHours}</p>}
            </div>
          )}
        </section>
      </aside>

      {/* 4. Booking Modal using shared Modal from @psychology/ui */}
      <Modal
        isOpen={isModalOpen && selectedSlot !== null}
        onOpenChange={(open) => {
          if (!open) {
            handleCloseModal();
          }
        }}
        title="تکمیل درخواست نوبت مشاوره"
        size="md"
        isDismissable={!submitting}
      >
        {selectedSlot && (
          <div id="booking-modal-content">
            {modalAlert && (
              <div
                id="modal-alert"
                role="alert"
                className="alert alert-error text-xs mb-4 leading-relaxed"
              >
                {modalAlert}
              </div>
            )}

            <div className="bg-base-200/50 border border-base-200 rounded-box p-4 mb-5 text-xs">
              <div className="mb-1.5 flex justify-between">
                <span className="text-base-content/60">درمانگر انتخابی:</span>
                <strong id="modal-therapist-name" className="text-base-content">
                  {selectedTherapist?.name || '-'}
                </strong>
              </div>
              <div className="mb-1.5 flex justify-between">
                <span className="text-base-content/60">شیوهٔ جلسه:</span>
                <strong id="modal-session-mode" className="text-base-content">
                  {sessionModeLabel}
                </strong>
              </div>
              <div className="flex justify-between">
                <span className="text-base-content/60">زمان نوبت:</span>
                <strong id="modal-slot-time" className="text-primary font-mono" dir="ltr">
                  {`${formatTehranDateStr(selectedSlot.starts_at)} (${formatTehranTimeStr(
                    selectedSlot.starts_at
                  )} تا ${formatTehranTimeStr(selectedSlot.ends_at)})`}
                </strong>
              </div>
            </div>

            <form id="booking-form" onSubmit={handleSubmitBooking} className="flex flex-col gap-3.5">
              <input type="hidden" id="selected-therapist-id" value={selectedTherapistId} />
              <input type="hidden" id="selected-slot-id" value={selectedSlot.id} />

              <div>
                <label
                  htmlFor="guest_name"
                  className="label-text text-xs font-semibold text-base-content block mb-1"
                >
                  نام و نام خانوادگی مراجع <span className="text-error">*</span>
                </label>
                <input
                  type="text"
                  id="guest_name"
                  autoFocus
                  autoComplete="name"
                  required
                  value={guestName}
                  onChange={(e) => setGuestName(e.target.value)}
                  placeholder="مثال: سارا محمدی"
                  className="input input-bordered w-full text-base-content bg-base-100 text-sm focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary focus-visible:ring-offset-1"
                />
              </div>

              <div>
                <label
                  htmlFor="guest_phone"
                  className="label-text text-xs font-semibold text-base-content block mb-1"
                >
                  شماره تلفن همراه (جهت هماهنگی نوبت) <span className="text-error">*</span>
                </label>
                <input
                  type="tel"
                  id="guest_phone"
                  autoComplete="tel-national"
                  required
                  dir="ltr"
                  value={guestPhone}
                  onChange={(e) => setGuestPhone(e.target.value)}
                  placeholder="۰۹۱۲۳۴۵۶۷۸۹"
                  className="input input-bordered w-full text-base-content bg-base-100 text-sm text-end focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary focus-visible:ring-offset-1"
                />
                <small className="block text-[11px] text-base-content/60 mt-1">
                  شماره همراه فقط جهت تماس پرسنل پذیرش استفاده شده و کاملاً محرمانه می‌ماند.
                </small>
              </div>

              <div className="flex gap-2 mt-2">
                <button
                  type="submit"
                  id="submit-booking-btn"
                  disabled={submitting || rejected || loading}
                  className="btn btn-primary btn-sm flex-1 font-bold focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary focus-visible:ring-offset-2"
                >
                  {submitting ? 'در حال ثبت...' : 'تأیید و ارسال درخواست نوبت'}
                </button>
                <button
                  type="button"
                  id="cancel-modal-btn"
                  disabled={submitting}
                  onClick={handleCloseModal}
                  className="btn btn-ghost btn-sm focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary focus-visible:ring-offset-2"
                >
                  انصراف
                </button>
              </div>
            </form>
          </div>
        )}
      </Modal>
    </div>
  );
};

export default BookingFlow;
