// @vitest-environment nuxt
import { mockNuxtImport, mountSuspended } from '@nuxt/test-utils/runtime';
import { enableAutoUnmount } from '@vue/test-utils';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import { nextTick, reactive, ref } from 'vue';
import DefaultLayout from './default-layout.vue';

const { navigate, replace } = vi.hoisted(() => ({ navigate: vi.fn(), replace: vi.fn() }));
const route = reactive<{ path: string; query: Record<string, string> }>({ path: '/', query: {} });
mockNuxtImport('useRoute', () => () => route);
mockNuxtImport('navigateTo', () => navigate);
vi.mock('~/composables/type-fetch/anke-to/client', () => ({
  useMe: () => ({ data: ref(), execute: vi.fn() }),
}));

enableAutoUnmount(afterEach);
beforeEach(() => {
  vi.clearAllMocks();
  vi.spyOn(useRouter(), 'replace').mockImplementation(replace);
});
afterEach(() => {
  vi.useRealTimers();
  vi.restoreAllMocks();
});

const search = async (value: string) => {
  const layout = await mountSuspended(DefaultLayout, {
    slots: { default: () => '本文' },
    global: { stubs: { Icon: true } },
  });
  replace.mockClear();
  vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] });
  await layout.get('input[type="search"]').setValue(value);
  await vi.advanceTimersByTimeAsync(300);
  return layout;
};

it.each([
  { value: ' 合宿 ', expected: '合宿' },
  { value: '   ', expected: undefined },
])('一覧以外で「$value」を検索すると整えた語で一覧に移動する', async ({ value, expected }) => {
  Object.assign(route, { path: '/questionnaires/1', query: {} });
  const layout = await search(value);
  expect(navigate).toHaveBeenCalledExactlyOnceWith({ path: '/explorer', query: { search: expected } });
  expect(replace).not.toHaveBeenCalled();
  expect(layout.get('main').text()).toBe('本文');
  expect(layout.get('main').classes()).not.toContain('main-explorer');
});

it('一覧での検索は他の条件を保って先頭ページに戻し、画面は移動しない', async () => {
  Object.assign(route, { path: '/explorer', query: { filter: 'due', page: '4' } });
  const layout = await search('部会');
  expect(replace).toHaveBeenCalledExactlyOnceWith({ query: { filter: 'due', search: '部会' } });
  expect(navigate).not.toHaveBeenCalled();
  expect(layout.get('main').classes()).toContain('main-explorer');

  route.query = { search: '履歴' };
  await nextTick();
  expect(layout.get<HTMLInputElement>('input[type="search"]').element.value).toBe('履歴');
});

it('一覧でヘッダー検索を確定したら先頭に戻す', async () => {
  Object.assign(route, { path: '/explorer', query: { filter: 'due', page: '4' } });
  const layout = await mountSuspended(DefaultLayout, {
    attachTo: document.body,
    slots: { default: () => '本文' },
    global: { stubs: { Icon: true } },
  });
  const scrollTo = vi.spyOn(layout.get('#app-main').element, 'scrollTo').mockImplementation(() => {});
  replace.mockClear();
  vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] });
  await layout.get('input[type="search"]').setValue(' 部会 ');
  await vi.advanceTimersByTimeAsync(300);
  expect(replace).toHaveBeenCalledExactlyOnceWith({ query: { filter: 'due', search: '部会' } });
  expect(scrollTo).toHaveBeenCalledExactlyOnceWith({ top: 0, behavior: 'auto' });
});
