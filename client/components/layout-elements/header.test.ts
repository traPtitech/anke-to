// @vitest-environment nuxt
import { mountSuspended } from '@nuxt/test-utils/runtime';
import { enableAutoUnmount } from '@vue/test-utils';
import { afterEach, expect, it, vi } from 'vitest';
import { ref } from 'vue';
import Header from './header.vue';

vi.mock('~/composables/type-fetch/anke-to/client', () => ({
  useMe: () => ({ data: ref({ name: 'alice' }), execute: vi.fn(async () => {}) }),
}));

enableAutoUnmount(afterEach);

it('ヘッダーのユーザー画像を取得できないときは既存のアカウントアイコンを表示する', async () => {
  const wrapper = await mountSuspended(Header, {
    global: { stubs: { Icon: true } },
  });
  const img = wrapper.get('img.header-action-user-icon');
  expect(img.attributes('src')).toBe('https://image-proxy.trap.jp/icon/alice?width=48&height=48&format=webp');
  expect(wrapper.find('.header-action-responses icon-stub').exists()).toBe(false);

  await img.trigger('error');

  expect(wrapper.find('.header-action-responses img').exists()).toBe(false);
  const icon = wrapper.get('.header-action-responses svg');
  expect(icon.classes()).toContain('iconify--mdi');
  expect(icon.attributes('style')).toContain('font-size: 40px');
});
