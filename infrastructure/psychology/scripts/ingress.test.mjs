import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { randomUUID } from 'node:crypto';
import http from 'node:http';
import { fileURLToPath } from 'node:url';
import { setTimeout as delay } from 'node:timers/promises';
import test from 'node:test';

const config = fileURLToPath(new URL('../Caddyfile', import.meta.url));
const composeFile = fileURLToPath(new URL('../docker-compose.yml', import.meta.url));
const { DOCKER_CONTEXT: context, DOCKER_HOST: host, DOCKER_TLS: _tls, DOCKER_TLS_VERIFY: _tlsVerify, ...dockerEnv } = process.env;
const dockerOptions = { env: dockerEnv, encoding: 'utf8', timeout: 30000, stdio: ['ignore', 'pipe', 'pipe'] };

function localDocker() {
  const endpoint = (!context && host) || execFileSync('docker', [
    'context', 'inspect', ...(context ? [context] : []), '--format', '{{.Endpoints.docker.Host}}',
  ], dockerOptions).trim();
  if (!/^unix:\/\/\/[^\r\n\0]+$/.test(endpoint)) {
    throw new Error('The ingress fixture requires a local Docker Unix socket.');
  }
  return (...args) => execFileSync('docker', ['--host', endpoint, ...args], dockerOptions).trim();
}
const upstream = `
  import http from 'node:http';
  for (const [port, origin] of [[8080, 'api'], [4321, 'admin'], [4322, 'site']]) {
    http.createServer((req, res) => {
      const html = origin === 'site' && !req.url.startsWith('/_astro/');
      res.writeHead(Number(req.headers['fixture-status'] || 200), {
        'Content-Type': html ? 'text/html; charset=utf-8' : 'application/json',
        'Cache-Control': 'public, s-maxage=3600',
      });
      res.end(JSON.stringify({ origin, url: req.url, headers: req.headers }));
    }).listen(port, '0.0.0.0');
  }
`;

test('Compose publishes web traffic only on Caddy', () => {
  const { services } = JSON.parse(execFileSync('docker',
    ['compose', '-f', composeFile, 'config', '--format', 'json'], {
      ...dockerOptions,
      env: {
        ...dockerEnv,
        DB_ADMIN_PASSWORD: 'fixture', DB_APP_PASSWORD: 'fixture',
        DB_LOOKUP_PASSWORD: 'fixture', DB_WORKER_PASSWORD: 'fixture',
        DATABASE_URL: 'postgres://app_user:fixture@postgres/fixture', SESSION_SECRET: 'fixture',
      },
    }));
  for (const [name, service] of Object.entries(services)) {
    if (name === 'caddy') {
      assert.deepEqual(service.ports.map(({ target }) => Number(target)).sort((a, b) => a - b), [80, 443]);
    } else if (name === 'postgres') {
      assert.ok(service.ports.every(({ host_ip }) => host_ip === '127.0.0.1'));
    } else {
      assert.equal(service.network_mode, undefined, name);
      assert.deepEqual(service.ports ?? [], [], name);
    }
  }
});

