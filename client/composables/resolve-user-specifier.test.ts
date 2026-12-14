// @vitest-environment nuxt
import { beforeEach, expect, it, vi } from 'vitest';
import { ref } from 'vue';
import { useResolveUserSpecifier } from './resolve-user-specifier';

const users = ref<{ id: string; name: string; is_bot: boolean }[]>();
beforeEach(() => {
  users.value = undefined;
});
vi.mock('~/composables/type-fetch/anke-to/client', () => ({
  useUsers: () => ({ data: users }),
  useGroups: () => ({ data: ref([{ id: 'g', name: '運営', members: [{ id: '1' }] }]) }),
}));

it('ユーザー一覧が遅れて届いてもグループ所属者を個別表示と重複させない', () => {
  const { groups, restUsers } = useResolveUserSpecifier({ users: [], groups: ['g', 'unknown'] }, ['alice', 'bob']);
  expect(restUsers.value).toEqual(['alice', 'bob']);
  users.value = [{ id: '1', name: 'alice', is_bot: false }];
  expect(groups.value).toEqual([{ name: '運営', members: ['alice'] }]);
  expect(restUsers.value).toEqual(['bob']);
  users.value = [];
  expect(restUsers.value).toEqual(['alice', 'bob']);
});

it('全体宛ではBotを除き、個別の宛先を重複表示しない', () => {
  users.value = [
    { id: '1', name: 'alice', is_bot: false },
    { id: '2', name: 'bot', is_bot: true },
  ];
  const { groups, restUsers } = useResolveUserSpecifier({ users: ['traP'], groups: [] }, ['alice']);
  expect(groups.value).toEqual([{ name: 'traP', members: ['alice'] }]);
  expect(restUsers.value).toEqual([]);
});
