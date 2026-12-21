<script lang="ts" setup>
import './input-field.css';
import BaseButton from './base-button.vue';
import BaseIcon from './base-icon.vue';
import { iconCalendar, iconChevronLeft, iconChevronRight } from './icons';
import { useAnchoredOverlay } from './use-anchored-overlay';
import { modalHost } from './use-modal-host';

// 日付を選ぶカレンダー。時刻は保ったまま日付だけを差し替える。時刻の入力欄は footer スロットに置く
const props = defineProps<{
  minDate?: Date;
  invalid?: boolean;
  ariaLabel?: string;
}>();

defineSlots<{ footer(): unknown }>();

const model = defineModel<Date>({ required: true });

const pad = (value: number) => String(value).padStart(2, '0');
const formatDateTime = (date: Date) =>
  `${date.getFullYear()}/${pad(date.getMonth() + 1)}/${pad(date.getDate())} ${pad(date.getHours())}:${pad(date.getMinutes())}`;

const isOpen = ref(false);
const isFocused = ref(false);
const viewYear = ref(model.value.getFullYear());
const viewMonth = ref(model.value.getMonth());
const rootRef = useTemplateRef<HTMLElement>('root');
const overlayRef = useTemplateRef<HTMLElement>('overlay');
const panelId = useId();

const monthLabel = computed(() =>
  new Date(viewYear.value, viewMonth.value, 1).toLocaleString('en-US', { month: 'long' }),
);
const weekdays = ['Su', 'Mo', 'Tu', 'We', 'Th', 'Fr', 'Sa'];

const isSameDay = (a: Date, b: Date) =>
  a.getFullYear() === b.getFullYear() && a.getMonth() === b.getMonth() && a.getDate() === b.getDate();

const startOfDay = (date: Date) => new Date(date.getFullYear(), date.getMonth(), date.getDate());

type Day = { date: Date; otherMonth: boolean; selectable: boolean; today: boolean; selected: boolean };

const weeks = computed(() => {
  const first = new Date(viewYear.value, viewMonth.value, 1);
  const daysInMonth = new Date(viewYear.value, viewMonth.value + 1, 0).getDate();
  const weekCount = Math.ceil((first.getDay() + daysInMonth) / 7);
  const today = new Date();
  const min = props.minDate ? startOfDay(props.minDate) : undefined;
  return Array.from({ length: weekCount }, (_, week) =>
    Array.from({ length: 7 }, (_, weekday): Day => {
      const date = new Date(viewYear.value, viewMonth.value, 1 - first.getDay() + week * 7 + weekday);
      const otherMonth = date.getMonth() !== viewMonth.value;
      return {
        date,
        otherMonth,
        selectable: !otherMonth && (min === undefined || date >= min),
        today: isSameDay(date, today),
        selected: isSameDay(date, model.value),
      };
    }),
  );
});

// Tab で止まる日は 1つだけにし (ほかの日へは矢印で移る)、Tab 一回で時刻の入力欄へ進めるようにする。
// 最後にフォーカスした日、選択中の日、その月で最初に選べる日の順に選ぶ
const lastFocusedTime = ref<number | null>(null);
const tabStopTime = computed(() => {
  const days = weeks.value.flat().filter((day) => day.selectable);
  const stop =
    days.find((day) => day.date.getTime() === lastFocusedTime.value) ?? days.find((day) => day.selected) ?? days[0];
  return stop?.date.getTime();
});
const dayTabIndex = (day: Day) => {
  if (!day.selectable) return -1;
  return day.date.getTime() === tabStopTime.value ? 0 : -1;
};

const moveMonth = (delta: number) => {
  const next = new Date(viewYear.value, viewMonth.value + delta, 1);
  viewYear.value = next.getFullYear();
  viewMonth.value = next.getMonth();
};

const selectDay = (day: Day) => {
  if (!day.selectable) return;
  const next = new Date(model.value);
  next.setFullYear(day.date.getFullYear(), day.date.getMonth(), day.date.getDate());
  model.value = next;
};

