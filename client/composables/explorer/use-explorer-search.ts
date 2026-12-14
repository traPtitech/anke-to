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
  onBeforeUnmount(cancel);

  return computed({
    get: () => text.value,
    set: (value: string) => {
      text.value = value;
      cancel();
      timer = setTimeout(() => apply(value), 300);
    },
  });
};
