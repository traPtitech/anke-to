<script lang="ts" setup>
import BaseRating from '~/components/ui/base/base-rating.vue';
import { useQuestionValidity, type QuestionElementMode, type QuestionElementOf } from './composables';
import QuestionAnswerEmpty from './question-answer-empty.vue';
import QuestionAnswerText from './question-answer-text.vue';
import QuestionAnswerView from './question-answer-view.vue';

const props = defineProps<{
  mode: QuestionElementMode;
}>();

const question = defineModel<QuestionElementOf<'Scale'>>({ required: true });
const { showError } = useQuestionValidity(() => question.value);

// Rating は 1..stars の 1-based 値を使うため、min_value..max_value と相互変換する
const answerModel = computed({
  get: () => (question.value.answer === undefined ? undefined : question.value.answer - question.value.min_value + 1),
  set: (value: number | null | undefined) => {
    question.value.answer = value === null || value === undefined ? undefined : value + question.value.min_value - 1;
  },
});

const name = `scale-input-${useId()}`;
</script>

<template>
  <QuestionAnswerView v-if="props.mode === 'view'">
    <span v-if="question.answer !== undefined" class="scale-answer-display">
      <Icon name="mdi:star" size="16px" class="scale-answer-star" />
      <QuestionAnswerText>
        {{ question.answer }} / {{ question.max_value }}
        <span class="scale-answer-sub">({{ question.min_label }} — {{ question.max_label }})</span>
      </QuestionAnswerText>
    </span>
    <QuestionAnswerEmpty v-else />
  </QuestionAnswerView>
  <div v-else class="question-element-scale-container">
    <span class="scale-edge-label">{{ question.min_label }}</span>
    <div class="rating-wrapper">
      <BaseRating
        v-model="answerModel"
        :name="name"
        :aria-label="question.title"
        :min-value="question.min_value"
        :required="question.is_required"
        :stars="Math.max(0, question.max_value - question.min_value + 1)"
        :invalid="showError"
      />
      <div class="rating-labels">
        <span class="rating-label">{{ question.min_value }}</span>
        <span class="rating-label">{{ question.max_value }}</span>
      </div>
    </div>
    <span class="scale-edge-label">{{ question.max_label }}</span>
  </div>
</template>

<style scoped>
.question-element-scale-container {
  display: flex;
  flex-direction: row;
  gap: 12px;
  align-items: center;
  min-width: 0;
}

.scale-edge-label {
  min-width: 0;
  max-width: 100%;
  font-size: 13px;
  color: var(--app-text-muted);
  overflow-wrap: anywhere;
}

.rating-wrapper {
  display: flex;
  flex-shrink: 0;
  flex-direction: column;
  align-items: center;
}

.rating-labels {
  display: flex;
  justify-content: space-between;
  width: 100%;
  margin-top: 4px;
}

.rating-label {
  display: inline-block;
  width: 20px;
  font-size: 12px;
  color: var(--app-text-muted);
  text-align: center;
}

.scale-answer-display {
  display: inline-flex;
  gap: 6px;
  align-items: center;
  max-width: 100%;
}

.scale-answer-star {
  color: var(--app-yellow-400);
}

.scale-answer-sub {
  margin-left: 4px;
  font-size: 12px;
  color: var(--app-text-muted);
}

@media screen and (max-width: 480px) {
  .question-element-scale-container {
    flex-direction: column;
    gap: 12px;
    align-items: flex-start;
  }
}
</style>
