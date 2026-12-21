// @vitest-environment nuxt
import { mountSuspended } from '@nuxt/test-utils/runtime';
import { afterEach, expect, it, vi } from 'vitest';
import { defineComponent, h } from 'vue';
import { useExplorerSearch } from './use-explorer-search';

afterEach(() => {
  vi.useRealTimers();
});

const mountSearch = async () => {
  const apply = vi.fn();
  let search: ReturnType<typeof useExplorerSearch> | undefined;
  const wrapper = await mountSuspended(
    defineComponent({
      setup() {
        search = useExplorerSearch(apply);
        return () => h('div');
      },
    }),
  );
  if (!search) throw new Error('検索欄を作れませんでした');
  return { wrapper, apply, search };
};

it('入力が止まってから検索を反映する', async () => {
  vi.useFakeTimers();
  const { wrapper, apply, search } = await mountSearch();
  search.value = '大';
  search.value = '大量';
  vi.advanceTimersByTime(300);
  expect(apply).toHaveBeenCalledExactlyOnceWith('大量');
  wrapper.unmount();
});

it.each([
  { action: '別のページへ移る', cancel: true },
  { action: '同じページでクエリだけ変える', cancel: false },
])('入力直後に$actionときの検索の取り消し', async ({ cancel }) => {
  vi.useFakeTimers();
  const { wrapper, apply, search } = await mountSearch();
  const router = useRouter();
  // 検索のガードの後で遷移を保留し、テスト終了後に実ページの読み込みを残さない
  const pending = Promise.withResolvers<false>();
  const removeGuard = router.beforeEach(() => pending.promise);
  search.value = '大量';
  const navigation = cancel
    ? router.push('/questionnaires/1')
    : router.replace({ path: router.currentRoute.value.path, query: { active: 'true' } });
  try {
    await vi.advanceTimersByTimeAsync(0);
    vi.advanceTimersByTime(300);
    if (cancel) expect(apply).not.toHaveBeenCalled();
    else expect(apply).toHaveBeenCalledExactlyOnceWith('大量');
  } finally {
    pending.resolve(false);
    await navigation;
    removeGuard();
    wrapper.unmount();
  }
});
