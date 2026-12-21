<script lang="ts" setup>
import BaseTextarea from '~/components/ui/base/base-textarea.vue';
import { useQuestionValidity, type QuestionElementMode, type QuestionElementOf } from './composables';
import QuestionAnswerEmpty from './question-answer-empty.vue';
import QuestionAnswerText from './question-answer-text.vue';
import QuestionAnswerView from './question-answer-view.vue';

const props = defineProps<{
  mode: QuestionElementMode;
}>();

const question = defineModel<QuestionElementOf<'TextLong'>>({ required: true });
const { showError } = useQuestionValidity(() => question.value);
</script>

<template>
  <QuestionAnswerView v-if="props.mode === 'view'">
    <QuestionAnswerText v-if="question.answer" :value="question.answer" />
    <QuestionAnswerEmpty v-else />
  </QuestionAnswerView>
  <BaseTextarea
    v-else
    v-model="question.answer"
    class="question-element-text-long"
    :aria-label="question.title"
    placeholder="回答を入力"
    auto-resize
    :required="question.is_required"
    :invalid="showError"
  />
</template>

<style lang="scss" scoped>
.question-element-text-long {
  width: 100%;
}
</style>
