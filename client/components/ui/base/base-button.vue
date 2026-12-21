<script lang="ts" setup>
const props = withDefaults(
  defineProps<{
    severity?: 'primary' | 'secondary' | 'warn' | 'danger';
    outlined?: boolean;
    text?: boolean;
    rounded?: boolean;
    iconOnly?: boolean;
    size?: 'small';
    type?: 'button' | 'submit' | 'reset';
    disabled?: boolean;
  }>(),
  { severity: undefined, size: undefined, type: 'button' },
);
</script>

<template>
  <button
    :type="props.type"
    :disabled="props.disabled"
    :class="[
      'base-button',
      props.severity && `base-button-${props.severity}`,
      {
        'base-button-outlined': props.outlined,
        'base-button-text': props.text,
        'base-button-rounded': props.rounded,
        'base-button-icon-only': props.iconOnly,
        'base-button-sm': props.size === 'small',
        'base-disabled': props.disabled,
      },
    ]"
  >
    <slot />
  </button>
</template>

<style>
.base-button {
  position: relative;
  display: inline-flex;
  gap: 0.5rem;
  align-items: center;
  justify-content: center;
  padding: 0.625rem 1rem;
  overflow: hidden;
  font-family: inherit;
  font-size: 1rem;
  font-feature-settings: inherit;
  color: var(--app-surface-0);
  cursor: pointer;
  user-select: none;
  outline-color: transparent;
  background: var(--app-primary-500);
  border: 1px solid var(--app-primary-500);
  border-radius: 6px;
  transition:
    background 0.2s,
    color 0.2s,
    border-color 0.2s,
    outline-color 0.2s,
    box-shadow 0.2s;
}

.base-button:disabled {
  cursor: default;
  opacity: var(--app-disabled-opacity);
}

.base-button.base-disabled {
  pointer-events: none;
  user-select: none;
}

.base-button-icon-only {
  gap: 0;
  width: 2.75rem;
  padding-inline: 0;
}

.base-button-icon-only.base-button-rounded {
  height: 2.75rem;
  border-radius: 50%;
}

.base-button-sm {
  padding: 0.5rem 0.625rem;
  font-size: 0.875rem;
}

.base-button-sm.base-button-icon-only {
  width: 2.25rem;
}

.base-button:not(:disabled):hover {
  color: var(--app-surface-0);
  background: var(--app-primary-600);
  border: 1px solid var(--app-primary-600);
}

.base-button:not(:disabled):active {
  color: var(--app-surface-0);
  background: var(--app-primary-700);
  border: 1px solid var(--app-primary-700);
}

.base-button:focus-visible {
  outline: 0 none transparent;
  outline-offset: 0;
  box-shadow: 0 0 0 0.2rem var(--app-primary-200);
}

.base-button-rounded {
  border-radius: 2rem;
}

.base-button-secondary {
  color: var(--app-surface-600);
  background: var(--app-surface-100);
  border: 1px solid var(--app-surface-100);
}

.base-button-secondary:not(:disabled):hover {
  color: var(--app-surface-700);
  background: var(--app-surface-200);
  border: 1px solid var(--app-surface-200);
}

.base-button-secondary:not(:disabled):active {
  color: var(--app-surface-800);
  background: var(--app-surface-300);
  border: 1px solid var(--app-surface-300);
}

.base-button-secondary:focus-visible {
  outline-color: transparent;
  box-shadow: 0 0 0 0.2rem var(--app-surface-200);
}

.base-button-warn {
  color: var(--app-surface-0);
  background: var(--app-orange-500);
  border: 1px solid var(--app-orange-500);
}

.base-button-warn:not(:disabled):hover {
  color: var(--app-surface-0);
  background: var(--app-orange-600);
  border: 1px solid var(--app-orange-600);
}

.base-button-warn:not(:disabled):active {
  color: var(--app-surface-0);
  background: var(--app-orange-700);
  border: 1px solid var(--app-orange-700);
}

.base-button-warn:focus-visible {
  outline-color: transparent;
  box-shadow: 0 0 0 0.2rem var(--app-orange-200);
}

.base-button-danger {
  color: var(--app-surface-0);
  background: var(--app-red-500);
  border: 1px solid var(--app-red-500);
}

.base-button-danger:not(:disabled):hover {
  color: var(--app-surface-0);
  background: var(--app-red-600);
  border: 1px solid var(--app-red-600);
}

.base-button-danger:not(:disabled):active {
  color: var(--app-surface-0);
  background: var(--app-red-700);
  border: 1px solid var(--app-red-700);
}

.base-button-danger:focus-visible {
  outline-color: transparent;
  box-shadow: 0 0 0 0.2rem var(--app-red-200);
}

.base-button-outlined {
  color: var(--app-primary-500);
  background: transparent;
  border-color: var(--app-primary-200);
}

.base-button-outlined:not(:disabled):hover {
  color: var(--app-primary-500);
  background: var(--app-primary-50);
  border-color: var(--app-primary-200);
}

.base-button-outlined:not(:disabled):active {
  color: var(--app-primary-500);
  background: var(--app-primary-100);
  border-color: var(--app-primary-200);
}

.base-button-outlined.base-button-secondary {
  color: var(--app-surface-500);
  border-color: var(--app-surface-200);
}

.base-button-outlined.base-button-secondary:not(:disabled):hover {
  color: var(--app-surface-500);
  background: var(--app-surface-50);
  border-color: var(--app-surface-200);
}

.base-button-outlined.base-button-secondary:not(:disabled):active {
  color: var(--app-surface-500);
  background: var(--app-surface-100);
  border-color: var(--app-surface-200);
}

.base-button-outlined.base-button-warn {
  color: var(--app-orange-500);
  border-color: var(--app-orange-200);
}

.base-button-outlined.base-button-warn:not(:disabled):hover {
  color: var(--app-orange-500);
  background: var(--app-orange-50);
  border-color: var(--app-orange-200);
}

.base-button-outlined.base-button-warn:not(:disabled):active {
  color: var(--app-orange-500);
  background: var(--app-orange-100);
  border-color: var(--app-orange-200);
}

.base-button-outlined.base-button-danger {
  color: var(--app-red-500);
  border-color: var(--app-red-200);
}

.base-button-outlined.base-button-danger:not(:disabled):hover {
  color: var(--app-red-500);
  background: var(--app-red-50);
  border-color: var(--app-red-200);
}

.base-button-outlined.base-button-danger:not(:disabled):active {
  color: var(--app-red-500);
  background: var(--app-red-100);
  border-color: var(--app-red-200);
}

.base-button-text {
  color: var(--app-primary-500);
  background: transparent;
  border-color: transparent;
}

.base-button-text:not(:disabled):hover {
  color: var(--app-primary-500);
  background: var(--app-primary-50);
  border-color: transparent;
}

.base-button-text:not(:disabled):active {
  color: var(--app-primary-500);
  background: var(--app-primary-100);
  border-color: transparent;
}

.base-button-text.base-button-secondary {
  color: var(--app-surface-600);
  background: transparent;
  border-color: transparent;
}

.base-button-text.base-button-secondary:not(:disabled):hover {
  color: var(--app-surface-600);
  background: var(--app-surface-100);
  border-color: transparent;
}

.base-button-text.base-button-secondary:not(:disabled):active {
  color: var(--app-surface-600);
  background: var(--app-surface-200);
  border-color: transparent;
}
</style>
