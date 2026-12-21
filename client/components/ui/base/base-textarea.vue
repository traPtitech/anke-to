<script lang="ts" setup>
const props = defineProps<{
  invalid?: boolean;
  autoResize?: boolean;
}>();

// autoResize のときは field-sizing: content で入力内容に合わせて高さを広げる
const model = defineModel<string | null | undefined>();
</script>

<template>
  <textarea
    v-model="model"
    :class="['base-textarea', { 'base-textarea-resizable': props.autoResize, 'base-invalid': props.invalid }]"
    :aria-invalid="props.invalid ? 'true' : undefined"
  />
</template>

<style>
.base-textarea {
  padding-block: 0.625rem;
  padding-inline: 0.75rem;
  font-family: inherit;
  font-size: 1rem;
  font-feature-settings: inherit;
  color: var(--app-surface-700);
  appearance: none;
  outline-color: transparent;
  background: var(--app-surface-0);
  border: 1px solid var(--app-surface-300);
  border-radius: 6px;
  box-shadow: none;
  transition:
    background 0.2s,
    color 0.2s,
    border-color 0.2s,
    outline-color 0.2s,
    box-shadow 0.2s;
}

.base-textarea:enabled:hover {
  border-color: var(--app-primary-500);
}

.base-textarea:enabled:focus {
  outline: 0 none transparent;
  outline-offset: 0;
  border-color: var(--app-primary-500);
  box-shadow: 0 0 0 0.2rem var(--app-primary-200);
}

.base-textarea.base-invalid {
  border-color: var(--app-red-400);
}

.base-textarea:disabled {
  color: var(--app-surface-500);
  background: var(--app-surface-200);
  opacity: 1;
}

.base-textarea::placeholder {
  color: var(--app-surface-500);
}

.base-textarea.base-invalid::placeholder {
  color: var(--app-red-600);
}

.base-textarea-resizable {
  /* 空でも 2 行分の高さは取る (padding と枠の分を足す) */
  min-block-size: calc(2lh + 1.25rem + 2px);
  overflow: hidden;
  field-sizing: content;
  resize: none;
}
</style>
