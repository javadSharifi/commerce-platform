import type { APIRoute } from 'astro';
import { readBlogIndex } from '../lib/blog.js';
import { readEducation } from '../lib/education.js';
import { fetchPublicSiteResult, getApiBaseUrl, publicRequestHost, publicSiteClient } from '../lib/site.js';

const SITEMAP_DEADLINE_MS = 2000;

function escapeXml(value: string): string {
  return value
    .replaceAll('&', '&amp;')
    .replaceAll('<', '&lt;')
    .replaceAll('>', '&gt;')
    .replaceAll('"', '&quot;')
    .replaceAll("'", '&apos;');
}

export const GET: APIRoute = async ({ request }) => {
  const host = publicRequestHost(request);
  const deadline = AbortSignal.timeout(SITEMAP_DEADLINE_MS);
  const profile = await fetchPublicSiteResult(request, { signal: deadline });
  if (!profile.ok || !host) {
    return new Response(null, {
      status: profile.ok ? 404 : profile.status,
      headers: { 'Cache-Control': 'private, no-store' },
    });
  }

  const local = host === 'localhost' || host === '127.0.0.1';
  const baseUrl = local ? `http://${request.headers.get('host')}` : `https://${host}`;
  const api = publicSiteClient(request, { signal: deadline });
  const offlineFixture = !getApiBaseUrl() && (process.env.HOST === '127.0.0.1' || import.meta.env.DEV);
  if ((!api && !offlineFixture) || deadline.aborted) {
    return new Response(null, {
      status: 503,
      headers: { 'Cache-Control': 'private, no-store' },
    });
  }

  const [courseList, workshopList, blog] = api
    ? await Promise.all([
        readEducation('sitemap courses', () => api.listPublicCourses()),
        readEducation('sitemap workshops', () => api.listPublicWorkshops()),
        readBlogIndex(request, { signal: deadline }),
      ])
    : [
        { status: 404 as const, data: undefined },
        { status: 404 as const, data: undefined },
        { posts: [], unavailable: false },
      ];
  if (api && (deadline.aborted || courseList.status === 503 || workshopList.status === 503 || blog.unavailable)) {
    return new Response(null, {
      status: 503,
      headers: { 'Cache-Control': 'private, no-store' },
    });
  }

  const courses = (courseList.data ?? []).filter((course) => !('status' in course) || course.status === 'published');
  const workshops = workshopList.data ?? [];
  const partial = !Array.isArray(courseList.data) || !Array.isArray(workshopList.data);

  interface SitemapUrl {
    loc: string;
    priority: string;
    changefreq: string;
    lastmod?: string;
  }

  const staticUrls: SitemapUrl[] = [
    { loc: `${baseUrl}/`, priority: '1.0', changefreq: 'daily' },
    { loc: `${baseUrl}/about`, priority: '0.8', changefreq: 'weekly' },
    { loc: `${baseUrl}/therapists`, priority: '0.9', changefreq: 'daily' },
    { loc: `${baseUrl}/courses`, priority: '0.9', changefreq: 'daily' },
    { loc: `${baseUrl}/workshops`, priority: '0.9', changefreq: 'daily' },
    { loc: `${baseUrl}/blog`, priority: '0.9', changefreq: 'daily' },
    { loc: `${baseUrl}/booking`, priority: '0.9', changefreq: 'daily' },
  ];

  const courseUrls: SitemapUrl[] = courses.map((course) => ({
    loc: `${baseUrl}/courses/${encodeURIComponent(course.slug)}`,
    lastmod: course.published_at ? new Date(course.published_at).toISOString().split('T')[0] : undefined,
    priority: '0.8',
    changefreq: 'weekly',
  }));

  const workshopUrls: SitemapUrl[] = workshops.map((ws) => ({
    loc: `${baseUrl}/workshops/${encodeURIComponent(ws.id)}`,
    priority: '0.8',
    changefreq: 'weekly',
  }));

  const blogUrls: SitemapUrl[] = blog.posts.map((post) => ({
    loc: `${baseUrl}/blog/${encodeURIComponent(post.slug)}`,
    lastmod: post.published_at ? new Date(post.published_at).toISOString().split('T')[0] : undefined,
    priority: '0.8',
    changefreq: 'weekly',
  }));

  const allUrls: SitemapUrl[] = [
    ...staticUrls,
    ...courseUrls,
    ...workshopUrls,
    ...blogUrls,
  ];

  const xml = `<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
${allUrls
  .map(
    (u) => `  <url>
    <loc>${escapeXml(u.loc)}</loc>
    <changefreq>${u.changefreq}</changefreq>
    <priority>${u.priority}</priority>${u.lastmod ? `\n    <lastmod>${u.lastmod}</lastmod>` : ''}
  </url>`
  )
  .join('\n')}
</urlset>`.trim();

  return new Response(xml, {
    status: 200,
    headers: {
      'Content-Type': 'application/xml; charset=utf-8',
      'Cache-Control': partial ? 'private, no-store' : 'public, max-age=3600',
    },
  });
};
