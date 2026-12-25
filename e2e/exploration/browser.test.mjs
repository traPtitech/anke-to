// 通常の check-harness では純粋な関数だけを検査する。
// 実ブラウザでの確認は明示的に: node e2e/exploration/browser.test.mjs --browser
import assert from 'node:assert/strict';
import fs from 'node:fs';
import http from 'node:http';
import os from 'node:os';
import path from 'node:path';
import { after, before, describe, test } from 'node:test';
import { localPath, parseCommand } from './browser.mjs';
import { compressSnapshot, fingerprint, normalizePath, renderScreen } from './screen.mjs';

const SNAPSHOT = [
  { role: 'generic', ref: 'e1', children: [
    { role: 'banner', ref: 'e2', children: [{ role: 'link', name: 'anke-to', ref: 'e3', url: '/' }] },
    { role: 'main', ref: 'e4', children: [
      { role: 'heading', name: 'アンケート一覧', level: 1, ref: 'e5' },
      { role: 'generic', ref: 'e6', children: ['更新 12:34', { role: 'textbox', name: '検索', text: 'abc', ref: 'e7' }] },
      { role: 'table', ref: 'e8', children: [{ role: 'row', name: '第3回 アンケート 締切 2026/12/16', ref: 'e9', children: [
        { role: 'cell', name: '第3回 アンケート', ref: 'e10', children: [
          { role: 'link', name: '第3回 アンケート', ref: 'e11', url: '/questionnaires/3' },
        ] },
        { role: 'cell', name: '締切 2026/12/16', ref: 'e12' },
      ] }] },
      { role: 'checkbox', name: '締切済みも表示', checked: true, ref: 'e13' },
    ] },
    { role: 'dialog', name: '削除しますか', ref: 'e14', children: [{ role: 'button', name: '削除', ref: 'e15' }] },
  ] },
];

