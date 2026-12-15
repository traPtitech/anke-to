<script lang="ts" setup generic="T">
const props = defineProps<{
  options: readonly { label: string; value: T }[];
}>();

// どれか 1 つは必ず選ばれている。選択中のボタンをもう一度押しても外さない
const model = defineModel<T>({ required: true });
</script>

<template>
  <div class="base-selectbutton" role="group">
    <button
      v-for="option in props.options"
      :key="String(option.value)"
      type="button"
      :class="['base-togglebutton', { 'base-togglebutton-checked': option.value === model }]"
      :aria-pressed="option.value === model"
      @click="model = option.value"
    >
      <span class="base-togglebutton-content">
        <span class="base-togglebutton-label">{{ option.label }}</span>
      </span>
    </button>
  </div>
</template>

<style>
.base-selectbutton {
  display: inline-flex;
  vertical-align: bottom;
  user-select: none;
  outline-color: transparent;
  border-radius: 6px;
}

.base-togglebutton {
  position: relative;
  display: inline-flex;
  padding: 0;
  overflow: hidden;
  font-family: inherit;
  font-size: 1rem;
  font-weight: 500;
  font-feature-settings: inherit;
  color: var(--app-surface-700);
  cursor: pointer;
  user-select: none;
  outline-color: transparent;
  background: var(--app-surface-100);
  border: none;
  border-radius: 0;
  transition:
    background 0.2s,
    color 0.2s,
    border-color 0.2s,
    outline-color 0.2s,
    box-shadow 0.2s;
}

.base-togglebutton:first-child {
  border-start-start-radius: 6px;
  border-end-start-radius: 6px;
}

.base-togglebutton:last-child {
  border-start-end-radius: 6px;
  border-end-end-radius: 6px;
}

.base-togglebutton.base-togglebutton-checked {
  color: var(--app-primary-700);
  background: var(--app-primary-50);
}

.base-togglebutton:focus-visible {
  position: relative;
  z-index: 1;
  outline: 0 none transparent;
  outline-offset: 0;
  box-shadow: 0 0 0 0.2rem var(--app-primary-200);
}

.base-togglebutton-content {
  display: inline-flex;
  flex: 1 1 auto;
  gap: 0.5rem;
  align-items: center;
  justify-content: center;
  padding: 8px 16px;
  background: none;
  border-radius: 0;
  transition:
    background 0.2s,
    color 0.2s,
    border-color 0.2s,
    outline-color 0.2s,
    box-shadow 0.2s;
}

.base-togglebutton-checked .base-togglebutton-content {
  color: var(--app-primary-500);
  background-color: color-mix(in srgb, var(--app-primary-500) 15%, white);
  border-radius: var(--app-radius-md);
  box-shadow: none;
}

.base-togglebutton-label {
  position: relative;
  transition: none;
}
</style>
