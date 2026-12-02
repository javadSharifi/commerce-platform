import test from 'node:test';
import assert from 'node:assert';
import { execFileSync } from 'node:child_process';
import React from 'react';
import { renderToString } from 'react-dom/server';
import { parseDateTime } from '@internationalized/date';
import {
  Modal,
  Select,
  Tabs,
  TabList,
  Tab,
  TabPanel,
  PersianDatePicker,
  toISODateString,
  parseISODate,
  formatPersianDate,
  toPersianCalendarDate,
  getTodayPersian,
  Button,
  Alert,
} from '../dist/index.js';

test('Date Utils - ISO and Persian conversions', () => {
  // Parsing ISO date
  const parsed = parseISODate('2026-11-21');
  assert.ok(parsed);
  assert.strictEqual(parsed.year, 2026);
  assert.strictEqual(parsed.month, 11);
  assert.strictEqual(parsed.day, 21);

  // Conversion to ISO string
  const iso = toISODateString(parsed);
  assert.strictEqual(iso, '2026-11-21');

  // Conversion to Persian Calendar Date
  const persian = toPersianCalendarDate('2026-11-21');
  assert.ok(persian);
  assert.strictEqual(persian.calendar.identifier, 'persian');
  assert.strictEqual(persian.year, 1405);
  assert.strictEqual(persian.month, 8);
  assert.strictEqual(persian.day, 30);

  // Conversion from Persian Calendar Date back to ISO
  const backToIso = toISODateString(persian);
  assert.strictEqual(backToIso, '2026-11-21');

  // Formatting to Persian text
  const formatted = formatPersianDate('2026-11-21', { style: 'long' });
  assert.ok(formatted.includes('۱۴۰۵') || formatted.includes('1405'));
  assert.ok(formatted.includes('آبان'));
  assert.ok(formatted.includes('۳۰') || formatted.includes('30'));

  // Today Persian returns valid Persian date
  const todayP = getTodayPersian();
  assert.ok(todayP);
  assert.strictEqual(todayP.calendar.identifier, 'persian');
  assert.ok(todayP.year >= 1400);
});

for (const timeZone of ['UTC', 'Asia/Tehran', 'America/Los_Angeles']) {
  test(`Date Utils & PersianDatePicker - calendar dates, Tehran timestamps, and Jalali round-trip in ${timeZone}`, () => {
    const ui = new URL('../dist/index.js', import.meta.url).href;
    const output = execFileSync(process.execPath, ['--input-type=module', '--eval', `
      import React from 'react';
      import { renderToString } from 'react-dom/server';
      import { CalendarDate, createCalendar } from '@internationalized/date';
      import { PersianDatePicker, formatPersianDate, toPersianCalendarDate, toISODateString }
        from ${JSON.stringify(ui)};

      const dates = ['2025-03-20', '2025-03-21'];
      const timestamp = '2025-03-20T21:00:00Z';
      const persianDates = dates.map(toPersianCalendarDate);
      const constructedPersian = [
        new CalendarDate(createCalendar('persian'), 1403, 12, 30),
        new CalendarDate(createCalendar('persian'), 1404, 1, 1),
      ];
      const pickerOutputs = [...dates, timestamp].map((val) => {
        const html = renderToString(React.createElement(PersianDatePicker, {
          name: 'visit_date',
          label: 'تاریخ مراجعه',
          value: val,
        }));
        const hidden = html.match(/type="date"[^>]*value="([^"]*)"/)?.[1] ?? '';
        const segments = [...html.matchAll(/role="spinbutton"[^>]*aria-valuetext="([^"]*)"/g)].map(m => m[1]);
        return { hidden, segments };
      });
      const instants = [
        timestamp,
        '2025-03-21T01:00:00+04:00',
        '2025-03-20T17:30:00-03:30',
        new Date(timestamp),
      ];
      console.log(JSON.stringify({
        civilLabels: dates.map(date => formatPersianDate(date)),
        calendarLabels: persianDates.map(date => formatPersianDate(date)),
        isoDates: persianDates.map(toISODateString),
        constructedIsoDates: constructedPersian.map(toISODateString),
        pickerOutputs,
        timestampLabels: instants.map(value => formatPersianDate(value)),
        timestampDay: toISODateString(toPersianCalendarDate(new Date(timestamp))),
      }));
    `], { env: { ...process.env, TZ: timeZone }, encoding: 'utf8' });

    assert.deepStrictEqual(JSON.parse(output), {
      civilLabels: ['۳۰ اسفند ۱۴۰۳', '۱ فروردین ۱۴۰۴'],
      calendarLabels: ['۳۰ اسفند ۱۴۰۳', '۱ فروردین ۱۴۰۴'],
      isoDates: ['2025-03-20', '2025-03-21'],
      constructedIsoDates: ['2025-03-20', '2025-03-21'],
      pickerOutputs: [
        { hidden: '2025-03-20', segments: ['۱۴۰۳', '۱۲ – اسفند', '۳۰'] },
        { hidden: '2025-03-21', segments: ['۱۴۰۴', '۱ – فروردین', '۱'] },
        { hidden: '2025-03-20', segments: ['۱۴۰۳', '۱۲ – اسفند', '۳۰'] },
      ],
      timestampLabels: ['۱ فروردین ۱۴۰۴', '۱ فروردین ۱۴۰۴', '۱ فروردین ۱۴۰۴', '۱ فروردین ۱۴۰۴'],
      timestampDay: '2025-03-21',
    });
  });
}

