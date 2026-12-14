import type { KatexApi } from './lazy-module-types';
import { getLoadedKatex, loadKatex } from './lazy-modules';

// markdown-it-katex が使う renderToString だけを読み込み済みの KaTeX に委譲する。
// 未読み込みの間は数式のソースをそのまま返して読み込みを始め、読み込み後に再描画される。

const escapeHtml = (text: string) =>
  text.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;');

const lazyKatex: KatexApi = {
  renderToString: (expression, options) => {
    const loaded = getLoadedKatex();
    if (loaded) return loaded.renderToString(expression, options);
    loadKatex().catch((error: unknown) => console.error('Failed to load KaTeX', error));
    return escapeHtml(expression);
  },
};

export default lazyKatex;
