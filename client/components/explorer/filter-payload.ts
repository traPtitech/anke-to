import { getQueryValue, parseFilterSet, parseSortState } from './filter-query';
import { explorerQueryKeys } from '~/composables/explorer/query-params';
import { parseAdvancedFilterState } from './filter-domain';
import { toApiSort } from './filter-sort';
import type { ExplorerFilterPayload, FilterKey, SortCategory, SortDirection } from './filter-types';

export const buildListQuery = ({
  searchQuery,
  filters,
  sortCategory,
  sortDirection,
}: {
  searchQuery: string;
  filters: Set<FilterKey>;
  sortCategory: SortCategory;
  sortDirection: SortDirection;
}): ExplorerFilterPayload['listQuery'] => {
  const trimmedSearch = searchQuery.trim();
  const advancedFilter = parseAdvancedFilterState(filters);
  const responseScope = advancedFilter.responseScope;
  const administrationScope = advancedFilter.administrationScope;

  return {
    search: trimmedSearch || undefined,
    sort: toApiSort(sortCategory, sortDirection),
    onlyTargetingMe: advancedFilter.targetScope === 'targetingMe' ? true : undefined,
    onlyAdministratedByMe: administrationScope !== 'all' ? true : undefined,
    notOverDue: filters.has('due') ? true : undefined,
    hasMyResponse: responseScope === 'answered' ? true : responseScope === 'unanswered' ? false : undefined,
    hasMyDraft: advancedFilter.draftScope === 'hasMyDraft' ? true : undefined,
    isDraft: administrationScope === 'draft' ? true : responseScope === 'unanswered' ? false : undefined,
  };
};

export const buildTabCountQuery = ({
  searchQuery,
  filters,
}: {
  searchQuery: string;
  filters: Set<FilterKey>;
}): ExplorerFilterPayload['tabCountQuery'] => {
  const trimmedSearch = searchQuery.trim();

  return {
    search: trimmedSearch || undefined,
    notOverDue: filters.has('due') ? true : undefined,
  };
};

export const buildExplorerPayload = (query: Record<string, unknown>): ExplorerFilterPayload => {
  const filters = parseFilterSet(query);
  const searchQuery = getQueryValue(query[explorerQueryKeys.search]) ?? '';
  const { category: sortCategory, direction: sortDirection } = parseSortState(query);
  return {
    listQuery: buildListQuery({ filters, searchQuery, sortCategory, sortDirection }),
    tabCountQuery: buildTabCountQuery({ filters, searchQuery }),
  };
};
