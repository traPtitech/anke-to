import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { appendFileSync, mkdirSync, mkdtempSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import path from 'node:path';
import { after, beforeEach, describe, test } from 'node:test';
import { fileURLToPath } from 'node:url';
import { chooseFocus, loadRubric, validateRubric } from './cli.mjs';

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
  { id: 'auth', paths: ['router/'], risk: 'medium', invariant: '権限のない人は見られない' },
  { id: 'draft', paths: ['controller/response', 'client/form/'], risk: 'high', invariant: '下書きが消えない' },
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
  write(root, '.gitignore', 'e2e/.tmp/\nstate/\nrubric.json\nsession.mjs\n');
  sh(root, 'add', '-A');
  sh(root, 'commit', '-qm', 'init');
  write(root, 'rubric.json', JSON.stringify(rubric));
  return root;
}

const envOf = (root) => ({ EXPLORE_REPO_ROOT: root, EXPLORE_RUBRIC: path.join(root, 'rubric.json'), EXPLORE_SESSION: path.join(root, 'session.mjs') });

function run(root, ...args) {
  const r = spawnSync(process.execPath, [cli, ...args], { encoding: 'utf8', env: { ...process.env, ...envOf(root) } });
  return { code: r.status, out: r.stdout, err: r.stderr };
}

// 親の session.mjs が finish で書く1行を模す。
function observe(root, focus, result, note, at = new Date().toISOString(), dir = 'e2e/.tmp/exploration') {
  mkdirSync(path.join(root, dir), { recursive: true });
  const row = { at, id: focus.id, revision: focus.revision, result, note, run: 'r1', steps: 3, states: 2 };
  appendFileSync(path.join(root, dir, 'observations.jsonl'), `${JSON.stringify(row)}\n`);
}

