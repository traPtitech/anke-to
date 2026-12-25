<script setup lang="ts">
import BasePaginator from '~/components/ui/base/base-paginator.vue';
const props = withDefaults(
  defineProps<{
    cardCount?: number;
  }>(),
  { cardCount: 6 },
);
</script>

<template>
  <div class="explorer-loading-skeleton" aria-hidden="true">
    <BasePaginator :page="0" :rows="1" :total-records="1" :tabindex="-1" />

    <div class="skeleton-card-list">
      <article v-for="index in props.cardCount" :key="`skeleton-${index}`" class="skeleton-card">
        <div class="skeleton-line skeleton-badge" />
        <div class="skeleton-line skeleton-title" />
        <div class="skeleton-line skeleton-desc" />
        <div class="skeleton-line skeleton-due" />
      </article>
    </div>

    <BasePaginator :page="0" :rows="1" :total-records="1" :tabindex="-1" />
  </div>
</template>

<style scoped>
.paginator-placeholder {
  height: 4rem;
  background-color: var(--app-surface-0);
  border: 1px solid var(--app-surface-300);
  border-radius: var(--app-radius-md);
}

.skeleton-card-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.skeleton-card {
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding: 14px;
  background-color: var(--app-surface-0);
  border: 1px solid var(--app-surface-300);
  border-radius: var(--app-radius-md);
}

.skeleton-line {
  background-color: var(--app-surface-200);
  border-radius: 999px;
}

.skeleton-badge {
  width: 74px;
  height: 22px;
}

.skeleton-title {
  width: min(68%, 540px);
  height: 24px;
}

.skeleton-desc {
  width: 100%;
  height: 16px;
}

.skeleton-due {
  width: 180px;
  height: 16px;
}
</style>