test('Caddy forwards the request authority and applies cache policy at local ingress', async (t) => {
  const docker = localDocker();
  const name = `psychology-ingress-${randomUUID()}`;
  const fixture = `${name}-fixture`;
  const edge = `${name}-caddy`;
  docker('network', 'create', name);
  t.after(() => {
    docker('rm', '-f', edge, fixture);
    docker('network', 'rm', name);
  });
  docker('run', '-d', '--pull=never', '--name', fixture, '--network', name,
    '--network-alias', 'api', '--network-alias', 'admin', '--network-alias', 'site',
    'node:22-alpine', 'node', '--input-type=module', '-e', upstream);
  docker('run', '-d', '--pull=never', '--name', edge, '--network', name,
    '-p', '127.0.0.1::80', '-v', `${config}:/etc/caddy/Caddyfile:ro`, 'caddy:2.8-alpine');
  const port = docker('port', edge, '80/tcp').split(':').at(-1);
  const request = (path, { host = 'CLINIC-A.IR.:80', status = 200 } = {}) => new Promise((resolve, reject) => {
    http.get({
      host: '127.0.0.1', port, path, timeout: 3000,
      headers: {
        Host: host,
        'Fixture-Status': String(status),
        Forwarded: 'host=clinic-b.ir;proto=https',
        'X-Forwarded-Host': 'clinic-b.ir',
        'X-Forwarded-Proto': 'https',
        'X-Forwarded-Port': '9443',
        'X-Forwarded-For': '192.0.2.7',
        'X-Real-IP': '192.0.2.7',
        'True-Client-IP': '192.0.2.7',
      },
    }, async (res) => {
      try {
        const body = Buffer.concat(await Array.fromAsync(res)).toString();
        resolve({ status: res.statusCode, headers: res.headers, body });
      } catch (err) {
        reject(err);
      }
    }).on('timeout', function () { this.destroy(new Error('ingress request timed out')); }).on('error', reject);
  });
  let ready;
  for (let attempt = 0; attempt < 40; attempt++) {
    ready = await request('/v1/public/site').catch(() => undefined);
    if (ready?.status === 200) break;
    await delay(150);
  }
  assert.equal(ready?.status, 200, ready?.status === 200 ? undefined : docker('logs', edge));
  for (const [path, host, origin] of [
    ['/v1/public/site', 'CLINIC-A.IR.:80', 'api'],
    ['/', 'clinic-b.ir', 'site'],
    ['/sitemap.xml', 'alias-a.ir', 'site'],
    ['/', 'panel.clinic-a.ir', 'admin'],
  ]) {
    const response = await request(path, { host });
    assert.equal(response.status, 200);
    const received = JSON.parse(response.body);
    assert.equal(received.origin, origin);
    const authority = host.toLowerCase();
    assert.equal(received.headers.host.toLowerCase(), authority);
    assert.equal(received.headers['x-forwarded-host'].toLowerCase(), authority);
    assert.equal(received.headers['x-forwarded-proto'], 'http');
    for (const name of ['forwarded', 'x-forwarded-port', 'true-client-ip']) {
      assert.equal(received.headers[name], undefined, name);
    }
    assert.notEqual(received.headers['x-forwarded-for'], '192.0.2.7');
    assert.equal(received.headers['x-real-ip'], received.headers['x-forwarded-for']);
    if (path === '/') assert.equal(response.headers['cache-control'], 'private, no-store');
  }
  for (const path of [
    '/preview', '/booking', '/admin', '/account/courses', '/appointments/a',
    '/workshops/registrations/a', '/api/admin/appearance', '/v1/admin/site', '/v1/account/auth/me',
    '/v1/public/appointments/a', '/v1/public/workshops/a/register',
    '/public/workshops/a/register', '/v1/public/workshops/registrations/a',
    '/v1/public/media/a/stream-url', '/public/media/a/stream', '/v1/public/media/a/playback', '/public/media/a/playback',
    '/v1/public/courses/a/checkout', '/public/courses/a/lessons/b/preview-stream',
    '/callbacks/payments/zarinpal?Authority=fixture&Status=OK',
    '/v1/callbacks/payments/zarinpal?Authority=fixture&Status=OK',
  ]) {
    for (const status of [200, 404, 503]) {
      const response = await request(path, { status });
      assert.equal(response.status, status, path);
      assert.equal(response.headers['cache-control'], 'private, no-store', path);
      if (path.includes('/callbacks/')) {
        const received = JSON.parse(response.body);
        assert.equal(received.origin, 'api');
        assert.equal(received.url, path);
      }
    }
  }
  const callback = await request('/callbacks/payments/zarinpal?Authority=fixture&Status=OK', { status: 302 });
  assert.equal(callback.status, 302);
  assert.equal(callback.headers['cache-control'], 'private, no-store');
  assert.match((await request('/_astro/styles.css')).headers['cache-control'], /immutable/);
  assert.match((await request('/v1/public/workshops')).headers['cache-control'], /public/);
  assert.match((await request('/v1/public/media/a/image')).headers['cache-control'], /public/);

  docker('stop', '-t', '1', fixture);
  const upstreamFailure = await request('/v1/account/auth/me');
  assert.equal(upstreamFailure.status, 502);
  assert.equal(upstreamFailure.headers['cache-control'], 'private, no-store');
});
