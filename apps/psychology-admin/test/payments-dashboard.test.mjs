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

function createPaymentFixtures() {
  const tenantA = '11111111-1111-1111-1111-111111111111';
  const tenantB = '22222222-2222-2222-2222-222222222222';
  const purA1 = '50000000-0000-4000-8000-000000000001';
  const purB1 = '60000000-0000-4000-8000-000000000001';

  const state = {
    role: 'owner', // 'owner' | 'receptionist' | 'content_manager' | 'therapist'
    failPayments: false,
    stallRefundMs: 0,
    duplicateRef: 'REF-USED-ALREADY',
    requests: [],
    purchases: new Map([
      [
        purA1,
        {
          tenant_id: tenantA,
          id: purA1,
          item_type: 'workshop',
          item_id: 'reg-a1',
          title_snapshot: 'کارگاه تنظیم هیجان کلینیک آسا',
          amount_rials: 4500000,
          status: 'refund_required',
          tracking_code: 'ZP-A1001',
          created_at: '2026-11-24T10:00:00Z',
        },
      ],
      [
        purB1,
        {
          tenant_id: tenantB,
          id: purB1,
          item_type: 'course',
          item_id: 'crs-b1',
          title_snapshot: 'دوره درمان شناختی کلینیک بهار',
          amount_rials: 8000000,
          status: 'refund_required',
          tracking_code: 'ZP-B2002',
          created_at: '2026-11-24T11:00:00Z',
        },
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
        user: { id: 'u-1', full_name: 'دکتر مالک', email: 'owner@example.com' },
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

    if (pathname === '/v1/admin/payments' && req.method === 'GET') {
      if (state.role !== 'owner') {
        return send(403, { code: 'FORBIDDEN', message: 'مشاهده پرداخت‌ها و بازپرداخت فقط برای مالک مجاز است.' });
      }
      if (state.failPayments) {
        return send(503, { code: 'UNAVAILABLE', message: 'سرویس پرداخت‌ها موقتاً در دسترس نیست.' });
      }
      const statusFilter = url.searchParams.get('status');
      const items = [...state.purchases.values()]
        .filter((p) => p.tenant_id === activeTenant)
        .filter((p) => !statusFilter || p.status === statusFilter);
      return send(200, items);
    }

    const refundMatch = pathname.match(/^\/v1\/admin\/payments\/([^/]+)\/refund$/);
    if (refundMatch && req.method === 'POST') {
      if (state.stallRefundMs > 0) {
        await delay(state.stallRefundMs);
      }
      if (state.role !== 'owner') {
        return send(403, { code: 'FORBIDDEN', message: 'ثبت بازپرداخت فقط برای مالک مجاز است.' });
      }
      const purchaseId = refundMatch[1];
      const purchase = state.purchases.get(purchaseId);
      if (!purchase || purchase.tenant_id !== activeTenant) {
        return send(404, { code: 'NOT_FOUND', message: 'خرید مورد نظر یافت نشد.' });
      }
      if (purchase.status === 'refunded') {
        return send(409, { code: 'ALREADY_REFUNDED', message: 'این خرید قبلاً بازپرداخت شده است.' });
      }
      if (body?.reference_number === state.duplicateRef) {
        return send(409, { code: 'DUPLICATE_REFERENCE', message: 'این شماره مرجع بازپرداخت قبلاً برای پرداخت دیگری ثبت شده است.' });
      }
      if (!body?.reason || !String(body.reason).trim()) {
        return send(400, { code: 'VALIDATION_ERROR', message: 'دلیل ثبت بازپرداخت الزامی است.' });
      }
      if (body?.amount_rials !== purchase.amount_rials) {
        return send(400, { code: 'AMOUNT_MISMATCH', message: 'مبلغ بازپرداخت با مبلغ خرید همخوانی ندارد.' });
      }
      purchase.status = 'refunded';
      return send(200, {
        refund_id: 'ref-new-1',
        purchase_id: purchase.id,
        reference_number: body.reference_number,
        amount_rials: purchase.amount_rials,
        registered_at: '2026-11-26T12:00:00Z',
      });
    }

    return send(404, { code: 'NOT_FOUND', message: 'مسیر یافت نشد.' });
  });

  return {
    tenantA,
    tenantB,
    purA1,
    purB1,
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

test('P5-T04 Slice 2: Payments SSR enforces owner role, clinic isolation, filters, and zero sample data', async () => {
  const fixture = createPaymentFixtures();
  const apiUrl = await fixture.listen();
  const admin = await startAdminServer(apiUrl);

  try {
    // 1. Owner sees Clinic A refund_required without sample records
    const resA = await fetch(`${admin.baseUrl}/payments`, {
      headers: { Cookie: 'session_token=valid-token' },
    });
    assert.equal(resA.status, 200);
    assert.match(resA.headers.get('cache-control') || '', /no-store/);
    const htmlA = await resA.text();
    assert.match(htmlA, /کارگاه تنظیم هیجان کلینیک آسا/);
    assert.doesNotMatch(htmlA, /دوره درمان شناختی کلینیک بهار/);
    assert.doesNotMatch(htmlA, /pur-101-uuid|ZP-987654321/);
    assert.doesNotMatch(htmlA, /\/v1\/admin\/payments/);

    const extMatch = htmlA.match(/<script type="module" src="(\/_astro\/[^"]+\.js)"><\/script>/);
    const inlineMatch = htmlA.match(/<script type="module">([\s\S]*?)<\/script>/);
    let scriptJs = '';
    if (extMatch) {
      const scriptRes = await fetch(`${admin.baseUrl}${extMatch[1]}`);
      scriptJs = await scriptRes.text();
    } else if (inlineMatch) {
      scriptJs = inlineMatch[1];
    }
    assert.ok(scriptJs.length > 0, 'Payments page must include client module script');
    assert.doesNotMatch(scriptJs, /\/v1\/admin\/payments/);
    assert.match(scriptJs, /\/api\/admin\/payments/);
    assert.doesNotMatch(scriptJs, /\b(alert|confirm)\(/);

    // 2. Clinic B sees Clinic B only
    const resB = await fetch(`${admin.baseUrl}/payments`, {
      headers: { Cookie: `session_token=valid-token; tenant_id=${fixture.tenantB}` },
    });
    assert.equal(resB.status, 200);
    const htmlB = await resB.text();
    assert.match(htmlB, /دوره درمان شناختی کلینیک بهار/);
    assert.doesNotMatch(htmlB, /کارگاه تنظیم هیجان کلینیک آسا/);

    // 3. Non-owner (receptionist) fails closed 403 without sample rows
    fixture.state.role = 'receptionist';
    const deniedRes = await fetch(`${admin.baseUrl}/payments`, {
      headers: { Cookie: 'session_token=valid-token' },
    });
    assert.equal(deniedRes.status, 403);
    const deniedHtml = await deniedRes.text();
    assert.match(deniedHtml, /id="payments-unavailable"/);
    assert.doesNotMatch(deniedHtml, /کارگاه تنظیم هیجان کلینیک آسا|pur-101-uuid/);
    fixture.state.role = 'owner';

    // 4. Upstream 503 fails closed 503 without sample rows
    fixture.state.failPayments = true;
    const failRes = await fetch(`${admin.baseUrl}/payments`, {
      headers: { Cookie: 'session_token=valid-token' },
    });
    assert.equal(failRes.status, 503);
    const failHtml = await failRes.text();
    assert.match(failHtml, /id="payments-unavailable"/);
    assert.doesNotMatch(failHtml, /کارگاه تنظیم هیجان کلینیک آسا|pur-101-uuid/);
    fixture.state.failPayments = false;
  } finally {
    await admin.close();
    await fixture.close();
  }
});

test('P5-T04 Slice 2: BFF /api/admin/payments/* enforces session, same-origin, clinic scope, and timeout', async () => {
  const fixture = createPaymentFixtures();
  const apiUrl = await fixture.listen();
  const admin = await startAdminServer(apiUrl);

  try {
    // 1. Unauthenticated fails closed 401
    const unauth = await fetch(`${admin.baseUrl}/api/admin/payments/${fixture.purA1}/refund`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ reference_number: 'REF-111', amount_rials: 4500000, reason: 'لغو' }),
    });
    assert.equal(unauth.status, 401);
    assert.equal(unauth.headers.get('cache-control'), 'private, no-store');

    // 2. Cross-origin blocked before Go
    const beforeCsrf = fixture.state.requests.length;
    const csrf = await fetch(`${admin.baseUrl}/api/admin/payments/${fixture.purA1}/refund`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        Cookie: 'session_token=valid-token',
        Origin: 'https://evil.example',
      },
      body: JSON.stringify({ reference_number: 'REF-111', amount_rials: 4500000, reason: 'لغو' }),
    });
    assert.equal(csrf.status, 403);
    assert.equal((await csrf.json()).code, 'CSRF_DETECTED');
    assert.equal(fixture.state.requests.length, beforeCsrf + 1);

    // 3. Cross-clinic refund targeting Clinic A purchase while Clinic B is selected fails closed 404
    const crossTenant = await fetch(`${admin.baseUrl}/api/admin/payments/${fixture.purA1}/refund`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        Cookie: `session_token=valid-token; tenant_id=${fixture.tenantB}`,
        Origin: admin.baseUrl,
      },
      body: JSON.stringify({ reference_number: 'REF-111', amount_rials: 4500000, reason: 'لغو' }),
    });
    assert.equal(crossTenant.status, 404);
    assert.equal(fixture.state.purchases.get(fixture.purA1).status, 'refund_required');

    // 4. Upstream timeout maps to 504
    fixture.state.stallRefundMs = 3500;
    const timeoutRes = await fetch(`${admin.baseUrl}/api/admin/payments/${fixture.purA1}/refund`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        Cookie: 'session_token=valid-token',
        Origin: admin.baseUrl,
      },
      body: JSON.stringify({ reference_number: 'REF-111', amount_rials: 4500000, reason: 'لغو' }),
    });
    assert.equal(timeoutRes.status, 504);
    assert.equal((await timeoutRes.json()).code, 'GATEWAY_TIMEOUT');
    fixture.state.stallRefundMs = 0;
  } finally {
    await admin.close();
    await fixture.close();
  }
});

