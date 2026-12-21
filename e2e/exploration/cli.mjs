#!/usr/bin/env node
import { spawnSync } from 'node:child_process';
import { createHash } from 'node:crypto';
import { existsSync, lstatSync, readFileSync, readdirSync } from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { SCENARIO_USERS } from '../fixtures/users.ts';

const here = path.dirname(fileURLToPath(import.meta.url));
const SESSION_COMMANDS = new Set([
  'start', 'doctor', 'stop', 'new', 'run', 'promote', 'open', 'look', 'go', 'as', 'tab', 'click', 'fill',
  'key', 'back', 'reload', 'size', 'get', 'hooks', 'shot', 'note', 'finish', 'status',
]);
const ID_RE = /^[a-z0-9]+(?:-[a-z0-9]+)*$/;
const FIELDS = ['id', 'paths', 'risk', 'invariant'];
// 観点の外を探索するときの id。rubric では使えない。
export const FREE = 'free';
const NOTE_MAX = 80;

class UsageError extends Error {}

function config(env) {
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
  return existsSync(dir) && readdirSync(dir).some((name) => name.startsWith(path.basename(full)));
}

// rubric は着眼点を選ぶための索引に留め、手順や期待する操作を書き足させない。
export function validateRubric(rubric, root) {
  const errors = [];
  if (!Array.isArray(rubric) || rubric.length === 0) return ['rubric は空でない配列にしてください'];
  const seen = new Set();
  rubric.forEach((item, i) => {
    const at = `rubric[${i}]${item && typeof item.id === 'string' ? ` (${item.id})` : ''}`;
    if (!item || typeof item !== 'object' || Array.isArray(item)) return errors.push(`${at}: オブジェクトではありません`);
    const extra = Object.keys(item).filter((k) => !FIELDS.includes(k));
    if (extra.length) errors.push(`${at}: ${extra.join(', ')} は置けません (${FIELDS.join(', ')} だけ)`);
    if (typeof item.id !== 'string' || !ID_RE.test(item.id)) errors.push(`${at}: id は小文字英数字とハイフンにしてください`);
    else if (item.id === FREE) errors.push(`${at}: id ${FREE} は自由探索用に予約されています`);
    else if (seen.has(item.id)) errors.push(`${at}: id が重複しています`);
    else seen.add(item.id);
    if (!Array.isArray(item.paths) || item.paths.length === 0) errors.push(`${at}: paths は空でない配列にしてください`);
    else
      for (const p of item.paths) {
        if (typeof p !== 'string' || p === '' || path.isAbsolute(p) || p.includes('\\') || p.split('/').includes('..'))
          errors.push(`${at}: paths の ${JSON.stringify(p)} はリポジトリ相対パスにしてください`);
        else if (!prefixExists(root, p)) errors.push(`${at}: paths の ${p} に当たるファイルがありません`);
      }
    if (item.risk !== 'high' && item.risk !== 'medium') errors.push(`${at}: risk は high か medium にしてください`);
    if (typeof item.invariant !== 'string' || item.invariant.trim() === '') errors.push(`${at}: invariant が空です`);
    else if (item.invariant.length > 120) errors.push(`${at}: invariant は120字以内の事実1つにしてください`);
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
  return r.stdout.split('\0').filter(Boolean);
}

function changedFiles(cfg, base) {
  const tracked = git(cfg, ['diff', '--name-only', '-z', base, '--']);
  const untracked = git(cfg, ['ls-files', '-z', '--others', '--exclude-standard']);
  return [...new Set([...tracked, ...untracked])].sort();
}

// 探索者ごとの記録。1探索1行で session.mjs が書く。壊れた行や形の違う行は無視する。
function loadObservations(cfg) {
  const file = path.join(cfg.stateDir, 'observations.jsonl');
  if (!existsSync(file)) return [];
  return readFileSync(file, 'utf8').split('\n').flatMap((l) => {
    try {
      const o = JSON.parse(l);
      return o && typeof o.id === 'string' && typeof o.result === 'string' ? [o] : [];
    } catch {
      return [];
    }
  });
}

const within = (paths, files) => files.filter((f) => paths.some((p) => f.startsWith(p)));

function hashFiles(cfg, files) {
  const hash = createHash('sha256');
  for (const file of files) {
    const full = path.join(cfg.root, file);
    if (!lstatSync(full, { throwIfNoEntry: false })?.isFile()) continue;
    hash.update(`\0${file}\0`).update(readFileSync(full));
  }
  return hash.digest('hex').slice(0, 16);
}

function parseArgs(args, cmd) {
  let id;
  let base = 'HEAD';
  for (let i = 0; i < args.length; i++) {
    if (args[i] === '--base') {
      base = args[++i];
      if (!base || base.startsWith('-')) throw new UsageError('--base には git の ref を指定してください');
    } else if (args[i].startsWith('-')) throw new UsageError(`不明なオプション: ${args[i]}`);
    else if (id || cmd === 'list') throw new UsageError(cmd === 'list' ? 'list は --base だけを取ります' : '指定できる id は1つです');
    else id = args[i];
  }
  return { id, base };
}

// 未解決の手がかり: その領域で最後の lead のあとに observed がまだないもの。
function openLead(obs) {
  const i = obs.findLastIndex((o) => o.result === 'lead');
  return i >= 0 && !obs.slice(i + 1).some((o) => o.result === 'observed') ? obs[i] : undefined;
}

function assess(item, { files, changed, observations, revisionOf }) {
  const revision = revisionOf(within(item.paths, files));
  const obs = observations.filter((o) => o.id === item.id);
  const last = obs.at(-1);
  const sameCode = obs.filter((o) => o.revision === revision).length;
  const related = within(item.paths, changed);
  const lead = openLead(obs);
  const codeMoved = !last || last.revision !== revision;
  // 検証済みにはしない。同じコードで重ねた回数だけ後回しにして足踏みを避ける。
  const score = (lead ? 6 : 0) + (related.length ? 3 : 0) + (codeMoved ? 2 : 0) + (item.risk === 'high' ? 1 : 0) - sameCode;
  return { item, revision, obs, last, sameCode, related, lead, codeMoved, score };
}

function rank(cfg, rubric, base) {
  const ctx = {
    files: git(cfg, ['ls-files', '-coz', '--exclude-standard']).sort(),
    changed: changedFiles(cfg, base),
    observations: loadObservations(cfg),
    revisionOf: (files) => hashFiles(cfg, files),
  };
  return rubric
    .map((item, order) => ({ ...assess(item, ctx), order }))
    .sort((a, b) => b.score - a.score || (a.last?.at ?? '').localeCompare(b.last?.at ?? '') || a.order - b.order);
}

const clip = (s) => {
  const t = String(s ?? '').replace(/\s+/g, ' ').trim();
  return t.length > NOTE_MAX ? `${t.slice(0, NOTE_MAX - 1)}…` : t;
};
const day = (o) => String(o.at ?? '').slice(0, 10);
const fileList = (files) => `${files.slice(0, 2).join(', ')}${files.length > 2 ? ` ほか${files.length - 2}件` : ''}`;

function reasons(a) {
  const r = [];
  if (a.related.length) r.push(`変更に関連 (${fileList(a.related)})`);
  if (!a.last) r.push('まだ観察がない');
  else if (a.codeMoved) r.push('前回から関連コードが変化');
  if (a.sameCode) r.push(`今のコードで${a.sameCode}回観察済み`);
  return r;
}

function trail(obs, lead) {
  const lines = [];
  if (lead) lines.push(`追う手がかり: ${day(lead)} ${clip(lead.note)}`);
  const recent = obs.filter((o) => o !== lead).slice(-2).reverse();
  if (recent.length)
    lines.push(`直近の観察 (同じ手順や観点は繰り返さない): ${recent.map((o) => `[${o.result}] ${clip(o.note)}`).join(' / ')}`);
  return lines;
}

function freeFocus(cfg, base) {
  const changed = changedFiles(cfg, base);
  const obs = loadObservations(cfg).filter((o) => o.id === FREE);
  const recent = obs.flatMap((o) => o.users ?? ['cp20']);
  const startAs = SCENARIO_USERS.reduce((least, user) =>
    recent.lastIndexOf(user) < recent.lastIndexOf(least) ? user : least, 'cp20');
  const text = [
    '着眼点: free (観点の外)',
    'rubric の領域にない画面、領域をまたぐ流れ、想定外の使い方から利用者が損をする所を探す。',
    ...(changed.length ? [`変更: ${fileList(changed)}`] : []),
    ...trail(obs, openLead(obs)),
  ];
  return { id: FREE, startAs, text: text.join('\n'), revision: hashFiles(cfg, changed) };
}

export function chooseFocus(args, env = process.env) {
  const cfg = config(env);
  const { id, base } = parseArgs(args, 'plan');
  if (id === FREE) return freeFocus(cfg, base);
  const rubric = loadRubric(cfg);
  if (id && !rubric.some((i) => i.id === id)) throw new UsageError(`id ${id} は rubric にありません (list で一覧を表示)`);
  const a = rank(cfg, id ? rubric.filter((i) => i.id === id) : rubric, base)[0];
  const tries = a.obs.length ? `試行${a.obs.length}回` : '未観察';
  const text = [
    `着眼点: ${a.item.id} (risk ${a.item.risk}、${tries})`,
    `守る事実: ${a.item.invariant}`,
    ...(reasons(a).length ? [`理由: ${reasons(a).join('、')}`] : []),
    ...trail(a.obs, a.lead),
  ];
  return { id: a.item.id, text: text.join('\n'), revision: a.revision };
}

function list(cfg, args, log) {
  const { base } = parseArgs(args, 'list');
  for (const a of rank(cfg, loadRubric(cfg), base)) {
    const tags = [a.obs.length ? `試行${a.obs.length}回` : '未観察', ...(a.lead ? ['手がかりあり'] : []), ...reasons(a).filter((r) => r !== 'まだ観察がない')];
    log(`${a.item.id} [${a.item.risk}] ${a.item.invariant}`);
    log(`  ${tags.join(' / ')}`);
  }
  log(`${FREE} 観点の外を自由に探索する`);
  return 0;
}

function delegate(cfg, argv) {
  if (!existsSync(cfg.session)) throw new Error(`${cfg.session} がありません`);
  const r = spawnSync(process.execPath, [cfg.session, ...argv], { stdio: 'inherit', cwd: process.cwd() });
  if (r.error) throw r.error;
  return r.status ?? 1;
}

function brief() {
  const agent = readFileSync(path.join(here, '../../.opencode/agents/anke-to-explorer.md'), 'utf8');
  const [, config, prompt] = agent.split(/^---\s*$/m);
  const model = config?.match(/^model: (\S+)$/m)?.[1];
  if (!model || !prompt?.trim()) throw new Error('探索エージェントのモデルと依頼文を確認してください');
  return { isolation: 'shared', role: 'test', target: { providerInstanceId: 'opencode', model }, task: prompt.trim() };
}

const USAGE = `使い方:
  brief                          T3 Code の delegate_task に渡すモデルと依頼文を表示する
  plan [id|free] [--base REF]    次に見る着眼点を1つ選ぶ (free は観点の外)
  list [--base REF]              領域を優先順に一覧する
  start [--rebuild] | doctor | stop | status   探索環境の起動・確認・終了
  open [id] [--base REF] [--steps N] [--seconds N]   着眼点を選んで探索を始める
  look [語|+番号]  画面の要素と参照を検索するか、続きを見る
  go <パス> | as <user> [パス] | tab <new|番号> | back | reload | size <幅> <高さ>
  click <ref> [accept] | fill <ref> <値> | key <キー>
  get </api/...> | hooks | shot      API・副作用・画面を確かめる
  note <発見>                        途中の発見を残す
  finish <observed|lead|blocked> <事実>   探索を閉じる (lead は次の探索者が追う手がかり)
  new <名前> | run <spec> [引数...] | promote <下書き> <名前.spec.ts>   回帰テストにする`;

export function main(argv, { env = process.env, log = console.log, err = console.error } = {}) {
  const cfg = config(env);
  const [cmd, ...args] = argv;
  try {
    if (SESSION_COMMANDS.has(cmd)) return delegate(cfg, argv);
    if (cmd === 'brief') {
      log(JSON.stringify(brief()));
      return 0;
    }
    if (cmd === 'plan') {
      log(chooseFocus(args, env).text);
      return 0;
    }
    if (cmd === 'list') return list(cfg, args, log);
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
