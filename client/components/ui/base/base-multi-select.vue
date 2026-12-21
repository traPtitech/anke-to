<script lang="ts" setup generic="T extends { label: string; value: string }">
import './input-field.css';
import BaseCheckbox from './base-checkbox.vue';
import BaseIcon from './base-icon.vue';
import { iconChevronDown, iconSearch, iconTimesCircle } from './icons';
import { useAnchoredOverlay } from './use-anchored-overlay';
import { useOptionSearch } from './use-option-search';
import { modalHost } from './use-modal-host';

// 選んだ値はチップで並べる。候補は絞り込み欄で表示名か値の部分一致で絞れ、
// 「すべて選択」は絞り込み後の候補だけを対象にする。候補は多くなりうるので見えている分だけ描画する
const props = withDefaults(
  defineProps<{
    options: readonly T[];
    placeholder?: string;
    scrollHeight?: number;
    itemSize?: number;
    ariaLabel?: string;
  }>(),
  { placeholder: undefined, scrollHeight: 320, itemSize: 50 },
);

defineSlots<{ option(props: { option: T; index: number }): unknown }>();

const model = defineModel<string[]>({ required: true });

const isOpen = ref(false);
const isFocused = ref(false);
const focusedIndex = ref(-1);
const filterText = ref('');
const scrollTop = ref(0);
const rootRef = useTemplateRef<HTMLElement>('root');
const inputRef = useTemplateRef<HTMLInputElement>('input');
const overlayRef = useTemplateRef<HTMLElement>('overlay');
const scrollerRef = useTemplateRef<HTMLElement>('scroller');
const listId = useId();

const labelByValue = computed(() => new Map(props.options.map((option) => [option.value, option.label])));

const filteredOptions = computed(() => {
  const keyword = filterText.value.trim().toLowerCase();
  if (keyword === '') return props.options;
  return props.options.filter(
    ({ label, value }) => label.toLowerCase().includes(keyword) || value.toLowerCase().includes(keyword),
  );
});

const isSelected = (option: T) => model.value.includes(option.value);

const isAllSelected = computed(
  () => filteredOptions.value.length > 0 && filteredOptions.value.every((option) => isSelected(option)),
);

const toggleAll = (checked: boolean) => {
  const targets = new Set(filteredOptions.value.map(({ value }) => value));
  model.value = checked
    ? Array.from(new Set([...model.value, ...targets]))
    : model.value.filter((value) => !targets.has(value));
};

const toggleOption = (option: T) => {
  model.value = isSelected(option)
    ? model.value.filter((value) => value !== option.value)
    : [...model.value, option.value];
};

const removeValue = (value: string) => {
  inputRef.value?.focus({ preventScroll: true });
  model.value = model.value.filter((item) => item !== value);
};

// 見えている範囲の候補だけを描画する
const visibleRange = computed(() => {
  const start = Math.floor(scrollTop.value / props.itemSize);
  const count = Math.ceil(props.scrollHeight / props.itemSize) + 1;
  return { start, end: Math.min(filteredOptions.value.length, start + count) };
});
const visibleOptions = computed(() =>
  filteredOptions.value
    .slice(visibleRange.value.start, visibleRange.value.end)
    .map((option, i) => ({ option, index: visibleRange.value.start + i })),
);

// 描画されている候補だけを指す (スクロールで描画範囲から外れた候補の ID は伝えない)
const activeDescendant = computed(() => {
  const index = focusedIndex.value;
  const { start, end } = visibleRange.value;
  return isOpen.value && index >= start && index < end ? `${listId}_${index}` : undefined;
});

const scrollToFocused = () => {
  const scroller = scrollerRef.value;
  if (!scroller || focusedIndex.value < 0) return;
  const top = focusedIndex.value * props.itemSize;
  if (top < scroller.scrollTop) scroller.scrollTop = top;
  else if (top + props.itemSize > scroller.scrollTop + props.scrollHeight)
    scroller.scrollTop = top + props.itemSize - props.scrollHeight;
};
watch(focusedIndex, () => nextTick(scrollToFocused));
watch(filterText, () => {
  focusedIndex.value = -1;
  scrollTop.value = 0;
  if (scrollerRef.value) scrollerRef.value.scrollTop = 0;
});

