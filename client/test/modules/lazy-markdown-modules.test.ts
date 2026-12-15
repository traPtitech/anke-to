import { existsSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { describe, expect, it, vi } from 'vitest';
import { esmEntryOf, lazyMarkdownModules, resolveFromTraqMarkdownIt } from '~/modules/lazy-markdown-modules';

const markdownDir = fileURLToPath(new URL('../../components/ui/markdown/', import.meta.url));

describe('lazyMarkdownModules', () => {
  const resolveFull = vi.fn((name: string) => `/real/${name}.mjs`);
  const plugin = lazyMarkdownModules(resolveFull);

  it('replaces katex with the lazy module', () => {
    expect(plugin.resolveId('katex', '/n/node_modules/@traptitech/markdown-it-katex/index.js')).toBe(
      `${markdownDir}lazy-katex.ts`,
    );
  });

  it('does not replace imports from the lazy modules, the packages themselves, or unrelated modules', () => {
    expect(plugin.resolveId('katex', `${markdownDir}lazy-katex.ts`)).toBeNull();
    expect(plugin.resolveId('katex', '/n/node_modules/katex/dist/contrib.mjs')).toBeNull();
    expect(plugin.resolveId('vue', '/src/app.vue')).toBeNull();
    // highlight.js は nuxt.config の alias で差し替える
    expect(plugin.resolveId('highlight.js', '/n/node_modules/@traptitech/traq-markdown-it/dist/index.mjs')).toBeNull();
  });

  it('resolves the full KaTeX module to the real file', () => {
    expect(plugin.resolveId('#markdown-highlight-full', `${markdownDir}lazy-modules.ts`)).toBeNull();
    expect(plugin.resolveId('#markdown-katex-full', `${markdownDir}lazy-modules.ts`)).toBe('/real/katex.mjs');
  });
});

describe('resolveFromTraqMarkdownIt', () => {
  it('finds the ES module entry that traq-markdown-it depends on', () => {
    const katex = resolveFromTraqMarkdownIt('katex');
    expect(katex).toMatch(/katex\/dist\/katex\.mjs$/);
    expect(existsSync(katex)).toBe(true);
  });

  it('picks the ES module entry from exports or module', () => {
    expect(esmEntryOf({ exports: { '.': { import: { default: './a.mjs' } } } })).toBe('./a.mjs');
    expect(esmEntryOf({ exports: { '.': './b.js' } })).toBe('./b.js');
    expect(esmEntryOf({ module: './c.mjs' })).toBe('./c.mjs');
    expect(() => esmEntryOf({ name: 'cjs-only' })).toThrow('cjs-only has no ES module entry');
  });
});
