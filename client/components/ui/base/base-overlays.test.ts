// @vitest-environment nuxt

import { mountSuspended } from '@nuxt/test-utils/runtime';
import { flushPromises } from '@vue/test-utils';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { h } from 'vue';
import BaseDatePicker from './base-date-picker.vue';
import BaseDialog from './base-dialog.vue';
import BaseMenu from './base-menu.vue';
import BaseMultiSelect from './base-multi-select.vue';
import BaseSelect from './base-select.vue';
import type { BaseMenuItem } from './types';

// ポップアップは body 直下に出るので、document から探す
const $ = <E extends Element = HTMLElement>(selector: string) => document.querySelector<E>(selector);
const $$ = <E extends Element = HTMLElement>(selector: string) => [...document.querySelectorAll<E>(selector)];

const key = async (target: Element | null, keyName: string, init: KeyboardEventInit = {}) => {
  target?.dispatchEvent(new KeyboardEvent('keydown', { key: keyName, bubbles: true, cancelable: true, ...init }));
  await flushPromises();
};
const click = async (target: Element | null) => {
  if (target instanceof HTMLElement) target.click();
  await flushPromises();
};
const pointerDownOutside = async () => {
  document.body.dispatchEvent(new Event('pointerdown', { bubbles: true }));
  await flushPromises();
};

const unmounts: (() => void)[] = [];
afterEach(() => {
  for (const unmount of unmounts.splice(0)) unmount();
  document.body.innerHTML = '';
});

// v-model を親の代わりに受け止めて props に戻す
const mountWithModel = async <P extends Record<string, unknown>>(
  component: Parameters<typeof mountSuspended>[0],
  props: P,
  modelKey = 'modelValue',
) => {
  let current: unknown = props[modelKey];
  const wrapper = await mountSuspended(component, {
    attachTo: document.body,
    props: {
      ...props,
      [`onUpdate:${modelKey}`]: (value: unknown) => {
        current = value;
        return wrapper.setProps({ [modelKey]: value });
      },
    },
  });
  unmounts.push(() => wrapper.unmount());
  await flushPromises();
  return { wrapper, model: () => current };
};

describe('BaseSelect', () => {
  const options = [
    { label: 'りんご', value: 'apple' },
    { label: 'みかん', value: 'orange' },
    { label: 'ぶどう', value: 'grape' },
  ];

  it('クリックで開いて候補を選び、選んだ表示名を出す', async () => {
    const { wrapper, model } = await mountWithModel(BaseSelect, {
      options,
      optionLabel: 'label',
      optionValue: 'value',
      placeholder: '果物',
      modelValue: undefined,
    });
    expect(wrapper.get('[role="combobox"]').text()).toBe('果物');
    await wrapper.get('.base-select').trigger('click');
    expect($$('[role="option"]').map((o) => o.textContent?.trim())).toEqual(['りんご', 'みかん', 'ぶどう']);
    // 候補を押してもフォーカスは入力欄から body へ落ちない
    const mousedown = new MouseEvent('mousedown', { bubbles: true, cancelable: true });
    $$('[role="option"]')[1]!.dispatchEvent(mousedown);
    expect(mousedown.defaultPrevented).toBe(true);
    await click($$('[role="option"]')[1]!);
    expect(model()).toBe('orange');
    expect($('.base-select-overlay')).toBeNull();
    expect(wrapper.get('[role="combobox"]').text()).toBe('みかん');
  });

  it('矢印キーで候補を移り、Enter で選び、Escape で閉じる', async () => {
    const { wrapper, model } = await mountWithModel(BaseSelect, { options: [1, 2, 3], modelValue: 1 });
    const combobox = wrapper.get('[role="combobox"]').element;
    await key(combobox, 'ArrowDown');
    expect($('.base-select-overlay')).not.toBeNull();
    expect($('.base-select-option.base-focus')?.textContent?.trim()).toBe('1');
    await key(combobox, 'ArrowDown');
    await key(combobox, 'ArrowDown');
    await key(combobox, 'ArrowDown');
    await key(combobox, 'ArrowUp');
    expect(combobox.getAttribute('aria-activedescendant')).toBe($('.base-select-option.base-focus')?.id);
    await key(combobox, 'Enter');
    expect(model()).toBe(2);

    await key(combobox, ' ');
    expect($('.base-select-overlay')).not.toBeNull();
    await key(combobox, 'Escape');
    expect($('.base-select-overlay')).toBeNull();
    await key(combobox, 'ArrowUp');
    await key(combobox, 'Tab');
    expect($('.base-select-overlay')).toBeNull();
  });

  it('外を押すと閉じ、もう一度押すと開閉する', async () => {
    const { wrapper } = await mountWithModel(BaseSelect, { options: ['a', 'b'], modelValue: 'a' });
    await wrapper.get('.base-select').trigger('click');
    await pointerDownOutside();
    expect($('.base-select-overlay')).toBeNull();
    await wrapper.get('.base-select').trigger('click');
    await wrapper.get('.base-select').trigger('click');
    expect($('.base-select-overlay')).toBeNull();
  });
});

