import test from 'node:test';
import assert from 'node:assert';
import http from 'node:http';
import { spawn } from 'node:child_process';
import { once } from 'node:events';
import fs from 'node:fs';
import { mkdtemp, rm } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { fixtureTime } from './booking-fixture.mjs';

const siteDir = new URL('..', import.meta.url).pathname;

const CHROME_BIN = [
  process.env.CHROME_BIN,
  '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome',
  '/usr/bin/google-chrome',
  '/usr/bin/chromium',
  '/usr/bin/chromium-browser',
].find((p) => p && fs.existsSync(p));

// Route-specific JS & interaction budgets (P7-T03)
export const ROUTE_JS_BUDGETS = {
  '/': { maxScripts: 0, maxColdBytes: 0, maxWarmBytes: 0 },
  '/courses': { maxScripts: 0, maxColdBytes: 0, maxWarmBytes: 0 },
  '/workshops': { maxScripts: 0, maxColdBytes: 0, maxWarmBytes: 0 },
  '/blog': { maxScripts: 0, maxColdBytes: 0, maxWarmBytes: 0 },
  '/blog/intro-post': { maxScripts: 0, maxColdBytes: 0, maxWarmBytes: 0 },
  '/courses/anxiety-course': { maxScripts: 1, maxColdBytes: 15_000, maxWarmBytes: 2_000 },
  '/workshops/ws-01': { maxScripts: 1, maxColdBytes: 15_000, maxWarmBytes: 2_000 },
  '/booking': { maxScripts: 4, maxColdBytes: 560_000, maxWarmBytes: 5_000 },
};

