<script lang="ts" setup>
import BaseButton from '~/components/ui/base/base-button.vue';
const props = defineProps<{
  variant: 'primary' | 'secondary';
  icon: string;
  disabled?: boolean;
  loading?: boolean;
  title?: string;
}>();
</script>

<template>
  <BaseButton
    :severity="variant"
    :disabled="props.disabled || props.loading"
    :title="props.title"
    class="icon-button"
    :aria-busy="props.loading ? 'true' : undefined"
  >
    <Icon :name="props.loading ? 'mdi:loading' : props.icon" size="24px" :class="{ 'loading-icon': props.loading }" />
    <slot />
  </BaseButton>
</template>

<style scoped>
.icon-button {
  display: inline-flex;
  gap: 8px;
  align-items: center;
  font-weight: bold;
}

.loading-icon {
  animation: icon-button-spin 0.8s linear infinite;
}

@keyframes icon-button-spin {
  from {
    transform: rotate(0deg);
  }

  to {
    transform: rotate(360deg);
  }
}
</style>