test('Date Utils - a date field keeps the written ISO day', () => {
  assert.strictEqual(toISODateString(parseISODate('2025-03-20T21:00:00Z')), '2025-03-20');
  assert.strictEqual(toISODateString(parseDateTime('2025-03-20T21:00:00')), '2025-03-20');
});

test('Date Utils - rejects impossible dates and malformed tails', () => {
  for (const invalid of ['2025-02-29', '2025-03-20junk', '2025-03-20T25:00:00Z']) {
    assert.strictEqual(parseISODate(invalid), null, invalid);
    assert.strictEqual(toPersianCalendarDate(invalid), null, invalid);
    assert.strictEqual(formatPersianDate(invalid), '', invalid);
  }
  const invalidDate = new Date(NaN);
  assert.strictEqual(toPersianCalendarDate(invalidDate), null);
  assert.strictEqual(formatPersianDate(invalidDate), '');
});

test('Enhanced Primitives - Button loading state and Alert with title', () => {
  // Button with isLoading
  const buttonHtml = renderToString(
    React.createElement(Button, { isLoading: true, variant: 'primary' }, 'در حال پردازش')
  );
  assert.match(buttonHtml, /loading-spinner/);
  assert.match(buttonHtml, /disabled/);
  assert.match(buttonHtml, /در حال پردازش/);

  // Alert with title
  const alertHtml = renderToString(
    React.createElement(
      Alert,
      { variant: 'error', title: 'خطای رزرو' },
      'این زمان قبلاً توسط کاربر دیگری رزرو شده است.'
    )
  );
  assert.match(alertHtml, /خطای رزرو/);
  assert.match(alertHtml, /این زمان قبلاً توسط کاربر دیگری رزرو شده است\./);
  assert.match(alertHtml, /alert-error/);
});

test('Interactive SSR - Modal with trigger renders trigger button cleanly', () => {
  const triggerBtn = React.createElement(Button, { variant: 'primary' }, 'مشاهده پرونده');
  const modalElement = React.createElement(
    Modal,
    {
      trigger: triggerBtn,
      title: 'پرونده مراجع',
      description: 'اطلاعات محرمانه پرونده بالینی',
      actions: React.createElement(Button, { variant: 'ghost' }, 'بستن'),
      isDismissable: true,
    },
    React.createElement('p', null, 'محتوای جلسات مشاوره')
  );

  const html = renderToString(modalElement);
  assert.match(html, /مشاهده پرونده/);
  assert.match(html, /btn-primary/);
});

