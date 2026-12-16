<script lang="ts" setup>
import './input-field.css';
import BaseIcon from './base-icon.vue';
import { iconAngleDown, iconAngleUp } from './icons';

defineOptions({ inheritAttrs: false });

// 表示は 3 桁区切り。maxFractionDigits を指定しなければ整数だけを受け付ける
const props = withDefaults(
  defineProps<{
    min?: number;
    max?: number;
    step?: number;
    maxFractionDigits?: number;
    showButtons?: boolean;
    placeholder?: string;
    required?: boolean;
    disabled?: boolean;
    invalid?: boolean;
    inputId?: string;
  }>(),
  { min: undefined, max: undefined, step: 1, maxFractionDigits: 0, placeholder: undefined, inputId: undefined },
);

const model = defineModel<number | null | undefined>();

const formatter = computed(
  () => new Intl.NumberFormat(undefined, { useGrouping: true, maximumFractionDigits: props.maxFractionDigits }),
);
const format = (value: number | null | undefined) =>
  value === null || value === undefined ? '' : formatter.value.format(value);

const clamp = (value: number) => {
  if (props.min !== undefined && value < props.min) return props.min;
  if (props.max !== undefined && value > props.max) return props.max;
  return value;
};

const parse = (text: string): number | null => {
  const normalized = text.replace(/,/g, '').trim();
  if (normalized === '' || normalized === '-' || normalized === '.') return null;
  if (!Number.isFinite(Number(normalized))) return null;
  const dot = normalized.indexOf('.');
  return Number(dot < 0 ? normalized : normalized.slice(0, dot + 1 + props.maxFractionDigits));
};

const text = ref(format(model.value));
const isFocused = ref(false);
watch(model, (value) => {
  if (parse(text.value) !== value) text.value = format(value);
});

const allowedPattern = computed(() => (props.maxFractionDigits > 0 ? /[^\d.,-]/g : /[^\d,-]/g));

// 入力欄の文字列を数値として v-model に反映する
// 日本語入力で打った全角の数字・記号は半角にそろえる
const toHalfWidth = (value: string) =>
  value.replace(/[０-９．，]/g, (char) => String.fromCharCode(char.charCodeAt(0) - 0xfee0)).replace(/[－−ー]/g, '-');

const commit = (input: HTMLInputElement) => {
  const sanitized = toHalfWidth(input.value).replace(allowedPattern.value, '');
  if (sanitized !== input.value) input.value = sanitized;
  text.value = sanitized;
  const parsed = parse(sanitized);
  model.value = parsed === null ? null : clamp(parsed);
};

const handleInput = (event: Event) => {
  // 変換中に書き換えると入力が壊れるので、確定 (compositionend) を待つ
  if (event instanceof InputEvent && event.isComposing) return;
  if (event.currentTarget instanceof HTMLInputElement) commit(event.currentTarget);
};

// input イベントを経ずに値が変わった場合 (自動入力など) も、離れたときに取り込んでから整形する
const handleBlur = (event: FocusEvent) => {
  isFocused.value = false;
  if (event.currentTarget instanceof HTMLInputElement) commit(event.currentTarget);
  text.value = format(model.value);
};

const spin = (direction: 1 | -1) => {
  if (props.disabled) return;
  const next = clamp((model.value ?? 0) + props.step * direction);
  model.value = next;
  text.value = format(next);
};

const handleKeydown = (event: KeyboardEvent) => {
  if (event.key === 'ArrowUp') {
    event.preventDefault();
    spin(1);
  } else if (event.key === 'ArrowDown') {
    event.preventDefault();
    spin(-1);
  } else if (event.key === 'Enter') {
    text.value = format(model.value);
  }
};

// class と style は外側の span に、それ以外 (placeholder や aria-* など) は input に付ける
const attrs = useAttrs();
const rootAttrs = computed(() => ({ class: attrs.class, style: attrs.style }));
const inputAttrs = computed(() => {
  const { class: _class, style: _style, ...rest } = attrs;
  return rest;
});
</script>

<template>
  <span
    :class="['base-inputnumber', { 'base-inputnumber-vertical': props.showButtons, 'base-invalid': props.invalid }]"
    v-bind="rootAttrs"
  >
    <input
      v-bind="inputAttrs"
      :id="props.inputId"
      type="text"
      role="spinbutton"
      :class="['base-inputtext', 'base-inputnumber-input', { 'base-invalid': props.invalid }]"
      :value="text"
      :inputmode="props.maxFractionDigits > 0 ? 'decimal' : 'numeric'"
      :placeholder="props.placeholder"
      :required="props.required"
      :disabled="props.disabled"
      :aria-valuemin="props.min"
      :aria-valuemax="props.max"
      :aria-valuenow="model ?? undefined"
      :aria-invalid="props.invalid ? 'true' : undefined"
      @input="handleInput"
      @compositionend="handleInput"
      @focus="isFocused = true"
      @blur="handleBlur"
      @keydown="handleKeydown"
    />
    <template v-if="props.showButtons">
      <button
        type="button"
        class="base-inputnumber-button base-inputnumber-increment-button"
        tabindex="-1"
        aria-hidden="true"
        :disabled="props.disabled"
        @click="spin(1)"
      >
        <BaseIcon :icon="iconAngleUp" />
      </button>
      <button
        type="button"
        class="base-inputnumber-button base-inputnumber-decrement-button"
        tabindex="-1"
        aria-hidden="true"
        :disabled="props.disabled"
        @click="spin(-1)"
      >
        <BaseIcon :icon="iconAngleDown" />
      </button>
    </template>
  </span>
</template>

<style>
.base-inputnumber {
  position: relative;
  display: inline-flex;
  /* 狭い列に置かれたとき、入力欄の既定の幅で列を押し広げない */
  min-width: 0;
}

.base-inputnumber-input {
  flex: 1 1 auto;
  min-width: 0;
}

.base-inputnumber-button {
  display: flex;
  flex: 0 0 auto;
  align-items: center;
  justify-content: center;
  width: 2.5rem;
  color: var(--app-surface-600);
  cursor: pointer;
  background: var(--app-surface-100);
  transition:
    background 0.2s,
    color 0.2s,
    border-color 0.2s,
    outline-color 0.2s;
}

.base-inputnumber-button:not(:disabled):hover {
  color: var(--app-surface-700);
  background: var(--app-surface-200);
}

.base-inputnumber-button:not(:disabled):active {
  color: var(--app-surface-800);
  background: var(--app-surface-300);
}

.base-inputnumber-vertical {
  flex-direction: column;
}

.base-inputnumber-vertical .base-inputnumber-button {
  padding: 0.625rem;
  border: 1px solid var(--app-surface-300);
}

.base-inputnumber-vertical .base-inputnumber-increment-button {
  order: 1;
  width: 100%;
  border-block-end: 0 none;
  border-start-start-radius: 6px;
  border-start-end-radius: 6px;
}

.base-inputnumber-vertical .base-inputnumber-input {
  order: 2;
  text-align: center;
  border-radius: 0;
}

.base-inputnumber-vertical .base-inputnumber-decrement-button {
  order: 3;
  width: 100%;
  border-block-start: 0 none;
  border-end-start-radius: 6px;
  border-end-end-radius: 6px;
}
</style>
