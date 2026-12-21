<script lang="ts" setup>
import ButtonLink from '~/components/ui/button-link.vue';
import QuestionnaireRespondentsContainer from '~/components/ui/questionnaire/respondents-container.vue';
import ResultTitleContainer from '~/components/ui/questionnaire/result-title-container.vue';
import type { GatewayQuestionnaire } from '~/models/questionnaire';
import type { GatewayResponse } from '~/models/response';
import { useQuestionnaireResult } from './composables/use-questionnaire-result';
import QuestionnaireResultExportDialog from './questionnaire-result-export-dialog.vue';
import QuestionResult from './question-result.vue';
import { useProgressiveCount } from '~/composables/use-progressive-count';

const props = defineProps<{
  questionnaire: GatewayQuestionnaire;
  responses: GatewayResponse[];
}>();

const { results } = useQuestionnaireResult(
  () => props.questionnaire,
  () => props.responses,
);
// 集計の表 (DataTable) は 1 つでも描画が重いため、最初の設問だけ先に表示し、残りは後から下に追加する
const visibleQuestionCount = useProgressiveCount(() => results.value.length, { initial: 2, step: 1 });
const visibleResults = computed(() => results.value.slice(0, visibleQuestionCount.value));

const submittedResponses = computed(() => props.responses.filter((response) => !response.is_draft));
const submittedResponseCount = computed(() => submittedResponses.value.length);

const firstResponsePath = computed(() => {
  const firstResponseId = submittedResponses.value[0]?.response_id;
  if (firstResponseId === undefined) {
    return null;
  }

  return `/questionnaires/${props.questionnaire.questionnaire_id}/result/${firstResponseId}`;
});
</script>

<template>
  <div class="questionnaire-result-container">
    <div class="result-header">
      <ButtonLink variant="secondary" :to="`/questionnaires/${props.questionnaire.questionnaire_id}`">
        <Icon name="mdi:chevron-left" size="24px" />
        <span>アンケート詳細画面に戻る</span>
      </ButtonLink>

      <div class="result-header-actions">
        <ButtonLink
          v-if="firstResponsePath && !props.questionnaire.is_anonymous"
          variant="secondary"
          :to="firstResponsePath"
        >
          <Icon name="mdi:file-document-multiple-outline" size="18px" />
          <span>個別の回答を見る ({{ submittedResponseCount }}件)</span>
        </ButtonLink>

        <QuestionnaireResultExportDialog :questionnaire="props.questionnaire" :responses="props.responses" />
      </div>
    </div>

    <section class="result-info-section">
      <ResultTitleContainer :questionnaire="props.questionnaire" />
      <QuestionnaireRespondentsContainer
        :questionnaire="props.questionnaire"
        :response-count="submittedResponseCount"
      />
    </section>

    <section class="result-questions-section">
      <div class="result-questions-header">
        <h2>質問ごとの結果</h2>
      </div>

      <QuestionResult
        v-for="(result, i) in visibleResults"
        :key="i"
        :result="result"
        :index="i + 1"
        :total="results.length"
        :is-anonymous="props.questionnaire.is_anonymous"
        :questionnaire-id="props.questionnaire.questionnaire_id"
      />
    </section>
  </div>
</template>

<style lang="scss" scoped>
.questionnaire-result-container {
  display: flex;
  flex-direction: column;
  gap: 16px;
  width: 100%;
  max-width: 1080px;
  margin: 0 auto;
  padding-bottom: 50vh;
}

.result-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
}

.result-header-actions {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}

.result-info-section,
.result-questions-section {
  display: flex;
  flex-direction: column;
  gap: 16px;
  min-width: 0;
  border: 1px solid var(--app-surface-200);
  border-radius: 12px;
  padding: 20px;
  background-color: var(--app-surface-0);
}

.result-info-section {
  overflow-wrap: anywhere;
}

.result-info-section :deep(.ui-chip) {
  max-width: 100%;
  min-width: 0;
}

.result-info-section :deep(.user-chip-name) {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.result-info-section :deep(.dialog-user-name) {
  min-width: 0;
  overflow-wrap: anywhere;
}

.result-questions-section {
  gap: 14px;
}

.result-questions-header {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: 8px;
  padding-bottom: 8px;
  border-bottom: 1px solid var(--app-surface-200);
}

.result-questions-header h2 {
  margin: 0;
  font-size: 19px;
}
</style>
