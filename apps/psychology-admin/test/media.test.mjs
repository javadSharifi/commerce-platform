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

function createMediaFixtures() {
  const tenantA = '11111111-1111-1111-1111-111111111111';
  const tenantB = '22222222-2222-2222-2222-222222222222';
  const assetA = 'aaaa1111-1111-1111-1111-111111111111';
  const assetB = 'bbbb2222-2222-2222-2222-222222222222';

  const state = {
    role: 'owner',
    failList: false,
    failPutStatus: 0,
    finalizeConflictOnce: false,
    pascalCaseUploadResponse: false,
    stallActionMs: 0,
    requests: [],
    putRequests: [],
    uploads: new Map(),
    assets: new Map([
      [
        assetA,
        {
          id: assetA,
          tenant_id: tenantA,
          storage_key: `assets/${tenantA}/clinic_a_cover.webp`,
          original_name: 'clinic_a_cover.webp',
          mime_type: 'image/webp',
          size_bytes: 204800,
          access_class: 'public',
          validation_status: 'verified',
          created_at: '2026-11-20T10:00:00Z',
        },
      ],
      [
        assetB,
        {
          id: assetB,
          tenant_id: tenantB,
          storage_key: `assets/${tenantB}/clinic_b_lesson.mp4`,
          original_name: 'clinic_b_lesson.mp4',
          mime_type: 'video/mp4',
          size_bytes: 5242880,
          access_class: 'course_private',
          validation_status: 'verified',
          created_at: '2026-11-21T10:00:00Z',
        },
      ],
    ]),
  };

  let uploadCounter = 0;
  let serverUrl = '';

  const server = http.createServer(async (req, res) => {
    const url = new URL(req.url, `http://${req.headers.host}`);
    const pathname = url.pathname;

    if (req.method === 'PUT' && pathname.startsWith('/s3-staging/')) {
      const chunks = [];
      for await (const c of req) chunks.push(c);
      const size = Buffer.concat(chunks).length;
      state.putRequests.push({
        pathname,
        contentType: req.headers['content-type'] || '',
        size,
      });
      res.setHeader('Access-Control-Allow-Origin', '*');
      res.setHeader('Access-Control-Allow-Methods', 'PUT, OPTIONS');
      res.setHeader('Access-Control-Allow-Headers', 'Content-Type');
      if (state.failPutStatus) {
        res.writeHead(state.failPutStatus);
        res.end('Put rejected by storage');
        return;
      }
      const uploadId = pathname.split('/').pop();
      const up = state.uploads.get(uploadId);
      if (up) up.putDone = true;
      res.writeHead(200);
      res.end();
      return;
    }

    if (req.method === 'OPTIONS' && pathname.startsWith('/s3-staging/')) {
      res.writeHead(204, {
        'Access-Control-Allow-Origin': '*',
        'Access-Control-Allow-Methods': 'PUT, OPTIONS',
        'Access-Control-Allow-Headers': 'Content-Type',
      });
      res.end();
      return;
    }

    let rawBody = '';
    for await (const chunk of req) rawBody += chunk;
    const body = rawBody ? JSON.parse(rawBody) : null;

    state.requests.push({
      method: req.method,
      pathname,
      tenantHeader: req.headers['x-tenant-id'] || null,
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

    if (pathname === '/v1/admin/media' && req.method === 'GET') {
      if (state.failList) {
        return send(503, { code: 'UNAVAILABLE', message: 'کتابخانه رسانه موقتاً در دسترس نیست.' });
      }
      if (state.role !== 'owner' && state.role !== 'content_manager') {
        return send(403, { code: 'FORBIDDEN', message: 'دسترسی به رسانه فقط برای مالک و مدیر محتوا مجاز است.' });
      }
      const items = [...state.assets.values()].filter((a) => a.tenant_id === activeTenant);
      const quota_used_bytes = items.reduce((sum, a) => sum + a.size_bytes, 0);
      return send(200, {
        items,
        quota_used_bytes,
        quota_total_bytes: 10737418240,
      });
    }

    if (pathname === '/v1/admin/media/upload-url' && req.method === 'POST') {
      if (state.stallActionMs > 0) await delay(state.stallActionMs);
      if (state.role !== 'owner' && state.role !== 'content_manager') {
        return send(403, { code: 'FORBIDDEN', message: 'نقش شما اجازهٔ بارگذاری رسانه را ندارد.' });
      }
      if (body?.original_name?.endsWith('.m3u8')) {
        return send(400, { code: 'DISALLOWED_PLAYLIST', message: 'فایل‌های فهرست پخش (m3u8, mpd, ts) مجاز نیستند.' });
      }
      if (body?.access_class === 'course_private' && body?.mime_type?.startsWith('image/')) {
        return send(400, { code: 'INVALID_MIME_TYPE', message: 'فرمت فایل برای کلاس خصوصی درس مجاز نیست.' });
      }
      uploadCounter += 1;
      const uploadId = `99990000-0000-0000-0000-00000000000${uploadCounter}`;
      const stagingKey = `staging/${activeTenant}/${uploadId}_${body.original_name}`;
      state.uploads.set(uploadId, {
        id: uploadId,
        tenant_id: activeTenant,
        original_name: body.original_name,
        mime_type: body.mime_type,
        size_bytes: body.size_bytes,
        access_class: body.access_class,
        putDone: false,
      });
      if (state.pascalCaseUploadResponse) {
        return send(201, {
          UploadID: uploadId,
          UploadURL: `${serverUrl}/s3-staging/${uploadId}`,
          StagingKey: stagingKey,
          ExpiresAt: '2026-11-28T12:00:00Z',
        });
      }
      return send(201, {
        upload_id: uploadId,
        upload_url: `${serverUrl}/s3-staging/${uploadId}`,
        staging_key: stagingKey,
        expires_at: '2026-11-28T12:00:00Z',
      });
    }

    if (pathname === '/v1/admin/media/finalize' && req.method === 'POST') {
      if (state.stallActionMs > 0) await delay(state.stallActionMs);
      if (state.role !== 'owner' && state.role !== 'content_manager') {
        return send(403, { code: 'FORBIDDEN', message: 'نقش شما اجازهٔ نهایی‌سازی رسانه را ندارد.' });
      }
      const up = state.uploads.get(body?.upload_id);
      if (!up || up.tenant_id !== activeTenant) {
        return send(404, { code: 'UPLOAD_NOT_FOUND', message: 'شناسه آپلود در این مطب یافت نشد.' });
      }
      if (!up.putDone) {
        return send(400, { code: 'STAGING_OBJECT_NOT_FOUND', message: 'فایل در فضای موقت یافت نشد.' });
      }
      if (state.finalizeConflictOnce) {
        state.finalizeConflictOnce = false;
        return send(409, {
          code: 'FINALIZATION_IN_PROGRESS',
          message: 'نهایی‌سازی این فایل هم‌اکنون در حال انجام است؛ لطفاً لحظاتی بعد دوباره تلاش کنید.',
        });
      }
      const newAssetId = `cccc0000-0000-0000-0000-00000000000${uploadCounter}`;
      const asset = {
        id: newAssetId,
        tenant_id: activeTenant,
        storage_key: `assets/${activeTenant}/${newAssetId}_${up.original_name}`,
        original_name: up.original_name,
        mime_type: up.mime_type,
        size_bytes: up.size_bytes,
        access_class: up.access_class,
        validation_status: 'verified',
        created_at: '2026-11-28T10:00:00Z',
      };
      state.assets.set(newAssetId, asset);
      return send(200, asset);
    }

    return send(404, { code: 'NOT_FOUND', message: 'مسیر یافت نشد.' });
  });

  return {
    tenantA,
    tenantB,
    assetA,
    assetB,
    state,
    listen: async () => {
      server.listen(0, '127.0.0.1');
      await once(server, 'listening');
      serverUrl = `http://127.0.0.1:${server.address().port}`;
      return serverUrl;
    },
    close: () => new Promise((r) => server.close(r)),
  };
}

test('P5-T05 (Media SSR): Media library uses verified clinic context, removes sample data, and fails closed', async () => {
  const fixture = createMediaFixtures();
  const apiUrl = await fixture.listen();
  const admin = await startAdminServer(apiUrl);

  try {
    // 1. Unauthenticated redirects to /login with no-store
    const unauth = await fetch(`${admin.baseUrl}/media`, { redirect: 'manual' });
    assert.equal(unauth.status, 302);
    assert.equal(unauth.headers.get('location'), '/login');

    // 2. Clinic A sees only Clinic A assets and never fallback sample data
    const resA = await fetch(`${admin.baseUrl}/media`, {
      headers: { Cookie: `session_token=valid-token; tenant_id=${fixture.tenantA}` },
    });
    assert.equal(resA.status, 200);
    assert.ok((resA.headers.get('cache-control') || '').includes('no-store'));
    const htmlA = await resA.text();
    assert.match(htmlA, /clinic_a_cover\.webp/);
    assert.doesNotMatch(htmlA, /clinic_b_lesson\.mp4/);
    assert.doesNotMatch(htmlA, /mindfulness_intro\.mp3/);
    assert.doesNotMatch(htmlA, /neurobiology_model\.mp4/);
    assert.doesNotMatch(htmlA, /\/v1\/admin\/media/);

    // 3. Clinic B sees only Clinic B assets
    const resB = await fetch(`${admin.baseUrl}/media`, {
      headers: { Cookie: `session_token=valid-token; tenant_id=${fixture.tenantB}` },
    });
    assert.equal(resB.status, 200);
    const htmlB = await resB.text();
    assert.match(htmlB, /clinic_b_lesson\.mp4/);
    assert.doesNotMatch(htmlB, /clinic_a_cover\.webp/);

    // 4. Upstream failure returns 503 without sample media
    fixture.state.failList = true;
    const resFail = await fetch(`${admin.baseUrl}/media`, {
      headers: { Cookie: `session_token=valid-token; tenant_id=${fixture.tenantA}` },
    });
    assert.equal(resFail.status, 503);
    assert.ok((resFail.headers.get('cache-control') || '').includes('no-store'));
    const htmlFail = await resFail.text();
    assert.match(htmlFail, /id="media-unavailable"/);
    assert.doesNotMatch(htmlFail, /mindfulness_intro\.mp3/);
    fixture.state.failList = false;

    // 5. Forbidden role (receptionist) fails closed with 403
    fixture.state.role = 'receptionist';
    const resForbidden = await fetch(`${admin.baseUrl}/media`, {
      headers: { Cookie: `session_token=valid-token; tenant_id=${fixture.tenantA}` },
    });
    assert.equal(resForbidden.status, 403);
    fixture.state.role = 'owner';
  } finally {
    await admin.close();
    await fixture.close();
  }
});

test('P5-T05 (Media BFF): /api/admin/media/* enforces session, same-origin CSRF, clinic scope, and retryable finalize errors', async () => {
  const fixture = createMediaFixtures();
  const apiUrl = await fixture.listen();
  const admin = await startAdminServer(apiUrl);

  try {
    // Unauthenticated
    const unauth = await fetch(`${admin.baseUrl}/api/admin/media`);
    assert.equal(unauth.status, 401);

    // Cross-origin CSRF blocked
    const csrf = await fetch(`${admin.baseUrl}/api/admin/media/upload-url`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        Cookie: 'session_token=valid-token',
        Origin: 'https://evil.example',
        'Sec-Fetch-Site': 'cross-site',
      },
      body: JSON.stringify({
        original_name: 'video.mp4',
        mime_type: 'video/mp4',
        size_bytes: 1024,
        access_class: 'course_private',
      }),
    });
    assert.equal(csrf.status, 403);

    // Tampered tenant cookie ignored -> defaults to Clinic A (and normalizes Go PascalCase UploadID/UploadURL)
    fixture.state.pascalCaseUploadResponse = true;
    const upRes = await fetch(`${admin.baseUrl}/api/admin/media/upload-url`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        Cookie: 'session_token=valid-token; tenant_id=ffffffff-ffff-ffff-ffff-ffffffffffff',
        Origin: admin.baseUrl,
      },
      body: JSON.stringify({
        original_name: 'lesson1.mp4',
        mime_type: 'video/mp4',
        size_bytes: 1024,
        access_class: 'course_private',
      }),
    });
    fixture.state.pascalCaseUploadResponse = false;
    assert.equal(upRes.status, 201);
    assert.equal(upRes.headers.get('cache-control'), 'private, no-store');
    const upJson = await upRes.json();
    assert.ok(upJson.upload_id);
    assert.ok(upJson.upload_url);

    // Finalizing upload from Clinic B fails with 404 (wrong-clinic isolation)
    const crossClinicFin = await fetch(`${admin.baseUrl}/api/admin/media/finalize`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        Cookie: `session_token=valid-token; tenant_id=${fixture.tenantB}`,
        Origin: admin.baseUrl,
      },
      body: JSON.stringify({ upload_id: upJson.upload_id }),
    });
    assert.equal(crossClinicFin.status, 404);

    // Timeout returns 504 GATEWAY_TIMEOUT
    fixture.state.stallActionMs = 3500;
    const timeoutRes = await fetch(`${admin.baseUrl}/api/admin/media/finalize`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        Cookie: `session_token=valid-token; tenant_id=${fixture.tenantA}`,
        Origin: admin.baseUrl,
      },
      body: JSON.stringify({ upload_id: upJson.upload_id }),
    });
    assert.equal(timeoutRes.status, 504);
    assert.equal((await timeoutRes.json()).code, 'GATEWAY_TIMEOUT');
    fixture.state.stallActionMs = 0;
  } finally {
    await admin.close();
    await fixture.close();
  }
});