const hide = () => {
  isOpen.value = false;
};

const tabStopDay = () => overlayRef.value?.querySelector<HTMLButtonElement>('.base-datepicker-day[tabindex="0"]');

const { anchor } = useAnchoredOverlay(overlayRef, isOpen, {
  onClose: hide,
  container: rootRef,
  onShown: () => tabStopDay()?.scrollIntoView({ block: 'nearest' }),
});

const show = () => {
  lastFocusedTime.value = null;
  viewYear.value = model.value.getFullYear();
  viewMonth.value = model.value.getMonth();
  // 入力欄をアンカーにする。パネルの中から Tab で出たとき、入力欄の次の要素へ進む
  anchor.value = inputRef.value;
  isOpen.value = true;
};

const inputRef = useTemplateRef<HTMLInputElement>('input');
let reopenOnFocus = true;

const dayElements = () => [...(overlayRef.value?.querySelectorAll<HTMLButtonElement>('.base-datepicker-day') ?? [])];
const focusDayIn = async () => {
  lastFocusedTime.value = null;
  await nextTick();
  tabStopDay()?.focus();
};

const handleKeydown = (event: KeyboardEvent) => {
  if (event.key === 'Escape' && isOpen.value) {
    event.preventDefault();
    hide();
  } else if ((event.key === 'Enter' || event.key === 'ArrowDown') && !isOpen.value) {
    event.preventDefault();
    show();
  } else if (event.key === 'Tab' && !event.shiftKey && isOpen.value) {
    // キーボードでもカレンダーと時刻の入力欄を操作できるよう、パネルの中へ進む
    event.preventDefault();
    void focusDayIn();
  } else if (event.key === 'Tab') {
    hide();
  }
};

// パネルの中: Escape で閉じて入力欄へ戻り、矢印で日を移る
const handlePanelKeydown = (event: KeyboardEvent) => {
  if (event.key === 'Escape') {
    event.preventDefault();
    hide();
    // 入力欄に戻すだけで、フォーカスで開き直さない
    reopenOnFocus = false;
    inputRef.value?.focus({ preventScroll: true });
    reopenOnFocus = true;
    return;
  }
  const step = { ArrowLeft: -1, ArrowRight: 1, ArrowUp: -7, ArrowDown: 7 }[event.key];
  if (step === undefined || !(event.target instanceof HTMLElement)) return;
  const days = dayElements();
  const index = days.findIndex((day) => day === event.target);
  if (index < 0) return;
  event.preventDefault();
  for (let next = index + step; next >= 0 && next < days.length; next += step) {
    const day = days[next];
    if (day && !day.disabled) {
      day.focus();
      return;
    }
  }
};

// フォーカスがパネルと入力欄の外の要素へ移ったら閉じる。移り先が無い (フォーカスできない所を押した) ときは閉じない。
// 外を押したときは use-anchored-overlay が閉じ、アイコンを押したときはアイコンの側で開閉する
const handlePanelFocusout = (event: FocusEvent) => {
  const next = event.relatedTarget;
  if (!(next instanceof Node)) return;
  if (overlayRef.value?.contains(next) || rootRef.value?.contains(next)) return;
  hide();
};

const toggleFromIcon = () => {
  if (isOpen.value) {
    hide();
    return;
  }
  // フォーカスで開くので、入力欄にフォーカスを移すだけでよい
  inputRef.value?.focus({ preventScroll: true });
  show();
};

// PrimeVue の DatePicker と同じく、入力欄にフォーカスしたら開く
const handleFocus = () => {
  isFocused.value = true;
  if (reopenOnFocus) show();
};
</script>

