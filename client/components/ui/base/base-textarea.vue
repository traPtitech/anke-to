<script lang="ts" setup>
const props = defineProps<{
  invalid?: boolean;
  autoResize?: boolean;
}>();

const model = defineModel<string | null | undefined>();
const el = useTemplateRef<HTMLTextAreaElement>('el');

// 入力内容に合わせて高さを広げる。幅が変わって折り返しが変わったときも追従する
const resize = () => {
  const textarea = el.value;
  if (!props.autoResize || !textarea || !textarea.offsetParent) return;
  textarea.style.height = 'auto';
  textarea.style.height = `${textarea.scrollHeight}px`;
};

let observer: ResizeObserver | undefined;
let lastWidth = 0;
onMounted(() => {
  resize();
  if (!props.autoResize || typeof ResizeObserver === 'undefined' || !el.value) return;
  observer = new ResizeObserver(([entry]) => {
    const width = entry?.contentRect.width ?? 0;
    if (width === lastWidth) return;
    lastWidth = width;
    resize();
  });
  observer.observe(el.value);
});
onBeforeUnmount(() => observer?.disconnect());
watch(model, () => nextTick(resize));
</script>

<template>
  <textarea
    ref="el"
    v-model="model"
    :class="['base-textarea', { 'base-textarea-resizable': props.autoResize, 'base-invalid': props.invalid }]"
    :aria-invalid="props.invalid ? 'true' : undefined"
    @input="resize"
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
  overflow: hidden;
  resize: none;
}
</style>
