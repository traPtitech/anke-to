<script lang="ts" setup>
import BaseButton from '~/components/ui/base/base-button.vue';
import { questionTypes, type QuestionType } from '~/models/question';
import { questionTypeEditorLabels } from './question-types';

defineEmits<{
  (e: 'add-question', type: QuestionType): void;
}>();

const icons = {
  Text: 'mdi:text-short',
  TextLong: 'mdi:text',
  Number: 'mdi:numeric',
  MultipleChoice: 'mdi:checkbox-outline',
  SingleChoice: 'mdi:radiobox-marked',
  Scale: 'mdi:ray-start-end',
} satisfies Record<QuestionType, string>;
</script>

<template>
  <div class="add-question-toolbar">
    <p class="add-question-toolbar-label">+ 質問を追加</p>
    <div class="add-question-buttons">
      <BaseButton
        v-for="type in questionTypes"
        :key="type"
        class="add-question-button"
        outlined
        size="small"
        @click="$emit('add-question', type)"
      >
        <Icon size="18px" :name="icons[type]" aria-hidden="true" />
        <span>{{ questionTypeEditorLabels[type] }}</span>
      </BaseButton>
    </div>
  </div>
</template>

<style lang="scss" scoped>
.add-question-toolbar {
  display: flex;
  flex-direction: column;
  gap: 10px;
  border: 1px solid var(--app-surface-300);
  border-radius: var(--app-radius-md);
  padding: 12px;
}

.add-question-toolbar-label {
  margin: 0;
  font-weight: bold;
}

.add-question-buttons {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.add-question-button {
  flex: 0 0 auto;
  display: flex;
  gap: 6px;
  padding: 4px 10px;
}
</style>
