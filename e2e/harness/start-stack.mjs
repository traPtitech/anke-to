import { execFileSync, spawn } from 'node:child_process';
import fsSync from 'node:fs';
import fs from 'node:fs/promises';
import net from 'node:net';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { startFakeTraq } from './fake-traq.mjs';
import { startProxyServer } from './proxy-server.mjs';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
export const repoRoot = path.resolve(__dirname, '../..');

export const buildPaths = (name) => ({
  binaryPath: path.join(repoRoot, 'e2e/.tmp', name, 'anke-to'),
  buildDir: path.join(repoRoot, 'client/.cache', name, 'nuxt'),
  outputDir: path.join(repoRoot, 'e2e/.tmp', name, 'output'),
});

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

const LOOPBACK_HOSTS = new Set(['127.0.0.1', 'localhost', '::1']);

const waitForHttp = async (url, timeoutMs, isAlive, headers) => {
  const start = Date.now();
  while (Date.now() - start < timeoutMs) {
    if (!isAlive()) throw new Error(`Process serving ${url} exited prematurely`);
    try {
      const res = await fetch(url, { headers });
      if (res.ok) return;
    } catch {
      // 起動完了前は接続拒否になるためタイムアウトまでポーリングで再試行する
    }
    await new Promise((r) => setTimeout(r, 300));
  }
  throw new Error(`Timed out waiting for ${url}`);
};

// 通常の E2E は CI 向けの E2E_ 環境変数で既存のビルドや DB を使える。dev は常に新規ビルドと使い捨て DB を使う
export const resolveStackOptions = (env, { dev }) => {
  const e = dev ? {} : env;
  return {
    backendEnv: dev ? 'dev' : 'test',
    skipBuild: e.E2E_SKIP_BUILD === '1',
    skipClientBuild: e.E2E_SKIP_BUILD === '1' || e.E2E_SKIP_CLIENT_BUILD === '1',
    useExternalDb: e.E2E_USE_EXTERNAL_DB === '1',
    mariadbImage: e.E2E_MARIADB_IMAGE || 'mariadb:13.1.2',
    traqCacheTtl: e.E2E_TRAQ_CACHE_TTL || '300s',
  };
};

const LOCAL_OTLP_ENDPOINTS = new Set(['http://localhost:4318', 'http://127.0.0.1:4318']);
export const backendTelemetryEnv = (env, { dev }) => {
  const endpoint = env.OTEL_EXPORTER_OTLP_ENDPOINT?.trim();
  return dev && LOCAL_OTLP_ENDPOINTS.has(endpoint)
    ? { OTEL_EXPORTER_OTLP_ENDPOINT: endpoint }
    : { OTEL_SDK_DISABLED: 'true' };
};

const IGNORED_DIRS = new Set(['client', 'e2e', 'node_modules', 'docs', 'coverage', 'tmp', 'testdata']);
export const isGoSourcePath = (file) => {
  const base = path.basename(file);
  return (base.endsWith('.go') && !base.startsWith('.')) || base === 'go.mod' || base === 'go.sum';
};

// Go のパッケージになりうるディレクトリを個別に監視する。node_modules を含む再帰監視は重いため使わない
export const watchGoSources = (root, onChange, { debounceMs = 300 } = {}) => {
  const watchers = new Map();
  let timer;
  const changed = () => {
    clearTimeout(timer);
    timer = setTimeout(onChange, debounceMs);
  };
  const ignored = (name) => /^[._]/.test(name) || IGNORED_DIRS.has(name);
  const watch = (dir) => {
    if (watchers.has(dir)) return;
    watchers.set(dir, fsSync.watch(dir, (event, name) => {
      if (!name || ignored(name)) return;
      if (isGoSourcePath(name)) return changed();
      if (event !== 'rename') return;
      const child = path.join(dir, name);
      if (fsSync.lstatSync(child, { throwIfNoEntry: false })?.isDirectory()) {
        watch(child);
        changed();
      } else if (watchers.has(child)) {
        for (const [watched, watcher] of watchers) {
          if (watched !== child && !watched.startsWith(child + path.sep)) continue;
          watcher.close();
          watchers.delete(watched);
        }
        changed();
      }
    }));
    for (const entry of fsSync.readdirSync(dir, { withFileTypes: true })) {
      if (entry.isDirectory() && !ignored(entry.name)) watch(path.join(dir, entry.name));
    }
  };
  watch(root);
  return {
    get dirs() { return [...watchers.keys()]; },
    close: () => {
      clearTimeout(timer);
      for (const watcher of watchers.values()) watcher.close();
    },
  };
};

