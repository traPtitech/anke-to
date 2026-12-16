<script setup lang="ts">
export type ChipSelectItem = {
  key: string;
  label: string;
  count?: number | string;
};

const props = withDefaults(
  defineProps<{
    items: ChipSelectItem[];
    selectedKey: string | null;
    wrap?: boolean;
  }>(),
  {
    wrap: true,
  },
);

const emit = defineEmits<{
  select: [key: string];
}>();

// 横にスクロールする行では、選ばれているもの (URL から開いたときなど) が見える位置まで横に動かす
const rowRef = useTemplateRef<HTMLElement>('row');
const revealSelected = () => {
  const row = rowRef.value;
  const active = row?.querySelector<HTMLElement>('.chip-button.active');
  if (props.wrap || !row || !active) return;
  // offsetLeft / offsetWidth は整数に丸められるため、端の項目が 1px 欠けないよう実寸で合わせる
  const rowRect = row.getBoundingClientRect();
  const activeRect = active.getBoundingClientRect();
  const left = activeRect.left - rowRect.left + row.scrollLeft;
  const right = activeRect.right - rowRect.left + row.scrollLeft;
  if (left < row.scrollLeft) row.scrollLeft = Math.floor(left);
  else if (right > row.scrollLeft + row.clientWidth) row.scrollLeft = Math.ceil(right - row.clientWidth);
};
// 件数が読み込まれると幅が変わるので、項目が変わったときも合わせ直す
watch([() => props.selectedKey, () => props.items], revealSelected, { flush: 'post' });
onMounted(revealSelected);
</script>

<template>
  <div ref="row" class="chip-row" :class="{ nowrap: !props.wrap }">
    <button
      v-for="item in props.items"
      :key="item.key"
      type="button"
      class="chip-button"
      :class="{ active: props.selectedKey === item.key }"
      :aria-pressed="props.selectedKey === item.key"
      @click="emit('select', item.key)"
    >
      {{ item.label }}
      <span v-if="item.count !== undefined" class="chip-count">({{ item.count }})</span>
    </button>
  </div>
</template>

<style scoped lang="scss">
.chip-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}

.chip-row.nowrap {
  flex-wrap: nowrap;
  overflow-x: auto;
}

.chip-button {
  appearance: none;
  flex: 0 0 auto;
  border: none;
  border-radius: 16px;
  background-color: var(--app-surface-100);
  color: var(--app-text);
  font-weight: 700;
  line-height: 1;
  cursor: pointer;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  white-space: nowrap;
  flex: 1;
  gap: 4px;
  padding: 10px 14px;
}

.chip-button.active {
  background-color: color-mix(in srgb, var(--app-primary-500) 15%, white);
  color: var(--app-primary-500);
}

.chip-button:focus-visible {
  outline: 2px solid color-mix(in srgb, var(--app-primary-500) 45%, white);
  outline-offset: 2px;
}

.chip-count {
  color: inherit;
}

@media screen and (max-width: 560px) {
  .chip-button {
    padding: 8px 12px;
  }
}
</style>
