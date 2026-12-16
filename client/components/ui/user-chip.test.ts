// @vitest-environment nuxt
import { mountSuspended } from '@nuxt/test-utils/runtime';
import { enableAutoUnmount } from '@vue/test-utils';
import { afterEach, expect, it } from 'vitest';
import UserChip from './user-chip.vue';

enableAutoUnmount(afterEach);

const mountChip = (username = 'alice') =>
  mountSuspended(UserChip, {
    props: { username },
    global: { stubs: { Icon: true } },
  });
const avatarIcon = (wrapper: Awaited<ReturnType<typeof mountChip>>) => wrapper.get('svg.user-chip-avatar');

it('アバター画像の取得に失敗したらアカウントアイコンを表示する', async () => {
  const wrapper = await mountChip();
  const img = wrapper.get('img.user-chip-avatar');
  expect(img.attributes('src')).toBe('https://image-proxy.trap.jp/icon/alice?width=48&height=48&format=webp');

  await img.trigger('error');

  expect(wrapper.find('img.user-chip-avatar').exists()).toBe(false);
  const icon = avatarIcon(wrapper);
  expect(icon.classes()).toEqual(expect.arrayContaining(['iconify--mdi', 'user-chip-avatar']));
  expect(icon.attributes('style')).toContain('font-size: 18px');
});

it('別のユーザーに切り替わったら画像の読み込みをやり直す', async () => {
  const wrapper = await mountChip();
  await wrapper.get('img.user-chip-avatar').trigger('error');
  expect(wrapper.find('img.user-chip-avatar').exists()).toBe(false);

  await wrapper.setProps({ username: 'bob' });

  expect(wrapper.get('img.user-chip-avatar').attributes('src')).toContain('/icon/bob?');
  expect(wrapper.find('svg.user-chip-avatar').exists()).toBe(false);
});