const isRunning = (proc) => proc && proc.exitCode === null && proc.signalCode === null;

const stopProcessGroup = async (proc) => {
  if (!isRunning(proc)) return;
  const signal = (sig) => {
    try {
      process.kill(-proc.pid, sig);
    } catch {
      proc.kill(sig);
    }
  };
  signal('SIGTERM');
  await Promise.race([
    new Promise((resolve) => proc.once('exit', resolve)),
    new Promise((resolve) => setTimeout(resolve, 3_000)),
  ]);
  if (isRunning(proc)) signal('SIGKILL');
};

/**
 * frontend: 'static' はビルド済み SPA を配信し、'dev' は Nuxt 開発サーバーを前段のプロキシ経由で使う。
 * 'dev' のときは Go の変更でバックエンドを再ビルドして再起動し、DB はそのまま保つ。
 * DB・traQ・バックエンドはすべてローカルの使い捨てで、外部の環境へは接続しない。
 */
export const startE2EStack = async ({ frontend = 'static', port = 0, defaultUser, profile = 'e2e' } = {}) => {
  const dev = frontend === 'dev';
  const options = resolveStackOptions(process.env, { dev });
  const { binaryPath, buildDir, outputDir } = buildPaths(dev ? 'dev' : profile);
  await fs.mkdir(path.dirname(binaryPath), { recursive: true });
  const staticDir = path.join(outputDir, 'public');
  const frontendEnv = {
    ...process.env,
    NUXT_TELEMETRY_DISABLED: '1',
    NUXT_BUILD_DIR: buildDir,
    NITRO_OUTPUT_DIR: outputDir,
  };

  if (!(options.skipBuild && (await fileExists(binaryPath)))) {
    console.log('[e2e] Building Go backend...');
    await runCommand('go', ['build', '-o', binaryPath, '.'], repoRoot);
  }

  if (frontend === 'static' && !(options.skipClientBuild && (await fileExists(path.join(staticDir, 'index.html'))))) {
    console.log('[e2e] Building Nuxt static SPA...');
    await runCommand('pnpm', ['--dir', 'client', 'generate'], repoRoot, frontendEnv);
    await fs.access(path.join(staticDir, 'index.html'));
  }

  const { useExternalDb } = options;
  let dockerContainerName = null;
  let fakeTraq = null;
  let backendProc = null;
  let frontendProc = null;
  let proxy = null;
  let goWatcher = null;
  let rebuilding = null;
  let stopping = null;

  // 複数のシグナルハンドラーから呼ばれても、全員が後片付けの完了を待てるようにする
  const stop = () => (stopping ??= stopAll());
  const stopAll = async () => {
    goWatcher?.close();
    await rebuilding;
    await proxy?.close().catch(() => {});
    await stopProcessGroup(frontendProc);
    await stopProcessGroup(backendProc);
    await fakeTraq?.close().catch(() => {});
    if (dockerContainerName) {
      try {
        execFileSync('docker', ['rm', '-fv', dockerContainerName], { stdio: 'ignore' });
      } catch {
        // 停止時に既にコンテナが消えている場合でも残りのクリーンアップを続行する
      }
      dockerContainerName = null;
    }
    // 停止中に再びシグナルが届いても DB の破棄まで待てるよう、最後に外す
    process.removeListener('SIGINT', onBootSignal);
    process.removeListener('SIGTERM', onBootSignal);
  };

  const onBootSignal = () => {
    void stop().finally(() => process.exit(1));
  };
  process.on('SIGINT', onBootSignal);
  process.on('SIGTERM', onBootSignal);

  try {
    const env = (key, fallback) => (useExternalDb && process.env[key]) || fallback;
    const dbHost = env('MARIADB_HOSTNAME', '127.0.0.1');
    let dbPort = env('MARIADB_PORT', '3306');
    const dbUser = env('MARIADB_USERNAME', 'root');
    const dbPassword = env('MARIADB_PASSWORD', 'password');
    const dbName = env('MARIADB_DATABASE', 'anke-to');

    if (useExternalDb) {
      if (!LOOPBACK_HOSTS.has(dbHost)) {
        throw new Error(`E2E_USE_EXTERNAL_DB=1 only accepts a local MariaDB (got MARIADB_HOSTNAME=${dbHost})`);
      }
      console.log(`[e2e] Using external MariaDB at ${dbHost}:${dbPort}/${dbName}`);
      await waitForTcp(dbHost, dbPort, 60_000);
    } else {
      const image = options.mariadbImage;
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

    if (dev && process.env.OTEL_EXPORTER_OTLP_ENDPOINT && backendTelemetryEnv(process.env, { dev }).OTEL_SDK_DISABLED) {
      console.warn(
        `[e2e] OTEL_EXPORTER_OTLP_ENDPOINT=${process.env.OTEL_EXPORTER_OTLP_ENDPOINT} はローカルの Grafana ではないため、トレースを送りません`,
      );
    }

    // 実環境の接続先 (NS_MARIADB_*、OTEL_* など) を引き継がないよう、環境変数は明示したものだけ渡す
    const backendEnv = {
      PATH: process.env.PATH,
      HOME: process.env.HOME,
      ...backendTelemetryEnv(process.env, { dev }),
      ENV: options.backendEnv,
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
      TRAQ_CACHE_TTL: options.traqCacheTtl,
      TZ: 'Asia/Tokyo',
    };

    const appendLog = (chunk) => {
      const lines = chunk.toString('utf8').split('\n');
      for (const line of lines) {
        if (!line) continue;
        if (dev) console.log(`[backend] ${line}`);
        backendLogs.push(line);
        if (backendLogs.length > 200) backendLogs.shift();
      }
    };
    const startBackend = () => {
      const proc = spawn(binaryPath, [], { cwd: repoRoot, env: backendEnv, stdio: ['ignore', 'pipe', 'pipe'] });
      proc.stdout.on('data', appendLog);
      proc.stderr.on('data', appendLog);
      return proc;
    };
    backendProc = startBackend();

    const rebuildBackend = async () => {
      const nextBinary = `${binaryPath}.next`;
      console.log('[e2e:dev] Go の変更を検知したため、バックエンドを再ビルドします...');
      try {
        await runCommand('go', ['build', '-o', nextBinary, '.'], repoRoot);
      } catch {
        console.error('[e2e:dev] Go のビルドに失敗しました。直前のバックエンドのまま、次の変更を待ちます');
        return;
      }
      if (stopping) return;
      await stopProcessGroup(backendProc);
      await fs.rename(nextBinary, binaryPath);
      backendProc = startBackend();
      try {
        await waitForHttp(`${backendUrl}/api/traq/users/me`, 45_000, () => isRunning(backendProc), {
          'X-Forwarded-User': defaultUser || 'alice',
        });
        console.log('[e2e:dev] バックエンドを再起動しました (DB はそのまま)');
      } catch (err) {
        console.error(`[e2e:dev] バックエンドが起動しませんでした: ${err.message}。修正して保存すると再ビルドします`);
      }
    };
    let rebuildPending = false;
    const scheduleRebuild = () => {
      if (rebuilding) {
        rebuildPending = true;
        return;
      }
      rebuilding = (async () => {
        do {
          rebuildPending = false;
          await rebuildBackend();
        } while (rebuildPending && !stopping);
      })().finally(() => {
        rebuilding = null;
      });
    };

    let frontendUrl;
    if (frontend === 'dev') {
      const frontendPort = await findFreePort();
      frontendUrl = `http://127.0.0.1:${frontendPort}`;
      console.log('[e2e] Starting Nuxt dev server...');
      frontendProc = spawn(
        'pnpm',
        ['--dir', 'client', 'exec', 'nuxt', 'dev', '--host', '127.0.0.1', '--port', String(frontendPort)],
        {
          cwd: repoRoot,
          detached: true,
          env: {
            ...frontendEnv,
            NUXT_PUBLIC_TRAQ_IMAGE_BASE_URL: fakeTraq.baseUrl,
          },
          stdio: 'inherit',
        },
      );
      await waitForHttp(frontendUrl, 120_000, () => isRunning(frontendProc));
    }

    proxy = await startProxyServer({
      port,
      backendUrl,
      staticDir,
      frontendUrl,
      defaultUser,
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

    if (dev) goWatcher = watchGoSources(repoRoot, scheduleRebuild);

    console.log(`[e2e] Stack ready: app=${proxy.url}, backend=${backendUrl}, fake-traq=${fakeTraq.baseUrl}`);
    process.removeListener('SIGINT', onBootSignal);
    process.removeListener('SIGTERM', onBootSignal);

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
