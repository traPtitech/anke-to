export type ComboboxOption = {
  label: string;
  value: string;
  displayName?: string;
};

const normalize = (text: string) => text.normalize('NFKC').trim().toLowerCase();

export const normalizeQuery = (text: string) => normalize(text).replace(/^@/, '').trimStart();

// 一覧を受け取ったときだけ検索用の文字列を作る。保存用の値 (グループUUIDなど) は検索しない。
export const createOptionFilter = (options: readonly ComboboxOption[]) => {
  const index = options.map((option) => ({
    option,
    label: normalize(option.label),
    displayName: normalize(option.displayName ?? ''),
  }));
  return (query: string) => {
    if (!query) return options;
    const hits: { option: ComboboxOption; position: number }[] = [];
    for (const { option, label, displayName } of index) {
      const position = label.indexOf(query);
      if (position >= 0) hits.push({ option, position });
      else if (displayName.includes(query)) hits.push({ option, position: Number.MAX_SAFE_INTEGER });
    }
    hits.sort(
      (a, b) =>
        a.position - b.position ||
        a.option.label.length - b.option.label.length ||
        a.option.label.localeCompare(b.option.label),
    );
    return hits.map(({ option }) => option);
  };
};
