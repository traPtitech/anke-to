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
    if (rect.top + target.offsetHeight + height > viewportHeight) {
      top = rect.top + scrollY - height;
      origin = 'bottom';
      if (top < 0) top = scrollY;
    } else {
      top = target.offsetHeight + rect.top + scrollY;
    }

    const left =
      rect.left + width > viewportWidth ? Math.max(0, rect.left + scrollX + rect.width - width) : rect.left + scrollX;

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

  watch(isOpen, async (open) => {
    if (open) {
      await nextTick();
      position();
      bind();
    } else {
      unbind();
    }
  });

  onBeforeUnmount(unbind);

  return { anchor, position };
};
