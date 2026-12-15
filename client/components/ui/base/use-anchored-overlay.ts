import type { Ref } from 'vue';

declare global {
  interface HTMLElement {
    // TypeScript の DOM 型にまだ無い引数。source を渡すと、その要素が暗黙のアンカーと呼び出し元になる
    showPopover(options?: { source?: HTMLElement }): void;
  }
}

type Options = {
  /** ブラウザがパネルを閉じたとき (外のクリック、Escape、ほかのポップアップが開いたとき) に呼ばれる */
  onClose: () => void;
};

const GUTTER = 2;

/**
 * popover="auto" のパネルを、基準要素 (anchor) をアンカーにして top layer に出す。
 * - 位置は CSS のアンカー配置で決める (.base-anchored-overlay)。下に入らなければ上に、右にはみ出すなら左に反転し、
 *   基準要素が画面の外に出たら隠れる。スクロールやリサイズで付いていくのもブラウザに任せる
 * - 外のクリックと Escape で閉じる (light dismiss) のもブラウザに任せ、閉じたら onClose で状態を合わせる。
 *   基準要素は呼び出し元 (source) になるので、基準要素の上の押下では閉じない (開閉は各コンポーネントが行う)
 */
export const useAnchoredOverlay = (
  overlay: Readonly<Ref<HTMLElement | null>>,
  isOpen: Readonly<Ref<boolean>>,
  options: Options,
) => {
  const anchor = shallowRef<HTMLElement | null>(null);

  const handleToggle = (event: Event) => {
    if ('newState' in event && event.newState === 'closed' && isOpen.value) options.onClose();
  };

  // 上下どちらにも入りきらず下に出したときは、パネルの下端が見えるところまで基準要素を含む領域をスクロールする
  // (基準要素がスクロールする領域の上端より上へ隠れない範囲で。スクロールすればパネルも付いてくる)
  const revealBelow = () => {
    const panel = overlay.value;
    const target = anchor.value;
    if (!panel || !target) return;
    const overflow = panel.getBoundingClientRect().bottom - window.innerHeight;
    if (overflow <= 0) return;
    const scrollBy = (scroller: Element | Window, visibleTop: number) => {
      const amount = Math.min(overflow + GUTTER, target.getBoundingClientRect().top - visibleTop - GUTTER);
      if (amount > 0) scroller.scrollBy({ top: amount });
    };
    for (let parent = target.parentElement; parent; parent = parent.parentElement) {
      const { overflowY } = getComputedStyle(parent);
      if ((overflowY === 'auto' || overflowY === 'scroll') && parent.scrollHeight > parent.clientHeight) {
        scrollBy(parent, Math.max(0, parent.getBoundingClientRect().top));
        return;
      }
    }
    scrollBy(window, 0);
  };

  watch(isOpen, async (open) => {
    if (!open) return;
    await nextTick();
    const panel = overlay.value;
    if (!panel) return;
    panel.addEventListener('toggle', handleToggle);
    panel.showPopover({ source: anchor.value ?? undefined });
    revealBelow();
  });

  return { anchor };
};
