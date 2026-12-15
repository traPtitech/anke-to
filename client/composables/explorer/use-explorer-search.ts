import { getQueryValue } from '~/components/explorer/filter-query';
import { explorerQueryKeys } from './query-params';

export const useExplorerSearch = (apply: (value: string) => void) => {
  const route = useRoute();
  const query = () => getQueryValue(route.query[explorerQueryKeys.search]) ?? '';
  const text = ref(query());
  let timer: ReturnType<typeof setTimeout> | undefined;
  const cancel = () => clearTimeout(timer);
  watch([query, () => route.path], ([value]) => {
    cancel();
    text.value = value;
  });
  // 入力の直後にカードなどで別のページへ移り始めたら、遅れて届く検索で移動を上書きしない
  // (ページの読み込みが遅いと、移動が終わる前に検索の待ち時間が過ぎる)
  // (同じページのままクエリだけ変わる絞り込みなどでは取り消さない)
  const removeGuard = useRouter().beforeEach((to, from) => {
    if (to.path !== from.path) cancel();
  });
  onBeforeUnmount(() => {
    cancel();
    removeGuard();
  });

  return computed({
    get: () => text.value,
    set: (value: string) => {
      text.value = value;
      cancel();
      timer = setTimeout(() => apply(value), 300);
    },
  });
};
