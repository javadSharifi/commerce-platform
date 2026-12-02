import { blogFixture } from './blog-fixture.mjs';
import { educationFixture } from './education-fixture.mjs';
import { fetchOnHost } from './http-host.mjs';
import test from 'node:test';
import assert from 'node:assert';
import http from 'node:http';
import { once } from 'node:events';
import { existsSync } from 'node:fs';
import { mkdtemp, rm } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { setTimeout as delay } from 'node:timers/promises';
import { spawn } from 'node:child_process';
import { TEMPLATE_CATALOG } from '@psychology/ui';

const CHROME_BIN = [
  process.env.CHROME_BIN,
  '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome',
  '/usr/bin/google-chrome',
  '/usr/bin/chromium',
].find((p) => p && existsSync(p));

const siteDir = new URL('..', import.meta.url).pathname;

test('Templates Registry and SSR BaseLayout verification', async () => {
  const port = 4397;
  const child = spawn('node', ['./dist/server/entry.mjs'], {
    cwd: siteDir,
    env: { ...process.env, PORT: String(port), HOST: '127.0.0.1' },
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

    // 1. Verify Templates Registry via /api/templates
    const apiRes = await fetchOnHost(`http://127.0.0.1:${port}/api/templates`);
    assert.strictEqual(apiRes.status, 200);
    const registeredTemplates = await apiRes.json();

    const catalogIds = TEMPLATE_CATALOG.map((t) => t.id).sort();
    const registeredIds = registeredTemplates.map((t) => t.id).sort();

    assert.deepStrictEqual(
      registeredIds,
      catalogIds,
      'Registry template IDs must exactly and bidirectionally match TEMPLATE_CATALOG',
    );

    for (const catalogEntry of TEMPLATE_CATALOG) {
      const found = registeredTemplates.find((t) => t.id === catalogEntry.id);
      assert.ok(found, `Template ${catalogEntry.id} must exist in registry`);
      assert.strictEqual(found.meta.id, catalogEntry.id);
      assert.strictEqual(found.meta.version, catalogEntry.version);
      assert.strictEqual(found.meta.daisyTheme, catalogEntry.daisyTheme);
      assert.strictEqual(found.meta.labelFa, catalogEntry.labelFa);

      // Verify all components are defined
      assert.strictEqual(found.components.hasHeader, true, `${catalogEntry.id} must have Header`);
      assert.strictEqual(found.components.hasFooter, true, `${catalogEntry.id} must have Footer`);
      assert.strictEqual(found.components.hasHomeHero, true, `${catalogEntry.id} must have HomeHero`);
      assert.strictEqual(found.components.hasCourseCard, true, `${catalogEntry.id} must have CourseCard`);
      assert.strictEqual(found.components.hasWorkshopCard, true, `${catalogEntry.id} must have WorkshopCard`);
      assert.strictEqual(found.components.hasBlogCard, true, `${catalogEntry.id} must have BlogCard`);
      assert.strictEqual(found.components.hasShell, true, `${catalogEntry.id} must have Shell`);
    }

    // 2. Default SSR request renders family-clinic template and teal-emerald palette
    const resDefault = await fetchOnHost(`http://127.0.0.1:${port}/`);
    assert.strictEqual(resDefault.status, 200);
    const htmlDefault = await resDefault.text();
    assert.match(htmlDefault, /data-theme="family-clinic"/);
    assert.match(htmlDefault, /data-palette="teal-emerald"/);
    assert.match(htmlDefault, /data-radius="md"/);
    assert.match(htmlDefault, /data-scale="md"/);
    assert.match(htmlDefault, /فضایی امن برای آرامش خانواده/);

    // 3. Clinical SSR request on /preview renders clinical template
    const resClinical = await fetchOnHost(`http://127.0.0.1:${port}/preview?template=clinical`);
    assert.strictEqual(resClinical.status, 200);
    const htmlClinical = await resClinical.text();
    assert.match(htmlClinical, /data-theme="clinical"/);
    assert.match(htmlClinical, /مرکز تخصصی روان‌شناسی و مشاوره/);
    assert.match(htmlClinical, /قالب کلینیکال/);

    // 4. Unknown template safely falls back to family-clinic template
    const resFallback = await fetchOnHost(`http://127.0.0.1:${port}/preview?template=unknown_xyz_random`);
    assert.strictEqual(resFallback.status, 200);
    const htmlFallback = await resFallback.text();
    assert.match(htmlFallback, /data-theme="family-clinic"/);
    assert.match(htmlFallback, /فضایی امن برای آرامش خانواده/);

    // 5. Empty template safely falls back to family-clinic template
    const resEmpty = await fetchOnHost(`http://127.0.0.1:${port}/preview?template=`);
    assert.strictEqual(resEmpty.status, 200);
    const htmlEmpty = await resEmpty.text();
    assert.match(htmlEmpty, /data-theme="family-clinic"/);
    assert.match(htmlEmpty, /فضایی امن برای آرامش خانواده/);

    // 6. Inherited Object prototype properties safely fall back to family-clinic
    for (const protoKey of ['toString', 'valueOf', 'constructor', '__proto__', 'hasOwnProperty', 'isPrototypeOf']) {
      const resProto = await fetchOnHost(`http://127.0.0.1:${port}/preview?template=${protoKey}`);
      assert.strictEqual(
        resProto.status,
        200,
        `Preview with inherited prototype template=${protoKey} must not crash SSR (expected 200 OK)`
      );
      const htmlProto = await resProto.text();
      assert.match(
        htmlProto,
        /data-theme="family-clinic"/,
        `Preview with inherited prototype template=${protoKey} must safely fall back to family-clinic`
      );
    }
  } finally {
    child.kill('SIGTERM');
  }
});

test('PSY-5.17: Home page / fallback to minimal for unknown and inherited prototype template IDs', async () => {
  const mockApiPort = 4414;
  const sitePort = 4415;
  const http = await import('node:http');

  let currentTemplateId = 'toString';

  const mockServer = http.createServer((_req, res) => {
    res.writeHead(200, { 'Content-Type': 'application/json' });
    res.end(
      JSON.stringify({
        name: 'کلینیک نمونه آزمایشی',
        title: 'مرکز روان‌شناسی تست',
        description: 'توضیحات تست فال‌بک قالب',
        phone: '۰۲۱-۸۸۸۸۸۸۸۸',
        address: 'تهران، خیابان آزادی',
        primary_color: '#0284c7',
        template_id: currentTemplateId,
        template_version: '1.0.0',
        theme_radius: 'md',
        theme_scale: 'md',
      })
    );
  });

  await new Promise((resolve) => mockServer.listen(mockApiPort, '127.0.0.1', resolve));

  const child = spawn('node', ['./dist/server/entry.mjs'], {
    cwd: siteDir,
    env: {
      ...process.env,
      PORT: String(sitePort),
      HOST: '127.0.0.1',
      INTERNAL_API_URL: `http://127.0.0.1:${mockApiPort}`,
    },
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
      setTimeout(() => reject(new Error('timeout waiting for site server to start')), 6000);
    });

    for (const testId of ['toString', 'valueOf', 'constructor', '__proto__', 'nonexistent_template_xyz']) {
      currentTemplateId = testId;
      const resHome = await fetchOnHost(`http://127.0.0.1:${sitePort}/`, {
        headers: { Host: 'rezaei-clinic.ir', 'X-Forwarded-Host': 'rezaei-clinic.ir' },
      });
      assert.strictEqual(
        resHome.status,
        200,
        `Home page with published template_id="${testId}" must return 200 OK`
      );
      const htmlHome = await resHome.text();
      assert.match(
        htmlHome,
        /data-theme="family-clinic"/,
        `Published template_id="${testId}" must safely fall back to family-clinic theme`
      );
    }
  } finally {
    child.kill('SIGTERM');
    await new Promise((resolve) => mockServer.close(resolve));
  }
});

