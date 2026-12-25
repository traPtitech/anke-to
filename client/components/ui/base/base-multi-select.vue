<script setup lang="ts">
import BaseIcon from './base-icon.vue';
import { iconCheck, iconChevronDown, iconTimes } from './icons';
import { createOptionFilter, normalizeQuery, type ComboboxOption } from './combobox-options';
import { useAnchoredOverlay } from './use-anchored-overlay';

const props = defineProps<{
  options: readonly ComboboxOption[];
  label: string;
  placeholder?: string;
}>();
defineSlots<{
  leading?(): unknown;
  chip?(props: { label: string }): unknown;
  avatar?(props: { option: ComboboxOption }): unknown;
}>();
const model = defineModel<string[]>({ required: true });
const input = useTemplateRef<HTMLInputElement>('input');
const root = useTemplateRef<HTMLElement>('root');
const panel = useTemplateRef<HTMLElement>('panel');
const list = useTemplateRef<HTMLElement>('list');
const listId = useId();
const statusId = useId();
const open = ref(false);
const text = ref('');
const active = ref(-1);
const query = computed(() => normalizeQuery(text.value));
const filter = computed(() => createOptionFilter(props.options));
const results = computed(() => filter.value(query.value));
const labels = computed(() => new Map(props.options.map(({ value, label }) => [value, label])));
const labelFor = (value: string) => labels.value.get(value) ?? value;
const selected = computed(() => new Set(model.value));
const allSelected = computed(
  () => results.value.length > 0 && results.value.every(({ value }) => selected.value.has(value)),
);

// フォーカスは入力欄に残す。スクロールして描画範囲から外れた候補は読み上げやEnterの対象から外す。
const rowHeight = 52;
const rows = 6;
const scrollTop = ref(0);
const viewportHeight = ref(rowHeight * rows);
const start = computed(() => Math.floor(scrollTop.value / rowHeight));
const visible = computed(() => results.value.slice(start.value, start.value + rows + 1));
const activeOption = computed(() => {
  const top = active.value * rowHeight;
  if (top + rowHeight <= scrollTop.value || top >= scrollTop.value + viewportHeight.value) return;
  return visible.value[active.value - start.value];
});
const updateViewport = () => {
  if (!list.value) return;
  viewportHeight.value = list.value.clientHeight || rowHeight * rows;
  scrollTop.value = list.value.scrollTop;
};
watch(list, (el, _, onCleanup) => {
  if (!el) return;
  const observer = new ResizeObserver(updateViewport);
  observer.observe(el);
  onCleanup(() => observer.disconnect());
});
const optionId = (index: number) => `${listId}-${index}`;

const revealActive = () => {
  const el = list.value;
  if (!el || active.value < 0) return;
  const top = active.value * rowHeight;
  const height = el.clientHeight || rowHeight * rows;
  if (top < el.scrollTop) el.scrollTop = top;
  else if (top + rowHeight > el.scrollTop + height) el.scrollTop = top + rowHeight - height;
  updateViewport();
};

const announcement = ref('');
const close = () => {
  announcement.value = '';
  open.value = false;
  active.value = -1;
  text.value = '';
  scrollTop.value = 0;
};
// ポップオーバーへのTab移動は、呼び出し元の入力欄を起点にブラウザが処理する。
const { anchor } = useAnchoredOverlay(panel, open, { container: root, onClose: close, onShown: revealActive });
const show = () => {
  anchor.value = input.value;
  open.value = true;
  input.value?.focus({ preventScroll: true });
};
const onFocusOut = (event: FocusEvent) => {
  if (event.relatedTarget instanceof Node && !root.value?.contains(event.relatedTarget)) close();
};

// 選択した項目が折り返しても、入力欄を画面内に保つ。
watch(
  [open, () => model.value.length],
  ([shown]) => {
    if (shown) input.value?.scrollIntoView({ block: 'nearest', inline: 'nearest' });
  },
  { flush: 'post' },
);

