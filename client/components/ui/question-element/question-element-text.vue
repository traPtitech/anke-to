<script lang="ts" setup>
import BaseInputText from '~/components/ui/base/base-input-text.vue';
import { useQuestionValidity, type QuestionElementMode, type QuestionElementOf } from './composables';
import QuestionAnswerEmpty from './question-answer-empty.vue';
import QuestionAnswerText from './question-answer-text.vue';
import QuestionAnswerView from './question-answer-view.vue';

const props = defineProps<{
  mode: QuestionElementMode;
}>();

const question = defineModel<QuestionElementOf<'Text'>>({ required: true });
const { showError } = useQuestionValidity(() => question.value);
</script>

<template>
  <QuestionAnswerView v-if="props.mode === 'view'">
    <QuestionAnswerText v-if="question.answer" :value="question.answer" />
    <QuestionAnswerEmpty v-else />
  </QuestionAnswerView>
  <BaseInputText
    v-else
    v-model="question.answer"
    class="question-element-text"
    :aria-label="question.title"
    placeholder="回答を入力"
    :required="question.is_required"
    :invalid="showError"
  />
</template>

<style lang="scss" scoped>
.question-element-text {
  width: 100%;
}
</style>