describe('BaseMultiSelect', () => {
  const options = [
    { label: 'Alice', value: 'alice' },
    { label: 'Bob', value: 'bob' },
    { label: 'Carol', value: 'carol' },
  ];

  it('候補を選ぶとチップで並び、チップの × で外せる。候補に無い値は値そのものを出す', async () => {
    const { wrapper, model } = await mountWithModel(BaseMultiSelect, {
      options,
      modelValue: ['ghost'],
      placeholder: '選ぶ',
    });
    expect(wrapper.findAll('.base-chip-label').map((c) => c.text())).toEqual(['ghost']);
    await wrapper.get('.base-multiselect').trigger('click');
    await click($$('[role="option"]').find((o) => o.textContent?.includes('Bob'))!);
    expect(model()).toEqual(['ghost', 'bob']);
    expect(wrapper.findAll('.base-chip-label').map((c) => c.text())).toEqual(['ghost', 'Bob']);

    expect(wrapper.findAll('[role="button"]').map((b) => b.attributes('aria-label'))).toEqual([
      'ghost の選択を外す',
      'Bob の選択を外す',
    ]);
    await wrapper.findAll('.base-chip-remove-icon')[0]!.trigger('keydown', { key: ' ' });
    expect(model()).toEqual(['bob']);
    await click($$('[role="option"]').find((o) => o.textContent?.includes('Bob'))!);
    expect(model()).toEqual([]);
  });

  it('絞り込んだ候補だけを全選択・全解除し、一致しなければその旨を出す', async () => {
    const { wrapper, model } = await mountWithModel(BaseMultiSelect, { options, modelValue: ['alice'] });
    await wrapper.get('.base-multiselect').trigger('click');
    const filter = $<HTMLInputElement>('.base-multiselect-filter')!;
    filter.value = 'o';
    filter.dispatchEvent(new Event('input'));
    await flushPromises();
    expect($$('[role="option"]').map((o) => o.textContent?.trim())).toEqual(['Bob', 'Carol']);

    const selectAll = () => $<HTMLInputElement>('.base-multiselect-header .base-checkbox-input')!;
    selectAll().dispatchEvent(new Event('change'));
    await flushPromises();
    expect(model()).toEqual(['alice', 'bob', 'carol']);
    selectAll().dispatchEvent(new Event('change'));
    await flushPromises();
    expect(model()).toEqual(['alice']);

    filter.value = 'zzz';
    filter.dispatchEvent(new Event('input'));
    await flushPromises();
    expect($('.base-multiselect-empty-message')?.textContent?.trim()).toBe('該当する候補がありません');
  });

  it('キーボードで候補を移って選び、Escape で閉じる', async () => {
    const { wrapper, model } = await mountWithModel(BaseMultiSelect, { options, modelValue: [] });
    const input = wrapper.get('input[role="combobox"]').element;
    // 閉じているときの下矢印で開いて先頭の候補に移り、そのまま Enter で選べる
    await key(input, 'ArrowDown');
    expect($('.base-multiselect-overlay')).not.toBeNull();
    expect($('.base-multiselect-option.base-focus')?.textContent).toContain('Alice');
    await key(input, 'ArrowDown');
    await key(input, 'ArrowUp');
    await key(input, 'Enter');
    expect(model()).toEqual(['alice']);
    await key(input, 'ArrowDown');
    await key(input, ' ');
    expect(model()).toEqual(['alice', 'bob']);
    await key(input, 'c');
    expect($('.base-multiselect-option.base-focus')?.textContent).toContain('Carol');
    await key(input, 'Escape');
    expect($('.base-multiselect-overlay')).toBeNull();
    await key(input, 'Enter');
    expect($('.base-multiselect-overlay')).not.toBeNull();
    await key(input, 'Tab');
    expect($('.base-multiselect-overlay')).toBeNull();
  });

  it('候補が多いときは見えている分だけを描画し、スクロールで描画範囲が動く', async () => {
    const many = Array.from({ length: 100 }, (_, i) => ({ label: `user${i}`, value: `user${i}` }));
    const { wrapper } = await mountWithModel(BaseMultiSelect, {
      options: many,
      modelValue: [],
      scrollHeight: 100,
      itemSize: 50,
    });
    const input = wrapper.get('input[role="combobox"]');
    await key(input.element, 'ArrowDown');
    expect($$('[role="option"]').length).toBeLessThan(10);
    expect(input.attributes('aria-activedescendant')).toBe($$('[role="option"]')[0]?.id);
    const scroller = $('.base-virtualscroller')!;
    scroller.scrollTop = 2500;
    scroller.dispatchEvent(new Event('scroll'));
    await flushPromises();
    expect($$('[role="option"]')[0]?.textContent).toContain('user50');
    // 描画範囲から外れた候補の ID は伝えない
    expect(input.attributes('aria-activedescendant')).toBeUndefined();
  });
});