const { searchOption, resetSearch } = useOptionSearch(
  (prefix) => filteredOptions.value.findIndex((option) => option.label.toLowerCase().startsWith(prefix)),
  focusedIndex,
);

const hide = () => {
  resetSearch();
  isOpen.value = false;
  focusedIndex.value = -1;
  filterText.value = '';
};

const { anchor } = useAnchoredOverlay(overlayRef, isOpen, { onClose: hide });

const show = () => {
  anchor.value = rootRef.value;
  scrollTop.value = 0;
  isOpen.value = true;
  inputRef.value?.focus({ preventScroll: true });
};

// click より先にフォーカスが外れると、閉じた直後に同じクリックで開き直してしまう
const handleRootMouseDown = (event: MouseEvent) => {
  if (isOpen.value && event.target instanceof Node && !overlayRef.value?.contains(event.target)) event.preventDefault();
};

const closeToInput = () => {
  hide();
  inputRef.value?.focus({ preventScroll: true });
};

const handleRootClick = (event: MouseEvent) => {
  const target = event.target;
  if (!(target instanceof Element)) return;
  // 候補一覧の中のクリック (Teleport を使わない環境では root の中に入る) では開閉しない
  if (target.closest('.base-chip-remove-icon, .base-multiselect-overlay')) return;
  if (isOpen.value) closeToInput();
  else show();
};

const handleKeydown = (event: KeyboardEvent) => {
  const count = filteredOptions.value.length;
  switch (event.key) {
    case 'ArrowDown':
      event.preventDefault();
      // 閉じているときは開いて先頭の候補に移り、そのまま Enter で選べるようにする
      if (!isOpen.value) {
        show();
        if (count > 0) focusedIndex.value = 0;
      } else focusedIndex.value = Math.min(count - 1, focusedIndex.value + 1);
      return;
    case 'ArrowUp':
      event.preventDefault();
      if (isOpen.value) focusedIndex.value = Math.max(0, focusedIndex.value - 1);
      return;
    case 'Enter':
    case ' ': {
      if (event.target !== inputRef.value && event.key === ' ') return;
      event.preventDefault();
      const option = filteredOptions.value[focusedIndex.value];
      if (isOpen.value && option) toggleOption(option);
      else if (!isOpen.value) show();
      return;
    }
    case 'Escape':
      if (isOpen.value) {
        event.preventDefault();
        event.stopPropagation();
        closeToInput();
      }
      return;
    case 'Tab':
      if (event.target === inputRef.value && isOpen.value) {
        if (event.shiftKey) hide();
        else {
          event.preventDefault();
          overlayRef.value?.querySelector<HTMLInputElement>('.base-multiselect-header input')?.focus();
        }
      }
      return;
    default:
      if (event.target === inputRef.value && isOpen.value) searchOption(event);
  }
};

const handleFocusOut = (event: FocusEvent) => {
  const next = event.relatedTarget;
  if (next instanceof Node && (overlayRef.value?.contains(next) || next === inputRef.value)) return;
  if (next) hide();
};

const handleScroll = (event: Event) => {
  if (event.currentTarget instanceof HTMLElement) scrollTop.value = event.currentTarget.scrollTop;
};
</script>

