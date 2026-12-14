import { readdirSync, readFileSync } from 'node:fs';
import { join, relative } from 'node:path';
import { describe, expect, it } from 'vitest';

// 結果ページは回答者の数だけリンクを並べる。NuxtLink は 1 つごとの固定費 (RouterLink・ルート解決・先読みの監視) が大きく、
// 数百個並べると弱い端末で描画が数十秒かかったため、回答者へのリンクは useResponseLink と素の <a> で描く。
const root = import.meta.dirname;

const vueFiles = (dir: string): string[] =>
  readdirSync(dir, { withFileTypes: true }).flatMap((entry) => {
    const path = join(dir, entry.name);
    if (entry.isDirectory()) return vueFiles(path);
    return entry.name.endsWith('.vue') ? [path] : [];
  });

describe('結果ページのコンポーネント', () => {
  it('NuxtLink を直接使わない (回答者へのリンクは useResponseLink を使う)', () => {
    const offenders = vueFiles(root)
      .filter((file) => /<(NuxtLink|nuxt-link|RouterLink|router-link)[\s>]/.test(readFileSync(file, 'utf8')))
      .map((file) => relative(root, file));
    expect(offenders).toEqual([]);
  });
});
