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

import { fetchOnHost } from './http-host.mjs';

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

function createAppointmentFixtureServer() {
  const hostA = 'clinic-alpha.test';
  const hostB = 'clinic-beta.test';
  const apptPending = 'aaaaaaaa-1111-4000-8000-000000000001';
  const apptConfirmed = 'bbbbbbbb-2222-4000-8000-000000000002';
  const apptCancelled = 'cccccccc-3333-4000-8000-000000000003';
  const apptExpired = 'dddddddd-4444-4000-8000-000000000004';
  const pendingHash = 'hash_pending_123';
  const confirmedHash = 'hash_confirmed_456';
  const cancelledHash = 'hash_cancelled_789';
  const expiredHash = 'hash_expired_000';

  let currentPendingStatus = 'pending';

  const server = http.createServer((req, res) => {
    const url = new URL(req.url, `http://${req.headers.host || hostA}`);
    const pathname = url.pathname;
    const reqHost = (req.headers.host || '').split(':')[0].toLowerCase();

    const send = (status, payload, headers = {}) => {
      res.writeHead(status, {
        'Content-Type': 'application/json; charset=utf-8',
        'Cache-Control': 'private, no-store',
        ...headers,
      });
      res.end(JSON.stringify(payload));
    };

    if (pathname === '/v1/public/site') {
      if (reqHost === hostA) {
        return send(200, {
          name: 'کلینیک روان‌شناسی آلفا',
          title: 'دکتر آلفایی - کلینیک آلفا',
          palette_id: 'warm-amber',
          template_id: 'minimal',
          theme_radius: 'md',
          theme_scale: 'md',
          home_profile: { therapist_name: 'دکتر آلفایی' },
        });
      }
      if (reqHost === hostB) {
        return send(200, {
          name: 'کلینیک روان‌شناسی بتا',
          title: 'دکتر بتایی - کلینیک بتا',
          palette_id: 'ocean-calm',
          template_id: 'minimal',
          theme_radius: 'md',
          theme_scale: 'md',
          home_profile: { therapist_name: 'دکتر بتایی' },
        });
      }
      return send(404, { message: 'Clinic host not found' });
    }

    if (pathname === '/v1/public/therapists') {
      if (reqHost === hostA) {
        return send(200, [{
          id: '11111111-1111-4000-8000-000000000010',
          name: 'دکتر مریم علوی',
          slug: 'dr-alavi',
          title: 'روان‌شناس بالینی',
          session_duration_minutes: 45,
        }]);
      }
      return send(200, []);
    }

    if (pathname === '/v1/public/therapists/11111111-1111-4000-8000-000000000010/slots') {
      const now = new Date(Date.now() + 86400000);
      return send(200, [{
        id: '22222222-2222-4000-8000-000000000020',
        therapist_id: '11111111-1111-4000-8000-000000000010',
        starts_at: now.toISOString(),
        ends_at: new Date(now.getTime() + 45 * 60000).toISOString(),
        status: 'available',
      }]);
    }

    if (pathname === '/v1/public/appointments' && req.method === 'POST') {
      let bodyStr = '';
      req.on('data', chunk => { bodyStr += chunk; });
      req.on('end', () => {
        try {
          const body = JSON.parse(bodyStr);
          if (body.guest_phone === '09120000000') {
            return send(409, { code: 'SLOT_UNAVAILABLE', message: 'این سانس دیگر در دسترس نیست.' });
          }
          const now = new Date(Date.now() + 86400000);
          send(201, {
            id: apptPending,
            therapist_id: body.therapist_id,
            slot_id: body.slot_id,
            guest_name: body.guest_name,
            guest_lookup_hash: pendingHash,
            status: 'pending',
            expires_at: new Date(Date.now() + 7200000).toISOString(),
            starts_at: now.toISOString(),
            ends_at: new Date(now.getTime() + 45 * 60000).toISOString(),
          }, {
            'Set-Cookie': `appointment_lookup_${apptPending}=${pendingHash}; Path=/; HttpOnly; SameSite=Lax`,
          });
        } catch {
          send(400, { message: 'Invalid JSON' });
        }
      });
      return;
    }

    // Status endpoint: /v1/public/appointments/:id
    const statusMatch = pathname.match(/^\/v1\/public\/appointments\/([^/]+)$/);
    if (statusMatch && req.method === 'GET') {
      const id = statusMatch[1];
      const lookupHash = req.headers['x-guest-lookup-hash'];

      if (reqHost !== hostA) {
        return send(404, { code: 'NOT_FOUND', message: 'نوبت در این مطب یافت نشد.' });
      }

      if (id === 'transient-500') {
        return send(500, { message: 'خطای موقت پایگاه داده' });
      }

      const futureDate = new Date(Date.now() + 86400000).toISOString();
      const futureDateEnd = new Date(Date.now() + 86400000 + 45 * 60000).toISOString();

      if (id === apptPending && lookupHash === pendingHash) {
        return send(200, {
          id: apptPending,
          therapist_id: '11111111-1111-4000-8000-000000000010',
          slot_id: '22222222-2222-4000-8000-000000000020',
          guest_name: 'سهراب سپهری',
          guest_lookup_hash: pendingHash,
          status: currentPendingStatus,
          expires_at: new Date(Date.now() + 7200000).toISOString(),
          starts_at: futureDate,
          ends_at: futureDateEnd,
        });
      }

      if (id === apptConfirmed && lookupHash === confirmedHash) {
        return send(200, {
          id: apptConfirmed,
          therapist_id: '11111111-1111-4000-8000-000000000010',
          slot_id: '22222222-2222-4000-8000-000000000020',
          guest_name: 'پروین اعتصامی',
          guest_lookup_hash: confirmedHash,
          status: 'confirmed',
          expires_at: new Date(Date.now() + 7200000).toISOString(),
          starts_at: futureDate,
          ends_at: futureDateEnd,
        });
      }

      if (id === apptCancelled && lookupHash === cancelledHash) {
        return send(200, {
          id: apptCancelled,
          therapist_id: '11111111-1111-4000-8000-000000000010',
          slot_id: '22222222-2222-4000-8000-000000000020',
          guest_name: 'نیما یوشیج',
          guest_lookup_hash: cancelledHash,
          status: 'cancelled',
          expires_at: new Date(Date.now() - 3600000).toISOString(),
          starts_at: futureDate,
          ends_at: futureDateEnd,
        });
      }

      if (id === apptExpired && lookupHash === expiredHash) {
        return send(200, {
          id: apptExpired,
          therapist_id: '11111111-1111-4000-8000-000000000010',
          slot_id: '22222222-2222-4000-8000-000000000020',
          guest_name: 'فروغ فرخزاد',
          guest_lookup_hash: expiredHash,
          status: 'expired',
          expires_at: new Date(Date.now() - 3600000).toISOString(),
          starts_at: futureDate,
          ends_at: futureDateEnd,
        });
      }

      return send(404, { code: 'NOT_FOUND', message: 'نوبت یافت نشد یا توکن پیگیری نامعتبر است.' });
    }

    // Cancel endpoint: /v1/public/appointments/:id/cancel
    const cancelMatch = pathname.match(/^\/v1\/public\/appointments\/([^/]+)\/cancel$/);
    if (cancelMatch && req.method === 'POST') {
      const id = cancelMatch[1];
      const lookupHash = req.headers['x-guest-lookup-hash'];

      if (id === apptPending && lookupHash === pendingHash) {
        currentPendingStatus = 'cancelled';
        return send(200, {
          id: apptPending,
          status: 'cancelled',
        });
      }
      return send(404, { code: 'NOT_FOUND', message: 'نوبت یافت نشد یا توکن پیگیری نامعتبر است.' });
    }

    send(404, { message: 'Not found' });
  });

  return {
    server,
    hostA,
    hostB,
    apptPending,
    apptConfirmed,
    apptCancelled,
    apptExpired,
    pendingHash,
    confirmedHash,
    cancelledHash,
    expiredHash,
    resetPending: () => { currentPendingStatus = 'pending'; },
    listen: async () => {
      const port = await getFreePort();
      server.listen(port, '127.0.0.1');
      await once(server, 'listening');
      return port;
    },
    close: async () => {
      server.closeAllConnections();
      if (server.listening) await new Promise((r) => server.close(r));
    },
  };
}

