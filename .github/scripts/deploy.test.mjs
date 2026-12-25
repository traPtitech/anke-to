import assert from 'node:assert/strict';
import { test } from 'node:test';

import { deploymentTag } from './deploy.mjs';

const sha = 'e'.repeat(40);
const run = { event: 'push', head_branch: 'main', head_sha: sha };
const stable = 'v3.10.0';
const api = {
  latestRelease: () => stable,
  tags: () => [
    { name: 'v4.0.0-rc.1', commit: { sha } },
    { name: 'v3.9.1', commit: { sha } },
    { name: stable, commit: { sha } },
  ],
};

test('main への push と Dependabot のマージは開発環境のみを更新する', () => {
  assert.equal(deploymentTag(run, {}), 'main');
  assert.equal(deploymentTag({ ...run, event: 'repository_dispatch' }, {}), 'main');
});

test('手動リリースと安定版タグの直接 push で同じ公開コミットを確認する', () => {
  assert.equal(deploymentTag({ ...run, event: 'workflow_dispatch' }, api), stable);
  assert.equal(deploymentTag({ ...run, head_branch: stable }, api), stable);
  assert.throws(() => deploymentTag({ ...run, head_branch: stable, head_sha: 'b'.repeat(40) }, api), /commit/);
});

test('プレリリースや対象外の実行は本番の待機枠を使わない', () => {
  const pending = [
    { head_branch: stable },
    { head_branch: 'v4.0.0-rc.1' },
    { head_branch: 'v3.09.0' },
    { head_branch: 'v3.9.1' },
    { head_branch: 'v3.6.1' },
    { head_branch: 'topic', event: 'workflow_dispatch' },
    { head_branch: stable, event: 'repository_dispatch' },
    { event: 'pull_request' },
  ]
    .map((overrides) => deploymentTag({ ...run, ...overrides }, api))
    .filter(Boolean);
  assert.deepEqual(pending, [stable]);
});

test('導入前のタグは単独で再実行しても本番に反映しない', () => {
  const original = 'v3.6.1';
  assert.equal(
    deploymentTag(
      { ...run, head_branch: original },
      {
        tags: () => [{ name: original, commit: { sha } }],
      },
    ),
    null,
  );
});
