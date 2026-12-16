<script lang="ts" setup>
import BaseIcon from './base-icon.vue';
import { iconAngleDoubleLeft, iconAngleDoubleRight, iconAngleLeft, iconAngleRight } from './icons';

// layout="pages" はページ番号を並べ、layout="report" は「{currentPage} / {totalPages}」の文言だけを出す
const props = withDefaults(
  defineProps<{
    page: number;
    rows: number;
    totalRecords: number;
    layout?: 'pages' | 'report';
    reportTemplate?: string;
    pageLinkSize?: number;
    tabindex?: number;
  }>(),
  { layout: 'pages', reportTemplate: '{currentPage} / {totalPages}', pageLinkSize: 5, tabindex: undefined },
);

const emit = defineEmits<{ page: [page: number] }>();

const pageCount = computed(() => Math.ceil(props.totalRecords / props.rows));
const isFirstPage = computed(() => props.page === 0);
const isLastPage = computed(() => props.page === pageCount.value - 1 || pageCount.value === 0);

const pageLinks = computed(() => {
  const visiblePages = Math.min(props.pageLinkSize, pageCount.value);
  let start = Math.max(0, Math.ceil(props.page - visiblePages / 2));
  const end = Math.min(pageCount.value - 1, start + visiblePages - 1);
  start = Math.max(0, start - (props.pageLinkSize - (end - start + 1)));
  return Array.from({ length: end - start + 1 }, (_, i) => start + i);
});

const report = computed(() =>
  props.reportTemplate
    .replace('{currentPage}', String(pageCount.value > 0 ? props.page + 1 : 0))
    .replace('{totalPages}', String(pageCount.value)),
);

const changePage = (page: number) => {
  if (page < 0 || page >= pageCount.value || page === props.page) return;
  emit('page', page);
};
</script>

<template>
  <nav class="base-paginator" aria-label="ページ送り">
    <div class="base-paginator-content">
      <button
        v-if="props.layout === 'pages'"
        type="button"
        :class="['base-paginator-first', { 'base-disabled': isFirstPage }]"
        :disabled="isFirstPage"
        :tabindex="props.tabindex"
        aria-label="最初のページ"
        @click="changePage(0)"
      >
        <BaseIcon :icon="iconAngleDoubleLeft" />
      </button>
      <button
        type="button"
        :class="['base-paginator-prev', { 'base-disabled': isFirstPage }]"
        :disabled="isFirstPage"
        :tabindex="props.tabindex"
        aria-label="前のページ"
        @click="changePage(props.page - 1)"
      >
        <BaseIcon :icon="iconAngleLeft" />
      </button>
      <span v-if="props.layout === 'pages'" class="base-paginator-pages">
        <button
          v-for="link in pageLinks"
          :key="link"
          type="button"
          :class="['base-paginator-page', { 'base-paginator-page-selected': link === props.page }]"
          :aria-label="`${link + 1}ページ目`"
          :aria-current="link === props.page ? 'page' : undefined"
          :tabindex="props.tabindex"
          @click="changePage(link)"
        >
          {{ link + 1 }}
        </button>
      </span>
      <span v-else class="base-paginator-current">{{ report }}</span>
      <button
        type="button"
        :class="['base-paginator-next', { 'base-disabled': isLastPage }]"
        :disabled="isLastPage"
        :tabindex="props.tabindex"
        aria-label="次のページ"
        @click="changePage(props.page + 1)"
      >
        <BaseIcon :icon="iconAngleRight" />
      </button>
      <button
        v-if="props.layout === 'pages'"
        type="button"
        :class="['base-paginator-last', { 'base-disabled': isLastPage }]"
        :disabled="isLastPage"
        :tabindex="props.tabindex"
        aria-label="最後のページ"
        @click="changePage(pageCount - 1)"
      >
        <BaseIcon :icon="iconAngleDoubleRight" />
      </button>
    </div>
  </nav>
</template>

<style>
.base-paginator {
  display: flex;
  flex-wrap: wrap;
  gap: 0.25rem;
  align-items: center;
  justify-content: center;
  padding: 0.5rem 1rem;
  color: var(--app-surface-700);
  background: var(--app-surface-0);
  border-radius: 6px;
}

.base-paginator-content {
  display: flex;
  flex-wrap: wrap;
  gap: 0.25rem;
  align-items: center;
  justify-content: center;
}

.base-paginator-page,
.base-paginator-next,
.base-paginator-last,
.base-paginator-first,
.base-paginator-prev {
  position: relative;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 2.5rem;
  height: 2.5rem;
  padding: 0;
  margin: 0;
  overflow: hidden;
  line-height: 1;
  color: var(--app-surface-500);
  cursor: pointer;
  user-select: none;
  background: transparent;
  border: 0 none;
  border-radius: 50%;
  transition:
    background 0.2s,
    color 0.2s,
    outline-color 0.2s,
    box-shadow 0.2s;
}

.base-paginator-page:focus-visible,
.base-paginator-next:focus-visible,
.base-paginator-last:focus-visible,
.base-paginator-first:focus-visible,
.base-paginator-prev:focus-visible {
  outline: 0 none transparent;
  outline-offset: 0;
  box-shadow: 0 0 0 0.2rem var(--app-primary-200);
}

.base-paginator-page:not(.base-disabled, .base-paginator-page-selected):hover,
.base-paginator-first:not(.base-disabled):hover,
.base-paginator-prev:not(.base-disabled):hover,
.base-paginator-next:not(.base-disabled):hover,
.base-paginator-last:not(.base-disabled):hover {
  color: var(--app-surface-600);
  background: var(--app-surface-100);
}

.base-paginator-page.base-paginator-page-selected {
  color: var(--app-primary-700);
  background: var(--app-primary-50);
}

.base-paginator .base-disabled {
  pointer-events: none;
  cursor: default;
  user-select: none;
  opacity: var(--app-disabled-opacity);
}

.base-paginator-current {
  color: var(--app-surface-500);
}

.base-paginator-pages {
  display: flex;
  gap: 0.25rem;
  align-items: center;
}

/* 狭い画面でもページ送りを1行に収める */
@media (max-width: 560px) {
  .base-paginator {
    padding-inline: 0;
  }

  .base-paginator-page,
  .base-paginator-next,
  .base-paginator-last,
  .base-paginator-first,
  .base-paginator-prev {
    min-width: 2.25rem;
  }
}

/* 5つのページ番号と前後・先頭末尾ボタンを並べても、スクロールバー分を引いた幅に収める */
@media (max-width: 420px) {
  .base-paginator-content,
  .base-paginator-pages {
    gap: 0.125rem;
  }

  .base-paginator-page,
  .base-paginator-next,
  .base-paginator-last,
  .base-paginator-first,
  .base-paginator-prev {
    min-width: 2rem;
  }
}

@media (max-width: 342px) {
  .base-paginator-page,
  .base-paginator-next,
  .base-paginator-last,
  .base-paginator-first,
  .base-paginator-prev {
    min-width: 1.75rem;
  }
}

@media (max-width: 306px) {
  .base-paginator-page,
  .base-paginator-next,
  .base-paginator-last,
  .base-paginator-first,
  .base-paginator-prev {
    min-width: 1.5rem;
  }
}
</style>
