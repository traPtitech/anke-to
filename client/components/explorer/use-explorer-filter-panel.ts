import type { BaseMenuItem } from '~/components/ui/base/types';
import type { Ref } from 'vue';
import {
  applyAdvancedFilterState,
  findSelectedTab,
  parseAdvancedFilterState,
  setFilterEnabled,
  tabFilterPresets,
  tabs,
} from './filter-domain';
import { useExplorerSearch } from '~/composables/explorer/use-explorer-search';
import {
  buildSortMenuLabel,
  getSortDirectionIcon,
  getSortDirectionLabel,
  sortDirectionOptions,
  sortFieldOptions,
} from './filter-sort';
import {
  DEFAULT_SORT_DIRECTION,
  type ExplorerAdvancedFilterState,
  type FilterKey,
  type SortCategory,
  type SortDirection,
  type TabKey,
} from './filter-types';
import { useExplorerFilterUrlSync } from './use-explorer-filter-url-sync';

type UseExplorerFilterPanelParams = {
  tabCounts: Ref<Partial<Record<TabKey, number | string>>>;
  tabCountsLoading: Ref<boolean>;
};

export const useExplorerFilterPanel = ({ tabCounts, tabCountsLoading }: UseExplorerFilterPanelParams) => {
  const {
    filterSet: currentFilterSet,
    sortState,
    setFilterSet,
    setSearchQuery,
    setSortState,
  } = useExplorerFilterUrlSync();

  const isFilterExpanded = ref(false);
  const mobileSearchText = useExplorerSearch(setSearchQuery);

  const dateSortDirectionPreference = ref<SortDirection>(DEFAULT_SORT_DIRECTION);
  const titleSortDirectionPreference = ref<SortDirection>('asc');

  const getSortDirectionPreference = (category: SortCategory): SortDirection => {
    return category === 'title' ? titleSortDirectionPreference.value : dateSortDirectionPreference.value;
  };

  const setSortDirectionPreference = (category: SortCategory, direction: SortDirection) => {
    if (category === 'title') {
      titleSortDirectionPreference.value = direction;
      return;
    }

    dateSortDirectionPreference.value = direction;
  };

  const hasFilter = (key: FilterKey) => currentFilterSet.value.has(key);

  const setFilter = (key: FilterKey, enabled: boolean) => {
    const nextSet = setFilterEnabled({
      filters: currentFilterSet.value,
      key,
      enabled,
    });

    void setFilterSet(nextSet);
  };

  const parsedAdvancedFilterState = computed(() => parseAdvancedFilterState(currentFilterSet.value));

  const advancedFilterState = computed<ExplorerAdvancedFilterState>({
    get: () => parsedAdvancedFilterState.value,
    set: (nextState) => {
      const nextSet = applyAdvancedFilterState({
        currentFilters: currentFilterSet.value,
        nextState,
      });

      void setFilterSet(nextSet);
    },
  });

  const onlyActiveDue = computed<boolean>({
    get: () => hasFilter('due'),
    set: (value) => setFilter('due', value),
  });

  watch(
    sortState,
    ({ category, direction }) => {
      setSortDirectionPreference(category, direction);
    },
    { immediate: true },
  );

  const sortCategory = computed<SortCategory>(() => sortState.value.category);
  const sortDirection = computed<SortDirection>(() => sortState.value.direction);

  const sortMenuLabel = computed(() => buildSortMenuLabel(sortCategory.value, sortDirection.value));

  const setSortQuery = async (category: SortCategory, direction: SortDirection) => {
    setSortDirectionPreference(category, direction);

    await setSortState(category, direction);
  };

  const setSortCategory = (category: SortCategory) => {
    const direction = getSortDirectionPreference(category);
    void setSortQuery(category, direction);
  };

  const setSortDirection = (direction: SortDirection) => {
    void setSortQuery(sortCategory.value, direction);
  };

  const sortMenuItems = computed<BaseMenuItem[]>(() => {
    const fieldItems: BaseMenuItem[] = sortFieldOptions.map((option) => ({
      label: option.label,
      command: () => {
        setSortCategory(option.value);
      },
    }));

    const directionItems: BaseMenuItem[] = sortDirectionOptions.map((direction) => ({
      label: getSortDirectionLabel(direction, sortCategory.value),
      icon: getSortDirectionIcon(direction, sortCategory.value),
      command: () => {
        setSortDirection(direction);
      },
    }));

    return [
      {
        label: '並べ替え項目',
        items: fieldItems,
      },
      {
        label: '並び順',
        items: directionItems,
      },
    ];
  });

  const isSortMenuItemSelected = (item: BaseMenuItem) => {
    const itemLabel = item.label ?? '';

    const selectedField = sortFieldOptions.find((option) => option.value === sortCategory.value);
    if (selectedField && itemLabel === selectedField.label) {
      return true;
    }

    return itemLabel === getSortDirectionLabel(sortDirection.value, sortCategory.value);
  };

  const tabCount = (tab: TabKey) => {
    if (tabCountsLoading.value) {
      return '?';
    }

    return tabCounts.value[tab] ?? 0;
  };

  const selectedTab = computed<TabKey | null>(() => findSelectedTab(currentFilterSet.value));

  const selectTab = (tab: TabKey) => {
    const nextSet = new Set(tabFilterPresets[tab]);
    if (currentFilterSet.value.has('due')) {
      nextSet.add('due');
    }

    void setFilterSet(nextSet);
  };

  return {
    tabs,
    isFilterExpanded,
    mobileSearchText,
    sortMenuItems,
    sortMenuLabel,
    onlyActiveDue,
    advancedFilterState,
    selectedTab,
    selectTab,
    tabCount,
    isSortMenuItemSelected,
  };
};
