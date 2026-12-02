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

function createWorkshopFixtureServer() {
  const hostA = 'clinic-alpha.test';
  const hostB = 'clinic-beta.test';
  const regIdConfirmed = '11111111-1111-4000-8000-000000000001';
  const regIdPending = '22222222-2222-4000-8000-000000000002';
  const regIdRefund = '33333333-3333-4000-8000-000000000003';
  const regIdCancelled = '44444444-4444-4000-8000-000000000004';
  const validToken = 'tok_alpha_valid_123';
  const pendingToken = 'tok_alpha_pending_456';
  const refundToken = 'tok_alpha_refund_789';
  const cancelToken = 'tok_alpha_cancel_000';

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
          description: 'مشاوره و کارگاه‌های تخصصی',
          template_id: 'minimal',
          template_version: '1.0.0',
          palette_id: 'calm-sage',
          theme_radius: 'md',
          theme_scale: 'md',
          primary_color: '#0284c7',
        });
      }
      if (reqHost === hostB) {
        return send(200, {
          name: 'کلینیک بتا',
          title: 'کلینیک مشاوره بتا',
          description: 'خدمات کلینیک بتا',
          template_id: 'minimal',
          template_version: '1.0.0',
          palette_id: 'calm-sage',
          theme_radius: 'md',
          theme_scale: 'md',
          primary_color: '#0284c7',
        });
      }
      return send(404, { code: 'HOST_NOT_FOUND', message: 'مطب یافت نشد.' });
    }

    if (pathname.startsWith('/v1/public/workshops/registrations/')) {
      const regId = pathname.replace('/v1/public/workshops/registrations/', '');
      const token = url.searchParams.get('lookup_token');

      // Cross-tenant isolation: Host B cannot read Host A registrations
      if (reqHost !== hostA) {
        return send(404, { code: 'NOT_FOUND', message: 'اطلاعات ثبت‌نام یافت نشد.' });
      }

      if (regId === regIdConfirmed && token === validToken) {
        return send(200, {
          registration_id: regIdConfirmed,
          workshop_id: 'ws-1111',
          workshop_title: 'کارگاه مدیریت جامع اضطراب',
          guest_name: 'علیرضا صادقی',
          status: 'confirmed',
          expires_at: null,
        });
      }

      if (regId === regIdPending && token === pendingToken) {
        return send(200, {
          registration_id: regIdPending,
          workshop_id: 'ws-2222',
          workshop_title: 'کارگاه درمان شناختی رفتاری',
          guest_name: 'سارا محمدی',
          status: 'pending_payment',
          expires_at: new Date(Date.now() + 900000).toISOString(),
        });
      }

      if (regId === regIdRefund && token === refundToken) {
        return send(200, {
          registration_id: regIdRefund,
          workshop_id: 'ws-3333',
          workshop_title: 'کارگاه فرزندپروری مثبت',
          guest_name: 'مهدی حسینی',
          status: 'refund_required',
          expires_at: null,
        });
      }

      if (regId === regIdCancelled && token === cancelToken) {
        return send(200, {
          registration_id: regIdCancelled,
          workshop_id: 'ws-4444',
          workshop_title: 'کارگاه فن بیان و ارتباط مؤثر',
          guest_name: 'فاطمه احمدی',
          status: 'cancelled',
          expires_at: null,
        });
      }

      if (regId === 'err-503') {
        return send(503, { code: 'UPSTREAM_ERROR', message: 'سامانه در دسترس نیست.' });
      }

      return send(404, { code: 'NOT_FOUND', message: 'اطلاعات ثبت‌نام یافت نشد.' });
    }

    return send(404, { code: 'NOT_FOUND', message: 'مسیر یافت نشد.' });
  });

  return {
    hostA,
    hostB,
    regIdConfirmed,
    regIdPending,
    regIdRefund,
    regIdCancelled,
    validToken,
    pendingToken,
    refundToken,
    cancelToken,
    listen: async () => {
      server.listen(0, '127.0.0.1');
      await once(server, 'listening');
      return server.address().port;
    },
    close: async () => {
      if (server.listening) {
        await new Promise((r) => server.close(r));
      }
    },
  };
}

