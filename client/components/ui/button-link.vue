<script setup lang="ts">
import type { RouteLocationRaw } from 'vue-router';

defineOptions({ inheritAttrs: false });

const props = withDefaults(
  defineProps<{
    to: RouteLocationRaw;
    variant?: 'primary' | 'secondary' | 'ghost';
    size?: 'md' | 'sm';
    disabled?: boolean;
    title?: string;
  }>(),
  {
    variant: 'secondary',
    size: 'md',
    disabled: false,
  },
);

const handleClick = (event: MouseEvent) => {
  if (!props.disabled) {
    return;
  }

  event.preventDefault();
  event.stopPropagation();
};
</script>

<template>
  <NuxtLink
    v-bind="$attrs"
    :to="props.to"
    :title="props.title"
    :class="['button-link-anchor', `button-link-${props.variant}`, `button-link-${props.size}`, $attrs.class]"
    :aria-disabled="props.disabled ? 'true' : undefined"
    :tabindex="props.disabled ? -1 : undefined"
    @click="handleClick"
  >
    <slot />
  </NuxtLink>
</template>

<style scoped>
.button-link-anchor {
  display: inline-flex;
  gap: 6px;
  align-items: center;
  justify-content: center;
  min-height: 40px;
  padding: 0.625rem 1rem;
  font-weight: 600;
  line-height: 1;
  text-decoration: none;
  border: 1px solid transparent;
  border-radius: var(--app-radius-md);
  transition:
    background-color 0.18s ease,
    border-color 0.18s ease,
    color 0.18s ease,
    box-shadow 0.18s ease;
}

.button-link-primary {
  color: white;
  background-color: var(--app-primary-500);
  border-color: var(--app-primary-500);
}

.button-link-primary:hover {
  background-color: var(--app-primary-600);
  border-color: var(--app-primary-600);
}

.button-link-secondary {
  color: var(--app-secondary-text);
  background-color: transparent;
  border-color: var(--app-secondary-border);
}

.button-link-secondary:hover {
  background-color: var(--app-surface-100);
  border-color: var(--app-secondary-border-hover);
}

.button-link-ghost {
  color: var(--app-primary-600);
}

.button-link-ghost:hover {
  background-color: color-mix(in srgb, var(--app-primary-500) 8%, white);
}

.button-link-sm {
  min-height: 32px;
  padding: 0.5rem 0.75rem;
  font-size: 0.875rem;
}

.button-link-anchor:focus-visible {
  outline: none;
  box-shadow: 0 0 0 3px color-mix(in srgb, var(--app-primary-500) 24%, white);
}

.button-link-anchor[aria-disabled='true'] {
  pointer-events: none;
  cursor: not-allowed;
  opacity: var(--app-disabled-opacity);
}

.button-link-block {
  justify-content: center;
  width: 100%;
}
</style>