async function startSiteProxy(apiPort) {
  const sitePort = await getFreePort();
  const child = spawn('node', ['./dist/server/entry.mjs'], {
    cwd: new URL('../', import.meta.url),
    env: {
      ...process.env,
      HOST: '127.0.0.1',
      PORT: String(sitePort),
      INTERNAL_API_URL: `http://127.0.0.1:${apiPort}`,
      NODE_ENV: 'production',
    },
    stdio: ['ignore', 'pipe', 'pipe'],
  });

  let stderr = '';
  await new Promise((resolve, reject) => {
    child.stdout.on('data', (chunk) => {
      if (chunk.toString().includes('Server listening on')) resolve();
    });
    child.stderr.on('data', (chunk) => {
      stderr += chunk.toString();
    });
    child.on('error', reject);
    setTimeout(() => reject(new Error(`Timeout waiting for site server: ${stderr}`)), 8000);
  });

  const proxyPort = await getFreePort();
  const proxy = http.createServer((req, res) => {
    const isApi = (req.url || '').startsWith('/v1/');
    const targetPort = isApi ? apiPort : sitePort;
    const outgoing = http.request(
      {
        hostname: '127.0.0.1',
        port: targetPort,
        path: req.url,
        method: req.method,
        headers: req.headers,
      },
      (upstreamRes) => {
        res.writeHead(upstreamRes.statusCode || 502, upstreamRes.headers);
        upstreamRes.pipe(res);
      }
    );
    outgoing.on('error', () => {
      if (!res.headersSent) res.writeHead(502);
      res.end();
    });
    req.pipe(outgoing);
  });
  proxy.listen(proxyPort, '127.0.0.1');
  await once(proxy, 'listening');

  return {
    baseUrl: `http://127.0.0.1:${proxyPort}`,
    proxyPort,
    close: async () => {
      proxy.closeAllConnections();
      if (proxy.listening) await new Promise((r) => proxy.close(r));
      if (child.exitCode === null) {
        child.kill('SIGTERM');
        await once(child, 'exit').catch(() => {});
      }
    },
  };
}

