import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import path from 'node:path';
import { test } from 'node:test';
import {
  draftTemplate,
  draftsDir,
  e2eRoot,
  findStaleSources,
  repoRoot,
  resolveSpec,
  rewriteRelativeImports,
  sanitizedEnv,
  testsDir,
} from './session.mjs';

test('spec は拡張子なしの名前でも e2e/tests から見つかる', () => {
  const full = path.join(testsDir, 'cuj-01-create-questionnaire.spec.ts');
  assert.equal(resolveSpec('cuj-01-create-questionnaire'), full);
  assert.equal(resolveSpec('cuj-01-create-questionnaire.spec.ts'), full);
  assert.equal(resolveSpec('e2e/tests/cuj-01-create-questionnaire.spec.ts', { cwd: repoRoot }), full);
  assert.equal(resolveSpec('no-such-spec'), null);
});

test('下書きを昇格すると相対 import が e2e/tests から同じファイルを指す', () => {
  const promoted = rewriteRelativeImports(draftTemplate('demo'), draftsDir, testsDir);
  assert.match(promoted, /from '\.\.\/fixtures\/test'/);
  assert.match(promoted, /from '\.\.\/helpers\/api'/);
  assert.doesNotMatch(promoted, /\.\.\/\.\.\/\.\./);
});

test('import の書き換えはパッケージ名と動的 import を正しく扱う', () => {
  const src = [
    "import { test } from '@playwright/test';",
    "import type { X } from \"../../../helpers/api.ts\";",
    "import './side-effect';",
    "const m = await import('../../../fixtures/test');",
  ].join('\n');
  const out = rewriteRelativeImports(src, draftsDir, testsDir);
  assert.match(out, /from '@playwright\/test'/);
  assert.match(out, /from "\.\.\/helpers\/api\.ts"/);
  assert.match(out, /import '\.\.\/\.tmp\/exploration\/specs\/side-effect'/);
  assert.match(out, /import\('\.\.\/fixtures\/test'\)/);
});

test('設問の追加や削除を検知し、触っただけのファイルとテストの変更は無視する', () => {
  const before = { 'controller/old.go': 'A', 'main.go': 'B', 'client/form.vue': 'C' };
  const after = { 'controller/new.go': 'A', 'main.go': 'B', 'client/form.vue': 'D', 'main_test.go': 'test', 'e2e/a.ts': 'spec' };
  assert.deepEqual(findStaleSources(before, after), {
    backend: ['controller/old.go', 'controller/new.go'], client: ['client/form.vue'],
  });
  assert.deepEqual(findStaleSources(before, before), { backend: [], client: [] });
});

test('子プロセスへ外部 DB や別スタックの環境変数を渡さない', () => {
  const env = sanitizedEnv({
    PATH: '/bin',
    E2E_USE_EXTERNAL_DB: '1',
    MARIADB_HOSTNAME: 'db.example',
    NS_MARIADB_PASSWORD: 'x',
    E2E_BASE_URL: 'http://127.0.0.1:1',
    TRAQ_BOT_TOKEN: 'real',
    OTEL_EXPORTER_OTLP_ENDPOINT: 'https://example',
    E2E_MARIADB_IMAGE: 'mariadb:12',
  });
  assert.deepEqual(env, { PATH: '/bin', E2E_MARIADB_IMAGE: 'mariadb:12' });
});

test('作業ディレクトリは gitignore 済みの e2e/.tmp 配下にある', () => {
  assert.ok(draftsDir.startsWith(path.join(e2eRoot, '.tmp') + path.sep));
});

// 本物のスタックの代わりに、停止に時間がかかるスタブで start/stop の後片付けを確かめる
const STUB_STACK = `
import fs from 'node:fs';
import http from 'node:http';
import path from 'node:path';
export const startE2EStack = async () => {
  const marker = path.join(process.env.STUB_DIR, 'stopped');
  let stopped = false;
  const stop = async () => {
    if (stopped) return;
    stopped = true;
    await new Promise((r) => setTimeout(r, 500));
    await new Promise((r) => server.close(r));
    fs.writeFileSync(marker, 'ok');
  };
  const server = http.createServer((_q, s) => s.end('ok'));
  await new Promise((r) => server.listen(0, '127.0.0.1', r));
  const url = 'http://127.0.0.1:' + server.address().port;
  return { baseUrl: url, backendUrl: url, fakeTraqUrl: url, stop };
};
`;

