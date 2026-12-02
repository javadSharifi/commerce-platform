import test from 'node:test';
import assert from 'node:assert/strict';
import http from 'node:http';
import { once } from 'node:events';
import { spawn } from 'node:child_process';
import { existsSync } from 'node:fs';
import { mkdtemp, rm } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { setTimeout as delay } from 'node:timers/promises';

const CHROME_BIN = [
  process.env.CHROME_BIN,
  '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome',
  '/usr/bin/google-chrome',
  '/usr/bin/chromium',
].filter(Boolean).find((p) => existsSync(p));

async function getFreePort() {
  const srv = http.createServer();
  srv.listen(0, '127.0.0.1');
  await once(srv, 'listening');
  const { port } = srv.address();
  await new Promise((r) => srv.close(r));
  return port;
}

async function startAdminServer(apiUrl) {
  const port = await getFreePort();
  const child = spawn('node', ['./dist/server/entry.mjs'], {
    env: {
      ...process.env,
      PORT: String(port),
      HOST: '127.0.0.1',
      INTERNAL_API_URL: apiUrl,
    },
    stdio: ['ignore', 'pipe', 'pipe'],
  });

  await new Promise((resolve, reject) => {
    let stderr = '';
    child.stdout.on('data', (chunk) => {
      if (chunk.toString().includes('Server listening')) resolve();
    });
    child.stderr.on('data', (chunk) => {
      stderr += chunk.toString();
    });
    child.on('error', reject);
    child.on('exit', (code) => {
      if (code !== null) reject(new Error(`Admin server exited early (${code}): ${stderr}`));
    });
    setTimeout(() => reject(new Error(`Timeout waiting for admin server: ${stderr}`)), 8000);
  });

  return {
    port,
    baseUrl: `http://127.0.0.1:${port}`,
    close: async () => {
      if (child.exitCode === null) {
        child.kill('SIGTERM');
        await once(child, 'exit').catch(() => {});
      }
    },
  };
}

