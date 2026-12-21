<script lang="ts" setup generic="T">
const props = defineProps<{
  value: T;
  inputId?: string;
  name?: string;
  required?: boolean;
  disabled?: boolean;
  invalid?: boolean;
}>();

const model = defineModel<T | null | undefined>();
const checked = computed(() => model.value === props.value);
</script>

<template>
  <div
    :class="[
      'base-radiobutton',
      { 'base-radiobutton-checked': checked, 'base-disabled': props.disabled, 'base-invalid': props.invalid },
    ]"
  >
    <input
      :id="props.inputId"
      type="radio"
      class="base-radiobutton-input"
      :checked="checked"
      :value="typeof props.value === 'string' ? props.value : undefined"
      :name="props.name"
      :required="props.required"
      :disabled="props.disabled"
      :aria-invalid="props.invalid ? 'true' : undefined"
      @change="model = props.value"
    />
    <div class="base-radiobutton-box">
      <div class="base-radiobutton-icon" />
    </div>
  </div>
</template>

<style>
.base-radiobutton {
  position: relative;
  display: inline-flex;
  width: 1.5rem;
  height: 1.5rem;
  vertical-align: bottom;
  user-select: none;
}

.base-radiobutton-input {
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
  border: 1px solid transparent;
  border-radius: 50%;
  opacity: 0;
}

.base-radiobutton-box {
  position: relative;
  display: flex;
  align-items: center;
  justify-content: center;
  width: 1.5rem;
  height: 1.5rem;
  outline-color: transparent;
  background: var(--app-surface-0);
  border: 1px solid var(--app-surface-300);
  border-radius: 50%;
  box-shadow: none;
  transition:
    background 0.2s,
    color 0.2s,
    border-color 0.2s,
    box-shadow 0.2s,
    outline-color 0.2s;
}

.base-radiobutton-icon {
  width: 14px;
  height: 14px;
  font-size: 1rem;
  background: transparent;
  border-radius: 50%;
  transform: translateZ(0) scale(0.1);
  backface-visibility: hidden;
  transition-duration: 0.2s;
}

.base-radiobutton:not(.base-disabled):has(.base-radiobutton-input:hover) .base-radiobutton-box {
  border-color: var(--app-primary-500);
}

.base-radiobutton-checked .base-radiobutton-box {
  background: var(--app-primary-500);
  border-color: var(--app-primary-500);
}

.base-radiobutton-checked .base-radiobutton-box .base-radiobutton-icon {
  visibility: visible;
  background: var(--app-surface-0);
  transform: translateZ(0) scale(1, 1);
}

.base-radiobutton-checked:not(.base-disabled):has(.base-radiobutton-input:hover) .base-radiobutton-box {
  background: var(--app-primary-600);
  border-color: var(--app-primary-600);
}

.base-radiobutton:not(.base-disabled):has(.base-radiobutton-input:focus-visible) .base-radiobutton-box {
  outline: 0 none transparent;
  outline-offset: 0;
  border-color: var(--app-primary-500);
  box-shadow: 0 0 0 0.2rem var(--app-primary-200);
}

.base-radiobutton.base-invalid > .base-radiobutton-box {
  border-color: var(--app-red-400);
}

.base-radiobutton.base-disabled .base-radiobutton-box {
  background: var(--app-surface-200);
  border-color: var(--app-surface-300);
}

.base-radiobutton-checked.base-disabled .base-radiobutton-box .base-radiobutton-icon {
  background: var(--app-surface-500);
}

.base-radiobutton.base-disabled,
.base-radiobutton.base-disabled * {
  pointer-events: none;
  cursor: default;
  user-select: none;
}
</style>
