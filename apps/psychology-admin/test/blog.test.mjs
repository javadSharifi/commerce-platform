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

function createBlogFixtures() {
  const tenantA = '11111111-1111-1111-1111-111111111111';
  const tenantB = '22222222-2222-2222-2222-222222222222';
  const postA1 = 'b0000001-0000-0000-0000-000000000001';
  const postA2 = 'b0000001-0000-0000-0000-000000000002';
  const postB1 = 'b0000002-0000-0000-0000-000000000001';

  const mediaAPublic = '10000001-0000-0000-0000-000000000001';
  const mediaAPrivate = '10000001-0000-0000-0000-000000000002';
  const mediaBPublic = '20000002-0000-0000-0000-000000000001';

  const state = {
    role: 'owner',
    failList: false,
    failPutStatus: 0,
    failFinalizeStatus: 0,
    stallActionMs: 0,
    requests: [],
    putRequests: [],
    uploads: new Map(),
    mediaAssets: new Map([
      [
        mediaAPublic,
        {
          id: mediaAPublic,
          tenant_id: tenantA,
          storage_key: `assets/${tenantA}/cover_a.webp`,
          original_name: 'cover_a.webp',
          mime_type: 'image/webp',
          size_bytes: 120000,
          access_class: 'public',
          validation_status: 'verified',
          created_at: '2026-11-20T09:00:00Z',
        },
      ],
      [
        mediaAPrivate,
        {
          id: mediaAPrivate,
          tenant_id: tenantA,
          storage_key: `assets/${tenantA}/lesson_a.mp4`,
          original_name: 'lesson_a.mp4',
          mime_type: 'video/mp4',
          size_bytes: 2200000,
          access_class: 'course_private',
          validation_status: 'verified',
          created_at: '2026-11-20T09:05:00Z',
        },
      ],
      [
        mediaBPublic,
        {
          id: mediaBPublic,
          tenant_id: tenantB,
          storage_key: `assets/${tenantB}/cover_b.webp`,
          original_name: 'cover_b.webp',
          mime_type: 'image/webp',
          size_bytes: 130000,
          access_class: 'public',
          validation_status: 'verified',
          created_at: '2026-11-20T09:10:00Z',
        },
      ],
    ]),
    posts: new Map([
      [
        postA1,
        {
          id: postA1,
          tenant_id: tenantA,
          title: 'مقاله اول کلینیک آسا',
          slug: 'asa-first-article',
          seo_description: 'خلاصه مقاله کلینیک آسا',
          author_name: 'دکتر سمیعی',
          category: 'اضطراب',
          is_featured: true,
          cover_media_id: mediaAPublic,
          content_blocks: [{ type: 'paragraph', data: { text: 'متن پیش‌فرض مقاله آسا' } }],
          status: 'draft',
          published_at: null,
          created_at: '2026-11-20T10:00:00Z',
          updated_at: '2026-11-20T10:00:00Z',
        },
      ],
      [
        postA2,
        {
          id: postA2,
          tenant_id: tenantA,
          title: 'مقاله منتشرشده کلینیک آسا',
          slug: 'asa-published-article',
          seo_description: 'خلاصه مقاله منتشرشده',
          author_name: 'دکتر سمیعی',
          category: 'خانواده',
          is_featured: false,
          cover_media_id: null,
          content_blocks: [{ type: 'paragraph', data: { text: 'متن منتشرشده' } }],
          status: 'published',
          published_at: '2026-11-21T10:00:00Z',
          created_at: '2026-11-21T09:00:00Z',
          updated_at: '2026-11-21T10:00:00Z',
        },
      ],
      [
        postB1,
        {
          id: postB1,
          tenant_id: tenantB,
          title: 'مقاله اختصاصی کلینیک بهار',
          slug: 'bahar-only-article',
          seo_description: 'خلاصه مقاله بهار',
          author_name: 'دکتر رضوی',
          category: 'فرزندپروری',
          is_featured: false,
          cover_media_id: null,
          content_blocks: [{ type: 'paragraph', data: { text: 'محتوای بهار' } }],
          status: 'published',
          published_at: '2026-11-22T10:00:00Z',
          created_at: '2026-11-22T09:00:00Z',
          updated_at: '2026-11-22T10:00:00Z',
        },
      ],
    ]),
  };

  let createdCounter = 0;
  let uploadCounter = 0;
  let serverUrl = '';

  const server = http.createServer(async (req, res) => {
    const url = new URL(req.url, `http://${req.headers.host}`);
    const pathname = url.pathname;

    if (req.method === 'PUT' && pathname.startsWith('/s3-staging/')) {
      const chunks = [];
      for await (const c of req) chunks.push(c);
      state.putRequests.push({
        pathname,
        contentType: req.headers['content-type'] || '',
        size: Buffer.concat(chunks).length,
      });
      res.setHeader('Access-Control-Allow-Origin', '*');
      res.setHeader('Access-Control-Allow-Methods', 'PUT, OPTIONS');
      res.setHeader('Access-Control-Allow-Headers', 'Content-Type');
      if (state.failPutStatus) {
        res.writeHead(state.failPutStatus);
        res.end('Put failed');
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
      search: url.search,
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

    const validateCover = (coverId) => {
      if (!coverId) return true;
      const asset = state.mediaAssets.get(coverId);
      if (!asset || asset.tenant_id !== activeTenant || asset.access_class !== 'public' || asset.validation_status !== 'verified') {
        return false;
      }
      return true;
    };

    if (pathname === '/v1/admin/media/upload-url' && req.method === 'POST') {
      if (state.role !== 'owner' && state.role !== 'content_manager') {
        return send(403, { code: 'FORBIDDEN', message: 'نقش شما اجازهٔ بارگذاری رسانه را ندارد.' });
      }
      uploadCounter += 1;
      const uploadId = `88880000-0000-0000-0000-00000000000${uploadCounter}`;
      state.uploads.set(uploadId, {
        id: uploadId,
        tenant_id: activeTenant,
        original_name: body.original_name,
        mime_type: body.mime_type,
        size_bytes: body.size_bytes,
        access_class: body.access_class,
        putDone: false,
      });
      return send(201, {
        upload_id: uploadId,
        upload_url: `${serverUrl}/s3-staging/${uploadId}`,
        staging_key: `staging/${activeTenant}/${uploadId}`,
        expires_at: '2026-11-28T12:00:00Z',
      });
    }

    if (pathname === '/v1/admin/media/finalize' && req.method === 'POST') {
      if (state.failFinalizeStatus) {
        const status = state.failFinalizeStatus;
        return send(status, {
          code: status === 409 ? 'FINALIZATION_IN_PROGRESS' : 'MIME_MISMATCH',
          message: status === 409 ? 'نهایی‌سازی در حال انجام است.' : 'نوع فایل با استاندارد مطابقت ندارد.',
        });
      }
      const up = state.uploads.get(body?.upload_id);
      if (!up || up.tenant_id !== activeTenant || !up.putDone) {
        return send(400, { code: 'STAGING_OBJECT_NOT_FOUND', message: 'فایل در فضای موقت یافت نشد.' });
      }
      const assetId = `aaaa0000-0000-0000-0000-00000000000${uploadCounter}`;
      const asset = {
        id: assetId,
        tenant_id: activeTenant,
        storage_key: `assets/${activeTenant}/${assetId}_${up.original_name}`,
        original_name: up.original_name,
        mime_type: up.mime_type,
        size_bytes: up.size_bytes,
        access_class: up.access_class,
        validation_status: 'verified',
        created_at: '2026-11-28T10:00:00Z',
      };
      state.mediaAssets.set(assetId, asset);
      return send(200, asset);
    }

    if (pathname === '/v1/admin/blog' && req.method === 'GET') {
      if (state.failList) {
        return send(503, { code: 'UNAVAILABLE', message: 'سرویس بلاگ موقتاً در دسترس نیست.' });
      }
      if (state.role !== 'owner' && state.role !== 'content_manager') {
        return send(403, { code: 'FORBIDDEN', message: 'دسترسی به مدیریت بلاگ فقط برای مالک و مدیر محتوا مجاز است.' });
      }
      const items = [...state.posts.values()].filter((p) => p.tenant_id === activeTenant);
      return send(200, items);
    }

    if (pathname === '/v1/admin/blog' && req.method === 'POST') {
      if (state.stallActionMs > 0) await delay(state.stallActionMs);
      if (state.role !== 'owner' && state.role !== 'content_manager') {
        return send(403, { code: 'FORBIDDEN', message: 'نقش شما اجازهٔ ثبت مقاله را ندارد.' });
      }
      if (!validateCover(body?.cover_media_id)) {
        return send(400, {
          code: 'INVALID_COVER',
          message: 'تصویر شاخص باید تصویر عمومی تأییدشدهٔ همین کلینیک باشد.',
        });
      }
      const duplicate = [...state.posts.values()].find(
        (p) => p.tenant_id === activeTenant && p.slug === body?.slug
      );
      if (duplicate) {
        return send(409, { code: 'DUPLICATE_SLUG', message: 'این نامک قبلاً ثبت شده است.' });
      }
      createdCounter += 1;
      const id = `bbbb0000-0000-0000-0000-00000000000${createdCounter}`;
      const status = body?.status === 'published' ? 'published' : 'draft';
      const post = {
        id,
        tenant_id: activeTenant,
        title: body.title,
        slug: body.slug,
        seo_description: body.seo_description || '',
        author_name: body.author_name || '',
        category: body.category || '',
        is_featured: Boolean(body.is_featured),
        cover_media_id: body.cover_media_id || null,
        content_blocks: body.content_blocks || [],
        status,
        published_at: status === 'published' ? '2026-11-28T10:05:00Z' : null,
        created_at: '2026-11-28T10:00:00Z',
        updated_at: '2026-11-28T10:00:00Z',
      };
      state.posts.set(id, post);
      return send(201, post);
    }

    const actionMatch = pathname.match(/^\/v1\/admin\/blog\/([^/]+)\/(publish|unpublish)$/);
    if (actionMatch && req.method === 'POST') {
      if (state.stallActionMs > 0) await delay(state.stallActionMs);
      if (state.role !== 'owner' && state.role !== 'content_manager') {
        return send(403, { code: 'FORBIDDEN', message: 'نقش شما اجازهٔ تغییر وضعیت انتشار را ندارد.' });
      }
      const [, pId, action] = actionMatch;
      const post = state.posts.get(pId);
      if (!post || post.tenant_id !== activeTenant) {
        return send(404, { code: 'NOT_FOUND', message: 'مقاله یافت نشد.' });
      }
      if (action === 'publish') {
        if (!validateCover(post.cover_media_id)) {
          return send(400, { code: 'INVALID_COVER', message: 'تصویر شاخص مقاله معتبر نیست.' });
        }
        post.status = 'published';
        post.published_at = '2026-11-28T10:10:00Z';
      } else {
        post.status = 'draft';
        post.published_at = null;
      }
      return send(200, post);
    }

    const detailMatch = pathname.match(/^\/v1\/admin\/blog\/([^/]+)$/);
    if (detailMatch) {
      const pId = detailMatch[1];
      const post = state.posts.get(pId);
      if (!post || post.tenant_id !== activeTenant) {
        return send(404, { code: 'NOT_FOUND', message: 'مقاله یافت نشد.' });
      }
      if (req.method === 'GET') {
        return send(200, post);
      }
      if (req.method === 'PUT') {
        if (state.stallActionMs > 0) await delay(state.stallActionMs);
        if (state.role !== 'owner' && state.role !== 'content_manager') {
          return send(403, { code: 'FORBIDDEN', message: 'نقش شما اجازهٔ ویرایش مقاله را ندارد.' });
        }
        if (!validateCover(body?.cover_media_id)) {
          return send(400, {
            code: 'INVALID_COVER',
            message: 'تصویر شاخص باید تصویر عمومی تأییدشدهٔ همین کلینیک باشد.',
          });
        }
        Object.assign(post, {
          title: body.title || post.title,
          slug: body.slug || post.slug,
          seo_description: body.seo_description ?? post.seo_description,
          author_name: body.author_name ?? post.author_name,
          category: body.category ?? post.category,
          is_featured: body.is_featured !== undefined ? Boolean(body.is_featured) : post.is_featured,
          cover_media_id: body.cover_media_id === '' ? null : (body.cover_media_id ?? post.cover_media_id),
          content_blocks: body.content_blocks ?? post.content_blocks,
          updated_at: '2026-11-28T10:15:00Z',
        });
        return send(200, post);
      }
      if (req.method === 'DELETE') {
        if (state.stallActionMs > 0) await delay(state.stallActionMs);
        if (state.role !== 'owner' && state.role !== 'content_manager') {
          return send(403, { code: 'FORBIDDEN', message: 'نقش شما اجازهٔ حذف مقاله را ندارد.' });
        }
        state.posts.delete(pId);
        return send(200, { message: 'مقاله با موفقیت حذف گردید.' });
      }
    }

    return send(404, { code: 'NOT_FOUND', message: 'مسیر یافت نشد.' });
  });

  return {
    tenantA,
    tenantB,
    postA1,
    postA2,
    postB1,
    mediaAPublic,
    mediaAPrivate,
    mediaBPublic,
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

test('P5-T03 (Blog SSR): routes use verified clinic context, isolate tenants, and fail closed without sample fallbacks', async () => {
  const fixture = createBlogFixtures();
  const apiUrl = await fixture.listen();
  const admin = await startAdminServer(apiUrl);

  try {
    // 1. Unauthenticated redirects to /login
    const unauth = await fetch(`${admin.baseUrl}/blog`, { redirect: 'manual' });
    assert.equal(unauth.status, 302);
    assert.equal(unauth.headers.get('location'), '/login');

    // 2. Clinic A sees only Clinic A posts and never demo fallback posts
    const listA = await fetch(`${admin.baseUrl}/blog`, {
      headers: { Cookie: `session_token=valid-token; tenant_id=${fixture.tenantA}` },
    });
    assert.equal(listA.status, 200);
    assert.ok((listA.headers.get('cache-control') || '').includes('no-store'));
    const htmlA = await listA.text();
    assert.match(htmlA, /مقاله اول کلینیک آسا/);
    assert.match(htmlA, /مقاله منتشرشده کلینیک آسا/);
    assert.doesNotMatch(htmlA, /مقاله اختصاصی کلینیک بهار/);
    assert.doesNotMatch(htmlA, /نقش خودآگاهی و تنظیم هیجان/);
    assert.doesNotMatch(htmlA, /\/v1\/admin\/blog/);

    // 3. Clinic B sees only Clinic B post
    const listB = await fetch(`${admin.baseUrl}/blog`, {
      headers: { Cookie: `session_token=valid-token; tenant_id=${fixture.tenantB}` },
    });
    assert.equal(listB.status, 200);
    const htmlB = await listB.text();
    assert.match(htmlB, /مقاله اختصاصی کلینیک بهار/);
    assert.doesNotMatch(htmlB, /مقاله اول کلینیک آسا/);

    // 4. Cross-clinic edit returns 404
    const crossEdit = await fetch(`${admin.baseUrl}/blog/${fixture.postB1}`, {
      headers: { Cookie: `session_token=valid-token; tenant_id=${fixture.tenantA}` },
    });
    assert.equal(crossEdit.status, 404);

    // 5. Upstream failure returns 503 without sample posts
    fixture.state.failList = true;
    const failList = await fetch(`${admin.baseUrl}/blog`, {
      headers: { Cookie: `session_token=valid-token; tenant_id=${fixture.tenantA}` },
    });
    assert.equal(failList.status, 503);
    const failHtml = await failList.text();
    assert.match(failHtml, /id="blog-unavailable"/);
    assert.doesNotMatch(failHtml, /نقش خودآگاهی و تنظیم هیجان/);
    fixture.state.failList = false;

    // 6. /blog/new returns no-store and no direct /v1/admin calls
    const newPage = await fetch(`${admin.baseUrl}/blog/new`, {
      headers: { Cookie: `session_token=valid-token; tenant_id=${fixture.tenantA}` },
    });
    assert.equal(newPage.status, 200);
    assert.ok((newPage.headers.get('cache-control') || '').includes('no-store'));
    assert.doesNotMatch(await newPage.text(), /\/v1\/admin\/blog|\/v1\/admin\/media/);
  } finally {
    await admin.close();
    await fixture.close();
  }
});

test('P5-T03 (Blog BFF): /api/admin/blog/* enforces CSRF, clinic isolation, illegal cover rejection, and timeouts', async () => {
  const fixture = createBlogFixtures();
  const apiUrl = await fixture.listen();
  const admin = await startAdminServer(apiUrl);

  try {
    // Unauthenticated
    const unauth = await fetch(`${admin.baseUrl}/api/admin/blog`);
    assert.equal(unauth.status, 401);

    // Cross-origin CSRF blocked
    const csrf = await fetch(`${admin.baseUrl}/api/admin/blog`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        Cookie: 'session_token=valid-token',
        Origin: 'https://evil.example',
        'Sec-Fetch-Site': 'cross-site',
      },
      body: JSON.stringify({ title: 'X', slug: 'x', seo_description: '', content_blocks: [] }),
    });
    assert.equal(csrf.status, 403);

    // Illegal cross-clinic cover_media_id returns 400 INVALID_COVER
    const badCover = await fetch(`${admin.baseUrl}/api/admin/blog`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        Cookie: `session_token=valid-token; tenant_id=${fixture.tenantA}`,
        Origin: admin.baseUrl,
      },
      body: JSON.stringify({
        title: 'مقاله با کاور نامعتبر',
        slug: 'bad-cover-post',
        seo_description: 'تست',
        cover_media_id: fixture.mediaBPublic,
        content_blocks: [{ type: 'paragraph', data: { text: 'متن' } }],
      }),
    });
    assert.equal(badCover.status, 400);
    assert.equal((await badCover.json()).code, 'INVALID_COVER');

    // Cross-clinic delete rejected with 404
    const crossDel = await fetch(`${admin.baseUrl}/api/admin/blog/${fixture.postB1}`, {
      method: 'DELETE',
      headers: {
        'Content-Type': 'application/json',
        Cookie: `session_token=valid-token; tenant_id=${fixture.tenantA}`,
        Origin: admin.baseUrl,
      },
    });
    assert.equal(crossDel.status, 404);

    // Timeout maps to 504
    fixture.state.stallActionMs = 3500;
    const timeoutRes = await fetch(`${admin.baseUrl}/api/admin/blog/${fixture.postA1}/publish`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        Cookie: `session_token=valid-token; tenant_id=${fixture.tenantA}`,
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

test('P5-T03 (Blog Browser): create draft, failed upload guard, illegal cover retention, edit, publish, unpublish, delete', { skip: !CHROME_BIN }, async () => {
  const fixture = createBlogFixtures();
  const apiUrl = await fixture.listen();
  const admin = await startAdminServer(apiUrl);
  const profileDir = await mkdtemp(join(tmpdir(), 'psy-p5-t03-blog-'));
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

    // 1. On /blog/new: failed S3 PUT in an image block must not call finalize or attach media_id
    await goto(`${admin.baseUrl}/blog/new`);
    await evalJs(`(() => {
      document.getElementById('post-title').value = 'مقاله آزمایشی جدید';
      document.getElementById('post-slug').value = 'new-browser-post';
      document.getElementById('post-seo').value = 'خلاصه تست';
      document.querySelector('.block-input-text').value = 'پاراگراف اول مقاله جدید';
      document.querySelector('.block-input-text').dispatchEvent(new Event('input'));
      document.querySelector('.btn-add-block[data-type="image"]').click();
    })()`);

    fixture.state.failPutStatus = 403;
    await evalJs(`(() => {
      const picker = document.querySelector('.block-file-picker');
      const dt = new DataTransfer();
      dt.items.add(new File(['bad-img'], 'broken.webp', { type: 'image/webp' }));
      picker.files = dt.files;
      picker.dispatchEvent(new Event('change'));
    })()`);
    await delay(400);
    const failedUploadStatus = await evalJs('document.querySelector(".upload-status")?.textContent || ""');
    assert.match(failedUploadStatus, /403|خطا/);
    assert.equal(
      fixture.state.requests.filter((r) => r.pathname === '/v1/admin/media/finalize').length,
      0,
      'Must not finalize after failed PUT'
    );
    fixture.state.failPutStatus = 0;

    // Upload succeeds now on that image block
    await evalJs(`(() => {
      const picker = document.querySelector('.block-file-picker');
      const dt = new DataTransfer();
      dt.items.add(new File(['good-img'], 'good.webp', { type: 'image/webp' }));
      picker.files = dt.files;
      picker.dispatchEvent(new Event('change'));
    })()`);
    for (let i = 0; i < 30; i++) {
      if ((await evalJs('document.querySelector(".upload-status")?.textContent || ""')).includes('good.webp')) break;
      await delay(100);
    }
    assert.match(await evalJs('document.querySelector(".upload-status")?.textContent || ""'), /good\.webp/);

    // Illegal cover_media_id fails 400 and preserves title & blocks
    await evalJs(`(() => {
      document.getElementById('blog-cover-media').value = '${fixture.mediaAPrivate}';
      document.getElementById('btn-save-draft').click();
    })()`);
    await delay(300);
    const coverErr = await evalJs('document.getElementById("blog-form-error")?.textContent || ""');
    assert.match(coverErr, /تصویر شاخص/);
    assert.equal(await evalJs('document.getElementById("post-title").value'), 'مقاله آزمایشی جدید');
    assert.equal(await evalJs('document.querySelector(".block-input-text").value'), 'پاراگراف اول مقاله جدید');

    // Clear illegal cover -> save draft succeeds and redirects to /blog
    await evalJs(`(() => {
      document.getElementById('blog-cover-media').value = '${fixture.mediaAPublic}';
      const btn = document.getElementById('btn-save-draft');
      btn.click();
      btn.click();
    })()`);
    for (let i = 0; i < 40; i++) {
      if ((await evalJs('window.location.pathname')) === '/blog') break;
      await delay(100);
    }
    assert.equal(await evalJs('window.location.pathname'), '/blog');
    assert.match(await evalJs('document.body.innerText'), /مقاله آزمایشی جدید/);

    const createdPost = [...fixture.state.posts.values()].find((p) => p.slug === 'new-browser-post');
    assert.ok(createdPost, 'Created draft must persist in API fixture');
    assert.equal(createdPost.status, 'draft');

    // 2. Edit, publish, unpublish, and delete from /blog/[id]
    await goto(`${admin.baseUrl}/blog/${createdPost.id}`);
    assert.equal(await evalJs('document.getElementById("post-title").value'), 'مقاله آزمایشی جدید');
    await evalJs(`(() => {
      document.getElementById('post-title').value = 'مقاله ویرایش‌شده آسا';
      document.getElementById('btn-save-changes').click();
    })()`);
    for (let i = 0; i < 40; i++) {
      const msg = await evalJs('document.getElementById("blog-action-msg")?.textContent || ""');
      if (msg.includes('ذخیره')) break;
      await delay(100);
    }
    assert.equal(fixture.state.posts.get(createdPost.id).title, 'مقاله ویرایش‌شده آسا');

    // Publish
    await evalJs('document.getElementById("btn-publish").click()');
    for (let i = 0; i < 40; i++) {
      if (await evalJs('Boolean(document.getElementById("btn-unpublish"))')) break;
      await delay(100);
    }
    assert.equal(fixture.state.posts.get(createdPost.id).status, 'published');

    // Unpublish
    await evalJs('document.getElementById("btn-unpublish").click()');
    for (let i = 0; i < 40; i++) {
      if (await evalJs('Boolean(document.getElementById("btn-publish"))')) break;
      await delay(100);
    }
    assert.equal(fixture.state.posts.get(createdPost.id).status, 'draft');

    // Delete -> redirects to /blog and post is gone
    await evalJs('document.getElementById("btn-delete").click()');
    for (let i = 0; i < 40; i++) {
      if ((await evalJs('window.location.pathname')) === '/blog') break;
      await delay(100);
    }
    assert.equal(fixture.state.posts.has(createdPost.id), false);
    assert.doesNotMatch(await evalJs('document.body.innerText'), /مقاله ویرایش‌شده آسا/);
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
