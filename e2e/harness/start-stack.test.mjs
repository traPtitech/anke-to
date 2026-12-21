import assert from 'node:assert/strict';
import fsSync from 'node:fs';
import fs from 'node:fs/promises';
import os from 'node:os';
import path from 'node:path';
import { test } from 'node:test';
import { startFakeTraq } from './fake-traq.mjs';
import { backendTelemetryEnv, buildPaths, isGoSourcePath, resolveStackOptions, watchGoSources } from './start-stack.mjs';

test('開発、探索、E2E は別々の場所にビルドする', () => {
  const builds = ['dev', 'exploration', 'e2e'].map(buildPaths);
  for (const key of ['binaryPath', 'buildDir', 'outputDir']) {
    assert.equal(new Set(builds.map((b) => b[key])).size, builds.length, key);
  }
  for (const { buildDir, outputDir } of builds) {
    assert.notEqual(path.basename(buildDir), '.nuxt');
    assert.notEqual(path.basename(outputDir), '.output');
  }
});

const CI_ENV = {
  E2E_SKIP_BUILD: '1',
  E2E_SKIP_CLIENT_BUILD: '1',
  E2E_USE_EXTERNAL_DB: '1',
  E2E_MARIADB_IMAGE: 'mariadb:custom',
  E2E_TRAQ_CACHE_TTL: '1s',
};

test('通常の E2E は CI 向けの E2E_ 環境変数を使う', () => {
  assert.deepEqual(resolveStackOptions(CI_ENV, { dev: false }), {
    backendEnv: 'test',
    skipBuild: true,
    skipClientBuild: true,
    useExternalDb: true,
    mariadbImage: 'mariadb:custom',
    traqCacheTtl: '1s',
  });
});

test('dev は E2E_ 環境変数を無視して新規ビルドと使い捨て DB を使う', () => {
  assert.deepEqual(resolveStackOptions(CI_ENV, { dev: true }), {
    backendEnv: 'dev',
    skipBuild: false,
    skipClientBuild: false,
    useExternalDb: false,
    mariadbImage: 'mariadb:13.1.2',
    traqCacheTtl: '300s',
  });
});

test('OTel は dev でローカルの送信先を明示したときだけ有効にする', () => {
  const disabled = { OTEL_SDK_DISABLED: 'true' };
  assert.deepEqual(backendTelemetryEnv({}, { dev: true }), disabled);
  for (const endpoint of ['http://localhost:4318', 'http://127.0.0.1:4318']) {
    const env = { OTEL_EXPORTER_OTLP_ENDPOINT: endpoint };
    assert.deepEqual(backendTelemetryEnv(env, { dev: true }), { OTEL_EXPORTER_OTLP_ENDPOINT: endpoint });
    assert.deepEqual(backendTelemetryEnv(env, { dev: false }), disabled);
  }
  for (const endpoint of ['http://alloy:4318', 'https://otel.example.com', 'http://localhost:4317']) {
    assert.deepEqual(backendTelemetryEnv({ OTEL_EXPORTER_OTLP_ENDPOINT: endpoint }, { dev: true }), disabled);
  }
});

test('Go の再ビルド対象は .go と go.mod・go.sum だけ', () => {
  assert.ok(isGoSourcePath('main.go'));
  assert.ok(isGoSourcePath('go.mod'));
  assert.ok(isGoSourcePath('go.sum'));
  assert.ok(!isGoSourcePath('main.go~'));
  assert.ok(!isGoSourcePath('README.md'));
  assert.ok(!isGoSourcePath('.main.go.swp'));
});

test('Go ソースの変更をまとめて1回通知し、client と e2e は見ない', async (t) => {
  const root = await fs.mkdtemp(path.join(os.tmpdir(), 'anke-to-watch-'));
  for (const dir of ['handler', 'client', 'e2e', 'node_modules/x']) {
    await fs.mkdir(path.join(root, dir), { recursive: true });
  }

  // CI の負荷や OS ごとの通知回数に依存せず、変更の間隔を指定する。
  const notify = new Map();
  t.mock.method(fsSync, 'watch', (dir, listener) => {
    notify.set(path.relative(root, dir), listener);
    return { close: () => notify.delete(path.relative(root, dir)) };
  });
  t.mock.timers.enable({ apis: ['setTimeout'] });
  let calls = 0;
  const watcher = watchGoSources(root, () => calls++, { debounceMs: 50 });
  try {
    assert.deepEqual([...notify.keys()].sort(), ['', 'handler']);
    notify.get('handler')('change', 'readme.md');
    t.mock.timers.tick(50);
    assert.equal(calls, 0);

    notify.get('handler')('change', 'a.go');
    t.mock.timers.tick(40);
    notify.get('')('change', 'go.mod');
    t.mock.timers.tick(40);
    assert.equal(calls, 0);
    t.mock.timers.tick(10);
    assert.equal(calls, 1);
    await fs.mkdir(path.join(root, 'new-package'));
    notify.get('')('rename', 'new-package');
    notify.get('new-package')('change', 'new.go');
    t.mock.timers.tick(50);
    assert.equal(calls, 2);
    notify.get('handler')('change', 'after.go');
  } finally {
    watcher.close();
    await fs.rm(root, { recursive: true, force: true });
  }
  t.mock.timers.tick(50);
  assert.equal(calls, 2);
  assert.equal(notify.size, 0);
});

test('偽 traQ は利用者アイコンとスタンプ画像を返す', async () => {
  const traq = await startFakeTraq();
  try {
    for (const p of ['/icon/alice?width=48&height=48&format=webp', '/stamp/44444444-4444-4444-8444-444444444401']) {
      const res = await fetch(`${traq.baseUrl}${p}`);
      assert.equal(res.status, 200);
      assert.equal(res.headers.get('content-type'), 'image/svg+xml');
      assert.match(await res.text(), /^<svg /);
    }
  } finally {
    await traq.close();
  }
});
