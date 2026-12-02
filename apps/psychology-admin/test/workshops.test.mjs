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

const CHROME_CANDIDATES = [
  process.env.CHROME_BIN,
  '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome',
  '/usr/bin/google-chrome',
  '/usr/bin/chromium',
].filter(Boolean);

const CHROME_BIN = CHROME_CANDIDATES.find((p) => existsSync(p));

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

async function getFreePort() {
  const srv = http.createServer();
  srv.listen(0, '127.0.0.1');
  await once(srv, 'listening');
  const { port } = srv.address();
  await new Promise((r) => srv.close(r));
  return port;
}

function createWorkshopFixtures() {
  const tenantA = '11111111-1111-1111-1111-111111111111';
  const tenantB = '22222222-2222-2222-2222-222222222222';
  const wsA1 = 'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaa1';
  const wsB1 = 'bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbb1';
  const regA1 = 'cccccccc-cccc-cccc-cccc-ccccccccccc1';

  const state = {
    role: 'owner', // 'owner' | 'receptionist' | 'content_manager'
    failList: false,
    stallActionMs: 0,
    stallWorkshopDetailMs: 0,
    activeConfirmedConflict: false,
    requests: [],
    workshops: new Map([
      [
        wsA1,
        {
          tenant_id: tenantA,
          id: wsA1,
          title: 'کارگاه تخصصی کلینیک آسا',
          slug: 'asa-workshop',
          topic: 'تنظیم هیجان',
          description: 'توضیحات کارگاه کلینیک آسا',
          instructor_name: 'دکتر سمیعی',
          location: 'تهران، کلینیک آسا',
          starts_at: '2026-12-20T10:00:00Z',
          ends_at: '2026-12-20T14:00:00Z',
          registration_deadline: '2026-12-19T23:59:00Z',
          capacity: 10,
          confirmed_count: 3,
          pending_count: 1,
          price_rials: 5000000,
          status: 'draft',
          created_at: '2026-11-20T10:00:00Z',
          updated_at: '2026-11-20T10:00:00Z',
        },
      ],
      [
        wsB1,
        {
          tenant_id: tenantB,
          id: wsB1,
          title: 'کارگاه تخصصی کلینیک بهار',
          slug: 'bahar-workshop',
          topic: 'فرزندپروری',
          description: 'توضیحات کارگاه کلینیک بهار',
          instructor_name: 'دکتر رضوی',
          location: 'تهران، کلینیک بهار',
          starts_at: '2026-12-22T10:00:00Z',
          ends_at: '2026-12-22T14:00:00Z',
          registration_deadline: '2026-12-21T23:59:00Z',
          capacity: 15,
          confirmed_count: 2,
          pending_count: 0,
          price_rials: 3000000,
          status: 'published',
          created_at: '2026-11-21T10:00:00Z',
          updated_at: '2026-11-21T10:00:00Z',
        },
      ],
    ]),
    registrations: new Map([
      [
        wsA1,
        [
          {
            id: regA1,
            guest_name: 'نازنین کریمی',
            guest_phone: '09121234567',
            status: 'confirmed',
            purchase_id: 'dddddddd-dddd-dddd-dddd-ddddddddddd1',
            expires_at: null,
            created_at: '2026-11-22T09:00:00Z',
          },
        ],
      ],
      [wsB1, []],
    ]),
  };

  let createdCounter = 0;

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
      hostHeader: req.headers['host'] || null,
      forwardedHost: req.headers['x-forwarded-host'] || null,
      cookie: req.headers['cookie'] || null,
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
        user: { id: 'u-1', full_name: 'دکتر سمیعی', email: 'samiei@example.com' },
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

    // List workshops
    if (pathname === '/v1/admin/workshops' && req.method === 'GET') {
      if (state.failList) {
        return send(503, { code: 'UNAVAILABLE', message: 'فهرست کارگاه‌ها موقتاً در دسترس نیست.' });
      }
      const statusFilter = url.searchParams.get('status');
      const items = [...state.workshops.values()]
        .filter((w) => w.tenant_id === activeTenant)
        .filter((w) => !statusFilter || w.status === statusFilter);
      return send(200, items);
    }

    // Create workshop
    if (pathname === '/v1/admin/workshops' && req.method === 'POST') {
      if (state.stallActionMs > 0) {
        await delay(state.stallActionMs);
      }
      if (state.role !== 'owner' && state.role !== 'content_manager') {
        return send(403, { code: 'FORBIDDEN', message: 'نقش شما اجازهٔ ایجاد کارگاه را ندارد.' });
      }
      createdCounter += 1;
      const newId = `eeeeeeee-eeee-eeee-eeee-eeeeeeeeeee${createdCounter}`;
      const created = {
        tenant_id: activeTenant,
        id: newId,
        title: body.title,
        slug: body.slug,
        topic: body.topic || '',
        description: body.description || '',
        instructor_name: body.instructor_name,
        location: body.location,
        starts_at: body.starts_at,
        ends_at: body.ends_at,
        registration_deadline: body.registration_deadline,
        capacity: body.capacity,
        confirmed_count: 0,
        pending_count: 0,
        price_rials: body.price_rials,
        status: 'draft',
        created_at: '2026-11-26T09:00:00Z',
        updated_at: '2026-11-26T09:00:00Z',
      };
      state.workshops.set(newId, created);
      state.registrations.set(newId, []);
      return send(201, created);
    }

    // Registrations cancel
    const regCancelMatch = pathname.match(/^\/v1\/admin\/workshops\/([^/]+)\/registrations\/([^/]+)\/cancel$/);
    if (regCancelMatch && req.method === 'POST') {
      if (state.stallActionMs > 0) {
        await delay(state.stallActionMs);
      }
      if (state.role !== 'owner' && state.role !== 'receptionist') {
        return send(403, { code: 'FORBIDDEN', message: 'فقط پذیرش یا مالک مجاز به لغو ثبت‌نام است.' });
      }
      const [, wId, rId] = regCancelMatch;
      const ws = state.workshops.get(wId);
      if (!ws || ws.tenant_id !== activeTenant) {
        return send(404, { code: 'NOT_FOUND', message: 'کارگاه یافت نشد.' });
      }
      const regs = state.registrations.get(wId) || [];
      const reg = regs.find((r) => r.id === rId);
      if (!reg) {
        return send(404, { code: 'NOT_FOUND', message: 'ثبت‌نام یافت نشد.' });
      }
      if (reg.status === 'confirmed') {
        ws.confirmed_count = Math.max(0, ws.confirmed_count - 1);
      }
      reg.status = 'cancelled';
      return send(200, { message: 'ثبت‌نام با موفقیت لغو شد.' });
    }

    // List registrations
    const regListMatch = pathname.match(/^\/v1\/admin\/workshops\/([^/]+)\/registrations$/);
    if (regListMatch && req.method === 'GET') {
      if (state.role !== 'owner' && state.role !== 'receptionist') {
        return send(403, { code: 'FORBIDDEN', message: 'مشاهده فهرست شرکت‌کنندگان فقط برای مالک و پذیرش مجاز است.' });
      }
      const wId = regListMatch[1];
      const ws = state.workshops.get(wId);
      if (!ws || ws.tenant_id !== activeTenant) {
        return send(404, { code: 'NOT_FOUND', message: 'کارگاه یافت نشد.' });
      }
      return send(200, state.registrations.get(wId) || []);
    }

    // Workshop action: publish / close / cancel
    const actionMatch = pathname.match(/^\/v1\/admin\/workshops\/([^/]+)\/(publish|close|cancel)$/);
    if (actionMatch && req.method === 'POST') {
      if (state.stallActionMs > 0) {
        await delay(state.stallActionMs);
      }
      const [, wId, action] = actionMatch;
      if (action === 'cancel' && state.role !== 'owner') {
        return send(403, { code: 'FORBIDDEN', message: 'فقط مالک مطب مجاز به لغو کل کارگاه است.' });
      }
      if ((action === 'publish' || action === 'close') && state.role !== 'owner' && state.role !== 'content_manager') {
        return send(403, { code: 'FORBIDDEN', message: 'نقش شما اجازهٔ تغییر وضعیت انتشار کارگاه را ندارد.' });
      }
      const ws = state.workshops.get(wId);
      if (!ws || ws.tenant_id !== activeTenant) {
        return send(404, { code: 'NOT_FOUND', message: 'کارگاه یافت نشد.' });
      }
      ws.status = action === 'publish' ? 'published' : action === 'close' ? 'closed' : 'cancelled';
      return send(200, ws);
    }

    // Workshop detail / update
    const detailMatch = pathname.match(/^\/v1\/admin\/workshops\/([^/]+)$/);
    if (detailMatch) {
      const wId = detailMatch[1];
      const ws = state.workshops.get(wId);
      if (req.method === 'GET') {
        if (state.stallWorkshopDetailMs > 0) {
          await delay(state.stallWorkshopDetailMs);
        }
        if (!ws || ws.tenant_id !== activeTenant) {
          return send(404, { code: 'NOT_FOUND', message: 'کارگاه یافت نشد.' });
        }
        return send(200, ws);
      }
      if (req.method === 'PUT') {
        if (state.stallActionMs > 0) {
          await delay(state.stallActionMs);
        }
        if (state.role !== 'owner' && state.role !== 'content_manager') {
          return send(403, { code: 'FORBIDDEN', message: 'نقش شما اجازهٔ ویرایش کارگاه را ندارد.' });
        }
        if (!ws || ws.tenant_id !== activeTenant) {
          return send(404, { code: 'NOT_FOUND', message: 'کارگاه یافت نشد.' });
        }
        if (state.activeConfirmedConflict && (body.price_rials !== undefined || body.location !== undefined)) {
          return send(409, {
            code: 'CANNOT_MODIFY_ACTIVE',
            message: 'پس از ثبت‌نام قطعی، تغییر مبلغ، تاریخ‌ها یا مکان ممنوع است.',
          });
        }
        const active = ws.confirmed_count + ws.pending_count;
        if (body.capacity !== undefined && body.capacity < active) {
          return send(400, {
            code: 'CAPACITY_BELOW_ACTIVE',
            message: 'امکان کاهش ظرفیت به کمتر از ثبت‌نام‌های جاری وجود ندارد.',
          });
        }
        if (body.capacity !== undefined) ws.capacity = body.capacity;
        if (body.topic !== undefined) ws.topic = body.topic;
        return send(200, ws);
      }
    }

    return send(404, { code: 'NOT_FOUND', message: 'مسیر یافت نشد.' });
  });

  return {
    tenantA,
    tenantB,
    wsA1,
    wsB1,
    regA1,
    state,
    server,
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

test('P5-T02: Workshop SSR routes use verified clinic context and fail closed without sample fallbacks', async () => {
  const fixture = createWorkshopFixtures();
  const apiUrl = await fixture.listen();
  const admin = await startAdminServer(apiUrl);

  try {
    // 1. Clinic A list
    const resA = await fetch(`${admin.baseUrl}/workshops`, {
      headers: { Cookie: 'session_token=valid-token' },
    });
    assert.equal(resA.status, 200);
    assert.match(resA.headers.get('cache-control') || '', /no-store/);
    const htmlA = await resA.text();
    assert.match(htmlA, /کارگاه تخصصی کلینیک آسا/);
    assert.doesNotMatch(htmlA, /کارگاه تخصصی کلینیک بهار/);
    assert.doesNotMatch(htmlA, /دکتر مریم علوی/);

    // 2. Clinic switching via tenant_id cookie -> Clinic B list
    const resB = await fetch(`${admin.baseUrl}/workshops?status=published`, {
      headers: { Cookie: `session_token=valid-token; tenant_id=${fixture.tenantB}` },
    });
    assert.equal(resB.status, 200);
    const htmlB = await resB.text();
    assert.match(htmlB, /کارگاه تخصصی کلینیک بهار/);
    assert.doesNotMatch(htmlB, /کارگاه تخصصی کلینیک آسا/);
    const lastListReq = fixture.state.requests.filter((r) => r.pathname === '/v1/admin/workshops').pop();
    assert.equal(lastListReq.tenantHeader, fixture.tenantB);
    assert.equal(lastListReq.search, '?status=published');

    // 3. Upstream failure on /workshops must fail closed (503, no sample rows)
    fixture.state.failList = true;
    const resFail = await fetch(`${admin.baseUrl}/workshops`, {
      headers: { Cookie: 'session_token=valid-token' },
    });
    assert.equal(resFail.status, 503);
    assert.match(resFail.headers.get('cache-control') || '', /no-store/);
    const htmlFail = await resFail.text();
    assert.match(htmlFail, /id="workshops-unavailable"/);
    assert.doesNotMatch(htmlFail, /دکتر مریم علوی|کارگاه روان‌درمانی تحلیلی/);
    fixture.state.failList = false;

    // 4. Cross-clinic detail access must fail closed 404 without sample workshop or sample attendees
    const crossDetail = await fetch(`${admin.baseUrl}/workshops/${fixture.wsA1}`, {
      headers: { Cookie: `session_token=valid-token; tenant_id=${fixture.tenantB}` },
    });
    assert.equal(crossDetail.status, 404);
    assert.match(crossDetail.headers.get('cache-control') || '', /no-store/);
    const crossHtml = await crossDetail.text();
    assert.match(crossHtml, /id="workshop-unavailable"/);
    assert.doesNotMatch(crossHtml, /سارا محمدی|دکتر مریم علوی|کارگاه روان‌درمانی تحلیلی/);

    // 5. Content manager viewing detail gets 403 on registrations -> shows real workshop + explicit permission alert (no sample attendees)
    fixture.state.role = 'content_manager';
    const cmDetail = await fetch(`${admin.baseUrl}/workshops/${fixture.wsA1}`, {
      headers: { Cookie: 'session_token=valid-token' },
    });
    assert.equal(cmDetail.status, 200);
    const cmHtml = await cmDetail.text();
    assert.match(cmHtml, /کارگاه تخصصی کلینیک آسا/);
    assert.match(cmHtml, /id="registrations-unavailable"/);
    assert.doesNotMatch(cmHtml, /سارا محمدی|امیرحسین رضایی/);
    fixture.state.role = 'owner';

    // 6. Client scripts on /workshops/new and /workshops/[id] must target /api/admin/workshops (never /v1/admin/workshops or alert/confirm)
    for (const path of ['/workshops/new', `/workshops/${fixture.wsA1}`]) {
      const pageRes = await fetch(`${admin.baseUrl}${path}`, {
        headers: { Cookie: 'session_token=valid-token' },
      });
      assert.equal(pageRes.status, 200);
      assert.match(pageRes.headers.get('cache-control') || '', /no-store/);
      const pageHtml = await pageRes.text();
      assert.doesNotMatch(pageHtml, /\/v1\/admin\/workshops/, `${path} must not call /v1/admin/workshops directly`);
      assert.match(pageHtml, /\/api\/admin\/workshops/, `${path} must call /api/admin/workshops BFF`);
      assert.doesNotMatch(pageHtml, /\b(alert|confirm)\(/, `${path} must use inline status instead of blocking alert/confirm`);
    }
  } finally {
    await admin.close();
    await fixture.close();
  }
});

test('P5-T02: BFF /api/admin/workshops/* enforces session, same-origin, clinic scope, conflicts, roles, and timeout', async () => {
  const fixture = createWorkshopFixtures();
  const apiUrl = await fixture.listen();
  const admin = await startAdminServer(apiUrl);

  try {
    // 1. Unauthenticated fails closed 401
    const unauth = await fetch(`${admin.baseUrl}/api/admin/workshops`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ title: 'x' }),
    });
    assert.equal(unauth.status, 401);
    assert.equal(unauth.headers.get('cache-control'), 'private, no-store');

    // 2. Cross-origin blocked before Go
    const beforeCsrf = fixture.state.requests.length;
    const csrfRes = await fetch(`${admin.baseUrl}/api/admin/workshops/${fixture.wsA1}/publish`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        Cookie: 'session_token=valid-token',
        Origin: 'https://evil.example',
      },
      body: '{}',
    });
    assert.equal(csrfRes.status, 403);
    assert.equal((await csrfRes.json()).code, 'CSRF_DETECTED');
    assert.equal(fixture.state.requests.length, beforeCsrf + 1); // only /auth/me ran

    // 3. Create under Clinic B forwards verified X-Tenant-ID = tenantB
    const createRes = await fetch(`${admin.baseUrl}/api/admin/workshops`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        Cookie: `session_token=valid-token; tenant_id=${fixture.tenantB}`,
        Origin: admin.baseUrl,
      },
      body: JSON.stringify({
        title: 'کارگاه جدید کلینیک بهار',
        slug: 'new-bahar',
        instructor_name: 'دکتر رضوی',
        location: 'تهران',
        starts_at: '2027-01-10T10:00:00Z',
        ends_at: '2027-01-10T13:00:00Z',
        registration_deadline: '2027-01-09T23:59:00Z',
        capacity: 12,
        price_rials: 0,
      }),
    });
    assert.equal(createRes.status, 201);
    assert.equal(createRes.headers.get('cache-control'), 'private, no-store');
    const created = await createRes.json();
    assert.equal(created.tenant_id, fixture.tenantB);

    // 4. Capacity conflict (400) & Paid active workshop conflict (409)
    const capConflict = await fetch(`${admin.baseUrl}/api/admin/workshops/${fixture.wsA1}`, {
      method: 'PUT',
      headers: {
        'Content-Type': 'application/json',
        Cookie: 'session_token=valid-token',
        Origin: admin.baseUrl,
      },
      body: JSON.stringify({ capacity: 1 }),
    });
    assert.equal(capConflict.status, 400);
    assert.equal((await capConflict.json()).code, 'CAPACITY_BELOW_ACTIVE');

    fixture.state.activeConfirmedConflict = true;
    const paidConflict = await fetch(`${admin.baseUrl}/api/admin/workshops/${fixture.wsA1}`, {
      method: 'PUT',
      headers: {
        'Content-Type': 'application/json',
        Cookie: 'session_token=valid-token',
        Origin: admin.baseUrl,
      },
      body: JSON.stringify({ price_rials: 9000000 }),
    });
    assert.equal(paidConflict.status, 409);
    assert.equal((await paidConflict.json()).code, 'CANNOT_MODIFY_ACTIVE');
    fixture.state.activeConfirmedConflict = false;

    // 5. Forbidden role: receptionist cannot publish/cancel workshop, can cancel registration
    fixture.state.role = 'receptionist';
    const recPublish = await fetch(`${admin.baseUrl}/api/admin/workshops/${fixture.wsA1}/publish`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        Cookie: 'session_token=valid-token',
        Origin: admin.baseUrl,
      },
      body: '{}',
    });
    assert.equal(recPublish.status, 403);
    assert.equal((await recPublish.json()).code, 'FORBIDDEN');

    const recCancelReg = await fetch(`${admin.baseUrl}/api/admin/workshops/${fixture.wsA1}/registrations/${fixture.regA1}/cancel`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        Cookie: 'session_token=valid-token',
        Origin: admin.baseUrl,
      },
      body: '{}',
    });
    assert.equal(recCancelReg.status, 200);
    assert.equal(fixture.state.workshops.get(fixture.wsA1).confirmed_count, 2);

    // 6. Upstream timeout maps to 504 GATEWAY_TIMEOUT
    fixture.state.role = 'owner';
    fixture.state.stallActionMs = 3500;
    const timeoutRes = await fetch(`${admin.baseUrl}/api/admin/workshops/${fixture.wsA1}/publish`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        Cookie: 'session_token=valid-token',
        Origin: admin.baseUrl,
      },
      body: '{}',
    });
    assert.equal(timeoutRes.status, 504);
    assert.equal(timeoutRes.headers.get('cache-control'), 'private, no-store');
    assert.equal((await timeoutRes.json()).code, 'GATEWAY_TIMEOUT');
    fixture.state.stallActionMs = 0;
  } finally {
    await admin.close();
    await fixture.close();
  }
});

