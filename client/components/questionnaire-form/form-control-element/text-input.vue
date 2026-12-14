<script lang="ts" setup>
import { MAX_TEXT_LENGTH } from '../store';
import type { QuestionSettingsText } from '../type';

const question = defineModel<QuestionSettingsText>({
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
    <InputText placeholder="回答 (1行テキスト)" disabled />
    <InputNumber v-model="maxLength" :min="1" :max="MAX_TEXT_LENGTH" placeholder="最大文字数 (任意)" />
  </div>
</template>

<style scoped lang="scss">
.form-control-element-text-input {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
</style>