const setupStubTree = async () => {
  const { mkdtemp, mkdir, cp, writeFile } = await import('node:fs/promises');
  const os = await import('node:os');
  const root = await mkdtemp(path.join(os.tmpdir(), 'explore-session-'));
  execFileSync('git', ['init', '-q'], { cwd: root });
  await mkdir(path.join(root, 'e2e/harness'), { recursive: true });
  await cp(path.join(e2eRoot, 'exploration'), path.join(root, 'e2e/exploration'), { recursive: true });
  await cp(path.join(e2eRoot, 'fixtures/users.ts'), path.join(root, 'e2e/fixtures/users.ts'));
  await writeFile(path.join(root, 'e2e/harness/start-stack.mjs'), STUB_STACK);
  return root;
};

const startStub = async (root, spawnFn) => {
  const child = spawnFn(process.execPath, [path.join(root, 'e2e/exploration/session.mjs'), 'start'], {
    env: { PATH: process.env.PATH, STUB_DIR: root },
    stdio: ['ignore', 'pipe', 'pipe'],
  });
  let out = '';
  child.stdout.on('data', (d) => (out += d));
  child.stderr.on('data', (d) => (out += d));
  const exited = new Promise((r) => child.on('exit', (code) => r(code)));
  const deadline = Date.now() + 10_000;
  while (!out.includes('ready:')) {
    if (Date.now() > deadline || child.exitCode !== null) throw new Error(`start did not become ready:\n${out}`);
    await new Promise((r) => setTimeout(r, 50));
  }
  return { child, exited, output: () => out };
};

test('Ctrl+C と stop は後片付けを終えてから終了し、状態ファイルを残さない', async () => {
  const { spawn } = await import('node:child_process');
  const fs = await import('node:fs');
  const root = await setupStubTree();
  const stateFile = path.join(root, 'e2e/.tmp/exploration/session.json');
  const marker = path.join(root, 'stopped');
  const opts = { env: { PATH: process.env.PATH, STUB_DIR: root }, stdio: 'pipe', encoding: 'utf8' };
  const children = [];
  try {
    const first = await startStub(root, spawn);
    children.push(first.child);
    assert.equal(JSON.parse(fs.readFileSync(stateFile, 'utf8')).status, 'ready');
    first.child.kill('SIGINT');
    assert.equal(await first.exited, 0, first.output());
    assert.ok(fs.existsSync(marker), 'stack.stop() が完了していない');
    assert.ok(!fs.existsSync(stateFile));

    // 2つ目の start は1つ目が動いている間は拒否され、stop コマンドで止まる
    fs.rmSync(marker);
    const second = await startStub(root, spawn);
    children.push(second.child);
    const session = path.join(root, 'e2e/exploration/session.mjs');
    assert.throws(
      () => execFileSync(process.execPath, [session, 'start'], opts),
      (err) => /既に動いています/.test(err.stderr),
    );
    const { promisify } = await import('node:util');
    const { execFile } = await import('node:child_process');
    const { stdout: stopOut } = await promisify(execFile)(process.execPath, [session, 'stop'], opts);
    assert.match(stopOut, /停止しました/);
    assert.equal(await second.exited, 0);
    assert.ok(fs.existsSync(marker));
    assert.ok(!fs.existsSync(stateFile));

    // 持ち主の死んだ状態ファイルは古いセッションとして扱わず片付ける
    fs.writeFileSync(stateFile, JSON.stringify({ status: 'ready', pid: 2 ** 22 - 1, repoRoot: root }));
    const doctor = (() => {
      try {
        execFileSync(process.execPath, [session, 'doctor'], opts);
        return '';
      } catch (err) {
        return String(err.stderr);
      }
    })();
    assert.match(doctor, /セッションがありません/);
    assert.ok(!fs.existsSync(stateFile));
  } finally {
    for (const c of children) if (c.exitCode === null) c.kill('SIGKILL');
    fs.rmSync(root, { recursive: true, force: true });
  }
});
