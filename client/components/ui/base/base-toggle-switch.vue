<script lang="ts" setup>
const props = defineProps<{
  inputId?: string;
  disabled?: boolean;
  ariaLabel?: string;
  ariaLabelledby?: string;
}>();

const model = defineModel<boolean>({ default: false });
</script>

<!-- 大きさは --base-toggleswitch-width / -height / -handle-size で変えられる -->
<template>
  <div :class="['base-toggleswitch', { 'base-toggleswitch-checked': model, 'base-disabled': props.disabled }]">
    <input
      :id="props.inputId"
      type="checkbox"
      role="switch"
      class="base-toggleswitch-input"
      :checked="model"
      :disabled="props.disabled"
      :aria-checked="model"
      :aria-label="props.ariaLabel"
      :aria-labelledby="props.ariaLabelledby"
      @change="model = !model"
    />
    <div class="base-toggleswitch-slider">
      <div class="base-toggleswitch-handle" />
    </div>
  </div>
</template>

<style>
.base-toggleswitch {
  --base-toggleswitch-gap: 0.25rem;

  position: relative;
  display: inline-block;
  width: var(--base-toggleswitch-width, 3rem);
  height: var(--base-toggleswitch-height, 1.75rem);
}

.base-toggleswitch-input {
  position: absolute;
  inset-inline-start: 0;
  top: 0;
  z-index: 1;
  width: 100%;
  height: 100%;
  padding: 0;
  margin: 0;
  appearance: none;
  cursor: pointer;
  outline: 0 none;
  border-radius: 30px;
  opacity: 0;
}

.base-toggleswitch-slider {
  width: 100%;
  height: 100%;
  cursor: pointer;
  outline-color: transparent;
  background: var(--app-surface-300);
  border-color: transparent;
  border-style: solid;
  border-width: 1px;
  border-radius: 30px;
  box-shadow: none;
  transition:
    background 0.2s,
    color 0.2s,
    border-color 0.2s,
    outline-color 0.2s,
    box-shadow 0.2s;
}

.base-toggleswitch-handle {
  position: absolute;
  inset-inline-start: var(--base-toggleswitch-gap);
  top: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  width: var(--base-toggleswitch-handle-size, 1.25rem);
  height: var(--base-toggleswitch-handle-size, 1.25rem);
  color: var(--app-surface-500);
  background: var(--app-surface-0);
  border-radius: 50%;
  transform: translateY(-50%);
  transition:
    background 0.2s,
    color 0.2s,
    inset-inline-start 0.2s,
    box-shadow 0.2s;
}

.base-toggleswitch.base-toggleswitch-checked .base-toggleswitch-slider {
  background: var(--app-primary-500);
  border-color: transparent;
}

.base-toggleswitch.base-toggleswitch-checked .base-toggleswitch-handle {
  inset-inline-start: calc(
    var(--base-toggleswitch-width, 3rem) - var(--base-toggleswitch-handle-size, 1.25rem) - var(--base-toggleswitch-gap)
  );
  color: var(--app-primary-500);
  background: var(--app-surface-0);
}

.base-toggleswitch:not(.base-disabled):has(.base-toggleswitch-input:hover) .base-toggleswitch-slider {
  background: var(--app-surface-400);
  border-color: transparent;
}

.base-toggleswitch:not(.base-disabled):has(.base-toggleswitch-input:hover).base-toggleswitch-checked
  .base-toggleswitch-slider {
  background: var(--app-primary-600);
  border-color: transparent;
}

.base-toggleswitch:not(.base-disabled):has(.base-toggleswitch-input:focus-visible) .base-toggleswitch-slider {
  outline: 0 none transparent;
  outline-offset: 0;
  box-shadow: 0 0 0 0.2rem var(--app-primary-200);
}

.base-toggleswitch.base-disabled .base-toggleswitch-slider {
  background: var(--app-surface-200);
}

.base-toggleswitch.base-disabled .base-toggleswitch-handle {
  background: var(--app-surface-500);
}

.base-toggleswitch.base-disabled,
.base-toggleswitch.base-disabled * {
  pointer-events: none;
  cursor: default;
  user-select: none;
}
</style>
