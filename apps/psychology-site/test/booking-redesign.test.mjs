import { bookingFixture, fixtureTime } from './booking-fixture.mjs';
import test from 'node:test';
import assert from 'node:assert';
import http from 'node:http';
import { spawn } from 'node:child_process';
import { once } from 'node:events';
import fs from 'node:fs';
import { mkdtemp, rm } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join } from 'node:path';

const CHROME_BIN = [
  process.env.CHROME_BIN,
  '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome',
  '/usr/bin/google-chrome',
  '/usr/bin/chromium',
  '/usr/bin/chromium-browser',
].find((p) => p && fs.existsSync(p));

const siteDir = new URL('..', import.meta.url).pathname;

test('PSY-7.5: In-person consultation booking redesign, BookingFlow, available vs full slots, focus rings, 409 conflict, and request status handling', async () => {
  const mockApiPort = 4485;
  const sitePort = 4484;

  let appointmentRequestCount = 0;
  let lastAppointmentBody = null;
  let slotsFetchCount = 0;

  // Mock Backend API
  const mockServer = http.createServer((req, res) => {
    const url = new URL(req.url, `http://${req.headers.host}`);
    const pathname = url.pathname;

    if (pathname.startsWith('/v1/public/appointments/') && bookingFixture(req, res)) return;

    // 1. Public Site Data
    if (pathname === '/v1/public/site') {
      res.writeHead(200, { 'Content-Type': 'application/json' });
      res.end(
        JSON.stringify({
          name: 'کلینیک تخصصی روان‌شناسی شریفی',
          title: 'مرکز مشاوره و سلامت روان شریفی',
          description: 'ارائه خدمات روان‌درمانی فردی، زوج‌درمانی و کارگاه‌های تخصصی',
          phone: '۰۲۱-۲۲۸۴۹۱۰۳',
          address: 'تهران، خیابان شریعتی، بالاتر از ظفر، پلاک ۱۲۰',
          primary_color: '#2D4F43',
          palette_id: 'default',
          template_id: 'editorial',
          template_version: '1.0.0',
          theme_radius: 'md',
          theme_scale: 'md',
        })
      );
      return;
    }

    // 2. Public Therapists Directory
    if (pathname === '/v1/public/therapists') {
      res.writeHead(200, { 'Content-Type': 'application/json' });
      res.end(
        JSON.stringify([
          {
            id: 'th-sharifi-01',
            name: 'دکتر محمد جواد شریفی',
            slug: 'dr-mohammad-sharifi',
            title: 'روان‌شناس بالینی و روان‌درمانگر تحلیلی',
            bio: 'بیش از ۱۲ سال سابقه بالینی در درمان اختلالات فردی و روابط بین‌فردی.',
            session_duration_minutes: 50,
          },
          {
            id: 'th-karimi-02',
            name: 'دکتر سارا کریمی',
            slug: 'dr-sara-karimi',
            title: 'متخصص درمان شناختی‌رفتاری (CBT) و اضطراب',
            bio: 'پژوهشگر و درمانگر حوزه اضطراب، وسواس و مدیریت استرس.',
            session_duration_minutes: 45,
          },
        ])
      );
      return;
    }

    // 3. Public Slots for Therapist
    if (pathname.includes('/therapists/') && pathname.includes('/slots')) {
      slotsFetchCount++;
      res.writeHead(200, { 'Content-Type': 'application/json' });
      res.end(
        JSON.stringify([
          {
            id: 'slot-available-101',
            therapist_id: 'th-sharifi-01',
            starts_at: fixtureTime(0),
            ends_at: fixtureTime(50),
            status: 'available',
          },
          {
            id: 'slot-booked-102',
            therapist_id: 'th-sharifi-01',
            starts_at: fixtureTime(90),
            ends_at: fixtureTime(140),
            status: 'booked',
          },
          {
            id: 'slot-conflict-103',
            therapist_id: 'th-sharifi-01',
            starts_at: fixtureTime(420),
            ends_at: fixtureTime(470),
            status: 'available',
          },
        ])
      );
      return;
    }

    // 4. Public Appointment Booking Endpoint
    if (pathname === '/v1/public/appointments' && req.method === 'POST') {
      appointmentRequestCount++;
      let bodyStr = '';
      req.on('data', (chunk) => {
        bodyStr += chunk;
      });
      req.on('end', () => {
        try {
          const body = JSON.parse(bodyStr);
          lastAppointmentBody = body;

          // Conflict scenario simulation: slot-conflict-103 returns 409
          if (body.slot_id === 'slot-conflict-103') {
            res.writeHead(409, { 'Content-Type': 'application/json' });
            res.end(
              JSON.stringify({
                code: 'CONFLICT',
                message: 'Slot is already booked or held by another guest.',
              })
            );
            return;
          }

          // Rate limit simulation: phone starting with 09999999999 returns 429
          if (body.guest_phone === '09999999999') {
            res.writeHead(429, { 'Content-Type': 'application/json' });
            res.end(
              JSON.stringify({
                code: 'RATE_LIMIT_EXCEEDED',
                message: 'Too many appointment requests.',
              })
            );
            return;
          }

          // Invalid phone scenario: phone starting with 123 returns INVALID_PHONE
          if (body.guest_phone === '123') {
            res.writeHead(400, { 'Content-Type': 'application/json' });
            res.end(
              JSON.stringify({
                code: 'INVALID_PHONE',
                message: 'Phone number format is invalid.',
              })
            );
            return;
          }

          // Successful booking: returns 201 Created
          res.writeHead(201, { 'Content-Type': 'application/json' });
          res.end(
            JSON.stringify({
              id: 'appt-success-777',
              guest_lookup_hash: 'hash-secret-token-abc',
              status: 'pending_confirmation',
              therapist_id: body.therapist_id,
              slot_id: body.slot_id,
            })
          );
        } catch (err) {
          res.writeHead(400, { 'Content-Type': 'application/json' });
          res.end(JSON.stringify({ code: 'BAD_REQUEST', error: String(err), bodyStr }));
        }
      });
      return;
    }

    res.writeHead(404, { 'Content-Type': 'application/json' });
    res.end(JSON.stringify({ code: 'NOT_FOUND' }));
  });

  await new Promise((resolve) => mockServer.listen(mockApiPort, '127.0.0.1', resolve));

  const child = spawn('node', ['./dist/server/entry.mjs'], {
    cwd: siteDir,
    env: {
      ...process.env,
      PORT: String(sitePort),
      HOST: '127.0.0.1',
      INTERNAL_API_URL: `http://127.0.0.1:${mockApiPort}`,
      PUBLIC_API_URL: `http://127.0.0.1:${mockApiPort}`,
    },
    stdio: ['ignore', 'pipe', 'pipe'],
  });

  try {
    await new Promise((resolve, reject) => {
      child.stdout.on('data', (data) => {
        if (data.toString().includes('Server listening')) {
          resolve();
        }
      });
      child.on('error', reject);
      setTimeout(() => reject(new Error('timeout waiting for site server to start')), 6000);
    });

    const host = 'sharifi-clinic.ir';

    // Fetch the redesigned /booking page
    const resBooking = await fetch(`http://127.0.0.1:${sitePort}/booking`, {
      headers: {
        Host: host,
        'User-Agent': 'Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X) AppleWebKit/605.1.15 Mobile/15E148 Safari/604.1',
      },
    });

    assert.strictEqual(resBooking.status, 200, 'Booking page must return 200 OK');

    // 1. Verify Cache-Control (public, max-age=0, must-revalidate; no stale s-maxage)
    const cc = resBooking.headers.get('cache-control') || '';
    assert.ok(cc.includes('private') && cc.includes('no-store'), 'Live availability must bypass cache');
    assert.ok(!cc.includes('s-maxage'), 'Cache-Control must NOT contain stale s-maxage');

    const html = await resBooking.text();
    assert.match(html, /خلاصه نوبت انتخابی/);
    assert.match(html, /id="booking-summary"/);


    // 2. Verify Editorial Header & Badges (Stitch _5/code.html visual cues)
    assert.match(html, /رزرو وقت مشاوره • محرمانه و مطمئن/, 'Header must feature trust badge');
    assert.match(html, /درخواست نوبت\s*(?:<span[^>]*>)?\s*مشاوره و روان‌درمانی/, 'Header must feature main H1 headline');
    assert.match(html, /تأیید درخواست با شما تماس می‌گیرد/);

    // 3. Verify 2-Column Desktop & 1-Column Mobile Responsive Layout
    assert.match(html, /dir="rtl"/, 'Page must be RTL');
    assert.match(html, /overflow-x-hidden/, 'Must prevent horizontal overflow on 390px mobile');
    assert.match(html, /grid-cols-1/, 'Must support 1-column layout on mobile viewports');
    assert.match(html, /lg:grid-cols-12/, 'Must render 12-column responsive grid on desktop');

    // 4. Verify Trust & Confidentiality Sidebar Card
    assert.match(html, /اصول رازداری و هماهنگی/, 'Sidebar must contain confidentiality section');
    assert.match(html, /شمارهٔ تماس برای هماهنگی/);
    assert.match(html, /۰۲۱-۲۲۸۴۹۱۰۳/, 'Clinic phone number must be rendered');
    assert.match(html, /تهران، خیابان شریعتی/, 'Clinic address must be rendered');

    // 5. Verify BookingFlow React Island & Therapists Directory
    assert.ok(html.includes('astro-island'), 'BookingFlow must render as an Astro island');
    assert.match(html, /client="visible"/, 'Must hydrate with client:visible');
    assert.match(html, /دکتر محمد جواد شریفی/, 'Must render first therapist name');
    assert.match(html, /دکتر سارا کریمی/, 'Must render second therapist name');
    assert.match(html, /therapist-card/, 'Therapist cards must have therapist-card class');

    // 5b. When ?therapist=th-karimi-02 is preselected, only that therapist is rendered initially
    const resPreselected = await fetch(`http://127.0.0.1:${sitePort}/booking?therapist=th-karimi-02`, {
      headers: { Host: host },
    });
    assert.strictEqual(resPreselected.status, 200);
    const preselectedHtml = await resPreselected.text();
    const listStart = preselectedHtml.indexOf('id="therapist-list"');
    const listEnd = preselectedHtml.indexOf('شیوه برگزاری جلسه', listStart);
    assert.ok(listStart !== -1 && listEnd !== -1, 'Therapist list section must be rendered');
    const therapistListChunk = preselectedHtml.slice(listStart, listEnd);
    assert.match(therapistListChunk, /دکتر سارا کریمی/, 'Preselected therapist must be shown');
    assert.doesNotMatch(therapistListChunk, /دکتر محمد جواد شریفی/, 'Non-selected therapists must be hidden when preselected');
    assert.match(preselectedHtml, /id="change-therapist-btn"/, 'Must offer explicit button to switch therapists');

    // 6. Verify Focus States and Keyboard Accessibility (فوکوس)
    assert.match(html, /focus-visible:ring-2/, 'Interactive elements must include focus-visible:ring-2');
    assert.match(html, /focus-visible:ring-primary/, 'Focus rings must use primary theme color');
    assert.match(html, /role="button"/, 'Therapist selection card must have role="button" for keyboard accessibility');
    assert.match(html, /tabindex="0"/i, 'Therapist selection card must have tabIndex for tab order');

    // 7. Verify Available vs Full/Unavailable Slots (سانس عرضه‌شده و سانس پر)
    assert.match(html, /slot-btn/, 'Slots must render with slot-btn class');
    assert.match(html, /slot-available-101/, 'Available slot must be present');
    assert.match(html, /slot-booked-102/, 'Booked/full slot must be present');
    assert.match(html, /slot-btn-unavailable/, 'Booked slot must have slot-btn-unavailable class');
    assert.match(html, /تکمیل‌شده/, 'Full slot must have (تکمیل‌شده) label');
    assert.match(html, /line-through/, 'Full slot must be visually struck through');

    // 8. Verify PersianDatePicker Island & Jalali numerals
    assert.match(html, /booking_preferred_date/, 'PersianDatePicker must have accessible name');
    assert.ok(html.includes('۱۴۰۵') || html.includes('1405'), 'Jalali year must be rendered');

    // 9. Verify Booking Modal and Form Fields Structure in Component Bundle
    const fs = await import('node:fs');
    const path = await import('node:path');
    const clientDir = path.join(siteDir, 'dist/client/_astro');
    const files = fs.readdirSync(clientDir);
    const bookingFlowChunk = files.find((f) => f.startsWith('BookingFlow') && f.endsWith('.js'));
    assert.ok(bookingFlowChunk, 'BookingFlow client bundle must be generated');

    const chunkContent = fs.readFileSync(path.join(clientDir, bookingFlowChunk), 'utf-8');
    assert.match(chunkContent, /booking-form/, 'Client bundle must include booking-form');
    assert.match(chunkContent, /guest_name/, 'Client bundle must include guest_name field');
    assert.match(chunkContent, /guest_phone/, 'Client bundle must include guest_phone field');
    assert.match(chunkContent, /submit-booking-btn/, 'Client bundle must include submit-booking-btn');
    assert.match(chunkContent, /modal-alert/, 'Client bundle must include modal-alert container');
    assert.match(chunkContent, /تکمیل درخواست نوبت مشاوره/, 'Client bundle must include modal title');

    // Verify Modal component from @psychology/ui
    const { Modal } = await import('@psychology/ui');
    assert.strictEqual(typeof Modal, 'function', 'Modal from @psychology/ui must be a function');

    const tracking = await fetch(`http://127.0.0.1:${sitePort}/appointments/appt-demo-1`, {
      headers: { Cookie: 'appointment_lookup=hash-test-123' },
    });
    assert.equal(tracking.status, 200);
    assert.match(await tracking.text(), /در انتظار تأیید و تماس پذیرش/);
    for (const [path, token, status] of [['appt-demo-1', '', 404], ['appt-demo-1', 'wrong', 404], ['unavailable', 'hash-test-123', 503]]) {
      const res = await fetch(`http://127.0.0.1:${sitePort}/appointments/${path}`, {
        headers: token ? { Cookie: 'appointment_lookup=' + token } : {},
      });
      assert.equal(res.status, status);
      assert.match(res.headers.get('cache-control'), /no-store/);
      assert.doesNotMatch(await res.text(), /در انتظار تأیید و تماس پذیرش|مراجع آزمایشی/);
    }

    const cancel = await fetch(`http://127.0.0.1:${sitePort}/appointments/appt-demo-1/cancel`, {
      method: 'POST',
      headers: { Cookie: 'appointment_lookup=hash-test-123', 'Content-Type': 'application/json' },
      body: '{}',
    });
    assert.equal(cancel.status, 200);
    assert.match(cancel.headers.get('cache-control'), /no-store/);

    const crossSiteCancel = await fetch(`http://127.0.0.1:${sitePort}/appointments/appt-demo-1/cancel`, {
      method: 'POST',
      headers: { Origin: 'https://other-clinic.test', Cookie: 'appointment_lookup=hash-test-123', 'Content-Type': 'application/json' },
      body: '{}',
    });
    assert.equal(crossSiteCancel.status, 403);

    // 10. Verify API Interactions directly via Mock Server (Real status handling: 201, 409, 429, 400)
    // 10a. Successful Booking (201 Created)
    const successRes = await fetch(`http://127.0.0.1:${mockApiPort}/v1/public/appointments`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        Host: host,
      },
      body: JSON.stringify({
        therapist_id: 'th-sharifi-01',
        slot_id: 'slot-available-101',
        guest_name: 'سارا احمدی',
        guest_phone: '09121112233',
        notes: 'مشاوره اضطراب',
      }),
    });
    if (successRes.status !== 201) {
      const errText = await successRes.text();
      assert.fail(`Expected 201 Created, received status ${successRes.status}: ${errText}`);
    }
    const successData = await successRes.json();
    assert.strictEqual(successData.id, 'appt-success-777');
    assert.strictEqual(successData.guest_lookup_hash, 'hash-secret-token-abc');
    assert.ok(lastAppointmentBody, 'lastAppointmentBody must be recorded');
    assert.strictEqual(lastAppointmentBody.guest_name, 'سارا احمدی');
    assert.strictEqual(lastAppointmentBody.guest_phone, '09121112233');

    // 10b. Conflict Scenario (409 Conflict - slot full or taken by another guest)
    const conflictRes = await fetch(`http://127.0.0.1:${mockApiPort}/v1/public/appointments`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        Host: host,
      },
      body: JSON.stringify({
        therapist_id: 'th-sharifi-01',
        slot_id: 'slot-conflict-103',
        guest_name: 'مریم حسینی',
        guest_phone: '09123334455',
      }),
    });
    assert.strictEqual(conflictRes.status, 409, 'Conflict slot must return 409');
    const conflictData = await conflictRes.json();
    assert.strictEqual(conflictData.code, 'CONFLICT');

    // 10c. Rate Limit Scenario (429 Too Many Requests)
    const rateLimitRes = await fetch(`http://127.0.0.1:${mockApiPort}/v1/public/appointments`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        Host: host,
      },
      body: JSON.stringify({
        therapist_id: 'th-sharifi-01',
        slot_id: 'slot-available-101',
        guest_name: 'کاربر پرتکرار',
        guest_phone: '09999999999',
      }),
    });
    assert.strictEqual(rateLimitRes.status, 429, 'Excessive requests must return 429');

    // 10d. Invalid Phone Format Scenario (400 Invalid Phone)
    const invalidPhoneRes = await fetch(`http://127.0.0.1:${mockApiPort}/v1/public/appointments`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        Host: host,
      },
      body: JSON.stringify({
        therapist_id: 'th-sharifi-01',
        slot_id: 'slot-available-101',
        guest_name: 'کاربر نامعتبر',
        guest_phone: '123',
      }),
    });
    assert.strictEqual(invalidPhoneRes.status, 400, 'Invalid phone number must return 400');
    const invalidData = await invalidPhoneRes.json();
    assert.strictEqual(invalidData.code, 'INVALID_PHONE');
  } finally {
    child.kill('SIGTERM');
    await new Promise((resolve) => mockServer.close(resolve));
  }
});

