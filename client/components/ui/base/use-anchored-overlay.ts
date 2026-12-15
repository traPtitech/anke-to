import type { Ref } from 'vue';

type Options = {
  /** パネルの最小幅を基準要素の幅に揃える (セレクトボックスの候補一覧など) */
  matchWidth?: boolean;
  /** 開いている間に基準要素の外を押したら呼ばれる */
  onOutsideClick: () => void;
  /** スクロールで基準要素が画面の外に出たときに呼ばれる */
  onDetach: () => void;
};

const GUTTER = 2;

/**
 * body 直下に出すパネルを基準要素の真下に置く。下に入りきらなければ上に出し、
 * 右にはみ出すなら基準要素の右端に揃える。
 */
export const useAnchoredOverlay = (
  overlay: Readonly<Ref<HTMLElement | null>>,
  isOpen: Readonly<Ref<boolean>>,
  options: Options,
) => {
  const anchor = shallowRef<HTMLElement | null>(null);

  const position = () => {
    const panel = overlay.value;
    const target = anchor.value;
    if (!panel || !target) return;

    const rect = target.getBoundingClientRect();
    if (options.matchWidth) panel.style.minWidth = `${target.offsetWidth}px`;
    const width = panel.offsetWidth;
    const height = panel.offsetHeight;
    const viewportWidth = window.innerWidth;
    const viewportHeight = window.innerHeight;
    const { scrollX, scrollY } = window;

    let top: number;
    let origin: 'top' | 'bottom' = 'top';
    // 下に入らず上には入るときだけ上に出す。どちらにも入らなければ下に出し、ページのスクロールで見せる
    // (上に出して画面の上端で止めると、基準の要素を覆ってしまう)
    const fitsBelow = rect.top + target.offsetHeight + height <= viewportHeight;
    const fitsAbove = rect.top - height >= 0;
    if (!fitsBelow && fitsAbove) {
      top = rect.top + scrollY - height;
      origin = 'bottom';
    } else {
      top = target.offsetHeight + rect.top + scrollY;
    }

    const preferredLeft = rect.left + width > viewportWidth ? rect.left + rect.width - width : rect.left;
    const left = Math.max(0, Math.min(preferredLeft, viewportWidth - width)) + scrollX;

    panel.style.top = `${top}px`;
    panel.style.insetInlineStart = `${left}px`;
    panel.style.transformOrigin = `center ${origin}`;
    panel.style.marginTop = origin === 'bottom' ? `-${GUTTER}px` : `${GUTTER}px`;
  };

  const handlePointerDown = (event: PointerEvent) => {
    const path = event.composedPath();
    if (overlay.value && path.includes(overlay.value)) return;
    if (anchor.value && path.includes(anchor.value)) return;
    options.onOutsideClick();
  };

  // スクロールやリサイズのあとも基準要素に付いていく。基準要素が画面の外に出たら閉じる
  let frame = 0;
  const follow = () => {
    if (frame) return;
    frame = requestAnimationFrame(() => {
      frame = 0;
      const target = anchor.value;
      if (!target || !isOpen.value) return;
      const rect = target.getBoundingClientRect();
      if (rect.bottom < 0 || rect.top > window.innerHeight) {
        options.onDetach();
        return;
      }
      position();
    });
  };

  const handleScroll = (event: Event) => {
    if (overlay.value && event.target instanceof Node && overlay.value.contains(event.target)) return;
    follow();
  };

  const bind = () => {
    document.addEventListener('pointerdown', handlePointerDown, true);
    window.addEventListener('scroll', handleScroll, true);
    window.addEventListener('resize', follow);
  };

  const unbind = () => {
    document.removeEventListener('pointerdown', handlePointerDown, true);
    window.removeEventListener('scroll', handleScroll, true);
    window.removeEventListener('resize', follow);
    cancelAnimationFrame(frame);
    frame = 0;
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
    if (open) {
      await nextTick();
      position();
      revealBelow();
      bind();
    } else {
      unbind();
    }
  });

  onBeforeUnmount(unbind);

  return { anchor, position };
};
