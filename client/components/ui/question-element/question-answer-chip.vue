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

<style scoped>
.answer-chip {
  display: inline-flex;
  gap: 4px;
  align-items: center;
  min-width: 0;
  max-width: 100%;
  padding: 4px 12px;
  font-size: 13px;
  font-weight: 500;
  color: var(--app-primary-700);
  overflow-wrap: anywhere;
  background-color: var(--app-primary-50);
  border: 1px solid var(--app-primary-200);
  border-radius: 999px;
  transition: all 0.2s ease;
}

.answer-chip-unselected {
  color: var(--app-text-muted);
  background-color: transparent;
  border: 1px dashed var(--app-surface-300);
}
</style>
