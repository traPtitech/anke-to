import { existsSync, readdirSync, readFileSync } from 'node:fs';
import { createRequire } from 'node:module';
import { join, relative } from 'node:path';
import { describe, expect, it } from 'vitest';

// アイコンはビルド時に同梱し、Iconify API へは取りに行かない (nuxt.config.ts の icon.provider: 'none')。
// そのため @iconify-json/<prefix> を入れていない集合や、集合に無い名前を書くと何も表示されない。
const clientRoot = join(import.meta.dirname, '..');
const require = createRequire(import.meta.url);

const sourceFiles = (dir: string): string[] =>
  readdirSync(dir, { withFileTypes: true }).flatMap((entry) => {
    const path = join(dir, entry.name);
    if (entry.isDirectory()) return sourceFiles(path);
    return /\.(vue|ts)$/.test(entry.name) && !entry.name.endsWith('.test.ts') ? [path] : [];
  });

// <Icon name="mdi:xxx">、メニュー項目の icon: 'mdi:xxx'、種類ごとの表の Text: 'mdi:xxx'、nuxt.config.ts の clientBundle.icons に書いた名前
const iconPattern = /(?:\bname=|\bicon:\s*|^\s*(?:\w+:\s*)?)["']([a-z][a-z0-9]*):([a-z0-9]+(?:-[a-z0-9]+)*)["'](?!\s*:)/gm;

const loadIconNames = (prefix: string): Set<string> | null => {
  let path: string;
  try {
    path = require.resolve(`@iconify-json/${prefix}/icons.json`);
  } catch {
    return null;
  }
  const json: { icons: Record<string, unknown>; aliases?: Record<string, unknown> } = JSON.parse(
    readFileSync(path, 'utf8'),
  );
  return new Set([...Object.keys(json.icons), ...Object.keys(json.aliases ?? {})]);
};

describe('アイコン', () => {
  it('使っているアイコンはすべて同梱する集合にある', () => {
    const files = [
      ...['components', 'pages', 'composables', 'layouts'].flatMap((dir) =>
        existsSync(join(clientRoot, dir)) ? sourceFiles(join(clientRoot, dir)) : [],
      ),
      join(clientRoot, 'app.vue'),
      join(clientRoot, 'nuxt.config.ts'),
    ];
    const collections = new Map<string, Set<string> | null>();
    const missing: string[] = [];
    let found = 0;
    for (const file of files) {
      for (const [, prefix, name] of readFileSync(file, 'utf8').matchAll(iconPattern)) {
        if (!prefix || !name) continue;
        found += 1;
        if (!collections.has(prefix)) collections.set(prefix, loadIconNames(prefix));
        if (!collections.get(prefix)?.has(name)) missing.push(`${relative(clientRoot, file)}: ${prefix}:${name}`);
      }
    }
    expect(found).toBeGreaterThan(50);
    expect(missing).toEqual([]);
  });
});
