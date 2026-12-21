// @vitest-environment happy-dom
import { describe, expect, it, vi } from 'vitest';
import {
  buildRoutePreloads,
  injectAfterImportMap,
  type Manifest,
  pagePathToPattern,
  routePreloadScript,
} from '~/modules/initial-route-preload';

describe('pagePathToPattern', () => {
  it.each([
    ['pages/explorer.vue', '/explorer', true],
    ['pages/explorer.vue', '/explorer/', true],
    ['pages/explorer.vue', '/explorer/x', false],
    ['pages/questionnaires/[questionnaireId]/index.vue', '/questionnaires/12', true],
    ['pages/questionnaires/[questionnaireId]/index.vue', '/questionnaires/12/edit', false],
    ['pages/questionnaires/[questionnaireId]/result/[responseId].vue', '/questionnaires/1/result/2', true],
  ])('%s matches %s: %s', (src, path, expected) => {
    expect(new RegExp(pagePathToPattern(src)).test(path)).toBe(expected);
  });
});

const manifest: Manifest = {
  'entry.js': { file: 'entry.js', isEntry: true, imports: ['_shared.js'] },
  '_shared.js': { file: 'shared.js' },
  '_page-only.js': { file: 'page-only.js', css: ['page-only.css'] },
  'pages/questionnaires/new.vue': { file: 'new.js', imports: ['_shared.js', '_page-only.js'], css: ['new.css'] },
  'pages/questionnaires/[questionnaireId]/index.vue': { file: 'detail.js', imports: ['_page-only.js'] },
};

describe('buildRoutePreloads', () => {
  it('lists chunks not in the entry, static routes first', () => {
    expect(buildRoutePreloads(manifest, '/_nuxt/')).toEqual([
      ['^/questionnaires/new/?$', ['/_nuxt/new.js', '/_nuxt/page-only.js'], ['/_nuxt/new.css', '/_nuxt/page-only.css']],
      ['^/questionnaires/[^/]+/?$', ['/_nuxt/detail.js', '/_nuxt/page-only.js'], ['/_nuxt/page-only.css']],
    ]);
  });
});

describe('routePreloadScript', () => {
  it('adds preload links for the matching route, following redirects', () => {
    const script = routePreloadScript([['^/explorer/?$', ['/_nuxt/a.js'], ['/_nuxt/a.css']]], { '/': '/explorer' });
    window.history.replaceState(null, '', '/');
    // 実際に読み込ませないよう、追加される要素を記録するだけにする
    const added: Node[] = [];
    const append = vi.spyOn(document.head, 'appendChild').mockImplementation((node) => {
      added.push(node);
      return node;
    });
    new Function(script)();
    append.mockRestore();
    const links = added.filter((l) => l instanceof HTMLLinkElement).map((l) => [l.rel, l.getAttribute('href')]);
    expect(links).toEqual([
      ['modulepreload', '/_nuxt/a.js'],
      ['preload', '/_nuxt/a.css'],
    ]);
  });
});

describe('injectAfterImportMap', () => {
  it('places the tag after the import map', () => {
    expect(injectAfterImportMap('<head><script type="importmap">{}</script><link></head>', '<x>')).toBe(
      '<head><script type="importmap">{}</script><x><link></head>',
    );
    expect(injectAfterImportMap('<head><link></head>', '<x>')).toBe('<head><x><link></head>');
  });
});