test('Registered palettes and templates can be selected independently in SSR', async () => {
  const sitePort = 4416;
  const child = spawn('node', ['./dist/server/entry.mjs'], {
    cwd: siteDir,
    env: {
      ...process.env,
      PORT: String(sitePort),
      HOST: '127.0.0.1',
    },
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
      setTimeout(() => reject(new Error('timeout waiting for site server to start')), 6000);
    });

    const host = 'rezaei-clinic.ir';

    // 1. Default SSR render of default palette (teal-emerald)
    const resDefault = await fetchOnHost(`http://127.0.0.1:${sitePort}/`, {
      headers: { Host: host, 'X-Forwarded-Host': host },
    });
    assert.strictEqual(resDefault.status, 200);
    const htmlDefault = await resDefault.text();
    assert.match(htmlDefault, /data-palette="teal-emerald"/, 'Default SSR must render teal-emerald palette');

    // 2. Preview with default palette (teal-emerald) and non-default palette (ocean-trust)
    const resTeal = await fetchOnHost(`http://127.0.0.1:${sitePort}/preview?palette=teal-emerald`, {
      headers: { Host: host, 'X-Forwarded-Host': host },
    });
    assert.strictEqual(resTeal.status, 200);
    const htmlTeal = await resTeal.text();
    assert.match(htmlTeal, /data-palette="teal-emerald"/);

    const resOcean = await fetchOnHost(`http://127.0.0.1:${sitePort}/preview?palette=ocean-trust`, {
      headers: { Host: host, 'X-Forwarded-Host': host },
    });
    assert.strictEqual(resOcean.status, 200);
    const htmlOcean = await resOcean.text();
    assert.match(htmlOcean, /data-palette="ocean-trust"/);

    // 3. Fixed Template (minimal) with 5 Changed Palettes
    for (const pal of ['teal-emerald', 'calm-sage', 'ocean-trust', 'warm-sand', 'royal-plum', 'stitch-editorial']) {
      const resPal = await fetchOnHost(`http://127.0.0.1:${sitePort}/preview?template=minimal&palette=${pal}`, {
        headers: { Host: host, 'X-Forwarded-Host': host },
      });
      assert.strictEqual(resPal.status, 200);
      const htmlPal = await resPal.text();
      assert.match(htmlPal, /data-theme="minimal"/, `Template must remain minimal for palette ${pal}`);
      assert.match(htmlPal, new RegExp(`data-palette="${pal}"`), `Must render palette ${pal}`);
    }

    // 4. Fixed Palette (ocean-trust) with Changed Template (minimal vs clinical)
    const resMinOcean = await fetchOnHost(
      `http://127.0.0.1:${sitePort}/preview?template=minimal&palette=ocean-trust`,
      { headers: { Host: host, 'X-Forwarded-Host': host } }
    );
    assert.strictEqual(resMinOcean.status, 200);
    const htmlMinOcean = await resMinOcean.text();
    assert.match(htmlMinOcean, /data-theme="minimal"/);
    assert.match(htmlMinOcean, /data-palette="ocean-trust"/);

    const resClinOcean = await fetchOnHost(
      `http://127.0.0.1:${sitePort}/preview?template=clinical&palette=ocean-trust`,
      { headers: { Host: host, 'X-Forwarded-Host': host } }
    );
    assert.strictEqual(resClinOcean.status, 200);
    const htmlClinOcean = await resClinOcean.text();
    assert.match(htmlClinOcean, /data-theme="clinical"/);
    assert.match(htmlClinOcean, /data-palette="ocean-trust"/);

    // 5. Safe fallback for unknown and prototype keys: falls back to teal-emerald
    for (const invalidPal of ['unknown_pal', 'toString', 'valueOf', 'constructor', '__proto__']) {
      const resFallback = await fetchOnHost(`http://127.0.0.1:${sitePort}/preview?palette=${invalidPal}`, {
        headers: { Host: host, 'X-Forwarded-Host': host },
      });
      assert.strictEqual(resFallback.status, 200, `Unknown palette ${invalidPal} must return 200 OK`);
      const htmlFallback = await resFallback.text();
      assert.match(
        htmlFallback,
        /data-palette="teal-emerald"/,
        `Invalid palette ${invalidPal} must fall back safely to teal-emerald`
      );
    }
  } finally {
    child.kill('SIGTERM');
  }
});

test('PSY-6.2: Optional Shell in Templates Registry, BaseLayout Meta Ownership and Inner Routes Regression', async () => {
  const sitePort = 4417;
  const child = spawn('node', ['./dist/server/entry.mjs'], {
    cwd: siteDir,
    env: {
      ...process.env,
      PORT: String(sitePort),
      HOST: '127.0.0.1',
    },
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
      setTimeout(() => reject(new Error('timeout waiting for site server to start')), 6000);
    });

    const host = 'rezaei-clinic.ir';

    // 1. Home page / renders family-clinic-shell
    const resHome = await fetchOnHost(`http://127.0.0.1:${sitePort}/`, {
      headers: { Host: host, 'X-Forwarded-Host': host },
    });
    assert.strictEqual(resHome.status, 200);
    const htmlHome = await resHome.text();
    assert.match(htmlHome, /class="[^"]*family-clinic-shell[^"]*"/, 'Home page must use family-clinic-shell');
    assert.match(htmlHome, /<main class="flex-1 w-full"/, 'Shell must provide main content container');

    // 2. Preview page with minimal vs clinical shell
    const resPrevMin = await fetchOnHost(`http://127.0.0.1:${sitePort}/preview?template=minimal`, {
      headers: { Host: host, 'X-Forwarded-Host': host },
    });
    assert.strictEqual(resPrevMin.status, 200);
    const htmlPrevMin = await resPrevMin.text();
    assert.match(htmlPrevMin, /class="[^"]*minimal-shell[^"]*"/, 'Preview minimal must use minimal-shell');

    const resPrevClin = await fetchOnHost(`http://127.0.0.1:${sitePort}/preview?template=clinical`, {
      headers: { Host: host, 'X-Forwarded-Host': host },
    });
    assert.strictEqual(resPrevClin.status, 200);
    const htmlPrevClin = await resPrevClin.text();
    assert.match(htmlPrevClin, /class="[^"]*clinical-shell[^"]*"/, 'Preview clinical must use clinical-shell');

    // 3. Meta Ownership in BaseLayout: BaseLayout strictly owns head, meta, charset, viewport and html attributes
    assert.match(htmlHome, /<!doctype html>/i);
    assert.match(htmlHome, /<html\s+lang="fa"\s+dir="rtl"/);
    assert.match(htmlHome, /<meta charset="utf-8"/);
    assert.match(htmlHome, /<meta name="viewport" content="width=device-width/);
    assert.match(htmlHome, /<title>/);
    assert.match(htmlHome, /<meta name="description"/);
    // Ensure Shell does NOT inject duplicate html or head tags
    const htmlTagMatches = htmlHome.match(/<html/g);
    assert.strictEqual(htmlTagMatches?.length, 1, 'Only BaseLayout must render <html>');
    const headTagMatches = htmlHome.match(/<head>/g);
    assert.strictEqual(headTagMatches?.length, 1, 'Only BaseLayout must render <head>');

    // 4. Inner Routes Regression: All inner routes render within the template Shell
    const innerRoutes = [
      { path: '/courses', checkText: 'دوره‌ها و کارگاه‌های آموزشی' },
      { path: '/workshops', checkText: 'کارگاه‌های تخصصی و آموزشی' },
      { path: '/blog', checkText: 'مقالات و یادداشت‌های تخصصی' },
      { path: '/booking', checkText: 'درخواست نوبت\\s*(?:<span[^>]*>)?\\s*مشاوره' },
      { path: '/account/courses', checkText: 'دوره‌های من' },
    ];

    for (const route of innerRoutes) {
      const res = await fetchOnHost(`http://127.0.0.1:${sitePort}${route.path}`, {
        headers: { Host: host, 'X-Forwarded-Host': host },
      });
      assert.strictEqual(res.status, 200, `Route ${route.path} must return 200 OK`);
      const html = await res.text();
      assert.match(html, /class="[^"]*family-clinic-shell[^"]*"/, `Route ${route.path} must be wrapped in template Shell`);
      assert.match(html, new RegExp(route.checkText), `Route ${route.path} must contain its content`);
      assert.match(html, /dir="rtl"/, `Route ${route.path} must retain RTL layout`);
      assert.match(html, /<meta name="viewport"/, `Route ${route.path} must retain responsive meta`);
    }
  } finally {
    child.kill('SIGTERM');
  }
});

