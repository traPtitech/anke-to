import type { KatexApi } from './lazy-module-types';

// traq-markdown-it は KaTeX を静的に import するため、そのままでは数式の無い説明文を表示するだけで
// KaTeX を読み込むことになる。modules/lazy-markdown-modules.ts で ./lazy-katex.ts に差し替え、
// 本体は数式があるときだけ別チャンクとして読み込む。

const katexModule = shallowRef<KatexApi>();
let katexPromise: Promise<void> | undefined;

export const getLoadedKatex = () => katexModule.value;

export const loadKatex = () =>
  (katexPromise ??= import('#markdown-katex-full')
    .then((module) => {
      katexModule.value = module.default;
    })
    .catch((error: unknown) => {
      katexPromise = undefined;
      throw error;
    }));

// $...$ と $$...$$ のどちらも $ を含む
const mathPattern = /\$/;

const needsKatex = (content: string) => mathPattern.test(content);

/** content の描画に必要な遅延モジュールがすべて読み込み済みか (リアクティブ) */
export const areLazyModulesReadyFor = (content: string) => !needsKatex(content) || katexModule.value !== undefined;

/** content の描画に必要な遅延モジュールを読み込む */
export const loadLazyModulesFor = async (content: string) => {
  if (needsKatex(content)) await loadKatex();
};

/** 読み込み状態をリアクティブに追跡させるために描画中に読む */
export const trackLazyModules = () => {
  void katexModule.value;
};
