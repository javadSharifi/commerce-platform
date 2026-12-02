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

function createCourseFixtures() {
  const tenantA = '11111111-1111-1111-1111-111111111111';
  const tenantB = '22222222-2222-2222-2222-222222222222';
  const courseA1 = 'c0000001-0000-0000-0000-000000000001';
  const courseAArchived = 'c0000001-0000-0000-0000-000000000002';
  const courseB1 = 'c0000002-0000-0000-0000-000000000001';

  const mediaAPublic = '10000001-0000-0000-0000-000000000001';
  const mediaAPrivate = '10000001-0000-0000-0000-000000000002';
  const mediaAPending = '10000001-0000-0000-0000-000000000003';
  const mediaBPrivate = '20000002-0000-0000-0000-000000000001';

  const state = {
    role: 'owner',
    failCourses: false,
    stallActionMs: 0,
    requests: [],
    courses: new Map([
      [
        courseA1,
        {
          id: courseA1,
          tenant_id: tenantA,
          title: 'دوره تنظیم هیجان آسا',
          slug: 'asa-emotion',
          topic: 'تنظیم هیجان',
          description: 'توضیح دوره کلینیک آسا',
          instructor_name: 'دکتر سمیعی',
          price_rials: 12000000,
          status: 'draft',
          lessons_count: 1,
          published_at: null,
          created_at: '2026-11-20T10:00:00Z',
          updated_at: '2026-11-20T10:00:00Z',
        },
      ],
      [
        courseAArchived,
        {
          id: courseAArchived,
          tenant_id: tenantA,
          title: 'دوره بایگانی‌شده کلینیک آسا',
          slug: 'asa-archived',
          topic: 'خانواده',
          description: 'توضیح دوره بایگانی',
          instructor_name: 'دکتر سمیعی',
          price_rials: 9000000,
          status: 'archived',
          lessons_count: 2,
          published_at: '2026-10-01T10:00:00Z',
          created_at: '2026-09-25T10:00:00Z',
          updated_at: '2026-11-01T10:00:00Z',
        },
      ],
      [
        courseB1,
        {
          id: courseB1,
          tenant_id: tenantB,
          title: 'دوره فرزندپروری بهار',
          slug: 'bahar-parenting',
          topic: 'فرزندپروری',
          description: 'توضیح دوره کلینیک بهار',
          instructor_name: 'دکتر رضوی',
          price_rials: 8000000,
          status: 'published',
          lessons_count: 3,
          published_at: '2026-11-15T10:00:00Z',
          created_at: '2026-11-10T10:00:00Z',
          updated_at: '2026-11-15T10:00:00Z',
        },
      ],
    ]),
    lessons: new Map([
      [
        courseA1,
        [
          {
            id: 'l0000001-0000-0000-0000-000000000001',
            course_id: courseA1,
            title: 'جلسه اول آسا',
            description: 'معرفی دوره',
            display_order: 1,
            media_asset_id: mediaAPrivate,
            duration_seconds: 900,
            is_free_preview: true,
            created_at: '2026-11-20T10:30:00Z',
            updated_at: '2026-11-20T10:30:00Z',
          },
        ],
      ],
      [courseAArchived, []],
      [courseB1, []],
    ]),
    mediaAssets: new Map([
      [
        mediaAPublic,
        {
          id: mediaAPublic,
          tenant_id: tenantA,
          storage_key: `assets/${tenantA}/public.mp4`,
          original_name: 'public_promo.mp4',
          mime_type: 'video/mp4',
          size_bytes: 1024000,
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
          storage_key: `assets/${tenantA}/private.mp4`,
          original_name: 'private_lesson_1.mp4',
          mime_type: 'video/mp4',
          size_bytes: 2048000,
          access_class: 'course_private',
          validation_status: 'verified',
          created_at: '2026-11-20T09:05:00Z',
        },
      ],
      [
        mediaAPending,
        {
          id: mediaAPending,
          tenant_id: tenantA,
          storage_key: `assets/${tenantA}/pending.mp4`,
          original_name: 'pending_lesson.mp4',
          mime_type: 'video/mp4',
          size_bytes: 2048000,
          access_class: 'course_private',
          validation_status: 'pending',
          created_at: '2026-11-20T09:10:00Z',
        },
      ],
      [
        mediaBPrivate,
        {
          id: mediaBPrivate,
          tenant_id: tenantB,
          storage_key: `assets/${tenantB}/private_b.mp4`,
          original_name: 'bahar_lesson.mp4',
          mime_type: 'video/mp4',
          size_bytes: 3048000,
          access_class: 'course_private',
          validation_status: 'verified',
          created_at: '2026-11-20T09:15:00Z',
        },
      ],
    ]),
  };

  let createdCounter = 0;
  let lessonCounter = 0;

  const server = http.createServer(async (req, res) => {
    const url = new URL(req.url, `http://${req.headers.host}`);
    const pathname = url.pathname;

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

    if (pathname === '/v1/admin/media' && req.method === 'GET') {
      if (state.role !== 'owner' && state.role !== 'content_manager') {
        return send(403, { code: 'FORBIDDEN', message: 'دسترسی به رسانه فقط برای مالک و مدیر محتوا است.' });
      }
      const items = [...state.mediaAssets.values()].filter((m) => m.tenant_id === activeTenant);
      return send(200, {
        items,
        quota_used_bytes: items.reduce((s, x) => s + x.size_bytes, 0),
        quota_total_bytes: 10737418240,
      });
    }

    if (pathname === '/v1/admin/courses' && req.method === 'GET') {
      if (state.failCourses) {
        return send(503, { code: 'UNAVAILABLE', message: 'سرویس دوره‌ها موقتاً در دسترس نیست.' });
      }
      const statusFilter = url.searchParams.get('status');
      const items = [...state.courses.values()]
        .filter((c) => c.tenant_id === activeTenant)
        .filter((c) => !statusFilter || c.status === statusFilter);
      return send(200, items);
    }

    if (pathname === '/v1/admin/courses' && req.method === 'POST') {
      if (state.stallActionMs > 0) await delay(state.stallActionMs);
      if (state.role !== 'owner' && state.role !== 'content_manager') {
        return send(403, { code: 'FORBIDDEN', message: 'نقش شما اجازهٔ ایجاد دوره را ندارد.' });
      }
      if (!body?.title || String(body.title).trim() === '') {
        return send(400, { code: 'CREATE_FAILED', message: 'عنوان دوره الزامی است.' });
      }
      createdCounter += 1;
      const id = `cccccccc-0000-0000-0000-00000000000${createdCounter}`;
      const course = {
        id,
        tenant_id: activeTenant,
        title: body.title,
        slug: body.slug || `course-${createdCounter}`,
        topic: body.topic || '',
        description: body.description || '',
        instructor_name: body.instructor_name || '',
        price_rials: body.price_rials ?? 0,
        status: 'draft',
        lessons_count: 0,
        published_at: null,
        created_at: '2026-11-28T10:00:00Z',
        updated_at: '2026-11-28T10:00:00Z',
      };
      state.courses.set(id, course);
      state.lessons.set(id, []);
      return send(201, course);
    }

    const lessonItemMatch = pathname.match(/^\/v1\/admin\/courses\/([^/]+)\/lessons\/([^/]+)$/);
    if (lessonItemMatch) {
      if (state.stallActionMs > 0) await delay(state.stallActionMs);
      const [, cId, lId] = lessonItemMatch;
      const course = state.courses.get(cId);
      if (!course || course.tenant_id !== activeTenant) {
        return send(404, { code: 'COURSE_NOT_FOUND', message: 'دوره آموزشی یافت نشد.' });
      }
      const list = state.lessons.get(cId) || [];
      const idx = list.findIndex((l) => l.id === lId);
      if (req.method === 'DELETE') {
        if (state.role !== 'owner' && state.role !== 'content_manager') {
          return send(403, { code: 'FORBIDDEN', message: 'نقش شما اجازهٔ حذف جلسه را ندارد.' });
        }
        if (idx >= 0) {
          list.splice(idx, 1);
          course.lessons_count = list.length;
        }
        return send(200, { message: 'جلسه آموزشی با موفقیت حذف شد.' });
      }
    }

    const lessonsListMatch = pathname.match(/^\/v1\/admin\/courses\/([^/]+)\/lessons$/);
    if (lessonsListMatch) {
      const cId = lessonsListMatch[1];
      const course = state.courses.get(cId);
      if (!course || course.tenant_id !== activeTenant) {
        return send(404, { code: 'COURSE_NOT_FOUND', message: 'دوره آموزشی یافت نشد.' });
      }
      if (req.method === 'GET') {
        return send(200, state.lessons.get(cId) || []);
      }
      if (req.method === 'POST') {
        if (state.stallActionMs > 0) await delay(state.stallActionMs);
        if (state.role !== 'owner' && state.role !== 'content_manager') {
          return send(403, { code: 'FORBIDDEN', message: 'نقش شما اجازهٔ افزودن جلسه را ندارد.' });
        }
        const asset = state.mediaAssets.get(body?.media_asset_id);
        if (!asset || asset.tenant_id !== activeTenant) {
          return send(403, {
            code: 'CROSS_TENANT_FORBIDDEN',
            message: 'پیوند به فایل رسانه متعلق به کلینیک دیگر یا ناموجود غیرمجاز است.',
          });
        }
        if (asset.access_class !== 'course_private') {
          return send(400, {
            code: 'DISALLOWED_MEDIA_ACCESS_CLASS',
            message: 'فقط فایل‌های با کلاس دسترسی خصوصی دوره (course_private) مجاز به پیوند هستند.',
          });
        }
        if (asset.validation_status !== 'verified') {
          return send(400, {
            code: 'MEDIA_NOT_VERIFIED',
            message: 'فایل رسانه انتخاب‌شده هنوز تایید نهایی نشده است.',
          });
        }
        lessonCounter += 1;
        const lesson = {
          id: `dddddddd-0000-0000-0000-00000000000${lessonCounter}`,
          course_id: cId,
          title: body.title,
          description: body.description || '',
          display_order: body.display_order || 1,
          media_asset_id: body.media_asset_id,
          duration_seconds: body.duration_seconds || 0,
          is_free_preview: Boolean(body.is_free_preview),
          created_at: '2026-11-28T10:00:00Z',
          updated_at: '2026-11-28T10:00:00Z',
        };
        const list = state.lessons.get(cId) || [];
        list.push(lesson);
        state.lessons.set(cId, list);
        course.lessons_count = list.length;
        return send(201, lesson);
      }
    }

    const courseActionMatch = pathname.match(/^\/v1\/admin\/courses\/([^/]+)\/(publish|archive)$/);
    if (courseActionMatch && req.method === 'POST') {
      if (state.stallActionMs > 0) await delay(state.stallActionMs);
      if (state.role !== 'owner' && state.role !== 'content_manager') {
        return send(403, { code: 'FORBIDDEN', message: 'نقش شما اجازهٔ تغییر وضعیت دوره را ندارد.' });
      }
      const [, cId, action] = courseActionMatch;
      const course = state.courses.get(cId);
      if (!course || course.tenant_id !== activeTenant) {
        return send(404, { code: 'COURSE_NOT_FOUND', message: 'دوره آموزشی یافت نشد.' });
      }
      if (action === 'publish') {
        if (course.status === 'archived') {
          return send(400, { code: 'COURSE_ARCHIVED', message: 'دوره بایگانی شده است و امکان انتشار مجدد ندارد.' });
        }
        const lessons = state.lessons.get(cId) || [];
        if (lessons.length === 0) {
          return send(400, { code: 'CANNOT_PUBLISH_EMPTY', message: 'حداقل یک جلسه آموزشی برای انتشار دوره الزامی است.' });
        }
        course.status = 'published';
        course.published_at = '2026-11-28T10:05:00Z';
        return send(200, course);
      }
      if (action === 'archive') {
        course.status = 'archived';
        return send(200, course);
      }
    }

    const courseDetailMatch = pathname.match(/^\/v1\/admin\/courses\/([^/]+)$/);
    if (courseDetailMatch) {
      const cId = courseDetailMatch[1];
      const course = state.courses.get(cId);
      if (!course || course.tenant_id !== activeTenant) {
        return send(404, { code: 'COURSE_NOT_FOUND', message: 'دوره آموزشی یافت نشد.' });
      }
      if (req.method === 'GET') {
        if (state.failCourses) {
          return send(503, { code: 'UNAVAILABLE', message: 'اطلاعات دوره موقتاً در دسترس نیست.' });
        }
        return send(200, course);
      }
      if (req.method === 'PUT') {
        if (state.stallActionMs > 0) await delay(state.stallActionMs);
        if (state.role !== 'owner' && state.role !== 'content_manager') {
          return send(403, { code: 'FORBIDDEN', message: 'نقش شما اجازهٔ ویرایش دوره را ندارد.' });
        }
        if (body.price_rials !== undefined && body.price_rials < 0) {
          return send(400, { code: 'INVALID_PRICE', message: 'مبلغ دوره نمی‌تواند منفی باشد.' });
        }
        Object.assign(course, {
          title: body.title || course.title,
          slug: body.slug || course.slug,
          instructor_name: body.instructor_name ?? course.instructor_name,
          topic: body.topic !== undefined ? body.topic : course.topic,
          description: body.description ?? course.description,
          price_rials: body.price_rials ?? course.price_rials,
          updated_at: '2026-11-28T10:10:00Z',
        });
        return send(200, course);
      }
    }

    return send(404, { code: 'NOT_FOUND', message: 'مسیر یافت نشد.' });
  });

  return {
    tenantA,
    tenantB,
    courseA1,
    courseAArchived,
    courseB1,
    mediaAPublic,
    mediaAPrivate,
    mediaAPending,
    mediaBPrivate,
    state,
    listen: async () => {
      server.listen(0, '127.0.0.1');
      await once(server, 'listening');
      return `http://127.0.0.1:${server.address().port}`;
    },
    close: () => new Promise((r) => server.close(r)),
  };
}