test('P5-T05 (Media Browser): checks staging PUT before finalize, handles rejected upload and 409 finalize retry', { skip: !CHROME_BIN }, async () => {
  const fixture = createMediaFixtures();
  const apiUrl = await fixture.listen();
  const admin = await startAdminServer(apiUrl);
  const profileDir = await mkdtemp(join(tmpdir(), 'psy-p5-t05-media-'));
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
      return new Promise((resolve, reject) => pending.set(id, { resolve, reject }));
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
        if ((await evalJs('document.readyState')) === 'complete') break;
        await delay(50);
      }
    };

    await cdp('Page.enable');
    await cdp('Network.enable');
    await cdp('Network.setCookie', { name: 'session_token', value: 'valid-token', url: admin.baseUrl });
    await cdp('Network.setCookie', { name: 'tenant_id', value: fixture.tenantA, url: admin.baseUrl });

    await goto(`${admin.baseUrl}/media`);

    // 1. Rejected upload (.m3u8) surfaces inline error without calling PUT/finalize
    await evalJs(`(() => {
      const input = document.getElementById('media-file-input');
      const dt = new DataTransfer();
      dt.items.add(new File(['#EXTM3U'], 'stream.m3u8', { type: 'video/mp4' }));
      input.files = dt.files;
      document.getElementById('access-class').value = 'course_private';
      input.dispatchEvent(new Event('change'));
    })()`);
    await delay(300);
    const rejText = await evalJs('document.getElementById("media-action-msg")?.textContent || ""');
    assert.match(rejText, /فهرست پخش/);
    assert.equal(fixture.state.putRequests.length, 0);

    // 2. S3 PUT failure (403) MUST stop before calling /finalize
    fixture.state.failPutStatus = 403;
    await evalJs(`(() => {
      const input = document.getElementById('media-file-input');
      const dt = new DataTransfer();
      dt.items.add(new File(['fake-mp4-data'], 'lesson1.mp4', { type: 'video/mp4' }));
      input.files = dt.files;
      input.dispatchEvent(new Event('change'));
    })()`);
    await delay(400);
    const putErr = await evalJs('document.getElementById("media-action-msg")?.textContent || ""');
    assert.match(putErr, /ارسال فایل|باکت|403/);
    const finalizeCallsAfterPutFail = fixture.state.requests.filter((r) => r.pathname === '/v1/admin/media/finalize').length;
    assert.equal(finalizeCallsAfterPutFail, 0, 'Must NOT call finalize when staging PUT failed');
    fixture.state.failPutStatus = 0;

    // 3. Staging PUT succeeds, finalize returns 409 FINALIZATION_IN_PROGRESS -> keeps upload_id and exposes retry button
    fixture.state.finalizeConflictOnce = true;
    await evalJs(`(() => {
      const input = document.getElementById('media-file-input');
      const dt = new DataTransfer();
      dt.items.add(new File(['fake-mp4-data-2'], 'lesson2.mp4', { type: 'video/mp4' }));
      input.files = dt.files;
      document.getElementById('access-class').value = 'course_private';
      input.dispatchEvent(new Event('change'));
    })()`);
    for (let i = 0; i < 30; i++) {
      if (await evalJs('Boolean(document.getElementById("btn-retry-finalize") && !document.getElementById("btn-retry-finalize").classList.contains("hidden"))')) break;
      await delay(100);
    }
    const conflictText = await evalJs('document.getElementById("media-action-msg")?.textContent || ""');
    assert.match(conflictText, /نهایی‌سازی/);
    assert.equal(
      await evalJs('!document.getElementById("btn-retry-finalize").classList.contains("hidden")'),
      true,
      'Retry finalize button must be visible on 409 conflict'
    );

    const putCountBeforeRetry = fixture.state.putRequests.length;
    await evalJs('document.getElementById("btn-retry-finalize").click()');
    for (let i = 0; i < 40; i++) {
      const bodyText = await evalJs('document.body.innerText');
      if (bodyText.includes('lesson2.mp4')) break;
      await delay(100);
    }
    assert.equal(fixture.state.putRequests.length, putCountBeforeRetry, 'Retry finalize must NOT re-PUT file to staging');
    const finalBody = await evalJs('document.body.innerText');
    assert.match(finalBody, /lesson2\.mp4/);
    assert.match(finalBody, /خصوصی \(درس\)/);
  } finally {
    if (ws && ws.readyState === WebSocket.OPEN) ws.close();
    if (chrome.exitCode === null) {
      chrome.kill('SIGKILL');
      await once(chrome, 'exit').catch(() => {});
    }
    await rm(profileDir, { recursive: true, force: true }).catch(() => {});
    await admin.close();
    await fixture.close();
  }
});