async function startSiteProxy(apiPort) {
  const sitePort = await getFreePort();
  const child = spawn(process.execPath, ['./dist/server/entry.mjs'], {
    cwd: new URL('../', import.meta.url),
    env: {
      ...process.env,
      PORT: String(sitePort),
      HOST: '127.0.0.1',
      INTERNAL_API_URL: `http://127.0.0.1:${apiPort}`,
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

test('P5-T08 SSR: Authenticate workshop tracking, reject sample fallbacks, isolate hosts, and remove query status as source of truth', async () => {
  const fixture = createWorkshopFixtureServer();
  const apiPort = await fixture.listen();
  const site = await startSiteProxy(apiPort);

  try {
    const fetchPage = async (path, { host = fixture.hostA, cookie = '' } = {}) => {
      const headers = {
        Host: host,
        'X-Forwarded-Host': host,
      };
      if (cookie) headers.Cookie = cookie;
      const res = await fetchOnHost(`${site.baseUrl}${path}`, {
        headers,
        redirect: 'manual',
      });
      return {
        status: res.status,
        headers: res.headers,
        text: await res.text(),
      };
    };

    // 1. Missing authorization: without query token or cookie -> renders error alert with private, no-store and no fake sample records
    const noAuth = await fetchPage(`/workshops/registrations/${fixture.regIdConfirmed}`);
    assert.strictEqual(noAuth.status, 200);
    assert.strictEqual(noAuth.headers.get('cache-control'), 'private, no-store');
    assert.match(noAuth.text, /اطلاعات ثبت‌نام یافت نشد یا دسترسی به آن از این مرورگر مجاز نیست/);
    assert.doesNotMatch(noAuth.text, /سارا محمدی/);
    assert.doesNotMatch(noAuth.text, /کارگاه روان‌درمانی تحلیلی و تنظیم هیجان/);
    assert.doesNotMatch(noAuth.text, /علیرضا صادقی/);

    // 2. Query status parameter is NEVER trusted as source of truth (fabricated payment_status=cancelled)
    const fabricatedStatus = await fetchPage(
      `/workshops/registrations/${fixture.regIdConfirmed}?lookup_token=${fixture.validToken}&payment_status=cancelled`
    );
    assert.strictEqual(fabricatedStatus.status, 200);
    assert.strictEqual(fabricatedStatus.headers.get('cache-control'), 'private, no-store');
    // Backend status was 'confirmed', so page MUST show confirmed and ignore the cancelled query param
    assert.match(fabricatedStatus.text, /تأییدشده و قطعی/);
    assert.match(fabricatedStatus.text, /علیرضا صادقی/);
    assert.match(fabricatedStatus.text, /کارگاه مدیریت جامع اضطراب/);
    assert.doesNotMatch(fabricatedStatus.text, /این ثبت‌نام بنا به درخواست یا لغو کارگاه باطل شده است/);
    // Must establish first-party continuation cookie
    const setCookie = fabricatedStatus.headers.get('set-cookie') || '';
    assert.match(setCookie, new RegExp(`workshop_reg_${fixture.regIdConfirmed}=`));
    assert.match(setCookie, /HttpOnly/i);
    assert.match(setCookie, /SameSite=Lax/i);

    // 3. Cookie continuation: reload or subsequent navigation without query parameter succeeds via cookie
    const cookieTracking = await fetchPage(`/workshops/registrations/${fixture.regIdConfirmed}`, {
      cookie: `workshop_reg_${fixture.regIdConfirmed}=${fixture.validToken}`,
    });
    assert.strictEqual(cookieTracking.status, 200);
    assert.strictEqual(cookieTracking.headers.get('cache-control'), 'private, no-store');
    assert.match(cookieTracking.text, /تأییدشده و قطعی/);
    assert.match(cookieTracking.text, /علیرضا صادقی/);
    assert.match(cookieTracking.text, /کارگاه مدیریت جامع اضطراب/);

    // 4. Pending payment hold
    const pendingHold = await fetchPage(
      `/workshops/registrations/${fixture.regIdPending}?lookup_token=${fixture.pendingToken}`
    );
    assert.strictEqual(pendingHold.status, 200);
    assert.match(pendingHold.text, /در انتظار پرداخت \(رزرو موقت\)/);
    assert.match(pendingHold.text, /countdown-timer/);

    // 5. Refund required state with verified bank ref_id
    const refundState = await fetchPage(
      `/workshops/registrations/${fixture.regIdRefund}?lookup_token=${fixture.refundToken}&ref_id=bank-ref-12345`
    );
    assert.strictEqual(refundState.status, 200);
    assert.match(refundState.text, /نیازمند استرداد وجه/);
    assert.match(refundState.text, /bank-ref-12345/);

    // 6. Cross-tenant isolation: accessing registration of Host A from Host B renders error alert without leaking data
    const crossTenant = await fetchPage(
      `/workshops/registrations/${fixture.regIdConfirmed}?lookup_token=${fixture.validToken}`,
      { host: fixture.hostB }
    );
    assert.strictEqual(crossTenant.status, 200);
    assert.strictEqual(crossTenant.headers.get('cache-control'), 'private, no-store');
    assert.match(crossTenant.text, /اطلاعات ثبت‌نام با مشخصات ارسالی یافت نشد/);
    assert.doesNotMatch(crossTenant.text, /علیرضا صادقی/);
    assert.doesNotMatch(crossTenant.text, /کارگاه مدیریت جامع اضطراب/);

    // 7. Upstream error: returns safe error message and private, no-store, without sample fallbacks
    const upstreamError = await fetchPage(
      `/workshops/registrations/err-503?lookup_token=any-token`
    );
    assert.strictEqual(upstreamError.status, 200);
    assert.strictEqual(upstreamError.headers.get('cache-control'), 'private, no-store');
    assert.match(upstreamError.text, /دریافت وضعیت ثبت‌نام موقتاً با خطا مواجه شد/);
    assert.doesNotMatch(upstreamError.text, /سارا محمدی/);
  } finally {
    await site.close();
    await fixture.close();
  }
});

test('P5-T08 Browser: Chrome headless validates cookie continuation, payment return, and address bar credential redaction', { skip: !CHROME_BIN }, async () => {
  const fixture = createWorkshopFixtureServer();
  const apiPort = await fixture.listen();
  const site = await startSiteProxy(apiPort);
  const profileDir = await mkdtemp(join(tmpdir(), 'psy-p5-t08-chrome-'));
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
        // Polling until chrome debugger port opens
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

    const targetUrl = `http://${fixture.hostA}:${site.proxyPort}/workshops/registrations/${fixture.regIdConfirmed}?lookup_token=${fixture.validToken}&payment_status=confirmed`;

    await send('Page.navigate', { url: targetUrl });
    await delay(1200);

    // 1. Verify that lookup_token and payment_status were redacted from window.location via replaceState
    const evalResult = await send('Runtime.evaluate', {
      expression: `JSON.stringify({
        href: window.location.href,
        search: window.location.search,
        pathname: window.location.pathname,
        hasDetails: !!document.getElementById('registration-details'),
        heading: document.querySelector('h1')?.textContent?.trim() || '',
        badgeText: document.querySelector('.badge')?.textContent?.trim() || '',
        cookie: document.cookie,
      })`,
    });
    const pageState = JSON.parse(evalResult.result.value);

    // Credentials redacted from URL:
    assert.strictEqual(pageState.search, '', 'Expected search params (lookup_token, payment_status) to be redacted from URL address bar');
    assert.ok(!pageState.href.includes('lookup_token'), 'URL bar must not contain lookup_token');
    assert.ok(!pageState.href.includes('payment_status'), 'URL bar must not contain payment_status');

    // Real authenticated details rendered:
    assert.ok(pageState.hasDetails, 'Registration details element must exist');
    assert.strictEqual(pageState.heading, 'وضعیت ثبت‌نام کارگاه');
    assert.strictEqual(pageState.badgeText, 'تأییدشده و قطعی');

    // 2. Test reload: navigate to the clean URL without any query params (relying on cookie)
    await send('Page.navigate', { url: `http://${fixture.hostA}:${site.proxyPort}/workshops/registrations/${fixture.regIdConfirmed}` });
    await delay(1000);

    const reloadResult = await send('Runtime.evaluate', {
      expression: `JSON.stringify({
        hasDetails: !!document.getElementById('registration-details'),
        badgeText: document.querySelector('.badge')?.textContent?.trim() || '',
      })`,
    });
    const reloadState = JSON.parse(reloadResult.result.value);
    assert.ok(reloadState.hasDetails, 'Reload must maintain access via cookie continuation');
    assert.strictEqual(reloadState.badgeText, 'تأییدشده و قطعی');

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
