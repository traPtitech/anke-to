import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import path from 'node:path';
import { after, beforeEach, describe, test } from 'node:test';
import { fileURLToPath } from 'node:url';
import { loadRubric, validateRubric } from './cli.mjs';

const here = path.dirname(fileURLToPath(import.meta.url));
const cli = path.join(here, 'cli.mjs');
const temps = [];
after(() => temps.forEach((d) => rmSync(d, { recursive: true, force: true })));

function sh(cwd, ...args) {
  const r = spawnSync('git', args, { cwd, encoding: 'utf8' });
  assert.equal(r.status, 0, r.stderr);
  return r.stdout;
}

function write(root, rel, body = 'x\n') {
  mkdirSync(path.dirname(path.join(root, rel)), { recursive: true });
  writeFileSync(path.join(root, rel), body);
}

const RUBRIC = [
  { id: 'auth', paths: ['router/'], spec: 'a.spec.ts', risk: 'medium', invariant: '権限のない人は見られない', variants: ['ログアウト状態', '別ユーザー'] },
  { id: 'draft', paths: ['controller/response', 'client/form/'], spec: 'b.spec.ts', risk: 'high', invariant: '下書きが消えない', variants: ['再読み込み', '二重送信'] },
];

function makeRepo(rubric = RUBRIC) {
  const root = mkdtempSync(path.join(tmpdir(), 'explore-'));
  temps.push(root);
  sh(root, 'init', '-q', '-b', 'main');
  sh(root, 'config', 'user.email', 't@example.com');
  sh(root, 'config', 'user.name', 't');
  sh(root, 'config', 'commit.gpgsign', 'false');
  write(root, 'router/a.go');
  write(root, 'controller/response.go');
  write(root, 'client/form/x.vue');
  write(root, 'e2e/tests/a.spec.ts');
  write(root, 'e2e/tests/b.spec.ts');
  write(root, '.gitignore', 'e2e/.tmp/\nrubric.json\n');
  sh(root, 'add', '-A');
  sh(root, 'commit', '-qm', 'init');
  write(root, 'rubric.json', JSON.stringify(rubric));
  return root;
}

function run(root, ...args) {
  const r = spawnSync(process.execPath, [cli, ...args], {
    encoding: 'utf8',
    env: { ...process.env, EXPLORE_REPO_ROOT: root, EXPLORE_RUBRIC: path.join(root, 'rubric.json'), EXPLORE_SESSION: path.join(root, 'session.mjs') },
  });
  return { code: r.status, out: r.stdout, err: r.stderr };
}

const pick = (out) => out.match(/^id: (\S+)[\s\S]*?^variant: (\d+)/m)?.slice(1, 3).join(' ');