test('P5-T09 SSR: Authenticate appointment tracking, private cache, and host isolation', async () => {
  const fixture = createAppointmentFixtureServer();
  const apiPort = await fixture.listen();
  const site = await startSiteProxy(apiPort);

  try {
    const fetchPage = async (path, { host = fixture.hostA, cookie = '' } = {}) => {
      const headers = {
        Host: host,
        'X-Forwarded-Host': host,
      };
      if (cookie) headers.Cookie = cookie;
      const res = await fetchOnHost(`${site.baseUrl}${path}`, { headers });
      const text = await res.text();
      return { status: res.status, headers: res.headers, text };
    };

    // 1. Missing authorization -> 404 with warning alert, strictly private no-store
    const unauth = await fetchPage(`/appointments/${fixture.apptPending}`);
    assert.strictEqual(unauth.status, 404);
    assert.match(unauth.headers.get('cache-control') || '', /no-store/);
    assert.match(unauth.text, /دسترسی به اطلاعات نوبت محدود است/);
    assert.doesNotMatch(unauth.text, /سهراب سپهری/);

    // 2. Invalid / fabricated hash -> 404, no data leak
    const invalid = await fetchPage(`/appointments/${fixture.apptPending}?hash=fake-fabricated-hash`);
    assert.strictEqual(invalid.status, 404);
    assert.match(invalid.headers.get('cache-control') || '', /no-store/);
    assert.match(invalid.text, /دسترسی به اطلاعات نوبت محدود است/);
    assert.doesNotMatch(invalid.text, /سهراب سپهری/);

    // 3. Valid continuation via scoped cookie `appointment_lookup_<id>` -> 200 OK
    const cookieRes = await fetchPage(`/appointments/${fixture.apptPending}`, {
      cookie: `appointment_lookup_${fixture.apptPending}=${fixture.pendingHash}`,
    });
    assert.strictEqual(cookieRes.status, 200);
    assert.match(cookieRes.headers.get('cache-control') || '', /no-store/);
    assert.match(cookieRes.text, /سهراب سپهری/);
    assert.match(cookieRes.text, /در انتظار تأیید و تماس پذیرش/);
    assert.match(cookieRes.text, /لغو نوبت مشاوره/);

    // 4. Backward compatible query param -> sets cookie, returns 200 OK
    const legacy = await fetchPage(`/appointments/${fixture.apptConfirmed}?lookup_hash=${fixture.confirmedHash}`);
    assert.strictEqual(legacy.status, 200);
    assert.match(legacy.headers.get('cache-control') || '', /no-store/);
    const setCookie = legacy.headers.get('set-cookie') || '';
    assert.match(setCookie, new RegExp(`appointment_lookup_${fixture.apptConfirmed}=${fixture.confirmedHash}`));
    assert.match(legacy.text, /پروین اعتصامی/);
    assert.match(legacy.text, /تأییدشده و قطعی/);

    // 5. Expired appointment -> displays status without cancel button
    const expired = await fetchPage(`/appointments/${fixture.apptExpired}`, {
      cookie: `appointment_lookup_${fixture.apptExpired}=${fixture.expiredHash}`,
    });
    assert.strictEqual(expired.status, 200);
    assert.match(expired.text, /فروغ فرخزاد/);
    assert.match(expired.text, /منقضی‌شده/);
    assert.doesNotMatch(expired.text, /id="cancel-appt-btn"/);

    // 6. Cross-tenant isolation -> Host B cannot view Host A's appointment
    const crossTenant = await fetchPage(`/appointments/${fixture.apptConfirmed}`, {
      host: fixture.hostB,
      cookie: `appointment_lookup_${fixture.apptConfirmed}=${fixture.confirmedHash}`,
    });
    assert.strictEqual(crossTenant.status, 404);
    assert.doesNotMatch(crossTenant.text, /پروین اعتصامی/);

    // 7. Transient upstream failure (500) -> 503 Service Unavailable, no-store, polite message
    const errRes = await fetchPage('/appointments/transient-500', {
      cookie: 'appointment_lookup_transient-500=any-hash',
    });
    assert.strictEqual(errRes.status, 503);
    assert.match(errRes.headers.get('cache-control') || '', /no-store/);
    assert.match(errRes.text, /دریافت وضعیت نوبت موقتاً ممکن نیست/);
  } finally {
    await site.close();
    await fixture.close();
  }
});

