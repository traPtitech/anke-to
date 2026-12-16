import assert from 'node:assert/strict';
import { mkdtempSync, readFileSync, rmSync } from 'node:fs';
import { tmpdir } from 'node:os';
import path from 'node:path';
import { test } from 'node:test';
import { createWalk } from './walk.mjs';

function fixture(t) {
  const dir = mkdtempSync(path.join(tmpdir(), 'walk-test-'));
  let now = 1_000_000;
  let visits = 0;
  let closed = 0;
  let seeds = 0;
  const calls = [];
  const walk = createWalk({
    dir, now: () => now,
    seed: async () => {
      seeds++;
      return { camp: { title: '合宿', id: 17 } };
    },
    chooseFocus: ([id]) => ({ id: id ?? 'draft', startAs: id === 'free' ? 'alice' : undefined, text: '下書きを失わない', revision: 'rev' }),
    openBrowser: async () => ({
      act: async (args) => {
        calls.push(args);
        if (args[1] === 'bad') throw new Error('無効な参照');
        if (args[0] === 'click') visits++;
        return { text: '画面 ' + visits, state: 's' + visits, target: args[1] };
      },
      close: async () => { closed++; },
    }),
  });
  t.after(async () => {
    await walk.close();
    rmSync(dir, { recursive: true, force: true });
  });
  const rows = (...parts) => readFileSync(path.join(dir, ...parts), 'utf8').trim().split('\n').map(JSON.parse);
  return { walk, send: (...args) => walk.request(args), rows, calls, advance: (ms) => { now += ms; }, counts: () => ({ closed, seeds }) };
}

test('観察から選んだ操作だけを実行し、証拠と未解決の手掛かりを次回に残す', async (t) => {
  const { send, calls, rows, counts } = fixture(t);
  await assert.rejects(send('look'), /open/);
  const first = await send('open', 'free', '--steps', '4');
  assert.match(first, /合宿/);
  assert.match(first, /画面 0/);
  await assert.rejects(send('open'), /finish/);
  await assert.rejects(send('finish', 'observed', '確認済み'), /操作/);
  assert.match(await send('click', 'e7'), /画面 1/);
  await send('note', 'タブに古い値が残る');
  assert.match(await send('look'), /画面 1/);
  await send('finish', 'lead', '再読込すると値が変わる。保存時刻は未確認');
  assert.deepEqual(calls, [['as', 'alice', '/explorer'], ['click', 'e7'], ['look']]);
  const [entry] = rows('observations.jsonl');
  assert.equal(entry.id, 'free');
  assert.equal(entry.result, 'lead');
  assert.equal(entry.revision, 'rev');
  assert.equal(entry.states, 2);
  assert.equal(entry.steps, 2);
  assert.deepEqual(entry.users, ['alice']);
  const log = rows('walks', entry.run, 'events.jsonl');
  assert.ok(log.some((e) => e.target === 'e7' && e.text === '画面 1'));
  assert.ok(log.some((e) => e.note === 'タブに古い値が残る'));
  await send('open');
  assert.deepEqual(counts(), { closed: 1, seeds: 1 });
});

test('利用者の切り替えの成否を反映して最後に使った順に残す', async (t) => {
  const { send, rows } = fixture(t);
  await send('open');
  await send('as', 'dave');
  await assert.rejects(send('as', 'bad'));
  await send('as', 'cp20');
  await send('finish', 'observed', '同じ一覧を比較');
  assert.deepEqual(rows('observations.jsonl')[0].users, ['dave', 'cp20']);
});

test('無効な操作も予算に算入し、予算を超えたら追加操作を実行せず記録できる', async (t) => {
  const { send, calls, rows } = fixture(t);
  await send('open', '--steps', '1');
  await assert.rejects(send('click', 'bad'), /無効な参照/);
  await assert.rejects(send('reload'), /予算/);
  assert.equal(calls.length, 2);
  await assert.rejects(send('finish', 'lead', '参照切れ'), /操作/);
  await send('finish', 'blocked', '参照切れ');
  assert.equal(rows('observations.jsonl')[0].steps, 1);
});

test('時間切れ、引数や結果の誤り、セッション中断で成功を記録しない', async (t) => {
  const { send, advance, counts, walk, rows } = fixture(t);
  for (const n of ['-1', '0', '1.2', '10000', 'NaN']) await assert.rejects(send('open', '--steps', n));
  await send('open', '--seconds', '10');
  await assert.rejects(send('finish', 'pass', 'ok'));
  await assert.rejects(send('finish', 'blocked', '   '));
  advance(10_001);
  await assert.rejects(send('back'), /予算/);
  await walk.close();
  assert.throws(() => rows('observations.jsonl'), /ENOENT/);
  assert.equal(counts().closed, 1);
});

test('遷移しない往復の繰り返しを検知し、方向転換後も探索できる', async (t) => {
  const { send } = fixture(t);
  await send('open');
  await send('look');
  await send('look');
  assert.match(await send('reload'), /別の/);
  assert.doesNotMatch(await send('click', 'e4'), /別の/);
  await send('finish', 'observed', '再読込しても値が変わらない');
});

test('同時操作で前の入力を追い越さない', async (t) => {
  const { send } = fixture(t);
  await send('open');
  const running = send('click', 'e7');
  await assert.rejects(send('click', 'e9'), /実行中/);
  await running;
});

test('次の探索で、時間切れのまま残ったブラウザを閉じて引き継げる', async (t) => {
  const { send, advance, rows, counts } = fixture(t);
  await send('open', '--seconds', '10');
  advance(11_000);
  await send('open', 'free');
  assert.equal(counts().closed, 1);
  const evidence = '一度も遷移しない。'.repeat(60);
  await send('finish', 'blocked', evidence);
  const [previous, latest] = rows('observations.jsonl');
  assert.equal(previous.result, 'blocked');
  assert.equal(latest.note, evidence);
});