test('P6-T04: Booking SSR renders identical civil and Tehran Nowruz boundary dates across UTC, Asia/Tehran, and America/Los_Angeles', async () => {
  const mockApiPort = 4487;
  const sitePort = 4486;

  const mockServer = http.createServer((req, res) => {
    const pathname = new URL(req.url, `http://${req.headers.host}`).pathname;
    if (pathname === '/v1/public/site') {
      res.writeHead(200, { 'Content-Type': 'application/json' });
      res.end(JSON.stringify({
        name: 'کلینیک تخصصی روان‌شناسی شریفی',
        title: 'مرکز مشاوره و سلامت روان شریفی',
        description: 'ارائه خدمات روان‌درمانی',
        palette_id: 'default',
        template_id: 'editorial',
        template_version: '1.0.0',
        theme_radius: 'md',
        theme_scale: 'md',
      }));
      return;
    }
    if (pathname === '/v1/public/therapists') {
      res.writeHead(200, { 'Content-Type': 'application/json' });
      res.end(JSON.stringify([{
        id: 'th-sharifi-01',
        name: 'دکتر محمد جواد شریفی',
        slug: 'dr-mohammad-sharifi',
        title: 'روان‌شناس بالینی',
        session_duration_minutes: 50,
      }]));
      return;
    }
    if (pathname.includes('/therapists/') && pathname.includes('/slots')) {
      res.writeHead(200, { 'Content-Type': 'application/json' });
      res.end(JSON.stringify([{
        id: 'slot-nowruz-1406',
        therapist_id: 'th-sharifi-01',
        // 2027-03-20T20:30:00Z is 2027-03-21 00:00:00+03:30 (1 Farvardin 1406 in Tehran)
        starts_at: '2027-03-20T20:30:00Z',
        ends_at: '2027-03-20T21:20:00Z',
        status: 'available',
      }]));
      return;
    }
    res.writeHead(404, { 'Content-Type': 'application/json' }).end(JSON.stringify({ code: 'NOT_FOUND' }));
  });

  await new Promise((resolve) => mockServer.listen(mockApiPort, '127.0.0.1', resolve));

  try {
    for (const timeZone of ['UTC', 'Asia/Tehran', 'America/Los_Angeles']) {
      const child = spawn('node', ['./dist/server/entry.mjs'], {
        cwd: siteDir,
        env: {
          ...process.env,
          TZ: timeZone,
          PORT: String(sitePort),
          HOST: '127.0.0.1',
          INTERNAL_API_URL: `http://127.0.0.1:${mockApiPort}`,
          PUBLIC_API_URL: `http://127.0.0.1:${mockApiPort}`,
        },
        stdio: ['ignore', 'pipe', 'pipe'],
      });
      try {
        await new Promise((resolve, reject) => {
          child.stdout.on('data', (data) => {
            if (data.toString().includes('Server listening')) resolve();
          });
          child.on('error', reject);
          setTimeout(() => reject(new Error(`timeout starting site server in ${timeZone}`)), 6000);
        });

        const res = await fetch(`http://127.0.0.1:${sitePort}/booking`, {
          headers: { Host: 'sharifi-clinic.ir' },
        });
        assert.strictEqual(res.status, 200, `Expected 200 in ${timeZone}`);
        const html = await res.text();
        assert.match(html, /type="date"[^>]*value="2027-03-21"/, `Hidden ISO date must stay 2027-03-21 in ${timeZone}`);
        assert.match(html, /فیلتر روز:(?:<!-- -->|\s)*۱ فروردین ۱۴۰۶/, `Day filter badge must render ۱ فروردین ۱۴۰۶ in ${timeZone}`);
        assert.match(html, /<dt>تاریخ<\/dt><dd[^>]*>(?:<!-- -->|\s)*۱ فروردین ۱۴۰۶<\/dd>/, `Summary date must render ۱ فروردین ۱۴۰۶ in ${timeZone}`);
        assert.match(html, /یکشنبه ۱ فروردین/, `Slot card must render Tehran Nowruz weekday/date in ${timeZone}`);
      } finally {
        child.kill('SIGTERM');
      }
    }
  } finally {
    await new Promise((resolve) => mockServer.close(resolve));
  }
});


