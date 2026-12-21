// nuxt.config の lazyMarkdownModules プラグインが traq-markdown-it の依存として解決する
declare module '#markdown-katex-full' {
  const katex: import('./lazy-module-types').KatexApi;
  export default katex;
}
