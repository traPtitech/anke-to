#!/usr/bin/env node
import { spawnSync } from 'node:child_process';
import { createHash } from 'node:crypto';
import { appendFileSync, existsSync, lstatSync, mkdirSync, readFileSync, readdirSync } from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const here = path.dirname(fileURLToPath(import.meta.url));
const SESSION_COMMANDS = new Set(['start', 'doctor', 'run', 'new', 'promote', 'stop']);
const RESULTS = new Set(['ok', 'bug', 'blocked']);
const ID_RE = /^[a-z0-9]+(?:-[a-z0-9]+)*$/;

class UsageError extends Error {}

function config(env = process.env) {
  const root = path.resolve(env.EXPLORE_REPO_ROOT ?? path.join(here, '../..'));
  return {
    root,
    rubric: path.resolve(env.EXPLORE_RUBRIC ?? path.join(here, 'rubric.json')),
    stateDir: path.resolve(env.EXPLORE_STATE_DIR ?? path.join(root, 'e2e/.tmp/exploration')),
    session: path.resolve(env.EXPLORE_SESSION ?? path.join(here, 'session.mjs')),
  };
}

function prefixExists(root, prefix) {
  const full = path.join(root, prefix);
  if (existsSync(full)) return true;
  const dir = path.dirname(full);
  if (!existsSync(dir)) return false;
  const base = path.basename(full);
  return readdirSync(dir).some((name) => name.startsWith(base));
}

export function validateRubric(rubric, root) {
  const errors = [];
  if (!Array.isArray(rubric) || rubric.length === 0) return ['rubric は空でない配列にしてください'];
  const seen = new Set();
  rubric.forEach((item, i) => {
    const at = `rubric[${i}]${item && typeof item.id === 'string' ? ` (${item.id})` : ''}`;
    if (!item || typeof item !== 'object') return errors.push(`${at}: オブジェクトではありません`);
    if (typeof item.id !== 'string' || !ID_RE.test(item.id)) errors.push(`${at}: id は小文字英数字とハイフンにしてください`);
    else if (seen.has(item.id)) errors.push(`${at}: id が重複しています`);
    else seen.add(item.id);
    if (!Array.isArray(item.paths) || item.paths.length === 0) errors.push(`${at}: paths は空でない配列にしてください`);
    else
      for (const p of item.paths) {
        if (typeof p !== 'string' || p === '' || path.isAbsolute(p) || p.includes('\\') || p.split('/').includes('..'))
          errors.push(`${at}: paths の ${JSON.stringify(p)} はリポジトリ相対パスにしてください`);
        else if (!prefixExists(root, p)) errors.push(`${at}: paths の ${p} に当たるファイルがありません`);
      }
    if (typeof item.spec !== 'string' || !/^[^/\\]+\.spec\.ts$/.test(item.spec))
      errors.push(`${at}: spec は e2e/tests/ 直下の *.spec.ts のファイル名にしてください`);
    else if (!existsSync(path.join(root, 'e2e/tests', item.spec))) errors.push(`${at}: e2e/tests/${item.spec} がありません`);
    if (item.risk !== 'high' && item.risk !== 'medium') errors.push(`${at}: risk は high か medium にしてください`);
    if (typeof item.invariant !== 'string' || item.invariant.trim() === '') errors.push(`${at}: invariant が空です`);
    if (!Array.isArray(item.variants) || item.variants.length === 0 || item.variants.some((v) => typeof v !== 'string' || v.trim() === ''))
      errors.push(`${at}: variants は空でない文字列の配列にしてください`);
  });
  return errors;
}

export function loadRubric(cfg) {
  let rubric;
  try {
    rubric = JSON.parse(readFileSync(cfg.rubric, 'utf8'));
  } catch (e) {
    throw new Error(`rubric を読めません: ${cfg.rubric}: ${e.message}`);
  }
  const errors = validateRubric(rubric, cfg.root);
  if (errors.length) throw new Error(`rubric が不正です (${cfg.rubric}):\n- ${errors.join('\n- ')}`);
  return rubric;
}

function git(cfg, args) {
  const r = spawnSync('git', args, { cwd: cfg.root, encoding: 'utf8' });
  if (r.status !== 0) throw new Error(`git ${args.join(' ')} が失敗しました: ${(r.stderr || r.error?.message || '').trim()}`);
  return r.stdout;
}

function lines(s) {
  return s.split('\n').filter(Boolean);
}

