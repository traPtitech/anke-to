import { execFileSync, spawn } from 'node:child_process';
import fs from 'node:fs/promises';
import net from 'node:net';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { startFakeTraq } from './fake-traq.mjs';
import { startProxyServer } from './proxy-server.mjs';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
export const repoRoot = path.resolve(__dirname, '../..');

const findFreePort = () =>
  new Promise((resolve, reject) => {
    const srv = net.createServer();
    srv.unref();
    srv.on('error', reject);
    srv.listen(0, '127.0.0.1', () => {
      const addr = srv.address();
      srv.close((err) => {
        if (err) reject(err);
        else resolve(addr.port);
      });
    });
  });

const waitForTcp = (host, port, timeoutMs = 60_000) =>
  new Promise((resolve, reject) => {
    const start = Date.now();
    const attempt = () => {
      const sock = net.createConnection({ host, port: Number(port) });
      sock.once('connect', () => {
        sock.destroy();
        resolve();
      });
      sock.once('error', () => {
        sock.destroy();
        if (Date.now() - start > timeoutMs) {
          reject(new Error(`Timed out waiting for TCP ${host}:${port}`));
          return;
        }
        setTimeout(attempt, 250);
      });
    };
    attempt();
  });

const runCommand = (cmd, args, cwd, env = process.env) =>
  new Promise((resolve, reject) => {
    const child = spawn(cmd, args, { cwd, env, stdio: 'inherit' });
    child.on('error', reject);
    child.on('exit', (code) => {
      if (code === 0) resolve();
      else reject(new Error(`${cmd} ${args.join(' ')} exited with code ${code}`));
    });
  });

const fileExists = async (filePath) => {
  try {
    await fs.access(filePath);
    return true;
  } catch {
    return false;
  }
};

