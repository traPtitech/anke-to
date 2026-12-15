<script lang="ts" setup generic="Row extends Record<string, unknown>">
import BaseIcon from './base-icon.vue';
import { iconSortAlt, iconSortAmountDown, iconSortAmountUpAlt } from './icons';
import type { BaseDataTableColumn } from './types';

type SortOrder = 1 | -1 | null;

// 列の見出しを押すとその列で並べ替える (昇順 → 降順 → 昇順…)。
// セルの中身は #cell-<field> スロットで差し替えられる。省略すると値をそのまま出す。
// virtualRowHeight を渡すと、scrollHeight を超える行数のときだけ見えている行だけを描画する
const props = withDefaults(
  defineProps<{
    rows: readonly Row[];
    columns: readonly BaseDataTableColumn[];
    sortField?: string;
    sortOrder?: SortOrder;
    scrollHeight?: number;
    virtualRowHeight?: number;
  }>(),
  { sortField: undefined, sortOrder: null, scrollHeight: undefined, virtualRowHeight: undefined },
);

defineSlots<Record<`cell-${string}`, (props: { row: Row }) => unknown>>();

const currentSortField = ref(props.sortField);
const currentSortOrder = ref<SortOrder>(props.sortOrder);

const collator = new Intl.Collator(undefined, { numeric: true });
const isEmpty = (value: unknown) => value === null || value === undefined || value === '';

const compare = (a: unknown, b: unknown, order: 1 | -1) => {
  const emptyA = isEmpty(a);
  const emptyB = isEmpty(b);
  let result: number;
  if (emptyA && emptyB) result = 0;
  else if (emptyA) result = order;
  else if (emptyB) result = -order;
  else if (typeof a === 'string' && typeof b === 'string') result = collator.compare(a, b);
  else result = Number(a) < Number(b) ? -1 : Number(a) > Number(b) ? 1 : 0;
  return order * result;
};

const sortedRows = computed(() => {
  const field = currentSortField.value;
  const order = currentSortOrder.value;
  if (field === undefined || order === null) return props.rows;
  return [...props.rows].sort((a, b) => compare(a[field], b[field], order));
});

const sortBy = (column: BaseDataTableColumn) => {
  if (!column.sortable) return;
  if (currentSortField.value === column.field && currentSortOrder.value !== null) {
    currentSortOrder.value = currentSortOrder.value === 1 ? -1 : 1;
  } else {
    currentSortField.value = column.field;
    currentSortOrder.value = 1;
  }
};

const sortIconOf = (column: BaseDataTableColumn) => {
  if (currentSortField.value !== column.field) return iconSortAlt;
  if (currentSortOrder.value === 1) return iconSortAmountUpAlt;
  if (currentSortOrder.value === -1) return iconSortAmountDown;
  return undefined;
};

const ariaSortOf = (column: BaseDataTableColumn) => {
  if (currentSortField.value !== column.field || currentSortOrder.value === null) return 'none';
  return currentSortOrder.value === 1 ? 'ascending' : 'descending';
};

const isVirtual = computed(
  () =>
    props.virtualRowHeight !== undefined &&
    props.scrollHeight !== undefined &&
    props.rows.length * props.virtualRowHeight > props.scrollHeight,
);
const scrollTop = ref(0);
const visibleRange = computed(() => {
  if (!isVirtual.value) return { start: 0, end: sortedRows.value.length };
  const rowHeight = props.virtualRowHeight!;
  const start = Math.max(0, Math.floor(scrollTop.value / rowHeight) - 2);
  const count = Math.ceil(props.scrollHeight! / rowHeight) + 4;
  return { start, end: Math.min(sortedRows.value.length, start + count) };
});
const visibleRows = computed(() =>
  sortedRows.value
    .slice(visibleRange.value.start, visibleRange.value.end)
    .map((row, i) => ({ row, index: visibleRange.value.start + i })),
);
const spacerBefore = computed(() => (isVirtual.value ? visibleRange.value.start * props.virtualRowHeight! : 0));
const spacerAfter = computed(() =>
  isVirtual.value ? (sortedRows.value.length - visibleRange.value.end) * props.virtualRowHeight! : 0,
);

const containerStyle = computed(() => {
  if (props.scrollHeight === undefined) return { overflow: 'auto' };
  return isVirtual.value
    ? { overflow: 'auto', height: `${props.scrollHeight}px` }
    : { overflow: 'auto', maxHeight: `${props.scrollHeight}px` };
});

const handleScroll = (event: Event) => {
  if (event.currentTarget instanceof HTMLElement) scrollTop.value = event.currentTarget.scrollTop;
};
</script>

