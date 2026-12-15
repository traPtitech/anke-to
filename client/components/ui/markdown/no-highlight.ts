import type { HighlighterApi } from './lazy-module-types';

// コードブロックの色付けはしない。traq-markdown-it が import する highlight.js をこれに差し替え、
// highlight.js (全言語で gzip 後 300 KB 近い) を読み込まずにエスケープしただけのコードを出す。

const escapeHtml = (text: string) =>
  text
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#39;');

const plain = (code: string) => ({
  value: escapeHtml(code),
  language: 'plaintext',
  relevance: 0,
  illegal: false,
  code,
});

const noHighlight: HighlighterApi = {
  // 言語を知らないと答えれば、traq-markdown-it は highlightAuto を呼ぶ
  getLanguage: () => undefined,
  highlight: (code) => plain(code),
  highlightAuto: (code) => plain(code),
};

export default noHighlight;
