// traq-markdown-it と markdown-it-katex が実際に使う API だけを型にする。
// highlight.js と KaTeX は traq-markdown-it の依存で、このパッケージからは型を直接参照できない。

export type HighlightResult = {
  value: string;
  language?: string;
  relevance: number;
  illegal: boolean;
  code?: string;
};

export type HighlighterApi = {
  getLanguage: (name: string) => object | undefined;
  highlight: (code: string, options: { language: string; ignoreIllegals?: boolean }) => HighlightResult;
  highlightAuto: (code: string, languageSubset?: string[]) => HighlightResult;
};

export type KatexApi = {
  renderToString: (expression: string, options?: Record<string, unknown>) => string;
};
