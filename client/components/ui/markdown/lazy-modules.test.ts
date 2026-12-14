import { beforeEach, describe, expect, it, vi } from 'vitest';

const hljs = {
  getLanguage: vi.fn((name: string) => (name === 'go' ? {} : undefined)),
  highlight: vi.fn((code: string, { language }: { language: string }) => ({
    value: `<b>${code}</b>`,
    language,
    relevance: 1,
    illegal: false,
  })),
  highlightAuto: vi.fn((code: string) => ({ value: `<i>${code}</i>`, language: 'auto', relevance: 1, illegal: false })),
};
const katex = { renderToString: vi.fn((expression: string) => `<span class="katex">${expression}</span>`) };
// vi.doMock の登録は次の import 時にまとめて解決され、同じパスへの登録が複数たまっていると
// vitest はそれらを並行に解決して、後に解決が終わった方を採用する (負荷次第で結果が変わる)。
// import の前にたまる登録が常に1つになるよう、登録は load と各テストの切り替えでだけ行う
const mockHighlight = (fail: boolean) =>
  vi.doMock('#markdown-highlight-full', () => {
    if (fail) throw new Error('chunk load failed');
    return { default: hljs };
  });
vi.mock('#markdown-highlight-full', () => ({ default: hljs }));
vi.mock('#markdown-katex-full', () => ({ default: katex }));

// 各テストで読み込み状態を初期化する
const load = async ({ highlightFails = false } = {}) => {
  vi.resetModules();
  mockHighlight(highlightFails);
  const modules = await import('./lazy-modules');
  const { default: lazyHighlight } = await import('./lazy-highlight');
  const { default: lazyKatex } = await import('./lazy-katex');
  return { ...modules, lazyHighlight, lazyKatex };
};

beforeEach(() => {
  vi.clearAllMocks();
});

describe('lazy-modules', () => {
  it('needs nothing for plain text', async () => {
    const { areLazyModulesReadyFor, loadLazyModulesFor } = await load();
    expect(areLazyModulesReadyFor('**太字** と :stamp:')).toBe(true);
    await loadLazyModulesFor('**太字**');
    expect(hljs.getLanguage).not.toHaveBeenCalled();
  });

  it('loads highlight.js only for fenced code and KaTeX only for math', async () => {
    const { areLazyModulesReadyFor, loadLazyModulesFor, getLoadedHighlighter, getLoadedKatex } = await load();
    const code = '```go\nfunc main() {}\n```';
    expect(areLazyModulesReadyFor(code)).toBe(false);
    await loadLazyModulesFor(code);
    expect(areLazyModulesReadyFor(code)).toBe(true);
    expect(getLoadedHighlighter()).toBe(hljs);
    expect(getLoadedKatex()).toBeUndefined();

    expect(areLazyModulesReadyFor('$x$')).toBe(false);
    await loadLazyModulesFor('$x$');
    expect(getLoadedKatex()).toBe(katex);
  });

  it('allows retrying after a chunk fails to load', async () => {
    const { loadHighlighter, getLoadedHighlighter } = await load({ highlightFails: true });
    await expect(loadHighlighter()).rejects.toThrow();
    mockHighlight(false);
    await loadHighlighter();
    expect(getLoadedHighlighter()).toBe(hljs);
  });
});

describe('lazy-highlight', () => {
  it('returns escaped code and starts loading before highlight.js is loaded', async () => {
    const { lazyHighlight, getLoadedHighlighter } = await load();
    expect(lazyHighlight.getLanguage('go')).toBeUndefined();
    expect(lazyHighlight.highlightAuto('<a & b>').value).toBe('&lt;a &amp; b&gt;');
    expect(() => lazyHighlight.highlight('x', { language: 'go' })).toThrow('highlight.js is not loaded');
    await vi.waitFor(() => expect(getLoadedHighlighter()).toBe(hljs));
  });

  it('delegates to highlight.js once loaded', async () => {
    const { lazyHighlight, loadHighlighter } = await load();
    await loadHighlighter();
    expect(lazyHighlight.getLanguage('go')).toEqual({});
    expect(lazyHighlight.highlight('x', { language: 'go' }).value).toBe('<b>x</b>');
    expect(lazyHighlight.highlightAuto('y', ['go']).value).toBe('<i>y</i>');
  });

  it('logs when loading in the background fails', async () => {
    const error = vi.spyOn(console, 'error').mockImplementation(() => {});
    const { lazyHighlight } = await load({ highlightFails: true });
    lazyHighlight.getLanguage('go');
    await vi.waitFor(() => expect(error).toHaveBeenCalledWith('Failed to load highlight.js', expect.any(Error)));
    error.mockRestore();
  });
});

describe('lazy-katex', () => {
  it('returns the escaped source until KaTeX is loaded, then delegates', async () => {
    const { lazyKatex, getLoadedKatex } = await load();
    expect(lazyKatex.renderToString('a<b')).toBe('a&lt;b');
    await vi.waitFor(() => expect(getLoadedKatex()).toBe(katex));
    expect(lazyKatex.renderToString('x')).toBe('<span class="katex">x</span>');
  });
});