<template>
  <span ref="root" :class="['base-datepicker', { 'base-focus': isFocused || isOpen }]">
    <input
      ref="input"
      type="text"
      readonly
      :class="['base-inputtext', 'base-datepicker-input', { 'base-invalid': props.invalid }]"
      :value="formatDateTime(model)"
      role="combobox"
      aria-haspopup="dialog"
      :aria-label="props.ariaLabel"
      :aria-expanded="isOpen"
      :aria-controls="isOpen ? panelId : undefined"
      :aria-invalid="props.invalid ? 'true' : 'false'"
      @click="show()"
      @focus="handleFocus"
      @blur="isFocused = false"
      @keydown="handleKeydown"
    />
    <span class="base-datepicker-input-icon-container" @click="toggleFromIcon">
      <BaseIcon :icon="iconCalendar" class="base-datepicker-input-icon" />
    </span>
    <Teleport :to="modalHost">
      <div
        v-if="isOpen"
        :id="panelId"
        ref="overlay"
        popover="manual"
        class="base-datepicker-panel base-anchored-overlay base-anchored-overlay-match-width"
        role="dialog"
        aria-label="日付を選ぶ"
        tabindex="-1"
        @keydown="handlePanelKeydown"
        @focusout="handlePanelFocusout"
      >
        <div class="base-datepicker-calendar-container">
          <div class="base-datepicker-calendar">
            <div class="base-datepicker-header">
              <BaseButton
                class="base-datepicker-prev-button"
                severity="secondary"
                text
                rounded
                icon-only
                aria-label="前の月"
                @click="moveMonth(-1)"
              >
                <BaseIcon :icon="iconChevronLeft" />
              </BaseButton>
              <div class="base-datepicker-title">
                <span class="base-datepicker-select-month">{{ monthLabel }}</span>
                <span class="base-datepicker-select-year">{{ viewYear }}</span>
              </div>
              <BaseButton
                class="base-datepicker-next-button"
                severity="secondary"
                text
                rounded
                icon-only
                aria-label="次の月"
                @click="moveMonth(1)"
              >
                <BaseIcon :icon="iconChevronRight" />
              </BaseButton>
            </div>
            <table class="base-datepicker-day-view" role="grid">
              <thead>
                <tr>
                  <th v-for="weekday in weekdays" :key="weekday" scope="col" class="base-datepicker-weekday-cell">
                    <span class="base-datepicker-weekday">{{ weekday }}</span>
                  </th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="(week, i) in weeks" :key="i">
                  <td
                    v-for="day in week"
                    :key="day.date.getTime()"
                    :aria-label="String(day.date.getDate())"
                    :class="[
                      'base-datepicker-day-cell',
                      { 'base-datepicker-other-month': day.otherMonth, 'base-datepicker-today': day.today },
                    ]"
                  >
                    <button
                      type="button"
                      :class="[
                        'base-datepicker-day',
                        { 'base-datepicker-day-selected': day.selected, 'base-disabled': !day.selectable },
                      ]"
                      :tabindex="dayTabIndex(day)"
                      :disabled="!day.selectable"
                      :aria-pressed="day.selected"
                      @click="selectDay(day)"
                      @focus="lastFocusedTime = day.date.getTime()"
                    >
                      {{ day.date.getDate() }}
                    </button>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
        <slot name="footer" />
      </div>
    </Teleport>
  </span>
</template>

<style>
.base-datepicker {
  position: relative;
  display: inline-flex;
  max-width: 100%;
}

.base-datepicker-input {
  flex: 1 1 auto;
  width: 1%;
  padding-inline-end: calc((0.75rem * 2) + 1rem);
  cursor: pointer;
}

.base-datepicker.base-focus .base-datepicker-input {
  outline: 0 none transparent;
  outline-offset: 0;
  border-color: var(--app-primary-500);
  box-shadow: 0 0 0 0.2rem var(--app-primary-200);
}

.base-datepicker-input-icon-container {
  position: absolute;
  inset-inline-end: 0.75rem;
  top: 50%;
  z-index: 1;
  margin-block-start: calc(-1 * (1rem / 2));
  line-height: 1;
  color: var(--app-surface-500);
  cursor: pointer;
}

