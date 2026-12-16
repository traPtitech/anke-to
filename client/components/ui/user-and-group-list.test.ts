// @vitest-environment nuxt
import { mountSuspended } from '@nuxt/test-utils/runtime';
import { DOMWrapper, enableAutoUnmount, flushPromises } from '@vue/test-utils';
import { afterEach, expect, it, vi } from 'vitest';
import { ref } from 'vue';
import UserAndGroupList from './user-and-group-list.vue';

const user = (name: string, is_bot = false) => ({ id: `id-${name}`, name, is_bot });
const users = ref([user('me'), user('other'), user('bot', true)]);
const groups = ref(
  Array.from({ length: 12 }, (_, i) => ({
    id: `group-${i}`,
    name: `team${i}`,
    members: [{ id: i === 11 ? 'id-me' : 'id-other' }, { id: 'id-unknown' }],
  })),
);

vi.mock('~/composables/type-fetch/anke-to/client', () => ({
  useMe: () => ({ data: ref({ name: 'me' }) }),
  useUsers: () => ({ data: users }),
  useGroups: () => ({ data: groups }),
}));

enableAutoUnmount(afterEach);

const mountList = (specifier: { users: string[]; groups: string[] }, actualUsers: string[], titles = {}) =>
  mountSuspended(UserAndGroupList, {
    props: { specifier, actualUsers, ...titles },
    global: { stubs: { Icon: true } },
    attachTo: document.body,
  });
const dialog = () => {
  const element = document.body.querySelector('dialog.base-dialog-root');
  if (!element) throw new Error('dialog is not open');
  return new DOMWrapper(element);
};
const chips = (view: Awaited<ReturnType<typeof mountList>>, list: string) =>
  view.findAll(`.${list} .user-chip-name, .${list} .group-chip-icon + span`).map((chip) => chip.text());

it('指定も該当者もなければ「いません」と表示する', async () => {
  const view = await mountList({ users: [], groups: ['deleted-group'] }, []);
  expect(view.text()).toBe('いません');
});

it('多数のグループは自分の所属を先頭にし、残りは一覧ダイアログで確認できる', async () => {
  const view = await mountList({ users: [], groups: groups.value.map((group) => group.id) }, [], {
    groupDialogTitle: '管理者グループ一覧',
  });
  const names = chips(view, 'group-chip-list');
  expect(names).toHaveLength(10);
  expect(names[0]).toBe('@team11');

  await view.get('.group-chip-more').trigger('click');
  await flushPromises();
  expect(dialog().text()).toContain('管理者グループ一覧');
  expect(dialog().findAll('.dialog-group-item')).toHaveLength(12);
  const mine = dialog().findAll('.dialog-group-item-me');
  expect(mine.map((item) => item.text())).toEqual(['@team11']);
});

it('グループに含まれる人は個人欄から除き、個人は自分を先頭に重複をまとめて表示する', async () => {
  const actualUsers = ['other', ...Array.from({ length: 15 }, (_, i) => `user${i}`), 'user0', 'me'];
  const view = await mountList({ users: [], groups: ['group-0'] }, actualUsers);
  const names = chips(view, 'user-chip-list');
  expect(names).toHaveLength(14);
  expect(names[0]).toBe('@me');
  expect(names).not.toContain('@other');
  expect(view.get('.user-chip-more').text()).toBe('+2');

  await view.get('.user-chip-more').trigger('click');
  await flushPromises();
  expect(dialog().text()).toContain('ユーザー一覧');
  const items = dialog().findAll('.dialog-user-item');
  expect(items).toHaveLength(16);
  expect(items.find((item) => item.text().includes('@user0'))?.text()).toContain('(2)');
  expect(dialog().get('.dialog-user-item-me').text()).toBe('@me');
});

it('全体指定はbotを除く全員を一つのグループにまとめ、個人欄を出さない', async () => {
  const view = await mountList({ users: ['traP'], groups: [] }, ['me', 'other']);
  expect(chips(view, 'group-chip-list')).toEqual(['@traP']);
  expect(view.find('.user-chip-list').exists()).toBe(false);
});

it('ユーザー一覧ダイアログでアバターの取得に失敗した人だけアカウントアイコンに切り替える', async () => {
  const names = Array.from({ length: 16 }, (_, i) => `user${i}`);
  const view = await mountList({ users: names, groups: [] }, names);
  await view.get('.user-chip-more').trigger('click');
  await flushPromises();
  const item = dialog()
    .findAll('.dialog-user-item')
    .find((entry) => entry.text().includes('@user0'))!;
  await item.get('img.dialog-user-avatar').trigger('error');
  expect(item.find('img.dialog-user-avatar').exists()).toBe(false);
  const icon = item.get('svg.dialog-user-avatar');
  expect(icon.classes()).toContain('iconify--mdi');
  expect(icon.attributes('style')).toContain('font-size: 22px');
  const others = dialog()
    .findAll('.dialog-user-item')
    .filter((entry) => !entry.text().includes('@user0'));
  expect(others).not.toHaveLength(0);
  expect(others.every((entry) => entry.find('img.dialog-user-avatar').exists())).toBe(true);
});