test('P5-T05 (Courses SSR): routes use verified clinic context, preserve archived listing, and fail closed without sample fallbacks', async () => {
  const fixture = createCourseFixtures();
  const apiUrl = await fixture.listen();
  const admin = await startAdminServer(apiUrl);

  try {
    // 1. Unauthenticated redirects to /login
    const unauth = await fetch(`${admin.baseUrl}/courses`, { redirect: 'manual' });
    assert.equal(unauth.status, 302);
    assert.equal(unauth.headers.get('location'), '/login');

    // 2. Clinic A list shows real Clinic A courses (and zero demo fallback)
    const listA = await fetch(`${admin.baseUrl}/courses`, {
      headers: { Cookie: `session_token=valid-token; tenant_id=${fixture.tenantA}` },
    });
    assert.equal(listA.status, 200);
    assert.ok((listA.headers.get('cache-control') || '').includes('no-store'));
    const htmlA = await listA.text();
    assert.match(htmlA, /دوره تنظیم هیجان آسا/);
    assert.match(htmlA, /دوره بایگانی‌شده کلینیک آسا/);
    assert.doesNotMatch(htmlA, /دوره فرزندپروری بهار/);
    assert.doesNotMatch(htmlA, /مدیریت جامع اضطراب و نشخوار فکری/);
    assert.doesNotMatch(htmlA, /\/v1\/admin\/courses/);

    // 3. Archived filter passes status=archived and preserves archived listing
    const archivedA = await fetch(`${admin.baseUrl}/courses?status=archived`, {
      headers: { Cookie: `session_token=valid-token; tenant_id=${fixture.tenantA}` },
    });
    assert.equal(archivedA.status, 200);
    const archivedHtml = await archivedA.text();
    assert.match(archivedHtml, /دوره بایگانی‌شده کلینیک آسا/);
    assert.doesNotMatch(archivedHtml, /دوره تنظیم هیجان آسا/);

    // 4. Clinic B list shows Clinic B only
    const listB = await fetch(`${admin.baseUrl}/courses`, {
      headers: { Cookie: `session_token=valid-token; tenant_id=${fixture.tenantB}` },
    });
    assert.equal(listB.status, 200);
    const htmlB = await listB.text();
    assert.match(htmlB, /دوره فرزندپروری بهار/);
    assert.doesNotMatch(htmlB, /دوره تنظیم هیجان آسا/);

    // 5. Cross-clinic course edit/lessons returns 404 without fallback
    const crossEdit = await fetch(`${admin.baseUrl}/courses/${fixture.courseB1}/edit`, {
      headers: { Cookie: `session_token=valid-token; tenant_id=${fixture.tenantA}` },
    });
    assert.equal(crossEdit.status, 404);
    assert.doesNotMatch(await crossEdit.text(), /دکتر مریم علوی/);

    const crossLessons = await fetch(`${admin.baseUrl}/courses/${fixture.courseB1}/lessons`, {
      headers: { Cookie: `session_token=valid-token; tenant_id=${fixture.tenantA}` },
    });
    assert.equal(crossLessons.status, 404);
    assert.doesNotMatch(await crossLessons.text(), /فیزیولوژی اضطراب/);

    // 6. Receptionist role can view lessons page even though /v1/admin/media returns 403
    fixture.state.role = 'receptionist';
    const recLessons = await fetch(`${admin.baseUrl}/courses/${fixture.courseA1}/lessons`, {
      headers: { Cookie: `session_token=valid-token; tenant_id=${fixture.tenantA}` },
    });
    assert.equal(recLessons.status, 200);
    assert.match(await recLessons.text(), /جلسه اول آسا/);
    fixture.state.role = 'owner';

    // 7. Upstream outage fails closed with 503
    fixture.state.failCourses = true;
    const failList = await fetch(`${admin.baseUrl}/courses`, {
      headers: { Cookie: `session_token=valid-token; tenant_id=${fixture.tenantA}` },
    });
    assert.equal(failList.status, 503);
    assert.match(await failList.text(), /id="courses-unavailable"/);
    fixture.state.failCourses = false;
  } finally {
    await admin.close();
    await fixture.close();
  }
});