test('P5-T09 Browser: Chrome headless validates cookie continuation, cancellation, and address bar redaction', { skip: !CHROME_BIN }, async () => {
  const fixture = createAppointmentFixtureServer();
  fixture.resetPending();
  const apiPort = await fixture.listen();
  const site = await startSiteProxy(apiPort);
  const profileDir = await mkdtemp(join(tmpdir(), 'psy-p5-t09-chrome-'));
  const dbgPort = await getFreePort();

  const chrome = spawn(CHROME_BIN, [
    '--headless=new',
    '--no-sandbox',
    '--disable-gpu',
    `--host-resolver-rules=MAP ${fixture.hostA} 127.0.0.1`,
    `--remote-debugging-port=${dbgPort}`,
    `--user-data-dir=${profileDir}`,
    'about:blank',
  ]);

  try {
    let cdpWsUrl = '';
    for (let i = 0; i < 40; i++) {
      await delay(100);
      try {
        const listRes = await fetch(`http://127.0.0.1:${dbgPort}/json/list`);
        const pages = await listRes.json();
        const page = pages.find((p) => p.type === 'page');
        if (page?.webSocketDebuggerUrl) {
          cdpWsUrl = page.webSocketDebuggerUrl;
          break;
        }
      } catch (err) {
        void err;
      }
    }
    assert.ok(cdpWsUrl, 'Failed to connect to Chrome debugging port');

    const ws = new WebSocket(cdpWsUrl);
    await once(ws, 'open');

    let msgId = 0;
    const callbacks = new Map();
    ws.addEventListener('message', (ev) => {
      const data = JSON.parse(ev.data);
      if (data.id && callbacks.has(data.id)) {
        const { resolve, reject } = callbacks.get(data.id);
        callbacks.delete(data.id);
        if (data.error) reject(new Error(data.error.message));
        else resolve(data.result);
      }
    });

    const send = (method, params = {}) =>
      new Promise((resolve, reject) => {
        const id = ++msgId;
        callbacks.set(id, { resolve, reject });
        ws.send(JSON.stringify({ id, method, params }));
      });

    await send('Page.enable');
    await send('Runtime.enable');

    const targetUrl = `http://${fixture.hostA}:${site.proxyPort}/appointments/${fixture.apptPending}?lookup_hash=${fixture.pendingHash}`;
    await send('Page.navigate', { url: targetUrl });
    await delay(1200);

    // 1. Verify address bar redaction
    const evalResult = await send('Runtime.evaluate', {
      expression: `JSON.stringify({
        href: window.location.href,
        search: window.location.search,
        pathname: window.location.pathname,
        heading: document.querySelector('h1')?.textContent?.trim() || '',
        statusBadge: document.querySelector('.badge')?.textContent?.trim() || '',
        guestName: document.querySelector('dd')?.textContent?.trim() || '',
        hasCancelBtn: !!document.getElementById('cancel-appt-btn'),
      })`,
    });
    const state = JSON.parse(evalResult.result.value);
    assert.strictEqual(state.search, '', 'URL parameters (?lookup_hash=...) must be redacted');
    assert.ok(!state.href.includes('lookup_hash'), 'Address bar must not contain lookup_hash');
    assert.strictEqual(state.heading, 'وضعیت نوبت مشاوره');
    assert.strictEqual(state.guestName, 'سهراب سپهری');
    assert.strictEqual(state.statusBadge, 'در انتظار تأیید و تماس پذیرش');
    assert.ok(state.hasCancelBtn, 'Cancel button must be visible for pending appointment');

    // 2. Reload: navigate to clean URL without query parameters, relying on continuation cookie
    await send('Page.navigate', { url: `http://${fixture.hostA}:${site.proxyPort}/appointments/${fixture.apptPending}` });
    await delay(1000);

    const reloadResult = await send('Runtime.evaluate', {
      expression: `JSON.stringify({
        guestName: document.querySelector('dd')?.textContent?.trim() || '',
        statusBadge: document.querySelector('.badge')?.textContent?.trim() || '',
      })`,
    });
    const reloadState = JSON.parse(reloadResult.result.value);
    assert.strictEqual(reloadState.guestName, 'سهراب سپهری', 'Reload must preserve guest name via cookie');
    assert.strictEqual(reloadState.statusBadge, 'در انتظار تأیید و تماس پذیرش');

    // 3. Perform cancellation in UI
    await send('Runtime.evaluate', {
      expression: `document.getElementById('cancel-appt-btn')?.click()`,
    });
    await delay(300);

    await send('Runtime.evaluate', {
      expression: `document.getElementById('confirm-cancel-btn')?.click()`,
    });
    await delay(1500);

    const postCancelResult = await send('Runtime.evaluate', {
      expression: `JSON.stringify({
        statusBadge: document.querySelector('.badge')?.textContent?.trim() || '',
        hasCancelBtn: !!document.getElementById('cancel-appt-btn'),
      })`,
    });
    const postCancelState = JSON.parse(postCancelResult.result.value);
    assert.strictEqual(postCancelState.statusBadge, 'لغو شده', 'Appointment status must transition to cancelled');
    assert.strictEqual(postCancelState.hasCancelBtn, false, 'Cancel button must be removed after cancellation');

    ws.close();
  } finally {
    if (chrome.exitCode === null) {
      chrome.kill('SIGKILL');
      await once(chrome, 'exit').catch(() => {});
    }
    await rm(profileDir, { recursive: true, force: true }).catch(() => {});
    await site.close();
    await fixture.close();
  }
});