describe('BaseMenu', () => {
  const command = vi.fn();
  const items: BaseMenuItem[] = [
    { label: '実行', command },
    { label: '使えない', disabled: true, command },
    { label: 'もう一つ', command },
  ];

  const mountMenu = async () => {
    const wrapper = await mountSuspended(BaseMenu, {
      attachTo: document.body,
      props: { items },
      slots: { item: ({ item }: { item: BaseMenuItem }) => h('span', item.label) },
    });
    unmounts.push(() => wrapper.unmount());
    const trigger = document.createElement('button');
    document.body.append(trigger);
    const open = async () => {
      const event = new MouseEvent('click');
      Object.defineProperty(event, 'currentTarget', { value: trigger });
      wrapper.vm.toggle(event);
      await flushPromises();
    };
    return { wrapper, trigger, open };
  };

  it('押したボタンの下に開き、項目を押すと閉じてボタンへフォーカスを戻す。もう一度 toggle すると閉じる', async () => {
    const { open, trigger } = await mountMenu();
    await open();
    expect($$('[role="menuitem"]').map((li) => li.textContent)).toEqual(['実行', '使えない', 'もう一つ']);
    await click($('.base-menu-item-content'));
    expect($('.base-menu')).toBeNull();
    expect(document.activeElement).toBe(trigger);
    await open();
    await open();
    expect($('.base-menu')).toBeNull();
  });

  it('矢印・Home・End で移り、Enter で実行する。使えない項目は実行しない', async () => {
    command.mockClear();
    const { open, trigger } = await mountMenu();
    await open();
    const list = $('.base-menu-list');
    await key(list, 'ArrowDown');
    await key(list, 'ArrowDown');
    await key(list, 'Enter');
    expect(command).not.toHaveBeenCalled();
    await key(list, 'End');
    await key(list, 'ArrowDown');
    await key(list, 'ArrowUp');
    await key(list, 'ArrowUp');
    await key(list, 'Home');
    expect($('.base-menu-item.base-focus')?.textContent).toBe('実行');
    await key(list, ' ');
    expect(command).toHaveBeenCalledOnce();
    expect($('.base-menu')).toBeNull();

    await open();
    await key($('.base-menu-list'), 'Escape');
    expect($('.base-menu')).toBeNull();
    expect(document.activeElement).toBe(trigger);
    await open();
    expect(trigger.getAttribute('aria-haspopup')).toBe('menu');
    expect(trigger.getAttribute('aria-expanded')).toBe('true');
    // Tab で閉じたらボタンへ戻し、そこから既定の Tab で次の要素へ進める (body に落とさない)
    const tab = new KeyboardEvent('keydown', { key: 'Tab', bubbles: true, cancelable: true });
    $('.base-menu-list')!.dispatchEvent(tab);
    await flushPromises();
    expect(tab.defaultPrevented).toBe(false);
    expect($('.base-menu')).toBeNull();
    expect(document.activeElement).toBe(trigger);
    expect(trigger.getAttribute('aria-expanded')).toBe('false');
  });
});

