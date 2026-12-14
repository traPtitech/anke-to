// nuxt.config の lazyMarkdownModules プラグインが traq-markdown-it の依存として解決する
declare module '#markdown-highlight-full' {
  const hljs: import('./lazy-module-types').HighlighterApi;
  export default hljs;
}

declare module '#markdown-katex-full' {
  const katex: import('./lazy-module-types').KatexApi;
  export default katex;
}