<template>
  <div class="base-datatable">
    <div
      :class="['base-datatable-table-container', { 'base-datatable-virtual': isVirtual }]"
      :style="containerStyle"
      @scroll="handleScroll"
    >
      <table class="base-datatable-table" role="table">
        <thead class="base-datatable-thead" role="rowgroup">
          <tr role="row">
            <th
              v-for="column in props.columns"
              :key="column.field"
              :class="[
                'base-datatable-header-cell',
                {
                  'base-datatable-sortable-column': column.sortable,
                  'base-datatable-column-sorted': column.sortable && currentSortField === column.field,
                },
              ]"
              :tabindex="column.sortable ? 0 : undefined"
              role="columnheader"
              :aria-sort="column.sortable ? ariaSortOf(column) : undefined"
              @click="sortBy(column)"
              @keydown.enter.prevent="sortBy(column)"
              @keydown.space.prevent="sortBy(column)"
            >
              <div class="base-datatable-column-header-content">
                <span class="base-datatable-column-title">{{ column.header }}</span>
                <span v-if="column.sortable">
                  <BaseIcon v-if="sortIconOf(column)" :icon="sortIconOf(column)!" class="base-datatable-sort-icon" />
                </span>
              </div>
            </th>
          </tr>
        </thead>
        <tbody class="base-datatable-tbody" role="rowgroup">
          <tr v-if="spacerBefore > 0" aria-hidden="true" :style="{ height: `${spacerBefore}px` }" />
          <tr
            v-for="{ row, index } in visibleRows"
            :key="index"
            :class="index % 2 === 0 ? 'base-row-even' : 'base-row-odd'"
            role="row"
          >
            <td v-for="column in props.columns" :key="column.field" role="cell">
              <slot :name="`cell-${column.field}`" :row="row">{{ row[column.field] }}</slot>
            </td>
          </tr>
          <tr v-if="spacerAfter > 0" aria-hidden="true" :style="{ height: `${spacerAfter}px` }" />
        </tbody>
      </table>
    </div>
  </div>
</template>

<style>
.base-datatable-column-title {
  font-weight: 700;
  /* 狭い画面で見出しが1〜2文字ずつ折り返さないよう、語の途中では折り返さない (「・」などの区切りでは折り返す) */
  word-break: keep-all;
  vertical-align: middle;
}

.base-datatable {
  position: relative;
  display: block;
}

.base-datatable-table-container {
  position: relative;
}

.base-datatable-table {
  width: 100%;
  border-spacing: 0;
  border-collapse: separate;
}

.base-datatable-thead {
  position: sticky;
  inset-block-start: 0;
  z-index: 1;
  background: var(--app-surface-50);
}

.base-datatable-header-cell {
  padding: 0.75rem 1rem;
  font-weight: normal;
  color: var(--app-surface-700);
  text-align: start;
  background: hsl(0deg 20% 94%);
  border-color: var(--app-surface-200);
  border-style: solid;
  border-width: 0 0 1px;
  transition:
    background 0.2s,
    color 0.2s,
    border-color 0.2s,
    outline-color 0.2s,
    box-shadow 0.2s;
}

.base-datatable-column-header-content {
  display: flex;
  gap: 0.5rem;
  align-items: center;
}

.base-datatable-tbody > tr {
  color: var(--app-surface-700);
  outline-color: transparent;
  background: var(--app-surface-0);
  transition:
    background 0.2s,
    color 0.2s,
    border-color 0.2s,
    outline-color 0.2s,
    box-shadow 0.2s;
}

.base-datatable-tbody > tr > td {
  padding: 0.75rem 1rem;
  text-align: start;
  border-color: var(--app-surface-200);
  border-style: solid;
  border-width: 0 0 1px;
}

.base-datatable-sortable-column {
  cursor: pointer;
  user-select: none;
  outline-color: transparent;
}

.base-datatable-sort-icon {
  width: 0.875rem;
  height: 0.875rem;
  font-size: 0.875rem;
  color: var(--app-surface-500);
  transition: color 0.2s;
}

.base-datatable-sortable-column:not(.base-datatable-column-sorted):hover {
  color: var(--app-surface-800);
  background: var(--app-surface-100);
}

.base-datatable-sortable-column:not(.base-datatable-column-sorted):hover .base-datatable-sort-icon {
  color: var(--app-surface-600);
}

.base-datatable-column-sorted {
  color: var(--app-primary-700);
}

.base-datatable-column-sorted .base-datatable-sort-icon {
  color: var(--app-primary-700);
}

.base-datatable-sortable-column:focus-visible {
  outline: 0 none transparent;
  outline-offset: 0;
  box-shadow: inset 0 0 0 0.2rem var(--app-primary-200);
}

@media (max-width: 560px) {
  .base-datatable-header-cell,
  .base-datatable-tbody > tr > td {
    padding-inline: 0.5rem;
  }
}
</style>