test('P5-T05 (Courses BFF): /api/admin/courses/* enforces CSRF, clinic isolation, and lesson media validation', async () => {
  const fixture = createCourseFixtures();
  const apiUrl = await fixture.listen();
  const admin = await startAdminServer(apiUrl);

  try {
    // 1. CSRF cross-origin blocked
    const csrfRes = await fetch(`${admin.baseUrl}/api/admin/courses`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        Cookie: 'session_token=valid-token',
        Origin: 'https://evil.example',
        'Sec-Fetch-Site': 'cross-site',
      },
      body: JSON.stringify({ title: 'X', slug: 'x', instructor_name: 'Y', price_rials: 0 }),
    });
    assert.equal(csrfRes.status, 403);

    // 2. Attaching public media to a course lesson fails 400 DISALLOWED_MEDIA_ACCESS_CLASS
    const pubLesson = await fetch(`${admin.baseUrl}/api/admin/courses/${fixture.courseA1}/lessons`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        Cookie: `session_token=valid-token; tenant_id=${fixture.tenantA}`,
        Origin: admin.baseUrl,
      },
      body: JSON.stringify({
        title: 'درس غیرمجاز عمومی',
        display_order: 2,
        duration_seconds: 600,
        media_asset_id: fixture.mediaAPublic,
        is_free_preview: false,
      }),
    });
    assert.equal(pubLesson.status, 400);
    assert.equal((await pubLesson.json()).code, 'DISALLOWED_MEDIA_ACCESS_CLASS');

    // 3. Attaching Clinic B media in Clinic A fails 403 CROSS_TENANT_FORBIDDEN
    const crossMedia = await fetch(`${admin.baseUrl}/api/admin/courses/${fixture.courseA1}/lessons`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        Cookie: `session_token=valid-token; tenant_id=${fixture.tenantA}`,
        Origin: admin.baseUrl,
      },
      body: JSON.stringify({
        title: 'درس رسانه بیگانه',
        display_order: 2,
        duration_seconds: 600,
        media_asset_id: fixture.mediaBPrivate,
        is_free_preview: false,
      }),
    });
    assert.equal(crossMedia.status, 403);
    assert.equal((await crossMedia.json()).code, 'CROSS_TENANT_FORBIDDEN');

    // 4. Attaching pending media fails 400 MEDIA_NOT_VERIFIED
    const pendingMedia = await fetch(`${admin.baseUrl}/api/admin/courses/${fixture.courseA1}/lessons`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        Cookie: `session_token=valid-token; tenant_id=${fixture.tenantA}`,
        Origin: admin.baseUrl,
      },
      body: JSON.stringify({
        title: 'درس در انتظار تایید',
        display_order: 2,
        duration_seconds: 600,
        media_asset_id: fixture.mediaAPending,
        is_free_preview: false,
      }),
    });
    assert.equal(pendingMedia.status, 400);
    assert.equal((await pendingMedia.json()).code, 'MEDIA_NOT_VERIFIED');

    // 5. Updating Clinic B course from Clinic A session fails 404
    const crossUpdate = await fetch(`${admin.baseUrl}/api/admin/courses/${fixture.courseB1}`, {
      method: 'PUT',
      headers: {
        'Content-Type': 'application/json',
        Cookie: `session_token=valid-token; tenant_id=${fixture.tenantA}`,
        Origin: admin.baseUrl,
      },
      body: JSON.stringify({ title: 'هک' }),
    });
    assert.equal(crossUpdate.status, 404);

    // 6. Timeout maps to 504
    fixture.state.stallActionMs = 3500;
    const timeoutRes = await fetch(`${admin.baseUrl}/api/admin/courses/${fixture.courseA1}/publish`, {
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

test('P5-T05 (Courses Browser): create, update, publish/archive, lesson media attach and error input preservation', { skip: !CHROME_BIN }, async () => {
  const fixture = createCourseFixtures();
  const apiUrl = await fixture.listen();
  const admin = await startAdminServer(apiUrl);
  const profileDir = await mkdtemp(join(tmpdir(), 'psy-p5-t05-courses-'));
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

    // 1. Create course on /courses/new: forbidden preserves inputs, owner double-click creates once and navigates to lessons
    fixture.state.role = 'receptionist';
    await goto(`${admin.baseUrl}/courses/new`);
    await evalJs(`(() => {
      document.getElementById('title').value = 'دوره جدید آزمایشی';
      document.getElementById('slug').value = 'new-test-course';
      document.getElementById('instructor_name').value = 'دکتر امیری';
      document.getElementById('topic').value = 'اضطراب';
      document.getElementById('price_tomans').value = '500000';
      document.getElementById('description').value = 'توضیح تست';
      document.getElementById('submit-btn').click();
    })()`);
    await delay(300);
    const createErr = await evalJs('document.getElementById("form-error")?.textContent || ""');
    assert.match(createErr, /اجازهٔ ایجاد دوره/);
    assert.equal(await evalJs('document.getElementById("title").value'), 'دوره جدید آزمایشی');

    fixture.state.role = 'owner';
    const postsBefore = fixture.state.requests.filter((r) => r.method === 'POST' && r.pathname === '/v1/admin/courses').length;
    await evalJs(`(() => {
      const btn = document.getElementById('submit-btn');
      btn.click();
      btn.click();
    })()`);
    for (let i = 0; i < 40; i++) {
      if ((await evalJs('window.location.pathname')).includes('/lessons')) break;
      await delay(100);
    }
    const lessonsPath = await evalJs('window.location.pathname');
    assert.match(lessonsPath, /^\/courses\/cccccccc-.*\/lessons$/);
    const postsAfter = fixture.state.requests.filter((r) => r.method === 'POST' && r.pathname === '/v1/admin/courses').length;
    assert.equal(postsAfter - postsBefore, 1, 'Double-click create must send only one POST');

    const newCourseId = lessonsPath.split('/')[2];

    // 2. On lessons page: attaching public media shows inline error & preserves inputs; attaching course_private succeeds
    await evalJs(`(() => {
      document.getElementById('lesson_title').value = 'درس اول تست';
      document.getElementById('display_order').value = '1';
      document.getElementById('duration_minutes').value = '15';
      document.getElementById('media_asset_id').value = '${fixture.mediaAPublic}';
      document.getElementById('add-lesson-btn').click();
    })()`);
    await delay(300);
    const lessonErr = await evalJs('document.getElementById("lesson-form-error")?.textContent || ""');
    assert.match(lessonErr, /course_private/);
    assert.equal(await evalJs('document.getElementById("lesson_title").value'), 'درس اول تست');

    await evalJs(`(() => {
      document.getElementById('media_asset_id').value = '${fixture.mediaAPrivate}';
      document.getElementById('add-lesson-btn').click();
    })()`);
    for (let i = 0; i < 40; i++) {
      if ((await evalJs('document.body.innerText')).includes('درس اول تست')) break;
      await delay(100);
    }
    assert.match(await evalJs('document.body.innerText'), /درس اول تست/);

    // 3. Edit, publish, and archive on /courses/[id]/edit
    await goto(`${admin.baseUrl}/courses/${newCourseId}/edit`);
    await evalJs(`(() => {
      document.getElementById('title').value = 'دوره ویرایش‌شده';
      document.getElementById('save-btn').click();
    })()`);
    for (let i = 0; i < 40; i++) {
      const msg = await evalJs('document.getElementById("course-edit-msg")?.textContent || ""');
      if (msg.includes('ذخیره')) break;
      await delay(100);
    }
    assert.equal(fixture.state.courses.get(newCourseId).title, 'دوره ویرایش‌شده');

    await evalJs('document.getElementById("publish-btn").click()');
    for (let i = 0; i < 40; i++) {
      if (await evalJs('Boolean(document.getElementById("archive-btn"))')) break;
      await delay(100);
    }
    assert.equal(fixture.state.courses.get(newCourseId).status, 'published');

    await evalJs('document.getElementById("archive-btn").click()');
    for (let i = 0; i < 40; i++) {
      if ((await evalJs('document.getElementById("course-status-badge")?.textContent || ""')).includes('بایگانی')) break;
      await delay(100);
    }
    assert.equal(fixture.state.courses.get(newCourseId).status, 'archived');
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
