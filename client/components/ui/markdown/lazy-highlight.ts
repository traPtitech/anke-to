import type { HighlighterApi } from './lazy-module-types';
import { getLoadedHighlighter, loadHighlighter } from './lazy-modules';

// traq-markdown-it の highlight.ts が使う API だけを読み込み済みの highlight.js に委譲する。
// 未読み込みの間に呼ばれた場合はエスケープしただけのコードを返して読み込みを始め、
// 読み込み後に再描画される (lazy-modules.ts の highlighter がリアクティブなため)。

const escapeHtml = (text: string) =>
  text
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#39;');

const requestLoad = () => {
  loadHighlighter().catch((error: unknown) => console.error('Failed to load highlight.js', error));
};

const lazyHighlight: HighlighterApi = {
  getLanguage: (name) => {
    const hljs = getLoadedHighlighter();
    if (hljs) return hljs.getLanguage(name);
    requestLoad();
    return undefined;
  },
  highlight: (code, options) => {
    const hljs = getLoadedHighlighter();
    if (!hljs) throw new Error('highlight.js is not loaded');
    return hljs.highlight(code, options);
  },
  highlightAuto: (code, languageSubset) => {
    const hljs = getLoadedHighlighter();
    if (hljs) return hljs.highlightAuto(code, languageSubset);
    requestLoad();
    return { value: escapeHtml(code), language: 'plaintext', relevance: 0, illegal: false, code };
  },
};

export default lazyHighlight;
