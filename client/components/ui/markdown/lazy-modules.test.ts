import { beforeEach, describe, expect, it, vi } from 'vitest';
import noHighlight from './no-highlight';

const katex = { renderToString: vi.fn((expression: string) => `<span class="katex">${expression}</span>`) };
// vi.doMock の登録は次の import 時にまとめて解決され、同じパスへの登録が複数たまっていると
// vitest はそれらを並行に解決して、後に解決が終わった方を採用する (負荷次第で結果が変わる)。
// import の前にたまる登録が常に1つになるよう、登録は load と各テストの切り替えでだけ行う
const mockKatex = (fail: boolean) =>
  vi.doMock('#markdown-katex-full', () => {
    if (fail) throw new Error('chunk load failed');
    return { default: katex };
  });
vi.mock('#markdown-katex-full', () => ({ default: katex }));

// 各テストで読み込み状態を初期化する
const load = async ({ katexFails = false } = {}) => {
  vi.resetModules();
  mockKatex(katexFails);
  const modules = await import('./lazy-modules');
  const { default: lazyKatex } = await import('./lazy-katex');
  return { ...modules, lazyKatex };
};

beforeEach(() => {
  vi.clearAllMocks();
});

describe('lazy-modules', () => {
  it('needs nothing for plain text or code blocks', async () => {
    const { areLazyModulesReadyFor, loadLazyModulesFor, getLoadedKatex } = await load();
    expect(areLazyModulesReadyFor('**太字** と :stamp:')).toBe(true);
    expect(areLazyModulesReadyFor('```go\nfunc main() {}\n```')).toBe(true);
    await loadLazyModulesFor('**太字**');
    expect(getLoadedKatex()).toBeUndefined();
  });

  it('loads KaTeX only for math', async () => {
    const { areLazyModulesReadyFor, loadLazyModulesFor, getLoadedKatex } = await load();
    expect(areLazyModulesReadyFor('$x$')).toBe(false);
    await loadLazyModulesFor('$x$');
    expect(areLazyModulesReadyFor('$x$')).toBe(true);
    expect(getLoadedKatex()).toBe(katex);
  });

  it('allows retrying after a chunk fails to load', async () => {
    const { loadKatex, getLoadedKatex } = await load({ katexFails: true });
    await expect(loadKatex()).rejects.toThrow();
    mockKatex(false);
    await loadKatex();
    expect(getLoadedKatex()).toBe(katex);
  });
});

describe('no-highlight', () => {
  it('returns the escaped code without highlighting', () => {
    expect(noHighlight.getLanguage('go')).toBeUndefined();
    expect(noHighlight.highlightAuto('<a & b>').value).toBe('&lt;a &amp; b&gt;');
    expect(noHighlight.highlight('"x"', { language: 'go' }).value).toBe('&quot;x&quot;');
  });
});

describe('lazy-katex', () => {
  it('returns the escaped source until KaTeX is loaded, then delegates', async () => {
    const { lazyKatex, getLoadedKatex } = await load();
    expect(lazyKatex.renderToString('a<b')).toBe('a&lt;b');
    await vi.waitFor(() => expect(getLoadedKatex()).toBe(katex));
    expect(lazyKatex.renderToString('x')).toBe('<span class="katex">x</span>');
  });

  it('logs when loading in the background fails', async () => {
    const error = vi.spyOn(console, 'error').mockImplementation(() => {});
    const { lazyKatex } = await load({ katexFails: true });
    lazyKatex.renderToString('x');
    await vi.waitFor(() => expect(error).toHaveBeenCalledWith('Failed to load KaTeX', expect.any(Error)));
    error.mockRestore();
  });
});
