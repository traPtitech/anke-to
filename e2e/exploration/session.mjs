#!/usr/bin/env node
import { execFileSync, spawn } from 'node:child_process';
import crypto from 'node:crypto';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { startE2EStack } from '../harness/start-stack.mjs';
import { chooseFocus } from './cli.mjs';
import { serveWalk, sendAction } from './control.mjs';
import { createWalk } from './walk.mjs';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
export const e2eRoot = path.resolve(__dirname, '..');
export const repoRoot = path.resolve(e2eRoot, '..');
export const workDir = path.join(e2eRoot, '.tmp/exploration');
export const draftsDir = path.join(workDir, 'specs');
export const testsDir = path.join(e2eRoot, 'tests');
const runsDir = path.join(workDir, 'runs');
const stateFile = path.join(workDir, 'session.json');
const configFile = path.join(e2eRoot, 'playwright.explore.config.ts');
const KEEP_RUNS = 20;

// 実環境の接続先や、別の起動を指す値を子プロセスへ持ち込まない
const UNSAFE_ENV = /^(E2E_USE_EXTERNAL_DB|E2E_BASE_URL|E2E_BACKEND_URL|E2E_FAKE_TRAQ_URL|E2E_SKIP_BUILD|E2E_SKIP_CLIENT_BUILD|(NS_)?MARIADB_.*|TRAQ_.*|OTEL_.*)$/;
export const sanitizedEnv = (env = process.env) =>
  Object.fromEntries(Object.entries(env).filter(([k]) => !UNSAFE_ENV.test(k)));

const log = (msg) => console.log(`[explore] ${msg}`);
const fail = (msg, code = 1) => {
  console.error(`[explore] ${msg}`);
  process.exit(code);
};

const readState = () => {
  try {
    return JSON.parse(fs.readFileSync(stateFile, 'utf8'));
  } catch {
    return null;
  }
};

const writeState = (state) => {
  const tmp = `${stateFile}.${process.pid}.tmp`;
  fs.writeFileSync(tmp, `${JSON.stringify(state, null, 2)}\n`);
  fs.renameSync(tmp, stateFile);
};

const isPidAlive = (pid) => {
  try {
    process.kill(pid, 0);
  } catch (err) {
    if (err.code !== 'EPERM') return false;
  }
  // 終了済みで親にまだ回収されていないプロセス (ゾンビ) は止まったものとして扱う
  try {
    return !execFileSync('ps', ['-o', 'stat=', '-p', String(pid)], { encoding: 'utf8' }).trim().startsWith('Z');
  } catch {
    return false;
  }
};

const isSessionProcess = (pid) => {
  if (!pid || !isPidAlive(pid)) return false;
  try {
    const cmd = execFileSync('ps', ['-o', 'command=', '-p', String(pid)], { encoding: 'utf8' });
    return cmd.includes(fileURLToPath(import.meta.url) + ' start');
  } catch {
    return false;
  }
};

export const liveState = () => {
  const state = readState();
  if (!state) return null;
  if (state.repoRoot === repoRoot && isSessionProcess(state.pid)) return state;
  fs.rmSync(stateFile, { force: true });
  return null;
};

const acquireSession = (state) => {
  for (let attempt = 0; attempt < 2; attempt++) {
    try {
      const fd = fs.openSync(stateFile, 'wx');
      fs.writeSync(fd, `${JSON.stringify(state, null, 2)}\n`);
      fs.closeSync(fd);
      return true;
    } catch (err) {
      if (err.code !== 'EEXIST') throw err;
      if (liveState()) return false;
    }
  }
  return false;
};

const isClientSource = (f) =>
  f.startsWith('client/') &&
  !/(^|\/)(test|tests|__tests__)\//.test(f) &&
  !/\.(test|spec)\.[cm]?[jt]sx?$/.test(f) &&
  !/\.md$/.test(f) &&
  !/(Dockerfile|Caddyfile|compose\.ya?ml|eslint\.config|vitest\.config)/.test(f);

