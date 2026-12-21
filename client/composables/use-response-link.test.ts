// @vitest-environment nuxt

import { mockNuxtImport, mountSuspended } from '@nuxt/test-utils/runtime';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { defineComponent, h } from 'vue';
import { useResponseLink } from './use-response-link';

const { navigate } = vi.hoisted(() => ({ navigate: vi.fn() }));
mockNuxtImport('navigateTo', () => navigate);

const LinkHarness = defineComponent({
  setup() {
    const { responseHref, navigateToResponse } = useResponseLink(() => 7);
    return () => h('a', { href: responseHref(42), onClick: navigateToResponse }, 'link');
  },
});

const click = async (init: MouseEventInit) => {
  const wrapper = await mountSuspended(LinkHarness);
  const event = new MouseEvent('click', { bubbles: true, cancelable: true, ...init });
  wrapper.get('a').element.dispatchEvent(event);
  return { wrapper, event };
};

describe('useResponseLink', () => {
  beforeEach(() => navigate.mockClear());

  it('個別の回答ページへの href を付ける', async () => {
    const wrapper = await mountSuspended(LinkHarness);
    expect(wrapper.get('a').attributes('href')).toBe('/questionnaires/7/result/42');
  });

  it('通常の左クリックはページを再読み込みせずアプリ内で遷移する', async () => {
    const { event } = await click({ button: 0 });
    expect(event.defaultPrevented).toBe(true);
    expect(navigate).toHaveBeenCalledWith('/questionnaires/7/result/42');
  });

  it.each([
    ['Ctrl', { ctrlKey: true }],
    ['Cmd', { metaKey: true }],
    ['Shift', { shiftKey: true }],
    ['Alt', { altKey: true }],
    ['中ボタン', { button: 1 }],
  ])('%s 付きのクリックはブラウザに任せる (新しいタブなどで開ける)', async (_, init: MouseEventInit) => {
    const { event } = await click({ button: 0, ...init });
    expect(event.defaultPrevented).toBe(false);
    expect(navigate).not.toHaveBeenCalled();
  });
});
