// @vitest-environment nuxt
import { mockNuxtImport, mountSuspended } from '@nuxt/test-utils/runtime';
import { enableAutoUnmount, flushPromises } from '@vue/test-utils';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import { reactive } from 'vue';
import ExplorerAdvancedFilterGrid from './explorer-advanced-filter-grid.vue';
import ExplorerFilterPanel from './explorer-filter-panel.vue';
import Explorer from '~/pages/explorer.vue';

const { fetchList } = vi.hoisted(() => ({ fetchList: vi.fn() }));
vi.mock('~/composables/type-fetch/anke-to/client', async (importOriginal) => ({
  ...(await importOriginal<typeof import('~/composables/type-fetch/anke-to/client')>()),
  fetchQuestionnaires: fetchList,
}));

const route = reactive<{ path: string; query: Record<string, string> }>({ path: '/explorer', query: {} });
mockNuxtImport('useRoute', () => () => route);

enableAutoUnmount(afterEach);

let scrollTo: ReturnType<typeof vi.spyOn>;

beforeEach(() => {
  route.path = '/explorer';
  route.query = {};
  vi.spyOn(useRouter(), 'replace').mockImplementation(async (to) => {
    if (typeof to === 'object' && to.query) {
      route.query = Object.fromEntries(Object.entries(to.query).map(([key, value]) => [key, String(value)]));
    }
  });
  const scroller = document.createElement('div');
  scroller.id = 'app-main';
  scrollTo = vi.spyOn(scroller, 'scrollTo').mockImplementation(() => {});
  document.body.append(scroller);
});

afterEach(() => {
  document.getElementById('app-main')?.remove();
  fetchList.mockReset();
  vi.useRealTimers();
  vi.restoreAllMocks();
  clearNuxtData();
});

const mountPanel = () =>
  mountSuspended(ExplorerFilterPanel, {
    attachTo: document.body,
    global: { stubs: { Icon: true, ExplorerAdvancedFilterGrid } },
  });

it('検索・タブ・フィルターの変更で先頭に戻し、同じ条件では戻さない', async () => {
  route.query = { filter: 'due', page: '3' };
  const wrapper = await mountPanel();
  expect(scrollTo).not.toHaveBeenCalled();

  const tab = wrapper.findAll('.tab-row button').find((button) => button.text().includes('回答済み'));
  expect(tab).toBeDefined();
  await tab!.trigger('click');
  await flushPromises();
  expect(route.query).toEqual({ filter: 'answered,due' });
  expect(scrollTo).toHaveBeenCalledTimes(1);
  expect(scrollTo).toHaveBeenLastCalledWith({ top: 0, behavior: 'auto' });

  // すでに同じ条件ならURLも変わらず、位置も戻さない
  await tab!.trigger('click');
  await flushPromises();
  expect(scrollTo).toHaveBeenCalledTimes(1);

  await wrapper.get('.due-toggle-input').setValue(false);
  await flushPromises();
  expect(route.query).toEqual({ filter: 'answered' });
  expect(scrollTo).toHaveBeenCalledTimes(2);

  await wrapper.get('button[aria-label="高度なフィルタを開く"]').trigger('click');
  await flushPromises();
  const input = wrapper.get<HTMLInputElement>('input[placeholder="タイトルで検索"]');
  vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] });
  await input.setValue(' 部会 ');
  await vi.advanceTimersByTimeAsync(300);
  await flushPromises();
  expect(route.query).toEqual({ filter: 'answered', search: '部会' });
  expect(scrollTo).toHaveBeenCalledTimes(3);
});

it('並び順の変更ではスクロール位置を戻さない', async () => {
  const wrapper = await mountPanel();
  await wrapper.get('.sort-menu-trigger').trigger('click');
  const option = wrapper.findAll('button').find((button) => button.text() === 'タイトル');
  if (!option) throw new Error('タイトル');
  await option.trigger('click');
  await flushPromises();
  expect(route.query.sort).toBe('title:asc');
  expect(scrollTo).not.toHaveBeenCalled();
});

it('初回表示とページ送り・再取得では、ページ送り以外で位置を戻さない', async () => {
  route.query = { search: '合宿', filter: 'due,answered', page: '3' };
  fetchList.mockResolvedValue({ questionnaires: [{}], total_records: 65, page_max: 4 });
  vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] });
  const wrapper = await mountSuspended(Explorer, {
    global: { stubs: { Icon: true, QuestionnaireList: true } },
  });
  await flushPromises();
  expect(scrollTo).not.toHaveBeenCalled();

  const page2 = wrapper.findAll('button').find((button) => button.attributes('aria-label') === '2ページ目');
  expect(page2).toBeDefined();
  await page2!.trigger('click');
  expect(scrollTo).toHaveBeenCalledTimes(1);
  await flushPromises();
  expect(route.query.page).toBe('2');
  expect(scrollTo).toHaveBeenCalledTimes(1);
});

it('取得失敗からの再読み込みでは位置を戻さない', async () => {
  route.query = { search: '合宿' };
  fetchList.mockRejectedValueOnce(new Error('取得失敗')).mockResolvedValue({
    questionnaires: [],
    total_records: 0,
    page_max: 1,
  });
  vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] });
  const wrapper = await mountSuspended(Explorer, { global: { stubs: { Icon: true } } });
  await flushPromises();
  expect(wrapper.find('.error-state-panel').exists()).toBe(true);
  expect(scrollTo).not.toHaveBeenCalled();

  await wrapper.get('.error-state-retry').trigger('click');
  await flushPromises();
  expect(fetchList).toHaveBeenCalledTimes(2);
  expect(wrapper.find('.error-state-panel').exists()).toBe(false);
  expect(scrollTo).not.toHaveBeenCalled();
});