function createAppointmentFixtures() {
  const tenantA = '11111111-1111-1111-1111-111111111111';
  const tenantB = '22222222-2222-2222-2222-222222222222';
  const thA1 = 'aaaaaaaa-0000-4000-8000-000000000001';
  const thB1 = 'bbbbbbbb-0000-4000-8000-000000000001';
  const apptA1 = '10000000-0000-4000-8000-000000000001'; // pending
  const apptA2 = '10000000-0000-4000-8000-000000000002'; // confirmed
  const apptB1 = '20000000-0000-4000-8000-000000000001'; // pending in Clinic B
  const slotA1 = '30000000-0000-4000-8000-000000000001';
  const slotA2 = '30000000-0000-4000-8000-000000000002';
  const slotA3Available = '30000000-0000-4000-8000-000000000003';
  const slotA4Conflict = '30000000-0000-4000-8000-000000000004';
  const slotB1 = '40000000-0000-4000-8000-000000000001';

  const state = {
    role: 'receptionist', // 'owner' | 'receptionist' | 'therapist' | 'content_manager'
    failList: false,
    stallActionMs: 0,
    conflictSlotId: slotA4Conflict,
    requests: [],
    appointments: new Map([
      [
        apptA1,
        {
          tenant_id: tenantA,
          id: apptA1,
          therapist_id: thA1,
          therapist_name: 'دکتر سمیعی',
          slot_id: slotA1,
          starts_at: '2026-12-20T10:00:00Z',
          ends_at: '2026-12-20T10:50:00Z',
          guest_name: 'نگار فرهادی',
          guest_phone: '09121112233',
          status: 'pending',
          created_at: '2026-11-25T09:00:00Z',
        },
      ],
      [
        apptA2,
        {
          tenant_id: tenantA,
          id: apptA2,
          therapist_id: thA1,
          therapist_name: 'دکتر سمیعی',
          slot_id: slotA2,
          starts_at: '2026-12-21T11:00:00Z',
          ends_at: '2026-12-21T11:50:00Z',
          guest_name: 'کیانوش راد',
          guest_phone: '09124445566',
          status: 'confirmed',
          created_at: '2026-11-24T09:00:00Z',
        },
      ],
      [
        apptB1,
        {
          tenant_id: tenantB,
          id: apptB1,
          therapist_id: thB1,
          therapist_name: 'دکتر رضوی',
          slot_id: slotB1,
          starts_at: '2026-12-22T12:00:00Z',
          ends_at: '2026-12-22T12:50:00Z',
          guest_name: 'بهاره کاظمی',
          guest_phone: '09137778899',
          status: 'pending',
          created_at: '2026-11-25T10:00:00Z',
        },
      ],
    ]),
    slots: new Map([
      [
        thA1,
        [
          {
            tenant_id: tenantA,
            id: slotA2,
            therapist_id: thA1,
            starts_at: '2026-12-21T11:00:00Z',
            ends_at: '2026-12-21T11:50:00Z',
            status: 'booked',
          },
          {
            tenant_id: tenantA,
            id: slotA3Available,
            therapist_id: thA1,
            starts_at: '2026-12-23T14:00:00Z',
            ends_at: '2026-12-23T14:50:00Z',
            status: 'available',
          },
          {
            tenant_id: tenantA,
            id: slotA4Conflict,
            therapist_id: thA1,
            starts_at: '2026-12-24T15:00:00Z',
            ends_at: '2026-12-24T15:50:00Z',
            status: 'available',
          },
        ],
      ],
      [thB1, []],
    ]),
    history: new Map([
      [
        apptA2,
        [
          {
            id: 'h-1',
            appointment_id: apptA2,
            from_status: null,
            to_status: 'pending',
            action: 'created',
            actor_type: 'guest',
            reason: 'ثبت درخواست نوبت توسط مراجع',
            created_at: '2026-11-24T09:00:00Z',
          },
          {
            id: 'h-2',
            appointment_id: apptA2,
            from_status: 'pending',
            to_status: 'confirmed',
            action: 'confirmed',
            actor_type: 'staff',
            reason: 'تأیید نوبت پس از هماهنگی تلفنی',
            created_at: '2026-11-24T10:00:00Z',
          },
        ],
      ],
    ]),
  };

  const server = http.createServer(async (req, res) => {
    const url = new URL(req.url, `http://${req.headers.host}`);
    const pathname = url.pathname;

    let rawBody = '';
    req.on('data', (chunk) => {
      rawBody += chunk;
    });
    await once(req, 'end');
    const body = rawBody ? JSON.parse(rawBody) : null;

    state.requests.push({
      method: req.method,
      pathname,
      search: url.search,
      tenantHeader: req.headers['x-tenant-id'] || null,
      body,
    });

    const send = (status, payload) => {
      res.writeHead(status, { 'Content-Type': 'application/json; charset=utf-8' });
      res.end(JSON.stringify(payload));
    };

    if (pathname === '/v1/admin/auth/me') {
      if ((req.headers.cookie || '').indexOf('session_token=valid-token') === -1) {
        return send(401, { code: 'UNAUTHORIZED', message: 'احراز هویت الزامی است.' });
      }
      return send(200, {
        user: { id: 'u-1', full_name: 'کاربر آزمایشی', email: 'staff@example.com' },
        memberships: [
          { id: 'm-1', tenant_id: tenantA, tenant_name: 'کلینیک آسا', tenant_slug: 'asa', role: state.role },
          { id: 'm-2', tenant_id: tenantB, tenant_name: 'کلینیک بهار', tenant_slug: 'bahar', role: state.role },
        ],
      });
    }

    const activeTenant = req.headers['x-tenant-id'];
    if (!activeTenant) {
      return send(403, { code: 'NO_TENANT', message: 'شناسه کلینیک ارسال نشده است.' });
    }

    const allowedAppointmentRole = state.role === 'owner' || state.role === 'receptionist' || state.role === 'therapist';

    // List appointments
    if (pathname === '/v1/admin/appointments' && req.method === 'GET') {
      if (!allowedAppointmentRole) {
        return send(403, { code: 'FORBIDDEN', message: 'نقش شما اجازه مشاهده نوبت‌ها را ندارد.' });
      }
      if (state.failList) {
        return send(503, { code: 'UNAVAILABLE', message: 'فهرست نوبت‌ها موقتاً در دسترس نیست.' });
      }
      const statusFilter = url.searchParams.get('status');
      const thFilter = url.searchParams.get('therapist_id');
      const items = [...state.appointments.values()]
        .filter((a) => a.tenant_id === activeTenant)
        .filter((a) => !statusFilter || a.status === statusFilter)
        .filter((a) => !thFilter || a.therapist_id === thFilter);
      return send(200, items);
    }

    // Therapist slots
    const slotsMatch = pathname.match(/^\/v1\/admin\/therapists\/([^/]+)\/slots$/);
    if (slotsMatch && req.method === 'GET') {
      if (!allowedAppointmentRole) {
        return send(403, { code: 'FORBIDDEN', message: 'نقش شما اجازه مشاهده سانس‌ها را ندارد.' });
      }
      const thId = slotsMatch[1];
      const thSlots = (state.slots.get(thId) || []).filter((s) => s.tenant_id === activeTenant);
      return send(200, thSlots);
    }

    // Appointment history
    const histMatch = pathname.match(/^\/v1\/admin\/appointments\/([^/]+)\/history$/);
    if (histMatch && req.method === 'GET') {
      if (!allowedAppointmentRole) {
        return send(403, { code: 'FORBIDDEN', message: 'دسترسی مجاز نیست.' });
      }
      const apptId = histMatch[1];
      const appt = state.appointments.get(apptId);
      if (!appt || appt.tenant_id !== activeTenant) {
        return send(404, { code: 'NOT_FOUND', message: 'نوبت یافت نشد.' });
      }
      return send(200, state.history.get(apptId) || []);
    }

    // Confirm / Cancel / Reschedule
    const actionMatch = pathname.match(/^\/v1\/admin\/appointments\/([^/]+)\/(confirm|cancel|reschedule)$/);
    if (actionMatch && req.method === 'POST') {
      if (state.stallActionMs > 0) {
        await delay(state.stallActionMs);
      }
      if (!allowedAppointmentRole) {
        return send(403, { code: 'FORBIDDEN', message: 'نقش شما اجازه تغییر وضعیت نوبت را ندارد.' });
      }
      const [, apptId, action] = actionMatch;
      const appt = state.appointments.get(apptId);
      if (!appt || appt.tenant_id !== activeTenant) {
        return send(404, { code: 'NOT_FOUND', message: 'نوبت یافت نشد.' });
      }
      if (action === 'confirm') {
        if (appt.status !== 'pending') {
          return send(400, { code: 'ERROR', message: 'فقط نوبت در انتظار قابل تأیید است.' });
        }
        appt.status = 'confirmed';
        return send(200, appt);
      }
      if (action === 'cancel') {
        appt.status = 'cancelled';
        appt.cancellation_reason = body?.reason || '';
        return send(200, appt);
      }
      if (action === 'reschedule') {
        const newSlotId = body?.new_slot_id;
        if (newSlotId === state.conflictSlotId) {
          return send(409, {
            code: 'SLOT_UNAVAILABLE',
            message: 'سانس جدید انتخاب‌شده در دسترس نیست و قبلاً پر شده است.',
          });
        }
        const thSlots = state.slots.get(appt.therapist_id) || [];
        const newSlot = thSlots.find((s) => s.id === newSlotId && s.tenant_id === activeTenant);
        if (!newSlot) {
          return send(404, { code: 'NOT_FOUND', message: 'سانس جدید یافت نشد.' });
        }
        appt.slot_id = newSlot.id;
        appt.starts_at = newSlot.starts_at;
        appt.ends_at = newSlot.ends_at;
        newSlot.status = 'booked';
        const hist = state.history.get(apptId) || [];
        hist.push({
          id: `h-${hist.length + 1}`,
          appointment_id: apptId,
          from_status: 'confirmed',
          to_status: 'confirmed',
          action: 'rescheduled',
          actor_type: 'staff',
          reason: body?.reason || 'جابه‌جایی',
          created_at: '2026-11-26T10:00:00Z',
        });
        state.history.set(apptId, hist);
        return send(200, appt);
      }
    }

    return send(404, { code: 'NOT_FOUND', message: 'مسیر یافت نشد.' });
  });

  return {
    tenantA,
    tenantB,
    thA1,
    apptA1,
    apptA2,
    apptB1,
    slotA3Available,
    slotA4Conflict,
    state,
    listen: async () => {
      server.listen(0, '127.0.0.1');
      await once(server, 'listening');
      return `http://127.0.0.1:${server.address().port}`;
    },
    close: async () => {
      if (server.listening) {
        await new Promise((r) => server.close(r));
      }
    },
  };
}