describe('スナップショットの圧縮', () => {
  const entries = compressSnapshot(SNAPSHOT);
  const text = renderScreen(entries, 1500);

  test('名前のない入れ物と URL 行を省き、操作できる要素だけ参照を残す', () => {
    assert.doesNotMatch(text, /generic|\/url|cursor=pointer/);
    assert.match(text, /link "第3回 アンケート" \[e11\]/);
    assert.match(text, /textbox "検索": abc \[e7\]/);
    assert.match(text, /checkbox "締切済みも表示" \[checked\] \[e13\]/);
    assert.match(text, /heading "アンケート一覧" \[level=1\]$/m);
    assert.doesNotMatch(text, /\[e5\]|\[e8\]/);
  });

  test('ダイアログを先頭に出す', () => {
    assert.match(text.split('\n')[0], /^dialog "削除しますか"/);
  });

  test('予算を超えると残りの行数と look の案内を出す', () => {
    const cut = renderScreen(entries, 120);
    assert.ok(cut.length < 220);
    assert.match(cut, /…\(残り\d+行。look \+\d+ \/ look <語>\)/);
  });

  test('look の語は一致した行と祖先だけを出す', () => {
    const hit = renderScreen(entries, 1500, '締切済');
    assert.match(hit, /main/);
    assert.match(hit, /checkbox "締切済みも表示"/);
    assert.doesNotMatch(hit, /アンケート一覧/);
    assert.match(renderScreen(entries, 1500, '存在しない'), /一致する要素はありません/);
  });

  test('長い一覧は数件だけ出して件数にまとめ、ボタン名を繰り返す子の文字列は省く', () => {
    const items = Array.from({ length: 10 }, (_, i) => ({
      role: 'listitem', children: [{ role: 'link', name: '項目' + i, ref: 'e' + (i + 30) }],
    }));
    const entries = compressSnapshot([{ role: 'main', children: [
      { role: 'button', name: '未回答 (3)', ref: 'e2', children: ['未回答', '(3)'] },
      { role: 'list', children: items }, { role: 'button', name: '次へ', ref: 'e6' },
    ] }]);
    const text = renderScreen(entries, 1500);
    assert.doesNotMatch(text, /^\s+未回答$|\(3\)$/m);
    assert.match(text, /link "項目5"/);
    assert.doesNotMatch(text, /項目6/);
    assert.match(text, /…listitem ほか4件 .*\n button "次へ" \[e6\]/);
    const more = text.match(/look (\+\d+)/)[1];
    assert.match(renderScreen(entries, 1500, more), /link "項目6"/);
    assert.match(renderScreen(entries, 1500, '項目8'), /link "項目8" \[e38\]/);
  });

  test('指紋は ref・数字・入力値の揺らぎに左右されず、操作可能な状態の変化で変わる', () => {
    const url = 'http://localhost:1/questionnaires/3?tab=1';
    const fp = fingerprint({ user: 'cp20', url, entries });
    const shifted = JSON.parse(JSON.stringify(SNAPSHOT).replace(/"ref":"e/g, '"ref":"e9')
      .replace('12:34', '12:35').replace('abc', 'xyz').replace('第3回', '第4回'));
    assert.equal(fingerprint({ user: 'cp20', url: 'http://localhost:1/questionnaires/4?tab=2', entries: compressSnapshot(shifted) }), fp);
    assert.notEqual(fingerprint({ user: 'cp20', url, entries: compressSnapshot(JSON.parse(JSON.stringify(SNAPSHOT).replace('"checked":true', '"checked":false'))) }), fp);
    assert.notEqual(fingerprint({ user: 'alice', url, entries }), fp);
    assert.match(fp, /^cp20 \/questionnaires\/:id\?tab [0-9a-f]{10}$/);
  });
});

describe('コマンドとパスの検証', () => {
  test('ローカルパスだけを許す', () => {
    const base = 'http://127.0.0.1:5000';
    assert.equal(localPath(base, '/explorer?x=1'), 'http://127.0.0.1:5000/explorer?x=1');
    for (const bad of ['https://example.com/', '//example.com/x', 'javascript:alert(1)', 'explorer', '/\\example.com', '/_e2e/as/alice']) {
      assert.throws(() => localPath(base, bad), bad);
    }
    assert.throws(() => localPath(base, '/explorer', { api: true }), /api/);
    assert.equal(normalizePath('http://h/questionnaires/12/edit'), '/questionnaires/:id/edit');
  });

  test('操作を解釈し、不正な入力は復帰可能なエラーにする', () => {
    assert.deepEqual(parseCommand(['fill', 'e7', '新しい', '名前']), { cmd: 'fill', ref: 'e7', value: '新しい 名前' });
    assert.deepEqual(parseCommand(['click', 'f1e3', 'accept']), { cmd: 'click', ref: 'f1e3', accept: true });
    assert.deepEqual(parseCommand(['as', 'alice']), { cmd: 'as', user: 'alice', path: null });
    assert.deepEqual(parseCommand(['tab', '2']), { cmd: 'tab', tab: 2 });
    assert.deepEqual(parseCommand(['key', 'Shift+Tab']), { cmd: 'key', key: 'Shift+Tab' });
    for (const bad of [[], ['eval', '1'], ['as', 'mallory'], ['click', 'button'], ['click', 'e1', 'force'], ['key', 'a;b'], ['size', '10', '10'], ['tab', 'x']]) {
      assert.throws(() => parseCommand(bad), JSON.stringify(bad));
    }
  });
});

// ---- 実ブラウザ (明示的に --browser を付けたときだけ) ----

const PAGES = {
  '/': `<title>ホーム</title><h1>ホーム</h1><main>
    <p>現在 <span id=t></span></p><script>setInterval(()=>t.textContent=new Date().toISOString(),50)</script>
    <a href="/form">フォームへ</a>
    <a href="https://example.com/">外部リンク</a>
    <img src="https://image-proxy.trap.jp/icon.png" alt="アイコン">
    <button onclick="if(confirm('本当に作成しますか')) fetch('/api/things',{method:'POST'}).then(r=>r.json()).then(j=>out.textContent='作成 '+j.id)">作成</button>
    <output id=out></output>
    <a href="/dl.csv" download>CSV</a>
    <button onclick="window.open('/form')">別タブ</button>
    <button onclick="fetch('https://example.com/leak')">漏洩</button>
    <ul>${Array.from({ length: 80 }, (_, i) => `<li>項目 ${i} の長い説明文がここに入ります</li>`).join('')}<li>最後の宝物</li></ul>
  </main>`,
  '/explorer': `<button id="counts">すべて (?)</button><script>setTimeout(() => counts.textContent='すべて (3)', 550)</script>
    <label>検索<input type="search" oninput="setTimeout(() => {
      history.replaceState(null, '', this.value ? '?search=' + encodeURIComponent(this.value) : '/explorer');
      counts.textContent='すべて (?)';
      setTimeout(() => counts.textContent=this.value ? 'すべて (0)' : 'すべて (3)', 420);
    }, 300)"></label>
    <a href="/form" onclick="event.preventDefault();setTimeout(()=>location.assign('/form'), 270)">回答する</a>`,
  '/form': `<title>フォーム</title><main><h1>フォーム</h1>
    <label>名前 <input id=n></label>
    <label>種類 <select id=s><option>単一</option><option>複数</option></select></label>
    <label><input type=checkbox id=c> 匿名</label>
    <button onclick="fetch('/api/fail',{method:'POST'}).then(r=>{st.textContent='結果 '+r.status+' '+n.value+' '+s.value+' '+c.checked})">送信</button>
    <p id=st></p></main>`,
};

describe('実ブラウザ', { skip: !process.argv.includes('--browser') && '--browser を付けたときだけ実行' }, () => {
  let server;
  let fake;
  let browser;
  let dir;
  let baseUrl;
  const user = (req) => decodeURIComponent(/e2e_user=([^;]+)/.exec(req.headers.cookie ?? '')?.[1] ?? '');

  before(async () => {
    const { startFakeTraq } = await import('../harness/fake-traq.mjs');
    const { openBrowser } = await import('./browser.mjs');
    fake = await startFakeTraq();
    server = http.createServer((req, res) => {
      const u = new URL(req.url, 'http://x');
      if (u.pathname === '/api/me') return res.writeHead(200, { 'content-type': 'application/json' }).end(JSON.stringify({ user: user(req) }));
      if (u.pathname === '/api/redirect') return res.writeHead(302, { location: '/api/me' }).end();
      if (u.pathname === '/api/things') return res.writeHead(201, { 'content-type': 'application/json' }).end('{"id":7}');
      if (u.pathname === '/api/fail') return res.writeHead(403, { 'content-type': 'application/json' }).end('{"message":"権限がありません"}');
      if (u.pathname === '/dl.csv') return res.writeHead(200, { 'content-type': 'text/csv', 'content-disposition': 'attachment; filename="answers.csv"' }).end('id,回答\n1,はい\n');
      const page = PAGES[u.pathname];
      if (!page) return res.writeHead(404).end('not found');
      res.writeHead(200, { 'content-type': 'text/html; charset=utf-8' }).end(`<!doctype html><meta charset=utf-8><body data-user="${user(req)}">${page}`);
    });
    await new Promise((r) => server.listen(0, '127.0.0.1', r));
    baseUrl = `http://127.0.0.1:${server.address().port}`;
    dir = fs.mkdtempSync(path.join(os.tmpdir(), 'browser-test-'));
    browser = await openBrowser({ baseUrl, fakeTraqUrl: fake.baseUrl, dir });
  });

  after(async () => {
    await browser?.close();
    await fake?.close();
    server?.close();
    if (dir) fs.rmSync(dir, { recursive: true, force: true });
  });

  const ref = (text, pattern) => {
    const m = text.split('\n').find((l) => pattern.test(l))?.match(/\[((?:f\d+)?e\d+)\]\s*$/);
    assert.ok(m, `${pattern} の参照がありません:\n${text}`);
    return m[1];
  };

  test('観察・確認ダイアログ・遮断・ダウンロード・タブ・利用者の分離', async () => {
    let r = await browser.act(['go', '/']);
    assert.match(r.text, /^cp20 タブ1\/1 \/ 「ホーム」/);
    assert.ok(r.text.length <= 1700, `長すぎる: ${r.text.length}`);
    assert.match(r.text, /look <語>/);
    const state = r.state;
    assert.equal((await browser.act(['look'])).state, state, '時刻の揺らぎで指紋が変わった');
    assert.match((await browser.act(['look', '宝物'])).text, /最後の宝物/);

    r = await browser.act(['click', ref(r.text, /button "作成"/)]);
    assert.equal(r.target, 'button "作成"');
    assert.match(r.text, /confirm「本当に作成しますか」を拒否/);
    assert.doesNotMatch(r.text, /POST \/api\/things/);
    r = await browser.act(['click', ref(r.text, /button "作成"/), 'accept']);
    assert.match(r.text, /承認/);
    assert.match(r.text, /API: POST \/api\/things 201/);
    assert.match(r.text, /作成 7/);

    r = await browser.act(['click', ref(r.text, /button "漏洩"/)]);
    assert.doesNotMatch(r.text, /API: .*example/);
    r = await browser.act(['click', ref(r.text, /link "外部リンク"/)]);
    assert.match(r.text, /^cp20 タブ1\/1 \/ /);
    assert.match(r.text, /外部への移動を遮断/);
    assert.match(r.text, /作成 7/, '外部リンクを遮断しても直前の操作結果を残す');

    r = await browser.act(['click', ref(r.text, /link "CSV"/)]);
    assert.match(r.text, /ダウンロード answers\.csv \d+B: id,回答 1,はい/);

    await assert.rejects(browser.act(['click', 'e999']), /参照 e999 は現在の画面にありません/);
    await assert.rejects(browser.act(['go', 'https://example.com/']), /ローカルパス/);
    await assert.rejects(browser.act(['eval', 'document.cookie']), /不明な操作/);

    r = await browser.act(['click', ref(r.text, /button "別タブ"/)]);
    assert.match(r.text, /^cp20 タブ2\/2 \/form/);
    assert.match(r.text, /新しいタブが開きました/);

    r = await browser.act(['fill', ref(r.text, /textbox "名前"/), '花子 さん']);
    assert.equal(r.target, 'textbox "名前"');
    r = await browser.act(['fill', ref(r.text, /combobox "種類"/), '複数']);
    r = await browser.act(['fill', ref(r.text, /checkbox "匿名"/), 'on']);
    r = await browser.act(['click', ref(r.text, /button "送信"/)]);
    assert.match(r.text, /API: POST \/api\/fail 403 \{"message":"権限がありません"\}/);
    assert.match(r.text, /結果 403 花子 さん 複数 true/);

    r = await browser.act(['tab', '1']);
    assert.match(r.text, /^cp20 タブ1\/2 \/ /);
    r = await browser.act(['as', 'alice', '/form']);
    assert.match(r.text, /^alice タブ1\/1 \/form/);
    assert.notEqual(r.state.split(' ')[0], 'cp20');
    r = await browser.act(['get', '/api/me']);
    assert.match(r.text, /^alice GET \/api\/me → 200\n\{"user":"alice"\}/);
    r = await browser.act(['get', '/api/redirect']);
    assert.match(r.text, /→ 302 Location: \/api\/me/);
    await assert.rejects(browser.act(['get', '/form']), /\/api\//);
    r = await browser.act(['as', 'cp20']);
    assert.match(r.text, /^cp20 タブ1\/2 \/ /);
    r = await browser.act(['get', '/api/me']);
    assert.match(r.text, /"user":"cp20"/);

    await fetch(`${fake.baseUrl}/webhooks/w1`, { method: 'POST', body: '回答がありました' });
    r = await browser.act(['reload']);
    assert.match(r.text, /偽 traQ.*Webhook\+1/);
    r = await browser.act(['hooks']);
    assert.match(r.text, /偽 traQ.*環境全体.*個人への配信は未確認.*全1件[\s\S]*回答がありました/);

    r = await browser.act(['size', '390', '700']);
    assert.match(r.text, /390x700/);
    r = await browser.act(['shot']);
    const shot = /保存: (\S+\.png)/.exec(r.text)[1];
    assert.ok(fs.statSync(shot).size > 0);
    r = await browser.act(['key', 'Tab']);
    await assert.rejects(browser.act(['back']), /これ以上戻れません/);
    assert.match((await browser.act(['look'])).text, /^cp20 タブ1\/2 \/ /);
    await browser.act(['go', '/form']);
    r = await browser.act(['back']);
    assert.match(r.text, /^cp20 タブ1\/2 \/ /);
  });

  test('一覧の件数やリンクからの非同期遷移が確定する前の表示を返さない', async () => {
    const list = await browser.act(['go', '/explorer']);
    assert.match(list.text, /すべて \(3\)/);
    const form = await browser.act(['click', ref(list.text, /link "回答する"/)]);
    assert.match(form.text, /\/form 「フォーム」/);
  });

  test('一覧の検索とクリアでは最後の入力に対応する URL と件数を返す', async () => {
    const list = await browser.act(['go', '/explorer']);
    const search = (screen, value) => browser.act(['fill', ref(screen.text, /searchbox "検索"/), value]);
    const filtered = await search(list, '役員');
    assert.match(filtered.text, /\/explorer\?search=.*[\s\S]*すべて \(0\)/);
    const reset = await search(filtered, '');
    assert.doesNotMatch(reset.text, /\?search=/);
    assert.match(reset.text, /すべて \(3\)/);
  });
});