describe('chooseFocus', () => {
  let root;
  let focus;
  beforeEach(() => {
    root = makeRepo();
    focus = (...args) => chooseFocus(args, envOf(root));
  });

  test('変更がなければ risk high を選び、利益と比較できる事実だけを短く示す', () => {
    const f = focus();
    assert.equal(f.id, 'draft');
    assert.match(f.revision, /^[0-9a-f]{16}$/);
    assert.match(f.text, /^着眼点: draft \(risk high、未観察\)$/m);
    assert.match(f.text, /^守る事実: 下書きが消えない$/m);
    assert.ok(f.text.split('\n').length <= 6, f.text);
  });

  test('作業ツリーの変更、未追跡ファイル、--base からの変更に関連する領域を優先する', () => {
    write(root, 'router/new.go');
    assert.match(focus().text, /^着眼点: auth[\s\S]*変更に関連 \(router\/new\.go\)/m);
    sh(root, 'add', '-A');
    sh(root, 'commit', '-qm', 'router');
    assert.equal(focus().id, 'draft');
    assert.equal(focus('--base', 'HEAD~1').id, 'auth');
    assert.throws(() => focus('--base', 'no-such-ref'), /git diff/);
  });

  test('同じコードで観察を重ねた領域は後回しにするが、検証済みとして消さない', () => {
    const first = focus();
    observe(root, first, 'observed', '再読み込み後も残った');
    assert.equal(focus().id, 'auth');
    observe(root, focus(), 'observed', '403');
    observe(root, focus('auth'), 'blocked', 'ログインできない');
    const f = focus();
    assert.equal(f.id, 'draft');
    assert.match(f.text, /今のコードで1回観察済み/);
    assert.match(f.text, /直近の観察 \(同じ手順や観点は繰り返さない\): \[observed\] 再読み込み後も残った/);
    assert.equal(focus('auth').id, 'auth');
  });

  test('前回から関連コードが変わった領域は revision が変わり、再び優先する', () => {
    const before = focus();
    observe(root, before, 'observed', '残った');
    observe(root, focus(), 'observed', '403');
    write(root, 'controller/response.go', 'changed\n');
    sh(root, 'commit', '-qam', 'edit');
    const after = focus();
    assert.equal(after.id, 'draft');
    assert.notEqual(after.revision, before.revision);
    assert.match(after.text, /前回から関連コードが変化/);
    write(root, 'other.txt');
    sh(root, 'add', 'other.txt');
    sh(root, 'commit', '-qm', 'unrelated');
    assert.equal(focus('draft').revision, after.revision);
  });

  test('未解決の lead は次の探索者に渡り、observed で解決するまで優先される', () => {
    observe(root, focus('auth'), 'lead', '共同管理者を外した直後だけ結果リンクが残る', '2026-12-01T00:00:00Z');
    observe(root, focus('auth'), 'blocked', '偽 traQ が落ちた', '2026-12-02T00:00:00Z');
    const f = focus();
    assert.equal(f.id, 'auth');
    assert.match(f.text, /^追う手がかり: 2026-12-01 共同管理者を外した直後だけ結果リンクが残る$/m);
    observe(root, f, 'observed', '再読込でリンクは消えた');
    assert.equal(focus().id, 'draft');
    assert.doesNotMatch(focus('auth').text, /追う手がかり/);
  });

  test('長いメモは切り詰め、壊れた行や他の id の行は無視する', () => {
    observe(root, focus('draft'), 'observed', 'あ'.repeat(300));
    appendFileSync(path.join(root, 'e2e/.tmp/exploration/observations.jsonl'), '{壊れた\n{"id":"gone","result":"lead","note":"x"}\n');
    const f = focus('draft');
    assert.ok(f.text.length < 300, f.text);
    assert.match(f.text, /…/);
  });

  test('EXPLORE_STATE_DIR の観察を読む', () => {
    observe(root, focus(), 'observed', '別の場所', undefined, 'state');
    assert.equal(focus().id, 'draft');
    assert.equal(chooseFocus([], { ...envOf(root), EXPLORE_STATE_DIR: path.join(root, 'state') }).id, 'auth');
  });

  test('free は rubric の外を示し、free の lead と変更を添える', () => {
    const empty = focus('free');
    assert.equal(empty.id, 'free');
    assert.match(empty.text, /^着眼点: free/);
    write(root, 'docs/new.md');
    const f = focus('free', '--base', 'HEAD');
    assert.notEqual(f.revision, empty.revision);
    assert.match(f.text, /変更: docs\/new\.md/);
    observe(root, f, 'lead', 'ヘルプの外部リンクが 404');
    assert.match(focus('free').text, /追う手がかり: .* ヘルプの外部リンクが 404/);
  });

  test('自由探索は最近操作していない利用者から始め、観点を指定したときの出発点は変えない', () => {
    const first = focus('free');
    assert.equal(first.startAs, 'cp20');
    observe(root, first, 'observed', '切り替えを記録していない以前の探索');
    assert.notEqual(focus('free').startAs, 'cp20');
    const file = path.join(root, 'e2e/.tmp/exploration/observations.jsonl');
    appendFileSync(file, JSON.stringify({ id: 'free', result: 'observed', users: ['dave', 'alice', 'bob'] }) + '\n');
    assert.equal(focus('free').startAs, 'carol');
    appendFileSync(file, JSON.stringify({ id: 'free', result: 'observed', users: ['cp20', 'carol'] }) + '\n');
    assert.equal(focus('free').startAs, 'dave');
    assert.equal(focus('auth').startAs, undefined);
  });

  test('引数の誤りを拒む', () => {
    assert.throws(() => focus('nope'), /nope は rubric にありません/);
    assert.throws(() => focus('a', 'b'), /1つ/);
    assert.throws(() => focus('--base'), /--base/);
    assert.throws(() => focus('--x'), /不明なオプション/);
  });
});

