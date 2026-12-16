<script setup lang="ts">
const props = withDefaults(
  defineProps<{
    selected?: boolean;
    showCheck?: boolean;
  }>(),
  {
    selected: true,
    showCheck: true,
  },
);
</script>

<template>
  <span class="answer-chip" :class="{ 'answer-chip-unselected': !props.selected }">
    <Icon v-if="props.selected && props.showCheck" name="mdi:check-circle" size="14px" />
    <slot />
  </span>
</template>

<style lang="scss" scoped>
.answer-chip {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  max-width: 100%;
  min-width: 0;
  padding: 4px 12px;
  border-radius: 999px;
  font-size: 13px;
  font-weight: 500;
  background-color: var(--app-primary-50);
  color: var(--app-primary-700);
  overflow-wrap: anywhere;
  border: 1px solid var(--app-primary-200);
  transition: all 0.2s ease;
}

.answer-chip-unselected {
  background-color: transparent;
  color: var(--app-text-muted);
  border: 1px dashed var(--app-surface-300);
}
</style>