watch([text, results], () => {
  announcement.value = '';
  active.value = query.value && results.value.length ? 0 : -1;
  scrollTop.value = 0;
  if (list.value) list.value.scrollTop = 0;
});

const status = computed(() => {
  if (open.value && !results.value.length) return `該当する候補がありません。${model.value.length}件選択中`;
  const count = open.value ? `候補${results.value.length}件。` : '';
  return `${announcement.value || count}${model.value.length}件選択中`;
});
const toggle = (value: string) => {
  const remove = selected.value.has(value);
  model.value = remove ? model.value.filter((v) => v !== value) : [...model.value, value];
  announcement.value = `${labelFor(value)}${remove ? 'の選択を解除' : 'を選択'}。`;
  input.value?.focus({ preventScroll: true });
  input.value?.select();
};
const toggleAll = () => {
  const matches = new Set(results.value.map(({ value }) => value));
  const remove = allSelected.value;
  model.value = remove ? model.value.filter((v) => !matches.has(v)) : [...new Set([...model.value, ...matches])];
  announcement.value = `候補${matches.size}件${remove ? 'の選択を解除' : 'を選択'}。`;
};

// 選択済みの項目が多くてもTabは1回。左右キーで取り消す項目を選び、ボタンで明示的に外す。
const focusToken = (index: number) => {
  const buttons = root.value?.querySelectorAll<HTMLButtonElement>('.combo-token');
  (buttons?.[Math.max(0, index)] ?? input.value)?.focus();
};
const onKeydown = (event: KeyboardEvent) => {
  // IMEによっては変換確定のkeydownより前にcompositionendが届く。
  if (event.isComposing || event.keyCode === 229) return;
  const { key } = event;
  if (key === 'Escape' && open.value) {
    event.preventDefault();
    event.stopPropagation();
    close();
    input.value?.focus({ preventScroll: true });
    return;
  }
  if (event.target !== input.value || event.ctrlKey || event.metaKey || event.shiftKey) return;
  if (key === 'ArrowLeft' && !text.value && model.value.length) {
    event.preventDefault();
    focusToken(model.value.length - 1);
    return;
  }
  if (key === 'Enter') {
    event.preventDefault();
    if (!open.value) show();
    else if (activeOption.value) toggle(activeOption.value.value);
    return;
  }
  if (key !== 'ArrowDown' && key !== 'ArrowUp') return;
  event.preventDefault();
  show();
  const last = results.value.length - 1;
  if (last < 0) return;
  if (activeOption.value) {
    const delta = key === 'ArrowDown' ? 1 : -1;
    active.value = Math.max(0, Math.min(last, active.value + delta));
  } else if (key === 'ArrowDown') {
    active.value = Math.min(last, Math.ceil(scrollTop.value / rowHeight));
  } else {
    const bottom = Math.floor((scrollTop.value + viewportHeight.value) / rowHeight);
    active.value = scrollTop.value ? Math.min(last, bottom - 1) : last;
  }
  revealActive();
};
</script>