describe('CLI', () => {
  test('plan は着眼点を表示し、誤りは終了コード2にする', () => {
    const root = makeRepo();
    const r = run(root, 'plan');
    assert.equal(r.code, 0, r.err);
    assert.equal(r.out.trimEnd(), chooseFocus([], envOf(root)).text);
    assert.equal(run(root, 'plan', 'nope').code, 2);
    assert.equal(run(root, 'record', 'draft', '1', 'ok', 'x').code, 2);
  });

  test('list は優先順に並べ、free も示す', () => {
    const root = makeRepo();
    write(root, 'router/new.go');
    const r = run(root, 'list');
    assert.equal(r.code, 0, r.err);
    assert.match(r.out, /^auth \[medium\] 権限のない人は見られない\n {2}未観察 \/ 変更に関連 \(router\/new\.go\)\ndraft \[high\]/);
    assert.match(r.out, /^free /m);
    assert.equal(run(root, 'list', 'x').code, 2);
  });

  test('探索の操作は引数と終了コードを変えずに session.mjs に渡す', () => {
    const root = makeRepo();
    write(root, 'session.mjs', 'console.log(JSON.stringify(process.argv.slice(2))); process.exit(7);');
    const cmds = ['start', 'doctor', 'stop', 'new', 'run', 'promote', 'open', 'look', 'go', 'as', 'tab', 'click', 'fill', 'key', 'back', 'reload', 'size', 'get', 'hooks', 'shot', 'note', 'finish', 'status'];
    for (const cmd of cmds) {
      const r = run(root, cmd, '--x', 'a b');
      assert.equal(r.code, 7, cmd);
      assert.equal(r.out.trim(), JSON.stringify([cmd, '--x', 'a b']));
    }
    rmSync(path.join(root, 'session.mjs'));
    assert.equal(run(root, 'start').code, 1);
  });

  test('T3 の委任先と依頼文は OpenCode の探索エージェントから取得する', () => {
    const r = run(makeRepo(), 'brief');
    assert.equal(r.code, 0, r.err);
    const brief = JSON.parse(r.out);
    assert.deepEqual(brief.target, { providerInstanceId: 'opencode', model: 'opencode-go/deepseek-v4.1-flash' });
    assert.equal(brief.role, 'test');
    assert.equal(brief.isolation, 'shared');
    assert.match(brief.task, /mise run explore open free/);
    assert.match(brief.task, /finish/);
    assert.doesNotMatch(brief.task, /permissions:|model:/);
  });

  test('help は探索の操作を示し、不明なコマンドは失敗する', () => {
    const root = makeRepo();
    const h = run(root, 'help');
    assert.equal(h.code, 0);
    for (const w of ['plan', 'open', 'look', 'go', 'as', 'tab', 'click', 'fill', 'key', 'back', 'reload', 'size', 'get', 'hooks', 'shot', 'note', 'finish', 'status'])
      assert.match(h.out, new RegExp(`\\b${w}\\b`), w);
    assert.equal(run(root, 'bogus').code, 2);
    assert.equal(run(root).code, 2);
  });

  test('import しただけでは main が走らない', () => {
    const r = spawnSync(process.execPath, ['--input-type=module', '-e', `await import(${JSON.stringify(cli)})`, 'plan'], { encoding: 'utf8' });
    assert.equal(r.status, 0, r.stderr);
    assert.equal(r.stdout + r.stderr, '');
  });
});

describe('rubric の検査', () => {
  test('手順や spec などの余分な項目、予約語、欠落、不正な値を全部報告する', () => {
    const root = makeRepo();
    const bad = [
      RUBRIC[0],
      { ...RUBRIC[0] },
      { id: 'Bad_ID', paths: ['missing/', '../x', '/abs'], risk: 'low', invariant: '' },
      { ...RUBRIC[1], id: 'legacy', spec: 'a.spec.ts', variants: ['手順'] },
      { ...RUBRIC[1], id: 'free' },
      { ...RUBRIC[1], id: 'long', invariant: 'あ'.repeat(121) },
    ];
    const errors = validateRubric(bad, root);
    for (const re of [/重複/, /小文字英数字/, /missing\/ に当たるファイルがありません/, /"\.\.\/x"/, /"\/abs"/, /risk/, /invariant が空/, /spec, variants は置けません/, /予約/, /120字/]) {
      assert.ok(errors.some((e) => re.test(e)), `${re} が報告されない: ${errors.join('\n')}`);
    }
    assert.equal(validateRubric([], root).length, 1);
    assert.deepEqual(validateRubric(RUBRIC, root), []);
    write(root, 'rubric.json', JSON.stringify(bad));
    const r = run(root, 'plan');
    assert.equal(r.code, 1);
    assert.match(r.err, /rubric が不正です/);
    write(root, 'rubric.json', '{');
    assert.match(run(root, 'list').err, /rubric を読めません/);
  });

  test('リポジトリの rubric.json は有効', () => {
    assert.doesNotThrow(() => loadRubric({ root: path.join(here, '../..'), rubric: path.join(here, 'rubric.json') }));
  });
});
