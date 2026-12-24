import assert from 'node:assert/strict';
import { readdirSync, readFileSync } from 'node:fs';
import { test } from 'node:test';

test('クライアントとE2EはどちらもTypeScript 6系を使う', () => {
  for (const dir of ['client', 'e2e']) {
    const manifest = new URL(`../../${dir}/package.json`, import.meta.url);
    const { devDependencies } = JSON.parse(readFileSync(manifest, 'utf8'));
    assert.match(devDependencies.typescript, /^\^?6\.\d+\.\d+$/, `${dir} のTypeScriptは6系を指定してください`);
  }
});

test('GitHub Actions の Ubuntu ランナーは ubuntu-latest に揃える', () => {
  const dir = new URL('../workflows/', import.meta.url);
  for (const file of readdirSync(dir).filter((name) => /\.ya?ml$/.test(name))) {
    const workflow = readFileSync(new URL(file, dir), 'utf8');
    assert.doesNotMatch(workflow, /^\s*runs-on:\s*['"]?ubuntu-\d/m, file);
  }
});

test('Deploy では遅れて到着した旧版と待機中の新版を同じ枠に入れない', () => {
  const workflow = readFileSync(new URL('../workflows/deploy.yml', import.meta.url), 'utf8');
  const update = workflow.split('\n  update:\n')[1];
  assert.match(update, /^      group: deploy-anke-to-\$\{\{\s*needs\.plan\.outputs\.tag \|\| 'main'\s*\}\}$/m);
  assert.doesNotMatch(update, /cancel-in-progress:\s*true/);
});
