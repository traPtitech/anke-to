<script lang="ts" setup>
import BaseInputNumber from '~/components/ui/base/base-input-number.vue';
import type { QuestionSettingsNumber } from '../type';

const question = defineModel<QuestionSettingsNumber>({
  required: true,
});

const minValue = computed({
  get: () => question.value.min_value,
  set: (value: number | null) => {
    question.value.min_value = value ?? undefined;
  },
});

const maxValue = computed({
  get: () => question.value.max_value,
  set: (value: number | null) => {
    question.value.max_value = value ?? undefined;
  },
});
</script>

<template>
  <div class="form-control-element-number-input-container">
    <!-- BaseInputNumber は max-fraction-digits 未指定だと整数のみになるため、OpenAPI number (double) 向けに小数を許容する -->
    <BaseInputNumber v-model="minValue" :max-fraction-digits="10" aria-label="最小値" placeholder="最小値 (任意)" />
    <BaseInputNumber v-model="maxValue" :max-fraction-digits="10" aria-label="最大値" placeholder="最大値 (任意)" />
  </div>
</template>

<style lang="scss" scoped>
.form-control-element-number-input-container {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 8px;
}
</style>