<template>
  <div
    ref="root"
    :class="['base-multiselect', { 'base-focus': isFocused || isOpen }]"
    @mousedown="handleRootMouseDown"
    @click="handleRootClick"
  >
    <div class="base-hidden-accessible">
      <input
        ref="input"
        type="text"
        readonly
        :placeholder="props.placeholder"
        role="combobox"
        aria-haspopup="listbox"
        :aria-expanded="isOpen"
        :aria-controls="isOpen ? listId : undefined"
        :aria-label="props.ariaLabel ?? props.placeholder"
        :aria-activedescendant="activeDescendant"
        @focus="isFocused = true"
        @blur="isFocused = false"
        @focusout="handleFocusOut"
        @keydown="handleKeydown"
      />
    </div>
    <div class="base-multiselect-label-container">
      <div :class="['base-multiselect-label', { 'base-placeholder': model.length === 0 }]">
        <template v-if="model.length > 0">
          <span v-for="value in model" :key="value" class="base-multiselect-chip-item">
            <!-- 候補に無い値 (一覧から外れたユーザーなど) は値そのものを出す -->
            <div class="base-chip base-multiselect-chip" :aria-label="labelByValue.get(value) ?? value">
              <div class="base-chip-label">{{ labelByValue.get(value) ?? value }}</div>
              <span
                class="base-chip-remove-icon"
                role="button"
                tabindex="0"
                :aria-label="`${labelByValue.get(value) ?? value} の選択を外す`"
                @click="removeValue(value)"
                @keydown.enter.prevent="removeValue(value)"
                @keydown.space.prevent="removeValue(value)"
              >
                <BaseIcon :icon="iconTimesCircle" />
              </span>
            </div>
          </span>
        </template>
        <template v-else>{{ props.placeholder ?? '&nbsp;' }}</template>
      </div>
    </div>
    <div class="base-multiselect-dropdown">
      <BaseIcon :icon="iconChevronDown" />
    </div>
    <Teleport :to="modalHost">
      <div
        v-if="isOpen"
        ref="overlay"
        popover="manual"
        class="base-multiselect-overlay base-anchored-overlay base-anchored-overlay-match-width"
        @focusout="handleFocusOut"
        @mousedown.self.prevent
        @keydown="handleKeydown"
      >
        <div class="base-multiselect-header" @mousedown.self.prevent>
          <BaseCheckbox
            binary
            :model-value="isAllSelected"
            :aria-label="isAllSelected ? 'すべての選択を外す' : 'すべて選択'"
            @keydown.enter.stop.prevent
            @keydown.shift.tab.prevent="closeToInput"
            @update:model-value="toggleAll($event === true)"
          />
          <!-- 絞り込み欄からは入力欄に戻して既定の Tab を続け、次の欄へ進める -->
          <div class="base-iconfield base-multiselect-filter-container">
            <input
              v-model="filterText"
              type="text"
              class="base-inputtext base-multiselect-filter"
              role="searchbox"
              autocomplete="off"
              aria-label="候補を絞り込む"
              :aria-controls="listId"
              @keydown.tab.exact="closeToInput"
            />
            <span class="base-inputicon" aria-hidden="true">
              <BaseIcon :icon="iconSearch" />
            </span>
          </div>
        </div>
        <div class="base-multiselect-list-container">
          <div
            ref="scroller"
            class="base-virtualscroller"
            tabindex="-1"
            :style="{ height: `${props.scrollHeight}px` }"
            @scroll="handleScroll"
          >
            <ul
              :id="listId"
              class="base-multiselect-list base-virtualscroller-content"
              role="listbox"
              aria-multiselectable="true"
              :style="{ transform: `translate3d(0px, ${visibleRange.start * props.itemSize}px, 0px)` }"
              @mousedown.prevent
            >
              <li
                v-for="{ option, index } in visibleOptions"
                :id="`${listId}_${index}`"
                :key="option.value"
                :class="[
                  'base-multiselect-option',
                  { 'base-multiselect-option-selected': isSelected(option), 'base-focus': index === focusedIndex },
                ]"
                role="option"
                :aria-label="option.label"
                :aria-selected="isSelected(option)"
                :aria-setsize="filteredOptions.length"
                :aria-posinset="index + 1"
                :style="{ height: `${props.itemSize}px` }"
                @click="toggleOption(option)"
                @mousemove="focusedIndex = index"
              >
                <BaseCheckbox binary inert :model-value="isSelected(option)" :tabindex="-1" />
                <slot name="option" :option="option" :index="index">
                  <span>{{ option.label }}</span>
                </slot>
              </li>
              <li v-if="filteredOptions.length === 0" class="base-multiselect-empty-message" role="option">
                該当する候補がありません
              </li>
            </ul>
            <div
              class="base-virtualscroller-spacer"
              :style="{ height: `${filteredOptions.length * props.itemSize}px` }"
            />
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<style>
.base-multiselect {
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

.base-multiselect:hover {
  border-color: var(--app-primary-500);
}

.base-multiselect.base-focus {
  outline: 0 none transparent;
  outline-offset: 0;
  border-color: var(--app-primary-500);
  box-shadow: 0 0 0 0.2rem var(--app-primary-200);
}

.base-multiselect-dropdown {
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

.base-multiselect-label-container {
  display: flex;
  flex: 1 1 auto;
  /* 入りきらないときは上端から並べ、先頭の行までスクロールで届くようにする */
  align-items: safe center;
  min-width: 0;
  /* 選んだものが多いときは折り返して数行分まで見せ、残りはスクロールで見せる (すべてを確かめて外せるように) */
  max-height: 7.5rem;
  overflow-y: auto;
  cursor: pointer;
}

.base-multiselect-label {
  display: flex;
  gap: 4px;
  align-items: center;
  max-height: 40px;
  padding: 0.625rem 0.75rem;
  overflow: hidden;
  text-overflow: ellipsis;
  color: var(--app-surface-700);
  white-space: nowrap;
  cursor: pointer;
}

.base-multiselect-label.base-placeholder {
  color: var(--app-gray-400);
}

.base-multiselect-label:has(.base-chip) {
  flex-wrap: wrap;
  max-height: none;
  padding: calc(0.625rem / 2) calc(0.75rem / 2);
  white-space: normal;
}

.base-chip {
  display: inline-flex;
  gap: 0.5rem;
  align-items: center;
  padding-block: 0.625rem;
  padding-inline: 0.875rem;
  color: var(--app-surface-800);
  background: var(--app-surface-100);
  border-radius: 16px;
}

.base-multiselect-label .base-chip {
  padding-block: calc(0.625rem / 2);
  border-radius: 4px;
}

.base-chip-remove-icon {
  display: inline-flex;
  width: 1rem;
  height: 1rem;
  font-size: 1rem;
  color: var(--app-surface-800);
  cursor: pointer;
  outline-color: transparent;
  border-radius: 50%;
  transition:
    outline-color 0.2s,
    box-shadow 0.2s;
}

.base-chip-remove-icon:focus-visible {
  outline: 0 none transparent;
  outline-offset: 0;
  box-shadow: 0 0 0 0.2rem var(--app-primary-200);
}

.base-multiselect-overlay {
  position: fixed;
  inline-size: anchor-size(inline);
  color: var(--app-surface-700);
  background: var(--app-surface-0);
  border: 1px solid var(--app-surface-200);
  border-radius: 6px;
  box-shadow: 0 2px 12px 0 rgb(0 0 0 / 10%);
}

.base-multiselect-header {
  display: flex;
  align-items: center;
  padding: 0.625rem 1rem 0;
}

.base-multiselect-header > .base-checkbox {
  margin-inline-end: 0.5rem;
}

.base-iconfield {
  position: relative;
}

.base-inputicon {
  position: absolute;
  inset-inline-end: 0.75rem;
  top: 50%;
  z-index: 1;
  margin-top: -0.5rem;
  line-height: 1rem;
  color: var(--app-surface-500);
}

.base-multiselect-filter-container {
  flex: 1 1 auto;
  min-width: 0;
}

.base-multiselect-filter {
  width: 100%;
  padding-inline-end: calc((0.75rem * 2) + 1rem);
}

.base-multiselect-list-container {
  overflow: auto;
}

.base-virtualscroller {
  position: relative;
  contain: strict;
  overflow: auto;
  outline: 0 none;
  transform: translateZ(0);
  will-change: scroll-position;
}

.base-virtualscroller-content {
  position: absolute;
  top: 0;
  left: 0;
  min-width: 100%;
  min-height: 100%;
  will-change: transform;
}

.base-virtualscroller-spacer {
  position: absolute;
  top: 0;
  left: 0;
  width: 1px;
  pointer-events: none;
  transform-origin: 0 0;
}

.base-multiselect-list {
  display: flex;
  flex-direction: column;
  gap: 0;
  padding: 0.5rem 0;
  margin: 0;
  list-style-type: none;
}

.base-multiselect-option {
  position: relative;
  display: flex;
  gap: 0.5rem;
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

.base-multiselect-empty-message {
  padding: 0.625rem 1rem;
}

.base-multiselect-option:not(.base-multiselect-option-selected).base-focus {
  color: var(--app-surface-800);
  background: var(--app-surface-100);
}

.base-multiselect-option.base-multiselect-option-selected {
  color: var(--app-primary-700);
  background: var(--app-primary-50);
}

.base-multiselect-option.base-multiselect-option-selected.base-focus {
  color: var(--app-primary-800);
  background: var(--app-primary-100);
}
</style>
