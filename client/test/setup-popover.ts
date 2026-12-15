// happy-dom には Popover API が無い。コンポーネントがポップアップを開閉できるだけの最小の代わりを置く。
// - 誤った使い方を見逃さないよう、popover 属性が無い・DOM に無い要素ではブラウザと同じく例外を投げる
// - 開閉で toggle イベント (newState / oldState) を出す。ブラウザと同じく同期ではなく後から出す
// 外のクリックや Escape で閉じる (light dismiss)、アンカー配置、top layer での重なりはブラウザの仕事なので E2E で確かめる。
// happy-dom が Popover API を実装したら、この代わりは使われなくなる
if (typeof HTMLElement !== 'undefined' && typeof HTMLElement.prototype.showPopover !== 'function') {
  const OPEN = 'data-test-popover-open';

  // ブラウザの「popover の妥当性の確認」と同じ順で調べる。もう開いている (閉じている) ときは何もしない
  const isValid = (element: HTMLElement, expectedOpen: boolean) => {
    if (!element.hasAttribute('popover')) {
      throw new DOMException('Element does not have the popover attribute', 'NotSupportedError');
    }
    if (element.hasAttribute(OPEN) !== expectedOpen) return false;
    if (!element.isConnected) throw new DOMException('Element is not connected', 'InvalidStateError');
    return true;
  };

  const fireToggle = (element: HTMLElement, newState: 'open' | 'closed') => {
    const oldState = newState === 'open' ? 'closed' : 'open';
    queueMicrotask(() => element.dispatchEvent(Object.assign(new Event('toggle'), { oldState, newState })));
  };

  HTMLElement.prototype.showPopover = function () {
    if (!isValid(this, false)) return;
    this.setAttribute(OPEN, '');
    fireToggle(this, 'open');
  };

  HTMLElement.prototype.hidePopover = function () {
    if (!isValid(this, true)) return;
    this.removeAttribute(OPEN);
    fireToggle(this, 'closed');
  };
}
