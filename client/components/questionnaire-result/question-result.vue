<script lang="ts" setup>
import type { QuestionResult } from '~/components/questionnaire-result/composables/use-questionnaire-result';
import MarkdownBlock from '~/components/ui/markdown/markdown-block.vue';
import { questionTypeLabels } from '~/models/question';
import CopyRespondentsButton from './copy-respondents-button.vue';
import MultipleChoiceResult from './questionnaire-result-element/multiple-choice-result.vue';
import NumberResult from './questionnaire-result-element/number-result.vue';
import ScaleResult from './questionnaire-result-element/scale-result.vue';
import SingleChoiceResult from './questionnaire-result-element/single-choice-result.vue';
import TextLongResult from './questionnaire-result-element/text-long-result.vue';
import TextResult from './questionnaire-result-element/text-result.vue';

const props = defineProps<{
  result: QuestionResult;
  index: number;
  total: number;
  isAnonymous: boolean;
  questionnaireId: number;
}>();

const hasResponses = computed(() => props.result.responses.length > 0);
</script>

<template>
  <section class="question-result-card">
    <div class="question-result-header">
      <div class="question-result-title-block">
        <p class="question-result-order">Q{{ index }} / {{ total }}</p>
        <div class="question-result-title">
          {{ result.title }}
        </div>
        <div class="question-result-meta-chips">
          <span class="question-result-chip" :class="result.is_required ? 'is-required' : 'is-optional'">
            {{ result.is_required ? '必須' : '任意' }}
          </span>
          <span class="question-result-chip is-type">
            {{ questionTypeLabels[result.question_type] }}
          </span>
        </div>
      </div>

      <div class="question-result-summary">
        <span class="question-result-count">回答 {{ result.responses.length }} 件</span>
        <CopyRespondentsButton
          v-if="hasResponses && !props.isAnonymous"
          :respondents="result.responses.map((response) => response.respondent)"
          :action-label="`Q${index} の回答者をコピー`"
          show-label
        />
      </div>
    </div>
    <MarkdownBlock v-if="result.description" class="question-result-description" :content="result.description" />

    <div v-if="!hasResponses" class="question-result-empty">
      <Icon name="mdi:message-outline" size="20px" />
      <span>この質問にはまだ回答がありません。</span>
    </div>

    <template v-else>
      <TextResult
        v-if="result.question_type === 'Text'"
        :result="result"
        :is-anonymous="props.isAnonymous"
        :questionnaire-id="props.questionnaireId"
      />
      <TextLongResult
        v-else-if="result.question_type === 'TextLong'"
        :result="result"
        :is-anonymous="props.isAnonymous"
        :questionnaire-id="props.questionnaireId"
      />
      <NumberResult
        v-else-if="result.question_type === 'Number'"
        :result="result"
        :is-anonymous="props.isAnonymous"
        :questionnaire-id="props.questionnaireId"
      />
      <SingleChoiceResult
        v-else-if="result.question_type === 'SingleChoice'"
        :result="result"
        :is-anonymous="props.isAnonymous"
        :questionnaire-id="props.questionnaireId"
      />
      <MultipleChoiceResult
        v-else-if="result.question_type === 'MultipleChoice'"
        :result="result"
        :is-anonymous="props.isAnonymous"
        :questionnaire-id="props.questionnaireId"
      />
      <ScaleResult
        v-else-if="result.question_type === 'Scale'"
        :result="result"
        :is-anonymous="props.isAnonymous"
        :questionnaire-id="props.questionnaireId"
      />
    </template>
  </section>
</template>

<style scoped>
.question-result-card {
  padding: 16px;
  background-color: var(--app-surface-0);
  border: 1px solid var(--app-surface-200);
  border-radius: 12px;
}

.question-result-header {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
  align-items: flex-start;
  justify-content: space-between;
  margin-bottom: 8px;
}

.question-result-title-block {
  flex: 1 1 200px;
  min-width: 0;
}

.question-result-order {
  margin: 0 0 4px;
  font-size: 12px;
  font-weight: 700;
  color: var(--app-primary-700);
}

.question-result-title {
  min-width: 0;
  font-size: 18px;
  font-weight: bold;
  overflow-wrap: anywhere;
}

.question-result-meta-chips {
  display: inline-flex;
  flex-wrap: wrap;
  gap: 6px;
  margin-top: 6px;
}

.question-result-chip {
  display: inline-flex;
  align-items: center;
  padding: 2px 8px;
  font-size: 11px;
  font-weight: 700;
  border-radius: 999px;
}

.question-result-chip.is-required {
  color: var(--app-red-800);
  background-color: color-mix(in srgb, var(--app-red-500) 16%, white);
}

.question-result-chip.is-optional,
.question-result-chip.is-type {
  color: inherit;
  background-color: var(--app-surface-100);
}

.question-result-summary {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  align-items: center;
  margin-left: auto;
}

.question-result-count {
  font-size: 12px;
  color: inherit;
  white-space: nowrap;
}

.question-result-description {
  margin-bottom: 16px;
  font-size: 14px;
  color: var(--app-surface-600);
}

.question-result-empty {
  display: inline-flex;
  gap: 8px;
  align-items: center;
  padding: 10px 12px;
  color: inherit;
  border: 1px dashed var(--app-surface-300);
  border-radius: var(--app-radius-md);
}
</style>