test('PSY-6.3: Mobile-App Template SSR Render, Bottom Navigation Bar (4 Destinations + More Menu), RTL, Course Details and Booking Form in Mobile', async () => {
  const mockApiPort = 4418;
  const sitePort = 4419;
  const http = await import('node:http');

  const mockServer = http.createServer((req, res) => {
    const education = educationFixture(req.url);
    if (education !== undefined) {
      res.writeHead(200, { 'Content-Type': 'application/json' });
      return res.end(JSON.stringify(education));
    }
    res.writeHead(200, { 'Content-Type': 'application/json' });
    res.end(
      JSON.stringify({
        name: 'کلینیک روان‌شناسی همراه',
        title: 'مرکز مشاوره و سلامت روان همراه',
        description: 'سامانه تخصصی موبایل‌محور سلامت روان و روان‌درمانی',
        phone: '۰۲۱-۲۲۲۲۳۳۴۴',
        address: 'تهران، میدان ونک، خیابان ملاصدرا',
        primary_color: '#2563eb',
        template_id: 'mobile-app',
        template_version: '1.0.0',
        palette_id: 'ocean-trust',
        theme_radius: 'md',
        theme_scale: 'md',
      })
    );
  });

  await new Promise((resolve) => mockServer.listen(mockApiPort, '127.0.0.1', resolve));

  const child = spawn('node', ['./dist/server/entry.mjs'], {
    cwd: siteDir,
    env: {
      ...process.env,
      PORT: String(sitePort),
      HOST: '127.0.0.1',
      INTERNAL_API_URL: `http://127.0.0.1:${mockApiPort}`,
    },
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
      setTimeout(() => reject(new Error('timeout waiting for site server to start')), 6000);
    });

    const host = 'hamrah-clinic.ir';

    // 1. Home page / with mobile-app template
    const resHome = await fetchOnHost(`http://127.0.0.1:${sitePort}/`, {
      headers: { Host: host, 'X-Forwarded-Host': host },
    });
    assert.strictEqual(resHome.status, 200);
    const htmlHome = await resHome.text();

    assert.match(htmlHome, /data-theme="mobile-app"/);
    assert.match(htmlHome, /class="[^"]*mobile-app-shell[^"]*"/);
    assert.match(htmlHome, /class="[^"]*mobile-bottom-nav[^"]*"/);
    assert.match(htmlHome, /style="[^"]*scroll-padding-bottom:\s*5rem;?[^"]*"/);

    // Verify the 4 primary destinations in bottom nav
    assert.match(htmlHome, /href="\/"[^>]*aria-current="page"/, 'Home destination must be marked active on /');
    assert.match(htmlHome, /href="\/courses"/, 'Must contain courses destination');
    assert.match(htmlHome, /href="\/workshops"/, 'Must contain workshops destination');
    assert.match(htmlHome, /href="\/booking"/, 'Must contain booking destination');

    // Verify the "More" menu and its items
    assert.match(htmlHome, /aria-label="منوی بیشتر"/, 'Must contain More menu toggle');
    assert.match(htmlHome, /href="\/blog"/, 'More menu must contain blog destination');
    assert.match(htmlHome, /href="\/account\/courses"/, 'More menu must contain account destination');

    // Verify RTL & document metadata ownership
    assert.match(htmlHome, /<html\s+lang="fa"\s+dir="rtl"/);
    assert.match(htmlHome, /<meta name="viewport" content="width=device-width/);

    // 2. Course Details page (/courses/anxiety-management) in mobile-app shell
    const resCourse = await fetchOnHost(`http://127.0.0.1:${sitePort}/courses/anxiety-management`, {
      headers: { Host: host, 'X-Forwarded-Host': host },
    });
    assert.strictEqual(resCourse.status, 200);
    const htmlCourse = await resCourse.text();
    assert.match(htmlCourse, /class="[^"]*mobile-app-shell[^"]*"/);
    assert.match(htmlCourse, /class="[^"]*mobile-bottom-nav[^"]*"/);
    assert.match(htmlCourse, /href="\/courses"[^>]*aria-current="page"/, 'Courses destination must be active on course detail');
    assert.match(htmlCourse, /دوره جامع مدیریت استرس و اضطراب فراگیر/, 'Must contain course details');

    // 3. Booking page (/booking) in mobile-app shell
    const resBooking = await fetchOnHost(`http://127.0.0.1:${sitePort}/booking`, {
      headers: { Host: host, 'X-Forwarded-Host': host },
    });
    assert.strictEqual(resBooking.status, 200);
    const htmlBooking = await resBooking.text();
    assert.match(htmlBooking, /class="[^"]*mobile-app-shell[^"]*"/);
    assert.match(htmlBooking, /class="[^"]*mobile-bottom-nav[^"]*"/);
    assert.match(htmlBooking, /href="\/booking"[^>]*aria-current="page"/, 'Booking destination must be active on booking page');
    assert.match(htmlBooking, /درخواست نوبت\s*(?:<span[^>]*>)?\s*مشاوره/, 'Must contain booking page content');
    assert.match(htmlBooking, /overflow-x-hidden/, 'Must contain mobile overflow-x guard');

    // 4. Preview endpoint with template=mobile-app
    const resPreview = await fetchOnHost(`http://127.0.0.1:${sitePort}/preview?template=mobile-app`, {
      headers: { Host: host, 'X-Forwarded-Host': host },
    });
    assert.strictEqual(resPreview.status, 200);
    const htmlPreview = await resPreview.text();
    assert.match(htmlPreview, /data-theme="mobile-app"/);
    assert.match(htmlPreview, /class="[^"]*mobile-app-shell[^"]*"/);
    assert.match(htmlPreview, /class="[^"]*mobile-bottom-nav[^"]*"/);
  } finally {
    child.kill('SIGTERM');
    await new Promise((resolve) => mockServer.close(resolve));
  }
});

test('PSY-6.6.1: Site routes take published/preview palette and private routes remain no-store', async () => {
  const sitePort = 4402;
  const mockApiPort = 4403;

  const mockServer = http.createServer((req, res) => {
    const education = educationFixture(req.url) ?? blogFixture(req.url, { withMedia: false });
    if (education !== undefined) {
      res.writeHead(200, { 'Content-Type': 'application/json' });
      return res.end(JSON.stringify(education));
    }
    res.setHeader('Content-Type', 'application/json; charset=utf-8');
    res.writeHead(200);
    res.end(
      JSON.stringify({
        name: 'کلینیک روان‌شناسی شن‌های گرم',
        title: 'مرکز تخصصی مشاوره شن‌های گرم',
        description: 'روان‌درمانی و رشد فردی با پالت اختصاصی شن‌های گرم',
        phone: '۰۲۱-۵۵۵۵۶۶۷۷',
        address: 'تهران، خیابان ولیعصر',
        template_id: 'minimal',
        template_version: '1.0.0',
        palette_id: 'warm-sand',
        theme_radius: 'md',
        theme_scale: 'md',
      })
    );
  });

  await new Promise((resolve) => mockServer.listen(mockApiPort, '127.0.0.1', resolve));

  const child = spawn('node', ['./dist/server/entry.mjs'], {
    cwd: siteDir,
    env: {
      ...process.env,
      PORT: String(sitePort),
      HOST: '127.0.0.1',
      INTERNAL_API_URL: `http://127.0.0.1:${mockApiPort}`,
    },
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
      setTimeout(() => reject(new Error('timeout waiting for site server to start')), 6000);
    });

    const host = 'warm-clinic.ir';

    // 1. Home page / takes published palette (warm-sand)
    const resHome = await fetchOnHost(`http://127.0.0.1:${sitePort}/`, {
      headers: { Host: host, 'X-Forwarded-Host': host },
    });
    assert.strictEqual(resHome.status, 200);
    const htmlHome = await resHome.text();
    assert.match(htmlHome, /data-palette="warm-sand"/);

    // 2. Preview page /preview takes override palette (royal-plum) and has private, no-store
    const resPreview = await fetchOnHost(`http://127.0.0.1:${sitePort}/preview?palette=royal-plum`, {
      headers: { Host: host, 'X-Forwarded-Host': host },
    });
    assert.strictEqual(resPreview.status, 200);
    const previewCache = resPreview.headers.get('cache-control') || '';
    assert.match(previewCache, /no-store/);
    assert.match(previewCache, /private/);
    const htmlPreview = await resPreview.text();
    assert.match(htmlPreview, /data-palette="royal-plum"/);

    // 3. Detail pages take published palette (warm-sand)
    const detailPaths = [
      '/courses/anxiety-management',
      '/workshops/f47ac10b-58cc-4372-a567-0e02b2c3d479',
      '/blog/self-awareness-and-emotional-regulation',
      '/booking',
    ];

    for (const dPath of detailPaths) {
      const res = await fetchOnHost(`http://127.0.0.1:${sitePort}${dPath}`, {
        headers: { Host: host, 'X-Forwarded-Host': host },
      });
      assert.strictEqual(res.status, 200, `Path ${dPath} must return 200 OK`);
      const html = await res.text();
      assert.match(html, /data-palette="warm-sand"/, `Path ${dPath} must render published warm-sand palette`);
    }

    // 4. Private account and tracking pages take published palette and strictly keep no-store
    const privatePaths = [
      '/account/courses',
      '/account/courses/c1111111-2222-3333-4444-555555555555',
      '/appointments/app-test-123',
      '/workshops/registrations/reg-test-123',
    ];

    for (const pPath of privatePaths) {
      const res = await fetchOnHost(`http://127.0.0.1:${sitePort}${pPath}`, {
        headers: { Host: host, 'X-Forwarded-Host': host },
      });
      assert.strictEqual(res.status, pPath.startsWith('/appointments/') ? 404 : 200, `Path ${pPath} must return 200 OK`);
      const cacheHeader = res.headers.get('cache-control') || '';
      assert.match(cacheHeader, /no-store/, `Path ${pPath} must strictly carry no-store`);
      assert.match(cacheHeader, /private/, `Path ${pPath} must strictly carry private`);
      const html = await res.text();
      assert.match(html, /data-palette="warm-sand"/, `Path ${pPath} must render published warm-sand palette`);
    }
  } finally {
    child.kill('SIGTERM');
    await new Promise((resolve) => mockServer.close(resolve));
  }
});

