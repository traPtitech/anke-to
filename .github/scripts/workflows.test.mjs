import assert from 'node:assert/strict';
import { readdirSync, readFileSync } from 'node:fs';
import { test } from 'node:test';

test('GitHub Actions の Ubuntu ランナーは ubuntu-latest に揃える', () => {
  const dir = new URL('../workflows/', import.meta.url);
  for (const file of readdirSync(dir).filter((name) => /\.ya?ml$/.test(name))) {
    const workflow = readFileSync(new URL(file, dir), 'utf8');
    assert.doesNotMatch(workflow, /^\s*runs-on:\s*['"]?ubuntu-\d/m, file);
  }
});