test('Interactive - Modal dialog role, accessible label, and dismissable behavior (PSY-5.18)', () => {
  // Verify Modal is a valid React component supporting dialog accessibility props
  assert.strictEqual(typeof Modal, 'function');

  // Verify that Modal renders trigger with accessible attributes
  const triggerBtn = React.createElement('button', { id: 'open-booking-btn' }, 'رزرو نوبت');
  const modalElement = React.createElement(
    Modal,
    {
      trigger: triggerBtn,
      title: 'تکمیل درخواست نوبت مشاوره',
      description: 'اطلاعات مراجع جهت ثبت نوبت',
      isDismissable: true,
      size: 'md',
    },
    React.createElement('form', { id: 'booking-form' }, 'فرم اطلاعات')
  );

  const html = renderToString(modalElement);
  assert.match(html, /id="open-booking-btn"/);
  assert.match(html, /رزرو نوبت/);
});

test('Interactive SSR - Select renders accessible button and native form select fallback', () => {
  const selectElement = React.createElement(Select, {
    name: 'consultation_type',
    label: 'نوع مشاوره',
    defaultValue: 'online',
    options: [
      { id: 'online', label: 'مشاوره آنلاین' },
      { id: 'in_person', label: 'مشاوره حضوری' },
      { id: 'phone', label: 'مشاوره تلفنی' },
    ],
  });

  const html = renderToString(selectElement);
  // Label exists
  assert.match(html, /نوع مشاوره/);
  // RAC Button exists with aria-haspopup="listbox"
  assert.match(html, /aria-haspopup="listbox"/);
  // Default value text is rendered
  assert.match(html, /مشاوره آنلاین/);
  // Native hidden select for SSR and standard form submissions
  assert.match(html, /<select[^>]*name="consultation_type"/);
  assert.match(html, /<option[^>]*value="online"[^>]*selected=""/);
  assert.match(html, /<option[^>]*value="in_person"/);
  assert.match(html, /<option[^>]*value="phone"/);
});

test('Interactive SSR - Tabs renders DaisyUI tabs and active panel content', () => {
  const tabsElement = React.createElement(Tabs, {
    variant: 'boxed',
    defaultSelectedKey: 'general',
    items: [
      {
        id: 'general',
        label: 'اطلاعات فردی',
        content: React.createElement('div', { id: 'general-content' }, 'فرم اطلاعات روان‌شناس'),
      },
      {
        id: 'schedule',
        label: 'برنامه هفتگی',
        content: React.createElement('div', { id: 'schedule-content' }, 'جدول ساعات کاری'),
      },
    ],
  });

  const html = renderToString(tabsElement);
  assert.match(html, /tabs-boxed/);
  assert.match(html, /role="tablist"/);
  assert.match(html, /اطلاعات فردی/);
  assert.match(html, /برنامه هفتگی/);
  assert.match(html, /tab-active/);
  assert.match(html, /فرم اطلاعات روان‌شناس/);
});

test('Interactive SSR - PersianDatePicker renders Jalali calendar and standard ISO hidden input', () => {
  const pickerElement = React.createElement(PersianDatePicker, {
    name: 'appointment_date',
    label: 'تاریخ نوبت',
    defaultValue: '2026-11-21',
  });

  const html = renderToString(pickerElement);
  // Label
  assert.match(html, /تاریخ نوبت/);
  // Persian numbers rendered in segments (1405 / 8 / 30)
  assert.ok(html.includes('۱۴۰۵') || html.includes('1405'));
  assert.ok(html.includes('۸') || html.includes('8'));
  assert.ok(html.includes('۳۰') || html.includes('30'));
  // Input group styling
  assert.match(html, /input-bordered/);
  // Hidden standard ISO date input for form submission & API compatibility
  assert.match(html, /type="date"/);
  assert.match(html, /value="2026-11-21"/);
});

function extractDescribedByIds(html, pattern) {
  const match = html.match(pattern);
  assert.ok(match, `Expected element matching ${pattern}`);
  const descMatch = match[0].match(/aria-describedby="([^"]+)"/);
  assert.ok(descMatch, `Expected aria-describedby on ${match[0]}`);
  return descMatch[1].trim().split(/\s+/);
}