export const startE2EStack = async () => {
  const tmpDir = path.join(repoRoot, 'e2e/.tmp');
  await fs.mkdir(tmpDir, { recursive: true });

  const binaryPath = path.join(tmpDir, 'anke-to');
  const staticDir = path.join(repoRoot, 'client/.output/public');

  const skipAllBuild = process.env.E2E_SKIP_BUILD === '1';
  const skipClientBuild = skipAllBuild || process.env.E2E_SKIP_CLIENT_BUILD === '1';

  if (!(skipAllBuild && (await fileExists(binaryPath)))) {
    console.log('[e2e] Building Go backend...');
    await runCommand('go', ['build', '-o', binaryPath, '.'], repoRoot);
  }

  if (!(skipClientBuild && (await fileExists(path.join(staticDir, 'index.html'))))) {
    console.log('[e2e] Building Nuxt static SPA...');
    await runCommand('pnpm', ['--dir', 'client', 'generate'], repoRoot);
  }

  const useExternalDb = process.env.E2E_USE_EXTERNAL_DB === '1';
  let dockerContainerName = null;
  let fakeTraq = null;
  let backendProc = null;
  let proxy = null;
  let stopped = false;

  const stop = async () => {
    if (stopped) return;
    stopped = true;
    process.removeListener('SIGINT', onBootSignal);
    process.removeListener('SIGTERM', onBootSignal);
    await proxy?.close().catch(() => {});
    if (backendProc && backendProc.exitCode === null && backendProc.signalCode === null) {
      backendProc.kill('SIGTERM');
      await Promise.race([
        new Promise((resolve) => backendProc.once('exit', resolve)),
        new Promise((resolve) => setTimeout(resolve, 3_000)),
      ]);
      if (backendProc.exitCode === null && backendProc.signalCode === null) {
        backendProc.kill('SIGKILL');
      }
    }
    await fakeTraq?.close().catch(() => {});
    if (dockerContainerName) {
      try {
        execFileSync('docker', ['rm', '-f', dockerContainerName], { stdio: 'ignore' });
      } catch {
        // 停止時に既にコンテナが消えている場合でも残りのクリーンアップを続行する
      }
      dockerContainerName = null;
    }
  };

  const onBootSignal = () => {
    void stop().finally(() => process.exit(1));
  };
  process.once('SIGINT', onBootSignal);
  process.once('SIGTERM', onBootSignal);

  try {
    const dbHost = process.env.MARIADB_HOSTNAME || '127.0.0.1';
    let dbPort = process.env.MARIADB_PORT || '3306';
    const dbUser = process.env.MARIADB_USERNAME || 'root';
    const dbPassword = process.env.MARIADB_PASSWORD || 'password';
    const dbName = process.env.MARIADB_DATABASE || 'anke-to';

    if (useExternalDb) {
      if (!process.env.MARIADB_HOSTNAME) {
        throw new Error('E2E_USE_EXTERNAL_DB=1 requires MARIADB_HOSTNAME to be set');
      }
      console.log(`[e2e] Using external MariaDB at ${dbHost}:${dbPort}/${dbName}`);
      await waitForTcp(dbHost, dbPort, 60_000);
    } else {
      const image = process.env.E2E_MARIADB_IMAGE || 'mariadb:12.1.2';
      dockerContainerName = `anke-to-e2e-db-${process.pid}`;
      console.log(`[e2e] Starting ephemeral MariaDB (${image}) with dynamic host port...`);
      execFileSync(
        'docker',
        [
          'run',
          '-d',
          '--rm',
          '--name',
          dockerContainerName,
          '-e',
          `MYSQL_ROOT_PASSWORD=${dbPassword}`,
          '-e',
          `MYSQL_DATABASE=${dbName}`,
          '-p',
          '127.0.0.1::3306',
          image,
        ],
        { stdio: 'ignore' },
      );

      const portMapping = execFileSync('docker', ['port', dockerContainerName, '3306/tcp'], {
        encoding: 'utf8',
      })
        .trim()
        .split('\n')[0];
      const mappedPort = portMapping?.split(':').pop();
      if (!mappedPort || !/^\d+$/.test(mappedPort)) {
        throw new Error(`Failed to resolve mapped MariaDB host port: ${portMapping}`);
      }
      dbPort = mappedPort;

      const startDb = Date.now();
      let dbReady = false;
      while (Date.now() - startDb < 60_000) {
        try {
          execFileSync(
            'docker',
            [
              'exec',
              dockerContainerName,
              'mariadb',
              `--protocol=tcp`,
              '-h',
              '127.0.0.1',
              `-u${dbUser}`,
              `-p${dbPassword}`,
              '-e',
              'SELECT 1',
            ],
            { stdio: 'ignore' },
          );
          dbReady = true;
          break;
        } catch {
          await new Promise((r) => setTimeout(r, 500));
        }
      }
      if (!dbReady) {
        throw new Error('Timed out waiting for MariaDB container readiness');
      }
      await waitForTcp(dbHost, dbPort, 15_000);
      console.log(`[e2e] MariaDB ready at ${dbHost}:${dbPort}/${dbName}`);
    }

    fakeTraq = await startFakeTraq({ port: 0, webhookSecret: 'e2e-secret' });
    const backendPort = await findFreePort();
    const backendUrl = `http://127.0.0.1:${backendPort}`;
    const backendLogs = [];

    backendProc = spawn(binaryPath, [], {
      cwd: repoRoot,
      env: {
        ...process.env,
        ENV: 'test',
        PORT: `127.0.0.1:${backendPort}`,
        MARIADB_USERNAME: dbUser,
        MARIADB_PASSWORD: dbPassword,
        MARIADB_HOSTNAME: dbHost,
        MARIADB_PORT: dbPort,
        MARIADB_DATABASE: dbName,
        TRAQ_BOT_TOKEN: 'e2e-bot-token',
        TRAQ_WEBHOOK_ID: 'e2e-webhook',
        TRAQ_WEBHOOK_SECRET: 'e2e-secret',
        TRAQ_API_BASE_URL: fakeTraq.baseUrl,
        TRAQ_WEBHOOK_BASE_URL: fakeTraq.webhookBaseUrl,
        TRAQ_CACHE_TTL: process.env.E2E_TRAQ_CACHE_TTL || '300s',
        TZ: 'Asia/Tokyo',
      },
      stdio: ['ignore', 'pipe', 'pipe'],
    });

    const appendLog = (chunk) => {
      const lines = chunk.toString('utf8').split('\n');
      for (const line of lines) {
        if (!line) continue;
        backendLogs.push(line);
        if (backendLogs.length > 200) backendLogs.shift();
      }
    };
    backendProc.stdout.on('data', appendLog);
    backendProc.stderr.on('data', appendLog);

    proxy = await startProxyServer({
      port: 0,
      backendUrl,
      staticDir,
    });

    const startHealth = Date.now();
    let healthy = false;
    while (Date.now() - startHealth < 45_000) {
      if (backendProc.exitCode !== null) {
        throw new Error(
          `Backend process exited prematurely (${backendProc.exitCode}):\n${backendLogs.join('\n')}`,
        );
      }
      try {
        const [apiRes, spaRes] = await Promise.all([
          fetch(`${proxy.url}/api/traq/users/me`, {
            headers: { 'X-Forwarded-User': 'alice' },
          }),
          fetch(`${proxy.url}/`),
        ]);
        if (apiRes.status === 200 && spaRes.status === 200) {
          healthy = true;
          break;
        }
      } catch {
        // 起動完了前は接続拒否になるためタイムアウトまでポーリングで再試行する
      }
      await new Promise((r) => setTimeout(r, 300));
    }

    if (!healthy) {
      throw new Error(`Timed out waiting for E2E stack healthcheck.\nBackend logs:\n${backendLogs.join('\n')}`);
    }

    await fetch(`${fakeTraq.baseUrl}/_test/stats/reset`, { method: 'POST' });
    await fetch(`${fakeTraq.baseUrl}/_test/webhooks`, { method: 'DELETE' });

    console.log(`[e2e] Stack ready: app=${proxy.url}, backend=${backendUrl}, fake-traq=${fakeTraq.baseUrl}`);

    return {
      baseUrl: proxy.url,
      backendUrl,
      fakeTraqUrl: fakeTraq.baseUrl,
      getBackendLogs: () => [...backendLogs],
      stop,
    };
  } catch (err) {
    await stop();
    throw err;
  }
};
