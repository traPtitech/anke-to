<script setup lang="ts">
import BaseProgressSpinner from '~/components/ui/base/base-progress-spinner.vue';
const props = withDefaults(
  defineProps<{
    variant?: 'questionnaire' | 'response';
  }>(),
  {
    variant: 'questionnaire',
  },
);

const loadingText = computed(() => {
  if (props.variant === 'response') {
    return '回答を読み込み中...';
  }

  return 'アンケートを読み込み中...';
});
</script>

<template>
  <div class="detail-loading-indicator" :class="props.variant" role="status" aria-live="polite">
    <BaseProgressSpinner class="detail-loading-spinner" :stroke-width="4" animation-duration="0.8s" />
    <p class="loading-text">{{ loadingText }}</p>
  </div>
</template>

<style scoped>
.detail-loading-indicator {
  display: flex;
  flex-direction: column;
  gap: 16px;
  align-items: center;
  justify-content: center;
  width: 100%;
  min-height: 260px;
  padding: 36px 20px;
  margin: 0 auto;
  background-color: var(--app-surface-0);
  border: 1px solid var(--app-surface-200);
  border-radius: 6px;
}

.detail-loading-indicator.questionnaire {
  max-width: 1080px;
}

.detail-loading-indicator.response {
  max-width: 800px;
}

.detail-loading-spinner {
  width: 44px;
  height: 44px;
}

.detail-loading-spinner :deep(.base-progressspinner-circle) {
  stroke: var(--app-primary-500);
}

.loading-text {
  margin: 0;
  font-size: 14px;
  font-weight: 500;
  color: inherit;
}

@media screen and (max-width: 560px) {
  .detail-loading-indicator {
    min-height: 220px;
    padding: 28px 14px;
  }
}
</style>
