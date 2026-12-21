// @vitest-environment nuxt
import { mockNuxtImport, mountSuspended } from '@nuxt/test-utils/runtime';
import { flushPromises } from '@vue/test-utils';
import { afterEach, expect, it, vi } from 'vitest';
import { reactive } from 'vue';
import Explorer from '~/pages/explorer.vue';

const { fetchList } = vi.hoisted(() => ({ fetchList: vi.fn() }));
vi.mock('~/composables/type-fetch/anke-to/client', async (importOriginal) => ({
  ...(await importOriginal<typeof import('~/composables/type-fetch/anke-to/client')>()),
  fetchQuestionnaires: fetchList,
}));
const route = reactive({ query: { search: '合宿', filter: 'due,answered', page: '3' } });
mockNuxtImport('useRoute', () => () => route);
afterEach(() => {
  vi.useRealTimers();
  vi.restoreAllMocks();
  clearNuxtData();
});

it('共有URLの最初の取得からページと検索条件を反映し、タブ件数では一覧本文を取得しない', async () => {
  const replace = vi.spyOn(useRouter(), 'replace').mockResolvedValue(undefined);
  fetchList.mockResolvedValue({ questionnaires: [], total_records: 65, page_max: 4 });
  vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] });
  const wrapper = await mountSuspended(Explorer, { global: { stubs: { Icon: true } } });
  await flushPromises();
  expect(fetchList).toHaveBeenCalledTimes(1);
  expect(fetchList.mock.calls[0][0]).toMatchObject({ page: 3, search: '合宿', notOverDue: true, hasMyResponse: true });
  expect(replace).not.toHaveBeenCalledWith(expect.objectContaining({ query: expect.anything() }));
  await vi.advanceTimersByTimeAsync(501);
  await flushPromises();
  const counts = fetchList.mock.calls.slice(1).map(([query]) => query);
  expect(counts).toHaveLength(5);
  for (const query of counts) {
    expect(query).toMatchObject({ countOnly: true, search: '合宿', notOverDue: true });
    expect(query.page).toBeUndefined();
  }
  expect(counts.filter((q) => q.hasMyResponse === true)).toHaveLength(1);
  expect(counts.filter((q) => q.hasMyDraft === true)).toHaveLength(1);
  expect(counts.filter((q) => q.onlyAdministratedByMe === true)).toHaveLength(1);
  fetchList.mockClear();
  route.query = { ...route.query, page: '2' };
  await vi.advanceTimersByTimeAsync(600);
  await flushPromises();
  expect(fetchList).toHaveBeenCalledTimes(1);
  expect(fetchList.mock.calls[0][0]).toMatchObject({ page: 2, search: '合宿' });
  wrapper.unmount();
});
