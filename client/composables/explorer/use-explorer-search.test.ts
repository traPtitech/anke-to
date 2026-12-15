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

it('入力の直後に別のページへ移り始めたら、遅れて届く検索で移動を上書きしない', async () => {
  vi.useFakeTimers();
  const { wrapper, apply, search } = await mountSearch();
  search.value = '大量';
  void useRouter().push('/questionnaires/1');
  // 移動前のガードが走るところまで進める (移動そのものは終わらなくてよい)
  await vi.advanceTimersByTimeAsync(0);
  vi.advanceTimersByTime(300);
  expect(apply).not.toHaveBeenCalled();
  wrapper.unmount();
});

it('同じページのままクエリだけ変わる操作 (絞り込みなど) では、待っている検索を取り消さない', async () => {
  vi.useFakeTimers();
  const { wrapper, apply, search } = await mountSearch();
  search.value = '大量';
  const router = useRouter();
  void router.replace({ path: router.currentRoute.value.path, query: { active: 'true' } });
  await vi.advanceTimersByTimeAsync(0);
  vi.advanceTimersByTime(300);
  expect(apply).toHaveBeenCalledExactlyOnceWith('大量');
  wrapper.unmount();
});
