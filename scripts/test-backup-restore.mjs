import { randomBytes } from 'node:crypto';
import { chmod, copyFile, mkdtemp, readdir, readFile, rm, truncate, writeFile } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { setTimeout as delay } from 'node:timers/promises';
import { fileURLToPath } from 'node:url';
import { fixtureCancellation, startFixtureProcess } from './fixture-process.mjs';

const repoRoot = fileURLToPath(new URL('..', import.meta.url));
const apiDir = join(repoRoot, 'apps', 'psychology-api');
const infraDir = join(repoRoot, 'infrastructure', 'psychology');
const scriptsDir = join(infraDir, 'scripts');
const initdbDir = join(infraDir, 'initdb');

const runId = randomBytes(8).toString('hex');
const ownerLabel = `psychology.p4t08.drill=${runId}`;
const srcContainer = `psychology-bkp-src-${runId}`;
const dstContainer = `psychology-bkp-dst-${runId}`;

const adminPassword = randomBytes(20).toString('hex');
const appPassword = randomBytes(20).toString('hex');
const lookupPassword = randomBytes(20).toString('hex');
const workerPassword = randomBytes(20).toString('hex');

const srcDb = `psy_src_${runId}`;
const dstDb = `psy_restore_drill_${runId}`;

const dockerEnv = { ...process.env };
delete dockerEnv.DOCKER_HOST;
delete dockerEnv.DOCKER_CONTEXT;
delete dockerEnv.DOCKER_TLS;
delete dockerEnv.DOCKER_TLS_VERIFY;

const cancellation = fixtureCancellation();

async function run(command, args, { env, cwd, input, signal, timeout = 45_000, allowFailure = false } = {}) {
  signal?.throwIfAborted();
  const deadline = AbortSignal.timeout(timeout);
  const worker = startFixtureProcess(command, args, {
    env,
    cwd,
    stdio: [input ? 'pipe' : 'ignore', 'pipe', 'pipe'],
  });
  let stdout = '';
  let stderr = '';
  worker.child.stdout.setEncoding('utf8');
  worker.child.stderr.setEncoding('utf8');
  worker.child.stdout.on('data', chunk => { stdout += chunk; });
  worker.child.stderr.on('data', chunk => { stderr += chunk; });
  if (input) {
    worker.child.stdin.end(input);
  }
  const result = await worker.wait(signal ? AbortSignal.any([signal, deadline]) : deadline);
  if (!allowFailure && (result.error || result.code !== 0)) {
    throw new Error(`${command} ${args.join(' ')} failed (${result.error?.code ?? result.code ?? result.signal}):\n${stderr || stdout}`);
  }
  return { code: result.code ?? 1, stdout: stdout.trim(), stderr: stderr.trim() };
}

async function dockerEndpoint() {
  const context = process.env.DOCKER_CONTEXT;
  const { stdout } = await run('docker', [
    'context', 'inspect', ...(context ? [context] : []), '--format', '{{.Endpoints.docker.Host}}',
  ], { env: dockerEnv, signal: cancellation.signal });
  const endpoint = (!context && process.env.DOCKER_HOST) || stdout;
  if (!/^unix:\/\/\/[^\r\n\0]+$/.test(endpoint)) {
    throw new Error(`Backup/restore drill requires a local Unix Docker socket, got: ${endpoint}`);
  }
  return endpoint;
}

async function waitForPostgres(docker, container, dbName) {
  const deadline = Date.now() + 30_000;
  for (;;) {
    const res = await docker([
      'exec', container, 'pg_isready', '-q', '-h', '127.0.0.1', '-U', 'psychology_admin', '-d', dbName,
    ], { allowFailure: true, timeout: 3000 });
    if (res.code === 0) return;
    cancellation.signal.throwIfAborted();
    if (Date.now() >= deadline) throw new Error(`container ${container} did not become ready`);
    await delay(250, undefined, { signal: cancellation.signal });
  }
}

async function psqlExec(docker, container, user, password, dbName, sql, { allowFailure = false } = {}) {
  return docker([
    'exec', '-i', '-e', `PGPASSWORD=${password}`, container,
    'psql', '-h', '127.0.0.1', '-U', user, '-d', dbName, '-X', '-q', '-At', '-v', 'ON_ERROR_STOP=1',
  ], { input: sql, allowFailure });
}