describe('plan', () => {
  let root;
  beforeEach(() => {
    root = makeRepo();
  });

  test('変更がなければ risk high を先に選ぶ', () => {
    const r = run(root, 'plan');
    assert.equal(r.code, 0, r.err);
    assert.equal(pick(r.out), 'draft 1');
    assert.match(r.out, /参考 spec: e2e\/tests\/b\.spec\.ts/);
    assert.match(r.out, /mise run explore record draft 1 <ok\|bug\|blocked>/);
  });

  test('作業ツリーの変更と未追跡ファイルに関連する候補を優先する', () => {
    write(root, 'router/a.go', 'changed\n');
    assert.equal(pick(run(root, 'plan').out), 'auth 1');
    sh(root, 'checkout', '--', 'router/a.go');
    write(root, 'router/new.go');
    assert.match(run(root, 'plan').out, /^id: auth .*変更に関連: router\/new\.go/m);
  });

  test('--base はその ref からの変更を見る', () => {
    write(root, 'router/a.go', 'changed\n');
    sh(root, 'commit', '-qam', 'router');
    assert.equal(pick(run(root, 'plan').out), 'draft 1');
    assert.equal(pick(run(root, 'plan', '--base', 'HEAD~1').out), 'auth 1');
    const bad = run(root, 'plan', '--base', 'no-such-ref');
    assert.equal(bad.code, 1);
    assert.match(bad.err, /git diff/);
  });

  test('ok と bug は繰り返さず、blocked は未検証として後回しで残す', () => {
    assert.equal(run(root, 'record', 'draft', '1', 'ok', '再読み込み後も残った').code, 0);
    assert.equal(pick(run(root, 'plan').out), 'draft 2');
    run(root, 'record', 'draft', '2', 'blocked', 'サーバーが起動しない');
    const r = run(root, 'plan');
    assert.equal(pick(r.out), 'auth 1');
    run(root, 'record', 'auth', '1', 'bug', '見えてしまった');
    run(root, 'record', 'auth', '2', 'ok', '403');
    const last = run(root, 'plan');
    assert.equal(pick(last.out), 'draft 2');
    assert.match(last.out, /前回 blocked: サーバーが起動しない/);
    run(root, 'record', 'draft', '2', 'ok', '1回だけ保存された');
    assert.match(run(root, 'plan').out, /未検証の観点はありません/);
  });

  test('関連ファイルの内容だけを比べ、無関係なコミットでは再検証しない', () => {
    run(root, 'record', 'draft', '1', 'ok', '残った');
    run(root, 'record', 'draft', '2', 'ok', '1回');
    run(root, 'record', 'auth', '1', 'ok', '403');
    run(root, 'record', 'auth', '2', 'ok', '403');
    assert.match(run(root, 'plan').out, /未検証の観点はありません/);
    write(root, 'controller/response.go', 'changed\n');
    const r = run(root, 'plan');
    assert.equal(pick(r.out), 'draft 1');
    assert.match(r.out, /古くなった/);
    sh(root, 'checkout', '--', 'controller/response.go');
    write(root, 'other.txt');
    sh(root, 'add', 'other.txt');
    sh(root, 'commit', '-qm', 'next');
    assert.match(run(root, 'plan').out, /未検証の観点はありません/);
    write(root, 'controller/response.go', 'edited');
    sh(root, 'commit', '-qam', 'edit response');
    assert.equal(pick(run(root, 'plan').out), 'draft 1');
  });

  test('未追跡ファイルも検証に含め、内容が同じならコミット後も記録を使う', () => {
    write(root, 'router/add.go');
    run(root, 'record', 'auth', '1', 'ok', '403');
    sh(root, 'add', 'router/add.go');
    sh(root, 'commit', '-qm', 'add route');
    assert.equal(pick(run(root, 'plan', '--base', 'HEAD~1').out), 'auth 2');
    assert.match(run(root, 'list').out, /\[済\] ログアウト状態/);
    rmSync(path.join(root, 'router/add.go'));
    assert.match(run(root, 'list').out, /\[古\] ログアウト状態/);
  });

  test('変更に関連する操作がすべて blocked なら次に試せる観点へ進む', () => {
    write(root, 'router/add.go');
    run(root, 'record', 'auth', '1', 'blocked', '外部の仕様が未確定');
    run(root, 'record', 'auth', '2', 'blocked', 'アカウントが不足');
    assert.equal(pick(run(root, 'plan').out), 'draft 1');
    assert.equal(pick(run(root, 'plan', 'auth').out), 'auth 1');
  });

  test('id を指定するとその id だけから選び、未知の id は失敗する', () => {
    assert.equal(pick(run(root, 'plan', 'auth').out), 'auth 1');
    const r = run(root, 'plan', 'nope');
    assert.equal(r.code, 2);
    assert.match(r.err, /nope は rubric にありません/);
    assert.equal(run(root, 'plan', 'a', 'b').code, 2);
    assert.equal(run(root, 'plan', '--base').code, 2);
    assert.equal(run(root, 'plan', '--x').code, 2);
  });

  test('variant を増やすと新しい番号は未探索として選ばれる', () => {
    run(root, 'record', 'draft', '1', 'ok', '残った');
    run(root, 'record', 'draft', '2', 'ok', '1回');
    const more = structuredClone(RUBRIC);
    more[1].variants.push('通信断');
    write(root, 'rubric.json', JSON.stringify(more));
    assert.equal(pick(run(root, 'plan').out), 'draft 3');
  });

  test('操作や期待値を書き換えたら、同じ番号でも未探索に戻す', () => {
    run(root, 'record', 'draft', '1', 'ok', '残った');
    run(root, 'record', 'draft', '2', 'ok', '1回');
    const changed = structuredClone(RUBRIC);
    changed[1].variants[1] = '通信断';
    write(root, 'rubric.json', JSON.stringify(changed));
    assert.equal(pick(run(root, 'plan', 'draft').out), 'draft 2');
    changed[1].invariant = '別の端末からも読める';
    write(root, 'rubric.json', JSON.stringify(changed));
    assert.equal(pick(run(root, 'plan', 'draft').out), 'draft 1');
  });

  test('記録時にあった変更を元に戻したときも再検証する', () => {
    write(root, 'controller/response.go', 'changed');
    run(root, 'record', 'draft', '1', 'ok', '残った');
    run(root, 'record', 'draft', '2', 'ok', '1回');
    sh(root, 'checkout', '--', 'controller/response.go');
    assert.equal(pick(run(root, 'plan', 'draft').out), 'draft 1');
  });
});

