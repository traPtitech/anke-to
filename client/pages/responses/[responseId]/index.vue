<script lang="ts" setup>
import ResponseDetail from '~/components/response-detail/response-detail.vue';
import DetailLoadingIndicator from '~/components/ui/page-state/detail-loading-indicator.vue';
import ErrorStatePanel from '~/components/ui/page-state/error-state-panel.vue';
import { usePageSeo } from '~/composables/use-page-seo';
import { useIsMyResponse } from '~/composables/use-is-my-response';
import { useGetResponseWithQuestionnaire } from '~/composables/type-fetch/anke-to/client';

const responseId = useRouteResponseId();
const { response, responseError, questionnaire, questionnaireError, refresh } =
  useGetResponseWithQuestionnaire(responseId);
// 他人や匿名の回答は編集できないので、自分の回答と分かったときだけ編集の導線を出す
// 自分の回答かどうかを確かめられなかったときは導線を残す (他人の回答ならサーバーが編集を拒否する)
const { data: isMine, error: isMineError } = useIsMyResponse(responseId, () => response.value?.questionnaire_id);

usePageSeo({
  title: computed(() => (questionnaire.value ? `「${questionnaire.value.title}」への回答` : '読み込み中...')),
  description: '回答内容の詳細を確認できます。',
});
</script>

<template>
  <div class="response-page-state">
    <ErrorStatePanel
      v-if="responseError || questionnaireError"
      title="回答の取得に失敗しました"
      :message="responseError?.message || questionnaireError?.message"
      :show-retry="true"
      @retry="refresh"
    />
    <DetailLoadingIndicator v-else-if="!questionnaire || !response" variant="response" />
    <ResponseDetail
      v-else
      :questionnaire="questionnaire"
      :response="response"
      :show-edit-action="isMine === true || !!isMineError"
    />
  </div>
</template>

<style lang="scss" scoped>
.response-page-state {
  display: flex;
  flex-direction: column;
  gap: 16px;
}
</style>
