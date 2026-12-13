<script lang="ts" setup>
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
    <!-- PrimeVue InputNumber は max-fraction-digits 未指定だと整数のみになるため、OpenAPI number (double) 向けに小数を許容する -->
    <InputNumber v-model="minValue" :max-fraction-digits="10" placeholder="最小値 (任意)" />
    <InputNumber v-model="maxValue" :max-fraction-digits="10" placeholder="最大値 (任意)" />
  </div>
</template>

<style lang="scss" scoped>
.form-control-element-number-input-container {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 8px;
}
</style>