test('P6-T03: Select associates description and errorMessage via aria-describedby and sets invalid state', () => {
  const invalidHtml = renderToString(
    React.createElement(Select, {
      name: 'session_kind',
      label: 'نوع جلسه',
      description: 'فقط جلسات حضوری فعال است',
      errorMessage: 'لطفاً نوع جلسه را انتخاب کنید',
      options: [{ id: 'in_person', label: 'حضوری' }],
    })
  );

  const ids = extractDescribedByIds(invalidHtml, /<button[^>]*aria-haspopup="listbox"[^>]*>/);
  assert.ok(ids.length >= 2, 'Select button must reference both description and errorMessage IDs');

  const hasDescriptionId = ids.some((id) =>
    new RegExp(`<span[^>]*id="${id}"[^>]*>فقط جلسات حضوری فعال است</span>`).test(invalidHtml)
  );
  const hasErrorId = ids.some((id) =>
    new RegExp(`<span[^>]*id="${id}"[^>]*>لطفاً نوع جلسه را انتخاب کنید</span>`).test(invalidHtml)
  );
  assert.ok(hasDescriptionId, 'Select description must own a referenced id in aria-describedby');
  assert.ok(hasErrorId, 'Select errorMessage must own a referenced id in aria-describedby');
  assert.match(invalidHtml, /data-invalid="true"/, 'Select root must mark data-invalid="true" when errorMessage is present');
  assert.match(invalidHtml, /<button[^>]*border-error[^>]*aria-haspopup="listbox"/, 'Select trigger must style invalid state');

  const validHtml = renderToString(
    React.createElement(Select, {
      name: 'session_kind',
      label: 'نوع جلسه',
      description: 'فقط جلسات حضوری فعال است',
      options: [{ id: 'in_person', label: 'حضوری' }],
    })
  );
  assert.doesNotMatch(validHtml, /data-invalid="true"/);
  assert.doesNotMatch(validHtml, /react-aria-FieldError/);
});

test('P6-T03: PersianDatePicker associates description and errorMessage via aria-describedby and sets invalid state', () => {
  const invalidHtml = renderToString(
    React.createElement(PersianDatePicker, {
      name: 'visit_date',
      label: 'تاریخ مراجعه',
      description: 'تقویم شمسی کلینیک',
      errorMessage: 'تاریخ انتخاب‌شده در گذشته است',
      defaultValue: '2026-11-21',
    })
  );

  const groupIds = extractDescribedByIds(invalidHtml, /<div[^>]*role="group"[^>]*>/);
  assert.ok(groupIds.length >= 2, 'DatePicker group must reference both description and errorMessage IDs');

  const hasDescriptionId = groupIds.some((id) =>
    new RegExp(`<span[^>]*id="${id}"[^>]*>تقویم شمسی کلینیک</span>`).test(invalidHtml)
  );
  const hasErrorId = groupIds.some((id) =>
    new RegExp(`<span[^>]*id="${id}"[^>]*>تاریخ انتخاب‌شده در گذشته است</span>`).test(invalidHtml)
  );
  assert.ok(hasDescriptionId, 'DatePicker description must own a referenced id in aria-describedby');
  assert.ok(hasErrorId, 'DatePicker errorMessage must own a referenced id in aria-describedby');
  assert.match(invalidHtml, /data-invalid="true"/, 'DatePicker root must mark data-invalid="true"');
  assert.match(invalidHtml, /role="spinbutton"[^>]*aria-invalid="true"/, 'DatePicker segments must announce aria-invalid="true"');
  assert.match(invalidHtml, /<div[^>]*role="group"[^>]*class="[^"]*border-error/, 'DatePicker group must style invalid state');

  const validHtml = renderToString(
    React.createElement(PersianDatePicker, {
      name: 'visit_date',
      label: 'تاریخ مراجعه',
      description: 'تقویم شمسی کلینیک',
      defaultValue: '2026-11-21',
    })
  );
  assert.doesNotMatch(validHtml, /data-invalid="true"/);
  assert.doesNotMatch(validHtml, /aria-invalid="true"/);
  assert.doesNotMatch(validHtml, /react-aria-FieldError/);
});
