<script lang="ts" setup>
import BaseIcon from './base-icon.vue';
import { iconStar, iconStarFill } from './icons';

const props = defineProps<{
  stars: number;
  minValue?: number;
  name: string;
  required?: boolean;
  invalid?: boolean;
}>();

// 1 から stars までの値。選択中の星をもう一度押すと未選択に戻る
const model = defineModel<number | null | undefined>();
const focusedValue = ref<number | null>(null);

const rootRef = useTemplateRef<HTMLElement>('root');

// 星そのものはフォーカスできないので、押した星のラジオへフォーカスを移し、続けて矢印キーで選べるようにする
const select = (value: number) => {
  model.value = model.value === value ? null : value;
  rootRef.value?.querySelector<HTMLInputElement>(`input[value="${value}"]`)?.focus({ preventScroll: true });
};

// マウスで押したときは枠を出さず、キーボードで移ったときだけ出す
const handleFocus = (event: FocusEvent, value: number) => {
  focusedValue.value = event.target instanceof HTMLElement && event.target.matches(':focus-visible') ? value : null;
};
</script>

<template>
  <div
    ref="root"
    :class="['base-rating', { 'base-invalid': props.invalid }]"
    role="radiogroup"
    :aria-required="props.required"
  >
    <div
      v-for="value in props.stars"
      :key="value"
      :class="[
        'base-rating-option',
        {
          'base-rating-option-active': model != null && value <= model,
          'base-focus-visible': focusedValue === value,
        },
      ]"
      @click="select(value)"
    >
      <span class="base-hidden-accessible">
        <input
          type="radio"
          :name="props.name"
          :value="value"
          :checked="model === value"
          :required="props.required"
          :aria-label="String(value - 1 + (props.minValue ?? 1))"
          @focus="handleFocus($event, value)"
          @blur="focusedValue = null"
          @keydown="focusedValue = value"
          @change="model = value"
        />
      </span>
      <BaseIcon
        :icon="model != null && value <= model ? iconStarFill : iconStar"
        :class="['base-rating-icon', model != null && value <= model ? 'base-rating-on-icon' : 'base-rating-off-icon']"
      />
    </div>
  </div>
</template>

<style>
.base-rating {
  position: relative;
  display: inline-flex;
  gap: 0;
  align-items: center;
}

.base-rating-option {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 24px;
  min-height: 24px;
  cursor: pointer;
  outline-color: transparent;
  border-radius: 50%;
  transition:
    background 0.2s,
    color 0.2s,
    border-color 0.2s,
    outline-color 0.2s,
    box-shadow 0.2s;
}

.base-rating-option.base-focus-visible {
  outline: 0 none transparent;
  outline-offset: 0;
  box-shadow: 0 0 0 0.2rem var(--app-primary-200);
}

.base-rating-icon {
  width: 1.25rem;
  height: 1.25rem;
  font-size: 1.25rem;
  color: var(--app-surface-500);
  transition:
    background 0.2s,
    color 0.2s,
    border-color 0.2s,
    outline-color 0.2s,
    box-shadow 0.2s;
}

.base-rating .base-rating-option:hover .base-rating-icon {
  color: var(--app-primary-500);
}

.base-rating-option-active .base-rating-icon {
  color: var(--app-primary-500);
}
</style>
