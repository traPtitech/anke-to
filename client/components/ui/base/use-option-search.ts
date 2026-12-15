// 開いた候補一覧で続けて打った文字をまとめ、先頭が一致する候補に移る
export const useOptionSearch = (findIndex: (prefix: string) => number, focusedIndex: Ref<number>) => {
  let prefix = '';
  let lastKeyTime = -Infinity;
  const resetSearch = () => {
    prefix = '';
  };
  const searchOption = (event: KeyboardEvent) => {
    if (event.key.length !== 1 || event.ctrlKey || event.metaKey || event.altKey || event.isComposing) return;
    if (event.timeStamp - lastKeyTime > 500) resetSearch();
    lastKeyTime = event.timeStamp;
    prefix += event.key.toLowerCase();
    const index = findIndex(prefix);
    if (index >= 0) focusedIndex.value = index;
  };
  return { searchOption, resetSearch };
};
