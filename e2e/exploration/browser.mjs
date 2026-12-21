import fs from 'node:fs';
import path from 'node:path';
import { SCENARIO_USERS as USERS } from '../fixtures/users.ts';
import { compressSnapshot, describeTarget, fingerprint, normalizePath, renderScreen } from './screen.mjs';

const TEXT_BUDGET = 1500;
const ACTION_TIMEOUT = 3000;
const SETTLE_QUIET_MS = 120;
const SETTLE_MAX_MS = 4000;
const TRANSPARENT_PNG = Buffer.from(
  'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNkYAAAAAYAAjCB0C8AAAAASUVORK5CYII=',
  'base64',
);

export const localPath = (baseUrl, p, { api = false } = {}) => {
  if (typeof p !== 'string' || !p.startsWith('/') || p.startsWith('//') || /[\\\s]/.test(p)) {
    throw new Error(`ローカルパス (/ で始まる) を指定してください: ${p ?? ''}`);
  }
  const base = new URL(baseUrl);
  const u = new URL(p, base);
  if (u.origin !== base.origin) throw new Error(`ローカル以外には移動できません: ${p}`);
  if (u.pathname.startsWith('/_e2e/')) throw new Error('利用者の切り替えは as を使ってください');
  if (api && !u.pathname.startsWith('/api/')) throw new Error('get は /api/ のパスだけです');
  return u.href;
};

const REF = /^(?:f\d+)?e\d+$/;
const KEY = /^(?:(?:Control|Shift|Alt|Meta)\+)*(?:[A-Za-z0-9]|F\d{1,2}|Enter|Escape|Tab|Space|Backspace|Delete|Home|End|PageUp|PageDown|Arrow(?:Up|Down|Left|Right))$/;

export const HELP =
  '操作: look [語] | go <パス> | as <利用者> [パス] | tab <new|番号> | click <ref> [accept] | fill <ref> <値> | key <キー> | back | reload | size <幅> <高さ> | get </api/...> | hooks | shot';

export const parseCommand = (argv) => {
  if (!Array.isArray(argv) || !argv.length) throw new Error(`操作がありません。${HELP}`);
  const [cmd, ...args] = argv.map(String);
  const need = (n, usage) => {
    if (args.length < n) throw new Error(`使い方: ${usage}`);
  };
  switch (cmd) {
    case 'look':
      return { cmd, term: args.join(' ').trim() || null };
    case 'go':
      need(1, 'go <ローカルパス>');
      return { cmd, path: args[0] };
    case 'as':
      need(1, 'as <利用者> [パス]');
      if (!USERS.includes(args[0])) throw new Error(`利用者は ${USERS.join('|')} のいずれかです`);
      return { cmd, user: args[0], path: args[1] ?? null };
    case 'tab':
      need(1, 'tab <new|番号>');
      if (args[0] === 'new') return { cmd, tab: 'new' };
      if (!/^\d+$/.test(args[0])) throw new Error('使い方: tab <new|番号>');
      return { cmd, tab: Number(args[0]) };
    case 'click':
      need(1, 'click <ref> [accept]');
      if (!REF.test(args[0])) throw new Error(`参照の形式が不正です: ${args[0]}`);
      if (args[1] && args[1] !== 'accept') throw new Error('使い方: click <ref> [accept]');
      return { cmd, ref: args[0], accept: args[1] === 'accept' };
    case 'fill':
      need(1, 'fill <ref> <値>');
      if (!REF.test(args[0])) throw new Error(`参照の形式が不正です: ${args[0]}`);
      return { cmd, ref: args[0], value: args.slice(1).join(' ') };
    case 'key':
      need(1, 'key <キー>');
      if (!KEY.test(args[0])) throw new Error(`使えないキーです: ${args[0]}`);
      return { cmd, key: args[0] };
    case 'size': {
      need(2, 'size <幅> <高さ>');
      const [w, h] = args.map(Number);
      if (![w, h].every((v) => Number.isInteger(v) && v >= 200 && v <= 4000)) throw new Error('幅と高さは200から4000の整数です');
      return { cmd, width: w, height: h };
    }
    case 'get':
      need(1, 'get </api/...>');
      return { cmd, path: args[0] };
    case 'back':
    case 'reload':
    case 'hooks':
    case 'shot':
      return { cmd };
    default:
      throw new Error(`不明な操作: ${cmd}。${HELP}`);
  }
};

// ---- ブラウザ ----

const short = (s, n) => {
  const t = String(s ?? '').replace(/\s+/g, ' ').trim();
  return t.length > n ? `${t.slice(0, n)}…` : t;
};

