<script lang="ts" setup>
import BaseTextarea from '~/components/ui/base/base-textarea.vue';
import BaseInputNumber from '~/components/ui/base/base-input-number.vue';
import { MAX_TEXT_LENGTH } from '../store';
import type { QuestionSettingsTextLong } from '../type';

const question = defineModel<QuestionSettingsTextLong>({
  required: true,
});

const maxLength = computed({
  get: () => question.value.max_length,
  set: (value) => {
    question.value.max_length = value ?? undefined;
  },
});
</script>

<template>
  <div class="form-control-element-text-input">
    <BaseTextarea placeholder="回答 (長文テキスト)" disabled />
    <BaseInputNumber
      v-model="maxLength"
      :min="1"
      :max="MAX_TEXT_LENGTH"
      aria-label="最大文字数"
      placeholder="最大文字数 (任意)"
    />
  </div>
</template>

<style scoped lang="scss">
.form-control-element-text-input {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
</style>