<template>
  <div ref="root" class="combo" @focusout="onFocusOut" @keydown="onKeydown">
    <div class="combo-field" :class="{ 'is-open': open }" @click="show">
      <span v-if="!model.length && $slots.leading" class="combo-leading" aria-hidden="true">
        <slot name="leading" />
      </span>
      <div class="combo-values">
        <button
          v-for="(value, index) in model"
          :key="value"
          type="button"
          class="combo-token"
          :tabindex="index === model.length - 1 ? 0 : -1"
          @mousedown.prevent
          @click.stop="toggle(value)"
          @keydown.left.prevent="focusToken(index - 1)"
          @keydown.right.prevent="focusToken(index + 1)"
        >
          <slot name="chip" :label="labelFor(value)">
            <span>{{ labelFor(value) }}</span>
            <BaseIcon :icon="iconTimes" />
          </slot>
          <span class="combo-sr-only">の選択を外す</span>
        </button>
        <input
          ref="input"
          v-model="text"
          class="combo-input"
          type="text"
          role="combobox"
          autocomplete="off"
          autocapitalize="none"
          autocorrect="off"
          spellcheck="false"
          :placeholder="props.placeholder"
          :aria-label="props.label"
          aria-autocomplete="list"
          :aria-expanded="open"
          :aria-controls="open ? listId : undefined"
          :aria-activedescendant="open && activeOption ? optionId(active) : undefined"
          :aria-describedby="statusId"
          @input="show"
        />
      </div>
      <button
        type="button"
        class="combo-toggle"
        tabindex="-1"
        :aria-label="`${props.label}の候補を${open ? '閉じる' : '開く'}`"
        :aria-expanded="open"
        :aria-controls="open ? listId : undefined"
        @mousedown.prevent
        @click.stop="open ? close() : show()"
      >
        <BaseIcon :icon="iconChevronDown" />
      </button>
    </div>
    <span :id="statusId" class="combo-sr-only" role="status" aria-atomic="true">{{ status }}</span>

    <div
      v-if="open"
      ref="panel"
      class="combo-panel base-anchored-overlay base-anchored-overlay-scroll"
      popover="manual"
    >
      <div v-if="results.length" class="combo-header">
        <span>{{ query ? '検索結果' : '候補' }} {{ results.length }}件</span>
        <button
          type="button"
          class="combo-bulk"
          :aria-label="allSelected ? 'すべての選択を外す' : 'すべて選択'"
          @click="toggleAll"
        >
          {{ allSelected ? 'すべての選択を外す' : 'すべて選択' }}
        </button>
      </div>
      <div
        :id="listId"
        ref="list"
        class="combo-list"
        role="listbox"
        tabindex="-1"
        :aria-label="props.label"
        aria-multiselectable="true"
        :style="{ maxBlockSize: `${rows * rowHeight}px` }"
        @scroll="updateViewport"
        @mousedown.prevent
      >
        <div role="presentation" :style="{ blockSize: `${results.length * rowHeight}px` }">
          <div
            v-for="(option, offset) in visible"
            :id="optionId(start + offset)"
            :key="option.value"
            role="option"
            class="combo-option"
            :class="{ 'is-active': active === start + offset }"
            :aria-selected="selected.has(option.value)"
            :aria-setsize="results.length"
            :aria-posinset="start + offset + 1"
            :style="{ blockSize: `${rowHeight}px`, transform: `translateY(${start * rowHeight}px)` }"
            @mousemove="active = start + offset"
            @click="toggle(option.value)"
          >
            <slot name="avatar" :option="option" />
            <span class="combo-name">
              <span>{{ option.label }}</span>
              <small v-if="option.displayName">{{ option.displayName }}</small>
            </span>
            <BaseIcon v-if="selected.has(option.value)" class="combo-check" :icon="iconCheck" />
            <Icon
              v-else-if="query && active === start + offset"
              name="mdi:keyboard-return"
              class="combo-enter"
              aria-hidden="true"
            />
          </div>
        </div>
      </div>
      <p v-if="!results.length" class="combo-empty" aria-hidden="true">該当する候補がありません</p>
    </div>
  </div>
</template>

<style scoped>
.combo {
  min-width: 0;
  anchor-scope: --combo-field;
  color: var(--app-text);
}

.combo-field {
  display: flex;
  gap: 0.5rem;
  align-items: center;
  min-width: 0;
  padding-inline-start: 0.5rem;
  anchor-name: --combo-field;
  cursor: text;
  background: var(--app-surface-0);
  border: 1px solid var(--app-surface-300);
  border-radius: var(--app-radius-md);
}

.combo-field:hover {
  border-color: var(--app-surface-500);
}

.combo-field:focus-within {
  border-color: var(--app-primary-500);
  box-shadow: 0 0 0 3px color-mix(in srgb, var(--app-primary-500) 16%, transparent);
}

.combo-leading {
  margin-inline-start: 0.25rem;
}

.combo-leading,
.combo-toggle {
  display: inline-grid;
  flex: none;
  place-items: center;
  color: var(--app-text-muted);
}