let scratch;
try {
  const endpoint = await dockerEndpoint();
  scratch = await mkdtemp(join(tmpdir(), 'psychology-p4t08-'));
  const backupDir = join(scratch, 'backups');
  const scriptCopyDir = join(scratch, 'scripts');
  await run('mkdir', ['-p', backupDir, scriptCopyDir]);
  await copyFile(join(scriptsDir, 'backup.sh'), join(scriptCopyDir, 'backup.sh'));
  await copyFile(join(scriptsDir, 'restore.sh'), join(scriptCopyDir, 'restore.sh'));
  await chmod(join(scriptCopyDir, 'backup.sh'), 0o755);
  await chmod(join(scriptCopyDir, 'restore.sh'), 0o755);

  const docker = (args, opts) => run('docker', ['--host', endpoint, ...args], {
    env: dockerEnv,
    signal: cancellation.signal,
    ...opts,
  });

  const containers = [srcContainer, dstContainer];
  try {
    for (const [name, dbName] of [[srcContainer, srcDb], [dstContainer, dstDb]]) {
      await docker([
        'create', '--pull=never', '--name', name, '--label', ownerLabel,
        '--tmpfs', '/var/lib/postgresql/data',
        '-p', '127.0.0.1::5432',
        '-v', `${initdbDir}:/docker-entrypoint-initdb.d:ro`,
        '-v', `${scriptCopyDir}:/scripts:ro`,
        '-v', `${backupDir}:/backups`,
        '-e', 'POSTGRES_USER=psychology_admin',
        '-e', `POSTGRES_PASSWORD=${adminPassword}`,
        '-e', `POSTGRES_DB=${dbName}`,
        '-e', `DB_APP_PASSWORD=${appPassword}`,
        '-e', `DB_LOOKUP_PASSWORD=${lookupPassword}`,
        '-e', `DB_WORKER_PASSWORD=${workerPassword}`,
        'postgres:16-alpine',
      ]);
      await docker(['start', name]);
      await waitForPostgres(docker, name, dbName);
    }

    const srcAddr = (await docker(['port', srcContainer, '5432/tcp'])).stdout;
    const srcDsn = `postgres://psychology_admin:${adminPassword}@${srcAddr}/${srcDb}?sslmode=disable`;

    await run('go', ['run', './cmd/server', 'migrate', 'up'], {
      cwd: apiDir,
      env: { ...process.env, MIGRATION_DATABASE_URL: srcDsn },
      timeout: 60_000,
    });

    const clinicA = '11111111-1111-4111-8111-111111111111';
    const clinicB = '22222222-2222-4222-8222-222222222222';
    const outboxId = '33333333-3333-4333-8333-333333333333';

    await psqlExec(docker, srcContainer, 'psychology_admin', adminPassword, srcDb, `
      INSERT INTO tenants (id, slug, name, status) VALUES
        ('${clinicA}', 'clinic-a-drill', 'کلینیک الف', 'active'),
        ('${clinicB}', 'clinic-b-drill', 'کلینیک ب', 'active');
      INSERT INTO domains (tenant_id, host, is_primary, is_verified, verified_at) VALUES
        ('${clinicA}', 'a.drill.local', true, true, now()),
        ('${clinicB}', 'b.drill.local', true, true, now());
    `);

    await psqlExec(docker, srcContainer, 'app_user', appPassword, srcDb, `
      BEGIN;
      SELECT set_config('app.tenant_id', '${clinicA}', true);
      INSERT INTO site_settings (tenant_id, title, template_id, palette_id, updated_at)
      VALUES ('${clinicA}', 'مطب دکتر الف', 'minimal', 'calm-sage', '2026-11-26T10:15:30Z');
      INSERT INTO outbox_events (id, tenant_id, event_type, payload, status, created_at)
      VALUES ('${outboxId}', '${clinicA}', 'site.updated', '{"host":"a.drill.local"}', 'pending', '2026-11-26T10:15:30Z');
      COMMIT;

      BEGIN;
      SELECT set_config('app.tenant_id', '${clinicB}', true);
      INSERT INTO site_settings (tenant_id, title, template_id, palette_id, updated_at)
      VALUES ('${clinicB}', 'مطب دکتر ب', 'clinical', 'warm-sand', '2026-11-26T10:10:00Z');
      COMMIT;
    `);

    const backupRes = await docker([
      'exec',
      '-e', `PGPASSWORD=${adminPassword}`,
      '-e', 'POSTGRES_HOST=127.0.0.1',
      '-e', 'POSTGRES_PORT=5432',
      '-e', 'POSTGRES_USER=psychology_admin',
      '-e', `POSTGRES_DB=${srcDb}`,
      '-e', 'BACKUP_DIR=/backups',
      srcContainer, '/bin/sh', '/scripts/backup.sh',
    ]);
    console.log(backupRes.stdout);

    const migrationFiles = (await readdir(join(apiDir, 'migrations'))).filter(f => f.endsWith('.up.sql'));
    const expectedSchemaVersion = migrationFiles.length;
    const files = await readdir(backupDir);
    const dumpName = files.find(f => f.endsWith('.dump'));
    if (!dumpName) throw new Error('backup.sh did not produce a .dump file');
    const containerDumpPath = `/backups/${dumpName}`;
    const hostDumpPath = join(backupDir, dumpName);
    const manifestText = await readFile(`${hostDumpPath}.manifest`, 'utf8');
    if (!manifestText.includes(`schema_version=${expectedSchemaVersion}`) || !manifestText.includes('schema_dirty=false')) {
      throw new Error(`unexpected backup manifest (expected schema_version=${expectedSchemaVersion}):\n${manifestText}`);
    }

    // 1. Negative drill: safety guard blocks active/unconfirmed target
    const activeGuardRes = await docker([
      'exec',
      '-e', `PGPASSWORD=${adminPassword}`,
      '-e', 'POSTGRES_HOST=postgres',
      '-e', `POSTGRES_DB=${dstDb}`,
      '-e', `RESTORE_TARGET_CONFIRMED=${dstDb}`,
      dstContainer, '/bin/sh', '/scripts/restore.sh', containerDumpPath,
    ], { allowFailure: true });
    if (activeGuardRes.code === 0) throw new Error('restore.sh allowed POSTGRES_HOST=postgres without override');

    const unconfirmedGuardRes = await docker([
      'exec',
      '-e', `PGPASSWORD=${adminPassword}`,
      '-e', 'POSTGRES_HOST=127.0.0.1',
      '-e', `POSTGRES_DB=${dstDb}`,
      '-e', 'RESTORE_TARGET_CONFIRMED=wrong_db',
      dstContainer, '/bin/sh', '/scripts/restore.sh', containerDumpPath,
    ], { allowFailure: true });
    if (unconfirmedGuardRes.code === 0) throw new Error('restore.sh ran without matching RESTORE_TARGET_CONFIRMED');

    // 2. Negative drill: truncated artifact fails
    const truncatedPath = join(backupDir, 'truncated.dump');
    await copyFile(hostDumpPath, truncatedPath);
    const fullBytes = (await readFile(hostDumpPath)).length;
    await truncate(truncatedPath, Math.max(32, Math.floor(fullBytes / 2)));
    const truncSha = (await run('shasum', ['-a', '256', truncatedPath])).stdout.split(/\s+/)[0];
    await writeFile(`${truncatedPath}.sha256`, `${truncSha}  truncated.dump\n`);
    await writeFile(`${truncatedPath}.manifest`, manifestText.replace(/sha256=[a-f0-9]+/, `sha256=${truncSha}`));

    const truncRes = await docker([
      'exec',
      '-e', `PGPASSWORD=${adminPassword}`,
      '-e', 'POSTGRES_HOST=127.0.0.1',
      '-e', `POSTGRES_DB=${dstDb}`,
      '-e', `RESTORE_TARGET_CONFIRMED=${dstDb}`,
      dstContainer, '/bin/sh', '/scripts/restore.sh', '/backups/truncated.dump',
    ], { allowFailure: true });
    if (truncRes.code === 0) throw new Error('restore.sh succeeded on truncated archive!');
    console.log(`Truncated artifact rejected as expected: ${truncRes.stderr}`);

    // 3. Negative drill: missing-table manifest fails
    const badManifestDump = join(backupDir, 'bad_manifest.dump');
    await copyFile(hostDumpPath, badManifestDump);
    await copyFile(`${hostDumpPath}.sha256`, `${badManifestDump}.sha256`);
    await writeFile(`${badManifestDump}.manifest`, manifestText.replace(',appointments,', ','));

    const missingTblRes = await docker([
      'exec',
      '-e', `PGPASSWORD=${adminPassword}`,
      '-e', 'POSTGRES_HOST=127.0.0.1',
      '-e', `POSTGRES_DB=${dstDb}`,
      '-e', `RESTORE_TARGET_CONFIRMED=${dstDb}`,
      dstContainer, '/bin/sh', '/scripts/restore.sh', '/backups/bad_manifest.dump',
    ], { allowFailure: true });
    if (missingTblRes.code === 0) throw new Error('restore.sh succeeded with missing-table manifest!');
    console.log(`Missing-table manifest rejected as expected: ${missingTblRes.stderr}`);

    // 4. Positive drill: full restore into fresh disposable Target container
    const restoreStarted = Date.now();
    const restoreRes = await docker([
      'exec',
      '-e', `PGPASSWORD=${adminPassword}`,
      '-e', 'POSTGRES_HOST=127.0.0.1',
      '-e', 'POSTGRES_PORT=5432',
      '-e', 'POSTGRES_USER=psychology_admin',
      '-e', `POSTGRES_DB=${dstDb}`,
      '-e', `RESTORE_TARGET_CONFIRMED=${dstDb}`,
      dstContainer, '/bin/sh', '/scripts/restore.sh', containerDumpPath,
    ]);
    const elapsedMs = Date.now() - restoreStarted;
    console.log(restoreRes.stdout);

    // 5. Verify tenant isolation & least-privilege usability under restored runtime roles
    const noCtxCount = await psqlExec(docker, dstContainer, 'app_user', appPassword, dstDb, `
      SELECT count(*) FROM site_settings;
    `);
    if (noCtxCount.stdout !== '0') {
      throw new Error(`FORCE RLS violated after restore: expected 0 rows without app.tenant_id, got ${noCtxCount.stdout}`);
    }

    const clinicATitle = await psqlExec(docker, dstContainer, 'app_user', appPassword, dstDb, `
      BEGIN;
      SELECT set_config('app.tenant_id', '${clinicA}', true);
      SELECT title FROM site_settings;
      COMMIT;
    `);
    if (!clinicATitle.stdout.includes('مطب دکتر الف') || clinicATitle.stdout.includes('مطب دکتر ب')) {
      throw new Error(`Clinic A isolation mismatch after restore: ${clinicATitle.stdout}`);
    }

    const crossUpdateRows = await psqlExec(docker, dstContainer, 'app_user', appPassword, dstDb, `
      BEGIN;
      SELECT set_config('app.tenant_id', '${clinicA}', true);
      WITH upd AS (
        UPDATE site_settings SET title = 'hacked' WHERE tenant_id = '${clinicB}' RETURNING tenant_id
      )
      SELECT count(*) FROM upd;
      COMMIT;
    `);
    if (!crossUpdateRows.stdout.split('\n').includes('0') || crossUpdateRows.stdout.split('\n').pop() !== '0') {
      throw new Error(`Cross-tenant update succeeded after restore: ${crossUpdateRows.stdout}`);
    }

    const ddlDenied = await psqlExec(docker, dstContainer, 'app_user', appPassword, dstDb, `
      CREATE TABLE should_fail (id int);
    `, { allowFailure: true });
    if (ddlDenied.code === 0) throw new Error('app_user was able to CREATE TABLE after restore!');

    const workerOk = await psqlExec(docker, dstContainer, 'worker_user', workerPassword, dstDb, `
      UPDATE outbox_events SET status = 'processing', claimed_by = 'drill-worker'
      WHERE id = '${outboxId}'
      RETURNING status;
    `);
    if (workerOk.stdout !== 'processing') {
      throw new Error(`worker_user failed to claim restored outbox row: ${workerOk.stdout}`);
    }

    const workerDeniedSite = await psqlExec(docker, dstContainer, 'worker_user', workerPassword, dstDb, `
      SELECT count(*) FROM site_settings;
    `, { allowFailure: true });
    if (workerDeniedSite.code === 0) throw new Error('worker_user could read site_settings after restore!');

    const lookupOk = await psqlExec(docker, dstContainer, 'lookup_user', lookupPassword, dstDb, `
      SELECT count(*) FROM domains WHERE is_verified = true;
    `);
    if (lookupOk.stdout !== '2') throw new Error(`lookup_user expected 2 verified domains, got ${lookupOk.stdout}`);

    const lookupDeniedWrite = await psqlExec(docker, dstContainer, 'lookup_user', lookupPassword, dstDb, `
      DELETE FROM domains;
    `, { allowFailure: true });
    if (lookupDeniedWrite.code === 0) throw new Error('lookup_user was able to DELETE from domains after restore!');

    console.log(`P4-T08 drill passed: full restore + role isolation verified in ${elapsedMs}ms (target RTO < 30m).`);
  } finally {
    const owned = await docker(['ps', '-aq', '--filter', `label=${ownerLabel}`], { allowFailure: true });
    if (owned.stdout) {
      await docker(['rm', '--force', '--volumes', ...owned.stdout.split('\n').filter(Boolean)], { allowFailure: true });
    }
    void containers;
  }
} finally {
  try {
    if (scratch) await rm(scratch, { recursive: true, force: true });
  } finally {
    cancellation.dispose();
  }
}
