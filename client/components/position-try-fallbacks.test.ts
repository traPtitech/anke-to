import { readdirSync, readFileSync } from 'node:fs';
import { join, relative } from 'node:path';
import { expect, it } from 'vitest';

// Chromium は position-try-fallbacks の先頭 5つしか試さない (6つ目以降に書いた位置は使われず、
// どこにも入らないときと同じく画面内へずらして基準の要素を覆う)。WebKit は 6つ以上も試す
const MAX_FALLBACKS = 5;
const clientRoot = join(import.meta.dirname, '..');

const styleFiles = (dir: string): string[] =>
  readdirSync(dir, { withFileTypes: true }).flatMap((entry) => {
    const path = join(dir, entry.name);
    if (entry.isDirectory()) return styleFiles(path);
    return /\.(vue|css|scss)$/.test(entry.name) ? [path] : [];
  });

it(`position-try-fallbacks には ${MAX_FALLBACKS}つまでしか書かない`, () => {
  const tooMany = ['assets', 'components', 'pages']
    .flatMap((dir) => styleFiles(join(clientRoot, dir)))
    .flatMap((file) =>
      [...readFileSync(file, 'utf8').matchAll(/position-try-fallbacks\s*:([^;}]*)/g)]
        .map((match) => match[1]!.split(',').length)
        .filter((count) => count > MAX_FALLBACKS)
        .map((count) => `${relative(clientRoot, file)}: ${count}`),
    );
  expect(tooMany).toEqual([]);
});
