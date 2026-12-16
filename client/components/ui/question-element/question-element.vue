<script lang="ts" setup>
import MarkdownBlock from '~/components/ui/markdown/markdown-block.vue';
import { useQuestionValidity, type QuestionElement, type QuestionElementMode } from './composables';
import QuestionAnswerClearButton from './question-answer-clear-button.vue';
import QuestionElementMultipleChoice from './question-element-multiple-choice.vue';
import QuestionElementNumber from './question-element-number.vue';
import QuestionElementScale from './question-element-scale.vue';
import QuestionElementSingleChoice from './question-element-single-choice.vue';
import QuestionElementTextLong from './question-element-text-long.vue';
import QuestionElementText from './question-element-text.vue';

const props = defineProps<{
  mode: QuestionElementMode;
  notice?: string;
}>();

const question = defineModel<QuestionElement>({ required: true });
const { error: validationErrorMessage, showError } = useQuestionValidity(
  () => question.value,
  () => props.mode === 'edit',
);
const constraintHint = computed(() => {
  if (props.mode !== 'edit') return undefined;
  const q = question.value;
  if (q.question_type === 'Text' || q.question_type === 'TextLong') {
    if (q.max_length !== undefined) {
      return `最大 ${q.max_length} 文字`;
    }
  }
  if (q.question_type === 'Number') {
    if (q.min_value !== undefined && q.max_value !== undefined) {
      return `入力範囲: ${q.min_value} 〜 ${q.max_value}`;
    }
    if (q.min_value !== undefined) {
      return `最小値: ${q.min_value}`;
    }
    if (q.max_value !== undefined) {
      return `最大値: ${q.max_value}`;
    }
  }
  return undefined;
});
const questionTypeLabelMap = {
  Text: '短文',
  TextLong: '長文',
  Number: '数値',
  SingleChoice: '単一選択',
  MultipleChoice: '複数選択',
  Scale: '評価',
} satisfies Record<QuestionElement['question_type'], string>;

const questionTypeLabel = computed(() => questionTypeLabelMap[question.value.question_type]);

// ラジオボタンと星は、一度選ぶと操作だけでは未回答に戻しにくい
const clearable = computed(
  () =>
    props.mode === 'edit' &&
    !question.value.is_required &&
    (question.value.question_type === 'SingleChoice' || question.value.question_type === 'Scale'),
);

const container = useTemplateRef<HTMLElement>('container');
const clearAnswer = () => {
  if (question.value.question_type !== 'SingleChoice' && question.value.question_type !== 'Scale') return;
  question.value.answer = undefined;
  // 解除ボタンが消えてフォーカスを失わないよう、同じ設問の選択肢に戻す
  container.value?.querySelector<HTMLInputElement>('input[type="radio"]')?.focus();
};
const titleId = useId();
</script>

<template>
  <!-- 中の入力欄や選択肢が、どの質問に属するかを支援技術に伝える -->
  <div ref="container" class="question-element-container" role="group" :aria-labelledby="titleId">
    <div class="question-element-header">
      <p class="question-element-title">
        <span :id="titleId" class="question-element-title-main">
          {{ question.title }}
        </span>
        <span v-if="question.is_required" class="question-element-required-chip">必須</span>
        <span v-else class="question-element-non-required-chip">任意</span>
        <span class="question-element-type-chip">{{ questionTypeLabel }}</span>
      </p>
      <QuestionAnswerClearButton v-if="clearable" :visible="question.answer !== undefined" @click="clearAnswer" />
    </div>
    <MarkdownBlock class="question-element-description" :content="question.description" />
    <p v-if="constraintHint" class="question-element-hint">
      <small>{{ constraintHint }}</small>
    </p>
    <p v-if="props.notice" class="question-element-hint question-element-notice" role="status">
      <small>{{ props.notice }}</small>
    </p>

    <QuestionElementText v-if="question.question_type === 'Text'" v-model="question" :mode="props.mode" />
    <QuestionElementTextLong v-if="question.question_type === 'TextLong'" v-model="question" :mode="props.mode" />
    <QuestionElementNumber v-if="question.question_type === 'Number'" v-model="question" :mode="props.mode" />
    <QuestionElementSingleChoice
      v-if="question.question_type === 'SingleChoice'"
      v-model="question"
      :mode="props.mode"
    />
    <QuestionElementMultipleChoice
      v-if="question.question_type === 'MultipleChoice'"
      v-model="question"
      :mode="props.mode"
    />
    <QuestionElementScale v-if="question.question_type === 'Scale'" v-model="question" :mode="props.mode" />
    <p v-if="props.mode === 'edit' && showError && validationErrorMessage" class="error-message">
      <small>{{ validationErrorMessage }}</small>
    </p>
  </div>
</template>

<style lang="scss" scoped>
.question-element-container {
  min-width: 0;
  padding: 20px 24px;
  border: 1px solid var(--app-surface-200);
  border-radius: 12px;
  background-color: var(--app-surface-0);
}

.question-element-header {
  min-width: 0;
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  gap: 12px;
  margin-bottom: 6px;
}

.question-element-title {
  min-width: 0;
  font-size: 17px;
  font-weight: 700;
  color: var(--app-text);
  margin-bottom: 4px;
  line-height: 1.4;
  overflow-wrap: anywhere;
}

.question-element-title-main {
  vertical-align: middle;
}

.question-element-required-chip,
.question-element-non-required-chip,
.question-element-type-chip {
  vertical-align: middle;
  display: inline-block;
  padding: 2px 8px;
  border-radius: var(--app-radius-md);
  font-size: 11px;
  font-weight: 700;
  flex-shrink: 0;
  margin-left: 8px;
}

.question-element-required-chip {
  background-color: hsl(0, 62%, 50%);
  color: white;
}

.question-element-non-required-chip {
  background-color: var(--app-surface-200);
  color: var(--app-text-muted);
}

.question-element-type-chip {
  background-color: var(--app-surface-100);
  color: inherit;
}

.question-element-description {
  min-width: 0;
  font-size: 13px;
  color: var(--app-text-muted);
  margin-bottom: 16px;
  line-height: 1.6;
}

.question-element-hint {
  margin-top: -8px;
  margin-bottom: 12px;
  color: var(--app-text-muted);
}

.error-message {
  margin-top: 8px;
  color: #f26451;
}
</style>
