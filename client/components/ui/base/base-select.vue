<script lang="ts" setup generic="T extends string | number | Record<string, unknown>">
import BaseIcon from './base-icon.vue';
import { iconChevronDown } from './icons';
import { useAnchoredOverlay } from './use-anchored-overlay';
import { useOptionSearch } from './use-option-search';
import { modalHost } from './use-modal-host';

// options はそのまま値として使うか、オブジェクトなら optionLabel / optionValue のキーで表示名と値を取り出す
const props = withDefaults(
  defineProps<{
    options: readonly T[];
    optionLabel?: string;
    optionValue?: string;
    placeholder?: string;
    scrollHeight?: string;
    panelClass?: string;
    ariaLabel?: string;
    ariaLabelledby?: string;
  }>(),
  {
    optionLabel: undefined,
    optionValue: undefined,
    placeholder: undefined,
    scrollHeight: '14rem',
    panelClass: undefined,
  },
);

const model = defineModel<unknown>();

const labelOf = (option: T) =>
  typeof option === 'object' && props.optionLabel ? String(option[props.optionLabel]) : String(option);
const valueOf = (option: T): unknown =>
  typeof option === 'object' && props.optionValue ? option[props.optionValue] : option;

const selectedIndex = computed(() => props.options.findIndex((option) => valueOf(option) === model.value));
const selectedLabel = computed(() => {
  const option = props.options[selectedIndex.value];
  return option === undefined ? undefined : labelOf(option);
});

const isOpen = ref(false);
const isFocused = ref(false);
const focusedIndex = ref(-1);
const rootRef = useTemplateRef<HTMLElement>('root');
const labelRef = useTemplateRef<HTMLElement>('label');
const overlayRef = useTemplateRef<HTMLElement>('overlay');
const listId = useId();

const { searchOption, resetSearch } = useOptionSearch(
  (prefix) => props.options.findIndex((option) => labelOf(option).toLowerCase().startsWith(prefix)),
  focusedIndex,
);

const hide = () => {
  resetSearch();
  isOpen.value = false;
  focusedIndex.value = -1;
};

const scrollToFocused = () => {
  if (focusedIndex.value < 0) return;
  document.getElementById(`${listId}_${focusedIndex.value}`)?.scrollIntoView({ block: 'nearest' });
};

const { anchor } = useAnchoredOverlay(overlayRef, isOpen, { onClose: hide, onShown: scrollToFocused });

const show = () => {
  anchor.value = rootRef.value;
  focusedIndex.value = selectedIndex.value;
  isOpen.value = true;
  labelRef.value?.focus({ preventScroll: true });
};

const toggle = () => (isOpen.value ? hide() : show());

const select = (index: number) => {
  const option = props.options[index];
  if (option === undefined) return;
  model.value = valueOf(option);
  hide();
};

// キーボードで移った候補を、候補一覧の見える範囲へスクロールする
watch(
  focusedIndex,
  () => {
    if (overlayRef.value?.matches(':popover-open')) scrollToFocused();
  },
  { flush: 'post' },
);

const handleKeydown = (event: KeyboardEvent) => {
  const count = props.options.length;
  switch (event.key) {
    case 'ArrowDown':
      event.preventDefault();
      if (!isOpen.value) show();
      else focusedIndex.value = Math.min(count - 1, focusedIndex.value + 1);
      break;
    case 'ArrowUp':
      event.preventDefault();
      if (!isOpen.value) show();
      else focusedIndex.value = Math.max(0, focusedIndex.value - 1);
      break;
    case 'Home':
    case 'End':
      if (!isOpen.value) break;
      event.preventDefault();
      focusedIndex.value = event.key === 'Home' ? 0 : count - 1;
      break;
    case 'Enter':
    case ' ':
      event.preventDefault();
      if (isOpen.value && focusedIndex.value >= 0) select(focusedIndex.value);
      else show();
      break;
    case 'Escape':
      if (isOpen.value) {
        event.preventDefault();
        event.stopPropagation();
        hide();
      }
      break;
    case 'Tab':
      hide();
      break;
    default:
      if (isOpen.value) searchOption(event);
  }
};
</script>

