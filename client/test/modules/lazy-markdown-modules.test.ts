import { existsSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { describe, expect, it, vi } from 'vitest';
import { esmEntryOf, lazyMarkdownModules, resolveFromTraqMarkdownIt } from '~/modules/lazy-markdown-modules';

const markdownDir = fileURLToPath(new URL('../../components/ui/markdown/', import.meta.url));

describe('lazyMarkdownModules', () => {
  const resolveFull = vi.fn((name: string) => `/real/${name}.mjs`);
  const plugin = lazyMarkdownModules(resolveFull);

  it('replaces highlight.js and katex with the lazy modules', () => {
    expect(plugin.resolveId('highlight.js', '/n/node_modules/@traptitech/traq-markdown-it/dist/index.mjs')).toBe(
      `${markdownDir}lazy-highlight.ts`,
    );
    expect(plugin.resolveId('katex', '/n/node_modules/@traptitech/markdown-it-katex/index.js')).toBe(
      `${markdownDir}lazy-katex.ts`,
    );
  });

  it('does not replace imports from the lazy modules, the packages themselves, or unrelated modules', () => {
    expect(plugin.resolveId('katex', `${markdownDir}lazy-katex.ts`)).toBeNull();
    expect(plugin.resolveId('katex', '/n/node_modules/katex/dist/contrib.mjs')).toBeNull();
    expect(plugin.resolveId('vue', '/src/app.vue')).toBeNull();
  });

  it('resolves the full modules to the real files', () => {
    expect(plugin.resolveId('#markdown-highlight-full', `${markdownDir}lazy-modules.ts`)).toBe(
      '/real/highlight.js.mjs',
    );
    expect(plugin.resolveId('#markdown-katex-full', `${markdownDir}lazy-modules.ts`)).toBe('/real/katex.mjs');
  });
});

describe('resolveFromTraqMarkdownIt', () => {
  it('finds the ES module entries that traq-markdown-it depends on', () => {
    const hljs = resolveFromTraqMarkdownIt('highlight.js');
    const katex = resolveFromTraqMarkdownIt('katex');
    expect(hljs).toMatch(/highlight\.js\/es\/index\.js$/);
    expect(katex).toMatch(/katex\/dist\/katex\.mjs$/);
    expect(existsSync(hljs) && existsSync(katex)).toBe(true);
  });

  it('picks the ES module entry from exports or module', () => {
    expect(esmEntryOf({ exports: { '.': { import: { default: './a.mjs' } } } })).toBe('./a.mjs');
    expect(esmEntryOf({ exports: { '.': './b.js' } })).toBe('./b.js');
    expect(esmEntryOf({ module: './c.mjs' })).toBe('./c.mjs');
    expect(() => esmEntryOf({ name: 'cjs-only' })).toThrow('cjs-only has no ES module entry');
  });
});
