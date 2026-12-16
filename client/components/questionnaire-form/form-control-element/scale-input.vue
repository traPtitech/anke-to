<script lang="ts" setup>
import BaseInputText from '~/components/ui/base/base-input-text.vue';
import BaseSelect from '~/components/ui/base/base-select.vue';
import type { QuestionSettingsScale } from '../type';

const question = defineModel<QuestionSettingsScale>({
  required: true,
});
</script>

<template>
  <div class="scale-input-container">
    <div class="scale-input-group">
      <BaseSelect
        v-model="question.min_value"
        placeholder="最小値"
        aria-label="目盛りの最小値"
        :options="[0, 1]"
        class="scale-input-Select"
        scroll-height="320px"
        panel-class="scale-input-Select-panel"
      />
      <BaseInputText
        v-model="question.min_label"
        aria-label="最小値のラベル"
        placeholder="最小値のラベル (任意)"
        class="scale-input-label-input"
      />
    </div>
    <div class="scale-input-group">
      <BaseSelect
        v-model="question.max_value"
        placeholder="最大値"
        aria-label="目盛りの最大値"
        :options="[2, 3, 4, 5, 6, 7, 8, 9, 10]"
        scroll-height="320px"
      />
      <BaseInputText
        v-model="question.max_label"
        aria-label="最大値のラベル"
        placeholder="最大値のラベル (任意)"
        class="scale-input-label-input"
      />
    </div>
  </div>
</template>

<style lang="scss" scoped>
.scale-input-container {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.scale-input-group {
  display: flex;
  gap: 8px;
}

.scale-input-label-input {
  flex: 1;
  min-width: 0;
}
</style>