.combo-toggle {
  width: 2.75rem;
  height: 2.75rem;
  cursor: pointer;
  border-radius: var(--app-radius-md);
}

.combo-toggle:hover,
.combo-field.is-open .combo-leading {
  color: var(--app-primary-600);
}

.is-open .combo-toggle svg {
  transform: rotate(180deg);
}

.combo-values {
  display: flex;
  flex: 1;
  flex-wrap: wrap;
  gap: 0.25rem;
  align-items: center;
  min-width: 0;
  max-height: 6.75rem;
  padding-block: 0.25rem;
  overflow-y: auto;
}

.combo-input {
  flex: 1 1 8.25rem;
  min-width: 0;
  max-width: 100%;
  min-height: 2.25rem;
  font: inherit;
  font-size: 1rem;
  color: inherit;
  outline: none;
  scroll-margin-block: 0.75rem;
  background: transparent;
  border: 0;
}

.combo-input::placeholder {
  color: var(--app-text-muted);
}

.combo-token {
  display: inline-flex;
  align-items: center;
  max-width: 100%;
  min-height: 1.75rem;
  cursor: pointer;
  border-radius: 999px;
}

.combo button:focus-visible {
  outline: 2px solid var(--app-primary-600);
  outline-offset: -2px;
}

.combo-sr-only {
  position: absolute;
  width: 1px;
  height: 1px;
  overflow: hidden;
  white-space: nowrap;
  clip-path: inset(50%);
}

.combo-panel:popover-open {
  --base-anchored-gap: 5px;

  display: flex;
  flex-direction: column;
  width: anchor-size(width);
  max-width: calc(100dvw - 1rem);
  position-anchor: --combo-field;
  overflow: hidden;
  color: var(--app-text);
  background: var(--app-surface-0);
  border: 1px solid var(--app-surface-300);
  border-radius: var(--app-radius-md);
  box-shadow: 0 6px 20px color-mix(in srgb, var(--app-surface-900) 12%, transparent);
}

.combo-header {
  display: flex;
  flex: none;
  gap: 0.25rem;
  align-items: center;
  justify-content: space-between;
  min-height: 2.625rem;
  padding-inline: 0.875rem 0.375rem;
  font-size: 0.8125rem;
  color: var(--app-surface-600);
  border-bottom: 1px solid var(--app-surface-200);
}

.combo-bulk {
  padding: 0.625rem 0.5rem;
  font-weight: 600;
  color: var(--app-primary-600);
  cursor: pointer;
  border-radius: var(--app-radius-sm);
}

.combo-bulk:hover {
  background: var(--app-primary-50);
}

.combo-list {
  overflow-y: auto;
}

.combo-option {
  display: flex;
  gap: 0.625rem;
  align-items: center;
  padding-inline: 0.875rem;
  cursor: pointer;
  user-select: none;
}

.combo-option[aria-selected='true'] {
  color: var(--app-primary-700);
  background: var(--app-primary-50);
}

.combo-option.is-active {
  background: var(--app-surface-100);
  box-shadow: inset 3px 0 var(--app-primary-500);
}

.combo-option.is-active[aria-selected='true'] {
  background: var(--app-primary-100);
}

.combo-enter {
  flex: none;
  color: var(--app-surface-600);
}

@media (hover: none) {
  .combo-enter {
    display: none;
  }
}

.combo-name {
  display: flex;
  flex: 1;
  flex-direction: column;
  gap: 0.125rem;
  min-width: 0;
  font-weight: 500;
  line-height: 1.25;
}

.combo-name small {
  font-size: 0.8125rem;
  font-weight: 400;
  color: var(--app-surface-600);
}

.combo-name > * {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.combo-empty {
  padding: 1.25rem 0.75rem;
  color: var(--app-surface-600);
  text-align: center;
}

@media (forced-colors: active) {
  .combo-field:focus-within,
  .combo-option.is-active {
    outline: 2px solid Highlight;
    outline-offset: -2px;
  }
}
</style>