const isBackendSource = (f) =>
  !f.startsWith('client/') &&
  !f.startsWith('e2e/') &&
  ((f.endsWith('.go') && !f.endsWith('_test.go')) || f === 'go.mod' || f === 'go.sum');

const sourceKind = (file) => isBackendSource(file) ? 'backend' : isClientSource(file) ? 'client' : null;

// 再生成で更新時刻だけ変わることがある。削除されたファイルも含めて内容で比べる。
const snapshot = () => {
  const files = execFileSync('git', ['ls-files', '-coz', '--exclude-standard'], { cwd: repoRoot, encoding: 'utf8' });
  const hashes = {};
  for (const file of files.split('\0').filter(sourceKind)) {
    const full = path.join(repoRoot, file);
    if (fs.lstatSync(full, { throwIfNoEntry: false })?.isFile()) {
      hashes[file] = crypto.createHash('sha256').update(fs.readFileSync(full)).digest('hex');
    }
  }
  return hashes;
};

export const findStaleSources = (before, after = snapshot()) => {
  const stale = { backend: [], client: [] };
  for (const file of new Set([...Object.keys(before), ...Object.keys(after)])) {
    const kind = sourceKind(file);
    if (kind && before[file] !== after[file]) stale[kind].push(file);
  }
  return stale;
};

const describeStale = (stale) =>
  ['backend', 'client']
    .filter((k) => stale[k].length)
    .map((k) => `${k}: ${stale[k].slice(0, 3).join(', ')}${stale[k].length > 3 ? ` ほか${stale[k].length - 3}件` : ''}`)
    .join(' / ');

export const resolveSpec = (name, { cwd = process.cwd() } = {}) => {
  const candidates = [];
  const names = /\.spec\.[cm]?[jt]s$/.test(name) ? [name] : [name, `${name}.spec.ts`];
  for (const n of names) {
    candidates.push(path.resolve(cwd, n), path.join(draftsDir, n), path.join(testsDir, n));
  }
  return candidates.find((p) => fs.existsSync(p) && fs.statSync(p).isFile()) ?? null;
};