export function changedFiles(cfg, base = 'HEAD') {
  const tracked = git(cfg, ['diff', '--name-only', '-z', base, '--']);
  const untracked = git(cfg, ['ls-files', '-z', '--others', '--exclude-standard']);
  return [...new Set((tracked + untracked).split('\0').filter(Boolean))].sort();
}

function recordsFile(cfg) {
  return path.join(cfg.stateDir, 'records.jsonl');
}

export function loadRecords(cfg) {
  const file = recordsFile(cfg);
  if (!existsSync(file)) return [];
  return lines(readFileSync(file, 'utf8')).flatMap((l) => {
    try {
      return [JSON.parse(l)];
    } catch {
      return []; // 壊れた行は無視する
    }
  });
}

const related = (item, changed) => changed.filter((f) => item.paths.some((p) => f.startsWith(p)));

// --base は探索の優先順位だけに使い、記録の照合には常に作業ツリーの実体を使う。
function revisionFor(cfg) {
  const files = git(cfg, ['ls-files', '-coz', '--exclude-standard']).split('\0').filter(Boolean).sort();
  return (item) => {
    const hash = createHash('sha256');
    for (const file of related(item, files)) {
      const full = path.join(cfg.root, file);
      if (!lstatSync(full, { throwIfNoEntry: false })?.isFile()) continue;
      hash.update('\0' + file + '\0').update(readFileSync(full));
    }
    return hash.digest('hex');
  };
}

function variantState(item, probe, records, revision) {
  const last = records.findLast((r) => r.id === item.id && r.probe === probe && r.invariant === item.invariant);
  if (!last) return { status: 'new' };
  if (last.revision !== revision) return { status: 'stale', last };
  if (last.result === 'blocked') return { status: 'blocked', last };
  return { status: 'done', last };
}

// blocked は成功扱いせず残すが、同じ所で足踏みしないよう未探索より後に回す。
const STATUS_ORDER = { new: 0, stale: 1, blocked: 2 };

export function candidates(cfg, rubric, { id, base } = {}) {
  const changed = changedFiles(cfg, base ?? 'HEAD');
  const records = loadRecords(cfg);
  const revision = revisionFor(cfg);
  const items = id ? rubric.filter((i) => i.id === id) : rubric;
  const out = [];
  items.forEach((item, order) => {
    const rel = related(item, changed);
    const current = revision(item);
    const tries = records.filter((r) => r.id === item.id).length;
    item.variants.forEach((variant, vi) => {
      const st = variantState(item, variant, records, current);
      if (st.status === 'done') return;
      out.push({ item, n: vi + 1, variant, related: rel, tries, order, ...st });
    });
  });
  out.sort(
    (a, b) =>
      (a.status === 'blocked') - (b.status === 'blocked') ||
      (b.related.length > 0) - (a.related.length > 0) ||
      (a.item.risk === 'high' ? 0 : 1) - (b.item.risk === 'high' ? 0 : 1) ||
      STATUS_ORDER[a.status] - STATUS_ORDER[b.status] ||
      a.tries - b.tries ||
      a.order - b.order ||
      a.n - b.n,
  );
  return out;
}

function requireItem(rubric, id) {
  const item = rubric.find((i) => i.id === id);
  if (!item) throw new UsageError(`id ${id} は rubric にありません (list で一覧を表示)`);
  return item;
}

function parsePlanArgs(args) {
  let id;
  let base;
  for (let i = 0; i < args.length; i++) {
    if (args[i] === '--base') {
      base = args[++i];
      if (!base || base.startsWith('-')) throw new UsageError('--base には git の ref を指定してください');
    } else if (args[i].startsWith('-')) throw new UsageError(`不明なオプション: ${args[i]}`);
    else if (id) throw new UsageError('plan に渡せる id は1つです');
    else id = args[i];
  }
  return { id, base };
}

