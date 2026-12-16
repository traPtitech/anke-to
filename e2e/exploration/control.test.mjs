import assert from 'node:assert/strict';
import { existsSync, statSync } from 'node:fs';
import path from 'node:path';
import { test } from 'node:test';
import { serveWalk, sendAction } from './control.mjs';

test('操作と応答を worktree ごとに分離し、操作エラー後も同じブラウザを使える', async (t) => {
  const stopped = [];
  const serve = async (user) => {
    const bridge = await serveWalk({
      request: async ([action, ...args]) => {
        if (action !== 'fill') throw new Error('無効な操作');
        return [user, ...args].join('|');
      },
      close: async () => stopped.push(user),
    });
    t.after(async () => {
      await bridge.close();
      assert.ok(stopped.includes(user));
      assert.ok(!existsSync(bridge.file));
    });
    return bridge.file;
  };
  const [a, b] = await Promise.all([serve('alice'), serve('bob')]);
  assert.notEqual(a, b);
  assert.equal(statSync(path.dirname(a)).mode & 0o077, 0);
  await assert.rejects(sendAction(a, ['bad']), /無効な操作/);
  const input = ['fill', 'e2', '合宿 1日目\n"配車"'];
  assert.deepEqual(await Promise.all([a, b].map((file) => sendAction(file, input))), [
    'alice|e2|合宿 1日目\n"配車"', 'bob|e2|合宿 1日目\n"配車"',
  ]);
});