test('P5-T04 Slice 1: Appointments SSR enforces clinic context, roles, filter preservation, and zero sample fallbacks', async () => {
  const fixture = createAppointmentFixtures();
  const apiUrl = await fixture.listen();
  const admin = await startAdminServer(apiUrl);

  try {
    // 1. Clinic A renders real appointments without sample names
    const resA = await fetch(`${admin.baseUrl}/appointments`, {
      headers: { Cookie: 'session_token=valid-token' },
    });
    assert.equal(resA.status, 200);
    assert.match(resA.headers.get('cache-control') || '', /no-store/);
    const htmlA = await resA.text();
    assert.match(htmlA, /نگار فرهادی/);
    assert.match(htmlA, /کیانوش راد/);
    assert.doesNotMatch(htmlA, /بهاره کاظمی/);
    assert.doesNotMatch(htmlA, /سارا محمدی|دکتر مریم علوی/);
    assert.doesNotMatch(htmlA, /\/v1\/admin\/appointments/);
    assert.doesNotMatch(htmlA, /\b(alert|confirm)\(/);
    const scriptMatch = htmlA.match(/<script type="module" src="(\/_astro\/[^"]+\.js)"><\/script>/);
    assert.ok(scriptMatch, 'Appointments page must include bundled client module script');
    const scriptRes = await fetch(`${admin.baseUrl}${scriptMatch[1]}`);
    assert.equal(scriptRes.status, 200);
    const scriptJs = await scriptRes.text();
    assert.doesNotMatch(scriptJs, /\/v1\/(admin|public)\//);
    assert.match(scriptJs, /\/api\/admin\/appointments/);
    assert.doesNotMatch(scriptJs, /\b(alert|confirm)\(/);

    // 2. Clinic B switching renders Clinic B only
    const resB = await fetch(`${admin.baseUrl}/appointments`, {
      headers: { Cookie: `session_token=valid-token; tenant_id=${fixture.tenantB}` },
    });
    assert.equal(resB.status, 200);
    const htmlB = await resB.text();
    assert.match(htmlB, /بهاره کاظمی/);
    assert.doesNotMatch(htmlB, /نگار فرهادی/);

    // 3. Forbidden role (content_manager) returns 403 and shows denied banner without sample data
    fixture.state.role = 'content_manager';
    const deniedRes = await fetch(`${admin.baseUrl}/appointments`, {
      headers: { Cookie: 'session_token=valid-token' },
    });
    assert.equal(deniedRes.status, 403);
    assert.match(deniedRes.headers.get('cache-control') || '', /no-store/);
    const deniedHtml = await deniedRes.text();
    assert.match(deniedHtml, /id="appointments-unavailable"/);
    assert.doesNotMatch(deniedHtml, /نگار فرهادی|سارا محمدی|دکتر مریم علوی/);
    fixture.state.role = 'receptionist';

    // 4. Upstream 503 fails closed with 503 and zero sample records
    fixture.state.failList = true;
    const failRes = await fetch(`${admin.baseUrl}/appointments`, {
      headers: { Cookie: 'session_token=valid-token' },
    });
    assert.equal(failRes.status, 503);
    const failHtml = await failRes.text();
    assert.match(failHtml, /id="appointments-unavailable"/);
    assert.doesNotMatch(failHtml, /نگار فرهادی|سارا محمدی/);
    fixture.state.failList = false;
  } finally {
    await admin.close();
    await fixture.close();
  }
});

test('P5-T04 Slice 1: BFF /api/admin/appointments/* enforces session, same-origin, clinic scope, conflict, and timeout', async () => {
  const fixture = createAppointmentFixtures();
  const apiUrl = await fixture.listen();
  const admin = await startAdminServer(apiUrl);

  try {
    // 1. Unauthenticated returns 401 JSON
    const unauth = await fetch(`${admin.baseUrl}/api/admin/appointments/${fixture.apptA1}/confirm`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: '{}',
    });
    assert.equal(unauth.status, 401);
    assert.equal(unauth.headers.get('cache-control'), 'private, no-store');

    // 2. Cross-origin blocked before Go
    const beforeCsrf = fixture.state.requests.length;
    const csrf = await fetch(`${admin.baseUrl}/api/admin/appointments/${fixture.apptA1}/confirm`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        Cookie: 'session_token=valid-token',
        Origin: 'https://evil.example',
      },
      body: '{}',
    });
    assert.equal(csrf.status, 403);
    assert.equal((await csrf.json()).code, 'CSRF_DETECTED');
    assert.equal(fixture.state.requests.length, beforeCsrf + 1);

    // 3. Cross-clinic confirm targeting Clinic A appointment while Clinic B is selected fails closed 404
    const crossTenant = await fetch(`${admin.baseUrl}/api/admin/appointments/${fixture.apptA1}/confirm`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        Cookie: `session_token=valid-token; tenant_id=${fixture.tenantB}`,
        Origin: admin.baseUrl,
      },
      body: '{}',
    });
    assert.equal(crossTenant.status, 404);
    assert.equal(fixture.state.appointments.get(fixture.apptA1).status, 'pending');

    // 4. Reschedule conflict returns 409
    const conflict = await fetch(`${admin.baseUrl}/api/admin/appointments/${fixture.apptA2}/reschedule`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        Cookie: 'session_token=valid-token',
        Origin: admin.baseUrl,
      },
      body: JSON.stringify({ new_slot_id: fixture.slotA4Conflict, reason: 'تغییر ساعت' }),
    });
    assert.equal(conflict.status, 409);
    assert.equal((await conflict.json()).code, 'SLOT_UNAVAILABLE');

    // 5. Upstream timeout maps to 504 GATEWAY_TIMEOUT
    fixture.state.stallActionMs = 3500;
    const timeoutRes = await fetch(`${admin.baseUrl}/api/admin/appointments/${fixture.apptA1}/confirm`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        Cookie: 'session_token=valid-token',
        Origin: admin.baseUrl,
      },
      body: '{}',
    });
    assert.equal(timeoutRes.status, 504);
    assert.equal((await timeoutRes.json()).code, 'GATEWAY_TIMEOUT');
    fixture.state.stallActionMs = 0;
  } finally {
    await admin.close();
    await fixture.close();
  }
});

