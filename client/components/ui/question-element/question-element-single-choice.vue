<script lang="ts" setup>
import BaseRadioButton from '~/components/ui/base/base-radio-button.vue';
import { useQuestionValidity, type QuestionElementMode, type QuestionElementSingleChoice } from './composables';
import QuestionAnswerChip from './question-answer-chip.vue';
import QuestionAnswerEmpty from './question-answer-empty.vue';
import QuestionAnswerView from './question-answer-view.vue';

const props = defineProps<{
  mode: QuestionElementMode;
}>();

const question = defineModel<QuestionElementSingleChoice>({ required: true });
const { showError } = useQuestionValidity(() => question.value);

const name = `question-element-single-choice-${useId()}`;
const optionIds = question.value.options.map(() => useId());
</script>

<template>
  <QuestionAnswerView v-if="props.mode === 'view'">
    <QuestionAnswerChip v-for="option in question.options" :key="option" :selected="question.answer === option">
      {{ option }}
    </QuestionAnswerChip>
    <QuestionAnswerEmpty v-if="!question.answer" :break-before="question.options.length > 0" />
  </QuestionAnswerView>
  <div v-else class="question-element-single-choice-container">
    <div v-for="(option, i) in question.options" :key="i" class="question-element-single-choice-element">
      <BaseRadioButton
        v-model="question.answer"
        :value="option"
        :name="name"
        :input-id="optionIds[i]"
        :required="question.is_required"
        :invalid="showError"
      />
      <label :for="optionIds[i]" class="question-element-single-choice-label">
        {{ option }}
      </label>
    </div>
  </div>
</template>

<style lang="scss" scoped>
.question-element-single-choice-container {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.question-element-single-choice-element {
  display: flex;
  flex-direction: row;
  align-items: center;
  min-width: 0;
}

.question-element-single-choice-label {
  display: flex;
  align-items: center;
  min-width: 0;
  min-height: 24px;
  padding-left: 8px;
  overflow-wrap: anywhere;
}
</style>