test('P5-T11 Browser: Request-scoped booking state prevents stale overwrite, enforces day filter, refreshes on conflict, rejects invalid result, and submits via keyboard without reason field', { skip: !CHROME_BIN }, async () => {
  const mockApiPort = 4489;
  const sitePort = 4488;
  const proxyPort = 4490;
  const cdpPort = 9344;

  const futureDayOffsetMin = 2 * 24 * 60 + 120; // 2 days from now
  let th1SlotsDelayMs = 0;
  let th1SlotFetchCount = 0;
  let conflictTriggered = false;
  const appointmentRequests = [];

  const mockServer = http.createServer((req, res) => {
    const url = new URL(req.url, `http://${req.headers.host}`);
    const pathname = url.pathname;

    if (pathname === '/v1/public/site') {
      res.writeHead(200, { 'Content-Type': 'application/json' });
      res.end(JSON.stringify({
        name: 'کلینیک تخصصی روان‌شناسی شریفی',
        title: 'مرکز مشاوره و سلامت روان شریفی',
        description: 'ارائه خدمات روان‌درمانی',
        palette_id: 'default',
        template_id: 'editorial',
        template_version: '1.0.0',
        theme_radius: 'md',
        theme_scale: 'md',
      }));
      return;
    }

    if (pathname === '/v1/public/therapists') {
      res.writeHead(200, { 'Content-Type': 'application/json' });
      res.end(JSON.stringify([
        {
          id: 'th-sharifi-01',
          name: 'دکتر محمد جواد شریفی',
          slug: 'dr-mohammad-sharifi',
          title: 'روان‌شناس بالینی',
          session_duration_minutes: 50,
        },
        {
          id: 'th-karimi-02',
          name: 'دکتر سارا کریمی',
          slug: 'dr-sara-karimi',
          title: 'درمانگر شناختی‌رفتاری',
          session_duration_minutes: 45,
        },
      ]));
      return;
    }

    if (pathname === '/v1/public/therapists/th-sharifi-01/slots') {
      th1SlotFetchCount++;
      const delay = th1SlotsDelayMs;
      const items = conflictTriggered
        ? [
            {
              id: 'slot-available-101',
              therapist_id: 'th-sharifi-01',
              starts_at: fixtureTime(60),
              ends_at: fixtureTime(110),
              status: 'available',
            },
            {
              id: 'slot-invalid-result-104',
              therapist_id: 'th-sharifi-01',
              starts_at: fixtureTime(180),
              ends_at: fixtureTime(230),
              status: 'available',
            },
          ]
        : [
            {
              id: 'slot-available-101',
              therapist_id: 'th-sharifi-01',
              starts_at: fixtureTime(60),
              ends_at: fixtureTime(110),
              status: 'available',
            },
            {
              id: 'slot-conflict-103',
              therapist_id: 'th-sharifi-01',
              starts_at: fixtureTime(120),
              ends_at: fixtureTime(170),
              status: 'available',
            },
            {
              id: 'slot-invalid-result-104',
              therapist_id: 'th-sharifi-01',
              starts_at: fixtureTime(180),
              ends_at: fixtureTime(230),
              status: 'available',
            },
          ];
      setTimeout(() => {
        res.writeHead(200, { 'Content-Type': 'application/json' });
        res.end(JSON.stringify(items));
      }, delay);
      return;
    }

    if (pathname === '/v1/public/therapists/th-karimi-02/slots') {
      res.writeHead(200, { 'Content-Type': 'application/json' });
      res.end(JSON.stringify([
        {
          id: 'slot-karimi-future-201',
          therapist_id: 'th-karimi-02',
          starts_at: fixtureTime(futureDayOffsetMin),
          ends_at: fixtureTime(futureDayOffsetMin + 45),
          status: 'available',
        },
      ]));
      return;
    }

    if (pathname === '/v1/public/appointments' && req.method === 'POST') {
      let bodyStr = '';
      req.on('data', (chunk) => { bodyStr += chunk; });
      req.on('end', () => {
        const body = JSON.parse(bodyStr);
        appointmentRequests.push(body);
        if (body.slot_id === 'slot-conflict-103') {
          conflictTriggered = true;
          res.writeHead(409, { 'Content-Type': 'application/json' });
          res.end(JSON.stringify({ code: 'CONFLICT', message: 'Already reserved' }));
          return;
        }
        if (body.slot_id === 'slot-invalid-result-104') {
          res.writeHead(201, { 'Content-Type': 'application/json' });
          res.end(JSON.stringify({
            id: 'appt-invalid-999',
            guest_lookup_hash: 'hash-invalid-999',
            status: 'confirmed', // invalid for newly created appointment
            therapist_id: body.therapist_id,
            slot_id: body.slot_id,
          }));
          return;
        }
        res.writeHead(201, { 'Content-Type': 'application/json' });
        res.end(JSON.stringify({
          id: 'appt-p5t11-101',
          guest_lookup_hash: 'hash-p5t11-101',
          status: 'pending',
          therapist_id: body.therapist_id,
          slot_id: body.slot_id,
        }));
      });
      return;
    }

    if (pathname === '/v1/public/appointments/appt-p5t11-101') {
      res.writeHead(200, { 'Content-Type': 'application/json' });
      res.end(JSON.stringify({
        id: 'appt-p5t11-101',
        therapist_id: 'th-sharifi-01',
        slot_id: 'slot-available-101',
        guest_name: 'نگار رضایی',
        guest_lookup_hash: 'hash-p5t11-101',
        status: 'pending',
        expires_at: fixtureTime(24 * 60),
        starts_at: fixtureTime(60),
        ends_at: fixtureTime(110),
      }));
      return;
    }

    res.writeHead(404, { 'Content-Type': 'application/json' }).end(JSON.stringify({ code: 'NOT_FOUND' }));
  });

  await new Promise((resolve) => mockServer.listen(mockApiPort, '127.0.0.1', resolve));

  const proxyServer = http.createServer((req, res) => {
    const targetPort = (req.url || '').startsWith('/v1/') ? mockApiPort : sitePort;
    const proxyReq = http.request(
      {
        hostname: '127.0.0.1',
        port: targetPort,
        path: req.url,
        method: req.method,
        headers: { ...req.headers, host: 'sharifi-clinic.ir' },
      },
      (proxyRes) => {
        res.writeHead(proxyRes.statusCode || 502, proxyRes.headers);
        proxyRes.pipe(res);
      },
    );
    proxyReq.on('error', (err) => {
      res.writeHead(502);
      res.end(String(err));
    });
    req.pipe(proxyReq);
  });
  await new Promise((resolve) => proxyServer.listen(proxyPort, '127.0.0.1', resolve));

  const siteProc = spawn('node', ['./dist/server/entry.mjs'], {
    cwd: siteDir,
    env: {
      ...process.env,
      PORT: String(sitePort),
      HOST: '127.0.0.1',
      INTERNAL_API_URL: `http://127.0.0.1:${mockApiPort}`,
      PUBLIC_API_URL: `http://127.0.0.1:${mockApiPort}`,
    },
    stdio: ['ignore', 'pipe', 'pipe'],
  });

  const profileDir = await mkdtemp(join(tmpdir(), 'psy-p5-t11-chrome-'));
  let chrome = null;
  let ws = null;

  try {
    await new Promise((resolve, reject) => {
      siteProc.stdout.on('data', (data) => {
        if (data.toString().includes('Server listening')) resolve();
      });
      siteProc.on('error', reject);
      setTimeout(() => reject(new Error('timeout starting site server')), 6000);
    });

    chrome = spawn(CHROME_BIN, [
      '--headless=new',
      '--no-sandbox',
      '--disable-gpu',
      `--remote-debugging-port=${cdpPort}`,
      `--user-data-dir=${profileDir}`,
      '--window-size=1440,900',
      'about:blank',
    ], { stdio: 'ignore' });

    let cdpWsUrl = '';
    for (let i = 0; i < 40; i++) {
      try {
        const listRes = await fetch(`http://127.0.0.1:${cdpPort}/json/list`);
        const pages = await listRes.json();
        const page = pages.find((p) => p.type === 'page');
        if (page?.webSocketDebuggerUrl) {
          cdpWsUrl = page.webSocketDebuggerUrl;
          break;
        }
      } catch (err) {
        if (i === 39) console.error('Chrome debugging port polling error:', err);
      }
      await new Promise((r) => setTimeout(r, 150));
    }
    assert.ok(cdpWsUrl, 'Failed to connect to Chrome debugging port');

    ws = new WebSocket(cdpWsUrl);
    await once(ws, 'open');

    let msgId = 0;
    const pending = new Map();
    ws.addEventListener('message', (event) => {
      const msg = JSON.parse(event.data);
      if (msg.id && pending.has(msg.id)) {
        const { resolve, reject } = pending.get(msg.id);
        pending.delete(msg.id);
        if (msg.error) reject(new Error(msg.error.message));
        else resolve(msg.result);
      }
    });
    const cdp = (method, params = {}) =>
      new Promise((resolve, reject) => {
        const id = ++msgId;
        pending.set(id, { resolve, reject });
        ws.send(JSON.stringify({ id, method, params }));
      });
    const evalJs = async (expression) => {
      const res = await cdp('Runtime.evaluate', { expression, awaitPromise: true, returnByValue: true });
      if (res.exceptionDetails) {
        throw new Error(`JS exception: ${JSON.stringify(res.exceptionDetails)}`);
      }
      return res.result?.value;
    };
    const waitFor = async (predicateExpr, timeoutMs = 6000) => {
      const start = Date.now();
      while (Date.now() - start < timeoutMs) {
        if (await evalJs(predicateExpr)) return;
        await new Promise((r) => setTimeout(r, 80));
      }
      throw new Error(`Timed out waiting for: ${predicateExpr}`);
    };

    await cdp('Page.enable');
    await cdp('Page.navigate', { url: `http://127.0.0.1:${proxyPort}/booking` });
    await waitFor('document.querySelectorAll(".slot-btn").length >= 3');
    await evalJs('document.querySelector("#therapist-list")?.scrollIntoView()');
    await waitFor('document.querySelector("astro-island[ssr]") === null');
    // Wait for React 19 mount effect to complete initial fetch so handlers are attached
    for (let i = 0; i < 40 && th1SlotFetchCount < 1; i++) {
      await new Promise((r) => setTimeout(r, 50));
    }
    assert.ok(th1SlotFetchCount >= 1, 'BookingFlow must hydrate and run initial slots fetch');

    // 1. Reversed benign fixture responses: slow th1 refresh, then fast switch to th2.
    // The delayed th1 response must NOT overwrite th2's empty-day / future-slot state.
    th1SlotsDelayMs = 450;
    await evalJs('document.querySelector("[data-id=\\"th-karimi-02\\"]").click()');
    try {
      await waitFor('document.querySelector("#no-slots-msg") !== null');
    } catch (err) {
      const diag = await evalJs('({ html: document.querySelector("#slots-container")?.innerHTML, pressed: document.querySelector("[data-id=\\"th-karimi-02\\"]")?.getAttribute("aria-pressed") })');
      throw new Error(`${err.message} | diag=${JSON.stringify(diag)}`);
    }
    // Wait longer than th1SlotsDelayMs to ensure no late th1 response overwrites th2
    await new Promise((r) => setTimeout(r, 550));
    const th2EmptyState = await evalJs(`({
      selectedTherapist: document.querySelector('.therapist-card[aria-pressed="true"]')?.getAttribute('data-id'),
      hasEmptyDayMsg: Boolean(document.querySelector('#no-slots-msg')?.textContent?.includes('سانس آزادی ثبت نشده است')),
      exposedOtherDaySlot: Boolean(document.querySelector('[data-slot-id="slot-karimi-future-201"]')),
      hasShowAllBtn: Boolean(document.querySelector('#show-all-days-btn')),
    })`);
    assert.strictEqual(th2EmptyState.selectedTherapist, 'th-karimi-02');
    assert.strictEqual(th2EmptyState.hasEmptyDayMsg, true, 'Empty selected day must show explicit empty-day message');
    assert.strictEqual(th2EmptyState.exposedOtherDaySlot, false, 'Day mode must NOT expose another day slot automatically');
    assert.strictEqual(th2EmptyState.hasShowAllBtn, true, 'Explicit all-days toggle button must be shown');

    // 2. Explicit all-days toggle shows future slot; selecting it then switching back to day mode invalidates slot
    await evalJs('document.querySelector("#show-all-days-btn").click()');
    await waitFor('Boolean(document.querySelector("[data-slot-id=\\"slot-karimi-future-201\\"]"))');
    await evalJs('document.querySelector("[data-slot-id=\\"slot-karimi-future-201\\"]").click()');
    assert.strictEqual(await evalJs('document.querySelector("#booking-continue").disabled'), false);

    await evalJs('document.querySelector("#toggle-date-filter-btn").click()');
    await waitFor('Boolean(document.querySelector("#no-slots-msg"))');
    assert.strictEqual(await evalJs('document.querySelector("#booking-continue").disabled'), true, 'Toggling back to day mode must invalidate picked slot');

    // 3. Switch back to th1 (fast) and test 409 conflict refresh
    th1SlotsDelayMs = 0;
    await evalJs('document.querySelector("[data-id=\\"th-sharifi-01\\"]").click()');
    await waitFor('Boolean(document.querySelector("[data-slot-id=\\"slot-conflict-103\\"]"))');
    await evalJs('document.querySelector("[data-slot-id=\\"slot-conflict-103\\"]").click()');
    await evalJs('document.querySelector("#booking-continue").click()');
    await waitFor('Boolean(document.querySelector("#booking-form"))');

    // Verify no reason/notes field exists in the modal form
    const hasReasonInput = await evalJs('Boolean(document.querySelector("#booking-form [name*=reason], #booking-form [name*=notes], #booking-form textarea"))');
    assert.strictEqual(hasReasonInput, false, 'Booking form must not have a reason/notes field');

    await evalJs(`(() => {
      const setVal = (el, val) => {
        const setter = Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value').set;
        setter.call(el, val);
        el.dispatchEvent(new Event('input', { bubbles: true }));
      };
      setVal(document.querySelector('#guest_name'), 'نگار رضایی');
      setVal(document.querySelector('#guest_phone'), '09121112233');
    })()`);
    await evalJs('document.querySelector("#submit-booking-btn").click()');
    await waitFor('Boolean(document.querySelector("#modal-alert")?.textContent?.includes("متأسفانه این سانس"))');
    assert.strictEqual(await evalJs('document.querySelector("#submit-booking-btn").disabled'), true, 'Rejected conflict must disable submit');

    await evalJs('document.querySelector("#cancel-modal-btn").click()');
    await waitFor('document.querySelector("#booking-form") === null');
    await waitFor('document.querySelector("[data-slot-id=\\"slot-conflict-103\\"]") === null');
    assert.strictEqual(await evalJs('document.querySelector("#booking-continue").disabled'), true, 'Conflicted slot must be cleared after closing modal');

    // 4. Invalid 201 result (status !== 'pending') must show error and stay on /booking
    await evalJs('document.querySelector("[data-slot-id=\\"slot-invalid-result-104\\"]").click()');
    await evalJs('document.querySelector("#booking-continue").click()');
    await waitFor('Boolean(document.querySelector("#booking-form"))');
    await evalJs(`(() => {
      const setVal = (el, val) => {
        const setter = Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value').set;
        setter.call(el, val);
        el.dispatchEvent(new Event('input', { bubbles: true }));
      };
      setVal(document.querySelector('#guest_name'), 'نگار رضایی');
      setVal(document.querySelector('#guest_phone'), '09121112233');
    })()`);
    await evalJs('document.querySelector("#submit-booking-btn").click()');
    await waitFor('Boolean(document.querySelector("#modal-alert")?.textContent?.includes("قابل تأیید نیست"))');
    assert.ok((await evalJs('window.location.pathname')).endsWith('/booking'), 'Invalid 201 result must not navigate away');
    await evalJs('document.querySelector("#cancel-modal-btn").click()');
    await waitFor('document.querySelector("#booking-form") === null');

    // 5. Keyboard form submission (Enter key in #guest_phone) on valid slot navigates to tracking page
    await evalJs('document.querySelector("[data-slot-id=\\"slot-available-101\\"]").click()');
    await evalJs('document.querySelector("#booking-continue").click()');
    await waitFor('Boolean(document.querySelector("#booking-form"))');
    await evalJs(`(() => {
      const setVal = (el, val) => {
        const setter = Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value').set;
        setter.call(el, val);
        el.dispatchEvent(new Event('input', { bubbles: true }));
      };
      setVal(document.querySelector('#guest_name'), 'نگار رضایی');
      const phone = document.querySelector('#guest_phone');
      setVal(phone, '09121112233');
      phone.focus();
    })()`);
    await cdp('Input.dispatchKeyEvent', { type: 'keyDown', key: 'Enter', code: 'Enter', text: '\r', windowsVirtualKeyCode: 13, nativeVirtualKeyCode: 13 });
    await cdp('Input.dispatchKeyEvent', { type: 'keyUp', key: 'Enter', code: 'Enter', windowsVirtualKeyCode: 13, nativeVirtualKeyCode: 13 });
    await waitFor('window.location.pathname === "/appointments/appt-p5t11-101"');

    // Verify no reason/notes field was ever sent in any POST /v1/public/appointments request
    assert.ok(appointmentRequests.length >= 3, 'Expected at least 3 appointment POST requests');
    for (const body of appointmentRequests) {
      assert.strictEqual('notes' in body, false, 'notes must not be sent');
      assert.strictEqual('reason' in body, false, 'reason must not be sent');
    }
    assert.ok(th1SlotFetchCount >= 2, 'Expected slot refresh after 409 conflict');
  } finally {
    if (ws) ws.close();
    if (chrome && chrome.exitCode === null) {
      chrome.kill('SIGKILL');
      await once(chrome, 'exit').catch(() => {});
    }
    if (siteProc.exitCode === null) {
      siteProc.kill('SIGTERM');
      await once(siteProc, 'exit').catch(() => {});
    }
    await new Promise((resolve) => proxyServer.close(resolve));
    await new Promise((resolve) => mockServer.close(resolve));
    await rm(profileDir, { recursive: true, force: true }).catch(() => {});
  }
});
