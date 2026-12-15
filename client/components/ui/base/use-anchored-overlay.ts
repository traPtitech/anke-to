import type { Ref } from 'vue';

declare global {
  interface HTMLElement {
    // TypeScript の DOM 型にまだ無い引数。source を渡すと、その要素が暗黙のアンカーと呼び出し元になる
    showPopover(options?: { source?: HTMLElement }): void;
  }
}

type Options = {
  /** 外のクリック、または基準要素がスクロールで見えなくなったときに呼ばれる */
  onClose: () => void;
  /** この要素の中のクリックは外のクリックとして扱わない (基準要素を含む入力欄の枠やアイコンなど) */
  container?: Readonly<Ref<HTMLElement | null>>;
  /** パネルを top layer に出した後に呼ばれる。中へフォーカスを移すならここで行う (出す前は display: none で移せない) */
  onShown?: () => void;
};

/**
 * popover="manual" のパネルを、基準要素 (anchor) をアンカーにして top layer に出す。
 * - 位置は CSS のアンカー配置で決める (global.css の .base-anchored-overlay)。下に入らなければ上に、
 *   右にはみ出すなら左に反転し、どちらにも入らなければ広い側に入る高さに縮めて中をスクロールさせる。
 *   スクロールやリサイズで付いていくのもブラウザに任せる
 * - 外のクリックで閉じるのはここで行う。popover="auto" の light dismiss は、基準要素の上の押下でも閉じ、
 *   その toggle イベントが後から届いて各コンポーネントの開閉と競合するため使わない。Escape は各コンポーネントが扱う
 * - 基準要素がスクロールで見えなくなったら閉じる (IntersectionObserver。祖先のスクロール領域での切り取りも見る)
 */
export const useAnchoredOverlay = (
  overlay: Readonly<Ref<HTMLElement | null>>,
  isOpen: Readonly<Ref<boolean>>,
  options: Options,
) => {
  const anchor = shallowRef<HTMLElement | null>(null);

  const isInside = (path: EventTarget[]) =>
    [overlay.value, anchor.value, options.container?.value].some((element) => element && path.includes(element));

  const handlePointerDown = (event: PointerEvent) => {
    if (!isInside(event.composedPath())) options.onClose();
  };

  let observer: IntersectionObserver | undefined;
  const observeAnchor = (target: HTMLElement) => {
    observer?.disconnect();
    if (typeof IntersectionObserver === 'undefined') return;
    observer = new IntersectionObserver(([entry]) => {
      if (entry && !entry.isIntersecting && isOpen.value) options.onClose();
    });
    observer.observe(target);
  };

  const unbind = () => {
    document.removeEventListener('pointerdown', handlePointerDown, true);
    observer?.disconnect();
    observer = undefined;
  };

  /** 開いたまま基準要素を替えたときにも呼ぶ (アンカーを付け替える) */
  const show = () => {
    const panel = overlay.value;
    const target = anchor.value;
    if (!panel) return;
    // 開いたままアンカーを替えるときは出し直す (閉じているときの hidePopover は何もしない)
    panel.hidePopover();
    panel.showPopover({ source: target ?? undefined });
    if (target) observeAnchor(target);
    options.onShown?.();
  };

  watch(isOpen, async (open) => {
    unbind();
    if (!open) return;
    await nextTick();
    if (!isOpen.value) return;
    show();
    document.addEventListener('pointerdown', handlePointerDown, true);
  });

  onBeforeUnmount(unbind);

  return { anchor, show };
};
