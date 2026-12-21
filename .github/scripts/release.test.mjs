import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { test } from 'node:test';
import { fileURLToPath } from 'node:url';
import { imagesFor, nextTag } from './release.mjs';

test('最新の安定版から指定された桁を上げ、下位の桁を0にする', () => {
  const tags = ['v3.9.9', 'v3.10.2', 'v4.0.0-rc.1', 'v2.99.0', 'test'];
  assert.equal(nextTag(tags, 'patch'), 'v3.10.3');
  assert.equal(nextTag(tags, 'minor'), 'v3.11.0');
  assert.equal(nextTag(tags, 'major'), 'v4.0.0');
  assert.throws(() => nextTag(tags, 'latest'));
  assert.throws(() => nextTag([], 'patch'));
});

test('main では変更された側だけを公開し、共通の公開手順を変えたら両方を作る', () => {
  assert.deepEqual(imagesFor(['client/pnpm-lock.yaml']), ['anke-to-ui']);
  assert.deepEqual(imagesFor(['main.go', 'go.mod']), ['anke-to']);
  assert.deepEqual(imagesFor(['Dockerfile', 'client/Dockerfile']), ['anke-to', 'anke-to-ui']);
  assert.deepEqual(imagesFor(['.github/workflows/release.yml']), ['anke-to', 'anke-to-ui']);
});

test('手動リリースは main の未リリースコミットに限り、タグの push と同じイメージを作る', (t) => {
  const cwd = mkdtempSync(join(tmpdir(), 'anke-to-release-'));
  t.after(() => rmSync(cwd, { recursive: true, force: true }));
  const git = (...args) =>
    execFileSync(
      'git',
      ['-c', 'user.name=Test', '-c', 'user.email=test@example.com', '-c', 'commit.gpgsign=false', ...args],
      { cwd, encoding: 'utf8' },
    ).trim();
  const run = (event, ref, extra = {}) => {
    const output = join(cwd, 'output');
    writeFileSync(output, '');
    execFileSync(process.execPath, [fileURLToPath(new URL('./release.mjs', import.meta.url))], {
      cwd,
      stdio: 'pipe',
      env: {
        ...process.env,
        GITHUB_OUTPUT: output,
        GITHUB_EVENT_NAME: event,
        GITHUB_REF: ref,
        GITHUB_REF_NAME: ref.split('/').at(-1),
        BUMP: 'patch',
        ...extra,
      },
    });
    return readFileSync(output, 'utf8');
  };
  git('init', '-b', 'main');
  git('commit', '--allow-empty', '-m', 'first');
  git('tag', 'v3.6.1');
  assert.throws(() => run('workflow_dispatch', 'refs/heads/main'), /already released/);
  git('commit', '--allow-empty', '-m', 'next');
  assert.throws(() => run('workflow_dispatch', 'refs/heads/topic'), /main branch/);
  const release = run('workflow_dispatch', 'refs/heads/main');
  assert.equal(
    release,
    'tag=v3.6.2\nimages=[{"image":"anke-to","tag":"3.6.2"},{"image":"anke-to-ui","tag":"v3.6.2"}]\n',
  );
  assert.equal(run('push', 'refs/tags/v3.6.2'), release);
  assert.equal(
    run('push', 'refs/tags/v3.7.0-rc.1'),
    'tag=v3.7.0-rc.1\nimages=[{"image":"anke-to","tag":"3.7.0-rc.1"},{"image":"anke-to-ui","tag":"v3.7.0-rc.1"}]\n',
  );
  assert.throws(() => run('push', 'refs/tags/v1.2.3/invalid'), /Invalid release tag/);

  const before = git('rev-parse', 'HEAD');
  writeFileSync(join(cwd, 'go.mod'), 'module example.com/test');
  git('add', 'go.mod');
  git('commit', '-m', 'update');
  const push = run('push', 'refs/heads/main', { BEFORE: before });
  assert.equal(push, 'tag=main\nimages=[{"image":"anke-to","tag":"main"}]\n');
  assert.equal(run('repository_dispatch', 'refs/heads/main', { MERGED_SHA: git('rev-parse', 'HEAD') }), push);
  assert.throws(() => run('repository_dispatch', 'refs/heads/main', { MERGED_SHA: '--help' }), /Invalid commit/);
});
