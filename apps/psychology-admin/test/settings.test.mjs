import test from 'node:test';
import assert from 'node:assert';
import http from 'node:http';
import { once } from 'node:events';
import { spawn } from 'node:child_process';
import { TEMPLATE_CATALOG, PALETTE_CATALOG } from '@psychology/ui';

async function startServer(port, apiUrl) {
  const child = spawn('node', ['./dist/server/entry.mjs'], {
    env: { ...process.env, PORT: String(port), HOST: '127.0.0.1', INTERNAL_API_URL: apiUrl },
    stdio: ['ignore', 'pipe', 'pipe'],
  });
  await new Promise((resolve, reject) => {
    child.stdout.on('data', (data) => {
      if (data.toString().includes('Server listening')) resolve();
    });
    child.on('error', reject);
    setTimeout(() => reject(new Error('timeout waiting for server to start')), 6000);
  });
  return child;
}

test('P5-T01: Admin settings and /api/admin/* fail closed on unauthenticated, revoked, offline, and cross-origin requests', async () => {
  let siteCalls = 0;
  let revoked = false;
  let failSite = false;

  const mockApi = http.createServer((req, res) => {
    const pathname = new URL(req.url, `http://${req.headers.host}`).pathname;
    res.setHeader('Content-Type', 'application/json');

    if (pathname === '/v1/admin/auth/me') {
      if (revoked || req.headers.cookie !== 'session_token=valid-token') {
        res.statusCode = 401;
        return res.end(JSON.stringify({ code: 'UNAUTHORIZED', message: 'نشست منقضی شده است.' }));
      }
      return res.end(JSON.stringify({
        user: { id: 'u-1', full_name: 'دکتر سمیعی', email: 'samiei@example.com' },
        memberships: [{ id: 'm-1', tenant_id: '11111111-1111-1111-1111-111111111111', tenant_name: 'کلینیک سمیعی', tenant_slug: 'samiei', role: 'owner' }],
      }));
    }

    if (pathname === '/v1/admin/site' || pathname === '/v1/admin/site/appearance') {
      siteCalls++;
      if (failSite) {
        res.statusCode = 503;
        return res.end(JSON.stringify({ code: 'UNAVAILABLE', message: 'سرویس موقتاً در دسترس نیست.' }));
      }
      return res.end(JSON.stringify({
        tenant_id: '11111111-1111-1111-1111-111111111111',
        title: 'کلینیک سمیعی',
        description: 'مشاوره',
        phone: '02133334444',
        address: 'تهران',
        template_id: 'minimal',
        template_version: '1.0.0',
        palette_id: 'calm-sage',
        theme_radius: 'md',
        theme_scale: 'md',
      }));
    }

    res.statusCode = 404;
    res.end('{}');
  });
  mockApi.listen(0, '127.0.0.1');
  await once(mockApi, 'listening');
  const apiUrl = `http://127.0.0.1:${mockApi.address().port}`;

  const child = await startServer(4402, apiUrl);
  try {
    // 1. Unauthenticated API calls must fail closed with 401 JSON (never mock 200)
    for (const path of ['/api/admin/site', '/api/admin/appearance']) {
      const getRes = await fetch(`http://127.0.0.1:4402${path}`);
      assert.strictEqual(getRes.status, 401);
      assert.strictEqual(getRes.headers.get('cache-control'), 'private, no-store');

      const putRes = await fetch(`http://127.0.0.1:4402${path}`, {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ title: 'bad' }),
      });
      assert.strictEqual(putRes.status, 401);
      assert.strictEqual(putRes.headers.get('cache-control'), 'private, no-store');
    }

    // 2. Valid session renders real settings without sample strings
    const okSettings = await fetch('http://127.0.0.1:4402/settings', {
      headers: { Cookie: 'session_token=valid-token' },
    });
    assert.strictEqual(okSettings.status, 200);
    const okHtml = await okSettings.text();
    for (const tpl of TEMPLATE_CATALOG) assert.ok(okHtml.includes(tpl.labelFa));
    for (const pal of PALETTE_CATALOG) assert.ok(okHtml.includes(pal.labelFa));
    assert.ok(okHtml.includes('کلینیک سمیعی'));
    assert.doesNotMatch(okHtml, /دکتر مریم علوی/);

    // 3. Cross-origin / CSRF mutation check must block BEFORE forwarding to Go backend
    const callsBeforeCsrf = siteCalls;
    const crossOriginPut = await fetch('http://127.0.0.1:4402/api/admin/site', {
      method: 'PUT',
      headers: {
        'Content-Type': 'application/json',
        Cookie: 'session_token=valid-token',
        Origin: 'https://evil.example',
      },
      body: JSON.stringify({ title: 'xss' }),
    });
    assert.strictEqual(crossOriginPut.status, 403);
    assert.strictEqual((await crossOriginPut.json()).code, 'CSRF_DETECTED');
    assert.strictEqual(siteCalls, callsBeforeCsrf, 'Cross-origin request must not reach Go backend');

    const crossSiteAppearance = await fetch('http://127.0.0.1:4402/api/admin/appearance', {
      method: 'PUT',
      headers: {
        'Content-Type': 'application/json',
        Cookie: 'session_token=valid-token',
        'Sec-Fetch-Site': 'cross-site',
      },
      body: JSON.stringify({ template_id: 'editorial', palette_id: 'calm-sage' }),
    });
    assert.strictEqual(crossSiteAppearance.status, 403);
    assert.strictEqual(siteCalls, callsBeforeCsrf, 'Cross-site appearance request must not reach Go backend');

    // 4. Upstream settings outage must NOT render editable sample data or return mock 200 defaults
    failSite = true;
    const degradedSettings = await fetch('http://127.0.0.1:4402/settings', {
      headers: { Cookie: 'session_token=valid-token' },
    });
    assert.strictEqual(degradedSettings.status, 503);
    assert.match(degradedSettings.headers.get('cache-control') || '', /no-store/);
    const degradedHtml = await degradedSettings.text();
    assert.doesNotMatch(degradedHtml, /id="content-form"|دکتر مریم علوی|مطب نمونه/);

    const failedApiGet = await fetch('http://127.0.0.1:4402/api/admin/site', {
      headers: { Cookie: 'session_token=valid-token' },
    });
    assert.strictEqual(failedApiGet.status, 503);
    assert.strictEqual(failedApiGet.headers.get('cache-control'), 'private, no-store');
    failSite = false;

    // 5. Revoked session clears cookies and rejects HTML (302 /login) & API (401)
    revoked = true;
    const revokedPage = await fetch('http://127.0.0.1:4402/settings', {
      headers: { Cookie: 'session_token=valid-token' },
      redirect: 'manual',
    });
    assert.strictEqual(revokedPage.status, 302);
    assert.strictEqual(revokedPage.headers.get('location'), '/login');

    const revokedApi = await fetch('http://127.0.0.1:4402/api/admin/site', {
      headers: { Cookie: 'session_token=valid-token' },
    });
    assert.strictEqual(revokedApi.status, 401);
    assert.strictEqual(revokedApi.headers.get('cache-control'), 'private, no-store');

    // 6. Unreachable upstream auth/settings backend returns 502 fail-closed (zero synthetic owner/clinic)
    await new Promise((resolve) => mockApi.close(resolve));
    const outagePage = await fetch('http://127.0.0.1:4402/settings', {
      headers: { Cookie: 'session_token=valid-token' },
    });
    assert.strictEqual(outagePage.status, 502);
    const outageHtml = await outagePage.text();
    assert.doesNotMatch(outageHtml, /دکتر مریم علوی|مطب نمونه|مدیر مطب|id="content-form"/);

    const outagePut = await fetch('http://127.0.0.1:4402/api/admin/site', {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json', Cookie: 'session_token=valid-token' },
      body: JSON.stringify({ title: 'offline test' }),
    });
    assert.strictEqual(outagePut.status, 502);
    assert.strictEqual(outagePut.headers.get('cache-control'), 'private, no-store');
  } finally {
    child.kill('SIGTERM');
    if (mockApi.listening) {
      await new Promise((resolve) => mockApi.close(resolve));
    }
  }
});

