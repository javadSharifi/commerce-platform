import test from 'node:test';
import assert from 'node:assert';
import http from 'node:http';
import { once } from 'node:events';
import { spawn } from 'node:child_process';

test('psychology-admin SSR renders Button component from @psychology/ui', async () => {
  const api = http.createServer((req, res) => {
    res.setHeader('Content-Type', 'application/json');
    if (req.url === '/v1/admin/auth/me') {
      return res.end(JSON.stringify({
        user: { id: 'u-1', full_name: 'دکتر رفیعی', email: 'rafiee@example.com' },
        memberships: [{ id: 'm-1', tenant_id: 't-1', tenant_name: 'کلینیک مهر', tenant_slug: 'mehr', role: 'owner' }],
      }));
    }
    if (req.url === '/v1/admin/reports/metrics') {
      return res.end(JSON.stringify({
        tenant_id: 't-1',
        generated_at: '2026-11-26T12:00:00Z',
        workshops: { total_workshops: 0, published_workshops: 0, draft_workshops: 0, closed_workshops: 0, cancelled_workshops: 0, total_registrations: 0, confirmed_registrations: 0, pending_registrations: 0, cancelled_registrations: 0 },
        booking: { active_therapists: 0, total_slots: 0, available_slots: 0, booked_slots: 0, held_slots: 0, total_appointments: 0, confirmed_appointments: 0, pending_appointments: 0, completed_appointments: 0, cancelled_appointments: 0 },
        courses: { total_courses: 0, published_courses: 0, draft_courses: 0, archived_courses: 0, total_lessons: 0, total_entitlements: 0, active_entitlements: 0, revoked_entitlements: 0, pending_entitlements: 0 },
        financial: { total_purchases: 0, completed_purchases: 0, pending_purchases: 0, failed_purchases: 0, refund_required_purchases: 0, refunded_purchases: 0, gross_revenue_rials: 0, total_refunded_rials: 0, net_revenue_rials: 0, workshop_revenue_rials: 0, course_revenue_rials: 0 },
        payment_attempts: { total_attempts: 0, initiated_attempts: 0, verified_attempts: 0, failed_attempts: 0 },
        media: { total_assets: 0, total_bytes: 0, storage_quota_bytes: 10737418240, usage_percentage_permille: 0, usage_percentage: 0, public_bytes: 0, course_private_bytes: 0, video_count: 0, audio_count: 0, image_count: 0 },
      }));
    }
    res.statusCode = 404;
    res.end('{}');
  });
  api.listen(0, '127.0.0.1');
  await once(api, 'listening');
  const apiPort = api.address().port;

  const port = 4401;
  const child = spawn('node', ['./dist/server/entry.mjs'], {
    env: { ...process.env, PORT: String(port), HOST: '127.0.0.1', INTERNAL_API_URL: `http://127.0.0.1:${apiPort}` },
    stdio: ['ignore', 'pipe', 'pipe'],
  });

  try {
    // Wait for server to start listening
    await new Promise((resolve, reject) => {
      child.stdout.on('data', (data) => {
        if (data.toString().includes('Server listening')) {
          resolve();
        }
      });
      child.on('error', reject);
      setTimeout(() => reject(new Error('timeout waiting for server to start')), 5000);
    });

    const res = await fetch(`http://127.0.0.1:${port}/`, {
      headers: {
        Cookie: 'session_token=test-token',
      },
    });
    assert.strictEqual(res.status, 200);
    const html = await res.text();
    assert.match(html, /<button/);
    assert.match(html, /btn-primary/);
    assert.match(html, /تنظیمات و دامنه مطب/);
    assert.match(html, /دکتر رفیعی/);
  } finally {
    child.kill('SIGTERM');
    await new Promise((resolve) => api.close(resolve));
  }
});