test('P5-T04 Slice 1: Browser flows verify confirm double-click, reschedule conflict & success, history, and filter preservation', { skip: !CHROME_BIN }, async () => {
  const fixture = createAppointmentFixtures();
  const apiUrl = await fixture.listen();
  const admin = await startAdminServer(apiUrl);
  const profileDir = await mkdtemp(join(tmpdir(), 'psy-p5-t04-appt-chrome-'));
  const dbgPort = await getFreePort();

  const chrome = spawn(CHROME_BIN, [
    '--headless=new',
    '--no-sandbox',
    '--disable-gpu',
    `--remote-debugging-port=${dbgPort}`,
    `--user-data-dir=${profileDir}`,
    'about:blank',
  ], { stdio: ['ignore', 'pipe', 'pipe'] });

  let ws;
  try {
    let wsUrl = '';
    for (let i = 0; i < 40; i++) {
      try {
        const listRes = await fetch(`http://127.0.0.1:${dbgPort}/json/list`);
        const pages = await listRes.json();
        const page = pages.find((p) => p.type === 'page');
        if (page?.webSocketDebuggerUrl) {
          wsUrl = page.webSocketDebuggerUrl;
          break;
        }
      } catch {
        // wait
      }
      await delay(100);
    }
    assert.ok(wsUrl, 'Chrome DevTools WebSocket URL must become available');

    ws = new WebSocket(wsUrl);
    await once(ws, 'open');

    let msgId = 0;
    const pending = new Map();
    ws.addEventListener('message', (ev) => {
      const msg = JSON.parse(ev.data);
      if (msg.id && pending.has(msg.id)) {
        const { resolve, reject } = pending.get(msg.id);
        pending.delete(msg.id);
        if (msg.error) reject(new Error(msg.error.message));
        else resolve(msg.result);
      }
    });

    const cdp = (method, params = {}) => {
      const id = ++msgId;
      ws.send(JSON.stringify({ id, method, params }));
      return new Promise((resolve, reject) => {
        pending.set(id, { resolve, reject });
      });
    };

    const evalJs = async (expression) => {
      const res = await cdp('Runtime.evaluate', { expression, awaitPromise: true, returnByValue: true });
      if (res.exceptionDetails) {
        throw new Error(`Browser JS exception: ${JSON.stringify(res.exceptionDetails)}`);
      }
      return res.result?.value;
    };

    const goto = async (url) => {
      await cdp('Page.navigate', { url });
      for (let i = 0; i < 50; i++) {
        if (await evalJs('document.readyState') === 'complete') break;
        await delay(50);
      }
    };

    await cdp('Page.enable');
    await cdp('Network.enable');
    await cdp('Network.setCookie', {
      name: 'session_token',
      value: 'valid-token',
      url: admin.baseUrl,
    });

    // 1. Confirm appointment on filtered view (?status=pending) with double-click -> 1 POST & preserves filter
    await goto(`${admin.baseUrl}/appointments?status=pending`);
    const confirmsBefore = fixture.state.requests.filter((r) => r.pathname.endsWith('/confirm')).length;
    await evalJs(`(() => {
      const b = document.querySelector('.confirm-btn[data-id="${fixture.apptA1}"]');
      b.click();
      b.click();
    })()`);
    for (let i = 0; i < 40; i++) {
      const text = await evalJs('document.body.innerText');
      if (!text.includes('نگار فرهادی')) break;
      await delay(100);
    }
    assert.equal(await evalJs('window.location.search'), '?status=pending');
    assert.equal(fixture.state.appointments.get(fixture.apptA1).status, 'confirmed');
    const confirmsAfter = fixture.state.requests.filter((r) => r.pathname.endsWith('/confirm')).length;
    assert.equal(confirmsAfter - confirmsBefore, 1, 'Double click on confirm must send only one POST');

    // 2. Reschedule conflict preserves input, then successful reschedule updates appointment
    await goto(`${admin.baseUrl}/appointments?status=confirmed`);
    await evalJs(`document.querySelector('.reschedule-btn[data-id="${fixture.apptA2}"]').click()`);
    for (let i = 0; i < 30; i++) {
      const count = await evalJs('document.querySelectorAll("#reschedule-new-slot option").length');
      const val = await evalJs('document.getElementById("reschedule-new-slot").value');
      if (count >= 2 && val) break;
      await delay(100);
    }
    // Verify only available slots are listed (not booked slotA2)
    const slotValues = await evalJs(`Array.from(document.querySelectorAll('#reschedule-new-slot option')).map(o => o.value)`);
    assert.ok(!slotValues.includes('30000000-0000-4000-8000-000000000002'));
    assert.ok(slotValues.includes(fixture.slotA3Available));
    assert.ok(slotValues.includes(fixture.slotA4Conflict));

    // Trigger conflict on slotA4Conflict
    await evalJs(`(() => {
      document.getElementById('reschedule-new-slot').value = '${fixture.slotA4Conflict}';
      document.getElementById('reschedule-reason').value = 'درخواست بیمار';
      document.getElementById('do-reschedule-btn').click();
    })()`);
    await delay(300);
    const conflictText = await evalJs('document.getElementById("reschedule-err-msg")?.textContent || ""');
    assert.match(conflictText, /پر شده است|در دسترس نیست/);
    assert.equal(await evalJs('document.getElementById("reschedule-reason").value'), 'درخواست بیمار');

    // Now pick available slotA3Available and double-click submit -> 1 POST & persists
    const reschedBefore = fixture.state.requests.filter((r) => r.pathname.endsWith('/reschedule')).length;
    await evalJs(`(() => {
      document.getElementById('reschedule-new-slot').value = '${fixture.slotA3Available}';
      const btn = document.getElementById('do-reschedule-btn');
      btn.click();
      btn.click();
    })()`);
    for (let i = 0; i < 40; i++) {
      if (fixture.state.appointments.get(fixture.apptA2).slot_id === fixture.slotA3Available) {
        const modalHidden = await evalJs('document.getElementById("reschedule-modal").classList.contains("hidden")');
        if (modalHidden) break;
      }
      await delay(100);
    }
    assert.equal(fixture.state.appointments.get(fixture.apptA2).slot_id, fixture.slotA3Available);
    const reschedAfter = fixture.state.requests.filter((r) => r.pathname.endsWith('/reschedule')).length;
    assert.equal(reschedAfter - reschedBefore, 1, 'Double click on reschedule must send only one POST');

    // 3. History modal renders real actor_type and reason (not undefined)
    await evalJs(`document.querySelector('.history-btn[data-id="${fixture.apptA2}"]').click()`);
    for (let i = 0; i < 30; i++) {
      const txt = await evalJs('document.getElementById("history-content")?.textContent || ""');
      if (txt.includes('درخواست بیمار')) break;
      await delay(100);
    }
    const histTxt = await evalJs('document.getElementById("history-content")?.textContent || ""');
    assert.match(histTxt, /درخواست بیمار/);
    assert.match(histTxt, /پرسنل کلینیک|staff/);
    assert.doesNotMatch(histTxt, /undefined/);
  } finally {
    if (ws && ws.readyState === WebSocket.OPEN) {
      ws.close();
    }
    if (chrome.exitCode === null) {
      chrome.kill('SIGKILL');
      await once(chrome, 'exit').catch(() => {});
    }
    await rm(profileDir, { recursive: true, force: true }).catch(() => {});
    await admin.close();
    await fixture.close();
  }
});
