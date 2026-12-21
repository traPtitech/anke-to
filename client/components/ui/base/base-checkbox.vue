<script lang="ts" setup generic="T">
import BaseIcon from './base-icon.vue';
import { iconCheck } from './icons';

// binary のときは真偽値、そうでなければ value を出し入れする配列を v-model で受け取る
const props = defineProps<{
  value?: T;
  binary?: boolean;
  inputId?: string;
  name?: string;
  required?: boolean;
  disabled?: boolean;
  invalid?: boolean;
  tabindex?: number;
  ariaLabel?: string;
}>();

const model = defineModel<boolean | T[] | null | undefined>();

const checked = computed(() => {
  if (props.binary) return model.value === true;
  return Array.isArray(model.value) && props.value !== undefined && model.value.includes(props.value);
});

// PrimeVue と同じく、change では今の状態を反転させる (input の checked は見ない)
const handleChange = () => {
  const nextChecked = !checked.value;
  if (props.binary) {
    model.value = nextChecked;
    return;
  }
  const value = props.value;
  if (value === undefined) return;
  const current = Array.isArray(model.value) ? model.value : [];
  model.value = nextChecked ? [...current, value] : current.filter((item) => item !== value);
};
</script>

<template>
  <div
    :class="[
      'base-checkbox',
      { 'base-checkbox-checked': checked, 'base-disabled': props.disabled, 'base-invalid': props.invalid },
    ]"
  >
    <input
      :id="props.inputId"
      type="checkbox"
      class="base-checkbox-input"
      :checked="checked"
      :value="typeof props.value === 'string' ? props.value : undefined"
      :name="props.name"
      :required="props.required"
      :disabled="props.disabled"
      :tabindex="props.tabindex"
      :aria-label="props.ariaLabel"
      :aria-invalid="props.invalid ? 'true' : undefined"
      @change="handleChange"
    />
    <div class="base-checkbox-box">
      <BaseIcon v-if="checked" :icon="iconCheck" class="base-checkbox-icon" />
    </div>
  </div>
</template>

<style>
.base-checkbox {
  position: relative;
  display: inline-flex;
  width: 1.5rem;
  height: 1.5rem;
  vertical-align: bottom;
  user-select: none;
}

.base-checkbox-input {
  position: absolute;
  inset-block-start: 0;
  inset-inline-start: 0;
  z-index: 1;
  width: 100%;
  height: 100%;
  padding: 0;
  margin: 0;
  appearance: none;
  cursor: pointer;
  outline: 0 none;
  border: 1px solid transparent;
  border-radius: 4px;
  opacity: 0;
}

.base-checkbox-box {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 1.5rem;
  height: 1.5rem;
  outline-color: transparent;
  background: var(--app-surface-0);
  border: 1px solid var(--app-surface-300);
  border-radius: 4px;
  box-shadow: none;
  transition:
    background 0.2s,
    color 0.2s,
    border-color 0.2s,
    box-shadow 0.2s,
    outline-color 0.2s;
}

.base-checkbox-icon {
  width: 1rem;
  height: 1rem;
  font-size: 1rem;
  color: var(--app-surface-700);
  transition-duration: 0.2s;
}

.base-checkbox:not(.base-disabled):has(.base-checkbox-input:hover) .base-checkbox-box {
  border-color: var(--app-primary-500);
}

.base-checkbox-checked .base-checkbox-box {
  background: var(--app-primary-500);
  border-color: var(--app-primary-500);
}

.base-checkbox-checked .base-checkbox-icon {
  color: var(--app-surface-0);
}

.base-checkbox-checked:not(.base-disabled):has(.base-checkbox-input:hover) .base-checkbox-box {
  background: var(--app-primary-600);
  border-color: var(--app-primary-600);
}

.base-checkbox:not(.base-disabled):has(.base-checkbox-input:focus-visible) .base-checkbox-box {
  outline: 0 none transparent;
  outline-offset: 0;
  border-color: var(--app-primary-500);
  box-shadow: 0 0 0 0.2rem var(--app-primary-200);
}

.base-checkbox.base-invalid > .base-checkbox-box {
  border-color: var(--app-red-400);
}

.base-checkbox.base-disabled .base-checkbox-box {
  background: var(--app-surface-200);
  border-color: var(--app-surface-300);
}

.base-checkbox.base-disabled .base-checkbox-box .base-checkbox-icon {
  color: var(--app-surface-500);
}

.base-checkbox.base-disabled,
.base-checkbox.base-disabled * {
  pointer-events: none;
  cursor: default;
  user-select: none;
}
</style>