test('P6-T06: Selected palette owns computed colors across Editorial, minimal, preview/publish, two hosts, and WCAG AA contrast', { skip: !CHROME_BIN }, async () => {
  const hostA = 'clinic-a.test';
  const hostB = 'clinic-b.test';

  const clinicState = {
    [hostA]: {
      name: 'کلینیک الف',
      title: 'مرکز روان‌شناسی الف',
      description: 'خدمات تخصصی مشاوره کلینیک الف',
      phone: '۰۲۱-۱۱۱۱۱۱۱۱',
      address: 'تهران، خیابان الف',
      primary_color: '#2d4f43',
      template_id: 'editorial',
      template_version: '1.0.0',
      palette_id: 'stitch-editorial',
      theme_radius: 'md',
      theme_scale: 'md',
    },
    [hostB]: {
      name: 'کلینیک ب',
      title: 'مرکز روان‌شناسی ب',
      description: 'خدمات تخصصی مشاوره کلینیک ب',
      phone: '۰۲۱-۲۲۲۲۲۲۲۲',
      address: 'تهران، خیابان ب',
      primary_color: '#b45309',
      template_id: 'editorial',
      template_version: '1.0.0',
      palette_id: 'warm-sand',
      theme_radius: 'md',
      theme_scale: 'md',
    },
  };

  const mockServer = http.createServer((req, res) => {
    const reqUrl = new URL(req.url, `http://${req.headers.host}`);
    const reqHost = String(req.headers.host || '').split(':')[0];
    res.setHeader('Content-Type', 'application/json');

    if (reqUrl.pathname === '/v1/public/site') {
      const site = clinicState[reqHost];
      if (!site) {
        res.statusCode = 404;
        return res.end(JSON.stringify({ code: 'DOMAIN_NOT_FOUND', message: 'not found' }));
      }
      return res.end(JSON.stringify(site));
    }
    if (reqUrl.pathname === '/v1/public/workshops') {
      return res.end(JSON.stringify([
        {
          id: '11111111-1111-1111-1111-111111111111',
          title: 'کارگاه تنظیم هیجان',
          slug: 'emotion-workshop',
          instructor_name: 'دکتر شریفی',
          starts_at: '2026-12-20T10:00:00Z',
          ends_at: '2026-12-20T14:00:00Z',
          location: 'تهران',
          price_rials: 5000000,
          remaining_capacity: 5,
          is_registration_open: true,
        },
      ]));
    }
    if (reqUrl.pathname === '/v1/public/courses' || reqUrl.pathname === '/v1/public/blog') {
      return res.end(JSON.stringify([]));
    }
    res.statusCode = 404;
    res.end(JSON.stringify({ code: 'NOT_FOUND', message: 'not found' }));
  });

  mockServer.listen(0, '127.0.0.1');
  await once(mockServer, 'listening');
  const apiPort = mockServer.address().port;

  const portSrv = http.createServer();
  portSrv.listen(0, '127.0.0.1');
  await once(portSrv, 'listening');
  const sitePort = portSrv.address().port;
  await new Promise((r) => portSrv.close(r));

  const dbgPortSrv = http.createServer();
  dbgPortSrv.listen(0, '127.0.0.1');
  await once(dbgPortSrv, 'listening');
  const dbgPort = dbgPortSrv.address().port;
  await new Promise((r) => dbgPortSrv.close(r));

  const child = spawn('node', ['./dist/server/entry.mjs'], {
    cwd: siteDir,
    env: {
      ...process.env,
      PORT: String(sitePort),
      HOST: '127.0.0.1',
      INTERNAL_API_URL: `http://127.0.0.1:${apiPort}`,
    },
    stdio: ['ignore', 'pipe', 'pipe'],
  });

  const profileDir = await mkdtemp(join(tmpdir(), 'psy-p6-t06-chrome-'));
  const chrome = spawn(CHROME_BIN, [
    '--headless=new',
    '--no-sandbox',
    '--disable-gpu',
    `--host-resolver-rules=MAP ${hostA} 127.0.0.1,MAP ${hostB} 127.0.0.1`,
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
      setTimeout(() => reject(new Error('timeout waiting for site server')), 8000);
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

    const inspectColors = async (url) => {
      await cdp('Page.navigate', { url });
      for (let i = 0; i < 50; i++) {
        if (await evalJs('document.readyState') === 'complete') break;
        await delay(50);
      }
      await cdp('Input.dispatchKeyEvent', { type: 'keyDown', key: 'Tab', code: 'Tab', windowsVirtualKeyCode: 9 });
      await cdp('Input.dispatchKeyEvent', { type: 'keyUp', key: 'Tab', code: 'Tab', windowsVirtualKeyCode: 9 });
      return evalJs(`(() => {
        const root = document.documentElement;
        const body = document.body;
        const primaryBtn = document.querySelector('.btn-primary');
        const badgeSec = document.querySelector('.badge-secondary');
        const card = document.querySelector('.card');
        const link = document.activeElement instanceof HTMLElement && document.activeElement !== document.body
          ? document.activeElement
          : document.querySelector('header a[href], nav a[href]');
        const linkFocusOutline = link ? getComputedStyle(link).outlineColor : null;
        return {
          theme: root.getAttribute('data-theme'),
          palette: root.getAttribute('data-palette'),
          bodyBg: getComputedStyle(body).backgroundColor,
          bodyColor: getComputedStyle(body).color,
          primaryBtnBg: primaryBtn ? getComputedStyle(primaryBtn).backgroundColor : null,
          primaryBtnColor: primaryBtn ? getComputedStyle(primaryBtn).color : null,
          badgeSecBg: badgeSec ? getComputedStyle(badgeSec).backgroundColor : null,
          badgeSecColor: badgeSec ? getComputedStyle(badgeSec).color : null,
          cardBg: card ? getComputedStyle(card).backgroundColor : null,
          linkFocusOutline,
        };
      })()`);
    };

    const rgbLuminance = (rgb) => {
      const match = rgb.match(/\d+(\.\d+)?/g);
      assert.ok(match && match.length >= 3, `Expected rgb() value, got ${rgb}`);
      const [r, g, b] = match.slice(0, 3).map((n) => {
        const v = Number(n) / 255;
        return v <= 0.03928 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4;
      });
      return 0.2126 * r + 0.7152 * g + 0.0722 * b;
    };

    const rgbContrast = (fg, bg) => {
      const l1 = rgbLuminance(fg);
      const l2 = rgbLuminance(bg);
      return (Math.max(l1, l2) + 0.05) / (Math.min(l1, l2) + 0.05);
    };

    // 1. Two palettes on Editorial (stitch-editorial vs calm-sage vs ocean-trust)
    const edStitch = await inspectColors(`http://${hostA}:${sitePort}/`);
    assert.strictEqual(edStitch.theme, 'editorial');
    assert.strictEqual(edStitch.palette, 'stitch-editorial');
    assert.strictEqual(edStitch.bodyBg, 'rgb(250, 249, 246)');
    assert.strictEqual(edStitch.primaryBtnBg, 'rgb(45, 79, 67)');
    assert.strictEqual(edStitch.cardBg, 'rgb(255, 255, 255)');
    assert.strictEqual(edStitch.linkFocusOutline, 'rgb(45, 79, 67)');
    assert.ok(rgbContrast(edStitch.bodyColor, edStitch.bodyBg) >= 4.5);
    assert.ok(rgbContrast(edStitch.bodyColor, edStitch.cardBg) >= 4.5);
    assert.ok(rgbContrast(edStitch.primaryBtnColor, edStitch.primaryBtnBg) >= 4.5);
    assert.ok(rgbContrast(edStitch.badgeSecColor, edStitch.badgeSecBg) >= 4.5);

    const edSage = await inspectColors(`http://${hostA}:${sitePort}/preview?template=editorial&palette=calm-sage`);
    assert.strictEqual(edSage.theme, 'editorial');
    assert.strictEqual(edSage.palette, 'calm-sage');
    assert.strictEqual(edSage.bodyBg, 'rgb(246, 248, 246)');
    assert.strictEqual(edSage.primaryBtnBg, 'rgb(59, 122, 87)');
    assert.strictEqual(edSage.linkFocusOutline, 'rgb(59, 122, 87)');
    assert.notStrictEqual(edSage.bodyBg, edStitch.bodyBg);
    assert.notStrictEqual(edSage.primaryBtnBg, edStitch.primaryBtnBg);
    assert.notStrictEqual(edSage.linkFocusOutline, edStitch.linkFocusOutline);
    assert.ok(rgbContrast(edSage.bodyColor, edSage.bodyBg) >= 4.5);
    assert.ok(rgbContrast(edSage.primaryBtnColor, edSage.primaryBtnBg) >= 4.5);
    assert.ok(rgbContrast(edSage.badgeSecColor, edSage.badgeSecBg) >= 4.5);

    const edOcean = await inspectColors(`http://${hostA}:${sitePort}/preview?template=editorial&palette=ocean-trust`);
    assert.strictEqual(edOcean.theme, 'editorial');
    assert.strictEqual(edOcean.palette, 'ocean-trust');
    assert.strictEqual(edOcean.bodyBg, 'rgb(240, 247, 252)');
    assert.strictEqual(edOcean.primaryBtnBg, 'rgb(3, 105, 161)');
    assert.strictEqual(edOcean.linkFocusOutline, 'rgb(3, 105, 161)');
    assert.notStrictEqual(edOcean.bodyBg, edSage.bodyBg);
    assert.notStrictEqual(edOcean.primaryBtnBg, edSage.primaryBtnBg);
    assert.notStrictEqual(edOcean.linkFocusOutline, edSage.linkFocusOutline);
    assert.ok(rgbContrast(edOcean.bodyColor, edOcean.bodyBg) >= 4.5);
    assert.ok(rgbContrast(edOcean.primaryBtnColor, edOcean.primaryBtnBg) >= 4.5);
    assert.ok(rgbContrast(edOcean.badgeSecColor, edOcean.badgeSecBg) >= 4.5);

    // 2. One other template (minimal) with two palettes proves palette overrides [data-theme="minimal"]
    const minSage = await inspectColors(`http://${hostA}:${sitePort}/preview?template=minimal&palette=calm-sage`);
    assert.strictEqual(minSage.theme, 'minimal');
    assert.strictEqual(minSage.palette, 'calm-sage');
    assert.strictEqual(minSage.bodyBg, 'rgb(246, 248, 246)');
    assert.strictEqual(minSage.primaryBtnBg, 'rgb(59, 122, 87)');

    const minPlum = await inspectColors(`http://${hostA}:${sitePort}/preview?template=minimal&palette=royal-plum`);
    assert.strictEqual(minPlum.theme, 'minimal');
    assert.strictEqual(minPlum.palette, 'royal-plum');
    assert.strictEqual(minPlum.bodyBg, 'rgb(250, 245, 255)');
    assert.strictEqual(minPlum.primaryBtnBg, 'rgb(126, 34, 206)');
    assert.notStrictEqual(minPlum.bodyBg, minSage.bodyBg);
    assert.notStrictEqual(minPlum.primaryBtnBg, minSage.primaryBtnBg);
    assert.ok(rgbContrast(minPlum.bodyColor, minPlum.bodyBg) >= 4.5);
    assert.ok(rgbContrast(minPlum.primaryBtnColor, minPlum.primaryBtnBg) >= 4.5);
    assert.ok(rgbContrast(minPlum.badgeSecColor, minPlum.badgeSecBg) >= 4.5);

    // 3. Publish change on Host A while Host B keeps warm-sand; invalid palette falls back to calm-sage
    clinicState[hostA].palette_id = 'ocean-trust';
    const hostAPublished = await inspectColors(`http://${hostA}:${sitePort}/`);
    assert.strictEqual(hostAPublished.palette, 'ocean-trust');
    assert.strictEqual(hostAPublished.primaryBtnBg, 'rgb(3, 105, 161)');

    const hostBPublished = await inspectColors(`http://${hostB}:${sitePort}/`);
    assert.strictEqual(hostBPublished.palette, 'warm-sand');
    assert.strictEqual(hostBPublished.bodyBg, 'rgb(250, 246, 240)');
    assert.strictEqual(hostBPublished.primaryBtnBg, 'rgb(180, 83, 9)');
    assert.ok(rgbContrast(hostBPublished.badgeSecColor, hostBPublished.badgeSecBg) >= 4.5);

    const invalidFallback = await inspectColors(`http://${hostA}:${sitePort}/preview?template=editorial&palette=toString`);
    assert.strictEqual(invalidFallback.palette, 'teal-emerald');
    assert.strictEqual(invalidFallback.primaryBtnBg, 'rgb(0, 92, 112)');

    const fcTeal = await inspectColors(`http://${hostA}:${sitePort}/preview?template=family-clinic&palette=teal-emerald`);
    assert.strictEqual(fcTeal.theme, 'family-clinic');
    assert.strictEqual(fcTeal.palette, 'teal-emerald');
    assert.strictEqual(fcTeal.bodyBg, 'rgb(247, 250, 252)');
    assert.strictEqual(fcTeal.cardBg, 'rgb(255, 255, 255)');
    assert.strictEqual(fcTeal.linkFocusOutline, 'rgb(0, 92, 112)');
    assert.ok(rgbContrast(fcTeal.bodyColor, fcTeal.bodyBg) >= 4.5);
    assert.ok(rgbContrast(fcTeal.bodyColor, fcTeal.cardBg) >= 4.5);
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
    await new Promise((resolve) => mockServer.close(resolve));
  }
});

test('P6-T05: Shell spacing ownership aligns header, main, and footer gutters and migrates all four card families', { skip: !CHROME_BIN }, async () => {
  const { safeInternalHref, safeMediaUrl } = await import('../src/templates/view-models.ts');
  assert.strictEqual(safeInternalHref('/courses/ok', '/courses'), '/courses/ok');
  assert.strictEqual(safeInternalHref('javascript:alert(1)', '/courses'), '/courses');
  assert.strictEqual(safeInternalHref('//evil.test/x', '/courses'), '/courses');
  assert.strictEqual(safeMediaUrl('/v1/public/media/b58e9fea-6465-40e2-a459-a9111a19b686/image'), '/v1/public/media/b58e9fea-6465-40e2-a459-a9111a19b686/image');
  assert.strictEqual(safeMediaUrl('https://evil.example/cover.png'), null);
  assert.strictEqual(safeMediaUrl('javascript:alert(1)'), null);

  const host = 'shell-owner.test';
  const validCoverId = 'b58e9fea-6465-40e2-a459-a9111a19b686';
  const workshopId = '11111111-1111-1111-1111-111111111111';

  const mockServer = http.createServer((req, res) => {
    const reqUrl = new URL(req.url, `http://${req.headers.host}`);
    res.setHeader('Content-Type', 'application/json');
    if (reqUrl.pathname === '/v1/public/site') {
      return res.end(JSON.stringify({
        name: 'مرکز هم‌تراز',
        title: 'کلینیک تخصصی هم‌تراز',
        description: 'ارائه خدمات مشاوره',
        phone: '۰۲۱-۴۴۴۴۵۵۵۵',
        address: 'تهران، خیابان شریعتی',
        template_id: 'editorial',
        template_version: '1.0.0',
        palette_id: 'stitch-editorial',
        theme_radius: 'md',
        theme_scale: 'md',
      }));
    }
    if (reqUrl.pathname === '/v1/public/courses') {
      return res.end(JSON.stringify([
        {
          id: 'c-with-cover',
          slug: 'course-with-cover',
          title: 'دوره با تصویر جلد',
          instructor_name: 'دکتر شریفی',
          price_rials: 1500000,
          lessons_count: 4,
          status: 'published',
          cover_media_id: validCoverId,
        },
        {
          id: 'c-no-cover',
          slug: 'course-no-cover',
          title: 'دوره بدون تصویر جلد',
          instructor_name: 'دکتر کریمی',
          price_rials: 0,
          lessons_count: 2,
          status: 'published',
          cover_url: 'https://unscreened.example/bad.png',
        },
      ]));
    }
    if (reqUrl.pathname === '/v1/public/workshops') {
      return res.end(JSON.stringify([
        {
          id: workshopId,
          title: 'کارگاه مهارت‌های زندگی',
          instructor_name: 'دکتر شریفی',
          starts_at: '2027-06-10T10:00:00Z',
          ends_at: '2027-06-10T13:00:00Z',
          location: 'تهران',
          price_rials: 500000,
          remaining_capacity: 6,
          is_registration_open: true,
        },
      ]));
    }
    if (reqUrl.pathname === '/v1/public/blog') {
      return res.end(JSON.stringify([
        {
          id: 'b-no-cover',
          slug: 'post-no-cover',
          title: 'مقاله بدون تصویر',
          seo_description: 'توضیح کوتاه مقاله',
          published_at: '2026-11-20T10:00:00Z',
          category: 'روابط',
          status: 'published',
        },
      ]));
    }
    if (reqUrl.pathname === '/v1/public/therapists') {
      return res.end(JSON.stringify([]));
    }
    res.statusCode = 404;
    res.end(JSON.stringify({ code: 'NOT_FOUND' }));
  });

  mockServer.listen(0, '127.0.0.1');
  await once(mockServer, 'listening');
  const apiPort = mockServer.address().port;

  const portSrv = http.createServer();
  portSrv.listen(0, '127.0.0.1');
  await once(portSrv, 'listening');
  const sitePort = portSrv.address().port;
  await new Promise((r) => portSrv.close(r));

  const dbgPortSrv = http.createServer();
  dbgPortSrv.listen(0, '127.0.0.1');
  await once(dbgPortSrv, 'listening');
  const dbgPort = dbgPortSrv.address().port;
  await new Promise((r) => dbgPortSrv.close(r));

  const child = spawn('node', ['./dist/server/entry.mjs'], {
    cwd: siteDir,
    env: {
      ...process.env,
      PORT: String(sitePort),
      HOST: '127.0.0.1',
      INTERNAL_API_URL: `http://127.0.0.1:${apiPort}`,
    },
    stdio: ['ignore', 'pipe', 'pipe'],
  });

  const profileDir = await mkdtemp(join(tmpdir(), 'psy-p6-t05-chrome-'));
  const chrome = spawn(CHROME_BIN, [
    '--headless=new',
    '--no-sandbox',
    '--disable-gpu',
    `--host-resolver-rules=MAP ${host} 127.0.0.1`,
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
      setTimeout(() => reject(new Error('timeout waiting for site server')), 8000);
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

    const inspectShellAndCards = async (path, width, height) => {
      await cdp('Emulation.setDeviceMetricsOverride', {
        width, height, deviceScaleFactor: 1, mobile: width < 640,
      });
      await cdp('Page.navigate', { url: `http://${host}:${sitePort}${path}` });
      for (let i = 0; i < 50; i++) {
        if (await evalJs('document.readyState') === 'complete') break;
        await delay(50);
      }
      return evalJs(`(() => {
        const shell = document.querySelector('.template-shell');
        const headerBox = document.querySelector('header .site-container')?.getBoundingClientRect();
        const mainBox = document.querySelector('main .site-container')?.getBoundingClientRect();
        const footerBox = document.querySelector('footer .site-container')?.getBoundingClientRect();
        const cards = [...document.querySelectorAll('main article.card')];
        const placeholders = [...document.querySelectorAll('main article.card [data-card-media-placeholder]')];
        const cardHrefs = [...document.querySelectorAll('main article.card a[href]')].map(a => a.getAttribute('href'));
        const imgSrcs = [...document.querySelectorAll('main article.card img')].map(img => img.getAttribute('src'));
        return {
          dir: document.documentElement.getAttribute('dir'),
          owner: shell?.getAttribute('data-shell-spacing-owner'),
          h1Count: document.querySelectorAll('main h1').length,
          landmarks: {
            header: Boolean(document.querySelector('header')),
            nav: Boolean(document.querySelector('nav')),
            main: Boolean(document.querySelector('main')),
            footer: Boolean(document.querySelector('footer')),
          },
          overflowX: document.documentElement.scrollWidth > window.innerWidth,
          headerRect: headerBox ? { left: Math.round(headerBox.left), right: Math.round(headerBox.right), width: Math.round(headerBox.width) } : null,
          mainRect: mainBox ? { left: Math.round(mainBox.left), right: Math.round(mainBox.right), width: Math.round(mainBox.width) } : null,
          footerRect: footerBox ? { left: Math.round(footerBox.left), right: Math.round(footerBox.right), width: Math.round(footerBox.width) } : null,
          cardCount: cards.length,
          placeholderHeights: placeholders.map(el => Math.round(el.getBoundingClientRect().height)),
          placeholderHidden: placeholders.every(el => el.getAttribute('aria-hidden') === 'true'),
          cardHrefs,
          imgSrcs,
        };
      })()`);
    };

    for (const templateId of ['family-clinic', 'minimal', 'clinical', 'mobile-app', 'editorial']) {
      for (const [w, h] of [[1440, 900], [390, 844]]) {
        const res = await inspectShellAndCards(`/preview?template=${templateId}`, w, h);
        assert.strictEqual(res.dir, 'rtl', `${templateId} @ ${w}px must stay RTL`);
        assert.strictEqual(res.owner, 'template-shell', `${templateId} @ ${w}px must declare shell spacing owner`);
        assert.strictEqual(res.h1Count, 1, `${templateId} @ ${w}px must render one h1`);
        assert.deepStrictEqual(res.landmarks, { header: true, nav: true, main: true, footer: true });
        assert.strictEqual(res.overflowX, false, `${templateId} @ ${w}px must not overflow horizontally`);
        assert.ok(res.headerRect && res.mainRect && res.footerRect, `${templateId} @ ${w}px must have .site-container in header, main, footer`);
        assert.ok(Math.abs(res.headerRect.left - res.mainRect.left) <= 1, `${templateId} @ ${w}px header/main left alignment`);
        assert.ok(Math.abs(res.headerRect.right - res.mainRect.right) <= 1, `${templateId} @ ${w}px header/main right alignment`);
        assert.ok(Math.abs(res.headerRect.width - res.footerRect.width) <= 1, `${templateId} @ ${w}px header/footer width alignment`);
        // 2 courses + 1 workshop + 1 blog post = 4 semantic <article class="card">
        assert.strictEqual(res.cardCount, 4, `${templateId} must render 4 semantic <article class="card"> elements`);
        // 3 items lack valid cover images -> all 3 families render empty-media placeholder uniformly
        assert.strictEqual(res.placeholderHeights.length, 3, `${templateId} must render 3 empty-media placeholders across Course, Workshop, Blog cards`);
        assert.ok(res.placeholderHeights.every((ph) => ph > 0), `${templateId} placeholders must keep non-zero aspect-video height`);
        assert.strictEqual(res.placeholderHidden, true);
        assert.deepStrictEqual(res.imgSrcs, [`/v1/public/media/${validCoverId}/image`]);
        assert.ok(res.cardHrefs.includes('/courses/course-with-cover'));
        assert.ok(res.cardHrefs.includes('/courses/course-no-cover'));
        assert.ok(res.cardHrefs.includes(`/workshops/${workshopId}`));
        assert.ok(res.cardHrefs.includes('/blog/post-no-cover'));
      }
    }

    for (const route of ['/', '/courses', '/workshops', '/blog', '/booking']) {
      const res = await inspectShellAndCards(route, 1440, 900);
      assert.strictEqual(res.overflowX, false, `${route} must not overflow`);
      assert.ok(Math.abs(res.headerRect.left - res.mainRect.left) <= 1, `${route} header/main left alignment`);
      assert.ok(Math.abs(res.headerRect.width - res.mainRect.width) <= 1, `${route} header/main width alignment`);
      assert.ok(Math.abs(res.headerRect.width - res.footerRect.width) <= 1, `${route} header/footer width alignment`);
    }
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
    await new Promise((resolve) => mockServer.close(resolve));
  }
});

test('P6-T07: Theme manifest, CSS, Astro registry, /api/templates parity and SSR version resolution', async () => {
  const { readFileSync } = await import('node:fs');
  const { resolveTemplateMetaWithVersion } = await import('@psychology/ui');
  const manifest = JSON.parse(
    readFileSync(new URL('../../../packages/contracts/psychology/theme-manifest.json', import.meta.url), 'utf8')
  );

  assert.deepStrictEqual(
    TEMPLATE_CATALOG.map((t) => ({ id: t.id, version: t.version, daisy_theme: t.daisyTheme })),
    manifest.templates
  );
  for (const tpl of manifest.templates) {
    const css = readFileSync(new URL(`../src/templates/${tpl.id}/theme.css`, import.meta.url), 'utf8');
    assert.match(
      css,
      new RegExp(`\\[data-theme=["']?${tpl.daisy_theme}["']?\\]`),
      `theme.css for ${tpl.id} must declare [data-theme="${tpl.daisy_theme}"]`
    );
  }

  // Direct catalog version resolution checks
  assert.strictEqual(resolveTemplateMetaWithVersion('editorial', '1.0.0').versionStatus, 'current');
  assert.strictEqual(resolveTemplateMetaWithVersion('editorial', '0.9.0').versionStatus, 'upgraded');
  assert.strictEqual(resolveTemplateMetaWithVersion('editorial', '0.9.0').activeVersion, '1.0.0');
  assert.strictEqual(resolveTemplateMetaWithVersion('legacy-v0', '0.9.0').resolvedId, 'family-clinic');
  assert.strictEqual(resolveTemplateMetaWithVersion('legacy-v0', '0.9.0').versionStatus, 'fallback');
  assert.strictEqual(resolveTemplateMetaWithVersion('toString', '1.0.0').resolvedId, 'family-clinic');
  assert.strictEqual(resolveTemplateMetaWithVersion('toString', '1.0.0').versionStatus, 'fallback');

  let siteConfig = {
    name: 'مرکز نسخه',
    title: 'کلینیک نسخه',
    description: 'تست رفتار نسخه قالب',
    template_id: 'editorial',
    template_version: '1.0.0',
    palette_id: 'stitch-editorial',
    theme_radius: 'md',
    theme_scale: 'md',
  };

  const mockServer = http.createServer((req, res) => {
    const pathname = new URL(req.url, `http://${req.headers.host}`).pathname;
    res.setHeader('Content-Type', 'application/json');
    if (pathname === '/v1/public/site') return res.end(JSON.stringify(siteConfig));
    if (['/v1/public/courses', '/v1/public/workshops', '/v1/public/blog'].includes(pathname)) {
      return res.end(JSON.stringify([]));
    }
    res.statusCode = 404;
    res.end(JSON.stringify({ code: 'NOT_FOUND' }));
  });
  mockServer.listen(0, '127.0.0.1');
  await once(mockServer, 'listening');
  const apiPort = mockServer.address().port;

  const portSrv = http.createServer();
  portSrv.listen(0, '127.0.0.1');
  await once(portSrv, 'listening');
  const sitePort = portSrv.address().port;
  await new Promise((r) => portSrv.close(r));

  const child = spawn('node', ['./dist/server/entry.mjs'], {
    cwd: siteDir,
    env: {
      ...process.env,
      PORT: String(sitePort),
      HOST: '127.0.0.1',
      INTERNAL_API_URL: `http://127.0.0.1:${apiPort}`,
    },
    stdio: ['ignore', 'pipe', 'pipe'],
  });

  try {
    await new Promise((resolve, reject) => {
      child.stdout.on('data', (data) => {
        if (data.toString().includes('Server listening')) resolve();
      });
      child.on('error', reject);
      setTimeout(() => reject(new Error('timeout waiting for site server')), 6000);
    });

    // 1. /api/templates matches theme-manifest.json
    const apiRes = await fetch(`http://127.0.0.1:${sitePort}/api/templates`);
    assert.strictEqual(apiRes.status, 200);
    const apiTemplates = await apiRes.json();
    assert.deepStrictEqual(
      apiTemplates.map((t) => ({ id: t.id, version: t.meta.version, daisy_theme: t.meta.daisyTheme })),
      manifest.templates
    );

    // 2. Current matching pair
    const currentRes = await fetchOnHost(`http://127.0.0.1:${sitePort}/`, { headers: { Host: 'ver.test' } });
    const currentHtml = await currentRes.text();
    assert.match(currentHtml, /data-theme="editorial"/);
    assert.match(currentHtml, /data-template-version="1\.0\.0"/);
    assert.match(currentHtml, /data-template-version-status="current"/);

    // 3. Legacy/stale persisted version on supported template upgrades cleanly to active implementation
    siteConfig = { ...siteConfig, template_id: 'editorial', template_version: '0.9.0' };
    const upgradedRes = await fetchOnHost(`http://127.0.0.1:${sitePort}/`, { headers: { Host: 'ver.test' } });
    const upgradedHtml = await upgradedRes.text();
    assert.match(upgradedHtml, /data-theme="editorial"/);
    assert.match(upgradedHtml, /data-template-version="1\.0\.0"/);
    assert.match(upgradedHtml, /data-template-version-status="upgraded"/);

    // 4. Preview with explicit valid template renders active version as current even if persisted site version is stale
    const previewValid = await fetchOnHost(`http://127.0.0.1:${sitePort}/preview?template=clinical`, {
      headers: { Host: 'ver.test' },
    });
    const previewValidHtml = await previewValid.text();
    assert.match(previewValidHtml, /data-theme="clinical"/);
    assert.match(previewValidHtml, /data-template-version="1\.0\.0"/);
    assert.match(previewValidHtml, /data-template-version-status="current"/);

    // 5. Unknown template_id + version falls back safely to family-clinic
    siteConfig = { ...siteConfig, template_id: 'unknown-v2', template_version: '2.0.0' };
    const fallbackRes = await fetchOnHost(`http://127.0.0.1:${sitePort}/`, { headers: { Host: 'ver.test' } });
    const fallbackHtml = await fallbackRes.text();
    assert.match(fallbackHtml, /data-theme="family-clinic"/);
    assert.match(fallbackHtml, /data-template-version="1\.0\.0"/);
    assert.match(fallbackHtml, /data-template-version-status="fallback"/);

    // 6. Preview with unknown/prototype template falls back safely to family-clinic
    const previewFallback = await fetchOnHost(`http://127.0.0.1:${sitePort}/preview?template=toString`, {
      headers: { Host: 'ver.test' },
    });
    const previewFallbackHtml = await previewFallback.text();
    assert.match(previewFallbackHtml, /data-theme="family-clinic"/);
    assert.match(previewFallbackHtml, /data-template-version="1\.0\.0"/);
    assert.match(previewFallbackHtml, /data-template-version-status="fallback"/);
  } finally {
    child.kill('SIGTERM');
    await new Promise((resolve) => mockServer.close(resolve));
  }
});

test('Family-clinic template renders therapists with next slot, Bento cards, trust stats, zero-JS hero bar, and pre-selects mode on /booking', async () => {
  const therapistId = '11111111-1111-4000-8000-000000000077';
  const mockServer = http.createServer((req, res) => {
    const pathname = new URL(req.url, `http://${req.headers.host}`).pathname;
    res.setHeader('Content-Type', 'application/json');
    if (pathname === '/v1/public/site') {
      return res.end(JSON.stringify({
        name: 'کلینیک خانواده ایرانی',
        title: 'فضایی امن برای آرامش خانواده و گفتگوی بی‌قضاوت',
        description: 'مشاوره حضوری و آنلاین',
        phone: '۰۲۱-۸۸۹۹۷۷۶۶',
        address: 'تهران، خیابان ولیعصر',
        template_id: 'family-clinic',
        template_version: '1.0.0',
        palette_id: 'teal-emerald',
        theme_radius: 'md',
        theme_scale: 'md',
        home_profile: {
          introduction: 'معرفی کلینیک نمونه',
          specialty_cards: [
            { title: 'زوج‌درمانی', icon: 'couple', topic: 'family', featured: true, tags: ['EFT'] },
            { title: 'مشاوره فردی', icon: 'individual', topic: 'individual' },
          ],
          stats: [
            { value: '+۱۲٬۰۰۰', label: 'جلسه موفق' },
            { value: '۹۶٪', label: 'رضایت مراجعین' },
          ],
        },
      }));
    }
    if (pathname === '/v1/public/therapists') {
      return res.end(JSON.stringify([
        {
          id: therapistId,
          name: 'دکتر مریم رضایی',
          slug: 'dr-rezaei',
          title: 'زوج‌درمانگر',
          session_duration_minutes: 45,
          specialty_category: 'family',
          supports_online: true,
          next_available_slot_at: '2027-05-01T14:00:00Z',
        },
      ]));
    }
    if (pathname.endsWith('/slots')) {
      return res.end(JSON.stringify([]));
    }
    if (['/v1/public/courses', '/v1/public/workshops', '/v1/public/blog'].includes(pathname)) {
      return res.end(JSON.stringify([]));
    }
    return res.writeHead(404).end(JSON.stringify({ code: 'NOT_FOUND' }));
  });
  mockServer.listen(0, '127.0.0.1');
  await once(mockServer, 'listening');
  const apiPort = mockServer.address().port;

  const portSrv = http.createServer();
  portSrv.listen(0, '127.0.0.1');
  await once(portSrv, 'listening');
  const sitePort = portSrv.address().port;
  await new Promise((r) => portSrv.close(r));

  const child = spawn('node', ['./dist/server/entry.mjs'], {
    cwd: siteDir,
    env: {
      ...process.env,
      PORT: String(sitePort),
      HOST: '127.0.0.1',
      INTERNAL_API_URL: `http://127.0.0.1:${apiPort}`,
    },
    stdio: ['ignore', 'pipe', 'pipe'],
  });

  try {
    await new Promise((resolve, reject) => {
      child.stdout.on('data', (data) => {
        if (data.toString().includes('Server listening')) resolve();
      });
      child.on('error', reject);
      setTimeout(() => reject(new Error('timeout waiting for site server')), 6000);
    });

    const homeRes = await fetchOnHost(`http://127.0.0.1:${sitePort}/`, { headers: { Host: 'clinic.test' } });
    assert.strictEqual(homeRes.status, 200);
    const homeHtml = await homeRes.text();
    assert.match(homeHtml, /data-theme="family-clinic"/);
    assert.match(homeHtml, /data-palette="teal-emerald"/);
    assert.match(homeHtml, /id="specialties-heading"/);
    assert.match(homeHtml, /id="therapists-heading"/);
    assert.match(homeHtml, /id="about-heading"/);
    assert.match(homeHtml, /دکتر مریم رضایی/);
    assert.match(homeHtml, /نوبت خالی:/);
    assert.match(homeHtml, /\+۱۲٬۰۰۰/);
    assert.match(homeHtml, /action="\/booking"/);

    const bookingRes = await fetchOnHost(`http://127.0.0.1:${sitePort}/booking?topic=family&mode=online`, {
      headers: { Host: 'clinic.test' },
    });
    assert.strictEqual(bookingRes.status, 200);
    const bookingHtml = await bookingRes.text();
    assert.match(bookingHtml, /شیوه برگزاری جلسه/);
    assert.match(bookingHtml, /آنلاین \(تصویری \/ صوتی\)/);
  } finally {
    child.kill('SIGTERM');
    await new Promise((resolve) => mockServer.close(resolve));
  }
});

test('About and contact routes render multi-tenant contact channels safely with zero JS and no sample leaks', async () => {
  const { safeExternalHref, safeWhatsappHref } = await import('../src/templates/view-models.ts');
  assert.strictEqual(safeExternalHref('https://waze.com/ul?ll=35.7,51.4', ['waze.com']), 'https://waze.com/ul?ll=35.7,51.4');
  assert.strictEqual(safeExternalHref('javascript:alert(1)', ['waze.com']), null);
  assert.strictEqual(safeExternalHref('http://waze.com/ul', ['waze.com']), null);
  assert.strictEqual(safeExternalHref('https://evil.example/ul', ['waze.com']), null);
  assert.strictEqual(safeWhatsappHref('۰۹۹۰۵۷۵۸۵۹۰'), 'https://wa.me/989905758590');
  assert.strictEqual(safeWhatsappHref('https://wa.me/989121112233'), 'https://wa.me/989121112233');
  assert.strictEqual(safeWhatsappHref('https://evil.example/wa'), null);

  const aboutMediaId = 'b58e9fea-6465-40e2-a459-a9111a19b686';
  const mockServer = http.createServer((req, res) => {
    const reqUrl = new URL(req.url, `http://${req.headers.host}`);
    const host = (req.headers.host || '').split(':')[0];
    res.setHeader('Content-Type', 'application/json');
    if (reqUrl.pathname === '/v1/public/site') {
      if (host === 'about-a.test') {
        return res.end(JSON.stringify({
          name: 'کلینیک الف',
          title: 'درباره کلینیک الف',
          description: 'معرفی رسمی کلینیک الف',
          phone: '۰۲۱-۷۷۶۶۵۵۴۴',
          address: 'اصفهان، خیابان چهارباغ',
          primary_color: '#005C70',
          template_id: 'family-clinic',
          template_version: '1.0.0',
          palette_id: 'teal-emerald',
          theme_radius: 'md',
          theme_scale: 'md',
          home_profile: {
            about_media_id: aboutMediaId,
            office_hours: 'شنبه تا چهارشنبه ۱۰ تا ۱۸',
            mobile_phone: '۰۹۱۳۱۱۱۲۲۳۳',
            whatsapp: 'https://wa.me/989131112233',
            about_hero_badge: 'همراه آرامش اصفهان',
            working_days_badge: 'با هماهنگی قبلی',
            address_hint: 'دسترسی آسان مترو',
            waze_url: 'https://waze.com/ul/clinic-a',
            google_maps_url: 'https://maps.google.com/?q=Isfahan',
            neshan_url: 'https://nshn.ir/clinic-a',
            credentials: ['دارای پروانه رسمی الف'],
          },
        }));
      }
      if (host === 'about-b.test') {
        return res.end(JSON.stringify({
          name: 'کلینیک ب',
          title: 'درباره کلینیک ب',
          description: 'معرفی کلینیک ب',
          phone: '۰۵۱-۳۳۲۲۱۱۰۰',
          address: 'مشهد، بلوار وکیل‌آباد',
          primary_color: '#005C70',
          template_id: 'family-clinic',
          template_version: '1.0.0',
          palette_id: 'teal-emerald',
          theme_radius: 'md',
          theme_scale: 'md',
        }));
      }
    }
    if (reqUrl.pathname === '/v1/public/courses' || reqUrl.pathname === '/v1/public/workshops' || reqUrl.pathname === '/v1/public/blog') {
      return res.end(JSON.stringify([]));
    }
    return res.writeHead(404).end(JSON.stringify({ code: 'NOT_FOUND' }));
  });
  mockServer.listen(0, '127.0.0.1');
  await once(mockServer, 'listening');
  const apiPort = mockServer.address().port;

  const portSrv = http.createServer();
  portSrv.listen(0, '127.0.0.1');
  await once(portSrv, 'listening');
  const sitePort = portSrv.address().port;
  await new Promise((r) => portSrv.close(r));

  const child = spawn('node', ['./dist/server/entry.mjs'], {
    cwd: siteDir,
    env: {
      ...process.env,
      PORT: String(sitePort),
      HOST: '127.0.0.1',
      INTERNAL_API_URL: `http://127.0.0.1:${apiPort}`,
    },
    stdio: ['ignore', 'pipe', 'pipe'],
  });

  try {
    await new Promise((resolve, reject) => {
      child.stdout.on('data', (data) => {
        if (data.toString().includes('Server listening')) resolve();
      });
      child.on('error', reject);
      setTimeout(() => reject(new Error('timeout waiting for site server')), 6000);
    });

    const aboutARes = await fetchOnHost(`http://127.0.0.1:${sitePort}/about`, { headers: { Host: 'about-a.test' } });
    assert.strictEqual(aboutARes.status, 200);
    assert.match(aboutARes.headers.get('cache-control') || '', /s-maxage=3600/);
    const aboutAHtml = await aboutARes.text();
    assert.match(aboutAHtml, /درباره و تماس با .*کلینیک الف/);
    assert.match(aboutAHtml, /۰۹۱۳۱۱۱۲۲۳۳/);
    assert.match(aboutAHtml, /https:\/\/wa\.me\/989131112233/);
    assert.match(aboutAHtml, /https:\/\/waze\.com\/ul\/clinic-a/);
    assert.match(aboutAHtml, /https:\/\/nshn\.ir\/clinic-a/);
    assert.match(aboutAHtml, /\/v1\/public\/media\/b58e9fea-6465-40e2-a459-a9111a19b686\/image/);
    assert.doesNotMatch(aboutAHtml, /<script\b/i);
    assert.doesNotMatch(aboutAHtml, /clinic-map\.jpg|۰۹۹۰۵۷۵۸۵۹۰/);

    const aboutBRes = await fetchOnHost(`http://127.0.0.1:${sitePort}/about`, { headers: { Host: 'about-b.test' } });
    assert.strictEqual(aboutBRes.status, 200);
    const aboutBHtml = await aboutBRes.text();
    assert.match(aboutBHtml, /کلینیک ب/);
    assert.doesNotMatch(aboutBHtml, /کلینیک الف|۰۹۱۳۱۱۱۲۲۳۳|nshn\.ir\/clinic-a|clinic-map\.jpg|۰۹۹۰۵۷۵۸۵۹۰/);

    const contactRes = await fetchOnHost(`http://127.0.0.1:${sitePort}/contact`, {
      headers: { Host: 'about-a.test' },
      redirect: 'manual',
    });
    assert.strictEqual(contactRes.status, 301);
    assert.strictEqual(contactRes.headers.get('location'), '/about');

    const sitemapRes = await fetchOnHost(`http://127.0.0.1:${sitePort}/sitemap.xml`, { headers: { Host: 'about-a.test' } });
    assert.strictEqual(sitemapRes.status, 200);
    const sitemapXml = await sitemapRes.text();
    assert.match(sitemapXml, /https:\/\/about-a\.test\/about/);
  } finally {
    child.kill('SIGTERM');
    await new Promise((resolve) => mockServer.close(resolve));
  }
});