test('PSY-5.6: Verified PUT /api/admin/site and PUT /api/admin/appearance forward approved clinic to /v1/admin/*', async () => {
  const receivedCalls = [];

  const mockServer = http.createServer((req, res) => {
    const pathname = new URL(req.url, `http://${req.headers.host}`).pathname;
    if (pathname === '/v1/admin/auth/me') {
      res.writeHead(200, { 'Content-Type': 'application/json' });
      return res.end(JSON.stringify({
        user: { id: 'u-1', full_name: 'دکتر سمیعی', email: 'samiei@example.com' },
        memberships: [{ id: 'm-1', tenant_id: '11111111-1111-1111-1111-111111111111', tenant_name: 'کلینیک سمیعی', tenant_slug: 'samiei', role: 'owner' }],
      }));
    }
    let body = '';
    req.on('data', (chunk) => { body += chunk; });
    req.on('end', () => {
      const parsed = body ? JSON.parse(body) : null;
      receivedCalls.push({ pathname, tenant: req.headers['x-tenant-id'], body: parsed });
      res.writeHead(200, { 'Content-Type': 'application/json' });
      res.end(JSON.stringify({ ...parsed, template_version: '1.0.0' }));
    });
  });

  mockServer.listen(0, '127.0.0.1');
  await once(mockServer, 'listening');
  const mockApiPort = mockServer.address().port;
  const adminPort = 4405;
  const child = await startServer(adminPort, `http://127.0.0.1:${mockApiPort}`);

  try {
    const payload = {
      title: 'کلینیک روان‌شناسی بالینی سمیعی',
      description: 'ارائه خدمات روان‌درمانی و مشاوره‌های تخصصی خانواده و فردی',
      phone: '۰۲۱-۸۸۸۸۸۸۸۸',
      address: 'تهران، خیابان ولیعصر',
    };

    const resPut = await fetch(`http://127.0.0.1:${adminPort}/api/admin/site`, {
      method: 'PUT',
      headers: {
        'Content-Type': 'application/json',
        Cookie: 'session_token=valid-token',
        Origin: `http://127.0.0.1:${adminPort}`,
      },
      body: JSON.stringify(payload),
    });

    assert.strictEqual(resPut.status, 200);
    assert.strictEqual(resPut.headers.get('cache-control'), 'private, no-store');
    await resPut.json();

    const appearancePayload = {
      template_id: 'clinical',
      palette_id: 'ocean-trust',
      theme_radius: 'lg',
      theme_scale: 'sm',
    };

    const resPutApp = await fetch(`http://127.0.0.1:${adminPort}/api/admin/appearance`, {
      method: 'PUT',
      headers: {
        'Content-Type': 'application/json',
        Cookie: 'session_token=valid-token',
        Origin: `http://127.0.0.1:${adminPort}`,
      },
      body: JSON.stringify(appearancePayload),
    });

    assert.strictEqual(resPutApp.status, 200);
    assert.strictEqual(resPutApp.headers.get('cache-control'), 'private, no-store');
    assert.deepStrictEqual(receivedCalls.map((c) => c.pathname), ['/v1/admin/site', '/v1/admin/site/appearance']);
    assert.strictEqual(receivedCalls[0].tenant, '11111111-1111-1111-1111-111111111111');
    assert.strictEqual(receivedCalls[0].body.title, payload.title);
    assert.strictEqual(receivedCalls[1].body.palette_id, appearancePayload.palette_id);
  } finally {
    child.kill('SIGTERM');
    await new Promise((resolve) => mockServer.close(resolve));
  }
});
