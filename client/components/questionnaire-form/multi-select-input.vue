<script lang="ts" setup>
import BaseMultiSelect from '~/components/ui/base/base-multi-select.vue';

type Item = {
  label: string;
  value: string;
};

const props = defineProps<{
  options: Item[];
  placeholder?: string;
  ariaLabel?: string;
}>();

const items = defineModel<string[]>({ required: true });
</script>

<template>
  <BaseMultiSelect
    v-model="items"
    :options="props.options"
    :placeholder="props.placeholder"
    :aria-label="props.ariaLabel"
    :scroll-height="320"
    :item-size="50"
  >
    <template v-if="$slots.option" #option="{ option, index }">
      <slot name="option" :option="option" :index="index" />
    </template>
  </BaseMultiSelect>
</template>