describe('BaseDatePicker', () => {
  it('入力欄にフォーカスすると開き、日を選ぶと時刻を保ったまま日付だけ変わる', async () => {
    const { wrapper, model } = await mountWithModel(BaseDatePicker, {
      modelValue: new Date(2026, 5, 20, 18, 30),
      minDate: new Date(2026, 5, 10),
    });
    const input = wrapper.get<HTMLInputElement>('.base-datepicker-input');
    expect(input.element.value).toBe('2026/06/20 18:30');
    await input.trigger('focus');
    expect($('.base-datepicker-select-month')?.textContent).toBe('June');

    const day = (label: string) =>
      $$('.base-datepicker-day-cell:not(.base-datepicker-other-month)')
        .find((cell) => cell.getAttribute('aria-label') === label)!
        .querySelector('.base-datepicker-day');
    await click(day('5'));
    expect(model()).toEqual(new Date(2026, 5, 20, 18, 30));
    await click(day('25'));
    expect(model()).toEqual(new Date(2026, 5, 25, 18, 30));

    await click($('.base-datepicker-next-button'));
    expect($('.base-datepicker-select-month')?.textContent).toBe('July');
    await click($('.base-datepicker-prev-button'));
    await click($('.base-datepicker-prev-button'));
    expect($('.base-datepicker-select-month')?.textContent).toBe('May');
    // minDate より前の日は選べない
    expect(day('20')?.getAttribute('aria-disabled')).toBe('true');
    await key(day('20'), 'Enter');
    expect(model()).toEqual(new Date(2026, 5, 25, 18, 30));
    await click($('.base-datepicker-next-button'));
    await click($('.base-datepicker-next-button'));
    await key(day('1'), 'Enter');
    expect(model()).toEqual(new Date(2026, 6, 1, 18, 30));
  });

  it('Escape と Shift+Tab で閉じ、Enter・下矢印・アイコンで開く', async () => {
    const { wrapper } = await mountWithModel(BaseDatePicker, { modelValue: new Date(2026, 0, 1, 0, 0) });
    const input = wrapper.get('.base-datepicker-input');
    await input.trigger('click');
    expect($('.base-datepicker-panel')).not.toBeNull();
    await key(input.element, 'Escape');
    expect($('.base-datepicker-panel')).toBeNull();
    await key(input.element, 'ArrowDown');
    expect($('.base-datepicker-panel')).not.toBeNull();
    await key(input.element, 'Tab', { shiftKey: true });
    expect($('.base-datepicker-panel')).toBeNull();
    await key(input.element, 'Enter');
    expect($('.base-datepicker-panel')).not.toBeNull();
    await wrapper.get('.base-datepicker-input-icon-container').trigger('click');
    expect($('.base-datepicker-panel')).toBeNull();
    await wrapper.get('.base-datepicker-input-icon-container').trigger('click');
    await pointerDownOutside();
    expect($('.base-datepicker-panel')).toBeNull();
  });
});

describe('BaseDatePicker のキーボード操作', () => {
  it('Tab でパネルの選択中の日へ入り、矢印で日を移って Enter で選び、Escape で入力欄へ戻る', async () => {
    const { wrapper, model } = await mountWithModel(BaseDatePicker, {
      modelValue: new Date(2026, 5, 17, 9, 0),
      minDate: new Date(2026, 5, 16),
    });
    const input = wrapper.get<HTMLInputElement>('.base-datepicker-input').element;
    input.focus();
    await flushPromises();
    await key(input, 'Tab');
    expect(document.activeElement?.textContent?.trim()).toBe('17');

    await key(document.activeElement, 'ArrowRight');
    await key(document.activeElement, 'ArrowDown');
    expect(document.activeElement?.textContent?.trim()).toBe('25');
    // Tab で止まる日は今いる日だけ。次の Tab で時刻などパネルの次の欄へ進める
    expect($$('.base-datepicker-day[tabindex="0"]').map((day) => day.textContent?.trim())).toEqual(['25']);
    await key(document.activeElement, 'ArrowUp');
    await key(document.activeElement, 'ArrowLeft');
    await key(document.activeElement, 'ArrowLeft');
    // 16日より前は選べないので止まる
    await key(document.activeElement, 'ArrowLeft');
    expect(document.activeElement?.textContent?.trim()).toBe('16');
    await key(document.activeElement, 'Enter');
    expect(model()).toEqual(new Date(2026, 5, 16, 9, 0));
    await key(document.activeElement, 'Escape');
    expect($('.base-datepicker-panel')).toBeNull();
    expect(document.activeElement).toBe(input);
  });

  it('フォーカスがパネルの外へ出たら閉じ、アイコンから開くと入力欄にフォーカスする', async () => {
    const { wrapper } = await mountWithModel(BaseDatePicker, { modelValue: new Date(2026, 5, 17, 9, 0) });
    await wrapper.get('.base-datepicker-input-icon-container').trigger('click');
    expect(document.activeElement).toBe(wrapper.get('.base-datepicker-input').element);
    const outside = document.createElement('button');
    document.body.append(outside);
    $('.base-datepicker-panel')!.dispatchEvent(new FocusEvent('focusout', { bubbles: true, relatedTarget: outside }));
    await flushPromises();
    expect($('.base-datepicker-panel')).toBeNull();
  });
});

