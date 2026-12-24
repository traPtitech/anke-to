<script setup lang="ts">
const props = withDefaults(
  defineProps<{
    highlighted?: boolean;
    tone?: 'neutral' | 'primary';
    size?: 'sm' | 'md';
  }>(),
  {
    highlighted: false,
    tone: 'neutral',
    size: 'sm',
  },
);
</script>

<template>
  <span
    class="ui-chip"
    :class="[`ui-chip--${props.tone}`, `ui-chip--${props.size}`, { 'ui-chip--highlighted': props.highlighted }]"
  >
    <slot />
  </span>
</template>

<style scoped>
.ui-chip {
  display: inline-flex;
  gap: 4px;
  align-items: center;
  font-weight: 500;
  line-height: 1.4;
  white-space: nowrap;
  border: 1px solid transparent;
  border-radius: 999px;
}

.ui-chip--sm {
  padding: 3px 10px 3px 6px;
  font-size: 13px;
}

.ui-chip--md {
  padding: 6px 12px 6px 8px;
  font-size: 14px;
}

.ui-chip--neutral {
  color: var(--app-text);
  background-color: var(--app-surface-100);
}

.ui-chip--primary,
.ui-chip--highlighted {
  color: var(--app-primary-700);
  background-color: var(--app-primary-50);
  border-color: var(--app-primary-200);
}
</style>
