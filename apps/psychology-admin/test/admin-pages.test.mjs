import test from 'node:test';
import assert from 'node:assert';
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
].find((p) => p && existsSync(p));

async function getFreePort() {
  const srv = http.createServer();
  srv.listen(0, '127.0.0.1');
  await once(srv, 'listening');
  const { port } = srv.address();
  await new Promise((r) => srv.close(r));
  return port;
}

test('PSY-5.8.4: Admin panel pages migration to shared UI and DaisyUI with no-store and noindex', async () => {
  const tenantId = '11111111-1111-1111-1111-111111111111';
  const api = http.createServer((req, res) => {
    const pathname = new URL(req.url, `http://${req.headers.host}`).pathname;
    res.setHeader('Content-Type', 'application/json');
    if (pathname === '/v1/admin/auth/me') {
      return res.end(JSON.stringify({
        user: { id: 'u-1', full_name: 'دکتر رفیعی', email: 'rafiee@example.com' },
        memberships: [{ id: 'm-1', tenant_id: tenantId, tenant_name: 'کلینیک تست', tenant_slug: 'test', role: 'owner' }],
      }));
    }
    if (pathname === '/v1/admin/site') {
      return res.end(JSON.stringify({
        tenant_id: tenantId,
        primary_domain: 'clinic.test',
        title: 'کلینیک رفیعی',
        description: 'مشاوره',
        phone: '0211234',
        address: 'تهران',
        template_id: 'minimal',
        template_version: '1.0.0',
        palette_id: 'calm-sage',
        theme_radius: 'md',
        theme_scale: 'md',
      }));
    }
    if (pathname === '/v1/admin/site/appearance') {
      return res.end(JSON.stringify({
        template_id: 'minimal',
        template_version: '1.0.0',
        palette_id: 'calm-sage',
        theme_radius: 'md',
        theme_scale: 'md',
      }));
    }
    if (pathname === '/v1/admin/media') {
      return res.end(JSON.stringify({ items: [], total_bytes: 0, quota_bytes: 1000 }));
    }
    if (pathname.startsWith('/v1/admin/reports')) {
      return res.end(JSON.stringify({
        tenant_id: tenantId,
        generated_at: '2026-11-26T12:00:00Z',
        workshops: { total_workshops: 0, published_workshops: 0, draft_workshops: 0, closed_workshops: 0, cancelled_workshops: 0, total_registrations: 0, confirmed_registrations: 0, pending_registrations: 0, cancelled_registrations: 0 },
        booking: { active_therapists: 0, total_slots: 0, available_slots: 0, booked_slots: 0, held_slots: 0, total_appointments: 0, confirmed_appointments: 0, pending_appointments: 0, completed_appointments: 0, cancelled_appointments: 0 },
        courses: { total_courses: 0, published_courses: 0, draft_courses: 0, archived_courses: 0, total_lessons: 0, total_entitlements: 0, active_entitlements: 0, revoked_entitlements: 0, pending_entitlements: 0 },
        financial: { total_purchases: 0, completed_purchases: 0, pending_purchases: 0, failed_purchases: 0, refund_required_purchases: 0, refunded_purchases: 0, gross_revenue_rials: 0, total_refunded_rials: 0, net_revenue_rials: 0, workshop_revenue_rials: 0, course_revenue_rials: 0 },
        payment_attempts: { total_attempts: 0, initiated_attempts: 0, verified_attempts: 0, failed_attempts: 0 },
        media: { total_assets: 0, total_bytes: 0, storage_quota_bytes: 10737418240, usage_percentage_permille: 0, usage_percentage: 0, public_bytes: 0, course_private_bytes: 0, video_count: 0, audio_count: 0, image_count: 0 },
      }));
    }
    if (pathname === '/v1/admin/reports/metrics') {
      return res.end(JSON.stringify({
        tenant_id: tenantId,
        generated_at: '2026-11-26T12:00:00Z',
        workshops: { total_workshops: 0, published_workshops: 0, draft_workshops: 0, closed_workshops: 0, cancelled_workshops: 0, total_registrations: 0, confirmed_registrations: 0, pending_registrations: 0, cancelled_registrations: 0 },
        booking: { active_therapists: 0, total_slots: 0, available_slots: 0, booked_slots: 0, held_slots: 0, total_appointments: 0, confirmed_appointments: 0, pending_appointments: 0, completed_appointments: 0, cancelled_appointments: 0 },
        courses: { total_courses: 0, published_courses: 0, draft_courses: 0, archived_courses: 0, total_lessons: 0, total_entitlements: 0, active_entitlements: 0, revoked_entitlements: 0, pending_entitlements: 0 },
        financial: { total_purchases: 0, completed_purchases: 0, pending_purchases: 0, failed_purchases: 0, refund_required_purchases: 0, refunded_purchases: 0, gross_revenue_rials: 0, total_refunded_rials: 0, net_revenue_rials: 0, workshop_revenue_rials: 0, course_revenue_rials: 0 },
        payment_attempts: { total_attempts: 0, initiated_attempts: 0, verified_attempts: 0, failed_attempts: 0 },
        media: { total_assets: 0, total_bytes: 0, storage_quota_bytes: 10737418240, usage_percentage_permille: 0, usage_percentage: 0, public_bytes: 0, course_private_bytes: 0, video_count: 0, audio_count: 0, image_count: 0 },
      }));
    }
    if (pathname === '/v1/admin/auth/logout' && req.method === 'POST') {
      return res.end(JSON.stringify({ message: 'خروج انجام شد.' }));
    }
    return res.end(JSON.stringify([]));
  });
  api.listen(0, '127.0.0.1');
  await once(api, 'listening');
  const apiPort = api.address().port;

  const port = 4403;
  const child = spawn('node', ['./dist/server/entry.mjs'], {
    env: { ...process.env, PORT: String(port), HOST: '127.0.0.1', INTERNAL_API_URL: `http://127.0.0.1:${apiPort}` },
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
      setTimeout(() => reject(new Error('timeout waiting for server to start')), 6000);
    });

    // 1. Unauthenticated request without session_token redirects to /login
    const unauthRes = await fetch(`http://127.0.0.1:${port}/`, { redirect: 'manual' });
    assert.strictEqual(unauthRes.status, 302, 'Unauthenticated request must return 302 redirect');
    assert.strictEqual(unauthRes.headers.get('location'), '/login', 'Must redirect to /login');

    // 2. /login page renders properly with login form
    const loginRes = await fetch(`http://127.0.0.1:${port}/login`);
    assert.strictEqual(loginRes.status, 200, '/login must return 200');
    const loginHtml = await loginRes.text();
    assert.match(loginHtml, /ورود به پنل مدیریت/, 'Must have login title');
    assert.match(loginHtml, /name="email"/, 'Must have email input');
    assert.match(loginHtml, /name="password"/, 'Must have password input');
    assert.match(loginHtml, /<meta name="robots" content="noindex, nofollow"/, 'Login must have robots noindex');

    const routes = [
      { path: '/', label: 'داشبورد و شاخص‌های کلینیک', check: /شاخص‌های کلان کلینیک/ },
      { path: '/workshops', label: 'مدیریت کارگاه‌ها', check: /فهرست کارگاه‌های آموزشی کلینیک/ },
      { path: '/courses', label: 'مدیریت دوره‌ها', check: /مدیریت دوره‌های ضبط‌شده/ },
      { path: '/blog', label: 'مدیریت بلاگ', check: /مدیریت مقالات و بلاگ/ },
      { path: '/media', label: 'مدیریت رسانه‌ها', check: /سهمیه فضای ابری کلینیک/ },
      { path: '/payments', label: 'پیگیری بازپرداخت‌ها', check: /صف سفارش‌های نیازمند استرداد وجه/ },
      { path: '/appointments', label: 'مدیریت نوبت‌ها', check: /مدیریت نوبت‌ها و تقویم مشاوره/ },
      { path: '/settings', label: 'تنظیمات مطب', check: /تنظیمات قالب و هویت بصری/ },
    ];

    for (const route of routes) {
      const res = await fetch(`http://127.0.0.1:${port}${route.path}`, {
        headers: {
          Cookie: 'session_token=test-valid-session',
        },
      });
      assert.strictEqual(res.status, 200, `Route ${route.path} must return 200`);

      const cacheControl = res.headers.get('cache-control') || '';
      assert.ok(cacheControl.includes('no-store'), `${route.path} must have no-store in Cache-Control`);
      assert.ok(cacheControl.includes('private'), `${route.path} must have private in Cache-Control`);

      const html = await res.text();
      assert.match(html, route.check, `${route.path} must match check regex`);
      assert.match(html, /<meta name="robots" content="noindex, nofollow"/, `${route.path} must have robots noindex`);
      assert.match(html, /id="logout-btn"/, `${route.path} must contain logout button`);
      assert.match(html, /id="user-display-name"/, `${route.path} must contain user display name`);

      // Verify DaisyUI tokens and clean semantic structure
      assert.match(html, /bg-base-200/, `${route.path} must use bg-base-200 layout`);
      assert.match(html, /text-base-content/, `${route.path} must use text-base-content`);
      assert.match(html, /<nav[^>]*aria-label="ناوبری پنل مدیریت"/, `${route.path} must have semantic nav landmark`);
      assert.match(html, new RegExp(`href="${route.path}"[^>]*aria-current="page"`), `${route.path} must mark active route with aria-current="page"`);
      assert.match(html, /id="admin-nav-toggle"/, `${route.path} must include mobile nav toggle`);
      assert.match(html, /id="admin-sidebar"/, `${route.path} must include admin sidebar`);
      assert.match(html, /id="admin-main-content"/, `${route.path} must include main workspace region`);
      assert.doesNotMatch(html, /color:\s*#0f172a/, `${route.path} must not contain hardcoded #0f172a color`);
      assert.doesNotMatch(html, /background-color:\s*#f1f5f9/, `${route.path} must not contain legacy #f1f5f9 background style`);
    }
  } finally {
    child.kill('SIGTERM');
    await new Promise((resolve) => api.close(resolve));
  }
});

test('P6-T02: Admin shell supports desktop light (1440px) and narrow (390px) layouts with keyboard nav, resize, and logout', { skip: !CHROME_BIN }, async () => {
  const tenantId = '11111111-1111-1111-1111-111111111111';
  let logoutCalls = 0;
  let loggedOut = false;

  const api = http.createServer((req, res) => {
    const pathname = new URL(req.url, `http://${req.headers.host}`).pathname;
    res.setHeader('Content-Type', 'application/json');
    if (pathname === '/v1/admin/auth/me') {
      if (loggedOut) {
        res.statusCode = 401;
        return res.end(JSON.stringify({ code: 'UNAUTHORIZED', message: 'نشست خارج شده است.' }));
      }
      return res.end(JSON.stringify({
        user: { id: 'u-1', full_name: 'دکتر رفیعی', email: 'rafiee@example.com' },
        memberships: [{ id: 'm-1', tenant_id: tenantId, tenant_name: 'کلینیک تست', tenant_slug: 'test', role: 'owner' }],
      }));
    }
    if (pathname === '/v1/admin/site') {
      return res.end(JSON.stringify({
        tenant_id: tenantId,
        primary_domain: 'clinic.test',
        title: 'کلینیک رفیعی',
        description: 'مشاوره',
        phone: '0211234',
        address: 'تهران',
        template_id: 'minimal',
        template_version: '1.0.0',
        palette_id: 'calm-sage',
        theme_radius: 'md',
        theme_scale: 'md',
      }));
    }
    if (pathname === '/v1/admin/site/appearance') {
      return res.end(JSON.stringify({
        template_id: 'minimal',
        template_version: '1.0.0',
        palette_id: 'calm-sage',
        theme_radius: 'md',
        theme_scale: 'md',
      }));
    }
    if (pathname === '/v1/admin/reports/metrics') {
      return res.end(JSON.stringify({
        tenant_id: tenantId,
        generated_at: '2026-11-26T12:00:00Z',
        workshops: { total_workshops: 0, published_workshops: 0, draft_workshops: 0, closed_workshops: 0, cancelled_workshops: 0, total_registrations: 0, confirmed_registrations: 0, pending_registrations: 0, cancelled_registrations: 0 },
        booking: { active_therapists: 0, total_slots: 0, available_slots: 0, booked_slots: 0, held_slots: 0, total_appointments: 0, confirmed_appointments: 0, pending_appointments: 0, completed_appointments: 0, cancelled_appointments: 0 },
        courses: { total_courses: 0, published_courses: 0, draft_courses: 0, archived_courses: 0, total_lessons: 0, total_entitlements: 0, active_entitlements: 0, revoked_entitlements: 0, pending_entitlements: 0 },
        financial: { total_purchases: 0, completed_purchases: 0, pending_purchases: 0, failed_purchases: 0, refund_required_purchases: 0, refunded_purchases: 0, gross_revenue_rials: 0, total_refunded_rials: 0, net_revenue_rials: 0, workshop_revenue_rials: 0, course_revenue_rials: 0 },
        payment_attempts: { total_attempts: 0, initiated_attempts: 0, verified_attempts: 0, failed_attempts: 0 },
        media: { total_assets: 0, total_bytes: 0, storage_quota_bytes: 10737418240, usage_percentage_permille: 0, usage_percentage: 0, public_bytes: 0, course_private_bytes: 0, video_count: 0, audio_count: 0, image_count: 0 },
      }));
    }
    if (pathname === '/v1/admin/auth/logout' && req.method === 'POST') {
      logoutCalls += 1;
      return res.end(JSON.stringify({ message: 'خروج انجام شد.' }));
    }
    return res.end(JSON.stringify([]));
  });

  api.listen(0, '127.0.0.1');
  await once(api, 'listening');
  const apiPort = api.address().port;
  const adminPort = await getFreePort();
  const child = spawn('node', ['./dist/server/entry.mjs'], {
    env: { ...process.env, PORT: String(adminPort), HOST: '127.0.0.1', INTERNAL_API_URL: `http://127.0.0.1:${apiPort}` },
    stdio: ['ignore', 'pipe', 'pipe'],
  });

  const profileDir = await mkdtemp(join(tmpdir(), 'psy-p6-t02-chrome-'));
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
    await new Promise((resolve, reject) => {
      child.stdout.on('data', (data) => {
        if (data.toString().includes('Server listening')) resolve();
      });
      child.on('error', reject);
      setTimeout(() => reject(new Error('timeout waiting for admin server')), 8000);
    });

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

    const pressKey = async (key, code, keyCode) => {
      await cdp('Input.dispatchKeyEvent', { type: 'keyDown', key, code, windowsVirtualKeyCode: keyCode });
      await cdp('Input.dispatchKeyEvent', { type: 'keyUp', key, code, windowsVirtualKeyCode: keyCode });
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
      value: 'test-valid-session',
      url: `http://127.0.0.1:${adminPort}`,
    });

    // 1. Desktop light mode (1440x900)
    await cdp('Emulation.setDeviceMetricsOverride', {
      width: 1440, height: 900, deviceScaleFactor: 1, mobile: false,
    });
    await goto(`http://127.0.0.1:${adminPort}/settings`);

    const desktopCheck = await evalJs(`(() => {
      const sidebar = document.getElementById('admin-sidebar');
      const toggle = document.getElementById('admin-nav-toggle');
      const h1 = document.querySelector('h1');
      const logout = document.getElementById('logout-btn');
      const active = document.querySelector('nav[aria-label="ناوبری پنل مدیریت"] a[aria-current="page"]');
      return {
        dir: document.documentElement.dir,
        theme: document.documentElement.getAttribute('data-theme'),
        scrollWidth: document.documentElement.scrollWidth,
        innerWidth: window.innerWidth,
        sidebarWidth: sidebar ? sidebar.getBoundingClientRect().width : 0,
        toggleDisplay: toggle ? getComputedStyle(toggle).display : 'missing',
        h1Visible: Boolean(h1 && h1.getBoundingClientRect().width > 0),
        logoutVisible: Boolean(logout && logout.getBoundingClientRect().width > 0),
        activeHref: active ? active.getAttribute('href') : null,
      };
    })()`);

    assert.strictEqual(desktopCheck.dir, 'rtl');
    assert.strictEqual(desktopCheck.theme, 'light');
    assert.ok(desktopCheck.scrollWidth <= desktopCheck.innerWidth, `Desktop overflow: ${desktopCheck.scrollWidth} > ${desktopCheck.innerWidth}`);
    assert.ok(desktopCheck.sidebarWidth >= 200, 'Desktop sidebar must be visible');
    assert.strictEqual(desktopCheck.toggleDisplay, 'none', 'Desktop toggle must be hidden');
    assert.strictEqual(desktopCheck.h1Visible, true);
    assert.strictEqual(desktopCheck.logoutVisible, true);
    assert.strictEqual(desktopCheck.activeHref, '/settings');

    // Keyboard Tab reaches navigation link and logout button on desktop
    const seenFocusIds = [];
    for (let i = 0; i < 16; i++) {
      await pressKey('Tab', 'Tab', 9);
      const focused = await evalJs('document.activeElement?.id || document.activeElement?.getAttribute("href") || ""');
      seenFocusIds.push(focused);
    }
    assert.ok(seenFocusIds.includes('/workshops'), 'Tab must reach sidebar navigation links');
    assert.ok(seenFocusIds.includes('logout-btn'), 'Tab must reach logout button on desktop');

    // 2. Narrow layout (390x844)
    await cdp('Emulation.setDeviceMetricsOverride', {
      width: 390, height: 844, deviceScaleFactor: 1, mobile: true,
    });
    await goto(`http://127.0.0.1:${adminPort}/workshops`);

    const narrowInitial = await evalJs(`(() => {
      const sidebar = document.getElementById('admin-sidebar');
      const toggle = document.getElementById('admin-nav-toggle');
      const h1 = document.querySelector('h1');
      const logout = document.getElementById('logout-btn');
      return {
        scrollWidth: document.documentElement.scrollWidth,
        innerWidth: window.innerWidth,
        sidebarDisplay: sidebar ? getComputedStyle(sidebar).display : 'missing',
        toggleVisible: Boolean(toggle && toggle.getBoundingClientRect().width > 0),
        toggleExpanded: toggle ? toggle.getAttribute('aria-expanded') : null,
        h1Visible: Boolean(h1 && h1.getBoundingClientRect().width > 0),
        logoutVisible: Boolean(logout && logout.getBoundingClientRect().width > 0),
      };
    })()`);

    assert.ok(narrowInitial.scrollWidth <= 390, `Narrow layout overflowed: ${narrowInitial.scrollWidth} > 390`);
    assert.strictEqual(narrowInitial.sidebarDisplay, 'none', 'Sidebar must be collapsed initially at 390px');
    assert.strictEqual(narrowInitial.toggleVisible, true, 'Mobile menu toggle must be visible at 390px');
    assert.strictEqual(narrowInitial.toggleExpanded, 'false');
    assert.strictEqual(narrowInitial.h1Visible, true);
    assert.strictEqual(narrowInitial.logoutVisible, true);

    // Reveal mobile drawer via toggle click -> focus moves inside drawer -> Escape dismisses & restores focus
    await evalJs('document.getElementById("admin-nav-toggle").click()');
    await delay(100);
    const narrowOpen = await evalJs(`(() => {
      const sidebar = document.getElementById('admin-sidebar');
      const toggle = document.getElementById('admin-nav-toggle');
      const workspace = document.getElementById('admin-workspace');
      const rect = sidebar ? sidebar.getBoundingClientRect() : null;
      return {
        sidebarDisplay: sidebar ? getComputedStyle(sidebar).display : 'missing',
        sidebarRightEdge: rect ? Math.round(rect.right) : 0,
        toggleExpanded: toggle ? toggle.getAttribute('aria-expanded') : null,
        activeElId: document.activeElement?.id || null,
        workspaceInert: Boolean(workspace?.inert),
        settingsLinkVisible: Boolean(document.querySelector('#admin-sidebar a[href="/settings"]')?.getBoundingClientRect().width > 0),
      };
    })()`);
    assert.notStrictEqual(narrowOpen.sidebarDisplay, 'none');
    assert.strictEqual(narrowOpen.toggleExpanded, 'true');
    assert.strictEqual(narrowOpen.activeElId, 'admin-nav-close');
    assert.strictEqual(narrowOpen.workspaceInert, true, 'Workspace must be inert while mobile drawer is open');
    assert.strictEqual(narrowOpen.settingsLinkVisible, true);
    assert.ok(narrowOpen.sidebarRightEdge <= 390, 'RTL drawer must align inside 390px viewport');

    // Tabbing inside open mobile drawer must not enter inert #admin-workspace
    for (let i = 0; i < 6; i++) {
      await pressKey('Tab', 'Tab', 9);
      const inWorkspace = await evalJs('Boolean(document.getElementById("admin-workspace")?.contains(document.activeElement))');
      assert.strictEqual(inWorkspace, false, 'Focus must not move into inert workspace while drawer is open');
    }

    await pressKey('Escape', 'Escape', 27);
    await delay(100);
    const narrowDismissed = await evalJs(`(() => ({
      sidebarDisplay: getComputedStyle(document.getElementById('admin-sidebar')).display,
      toggleExpanded: document.getElementById('admin-nav-toggle').getAttribute('aria-expanded'),
      workspaceInert: Boolean(document.getElementById('admin-workspace')?.inert),
      activeElId: document.activeElement?.id || null,
    }))()`);
    assert.strictEqual(narrowDismissed.sidebarDisplay, 'none');
    assert.strictEqual(narrowDismissed.toggleExpanded, 'false');
    assert.strictEqual(narrowDismissed.workspaceInert, false);
    assert.strictEqual(narrowDismissed.activeElId, 'admin-nav-toggle');

    // Check narrow layout overflow & header reachability across dashboard, appointments, payments, settings
    for (const narrowPath of ['/', '/appointments', '/payments', '/settings']) {
      await goto(`http://127.0.0.1:${adminPort}${narrowPath}`);
      const pageCheck = await evalJs(`(() => ({
        scrollWidth: document.documentElement.scrollWidth,
        innerWidth: window.innerWidth,
        h1Visible: Boolean(document.querySelector('h1')?.getBoundingClientRect().width > 0),
        toggleVisible: Boolean(document.getElementById('admin-nav-toggle')?.getBoundingClientRect().width > 0),
        logoutVisible: Boolean(document.getElementById('logout-btn')?.getBoundingClientRect().width > 0),
      }))()`);
      assert.ok(pageCheck.scrollWidth <= 390, `${narrowPath} overflowed at 390px: ${pageCheck.scrollWidth}`);
      assert.strictEqual(pageCheck.h1Visible, true, `${narrowPath} h1 must be visible at 390px`);
      assert.strictEqual(pageCheck.toggleVisible, true, `${narrowPath} nav toggle must be visible at 390px`);
      assert.strictEqual(pageCheck.logoutVisible, true, `${narrowPath} logout button must be visible at 390px`);
    }
    await goto(`http://127.0.0.1:${adminPort}/workshops`);

    // Re-open at 390px, then resize to 1440px -> drawer state resets cleanly for desktop
    await evalJs('document.getElementById("admin-nav-toggle").click()');
    await delay(100);
    await cdp('Emulation.setDeviceMetricsOverride', {
      width: 1440, height: 900, deviceScaleFactor: 1, mobile: false,
    });
    await delay(150);
    const afterResize = await evalJs(`(() => ({
      toggleExpanded: document.getElementById('admin-nav-toggle').getAttribute('aria-expanded'),
      backdropHidden: document.getElementById('admin-nav-backdrop').classList.contains('hidden'),
      sidebarPos: getComputedStyle(document.getElementById('admin-sidebar')).position,
    }))()`);
    assert.strictEqual(afterResize.toggleExpanded, 'false');
    assert.strictEqual(afterResize.backdropHidden, true);
    assert.strictEqual(afterResize.sidebarPos, 'static');

    // Back to 390px and test logout reachability + click execution
    await cdp('Emulation.setDeviceMetricsOverride', {
      width: 390, height: 844, deviceScaleFactor: 1, mobile: true,
    });
    await delay(100);
    await cdp('Fetch.enable', { patterns: [{ urlPattern: '*/v1/admin/auth/logout' }] });
    ws.addEventListener('message', async (ev) => {
      const msg = JSON.parse(ev.data);
      if (msg.method === 'Fetch.requestPaused') {
        logoutCalls += 1;
        loggedOut = true;
        await cdp('Fetch.fulfillRequest', {
          requestId: msg.params.requestId,
          responseCode: 200,
          responseHeaders: [{ name: 'Content-Type', value: 'application/json' }],
          body: Buffer.from(JSON.stringify({ message: 'خروج انجام شد.' })).toString('base64'),
        });
      }
    });
    // Click using real coordinates on #logout-btn so we prove nothing overlays it at 390px
    const logoutPoint = await evalJs(`(() => {
      const r = document.getElementById('logout-btn').getBoundingClientRect();
      return { x: Math.round(r.left + r.width / 2), y: Math.round(r.top + r.height / 2), right: Math.round(r.right) };
    })()`);
    assert.ok(logoutPoint.right <= 390 && logoutPoint.x > 0, 'Logout button must lie inside 390px viewport');
    await cdp('Input.dispatchMouseEvent', { type: 'mousePressed', x: logoutPoint.x, y: logoutPoint.y, button: 'left', clickCount: 1 });
    await cdp('Input.dispatchMouseEvent', { type: 'mouseReleased', x: logoutPoint.x, y: logoutPoint.y, button: 'left', clickCount: 1 });
    for (let i = 0; i < 40; i++) {
      if (await evalJs('window.location.pathname') === '/login') break;
      await delay(100);
    }
    assert.strictEqual(await evalJs('window.location.pathname'), '/login');
    assert.strictEqual(logoutCalls, 1);
  } finally {
    if (ws && ws.readyState === WebSocket.OPEN) {
      ws.close();
    }
    if (chrome.exitCode === null) {
      chrome.kill('SIGKILL');
      await once(chrome, 'exit').catch(() => {});
    }
    await rm(profileDir, { recursive: true, force: true }).catch(() => {});
    if (child.exitCode === null) {
      child.kill('SIGTERM');
      await once(child, 'exit').catch(() => {});
    }
    await new Promise((resolve) => api.close(resolve));
  }
});