test('P7-T03: Route-specific JavaScript budgets (script count, cold & warm transfer) and booking interaction', { skip: !CHROME_BIN }, async () => {
  const mockApiPort = 4493;
  const sitePort = 4492;
  const proxyPort = 4494;
  const cdpPort = 9346;

  const mockServer = http.createServer((req, res) => {
    const pathname = new URL(req.url, `http://${req.headers.host}`).pathname;
    if (pathname === '/v1/public/site') {
      res.writeHead(200, { 'Content-Type': 'application/json' });
      res.end(JSON.stringify({
        name: 'کلینیک تخصصی روان‌شناسی شریفی',
        title: 'مرکز مشاوره و سلامت روان شریفی',
        description: 'ارائه خدمات روان‌درمانی',
        palette_id: 'stitch-editorial',
        template_id: 'editorial',
        template_version: '1.0.0',
        theme_radius: 'md',
        theme_scale: 'md',
      }));
      return;
    }
    if (pathname === '/v1/public/courses') {
      res.writeHead(200, { 'Content-Type': 'application/json' });
      res.end(JSON.stringify([
        { id: 'c-1', slug: 'anxiety-course', title: 'مدیریت اضطراب', price_rials: 5000000, lessons_count: 4 },
      ]));
      return;
    }
    if (pathname === '/v1/public/courses/anxiety-course') {
      res.writeHead(200, { 'Content-Type': 'application/json' });
      res.end(JSON.stringify({
        id: 'c-1', slug: 'anxiety-course', title: 'مدیریت اضطراب', description: 'دوره آموزشی',
        price_rials: 5000000, lessons: [{ id: 'l-1', title: 'جلسه اول', duration_seconds: 600, is_free_preview: true }],
      }));
      return;
    }
    if (pathname === '/v1/public/workshops') {
      res.writeHead(200, { 'Content-Type': 'application/json' });
      res.end(JSON.stringify([
        { id: 'ws-01', title: 'کارگاه تنظیم هیجان', starts_at: fixtureTime(24 * 60), capacity: 20, remaining_seats: 10, price_rials: 0 },
      ]));
      return;
    }
    if (pathname === '/v1/public/workshops/ws-01') {
      res.writeHead(200, { 'Content-Type': 'application/json' });
      res.end(JSON.stringify({
        id: 'ws-01', title: 'کارگاه تنظیم هیجان', description: 'کارگاه حضوری',
        starts_at: fixtureTime(24 * 60), capacity: 20, remaining_capacity: 10, is_registration_open: true, price_rials: 0,
      }));
      return;
    }
    if (pathname === '/v1/public/blog') {
      res.writeHead(200, { 'Content-Type': 'application/json' });
      res.end(JSON.stringify([
        { id: 'b-1', slug: 'intro-post', title: 'مقدمه روان‌درمانی', summary: 'خلاصه مقاله', published_at: '2026-11-20T10:00:00Z' },
      ]));
      return;
    }
    if (pathname === '/v1/public/blog/intro-post') {
      res.writeHead(200, { 'Content-Type': 'application/json' });
      res.end(JSON.stringify({
        id: 'b-1', slug: 'intro-post', title: 'مقدمه روان‌درمانی', summary: 'خلاصه مقاله',
        published_at: '2026-11-20T10:00:00Z',
        blocks: [{ type: 'paragraph', text: 'متن نمونه مقاله.' }],
      }));
      return;
    }
    if (pathname === '/v1/public/therapists') {
      res.writeHead(200, { 'Content-Type': 'application/json' });
      res.end(JSON.stringify([
        { id: 'th-1', name: 'دکتر شریفی', slug: 'dr-sharifi', title: 'روان‌شناس بالینی', session_duration_minutes: 50 },
      ]));
      return;
    }
    if (pathname === '/v1/public/therapists/th-1/slots') {
      res.writeHead(200, { 'Content-Type': 'application/json' });
      res.end(JSON.stringify([
        { id: 'slot-1', therapist_id: 'th-1', starts_at: fixtureTime(60), ends_at: fixtureTime(110), status: 'available' },
      ]));
      return;
    }
    if (pathname === '/v1/public/appointments' && req.method === 'POST') {
      res.writeHead(201, { 'Content-Type': 'application/json' });
      res.end(JSON.stringify({
        id: 'appt-budget-1', guest_lookup_hash: 'hash-budget-1', status: 'pending',
        therapist_id: 'th-1', slot_id: 'slot-1',
      }));
      return;
    }
    if (pathname === '/v1/public/appointments/appt-budget-1') {
      res.writeHead(200, { 'Content-Type': 'application/json' });
      res.end(JSON.stringify({
        id: 'appt-budget-1', therapist_id: 'th-1', slot_id: 'slot-1',
        guest_name: 'نگار رضایی', guest_lookup_hash: 'hash-budget-1',
        status: 'pending', expires_at: fixtureTime(24 * 60),
        starts_at: fixtureTime(60), ends_at: fixtureTime(110),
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

  const profileDir = await mkdtemp(join(tmpdir(), 'psy-p7-t03-chrome-'));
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
    const requestTypes = new Map();
    let scriptTransfers = [];

    ws.addEventListener('message', (event) => {
      const msg = JSON.parse(event.data);
      if (msg.id && pending.has(msg.id)) {
        const { resolve, reject } = pending.get(msg.id);
        pending.delete(msg.id);
        if (msg.error) reject(new Error(msg.error.message));
        else resolve(msg.result);
      } else if (msg.method === 'Network.requestWillBeSent') {
        requestTypes.set(msg.params.requestId, {
          url: msg.params.request.url,
          type: msg.params.type,
        });
      } else if (msg.method === 'Network.loadingFinished') {
        const info = requestTypes.get(msg.params.requestId);
        if (info && info.type === 'Script') {
          scriptTransfers.push({
            url: info.url,
            encodedDataLength: msg.params.encodedDataLength || 0,
          });
        }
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
    const waitFor = async (predicateExpr, timeoutMs = 8000) => {
      const start = Date.now();
      while (Date.now() - start < timeoutMs) {
        if (await evalJs(predicateExpr)) return;
        await new Promise((r) => setTimeout(r, 80));
      }
      const diag = await evalJs('({ href: window.location.href, readyState: document.readyState, title: document.title })').catch(() => null);
      throw new Error(`Timed out waiting for: ${predicateExpr} | diag=${JSON.stringify(diag)}`);
    };

    await cdp('Page.enable');
    await cdp('Network.enable');

    const measureRoute = async (path, { cold }) => {
      await cdp('Network.setCacheDisabled', { cacheDisabled: cold });
      if (cold) {
        await cdp('Network.clearBrowserCache');
      }
      requestTypes.clear();
      scriptTransfers = [];
      await cdp('Page.navigate', { url: `http://127.0.0.1:${proxyPort}${path}` });
      await waitFor('document.readyState === "complete"');
      if (path === '/booking') {
        await evalJs('document.querySelector("#therapist-list")?.scrollIntoView()');
        await waitFor('document.querySelector("astro-island[ssr]") === null');
      }
      await new Promise((r) => setTimeout(r, 250));
      const totalBytes = scriptTransfers.reduce((sum, s) => sum + s.encodedDataLength, 0);
      return {
        scriptCount: scriptTransfers.length,
        totalBytes,
        scripts: scriptTransfers.map((s) => `${new URL(s.url).pathname}:${s.encodedDataLength}`).join(', '),
      };
    };

    const measurements = [];
    for (const [path, budget] of Object.entries(ROUTE_JS_BUDGETS)) {
      const cold = await measureRoute(path, { cold: true });
      const warm = await measureRoute(path, { cold: false });
      measurements.push({ path, cold, warm, budget });

      assert.ok(cold.scriptCount <= budget.maxScripts, `${path} cold scriptCount=${cold.scriptCount} exceeded max=${budget.maxScripts} (${cold.scripts})`);
      assert.ok(cold.totalBytes <= budget.maxColdBytes, `${path} cold bytes=${cold.totalBytes} exceeded max=${budget.maxColdBytes} (${cold.scripts})`);
      assert.ok(warm.totalBytes <= budget.maxWarmBytes, `${path} warm bytes=${warm.totalBytes} exceeded max=${budget.maxWarmBytes} (${warm.scripts})`);
    }

    // Representative booking interaction after warm load on /booking
    await waitFor('Boolean(document.querySelector("[data-slot-id=\\"slot-1\\"]"))');
    await evalJs('document.querySelector("[data-slot-id=\\"slot-1\\"]").click()');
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
    await waitFor('window.location.pathname === "/appointments/appt-budget-1"');

    console.log('P7-T03 Chrome measurements:', JSON.stringify(measurements, null, 2));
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
