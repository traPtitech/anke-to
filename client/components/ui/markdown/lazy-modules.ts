import type { HighlighterApi, KatexApi } from './lazy-module-types';

// traq-markdown-it は highlight.js (全言語) と KaTeX を静的に import するため、そのままでは
// コードブロックも数式も無い説明文を表示するだけで gzip 後 500 KB 近いチャンクを読み込むことになる。
// nuxt.config の alias で両者を ./lazy-highlight.ts と ./lazy-katex.ts に差し替え、
// 本体は必要になった時点で別チャンクとして読み込む。

const highlighter = shallowRef<HighlighterApi>();
const katexModule = shallowRef<KatexApi>();
let highlighterPromise: Promise<void> | undefined;
let katexPromise: Promise<void> | undefined;

export const getLoadedHighlighter = () => highlighter.value;
export const getLoadedKatex = () => katexModule.value;

export const loadHighlighter = () =>
  (highlighterPromise ??= import('#markdown-highlight-full')
    .then((module) => {
      highlighter.value = module.default;
    })
    .catch((error: unknown) => {
      highlighterPromise = undefined;
      throw error;
    }));

export const loadKatex = () =>
  (katexPromise ??= import('#markdown-katex-full')
    .then((module) => {
      katexModule.value = module.default;
    })
    .catch((error: unknown) => {
      katexPromise = undefined;
      throw error;
    }));

// markdown-it がハイライトを呼ぶのはフェンス付きコードブロックだけ
const fencedCodePattern = /^ {0,3}(?:```|~~~)/m;
// $...$ と $$...$$ のどちらも $ を含む
const mathPattern = /\$/;

const needsHighlighter = (content: string) => fencedCodePattern.test(content);
const needsKatex = (content: string) => mathPattern.test(content);

/** content の描画に必要な遅延モジュールがすべて読み込み済みか (リアクティブ) */
export const areLazyModulesReadyFor = (content: string) =>
  (!needsHighlighter(content) || highlighter.value !== undefined) &&
  (!needsKatex(content) || katexModule.value !== undefined);

/** content の描画に必要な遅延モジュールを読み込む */
export const loadLazyModulesFor = async (content: string) => {
  await Promise.all([
    needsHighlighter(content) ? loadHighlighter() : undefined,
    needsKatex(content) ? loadKatex() : undefined,
  ]);
};

/** 読み込み状態をリアクティブに追跡させるために描画中に読む */
export const trackLazyModules = () => {
  void highlighter.value;
  void katexModule.value;
};
