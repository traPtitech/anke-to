import { randomUUID } from 'node:crypto';
import { appendFileSync, mkdirSync } from 'node:fs';
import path from 'node:path';

function options(args) {
  const limits = { '--steps': 14, '--seconds': 180 };
  const focus = [];
  for (let i = 0; i < args.length; i++) {
    const key = args[i];
    if (!Object.hasOwn(limits, key)) {
      focus.push(key);
      continue;
    }
    const n = Number(args[++i]);
    const max = key === '--steps' ? 40 : 600;
    if (!Number.isInteger(n) || n < 1 || n > max) throw new Error(`${key} は1から${max}の整数で指定してください`);
    limits[key] = n;
  }
  return { focus, steps: limits['--steps'], seconds: limits['--seconds'] };
}

function observation(args) {
  const note = args.join(' ').trim();
  if (!note) throw new Error('観測した事実を指定してください');
  return note;
}

export function createWalk({ dir, seed, openBrowser, chooseFocus, now = Date.now }) {
  let fixtures;
  let walk;
  let pending;
  const append = (file, value) => appendFileSync(file, JSON.stringify({ at: new Date(now()).toISOString(), ...value }) + '\n');
  const log = (event) => append(path.join(walk.directory, 'events.jsonl'), event);

  const status = () => {
    const remaining = Math.max(0, Math.ceil((walk.deadline - now()) / 1000));
    const budget = `残り${walk.limit - walk.steps}手/${remaining}秒、${walk.seen.size}状態`;
    return `${walk.focus.id} ${budget}${walk.steps >= walk.limit || !remaining ? '。finish で終了' : ''}`;
  };

  async function closeBrowser() {
    const current = walk;
    walk = undefined;
    await current?.browser.close();
  }

  async function open(args) {
    if (walk && now() >= walk.deadline) await finish(['blocked', '記録を確定せずに制限時間を超えた']);
    if (walk) throw new Error('探索中です。status で確認し、終了時は finish を使ってください');
    const { focus: query, steps, seconds } = options(args);
    const focus = chooseFocus(query);
    fixtures ??= await seed();
    const run = randomUUID();
    const directory = path.join(dir, 'walks', run);
    mkdirSync(directory, { recursive: true });
    const browser = await openBrowser(directory);
    const user = focus.startAs ?? 'cp20';
    walk = {
      browser, directory, run, focus, steps: 0, limit: steps, successful: 0,
      seen: new Set(), users: new Set([user]), repeats: 0,
    };
    try {
      const initial = ['as', user, '/explorer'];
      const first = await browser.act(initial);
      walk.seen.add(first.state);
      walk.start = now();
      walk.deadline = walk.start + seconds * 1000;
      log({ focus, args: initial, ...first });
      const data = Object.values(fixtures).map((q) => `${q.id} ${q.title}`).join('、');
      return [focus.text, `/questionnaires/<ID>  ${data}`, first.text, status()].join('\n');
    } catch (error) {
      await closeBrowser();
      throw error;
    }
  }

  async function finish([result, ...words]) {
    if (!['observed', 'lead', 'blocked'].includes(result)) throw new Error('finish <observed|lead|blocked> <観測した事実>');
    if (!walk.successful && result !== 'blocked') throw new Error('成功した操作がありません。未確認なら blocked を使ってください');
    const note = observation(words);
    const { focus: { id, revision }, run, steps, seen, start } = walk;
    const entry = { id, revision, run, result, note, users: [...walk.users], steps, states: seen.size, seconds: Math.ceil((now() - start) / 1000) };
    log(entry);
    append(path.join(dir, 'observations.jsonl'), entry);
    await closeBrowser();
    return `${result} ${steps}手、${entry.states}状態、${entry.seconds}秒。証拠 e2e/.tmp/exploration/walks/${run}/events.jsonl`;
  }

  async function handle([cmd, ...args]) {
    if (cmd === 'open') return open(args);
    if (!walk) throw new Error('mise run explore open で探索を開始してください');
    if (cmd === 'status') return `${status()}  ${walk.focus.text}`;
    if (cmd === 'finish') return finish(args);
    if (cmd === 'note') {
      log({ note: observation(args) });
      return status();
    }
    if (walk.steps >= walk.limit || now() >= walk.deadline) throw new Error(`予算に達しました。${status()}`);
    walk.steps++;
    const action = [cmd, ...args];
    let result;
    try {
      result = await walk.browser.act(action);
    } catch (error) {
      const reason = error.message.slice(0, 320);
      log({ args: action, error: reason });
      throw new Error(`${reason}\n${status()}`);
    }
    walk.successful++;
    if (cmd === 'as') {
      walk.users.delete(args[0]);
      walk.users.add(args[0]);
    }
    const known = walk.seen.has(result.state);
    walk.repeats = known ? walk.repeats + 1 : 0;
    walk.seen.add(result.state);
    log({ args: action, ...result });
    const hint = walk.repeats >= 3 ? ' 既に見た状態が続いています。別の切り口を試すか、観測をまとめてください。' : '';
    return `${result.text}\n${status()}${hint}`;
  }

  return {
    async request(args) {
      if (pending) throw new Error('前の操作を実行中です');
      pending = handle(args);
      try {
        return await pending;
      } finally {
        pending = undefined;
      }
    },
    async close() {
      await pending?.catch(() => {});
      await closeBrowser();
    },
  };
}