const isTextLike = (buf) => buf.length && !buf.subarray(0, 512).includes(0);

export async function openBrowser({ baseUrl, fakeTraqUrl, dir }) {
  const { chromium } = await import('@playwright/test');
  const base = new URL(baseUrl);
  const allowedOrigins = new Set([base.origin]);
  if (fakeTraqUrl) allowedOrigins.add(new URL(fakeTraqUrl).origin);
  fs.mkdirSync(dir, { recursive: true });

  const browser = await chromium.launch({ headless: true });
  const users = new Map(); // user -> { context, pages: [] }
  let current = null; // { user, index }
  let viewport = { width: 1280, height: 800 };
  let shotCount = 0;
  let hookCount = null;
  // 直前の操作以降に集まる手掛かり
  let api = [];
  let notes = [];
  let pendingDownloads = [];
  let acceptNext = false;
  let expectedDownloads = 0;
  let popup = null;
  let lastEntries = [];
  let lastPage = null;

  const inflight = new Map(); // page -> count
  const lastActivity = new Map();

  const watchPage = (user, page) => {
    inflight.set(page, 0);
    const bump = (d) => {
      inflight.set(page, Math.max(0, (inflight.get(page) ?? 0) + d));
      lastActivity.set(page, Date.now());
    };
    page.on('request', () => bump(1));
    page.on('requestfinished', () => bump(-1));
    page.on('requestfailed', (req) => {
      bump(-1);
      const u = new URL(req.url());
      if (allowedOrigins.has(u.origin) && req.failure()?.errorText !== 'net::ERR_ABORTED') {
        notes.push(`通信失敗 ${req.method()} ${u.pathname} ${req.failure()?.errorText}`);
      }
    });
    page.on('response', async (res) => {
      if (/^attachment/i.test(res.headers()['content-disposition'] ?? '')) expectedDownloads++;
      const u = new URL(res.url());
      if (u.origin !== base.origin || !u.pathname.startsWith('/api/')) return;
      const item = { line: `${res.request().method()} ${u.pathname}${u.search ? '?…' : ''} ${res.status()}` };
      api.push(item);
      if (res.status() >= 400) {
        try {
          item.line += ` ${short(await res.text(), 100)}`;
        } catch {}
      }
    });
    page.on('console', (msg) => {
      if (msg.type() === 'error' || (msg.type() === 'warning' && msg.text().includes('[Vue warn]'))) {
        notes.push(`console.${msg.type()}: ${short(msg.text(), 140)}`);
      }
    });
    page.on('popup', (np) => (popup = { user, page: np }));
    page.on('pageerror', (err) => notes.push(`例外: ${short(err.message, 140)}`));
    page.on('dialog', async (d) => {
      const accept = acceptNext || d.type() === 'alert';
      notes.push(`${d.type()}「${short(d.message(), 80)}」を${accept ? '承認' : '拒否'}${!accept ? ' (承認は click <ref> accept)' : ''}`);
      acceptNext = false;
      try {
        await (accept ? d.accept() : d.dismiss());
      } catch {}
    });
    page.on('download', (dl) => {
      expectedDownloads = Math.max(0, expectedDownloads - 1);
      pendingDownloads.push(
        (async () => {
          const name = dl.suggestedFilename().replace(/[^\w.\-]+/g, '_').slice(0, 80) || 'download';
          const file = path.join(dir, 'downloads', name);
          fs.mkdirSync(path.dirname(file), { recursive: true });
          await dl.saveAs(file);
          const buf = fs.readFileSync(file);
          const excerpt = isTextLike(buf) ? short(buf.subarray(0, 600).toString('utf8'), 200) : '(バイナリ)';
          notes.push(`ダウンロード ${name} ${buf.length}B: ${excerpt}`);
        })().catch((e) => notes.push(`ダウンロード失敗: ${short(e.message, 80)}`)),
      );
    });
    page.on('close', () => {
      const s = users.get(user);
      if (!s) return;
      const i = s.pages.indexOf(page);
      if (i >= 0) s.pages.splice(i, 1);
      if (current?.user === user && current.index >= s.pages.length) current.index = Math.max(0, s.pages.length - 1);
    });
  };

  const ensureUser = async (user) => {
    let s = users.get(user);
    if (s) return s;
    const context = await browser.newContext({ baseURL: base.origin, acceptDownloads: true, viewport, serviceWorkers: 'block' });
    context.setDefaultTimeout(ACTION_TIMEOUT);
    context.setDefaultNavigationTimeout(15000);
    await context.addCookies([{ name: 'e2e_user', value: encodeURIComponent(user), domain: base.hostname, path: '/' }]);
    await context.route('**/*', async (route) => {
      const req = route.request();
      let u;
      try {
        u = new URL(req.url());
      } catch {
        return route.abort('blockedbyclient');
      }
      if (u.protocol === 'data:' || u.protocol === 'blob:') return route.continue();
      if (allowedOrigins.has(u.origin) && !(u.origin === base.origin && u.pathname.startsWith('/_e2e/'))) {
        return route.continue();
      }
      if (req.resourceType() === 'image') {
        return route.fulfill({ status: 200, contentType: 'image/png', body: TRANSPARENT_PNG });
      }
      if (req.isNavigationRequest()) {
        notes.push(`外部への移動を遮断: ${short(u.origin + u.pathname, 80)}`);
        // blockedbyclient だと Chromium がエラー画面に遷移し、戻っても入力内容が失われる。
        return route.abort('aborted');
      }
      return route.abort('blockedbyclient');
    });
    s = { context, pages: [] };
    users.set(user, s);
    context.on('page', (page) => {
      if (!s.pages.includes(page)) s.pages.push(page);
      watchPage(user, page);
    });
    return s;
  };

  const newTab = async (user, url) => {
    const s = await ensureUser(user);
    const page = await s.context.newPage();
    if (!s.pages.includes(page)) s.pages.push(page);
    current = { user, index: s.pages.indexOf(page) };
    if (url) await page.goto(url, { waitUntil: 'domcontentloaded' });
    return page;
  };

  const page = () => {
    if (!current) throw new Error('まだページがありません。go <パス> で開始してください');
    const p = users.get(current.user)?.pages[current.index];
    if (!p) throw new Error('タブが閉じられました。tab <番号> か go <パス> を使ってください');
    return p;
  };

  // ネットワークが静かになるまで短く待つ (固定の長い待ちはしない)
  const settle = async (p, { quick = false } = {}) => {
    const start = quick ? 0 : Date.now();
    await p.waitForLoadState('domcontentloaded', { timeout: SETTLE_MAX_MS }).catch(() => {});
    while (Date.now() - start < SETTLE_MAX_MS) {
      const idle =
        (inflight.get(p) ?? 0) === 0 && expectedDownloads === 0 && Date.now() - Math.max(start, lastActivity.get(p) ?? 0) >= SETTLE_QUIET_MS;
      if (idle) break;
      await new Promise((r) => setTimeout(r, 40));
    }
    expectedDownloads = 0;
    if (pendingDownloads.length) {
      const all = Promise.all(pendingDownloads);
      pendingDownloads = [];
      await Promise.race([all, new Promise((r) => setTimeout(r, SETTLE_MAX_MS))]);
    }
  };

  const checkLocal = (p) => {
    const u = new URL(p.url());
    if (u.protocol === 'about:') return;
    if (u.origin !== base.origin) {
      notes.push(`ローカル外の ${short(u.origin, 60)} に出たため戻しました`);
      return p.goBack({ waitUntil: 'domcontentloaded' }).catch(() => p.goto(base.origin + '/', { waitUntil: 'domcontentloaded' }));
    }
  };

  const locate = (p, ref) => {
    if (lastPage !== p || !lastEntries.some((e) => e.ref === ref)) {
      throw new Error(`参照 ${ref} は現在の画面にありません。look で最新の参照を確認してください`);
    }
    return p.getByRef(ref);
  };

  const actionError = (err, ref) => {
    const msg = String(err?.message ?? err);
    if (/Timeout|timeout/.test(msg)) {
      return new Error(`${ref ? `参照 ${ref} の` : ''}操作が${ACTION_TIMEOUT}ms以内に完了しませんでした (無効・非表示・他要素に隠れている可能性)。look で確認してください`);
    }
    return new Error(short(msg.split('\n')[0], 200));
  };

  const hookLines = async () => {
    if (!fakeTraqUrl) throw new Error('偽 traQ の URL がありません');
    const res = await fetch(new URL('/_test/webhooks', fakeTraqUrl), { signal: AbortSignal.timeout(ACTION_TIMEOUT) });
    const { webhooks = [] } = await res.json();
    hookCount = webhooks.length;
    return [
      `偽 traQ の Webhook 受信ログ (環境全体・個人への配信は未確認) 全${webhooks.length}件 (新しい順)`,
      ...webhooks.slice(-5).reverse().map((w) => `- ${w.receivedAt?.slice(11, 19)} ${w.validSignature ? '' : '署名不正 '}${short(w.message, 230)}`),
    ].join('\n');
  };

  const newHooks = async () => {
    if (!fakeTraqUrl) return null;
    try {
      const res = await fetch(new URL('/_test/webhooks', fakeTraqUrl), { signal: AbortSignal.timeout(800) });
      const n = (await res.json()).webhooks?.length ?? 0;
      const prev = hookCount;
      hookCount = n;
      return prev !== null && n > prev ? `偽 traQ の Webhook+${n - prev} (環境全体、hooks で内容)` : null;
    } catch {
      return null;
    }
  };

  // 操作で開いた新しいタブへ移る。ローカル外なら閉じる
  const followPopup = async () => {
    if (!popup) return;
    const { user, page: np } = popup;
    popup = null;
    await np.waitForLoadState('domcontentloaded', { timeout: SETTLE_MAX_MS }).catch(() => {});
    const s = users.get(user);
    if (np.isClosed() || !s?.pages.includes(np)) return;
    if (new URL(np.url()).origin !== base.origin) {
      notes.push(`ローカル外の新しいタブを閉じました: ${short(np.url(), 60)}`);
      await np.close();
      return;
    }
    current = { user, index: s.pages.indexOf(np) };
    notes.push('新しいタブが開きました');
  };

  const observe = async ({ term = null, extra = null, target, quick = false } = {}) => {
    const first = page();
    await settle(first, { quick });
    await followPopup();
    const p = page();
    if (p !== first) await settle(p);
    if (!quick && new URL(p.url()).pathname === '/explorer') {
      const pending = p.getByRole('button', { name: /\(\?\)$/ }).first();
      await pending.waitFor({ state: 'hidden', timeout: 1_200 }).catch(() => notes.push('一覧の件数は取得中'));
    }
    const entries = compressSnapshot(await p.ariaSnapshotJSON({ mode: 'ai', timeout: ACTION_TIMEOUT }));
    lastEntries = entries;
    lastPage = p;
    const s = users.get(current.user);
    const u = new URL(p.url());
    const title = await p.title().catch(() => '');
    const head = [
      `${current.user} タブ${current.index + 1}/${s.pages.length} ${u.origin === base.origin ? u.pathname + u.search + u.hash : p.url()}${title ? ` 「${short(title, 30)}」` : ''}`,
    ];
    const hooks = await newHooks();
    if (hooks) notes.push(hooks);
    if (api.length) {
      const counts = new Map();
      for (const a of api) counts.set(a.line, (counts.get(a.line) ?? 0) + 1);
      const lines = [...counts].map(([l, n]) => (n > 1 ? `${l} ×${n}` : l));
      head.push(`API: ${lines.slice(-6).join(' / ')}${lines.length > 6 ? ` ほか${lines.length - 6}種` : ''}`);
    }
    if (notes.length) head.push(...[...new Set(notes)].slice(-5).map((n) => `! ${n}`));
    if (extra) head.push(extra);
    api = [];
    notes = [];
    const headText = head.join('\n');
    const screen = renderScreen(entries, Math.max(400, TEXT_BUDGET - headText.length), term);
    const result = {
      text: `${headText}\n${term ? `画面 (「${term}」を含む部分):` : '画面:'}\n${screen}`,
      state: fingerprint({ user: current.user, url: p.url(), entries }),
    };
    if (target) result.target = target;
    return result;
  };

  const handlers = {
    look: async ({ term }) => observe({ term, quick: true }),
    go: async ({ path: p }) => {
      const url = localPath(baseUrl, p);
      if (!current) await newTab('cp20', null);
      await page().goto(url, { waitUntil: 'domcontentloaded' });
      return observe();
    },
    as: async ({ user, path: p }) => {
      const here = current ? new URL(page().url()) : null;
      const url = p ? localPath(baseUrl, p) : here?.origin === base.origin ? here.href : `${base.origin}/`;
      const s = users.get(user);
      if (!s || !s.pages.length) {
        await newTab(user, url);
      } else {
        current = { user, index: Math.min(current?.user === user ? current.index : 0, s.pages.length - 1) };
        if (p) await page().goto(url, { waitUntil: 'domcontentloaded' });
      }
      return observe();
    },
    tab: async ({ tab }) => {
      if (!current) throw new Error('まだページがありません');
      if (tab === 'new') {
        const u = page().url();
        await newTab(current.user, new URL(u).origin === base.origin ? u : null);
      } else {
        const s = users.get(current.user);
        if (tab < 1 || tab > s.pages.length) throw new Error(`タブは1から${s.pages.length}です`);
        current = { user: current.user, index: tab - 1 };
        await page().bringToFront();
      }
      return observe();
    },
    click: async ({ ref, accept }) => {
      const p = page();
      const loc = locate(p, ref);
      const target = describeTarget(lastEntries, ref);
      const before = p.url();
      const href = lastEntries.find((e) => e.ref === ref)?.node.url;
      acceptNext = accept;
      try {
        await loc.click();
        // SPA の遷移はクリック完了後に始まることがある。
        if (href && href.startsWith('/') && !href.startsWith('//') && new URL(href, before).href !== before && !pendingDownloads.length) {
          await p.waitForURL((url) => url.href !== before, { timeout: 1_000 }).catch(() => {
            if (!popup && !notes.length) notes.push('同じ URL のまま。再操作の前に look で確認');
          });
        }
      } catch (e) {
        throw actionError(e, ref);
      }
      await checkLocal(p);
      return observe({ target });
    },
    fill: async ({ ref, value }) => {
      const p = page();
      const loc = locate(p, ref);
      const target = describeTarget(lastEntries, ref);
      const role = lastEntries.find((e) => e.ref === ref)?.node.role;
      try {
        if (role === 'combobox' && (await loc.evaluate((el) => el.tagName === 'SELECT'))) {
          await loc.selectOption({ label: value }).catch(() => loc.selectOption(value));
        } else if (role === 'checkbox' || role === 'radio' || role === 'switch') {
          await loc.setChecked(!/^(false|off|0|いいえ)$/i.test(value));
        } else {
          await loc.fill(value);
          if (role === 'searchbox' && new URL(p.url()).pathname === '/explorer') {
            await p.waitForURL((url) => (url.searchParams.get('search') ?? '') === value.trim(), { timeout: 1_200 })
              .catch(() => notes.push('検索語が URL に未反映。結果は look で再確認'));
          }
        }
      } catch (e) {
        throw actionError(e, ref);
      }
      return observe({ target });
    },
    key: async ({ key }) => {
      const p = page();
      try {
        await p.keyboard.press(key);
      } catch (e) {
        throw actionError(e);
      }
      await checkLocal(p);
      return observe({ target: key });
    },
    back: async () => {
      const p = page();
      const res = await p.goBack({ waitUntil: 'domcontentloaded' }).catch((e) => {
        throw actionError(e);
      });
      if (p.url() === 'about:blank') {
        await p.goForward({ waitUntil: 'domcontentloaded' }).catch(() => {});
        throw new Error('これ以上戻れません');
      }
      await checkLocal(p);
      return observe();
    },
    reload: async () => {
      await page().reload({ waitUntil: 'domcontentloaded' }).catch((e) => {
        throw actionError(e);
      });
      return observe();
    },
    size: async ({ width, height }) => {
      viewport = { width, height };
      for (const s of users.values()) for (const p of s.pages) await p.setViewportSize(viewport);
      return observe({ extra: `画面サイズ ${width}x${height}` });
    },
    get: async ({ path: p }) => {
      const url = localPath(baseUrl, p, { api: true });
      if (!current) throw new Error('まだ利用者がいません');
      const res = await users.get(current.user).context.request.get(url, { maxRedirects: 0, failOnStatusCode: false, timeout: 10000 });
      let body = await res.text();
      try {
        body = JSON.stringify(JSON.parse(body));
      } catch {}
      const loc = res.headers()['location'];
      return {
        text: `${current.user} GET ${p} → ${res.status()}${loc ? ` Location: ${loc}` : ''}\n${short(body, TEXT_BUDGET - 100)}`,
        state: `${current.user} GET ${normalizePath(url)} ${res.status()}`,
        target: p,
      };
    },
    hooks: async () => {
      const text = await hookLines();
      return { text: text.length > TEXT_BUDGET ? `${text.slice(0, TEXT_BUDGET)}…` : text, state: `hooks ${hookCount}` };
    },
    shot: async () => {
      const p = page();
      const file = path.join(dir, `shot-${String(++shotCount).padStart(3, '0')}-${current.user}.png`);
      await p.screenshot({ path: file });
      const r = await observe({ extra: `保存: ${file}` });
      return r;
    },
  };

  let queue = Promise.resolve();
  const act = (argv) => {
    const run = async () => {
      const cmd = parseCommand(argv);
      if (!current && !['go', 'as'].includes(cmd.cmd)) throw new Error('最初に go <パス> で開始してください');
      acceptNext = false;
      try {
        return await handlers[cmd.cmd](cmd);
      } finally {
        acceptNext = false;
      }
    };
    const r = queue.then(run, run);
    queue = r.catch(() => {});
    return r;
  };

  return {
    act,
    close: async () => {
      await queue;
      await browser.close().catch(() => {});
    },
  };
}
