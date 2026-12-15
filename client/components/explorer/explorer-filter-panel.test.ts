// @vitest-environment nuxt
import { mockNuxtImport, mountSuspended } from '@nuxt/test-utils/runtime';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import { nextTick, reactive } from 'vue';
import type { VueWrapper } from '@vue/test-utils';
import ExplorerFilterPanel from './explorer-filter-panel.vue';
import ExplorerAdvancedFilterGrid from './explorer-advanced-filter-grid.vue';
import { buildExplorerPayload } from './filter-payload';

const route = reactive<{ query: Record<string, string> }>({ query: {} });
const replace = vi.fn(({ query }: { query: Record<string, string> }) => {
  route.query = query;
});
mockNuxtImport('useRoute', () => () => route);
let wrapper: VueWrapper;
const lastChange = () => buildExplorerPayload(route.query);
beforeEach(async () => {
  route.query = { search: '会議', filter: 'due', page: '3', unrelated: 'keep' };
  replace.mockClear();
  vi.spyOn(useRouter(), 'replace').mockImplementation(async (to) => {
    if (typeof to === 'object' && to.query)
      replace({ query: Object.fromEntries(Object.entries(to.query).map(([k, v]) => [k, String(v)])) });
  });
  // ポップアップ (popover) は DOM に繋がっていないと開けないので、document に付ける
  wrapper = await mountSuspended(ExplorerFilterPanel, {
    attachTo: document.body,
    global: { stubs: { Icon: true, ExplorerAdvancedFilterGrid } },
  });
  vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] });
});
afterEach(() => {
  wrapper?.unmount();
  vi.useRealTimers();
  vi.restoreAllMocks();
});
const searchInput = async () => {
  await wrapper.get('button[aria-label="高度なフィルタを開く"]').trigger('click');
  return wrapper.get<HTMLInputElement>('input[placeholder="タイトルで検索"]');
};
it('連続入力は最後の検索だけを反映し、条件を維持して先頭ページに戻る', async () => {
  const input = await searchInput();
  await input.setValue('部');
  await vi.advanceTimersByTimeAsync(200);
  await input.setValue(' 部会 ');
  await vi.advanceTimersByTimeAsync(299);
  expect(replace).not.toHaveBeenCalled();
  await vi.advanceTimersByTimeAsync(1);
  expect(replace).toHaveBeenCalledTimes(1);
  expect(route.query).toEqual({ search: '部会', filter: 'due', unrelated: 'keep' });
  expect(lastChange()?.tabCountQuery).toEqual({ search: '部会', notOverDue: true });
});

it('入力確定前に履歴で別の検索に戻った場合、古いタイマーでURLを上書きしない', async () => {
  const input = await searchInput();
  await input.setValue('更新前');
  route.query = { search: '履歴', page: '2' };
  await nextTick();
  expect(input.element.value).toBe('履歴');
  await vi.advanceTimersByTimeAsync(500);
  expect(route.query).toEqual({ search: '履歴', page: '2' });
  expect(replace).not.toHaveBeenCalled();
});

it('タブ変更で期限と検索だけを引き継ぎ、前のページ番号で中間リクエストを出さない', async () => {
  const tab = wrapper.findAll('button').find((button) => button.text().includes('未回答'));
  expect(tab).toBeDefined();
  await tab!.trigger('click');
  expect(route.query.page).toBeUndefined();
  expect(lastChange()?.listQuery).toMatchObject({
    search: '会議',
    onlyTargetingMe: true,
    notOverDue: true,
    hasMyResponse: false,
    isDraft: false,
  });
  expect(lastChange()?.tabCountQuery).toEqual({ search: '会議', notOverDue: true });
});

it('タイトルと日付の並び順を別々に保持する', async () => {
  const select = async (label: string) => {
    await wrapper.get('.sort-menu-trigger').trigger('click');
    const option = wrapper.findAll('button').find((button) => button.text() === label);
    if (!option) throw new Error(label);
    await option.trigger('click');
    await vi.advanceTimersByTimeAsync(1);
  };
  await select('タイトル');
  expect(route.query.sort).toBe('title:asc');
  expect(route.query.page).toBeUndefined();
  await select('降順');
  await select('更新日時');
  await select('古い順');
  await select('タイトル');
  expect(route.query.sort).toBe('title:desc');
  await select('作成日時');
  expect(route.query.sort).toBe('createdAt:asc');
});