export const rewriteRelativeImports = (source, fromDir, toDir) =>
  source.replace(/(\bfrom\s+|\bimport\s*\(\s*|\bimport\s+)(['"])(\.{1,2}\/[^'"]+)\2/g, (_m, lead, q, spec) => {
    let rel = path.relative(toDir, path.resolve(fromDir, spec)).split(path.sep).join('/');
    if (!rel.startsWith('.')) rel = `./${rel}`;
    return `${lead}${q}${rel}${q}`;
  });

export const draftTemplate = (name) => {
  const rel = (p) => path.relative(draftsDir, path.join(e2eRoot, p)).split(path.sep).join('/');
  return `import { expect, test } from '${rel('fixtures/test')}';
import { createQuestionnaireViaApi, uniqueTag } from '${rel('helpers/api')}';

test('${name}', async ({ asUser }) => {
  const { page, api } = await asUser('alice');
  const survey = await createQuestionnaireViaApi(api, { title: uniqueTag('${name}') });
  await page.goto('/questionnaires/' + survey.questionnaire_id);
  await expect(page.getByRole('heading', { name: survey.title })).toBeVisible();
});
`;
};

const playwrightCli = path.join(e2eRoot, 'node_modules/@playwright/test/cli.js');

const runPlaywright = (args, env, stdio = 'inherit') =>
  new Promise((resolve, reject) => {
    const child = spawn(process.execPath, [playwrightCli, ...args], { cwd: e2eRoot, env, stdio });
    let out = '';
    child.stdout?.on('data', (d) => (out += d));
    child.stderr?.on('data', (d) => (out += d));
    const forward = (sig) => child.kill(sig);
    process.on('SIGINT', forward);
    process.on('SIGTERM', forward);
    child.on('error', reject);
    child.on('exit', (code, signal) => {
      process.off('SIGINT', forward);
      process.off('SIGTERM', forward);
      resolve({ code: code ?? (signal ? 130 : 1), out });
    });
  });

const pruneRuns = () => {
  const dirs = fs.readdirSync(runsDir).sort();
  for (const d of dirs.slice(0, Math.max(0, dirs.length - KEEP_RUNS + 1))) {
    fs.rmSync(path.join(runsDir, d), { recursive: true, force: true });
  }
};

const fetchWithTimeout = (url, init = {}) => fetch(url, { ...init, signal: AbortSignal.timeout(5_000) });

export const checkSession = async (state) => {
  const problems = [];
  const check = async (label, fn) => {
    try {
      const msg = await fn();
      if (msg) problems.push(`${label}: ${msg}`);
    } catch (err) {
      problems.push(`${label}: ${err.cause?.code ?? err.message}`);
    }
  };
  for (const key of ['baseUrl', 'backendUrl', 'fakeTraqUrl']) {
    const host = new URL(state[key]).hostname;
    if (!['127.0.0.1', 'localhost', '::1', '[::1]'].includes(host)) problems.push(`${key} がループバックでない: ${host}`);
  }
  if (problems.length) return problems;
  await check('SPA', async () => {
    const res = await fetchWithTimeout(`${state.baseUrl}/`);
    const type = res.headers.get('content-type') ?? '';
    return res.status === 200 && type.includes('text/html') ? null : `GET / → ${res.status} ${type}`;
  });
  await check('認証あり', async () => {
    const res = await fetchWithTimeout(`${state.baseUrl}/api/traq/users/me`, { headers: { Cookie: 'e2e_user=bob' } });
    if (res.status !== 200) return `GET /api/traq/users/me (bob) → ${res.status}`;
    const body = await res.json().catch(() => ({}));
    return body?.name === 'bob' ? null : `bob として応答しない: ${JSON.stringify(body).slice(0, 120)}`;
  });
  await check('認証なし', async () => {
    const res = await fetchWithTimeout(`${state.baseUrl}/api/traq/users/me`);
    return res.status === 401 ? null : `利用者なしの API が ${res.status} (401 のはず)`;
  });
  await check('偽traQ', async () => {
    const res = await fetchWithTimeout(`${state.fakeTraqUrl}/_test/stats`);
    return res.status === 200 ? null : `GET /_test/stats → ${res.status}`;
  });
  return problems;
};

const cmdStart = async (args) => {
  fs.mkdirSync(workDir, { recursive: true });
  const token = crypto.randomUUID();
  const ok = acquireSession({ status: 'starting', pid: process.pid, repoRoot, token, startedAt: new Date().toISOString() });
  if (!ok) fail(`この worktree のセッションは既に動いています (pid ${readState()?.pid})。stop してから start してください`);

  // 異常終了でも自分の状態ファイルは残さない (他人のものは消さない)
  process.on('exit', () => {
    if (readState()?.token === token) fs.rmSync(stateFile, { force: true });
  });

  for (const k of Object.keys(process.env)) if (UNSAFE_ENV.test(k)) delete process.env[k];
  const sources = snapshot();
  const lastBuild = path.join(workDir, 'sources.json');
  if (fs.existsSync(lastBuild) && !args.includes('--rebuild')) {
    const saved = JSON.parse(fs.readFileSync(lastBuild, 'utf8'));
    const stale = findStaleSources(saved, sources);
    if (!stale.client.length) process.env.E2E_SKIP_CLIENT_BUILD = '1';
    if (!stale.client.length && !stale.backend.length) process.env.E2E_SKIP_BUILD = '1';
  }
  fs.rmSync(lastBuild, { force: true });

  let stack, control;
  try {
    stack = await startE2EStack({ profile: 'exploration' });
    const { baseUrl, fakeTraqUrl } = stack;
    control = await serveWalk(createWalk({
      dir: workDir,
      chooseFocus,
      seed: async () => (await import('../fixtures/scenarios.ts')).seedLocalApp(baseUrl),
      openBrowser: async (dir) => (await import('./browser.mjs')).openBrowser({ baseUrl, fakeTraqUrl, dir }),
    }));
  } catch (err) {
    await stack?.stop();
    fail(`起動に失敗: ${err.message}`);
  }

  const shutdown = async () => {
    try {
      await control.close();
    } finally {
      await stack.stop();
    }
    process.exit(0);
  };
  for (const sig of ['SIGINT', 'SIGTERM', 'SIGHUP']) process.once(sig, shutdown);

  fs.writeFileSync(lastBuild, JSON.stringify(sources));
  writeState({
    status: 'ready',
    pid: process.pid,
    repoRoot,
    token,
    startedAt: readState()?.startedAt,
    readyAt: new Date().toISOString(),
    baseUrl: stack.baseUrl,
    backendUrl: stack.backendUrl,
    fakeTraqUrl: stack.fakeTraqUrl,
    socket: control.file,
    sources,
  });
  log(`ready: ${stack.baseUrl} (pid ${process.pid})。mise run explore open で探索、Ctrl+C か stop で停止`);
};

const requireReady = () => {
  const state = liveState();
  if (!state) fail('この worktree のセッションがありません。mise run explore start で起動してください', 2);
  if (state.status !== 'ready') fail(`セッションは起動中です (pid ${state.pid})。doctor --wait で待てます`, 2);
  return state;
};

const cmdDoctor = async (args) => {
  const waitIdx = args.indexOf('--wait');
  const waitSec = waitIdx >= 0 ? Number(args[waitIdx + 1] ?? 600) || 600 : 0;
  const begin = Date.now();
  let state = liveState();
  let seenStarting = Boolean(state);
  while (waitSec && state?.status !== 'ready' && Date.now() - begin < waitSec * 1000) {
    // start の起動直後に状態ファイルができるので、15秒経っても無いか、起動中のまま消えたら待たない
    if (!state && (seenStarting || Date.now() - begin > 15_000)) {
      fail(seenStarting ? 'start が ready になる前に終了しました。start の出力を確認してください' : 'start が見つかりません', 2);
    }
    await new Promise((r) => setTimeout(r, 1_000));
    state = liveState();
    seenStarting ||= Boolean(state);
  }
  state = requireReady();
  const problems = await checkSession(state);
  const stale = findStaleSources(state.sources);
  if (stale.backend.length || stale.client.length) problems.push(`ビルドが古い (${describeStale(stale)})。stop して start し直してください`);
  if (problems.length) {
    for (const p of problems) console.error(`[explore] NG ${p}`);
    process.exit(1);
  }
  log(`OK ${state.baseUrl} (pid ${state.pid}, ready ${state.readyAt})`);
};

const cmdRun = async (args) => {
  const [specArg, ...rest] = args;
  if (!specArg) fail('使い方: run <spec> [--allow-stale] [Playwright の引数...]', 2);
  const spec = resolveSpec(specArg);
  if (!spec) fail(`spec が見つかりません: ${specArg} (パス・${path.relative(repoRoot, draftsDir)}・e2e/tests を探しました)`, 2);
  const allowStale = rest.includes('--allow-stale');
  const pwArgs = rest.filter((a) => a !== '--allow-stale');

  const state = requireReady();
  const stale = findStaleSources(state.sources);
  if (stale.backend.length || stale.client.length) {
    const msg = `ビルドより新しいソースがあります (${describeStale(stale)})`;
    if (!allowStale) fail(`${msg}。stop して start し直すか、--allow-stale で古いビルドのまま実行してください`, 3);
    log(`警告: ${msg}`);
  }

  fs.mkdirSync(runsDir, { recursive: true });
  const stamp = new Date().toISOString().replace(/[-:]/g, '').replace(/\..*/, '').replace('T', '-');
  const outDir = path.join(runsDir, `${stamp}-${path.basename(spec).replace(/\.spec\.[cm]?[jt]s$/, '')}-${process.pid}`);
  pruneRuns();

  const env = {
    ...sanitizedEnv(),
    E2E_BASE_URL: state.baseUrl,
    E2E_BACKEND_URL: state.backendUrl,
    E2E_FAKE_TRAQ_URL: state.fakeTraqUrl,
    E2E_MANAGED_BY_RUNNER: '1',
  };
  const { code } = await runPlaywright(['test', '--config', configFile, '--output', outDir, ...pwArgs, spec], env);
  if (code !== 0) {
    log(`失敗 (exit ${code})。trace・スクリーンショット: ${path.relative(process.cwd(), outDir)}`);
    log('trace を開く: pnpm --dir e2e exec playwright show-trace <trace.zip>');
  }
  process.exit(code);
};

const cmdNew = (args) => {
  const name = args[0];
  if (!name || !/^[\w-]+$/.test(name)) fail('使い方: new <英数字とハイフンの名前>', 2);
  fs.mkdirSync(draftsDir, { recursive: true });
  const file = path.join(draftsDir, `${name}.spec.ts`);
  if (fs.existsSync(file)) fail(`既にあります: ${path.relative(process.cwd(), file)}`, 2);
  fs.writeFileSync(file, draftTemplate(name));
  log(`作成: ${path.relative(process.cwd(), file)}`);
};

const cmdPromote = async (args) => {
  const [draftArg, target] = args;
  if (!draftArg || !target) fail('使い方: promote <下書き> <名前.spec.ts>', 2);
  const draft = resolveSpec(draftArg);
  if (!draft || path.dirname(draft) !== draftsDir) fail(`下書きが見つかりません: ${draftArg}`, 2);
  if (!/^[\w-]+\.spec\.ts$/.test(target)) fail('昇格先は e2e/tests 直下の *.spec.ts のファイル名で指定してください', 2);
  const dest = path.join(testsDir, target);
  if (fs.existsSync(dest)) fail(`既にあります: e2e/tests/${target}`, 2);

  const source = rewriteRelativeImports(fs.readFileSync(draft, 'utf8'), path.dirname(draft), testsDir);
  fs.writeFileSync(dest, source, { flag: 'wx' });

  const { code, out } = await runPlaywright(
    ['test', '--list', '--reporter=list', dest],
    { ...sanitizedEnv(), E2E_MANAGED_BY_RUNNER: '1', E2E_BASE_URL: 'http://127.0.0.1:9' },
    ['ignore', 'pipe', 'pipe'],
  );
  const total = out.match(/Total: (\d+) tests?/)?.[1];
  if (code !== 0 || !Number(total)) {
    if (fs.readFileSync(dest, 'utf8') === source) fs.unlinkSync(dest);
    fail(`E2E への追加を取り消しました。下書きを確認してください。\n${out.slice(-1600)}`);
  }
  log(`昇格: e2e/tests/${target} (${total}件のテスト)。下書きは ${path.relative(process.cwd(), draft)} に残っています`);
};

const cmdStop = async () => {
  const state = liveState();
  if (!state) {
    log('この worktree のセッションは動いていません');
    return;
  }
  process.kill(state.pid, 'SIGTERM');
  const deadline = Date.now() + 60_000;
  while (isPidAlive(state.pid) && Date.now() < deadline) await new Promise((r) => setTimeout(r, 200));
  if (isPidAlive(state.pid)) fail(`pid ${state.pid} が60秒以内に終了しません`, 1);
  log('停止しました');
};

async function interact(argv) {
  const state = requireReady();
  if (!state.socket) fail('古いセッションです。stop して start し直してください', 3);
  if (!['finish', 'note', 'status'].includes(argv[0])) {
    const stale = findStaleSources(state.sources);
    if (stale.backend.length || stale.client.length) {
      fail(`ビルドが古い (${describeStale(stale)})。stop して start し直してください`, 3);
    }
  }
  try {
    console.log(await sendAction(state.socket, argv));
  } catch (error) {
    fail(error.message);
  }
}

const commands = { start: cmdStart, doctor: cmdDoctor, run: cmdRun, new: cmdNew, promote: cmdPromote, stop: cmdStop };

if (import.meta.main) {
  const [cmd, ...args] = process.argv.slice(2);
  if (Object.hasOwn(commands, cmd)) await commands[cmd](args);
  else await interact([cmd, ...args]);
}