test('P5-T02: Browser UI flows verify clinic switch, single-flight actions, input preservation on errors/timeouts, and persisted status', { skip: !CHROME_BIN }, async () => {
  const fixture = createWorkshopFixtures();
  const apiUrl = await fixture.listen();
  const admin = await startAdminServer(apiUrl);
  const profileDir = await mkdtemp(join(tmpdir(), 'psy-p5-t02-chrome-'));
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
        const ready = await evalJs('document.readyState');
        if (ready === 'complete') break;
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

    // 1. Two-clinic switching in browser
    await goto(`${admin.baseUrl}/workshops`);
    const listTextA = await evalJs('document.body.innerText');
    assert.match(listTextA, /کارگاه تخصصی کلینیک آسا/);

    await cdp('Network.setCookie', {
      name: 'tenant_id',
      value: fixture.tenantB,
      url: admin.baseUrl,
    });
    await goto(`${admin.baseUrl}/workshops`);
    const listTextB = await evalJs('document.body.innerText');
    assert.match(listTextB, /کارگاه تخصصی کلینیک بهار/);

    // Switch back to Clinic A
    await cdp('Network.setCookie', {
      name: 'tenant_id',
      value: fixture.tenantA,
      url: admin.baseUrl,
    });

    // 2. /workshops/new: forbidden role preserves inputs; owner double-click creates once and redirects
    fixture.state.role = 'receptionist';
    await goto(`${admin.baseUrl}/workshops/new`);
    await evalJs(`(() => {
      document.getElementById('title').value = 'کارگاه آزمایشی جدید';
      document.getElementById('slug').value = 'new-test-ws';
      document.getElementById('instructor_name').value = 'دکتر امیری';
      document.getElementById('location').value = 'تهران، کلینیک آسا';
      document.getElementById('starts_at').value = '2027-02-10T10:00';
      document.getElementById('ends_at').value = '2027-02-10T14:00';
      document.getElementById('registration_deadline').value = '2027-02-09T20:00';
      document.getElementById('capacity').value = '18';
      document.getElementById('price_rials').value = '2000000';
      document.getElementById('submit-btn').click();
    })()`);
    await delay(300);
    const errNew = await evalJs('document.getElementById("form-error")?.textContent || ""');
    assert.match(errNew, /اجازهٔ ایجاد کارگاه را ندارد/);
    const preservedTitle = await evalJs('document.getElementById("title").value');
    assert.equal(preservedTitle, 'کارگاه آزمایشی جدید');

    fixture.state.role = 'owner';
    const createsBefore = fixture.state.requests.filter((r) => r.method === 'POST' && r.pathname === '/v1/admin/workshops').length;
    await evalJs(`(() => {
      const btn = document.getElementById('submit-btn');
      btn.click();
      btn.click();
    })()`);
    for (let i = 0; i < 40; i++) {
      const href = await evalJs('window.location.pathname');
      if (href.startsWith('/workshops/eeeeeeee-')) break;
      await delay(100);
    }
    const afterPath = await evalJs('window.location.pathname');
    assert.match(afterPath, /^\/workshops\/eeeeeeee-/);
    const createsAfter = fixture.state.requests.filter((r) => r.method === 'POST' && r.pathname === '/v1/admin/workshops').length;
    assert.equal(createsAfter - createsBefore, 1, 'Double click on create must send only one POST');

    // 3. /workshops/[wsA1]: capacity conflict preserves input; double-click publish fires once and reloads with persisted status
    await goto(`${admin.baseUrl}/workshops/${fixture.wsA1}`);
    await evalJs(`(() => {
      document.getElementById('capacity-input').value = '1';
      document.getElementById('topic-input').value = 'موضوع اصلاح‌شده';
      document.getElementById('capacity-form').requestSubmit();
    })()`);
    await delay(300);
    const capErr = await evalJs('document.getElementById("capacity-msg")?.textContent || ""');
    assert.match(capErr, /کمتر از/);
    assert.equal(await evalJs('document.getElementById("capacity-input").value'), '1');
    assert.equal(await evalJs('document.getElementById("topic-input").value'), 'موضوع اصلاح‌شده');

    // Forbidden role on cancel workshop shows inline alert
    fixture.state.role = 'receptionist';
    await evalJs('document.getElementById("btn-cancel").click()');
    await delay(300);
    const actionErr = await evalJs('document.getElementById("workshop-action-msg")?.textContent || ""');
    assert.match(actionErr, /مالک مطب/);

    // Owner double-clicks publish -> 1 POST -> reloads showing published & btn-close
    fixture.state.role = 'owner';
    const pubBefore = fixture.state.requests.filter((r) => r.pathname.endsWith('/publish')).length;
    await evalJs(`(() => {
      const b = document.getElementById('btn-publish');
      b.click();
      b.click();
    })()`);
    for (let i = 0; i < 40; i++) {
      const hasClose = await evalJs('Boolean(document.getElementById("btn-close"))');
      if (hasClose) break;
      await delay(100);
    }
    assert.equal(await evalJs('Boolean(document.getElementById("btn-close"))'), true);
    const pubAfter = fixture.state.requests.filter((r) => r.pathname.endsWith('/publish')).length;
    assert.equal(pubAfter - pubBefore, 1, 'Double click on publish must send only one POST');

    // Cancel registration in browser
    await evalJs('document.querySelector(".btn-cancel-reg").click()');
    for (let i = 0; i < 40; i++) {
      const text = await evalJs('document.body.innerText');
      if (text.includes('لغو شده')) break;
      await delay(100);
    }
    assert.equal(fixture.state.workshops.get(fixture.wsA1).confirmed_count, 2);

    // Timeout during capacity update preserves input and surfaces 504 message
    fixture.state.stallActionMs = 3500;
    await evalJs(`(() => {
      document.getElementById('capacity-input').value = '25';
      document.getElementById('capacity-form').requestSubmit();
    })()`);
    for (let i = 0; i < 45; i++) {
      const msg = await evalJs('document.getElementById("capacity-msg")?.textContent || ""');
      if (msg.includes('زمان مجاز')) break;
      await delay(100);
    }
    const timeoutMsg = await evalJs('document.getElementById("capacity-msg")?.textContent || ""');
    assert.match(timeoutMsg, /زمان مجاز/);
    assert.equal(await evalJs('document.getElementById("capacity-input").value'), '25');
    fixture.state.stallActionMs = 0;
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