<template>
  <div
    ref="root"
    :class="['base-select', { 'base-focus': isFocused || isOpen, 'base-select-open': isOpen }]"
    @click="toggle"
  >
    <span
      ref="label"
      :class="['base-select-label', { 'base-placeholder': selectedLabel === undefined }]"
      tabindex="0"
      role="combobox"
      :aria-label="props.ariaLabelledby ? undefined : (props.ariaLabel ?? props.placeholder ?? selectedLabel)"
      :aria-labelledby="props.ariaLabelledby"
      aria-haspopup="listbox"
      :aria-expanded="isOpen"
      :aria-controls="isOpen ? listId : undefined"
      :aria-activedescendant="isOpen && focusedIndex >= 0 ? `${listId}_${focusedIndex}` : undefined"
      @focus="isFocused = true"
      @blur="isFocused = false"
      @keydown="handleKeydown"
    >
      {{ selectedLabel ?? props.placeholder ?? '&nbsp;' }}
    </span>
    <div class="base-select-dropdown">
      <BaseIcon :icon="iconChevronDown" />
    </div>
    <Teleport :to="modalHost">
      <div
        v-if="isOpen"
        ref="overlay"
        popover="manual"
        :class="['base-select-overlay', 'base-anchored-overlay', 'base-anchored-overlay-match-width', props.panelClass]"
        @click.stop
        @mousedown.prevent
      >
        <div class="base-select-list-container" :style="{ maxHeight: props.scrollHeight }">
          <ul :id="listId" class="base-select-list" role="listbox">
            <li
              v-for="(option, index) in props.options"
              :id="`${listId}_${index}`"
              :key="String(valueOf(option))"
              :class="[
                'base-select-option',
                { 'base-select-option-selected': index === selectedIndex, 'base-focus': index === focusedIndex },
              ]"
              role="option"
              :aria-label="labelOf(option)"
              :aria-selected="index === selectedIndex"
              @click="select(index)"
              @mousemove="focusedIndex = index"
            >
              <span class="base-select-option-label">{{ labelOf(option) }}</span>
            </li>
          </ul>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<style>
.base-select {
  position: relative;
  display: inline-flex;
  cursor: pointer;
  user-select: none;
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

.base-select:hover {
  border-color: var(--app-primary-500);
}

.base-select.base-focus {
  outline: 0 none transparent;
  outline-offset: 0;
  border-color: var(--app-primary-500);
  box-shadow: 0 0 0 0.2rem var(--app-primary-200);
}

.base-select-dropdown {
  display: flex;
  flex-shrink: 0;
  align-items: center;
  justify-content: center;
  width: 2.5rem;
  color: var(--app-surface-500);
  background: transparent;
  border-start-end-radius: 6px;
  border-end-end-radius: 6px;
}

.base-select-label {
  display: block;
  flex: 1 1 auto;
  width: 1%;
  padding: 0.625rem 0.75rem;
  overflow: hidden;
  text-overflow: ellipsis;
  font-size: 1rem;
  color: var(--app-surface-700);
  white-space: nowrap;
  cursor: pointer;
  outline: 0 none;
  background: transparent;
  border: 0 none;
}

.base-select-label.base-placeholder {
  color: var(--app-surface-500);
}

.base-select-overlay {
  position: fixed;
  color: var(--app-surface-700);
  background: var(--app-surface-0);
  border: 1px solid var(--app-surface-200);
  border-radius: 6px;
  box-shadow: 0 2px 12px 0 rgb(0 0 0 / 10%);
  transform-origin: inherit;
  will-change: transform;
}

.base-select-list-container {
  overflow: auto;
}

.base-select-list {
  display: flex;
  flex-direction: column;
  gap: 0;
  padding: 0.5rem 0;
  margin: 0;
  list-style-type: none;
}

.base-select-option {
  position: relative;
  display: flex;
  align-items: center;
  padding: 0.625rem 1rem;
  overflow: hidden;
  font-weight: normal;
  color: var(--app-surface-700);
  white-space: nowrap;
  cursor: pointer;
  background: transparent;
  border: 0 none;
  border-radius: 0;
  transition:
    background 0.2s,
    color 0.2s,
    border-color 0.2s,
    box-shadow 0.2s,
    outline-color 0.2s;
}

.base-select-option:not(.base-select-option-selected).base-focus {
  color: var(--app-surface-800);
  background: var(--app-surface-100);
}

.base-select-option.base-select-option-selected {
  color: var(--app-primary-700);
  background: var(--app-primary-50);
}

.base-select-option.base-select-option-selected.base-focus {
  color: var(--app-primary-800);
  background: var(--app-primary-100);
}
</style>
