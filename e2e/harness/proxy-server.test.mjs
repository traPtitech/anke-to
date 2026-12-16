import assert from 'node:assert/strict';
import { test } from 'node:test';
import { mkdtemp, rm, writeFile } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { startProxyServer } from './proxy-server.mjs';

test('初回表示は要求されたページのまま利用者を設定し、利用者切り替え後の移動先は固定する', async (t) => {
  const staticDir = await mkdtemp(join(tmpdir(), 'anke-proxy-'));
  t.after(() => rm(staticDir, { recursive: true, force: true }));
  await writeFile(join(staticDir, 'index.html'), '<main>SPA</main>');
  const proxy = await startProxyServer({
    backendUrl: 'http://127.0.0.1:1323',
    staticDir,
    defaultUser: 'alice',
  });
  t.after(() => proxy.close());

  const page = await fetch(proxy.url + '/explorer?tab=mine', {
    headers: { accept: 'text/html' },
    redirect: 'manual',
  });
  assert.equal(page.status, 200);
  assert.match(page.headers.get('set-cookie'), /^e2e_user=alice;/);
  assert.equal(await page.text(), '<main>SPA</main>');

  const switched = await fetch(proxy.url + '/_e2e/as/bob?next=/other', { redirect: 'manual' });
  assert.equal(switched.status, 302);
  assert.equal(switched.headers.get('location'), '/');
  assert.match(switched.headers.get('set-cookie'), /^e2e_user=bob;/);
});
