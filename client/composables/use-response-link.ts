import { type MaybeRefOrGetter, toValue } from 'vue';

/**
 * 結果ページで回答者ごとに並ぶ「個別の回答へのリンク」用。
 *
 * NuxtLink は 1 つごとに RouterLink の生成、ルートの解決、先読み用のアイドルコールバックと可視監視を行う。
 * 回答者が数百人いると、この固定費だけで弱い端末では描画が数秒遅れる。リンク先はどれも同じページなので、
 * 素の <a> に同じ href を付け、通常の左クリックだけをアプリ内の遷移にする。
 * 新しいタブで開く操作 (修飾キー付きクリック・中クリック) はブラウザに任せるので、NuxtLink と同じ動作になる。
 */
export const useResponseLink = (questionnaireId: MaybeRefOrGetter<number>) => {
  const router = useRouter();
  // createWebHistory の base (末尾の / なし)。href には付け、router.push には付けない
  const base = router.options.history.base;

  const responsePath = (responseId: number) => `/questionnaires/${toValue(questionnaireId)}/result/${responseId}`;
  const responseHref = (responseId: number) => `${base}${responsePath(responseId)}`;

  const navigateToResponse = (event: MouseEvent) => {
    if (
      event.defaultPrevented ||
      event.button !== 0 ||
      event.metaKey ||
      event.ctrlKey ||
      event.shiftKey ||
      event.altKey
    ) {
      return;
    }
    const link = event.currentTarget;
    if (!(link instanceof HTMLAnchorElement)) return;
    const href = link.getAttribute('href');
    if (href === null || !href.startsWith(base)) return;

    event.preventDefault();
    void navigateTo(href.slice(base.length));
  };

  return { responseHref, navigateToResponse };
};
