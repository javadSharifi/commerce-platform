import {
  createCalendar,
  DateFormatter,
  fromDate,
  parseDate,
  toCalendar,
  toCalendarDate,
  toTimeZone,
  today,
  getLocalTimeZone,
  type CalendarDate,
  type DateValue,
} from '@internationalized/date';

const clinicTimeZone = 'Asia/Tehran';
const isoDateOrTimestamp = /^(\d{4}-\d{2}-\d{2})(?:T(?:[01]\d|2[0-3]):[0-5]\d(?::[0-5]\d(?:\.\d+)?)?(Z|[+-]\d{2}:?\d{2})?)?$/;

function parseISOValue(input: string) {
  const value = input.trim();
  const match = isoDateOrTimestamp.exec(value);
  if (!match) return null;

  const date = parseDate(match[1]);
  if (!match[2]) return { date };
  const timestamp = new Date(value);
  return Number.isNaN(timestamp.getTime()) ? null : { date, timestamp };
}

function getDisplayDate(input: string | Date | DateValue): CalendarDate | null {
  if (typeof input === 'string') {
    const parsed = parseISOValue(input);
    if (!parsed) return null;
    if (!parsed.timestamp) return parsed.date;
    input = parsed.timestamp;
  }
  if (input instanceof Date) {
    return Number.isNaN(input.getTime()) ? null : toCalendarDate(fromDate(input, clinicTimeZone));
  }
  return toCalendarDate('timeZone' in input ? toTimeZone(input, clinicTimeZone) : input);
}

/**
 * Converts a CalendarDate or DateValue from any calendar system (Persian, Gregorian, etc.)
 * to standard ISO-8601 date string (YYYY-MM-DD) for database storage and API requests.
 */
export function toISODateString(date: DateValue | null | undefined): string {
  if (!date) return '';
  try {
    const gregDate = toCalendar(toCalendarDate(date), createCalendar('gregory'));
    return gregDate.toString();
  } catch {
    return '';
  }
}

/**
 * Parses the written ISO day for a date field, including when input has a valid time.
 * Returns null for missing or invalid input.
 */
export function parseISODate(isoStr: string | null | undefined): CalendarDate | null {
  if (!isoStr) return null;
  try {
    return parseISOValue(isoStr)?.date ?? null;
  } catch {
    return null;
  }
}

export interface FormatPersianDateOptions {
  style?: 'full' | 'long' | 'medium' | 'short';
}

/**
 * Formats a calendar day as a Persian (Jalali) date. Instants use the clinic's
 * Tehran day. Missing or invalid input produces an empty label.
 */
export function formatPersianDate(
  input: string | Date | DateValue | null | undefined,
  options: FormatPersianDateOptions = {}
): string {
  if (!input) return '';
  try {
    const date = getDisplayDate(input);
    if (!date) return '';
    const formatter = new DateFormatter('fa-IR-u-ca-persian', {
      dateStyle: options.style || 'long',
      timeZone: 'UTC',
    });
    // Intl requires a Date. Use the same zone on both sides to preserve the calendar day.
    return formatter.format(date.toDate('UTC'));
  } catch {
    return '';
  }
}

/**
 * Converts a display date to the Persian calendar, using Tehran for instants.
 */
export function toPersianCalendarDate(
  input: string | Date | DateValue | null | undefined
): CalendarDate | null {
  if (!input) return null;
  try {
    const date = getDisplayDate(input);
    return date ? toCalendar(date, createCalendar('persian')) : null;
  } catch {
    return null;
  }
}

/**
 * Returns today's date in the Persian calendar.
 */
export function getTodayPersian(timeZone: string = getLocalTimeZone()): CalendarDate {
  return toCalendar(today(timeZone), createCalendar('persian'));
}
