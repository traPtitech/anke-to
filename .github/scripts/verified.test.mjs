import assert from 'node:assert/strict';
import { test } from 'node:test';

import { isVerified } from './verified.mjs';

const sha = 'a'.repeat(40);
const passed = { head_sha: sha, status: 'completed', conclusion: 'success' };
const runs = (overrides) => (workflow) => (workflow in overrides ? overrides[workflow] : [passed]);

test('同じコミットの CI と E2E が両方成功したときだけ、リリース時の検査を省く', () => {
  assert.equal(isVerified(sha, runs({})), true);
  for (const workflow of ['main.yml', 'e2e.yml']) {
    // Markdown だけの変更や Dependabot のマージでは、push の実行がない。
    assert.equal(isVerified(sha, runs({ [workflow]: [] })), false);
    for (const overrides of [
      { conclusion: 'failure' },
      { conclusion: 'cancelled' },
      { status: 'in_progress', conclusion: null },
      { head_sha: 'b'.repeat(40) },
    ]) {
      assert.equal(isVerified(sha, runs({ [workflow]: [{ ...passed, ...overrides }] })), false);
    }
  }
});
