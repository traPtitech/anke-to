<script lang="ts" setup>
import BaseInputNumber from '~/components/ui/base/base-input-number.vue';
import { useQuestionValidity, type QuestionElementMode, type QuestionElementOf } from './composables';
import QuestionAnswerEmpty from './question-answer-empty.vue';
import QuestionAnswerText from './question-answer-text.vue';
import QuestionAnswerView from './question-answer-view.vue';

const props = defineProps<{
  mode: QuestionElementMode;
}>();

const question = defineModel<QuestionElementOf<'Number'>>({ required: true });
const { showError } = useQuestionValidity(() => question.value);

const answerModel = computed({
  get: () => question.value.answer,
  set: (val: number | null) => {
    if (val === null) {
      question.value.answer = undefined;
    } else {
      question.value.answer = val;
    }
  },
});
</script>

<template>
  <QuestionAnswerView v-if="props.mode === 'view'">
    <QuestionAnswerText v-if="question.answer !== undefined" :value="question.answer" />
    <QuestionAnswerEmpty v-else />
  </QuestionAnswerView>
  <!-- BaseInputNumber は max-fraction-digits 未指定だと整数のみになるため、OpenAPI number (double) 向けに小数を許容する -->
  <BaseInputNumber
    v-else
    v-model="answerModel"
    class="question-element-number"
    :aria-label="question.title"
    placeholder="回答を入力"
    :max-fraction-digits="10"
    :required="question.is_required"
    :invalid="showError"
  />
</template>

<style lang="scss" scoped>
.question-element-number {
  width: min(100%, 240px);
}
</style>