describe('record と list', () => {
  test('入力を検査し、追跡外の e2e/.tmp に記録する', () => {
    const root = makeRepo();
    for (const args of [[], ['draft', '1', 'ok'], ['nope', '1', 'ok', 'x'], ['draft', '0', 'ok', 'x'], ['draft', '3', 'ok', 'x'], ['draft', '1.5', 'ok', 'x'], ['draft', '1', 'pass', 'x']]) {
      assert.equal(run(root, 'record', ...args).code, 2, args.join(' '));
    }
    const r = run(root, 'record', 'draft', '1', 'blocked', 'ログイン', 'できない');
    assert.equal(r.code, 0, r.err);
    assert.match(r.out, /未検証のまま残ります/);
    const file = path.join(root, 'e2e/.tmp/exploration/records.jsonl');
    const rec = JSON.parse(readFileSync(file, 'utf8'));
    assert.deepEqual([rec.id, rec.variant, rec.result, rec.note], ['draft', 1, 'blocked', 'ログイン できない']);
    assert.equal(sh(root, 'status', '--porcelain').trim(), '');
    const l = run(root, 'list');
    assert.equal(l.code, 0);
    assert.match(l.out, /^draft \[high\] 下書きが消えない/m);
    assert.match(l.out, /^ {2}1\. \[阻\] 再読み込み/m);
    assert.match(l.out, /^ {2}2\. \[未\] 二重送信/m);
    assert.equal(run(root, 'list', 'x').code, 2);
  });
});

describe('rubric の検査', () => {
  test('参照先の欠落、ID 重複、不正な値を全部報告する', () => {
    const root = makeRepo();
    const bad = [
      RUBRIC[0],
      { ...RUBRIC[0] },
      { id: 'Bad_ID', paths: ['missing/', '../x', '/abs'], spec: 'sub/c.spec.ts', risk: 'low', invariant: '', variants: [] },
      { ...RUBRIC[1], id: 'nospec', spec: 'none.spec.ts' },
    ];
    const errors = validateRubric(bad, root);
    for (const re of [/重複/, /小文字英数字/, /missing\/ に当たるファイルがありません/, /"\.\.\/x"/, /"\/abs"/, /e2e\/tests\/ 直下/, /risk/, /invariant/, /variants/, /none\.spec\.ts がありません/]) {
      assert.ok(errors.some((e) => re.test(e)), `${re} が報告されない: ${errors.join('\n')}`);
    }
    assert.deepEqual(validateRubric([], root).length, 1);
    write(root, 'rubric.json', JSON.stringify(bad));
    const r = run(root, 'plan');
    assert.equal(r.code, 1);
    assert.match(r.err, /rubric が不正です/);
    write(root, 'rubric.json', '{');
    assert.match(run(root, 'list').err, /rubric を読めません/);
  });

  test('prefix はファイル名の途中まででもよい', () => {
    const root = makeRepo();
    assert.deepEqual(validateRubric(RUBRIC, root), []);
  });

  test('リポジトリの rubric.json は有効', () => {
    const file = path.join(here, 'rubric.json');
    assert.doesNotThrow(() => loadRubric({ root: path.join(here, '../..'), rubric: file }));
  });
});

describe('session.mjs への委譲', () => {
  test('引数と終了コードをそのまま渡す', () => {
    const root = makeRepo();
    write(root, 'session.mjs', 'console.log(JSON.stringify(process.argv.slice(2))); process.exit(7);');
    for (const cmd of ['start', 'doctor', 'run', 'new', 'promote', 'stop']) {
      const r = run(root, cmd, '--x', 'a b');
      assert.equal(r.code, 7);
      assert.equal(r.out.trim(), JSON.stringify([cmd, '--x', 'a b']));
    }
    rmSync(path.join(root, 'session.mjs'));
    assert.equal(run(root, 'start').code, 1);
  });

  test('不明なコマンドは使い方を出して失敗する', () => {
    const root = makeRepo();
    assert.equal(run(root, 'bogus').code, 2);
    assert.equal(run(root).code, 2);
    assert.equal(run(root, 'help').code, 0);
  });
});
