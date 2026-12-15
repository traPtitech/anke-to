<script lang="ts" setup>
import ResponseForm from '~/components/response-form/response-form.vue';
import DetailLoadingIndicator from '~/components/ui/page-state/detail-loading-indicator.vue';
import ErrorStatePanel from '~/components/ui/page-state/error-state-panel.vue';
import { usePageSeo } from '~/composables/use-page-seo';
import { useIsMyResponse } from '~/composables/use-is-my-response';
import { useGetResponseWithQuestionnaire } from '~/composables/type-fetch/anke-to/client';

const responseId = useRouteResponseId();
const { response, responseError, questionnaire, questionnaireError, refresh } =
  useGetResponseWithQuestionnaire(responseId);
const {
  data: isMine,
  error: isMineError,
  refresh: refreshIsMine,
} = useIsMyResponse(responseId, () => response.value?.questionnaire_id);

const handleRetry = async () => {
  await refresh();
  await refreshIsMine();
};

usePageSeo({
  title: computed(() => (questionnaire.value ? `「${questionnaire.value.title}」への回答を編集` : '読み込み中...')),
  description: '送信済み回答の内容を編集します。',
});
</script>

<template>
  <div class="response-edit-page-state">
    <ErrorStatePanel
      v-if="responseError || questionnaireError || isMineError"
      title="回答編集データの取得に失敗しました"
      :message="responseError?.message || questionnaireError?.message || isMineError?.message"
      :show-retry="true"
      @retry="handleRetry"
    />
    <DetailLoadingIndicator
      v-else-if="!questionnaire || !response || isMine === undefined || isMine === null"
      variant="response"
    />
    <ErrorStatePanel
      v-else-if="!isMine"
      title="この回答は編集できません"
      message="自分の回答だけを編集できます。"
      :show-retry="false"
    />
    <ResponseForm v-else :key="response.response_id" :questionnaire="questionnaire" :response="response" />
  </div>
</template>

<style lang="scss" scoped>
.response-edit-page-state {
  display: flex;
  flex-direction: column;
  gap: 16px;
}
</style>