describe('BaseDialog', () => {
  const mountDialog = async () => {
    const opener = document.createElement('button');
    document.body.append(opener);
    opener.focus();
    const wrapper = await mountSuspended(BaseDialog, {
      attachTo: document.body,
      props: {
        header: '確認',
        visible: false,
        'onUpdate:visible': (value: boolean) => wrapper.setProps({ visible: value }),
      },
      slots: { default: () => [h('button', { class: 'inner-first' }, 'A'), h('button', { class: 'inner-last' }, 'B')] },
    });
    unmounts.push(() => wrapper.unmount());
    return { wrapper, opener };
  };

  it('開くと閉じるボタンにフォーカスし、閉じると元の要素へ戻す', async () => {
    const { wrapper, opener } = await mountDialog();
    await wrapper.setProps({ visible: true });
    await flushPromises();
    expect($('[role="dialog"]')?.getAttribute('aria-labelledby')).toBe($('.base-dialog-title')?.id);
    expect(document.body.classList.contains('base-overflow-hidden')).toBe(true);
    expect(document.activeElement?.classList.contains('base-dialog-close-button')).toBe(true);
    await click($('.base-dialog-close-button'));
    expect(wrapper.props('visible')).toBe(false);
    expect(document.body.classList.contains('base-overflow-hidden')).toBe(false);
    expect(document.activeElement).toBe(opener);
  });

  it('Tab をダイアログ内で循環させ、Escape と背景のクリックで閉じる', async () => {
    const { wrapper } = await mountDialog();
    await wrapper.setProps({ visible: true });
    await flushPromises();
    const dialog = $('[role="dialog"]');
    $<HTMLButtonElement>('.inner-last')!.focus();
    await key(dialog, 'Tab');
    expect(document.activeElement?.classList.contains('base-dialog-close-button')).toBe(true);
    await key(dialog, 'Tab', { shiftKey: true });
    expect(document.activeElement?.classList.contains('inner-last')).toBe(true);
    await key(dialog, 'a');
    // 中の文字を押してフォーカスが外れても、Tab でダイアログの中へ戻る
    document.body.focus();
    await key(dialog, 'Tab');
    expect(document.activeElement?.classList.contains('base-dialog-close-button')).toBe(true);
    await key(dialog, 'Escape');
    expect(wrapper.props('visible')).toBe(false);

    await wrapper.setProps({ visible: true });
    await flushPromises();
    await click($('.base-dialog-mask'));
    expect(wrapper.props('visible')).toBe(false);
  });

  it('フォーカスがダイアログの外 (トーストなど) にあっても Escape で閉じ、先に処理された Escape では閉じない', async () => {
    const { wrapper } = await mountDialog();
    await wrapper.setProps({ visible: true });
    await flushPromises();
    const outside = document.createElement('button');
    document.body.append(outside);
    outside.focus();
    const handled = new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true });
    handled.preventDefault();
    outside.dispatchEvent(handled);
    await flushPromises();
    expect(wrapper.props('visible')).toBe(true);
    await key(outside, 'Tab');
    expect(document.activeElement?.classList.contains('base-dialog-close-button')).toBe(true);
    outside.focus();
    await key(outside, 'Escape');
    expect(wrapper.props('visible')).toBe(false);
    // 閉じた後は document のキー操作を拾わない
    const onUpdate = vi.fn();
    await wrapper.setProps({ 'onUpdate:visible': onUpdate });
    await key(outside, 'Escape');
    expect(onUpdate).not.toHaveBeenCalled();
  });
});