test('P5-T04 Slice 2: Browser refund validation, duplicate submit lock, and completed refund preservation after refresh', { skip: !CHROME_BIN }, async () => {
  const fixture = createPaymentFixtures();
  const apiUrl = await fixture.listen();
  const admin = await startAdminServer(apiUrl);
  const profileDir = await mkdtemp(join(tmpdir(), 'psy-p5-t04-pay-chrome-'));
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

    // 1. Open refund modal on ?status=all so completed refund stays visible after refresh
    await goto(`${admin.baseUrl}/payments?status=all`);
    await evalJs(`document.querySelector('.btn-open-refund[data-purchase-id="${fixture.purA1}"]').click()`);

    // Duplicate reference error preserves inputs
    await evalJs(`(() => {
      document.getElementById('ref-number').value = '${fixture.state.duplicateRef}';
      document.getElementById('ref-reason').value = 'عودت کارت به کارت';
      document.getElementById('refund-form').requestSubmit();
    })()`);
    await delay(300);
    const dupErr = await evalJs('document.getElementById("modal-error")?.textContent || ""');
    assert.match(dupErr, /شماره مرجع/);
    assert.equal(await evalJs('document.getElementById("ref-number").value'), fixture.state.duplicateRef);
    assert.equal(await evalJs('document.getElementById("ref-reason").value'), 'عودت کارت به کارت');

    // 2. Valid refund with double-click submit -> exactly 1 POST -> reloads with ?status=all showing refunded badge & no action button
    const refundsBefore = fixture.state.requests.filter((r) => r.pathname.endsWith('/refund')).length;
    await evalJs(`(() => {
      document.getElementById('ref-number').value = 'REF-20261126-888';
      const btn = document.getElementById('refund-submit-btn');
      btn.click();
      btn.click();
    })()`);
    for (let i = 0; i < 40; i++) {
      const done = await evalJs('document.body.innerText.includes("بازپرداخت‌شده") && !document.querySelector(".btn-open-refund")');
      if (done) break;
      await delay(100);
    }
    assert.equal(await evalJs('window.location.search'), '?status=all');
    assert.equal(fixture.state.purchases.get(fixture.purA1).status, 'refunded');
    const refundsAfter = fixture.state.requests.filter((r) => r.pathname.endsWith('/refund')).length;
    assert.equal(refundsAfter - refundsBefore, 1, 'Double click on refund must send only one POST');

    // Refresh keeps refunded state and has no open-refund button on refunded item
    await goto(`${admin.baseUrl}/payments?status=refunded`);
    const refundedHtml = await evalJs('document.body.innerHTML');
    assert.match(refundedHtml, /کارگاه تنظیم هیجان کلینیک آسا/);
    assert.doesNotMatch(refundedHtml, /class="btn-open-refund"/);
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

function createDashboardFixtures() {
  const tenantA = '11111111-1111-1111-1111-111111111111';
  const tenantB = '22222222-2222-2222-2222-222222222222';
  const state = {
    role: 'owner',
    mode: 'ok', // 'ok' | 'unavailable' | 'timeout' | 'malformed'
    requests: [],
  };

  const metricsA = {
    tenant_id: tenantA,
    generated_at: '2026-11-26T12:00:00Z',
    workshops: {
      total_workshops: 4,
      published_workshops: 3,
      draft_workshops: 1,
      closed_workshops: 0,
      cancelled_workshops: 0,
      total_registrations: 19,
      confirmed_registrations: 17,
      pending_registrations: 2,
      cancelled_registrations: 0,
    },
    booking: {
      active_therapists: 3,
      total_slots: 40,
      available_slots: 12,
      booked_slots: 22,
      held_slots: 6,
      total_appointments: 25,
      confirmed_appointments: 22,
      pending_appointments: 3,
      completed_appointments: 11,
      cancelled_appointments: 2,
    },
    courses: {
      total_courses: 3,
      published_courses: 2,
      draft_courses: 1,
      archived_courses: 0,
      total_lessons: 18,
      total_entitlements: 41,
      active_entitlements: 39,
      revoked_entitlements: 2,
      pending_entitlements: 0,
    },
    financial: {
      total_purchases: 60,
      completed_purchases: 56,
      pending_purchases: 2,
      failed_purchases: 1,
      refund_required_purchases: 1,
      refunded_purchases: 2,
      gross_revenue_rials: 145000000,
      total_refunded_rials: 15000000,
      net_revenue_rials: 130000000,
      workshop_revenue_rials: 50000000,
      course_revenue_rials: 95000000,
    },
    payment_attempts: {
      total_attempts: 64,
      initiated_attempts: 64,
      verified_attempts: 58,
      failed_attempts: 6,
    },
    media: {
      total_assets: 9,
      total_bytes: 20971520,
      storage_quota_bytes: 10737418240,
      usage_percentage_permille: 2,
      usage_percentage: 0,
      public_bytes: 2097152,
      course_private_bytes: 18874368,
      video_count: 4,
      audio_count: 2,
      image_count: 3,
    },
  };

  const metricsBZero = {
    tenant_id: tenantB,
    generated_at: '2026-11-26T12:00:00Z',
    workshops: {
      total_workshops: 0, published_workshops: 0, draft_workshops: 0, closed_workshops: 0,
      cancelled_workshops: 0, total_registrations: 0, confirmed_registrations: 0,
      pending_registrations: 0, cancelled_registrations: 0,
    },
    booking: {
      active_therapists: 0, total_slots: 0, available_slots: 0, booked_slots: 0,
      held_slots: 0, total_appointments: 0, confirmed_appointments: 0,
      pending_appointments: 0, completed_appointments: 0, cancelled_appointments: 0,
    },
    courses: {
      total_courses: 0, published_courses: 0, draft_courses: 0, archived_courses: 0,
      total_lessons: 0, total_entitlements: 0, active_entitlements: 0,
      revoked_entitlements: 0, pending_entitlements: 0,
    },
    financial: {
      total_purchases: 0, completed_purchases: 0, pending_purchases: 0, failed_purchases: 0,
      refund_required_purchases: 0, refunded_purchases: 0, gross_revenue_rials: 0,
      total_refunded_rials: 0, net_revenue_rials: 0, workshop_revenue_rials: 0,
      course_revenue_rials: 0,
    },
    payment_attempts: { total_attempts: 0, initiated_attempts: 0, verified_attempts: 0, failed_attempts: 0 },
    media: {
      total_assets: 0, total_bytes: 0, storage_quota_bytes: 10737418240,
      usage_percentage_permille: 0, usage_percentage: 0, public_bytes: 0,
      course_private_bytes: 0, video_count: 0, audio_count: 0, image_count: 0,
    },
  };

  const server = http.createServer(async (req, res) => {
    const pathname = new URL(req.url, `http://${req.headers.host}`).pathname;
    state.requests.push({
      pathname,
      tenantHeader: req.headers['x-tenant-id'] || null,
      hostHeader: req.headers['host'] || null,
      forwardedHost: req.headers['x-forwarded-host'] || null,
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
        user: { id: 'u-1', full_name: 'دکتر مالک', email: 'owner@example.com' },
        memberships: [
          { id: 'm-1', tenant_id: tenantA, tenant_name: 'کلینیک آسا', tenant_slug: 'asa', role: state.role },
          { id: 'm-2', tenant_id: tenantB, tenant_name: 'کلینیک بهار', tenant_slug: 'bahar', role: state.role },
        ],
      });
    }

    const activeTenant = req.headers['x-tenant-id'];
    if (pathname === '/v1/admin/reports/metrics') {
      if (state.role !== 'owner') {
        return send(403, { code: 'FORBIDDEN', message: 'گزارش شاخص‌های مالی و کلان فقط برای مالک مطب در دسترس است.' });
      }
      if (state.mode === 'timeout') {
        await delay(3500);
      }
      if (state.mode === 'unavailable') {
        return send(503, { code: 'UNAVAILABLE', message: 'سرویس گزارش‌گیری موقتاً در دسترس نیست.' });
      }
      if (state.mode === 'malformed') {
        return send(200, {});
      }
      return send(200, activeTenant === tenantB ? metricsBZero : metricsA);
    }

    return send(404, { code: 'NOT_FOUND', message: 'یافت نشد.' });
  });

  return {
    tenantA,
    tenantB,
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

test('P5-T04 Slice 3: Dashboard metrics reflect real clinic data, deny non-owners, and never show fabricated totals', async () => {
  const fixture = createDashboardFixtures();
  const apiUrl = await fixture.listen();
  const admin = await startAdminServer(apiUrl);

  try {
    // 1. Owner Clinic A sees real metrics (13,000,000 toman), never sample 29,000,000 toman
    const resA = await fetch(`${admin.baseUrl}/`, {
      headers: { Cookie: 'session_token=valid-token' },
    });
    assert.equal(resA.status, 200);
    assert.match(resA.headers.get('cache-control') || '', /no-store/);
    const htmlA = await resA.text();
    assert.match(htmlA, /۱۳٬۰۰۰٬۰۰۰ تومان/);
    assert.match(htmlA, /۲۲ نوبت تأییدشده/);
    assert.doesNotMatch(htmlA, /۲۹٬۰۰۰٬۰۰۰ تومان|۱٫۵ گیگابایت|۱۷٬۰۰۰٬۰۰۰ تومان/);

    // 2. Clinic B zero metrics render cleanly without fallback totals
    const resB = await fetch(`${admin.baseUrl}/`, {
      headers: { Cookie: `session_token=valid-token; tenant_id=${fixture.tenantB}` },
    });
    assert.equal(resB.status, 200);
    const htmlB = await resB.text();
    assert.match(htmlB, /۰ تومان/);
    assert.match(htmlB, /۰ نوبت تأییدشده/);
    assert.doesNotMatch(htmlB, /۱۳٬۰۰۰٬۰۰۰ تومان|۲۹٬۰۰۰٬۰۰۰ تومان/);

    // 3. Non-owner (receptionist) receives 200 shell + quick links + denied alert with zero metric totals
    fixture.state.role = 'receptionist';
    const deniedRes = await fetch(`${admin.baseUrl}/`, {
      headers: { Cookie: 'session_token=valid-token' },
    });
    assert.equal(deniedRes.status, 200);
    const deniedHtml = await deniedRes.text();
    assert.match(deniedHtml, /id="metrics-denied"/);
    assert.match(deniedHtml, /دسترسی‌های سریع به بخش‌های پنل/);
    assert.doesNotMatch(deniedHtml, /۱۳٬۰۰۰٬۰۰۰ تومان|۲۹٬۰۰۰٬۰۰۰ تومان|درآمد خالص کلینیک/);
    fixture.state.role = 'owner';

    // 4. Upstream 503 unavailable -> 503 + #metrics-unavailable + zero fabricated totals
    fixture.state.mode = 'unavailable';
    const unavailRes = await fetch(`${admin.baseUrl}/`, {
      headers: { Cookie: 'session_token=valid-token' },
    });
    assert.equal(unavailRes.status, 503);
    assert.match(unavailRes.headers.get('cache-control') || '', /no-store/);
    const unavailHtml = await unavailRes.text();
    assert.match(unavailHtml, /id="metrics-unavailable"/);
    assert.doesNotMatch(unavailHtml, /۱۳٬۰۰۰٬۰۰۰ تومان|۲۹٬۰۰۰٬۰۰۰ تومان|درآمد خالص کلینیک/);

    // 5. Malformed {} payload -> 502 + #metrics-unavailable + zero fabricated totals
    fixture.state.mode = 'malformed';
    const badRes = await fetch(`${admin.baseUrl}/`, {
      headers: { Cookie: 'session_token=valid-token' },
    });
    assert.equal(badRes.status, 502);
    const badHtml = await badRes.text();
    assert.match(badHtml, /id="metrics-unavailable"/);
    assert.doesNotMatch(badHtml, /۲۹٬۰۰۰٬۰۰۰ تومان|درآمد خالص کلینیک/);
    fixture.state.mode = 'ok';
  } finally {
    await admin.close();
    await fixture.close();
  }
});

test('P5-T04 Slice 3: Browser checks dashboard clinic switch and unavailable metrics without fabricated totals', { skip: !CHROME_BIN }, async () => {
  const fixture = createDashboardFixtures();
  const apiUrl = await fixture.listen();
  const admin = await startAdminServer(apiUrl);
  const profileDir = await mkdtemp(join(tmpdir(), 'psy-p5-t04-dash-chrome-'));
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

    await goto(`${admin.baseUrl}/`);
    const textA = await evalJs('document.body.innerText');
    assert.match(textA, /۱۳٬۰۰۰٬۰۰۰ تومان/);

    fixture.state.mode = 'unavailable';
    await goto(`${admin.baseUrl}/`);
    const textErr = await evalJs('document.body.innerText');
    assert.match(textErr, /در دسترس نیست/);
    assert.doesNotMatch(textErr, /۲۹٬۰۰۰٬۰۰۰|۱۳٬۰۰۰٬۰۰۰/);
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