.base-datepicker-panel {
  position: fixed;
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  justify-content: space-evenly;
  width: auto;
  /* 高さを後から縮める候補を試すと、WebKit では再配置時にスクロールが先頭へ戻る。
     最初から各候補の高さを空き領域に収め、最も広い側に出す */
  max-block-size: calc(100% - 12px);
  padding: 1rem;
  position-try-order: most-height;
  position-try-fallbacks:
    flip-block,
    flip-inline,
    flip-block flip-inline;
  color: var(--app-surface-700);
  background: var(--app-surface-0);
  border: 1px solid var(--app-surface-200);
  border-radius: 6px;
  box-shadow: 0 1px 3px rgb(0 0 0 / 10%);
}

.base-datepicker-calendar-container {
  display: flex;
}

.base-datepicker-calendar {
  flex: 1 1 auto;
}

.base-datepicker-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 0 0.75rem;
  color: var(--app-surface-700);
  background: var(--app-surface-0);
  border-block-end: 1px solid var(--app-surface-200);
}

.base-datepicker-panel .base-datepicker-prev-button,
.base-datepicker-panel .base-datepicker-next-button {
  width: 32px;
  padding: 0;
  border: none;
  border-radius: 50%;
}

.base-datepicker-panel .base-datepicker-prev-button:hover,
.base-datepicker-panel .base-datepicker-next-button:hover {
  background-color: var(--app-surface-100);
  border: none;
}

.base-datepicker-title {
  display: flex;
  gap: 0.5rem;
  align-items: center;
  justify-content: space-between;
  font-weight: 700;
}

.base-datepicker-select-month,
.base-datepicker-select-year {
  display: block;
  padding: 0.375rem 0.625rem;
  margin: 0;
  font-weight: inherit;
  color: var(--app-surface-700);
  text-align: center;
  border-radius: 6px;
}

.base-datepicker-day-view {
  width: 100%;
  margin: 0.75rem 0 0;
  font-size: 1rem;
  border-collapse: collapse;
}

.base-datepicker-weekday-cell {
  padding: 0.375rem;
}

.base-datepicker-weekday {
  font-weight: 700;
  color: var(--app-surface-700);
}

.base-datepicker-day-cell {
  padding: 0.375rem;
}

.base-datepicker-day {
  position: relative;
  display: flex;
  align-items: center;
  justify-content: center;
  width: 2.5rem;
  height: 2.5rem;
  padding: 0;
  margin: 0 auto;
  overflow: hidden;
  font: inherit;
  color: var(--app-surface-700);
  cursor: pointer;
  outline-color: transparent;
  background: transparent;
  border: 1px solid transparent;
  border-radius: 50%;
  transition:
    background 0.2s,
    color 0.2s,
    border-color 0.2s,
    box-shadow 0.2s,
    outline-color 0.2s;
}

.base-datepicker-day:not(.base-datepicker-day-selected, .base-disabled):hover {
  color: var(--app-surface-800);
  background: var(--app-surface-100);
}

.base-datepicker-day:focus-visible {
  outline: 0 none transparent;
  outline-offset: 0;
  box-shadow: 0 0 0 0.2rem var(--app-primary-200);
}

.base-datepicker-day.base-disabled {
  pointer-events: none;
  user-select: none;
  opacity: var(--app-disabled-opacity);
}

.base-datepicker-today > .base-datepicker-day {
  color: var(--app-surface-900);
  background: var(--app-surface-200);
}

.base-datepicker-day-selected,
.base-datepicker-today > .base-datepicker-day-selected {
  color: var(--app-surface-0);
  background: var(--app-primary-500);
}

@media screen and (max-width: 480px) {
  .base-datepicker-panel {
    inline-size: anchor-size(inline);
    padding: 0.5rem;
  }

  .base-datepicker-calendar-container {
    width: 100%;
  }

  .base-datepicker-calendar {
    min-width: 0;
  }

  .base-datepicker-day-view {
    table-layout: fixed;
  }

  .base-datepicker-day {
    width: min(2.5rem, 100%);
  }

  .base-datepicker-day-cell {
    padding: 0.125rem;
  }
}
</style>