describe('ポップアップの位置', () => {
  it('下に入らなければ基準の上に出し、右にはみ出すなら画面内に収め、スクロールで付いていく', async () => {
    const { wrapper } = await mountWithModel(BaseSelect, { options: ['a', 'b'], modelValue: 'a' });
    const root = wrapper.get('.base-select').element;
    let top = 850;
    vi.spyOn(root, 'getBoundingClientRect').mockImplementation(() => new DOMRect(1000, top, 100, 40));
    Object.defineProperty(root, 'offsetHeight', { configurable: true, value: 40 });
    Object.defineProperty(root, 'offsetWidth', { configurable: true, value: 100 });
    const original = {
      offsetWidth: Object.getOwnPropertyDescriptor(HTMLElement.prototype, 'offsetWidth')!,
      offsetHeight: Object.getOwnPropertyDescriptor(HTMLElement.prototype, 'offsetHeight')!,
    };
    Object.defineProperty(HTMLElement.prototype, 'offsetWidth', { configurable: true, get: () => 300 });
    Object.defineProperty(HTMLElement.prototype, 'offsetHeight', { configurable: true, get: () => 200 });
    try {
      await wrapper.get('.base-select').trigger('click');
      await flushPromises();
      const panel = $('.base-select-overlay')!;
      expect(panel.style.transformOrigin).toBe('center bottom');
      expect(panel.style.top).toBe(`${850 - 200}px`);
      // 基準の右端に揃えても画面の右端からはみ出すので、画面の右端に揃える
      expect(panel.style.insetInlineStart).toBe(`${window.innerWidth - 300}px`);

      top = 100;
      window.dispatchEvent(new Event('scroll'));
      await new Promise((resolve) => requestAnimationFrame(resolve));
      // 基準の高さ (40px) のすぐ下
      expect(panel.style.top).toBe(`${100 + 40}px`);

      // 中のスクロールでは動かさない
      panel.dispatchEvent(new Event('scroll'));
      top = -100;
      window.dispatchEvent(new Event('resize'));
      await new Promise((resolve) => requestAnimationFrame(resolve));
      await flushPromises();
      expect($('.base-select-overlay')).toBeNull();
    } finally {
      Object.defineProperty(HTMLElement.prototype, 'offsetWidth', original.offsetWidth);
      Object.defineProperty(HTMLElement.prototype, 'offsetHeight', original.offsetHeight);
    }
  });

  it('上下どちらにも入りきらないときは下に出し、パネルの下端が見えるまで外側の領域をスクロールする', async () => {
    const scroller = document.createElement('div');
    scroller.style.overflowY = 'auto';
    Object.defineProperty(scroller, 'scrollHeight', { value: 3000 });
    Object.defineProperty(scroller, 'clientHeight', { value: 768 });
    const scrollBy = vi.fn();
    Object.defineProperty(scroller, 'scrollBy', { value: scrollBy });
    document.body.append(scroller);
    const wrapper = await mountSuspended(BaseSelect, {
      attachTo: scroller,
      props: { options: ['a'], modelValue: 'a' },
    });
    unmounts.push(() => wrapper.unmount());
    const root = wrapper.get('.base-select').element;
    Object.defineProperty(root, 'offsetHeight', { configurable: true, value: 40 });
    const rect = vi.spyOn(Element.prototype, 'getBoundingClientRect').mockImplementation(function (this: Element) {
      // スクロールする領域は画面の 64px から (ヘッダーの下)、基準は 300px の位置、
      // パネルは 700px の高さで基準のすぐ下 (下端 1040px)
      if (this === scroller) return new DOMRect(0, 64, 100, 704);
      return this.classList.contains('base-select-overlay')
        ? new DOMRect(0, 340, 100, 700)
        : new DOMRect(0, 300, 100, 40);
    });
    const original = Object.getOwnPropertyDescriptor(HTMLElement.prototype, 'offsetHeight')!;
    Object.defineProperty(HTMLElement.prototype, 'offsetHeight', { configurable: true, get: () => 700 });
    try {
      await wrapper.get('.base-select').trigger('click');
      await flushPromises();
      expect($('.base-select-overlay')!.style.transformOrigin).toBe('center top');
      // はみ出す分 (272px と隙間) を目指すが、基準がスクロールする領域の上端 (64px) より上へ隠れるほどはスクロールしない
      expect(1040 - window.innerHeight + 2).toBeGreaterThan(300 - 64 - 2);
      expect(scrollBy).toHaveBeenCalledExactlyOnceWith({ top: 300 - 64 - 2 });
    } finally {
      Object.defineProperty(HTMLElement.prototype, 'offsetHeight', original);
      rect.mockRestore();
    }
  });
});
