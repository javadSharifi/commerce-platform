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

// Tiny valid MP3-like/WAV-like bytes with Range support for seek tests
function createSilentWav(durationSec = 3) {
  const sampleRate = 8000;
  const numSamples = sampleRate * durationSec;
  const dataSize = numSamples;
  const buf = Buffer.alloc(44 + dataSize);
  buf.write('RIFF', 0);
  buf.writeUInt32LE(36 + dataSize, 4);
  buf.write('WAVE', 8);
  buf.write('fmt ', 12);
  buf.writeUInt32LE(16, 16);
  buf.writeUInt16LE(1, 20); // PCM
  buf.writeUInt16LE(1, 22); // mono
  buf.writeUInt32LE(sampleRate, 24);
  buf.writeUInt32LE(sampleRate, 28);
  buf.writeUInt16LE(1, 32);
  buf.writeUInt16LE(8, 34);
  buf.write('data', 36);
  buf.writeUInt32LE(dataSize, 40);
  buf.fill(128, 44);
  return buf;
}

function createViewerFixtureServer() {
  const hostA = 'clinic-a.test';
  const archivedCourseId = '11111111-1111-4000-8000-000000000001';
  const unentitledCourseId = '22222222-2222-4000-8000-000000000002';
  const revokedCourseId = '33333333-3333-4000-8000-000000000003';
  const entitlementId = '99999999-9999-4000-8000-000000000099';
  const lesson1Id = 'aaaa1111-1111-4000-8000-000000000001';
  const lesson2Id = 'aaaa2222-2222-4000-8000-000000000002';
  const audio1 = createSilentWav(4);
  const audio2 = createSilentWav(6);

  const state = {
    loggedIn: true,
    revokedCourse: false,
    revokedMidSession: false,
    slowLesson1Ms: 0,
    streamTTLSeconds: 300,
    streamCalls: [],
    detailCalls: [],
    publicDetailCalls: [],
    rangeRequests: [],
    logoutCalls: 0,
    streamSeq: 0,
  };

  const server = http.createServer(async (req, res) => {
    const url = new URL(req.url, `http://${req.headers.host}`);
    const pathname = url.pathname;

    const send = (status, payload, headers = {}) => {
      res.writeHead(status, {
        'Content-Type': 'application/json; charset=utf-8',
        'Cache-Control': 'private, no-store',
        ...headers,
      });
      res.end(JSON.stringify(payload));
    };

    // Media streaming endpoint supporting HTTP Range requests
    if (pathname.startsWith('/media-bin/')) {
      const bytes = pathname.includes(lesson2Id) ? audio2 : audio1;
      const range = req.headers.range;
      if (range) {
        state.rangeRequests.push({ pathname, range });
        const match = range.match(/bytes=(\d+)-(\d*)/);
        const start = match ? Number(match[1]) : 0;
        const end = match && match[2] ? Math.min(Number(match[2]), bytes.length - 1) : bytes.length - 1;
        res.writeHead(206, {
          'Content-Type': 'audio/wav',
          'Content-Range': `bytes ${start}-${end}/${bytes.length}`,
          'Content-Length': String(end - start + 1),
          'Accept-Ranges': 'bytes',
        });
        return res.end(bytes.subarray(start, end + 1));
      }
      res.writeHead(200, {
        'Content-Type': 'audio/wav',
        'Content-Length': String(bytes.length),
        'Accept-Ranges': 'bytes',
      });
      return res.end(bytes);
    }

    if (pathname === '/v1/public/site') {
      return send(200, {
        name: 'کلینیک الف',
        title: 'کلینیک روان‌شناسی الف',
        description: 'مشاوره',
        template_id: 'minimal',
        template_version: '1.0.0',
        palette_id: 'calm-sage',
        theme_radius: 'md',
        theme_scale: 'md',
        primary_color: '#3b7a57',
      });
    }

    if (pathname === '/v1/account/auth/me') {
      if (!state.loggedIn) {
        return send(401, { code: 'UNAUTHORIZED', message: 'نشست کاربری یافت نشد.' });
      }
      return send(200, {
        id: 'buyer-1',
        phone: '09121234567',
        full_name: 'خریدار آزمایشی',
        status: 'active',
      });
    }

    if (pathname === '/v1/account/auth/logout' && req.method === 'POST') {
      state.logoutCalls += 1;
      state.loggedIn = false;
      return send(200, { message: 'خروج با موفقیت انجام شد.' });
    }

    if (pathname === '/v1/account/courses') {
      if (!state.loggedIn) {
        return send(401, { code: 'UNAUTHORIZED', message: 'لطفاً وارد شوید.' });
      }
      return send(200, [
        {
          id: entitlementId,
          course_id: archivedCourseId,
          course_slug: 'archived-course-slug',
          course_title_snapshot: 'دوره آرشیوشده مدیریت استرس',
          current_course_title: 'دوره آرشیوشده مدیریت استرس',
          course_status: 'archived',
          price_rials_snapshot: 5000000,
          status: state.revokedCourse ? 'revoked' : 'active',
          granted_at: '2026-10-01T10:00:00Z',
        },
        {
          id: '88888888-8888-4000-8000-000000000088',
          course_id: revokedCourseId,
          course_slug: 'revoked-course-slug',
          course_title_snapshot: 'دوره لغودسترسی',
          current_course_title: 'دوره لغودسترسی',
          course_status: 'published',
          price_rials_snapshot: 3000000,
          status: 'revoked',
          granted_at: '2026-10-02T10:00:00Z',
        },
      ]);
    }

    if (pathname.startsWith('/v1/public/courses/')) {
      state.publicDetailCalls.push(pathname);
      return send(404, { code: 'NOT_FOUND', message: 'دوره عمومی یافت نشد.' });
    }

    const detailMatch = pathname.match(/^\/v1\/account\/courses\/([^/]+)$/);
    if (detailMatch) {
      const cId = detailMatch[1];
      state.detailCalls.push(cId);
      if (!state.loggedIn) {
        return send(401, { code: 'UNAUTHORIZED', message: 'نشست کاربری معتبر نیست.' });
      }
      if (cId === entitlementId || cId === unentitledCourseId) {
        return send(403, { code: 'FORBIDDEN', message: 'شما مجوز دسترسی به این دوره را ندارید.' });
      }
      if (cId === revokedCourseId || (cId === archivedCourseId && (state.revokedCourse || state.revokedMidSession))) {
        return send(403, { code: 'ENTITLEMENT_REVOKED', message: 'دسترسی شما به این دوره لغو شده است.' });
      }
      if (cId === archivedCourseId) {
        return send(200, {
          id: archivedCourseId,
          title: 'دوره آرشیوشده مدیریت استرس',
          slug: 'archived-course-slug',
          description: 'توضیحات دوره آرشیوی',
          instructor_name: 'دکتر امیدی',
          price_rials: 5000000,
          status: 'archived',
          entitlement_status: 'active',
          granted_at: '2026-10-01T10:00:00Z',
          lessons: [
            {
              id: lesson1Id,
              title: 'جلسه اول: مبانی آرام‌سازی',
              description: 'توضیحات جلسه اول',
              display_order: 1,
              duration_seconds: 4,
              is_free_preview: false,
            },
            {
              id: lesson2Id,
              title: 'جلسه دوم: تکنیک تنفس',
              description: 'توضیحات جلسه دوم',
              display_order: 2,
              duration_seconds: 6,
              is_free_preview: false,
            },
          ],
        });
      }
      return send(404, { code: 'NOT_FOUND', message: 'دوره یافت نشد.' });
    }

    const streamMatch = pathname.match(/^\/v1\/account\/courses\/([^/]+)\/lessons\/([^/]+)\/stream$/);
    if (streamMatch) {
      const [, cId, lId] = streamMatch;
      state.streamCalls.push({ cId, lId });
      if (lId === lesson1Id && state.slowLesson1Ms > 0) {
        await delay(state.slowLesson1Ms);
      }
      if (!state.loggedIn) {
        return send(401, { code: 'UNAUTHORIZED', message: 'نشست کاربری منقضی شده است.' });
      }
      if (state.revokedMidSession || state.revokedCourse || cId === revokedCourseId) {
        return send(403, { code: 'ENTITLEMENT_REVOKED', message: 'دسترسی شما به این دوره لغو شده است.' });
      }
      if (cId !== archivedCourseId) {
        return send(403, { code: 'FORBIDDEN', message: 'دسترسی مجاز نیست.' });
      }
      state.streamSeq += 1;
      const ttl = state.streamTTLSeconds;
      const expiresAt = new Date(Date.now() + ttl * 1000).toISOString();
      return send(200, {
        stream_url: `/media-bin/${lId}?v=${state.streamSeq}`,
        expires_at: expiresAt,
        expires_in_seconds: ttl,
        duration_seconds: lId === lesson2Id ? 6 : 4,
        mime_type: 'audio/wav',
        size_bytes: lId === lesson2Id ? audio2.length : audio1.length,
      });
    }

    return send(404, { code: 'NOT_FOUND', message: 'مسیر یافت نشد.' });
  });

  return {
    hostA,
    archivedCourseId,
    unentitledCourseId,
    revokedCourseId,
    entitlementId,
    lesson1Id,
    lesson2Id,
    state,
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
  const child = spawn('node', ['./dist/server/entry.mjs'], {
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
    const isApi = (req.url || '').startsWith('/v1/') || (req.url || '').startsWith('/media-bin/');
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

test('P5-T10: Browser private course viewer handles archived course, unentitled/revoked states, quick switching, seek, renewal, and logout', { skip: !CHROME_BIN }, async () => {
  const fixture = createViewerFixtureServer();
  const apiPort = await fixture.listen();
  const site = await startSiteProxy(apiPort);
  const profileDir = await mkdtemp(join(tmpdir(), 'psy-p5-t10-chrome-'));
  const dbgPort = await getFreePort();

  const chrome = spawn(CHROME_BIN, [
    '--headless=new',
    '--no-sandbox',
    '--disable-gpu',
    `--host-resolver-rules=MAP ${fixture.hostA} 127.0.0.1`,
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
      for (let i = 0; i < 60; i++) {
        const ready = await evalJs(`location.href === ${JSON.stringify(url)} && document.readyState === "complete"`);
        if (ready) break;
        await delay(50);
      }
    };

    await cdp('Page.enable');
    await cdp('Network.enable');

    const siteOrigin = `http://${fixture.hostA}:${site.proxyPort}`;

    // 1. Account courses dashboard lists real course_id links and revoked status badge (not entitlement id)
    await goto(`${siteOrigin}/account/courses`);
    for (let i = 0; i < 40; i++) {
      const count = await evalJs('document.querySelectorAll("#courses-grid article").length');
      if (count === 2) break;
      await delay(50);
    }
    const dashboardState = await evalJs(`(() => {
      const links = Array.from(document.querySelectorAll('#courses-grid a')).map(a => a.getAttribute('href'));
      const text = document.getElementById('courses-grid')?.innerText || '';
      return { links, text };
    })()`);
    assert.ok(dashboardState.links.includes(`/account/courses/${fixture.archivedCourseId}`), 'Must link by course_id, not entitlement id');
    assert.ok(!dashboardState.links.some((h) => h.includes(fixture.entitlementId)), 'Must never link using entitlement id');
    assert.match(dashboardState.text, /دوره آرشیوشده مدیریت استرس/);
    assert.match(dashboardState.text, /دسترسی لغوشده/);

    // 2. Unentitled buyer sees clear rejection and no media player
    await goto(`${siteOrigin}/account/courses/${fixture.unentitledCourseId}`);
    for (let i = 0; i < 40; i++) {
      const vis = await evalJs('!document.getElementById("viewer-error").classList.contains("hidden")');
      if (vis) break;
      await delay(50);
    }
    const unentitledCheck = await evalJs(`(() => ({
      title: document.getElementById('viewer-error-title')?.textContent?.trim(),
      desc: document.getElementById('viewer-error-desc')?.textContent?.trim(),
      contentHidden: document.getElementById('viewer-content')?.classList.contains('hidden'),
      publicLinkVisible: !document.getElementById('btn-public-course-link')?.classList.contains('hidden'),
    }))()`);
    assert.equal(unentitledCheck.contentHidden, true);
    assert.equal(unentitledCheck.publicLinkVisible, true);
    assert.match(unentitledCheck.desc, /مجوز دسترسی/);

    // 3. Revoked course opens directly to revocation message
    await goto(`${siteOrigin}/account/courses/${fixture.revokedCourseId}`);
    for (let i = 0; i < 40; i++) {
      const vis = await evalJs('!document.getElementById("viewer-error").classList.contains("hidden")');
      if (vis) break;
      await delay(50);
    }
    const revokedDesc = await evalJs('document.getElementById("viewer-error-desc")?.textContent?.trim()');
    assert.match(revokedDesc, /لغو شده/);

    // 4. Archived entitled course opens via /v1/account/courses/{courseId} (0 calls to /v1/public/courses/*)
    // Test quick switching with slow Lesson 1 (600ms) and fast Lesson 2 -> Lesson 2 must win and Lesson 1 must NEVER overwrite!
    fixture.state.slowLesson1Ms = 600;
    fixture.state.streamTTLSeconds = 4; // triggers auto-renewal smoothly too
    await goto(`${siteOrigin}/account/courses/${fixture.archivedCourseId}`);
    for (let i = 0; i < 40; i++) {
      const visible = await evalJs('!document.getElementById("viewer-content").classList.contains("hidden")');
      if (visible) break;
      await delay(50);
    }
    assert.equal(fixture.state.publicDetailCalls.length, 0, 'Viewer must never call /v1/public/courses/*');

    // Immediately switch to Lesson 2 while Lesson 1 stream request is still pending!
    await evalJs(`document.querySelector('[data-lesson-id="${fixture.lesson2Id}"]').click()`);
    // Wait until Lesson 2 audio loads, AND wait past Lesson 1's 600ms delay to prove stale Lesson 1 never overwrites!
    await delay(850);

    const afterQuickSwitch = await evalJs(`(() => ({
      activeTitle: document.getElementById('active-lesson-title')?.textContent?.trim(),
      audioSrc: document.getElementById('main-audio-player')?.getAttribute('src') || '',
      videoSrc: document.getElementById('main-video-player')?.getAttribute('src') || '',
      archivedBadge: document.getElementById('course-archived-badge')?.textContent?.trim() || '',
      duration: document.getElementById('main-audio-player')?.duration || 0,
    }))()`);
    assert.equal(afterQuickSwitch.activeTitle, 'جلسه دوم: تکنیک تنفس');
    assert.ok(afterQuickSwitch.audioSrc.includes(fixture.lesson2Id), `Expected Lesson 2 src, got ${afterQuickSwitch.audioSrc}`);
    assert.equal(afterQuickSwitch.videoSrc, '');
    assert.match(afterQuickSwitch.archivedBadge, /آرشیو/);

    // 5. Audio seek (+10s/seek) & speed control
    await evalJs(`(() => {
      const audio = document.getElementById('main-audio-player');
      audio.currentTime = 1.5;
      const sel = document.getElementById('audio-speed-select');
      sel.value = '1.5';
      sel.dispatchEvent(new Event('change'));
    })()`);
    await delay(200);
    const seekState = await evalJs(`(() => ({
      currentTime: document.getElementById('main-audio-player')?.currentTime || 0,
      playbackRate: document.getElementById('main-audio-player')?.playbackRate || 1,
    }))()`);
    assert.ok(seekState.currentTime >= 1.0, 'Audio seek must update currentTime');
    assert.equal(seekState.playbackRate, 1.5);

    // 6. Manual renewal updates stream URL version while keeping Lesson 2 selected
    const streamCountBeforeRenew = fixture.state.streamCalls.length;
    await evalJs('document.getElementById("btn-renew-stream").click()');
    for (let i = 0; i < 30; i++) {
      if (fixture.state.streamCalls.length > streamCountBeforeRenew) break;
      await delay(50);
    }
    await delay(150);
    const renewedSrc = await evalJs('document.getElementById("main-audio-player")?.getAttribute("src") || ""');
    assert.ok(renewedSrc.includes(fixture.lesson2Id), 'Renewed stream must keep Lesson 2');

    // 7. Mid-session revocation on next lesson switch or renewal clears player and shows revoked state
    fixture.state.revokedMidSession = true;
    fixture.state.slowLesson1Ms = 0;
    await evalJs(`document.querySelector('[data-lesson-id="${fixture.lesson1Id}"]').click()`);
    for (let i = 0; i < 40; i++) {
      const vis = await evalJs('!document.getElementById("viewer-error").classList.contains("hidden")');
      if (vis) break;
      await delay(50);
    }
    const revokedMidState = await evalJs(`(() => ({
      audioSrc: document.getElementById('main-audio-player')?.getAttribute('src') || '',
      errorDesc: document.getElementById('viewer-error-desc')?.textContent?.trim() || '',
    }))()`);
    assert.equal(revokedMidState.audioSrc, '', 'Media src must be cleared when entitlement is revoked');
    assert.match(revokedMidState.errorDesc, /لغو شده/);

    // 8. Logout from viewer returns to /account/courses unauthenticated state
    fixture.state.revokedMidSession = false;
    await goto(`${siteOrigin}/account/courses/${fixture.archivedCourseId}`);
    for (let i = 0; i < 40; i++) {
      const hasLogout = await evalJs('!document.getElementById("btn-logout")?.classList.contains("hidden")');
      if (hasLogout) break;
      await delay(50);
    }
    await evalJs('document.getElementById("btn-logout").click()');
    for (let i = 0; i < 40; i++) {
      const onLogin = await evalJs('location.pathname === "/account/courses" && !document.getElementById("state-unauthed")?.classList.contains("hidden")');
      if (onLogin) break;
      await delay(100);
    }
    assert.equal(fixture.state.logoutCalls, 1);
    assert.equal(await evalJs('!document.getElementById("state-unauthed")?.classList.contains("hidden")'), true);
  } finally {
    if (ws && ws.readyState === WebSocket.OPEN) {
      ws.close();
    }
    if (chrome.exitCode === null) {
      chrome.kill('SIGKILL');
      await once(chrome, 'exit').catch(() => {});
    }
    await rm(profileDir, { recursive: true, force: true }).catch(() => {});
    await site.close();
    await fixture.close();
  }
});