function plan(cfg, args, log) {
  const { id, base } = parsePlanArgs(args);
  const rubric = loadRubric(cfg);
  if (id) requireItem(rubric, id);
  const [c] = candidates(cfg, rubric, { id, base });
  if (!c) {
    log(`未検証の観点はありません${id ? ` (${id})` : ''}。rubric に variant を足すか、コードを変えてから再実行してください。`);
    return 0;
  }
  const why = [c.related.length ? `変更に関連: ${c.related.slice(0, 3).join(', ')}${c.related.length > 3 ? ' ほか' : ''}` : '変更と無関係', `risk ${c.item.risk}`];
  if (c.status === 'stale') why.push(`前回 ${c.last.result} の記録はコード変更で古くなった`);
  if (c.status === 'blocked') why.push(`前回 blocked: ${c.last.note}`);
  log(`id: ${c.item.id} (${why.join(' / ')})`);
  log(`variant: ${c.n}/${c.item.variants.length}`);
  log(`試す操作　${c.variant}`);
  log(`期待する結果　${c.item.invariant}`);
  log(`参考 spec: e2e/tests/${c.item.spec}`);
  log(`記録: mise run explore record ${c.item.id} ${c.n} <ok|bug|blocked> "<観測した事実>"`);
  return 0;
}

const MARK = { new: '未', stale: '古', blocked: '阻', ok: '済', bug: '不' };

function list(cfg, args, log) {
  if (args.length) throw new UsageError('list は引数を取りません');
  const rubric = loadRubric(cfg);
  const records = loadRecords(cfg);
  const revision = revisionFor(cfg);
  for (const item of rubric) {
    const current = revision(item);
    log(`${item.id} [${item.risk}] ${item.invariant} (e2e/tests/${item.spec})`);
    item.variants.forEach((v, i) => {
      const st = variantState(item, v, records, current);
      log(`  ${i + 1}. [${MARK[st.status === 'done' ? st.last.result : st.status]}] ${v}`);
    });
  }
  log('凡例: 未=未探索 古=記録が古い 阻=blocked 済=ok 不=bug');
  return 0;
}

function record(cfg, args, log) {
  const [id, num, result, ...rest] = args;
  const note = rest.join(' ').trim();
  if (!id || !num || !result || !note) throw new UsageError('使い方: record <id> <番号> <ok|bug|blocked> <観測した事実>');
  const rubric = loadRubric(cfg);
  const item = requireItem(rubric, id);
  const n = Number(num);
  if (!/^\d+$/.test(num) || n < 1 || n > item.variants.length) throw new UsageError(`番号は1から${item.variants.length}の整数にしてください`);
  if (!RESULTS.has(result)) throw new UsageError('結果は ok, bug, blocked のどれかにしてください');
  mkdirSync(cfg.stateDir, { recursive: true });
  const entry = {
    at: new Date().toISOString(), revision: revisionFor(cfg)(item), id, variant: n,
    probe: item.variants[n - 1], invariant: item.invariant, result, note,
  };
  appendFileSync(recordsFile(cfg), `${JSON.stringify(entry)}\n`);
  log(`記録しました: ${id} ${n} ${result}${result === 'blocked' ? ' (未検証のまま残ります)' : ''}`);
  log('---');
  return plan(cfg, [], log);
}

function delegate(cfg, argv) {
  if (!existsSync(cfg.session)) throw new Error(`${cfg.session} がありません`);
  const r = spawnSync(process.execPath, [cfg.session, ...argv], { stdio: 'inherit', cwd: process.cwd() });
  if (r.error) throw r.error;
  return r.status ?? 1;
}

const USAGE = `使い方:
  plan [id] [--base <git-ref>]   変更に関連する未検証の観点を1つ選ぶ
  list                           全 id と観点の一覧
  record <id> <番号> <ok|bug|blocked> <観測した事実>
  start [--rebuild]              探索環境を起動する (変更のないビルドは再利用)
  doctor [--wait 秒] | stop      起動を確認する / 終了する
  new <名前>                     探索用の spec を作成
  run <spec> [引数...]           起動中の環境で Playwright を実行
  promote <下書き> <名前.spec.ts>  通常の E2E に追加して収集を確認`;

export function main(argv, { env = process.env, log = console.log, err = console.error } = {}) {
  const cfg = config(env);
  const [cmd, ...args] = argv;
  try {
    if (SESSION_COMMANDS.has(cmd)) return delegate(cfg, argv);
    if (cmd === 'plan') return plan(cfg, args, log);
    if (cmd === 'list') return list(cfg, args, log);
    if (cmd === 'record') return record(cfg, args, log);
    if (cmd === undefined || cmd === 'help' || cmd === '--help' || cmd === '-h') {
      log(USAGE);
      return cmd === undefined ? 2 : 0;
    }
    throw new UsageError(`不明なコマンド: ${cmd}\n${USAGE}`);
  } catch (e) {
    err(e.message);
    return e instanceof UsageError ? 2 : 1;
  }
}

if (process.argv[1] && path.resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  process.exitCode = main(process.argv.slice(2));
}
