// @vitest-environment happy-dom
import { mount } from '@vue/test-utils';
import { nextTick } from 'vue';
import { afterEach, expect, it, vi } from 'vitest';
import ChipSelectRow from './chip-select-row.vue';

const makeRect = (left: number, right: number): DOMRect => new DOMRect(left, 0, right - left, 32);

afterEach(() => {
  document.body.innerHTML = '';
  vi.restoreAllMocks();
});

it('横スクロール行の端にある選択中チップを、小数の幅でも見切れない位置まで動かす', async () => {
  let activeRect = makeRect(12, 120);
  vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockImplementation(function (this: HTMLElement) {
    if (this.classList.contains('chip-row')) return makeRect(12, 308);
    if (this.classList.contains('active')) return activeRect;
    return makeRect(0, 0);
  });
  vi.spyOn(HTMLElement.prototype, 'clientWidth', 'get').mockImplementation(function (this: HTMLElement) {
    return this.classList.contains('chip-row') ? 296 : 0;
  });
  vi.spyOn(HTMLElement.prototype, 'scrollWidth', 'get').mockImplementation(function (this: HTMLElement) {
    return this.classList.contains('chip-row') ? 615 : 0;
  });

  const wrapper = mount(ChipSelectRow, {
    attachTo: document.body,
    props: {
      wrap: false,
      selectedKey: 'all',
      items: [
        { key: 'all', label: 'すべて', count: 100 },
        { key: 'draft', label: '下書き', count: 100 },
      ],
    },
  });
  const row = wrapper.get<HTMLElement>('.chip-row').element;
  row.scrollLeft = 300;

  // 選択中チップの内容上の右端は 12 + 614.359375px、行幅は 296px。
  // ビューポート上の右端は 326.359375px で行の右端 308px を超えるため、切り上げた 319 に動かす
  activeRect = makeRect(213, 326.359375);
  await wrapper.setProps({ selectedKey: 'draft' });
  await nextTick();
  expect(row.scrollLeft).toBe(319);

  // 左へはみ出すときは切り捨てて、チップの左端を行の左端に合わせる
  row.scrollLeft = 319;
  activeRect = makeRect(12 + 10 - 319, 12 + 120 - 319);
  await wrapper.setProps({ selectedKey: 'all' });
  await nextTick();
  expect(row.scrollLeft).toBe(10);
  wrapper.unmount();
});
