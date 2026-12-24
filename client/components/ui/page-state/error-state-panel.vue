<script setup lang="ts">
import BaseButton from '~/components/ui/base/base-button.vue';
const props = withDefaults(
  defineProps<{
    title: string;
    message?: string;
    retryLabel?: string;
    showRetry?: boolean;
    iconName?: string;
  }>(),
  {
    message: '',
    retryLabel: '再読み込み',
    showRetry: false,
    iconName: 'mdi:alert-circle-outline',
  },
);

defineEmits<{
  retry: [];
}>();
</script>

<template>
  <div class="error-state-panel" role="alert">
    <Icon :name="props.iconName" size="72px" class="error-state-icon" />
    <p class="error-state-title">{{ props.title }}</p>
    <p v-if="props.message" class="error-state-message">{{ props.message }}</p>
    <slot name="actions">
      <BaseButton v-if="props.showRetry" class="error-state-retry" severity="secondary" @click="$emit('retry')">
        <Icon name="mdi:refresh" size="18px" />
        <span>{{ props.retryLabel }}</span>
      </BaseButton>
    </slot>
  </div>
</template>

<style scoped>
.error-state-panel {
  display: flex;
  flex-direction: column;
  gap: 12px;
  align-items: center;
  width: 100%;
  max-width: 800px;
  padding: 24px 20px;
  margin: 16px auto;
  color: var(--app-red-900);
  text-align: center;
  background-color: var(--app-surface-0);
  border: 1px solid var(--app-red-200);
  border-radius: 12px;
}

.error-state-icon {
  flex-shrink: 0;
}

.error-state-title {
  margin: 0;
  font-size: 20px;
  font-weight: 700;
  line-height: 1.4;
}

.error-state-message {
  margin: 0;
  line-height: 1.7;
  color: var(--app-text-muted);
}

.error-state-retry {
  display: inline-flex;
  gap: 6px;
  align-items: center;
  width: auto;
}
</style>
