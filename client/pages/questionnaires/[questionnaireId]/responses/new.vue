<script lang="ts" setup>
import { findLatestDraft } from '~/models/response';
import { checkIsDueOver } from '~/models/questionnaire';
import ButtonLink from '~/components/ui/button-link.vue';
import ResponseForm from '~/components/response-form/response-form.vue';
import DetailLoadingIndicator from '~/components/ui/page-state/detail-loading-indicator.vue';
import ErrorStatePanel from '~/components/ui/page-state/error-state-panel.vue';
import { usePageSeo } from '~/composables/use-page-seo';
import { useGetQuestionnaire, useGetQuestionnaireResponses } from '~/composables/type-fetch/anke-to/client';

const questionnaireId = useRouteQuestionnaireId();
const { data, error } = useGetQuestionnaire(questionnaireId);
const { data: myResponses, error: myResponsesError } = useGetQuestionnaireResponses(questionnaireId, {
  onlyMyResponse: true,
});

// 入力開始後に期限を過ぎてもフォームは破棄しない。送信可否はフォーム側でも判定する。
const unavailable = computed(() => {
  const questionnaire = data.value;
  if (!questionnaire) return undefined;
  if (!questionnaire.is_published) {
    return { reason: 'このアンケートはまだ公開されていないため回答できません。' };
  }
  if (checkIsDueOver(questionnaire)) {
    return { reason: '回答期限を過ぎているため回答できません。' };
  }
  if (questionnaire.is_duplicate_answer_allowed) return undefined;
  const responses = myResponses.value ?? [];
  if (responses.some((response) => !response.is_draft)) {
    return { reason: 'すでに回答済みです。重複回答は許可されていないため、再度回答することができません。' };
  }
  const draft = findLatestDraft(responses);
  if (draft) {
    return {
      reason:
        'このアンケートには作成中の下書きがあります。重複回答は許可されていないため、下書きの続きから回答してください。',
      draft,
    };
  }
  return undefined;
});

usePageSeo({
  title: computed(() => (data.value ? `「${data.value.title}」に回答` : '読み込み中...')),
  description: 'アンケートへの新規回答を作成します。',
});
</script>

<template>
  <ErrorStatePanel
    v-if="error || myResponsesError"
    title="アンケートの取得に失敗しました"
    :message="error?.message || myResponsesError?.message"
  />
  <div v-else-if="!data || myResponses === undefined">
    <DetailLoadingIndicator variant="questionnaire" />
  </div>
  <div v-else-if="unavailable" class="state-panel state-panel-warning" role="alert">
    <Icon name="mdi:alert-outline" size="72px" class="state-panel-icon" />
    <p class="state-panel-title">現在このアンケートには回答できません</p>
    <p class="state-panel-message">
      {{ unavailable.reason }}
    </p>
    <div class="state-panel-actions">
      <ButtonLink v-if="unavailable.draft" variant="primary" :to="`/responses/${unavailable.draft.response_id}/edit`">
        <Icon name="mdi:file-document-edit" size="20px" />
        <span>下書きの続きを書く</span>
      </ButtonLink>
      <ButtonLink variant="secondary" :to="`/questionnaires/${questionnaireId}`" class="back-to-detail-link">
        <Icon name="mdi:chevron-left" size="20px" />
        <span>アンケート詳細画面に戻る</span>
      </ButtonLink>
    </div>
  </div>
  <ResponseForm v-else :key="data.questionnaire_id" :questionnaire="data" />
</template>

<style scoped lang="scss">
.state-panel {
  display: flex;
  flex-direction: column;
  gap: 12px;
  align-items: center;
  text-align: center;
  width: 100%;
  max-width: 800px;
  margin: 16px auto;
  padding: 20px;
  border-radius: 12px;
  background-color: var(--p-surface-0);
}

.state-panel-warning {
  border: 1px solid var(--p-surface-300);
  color: var(--p-text-color);
}

.state-panel-title {
  margin: 0;
  font-weight: 700;
  font-size: 20px;
  line-height: 1.4;
}

.state-panel-message {
  margin: 0;
  line-height: 1.7;
  color: var(--p-text-muted-color);
}

.cannot-respond-message {
  color: inherit;
}

.state-panel-actions {
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  gap: 12px;
  margin-top: 1.5rem;
}
</style>
