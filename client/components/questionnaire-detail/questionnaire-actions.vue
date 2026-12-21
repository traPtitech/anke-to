<script lang="ts" setup>
import BaseToggleSwitch from '~/components/ui/base/base-toggle-switch.vue';
import { canViewResults } from '~/models/questionnaire';
import { findLatestDraft } from '~/models/response';
import ButtonLink from '~/components/ui/button-link.vue';
import { useGetMyRemindStatus, useMe } from '~/composables/type-fetch/anke-to/client';
import { useQuestionnaireActions } from './action';
import type { QuestionnaireDetail } from './type';

const props = defineProps<{
  detail: QuestionnaireDetail;
  myResponses: {
    response_id: number;
    modified_at: string;
    is_draft: boolean;
  }[];
}>();

const { data: me } = useMe();
const { actionRespondLater, actionNotRespond } = useQuestionnaireActions();
const { data: myRemindStatus } = useGetMyRemindStatus(props.detail.questionnaire_id);

const latestDraft = computed(() => findLatestDraft(props.myResponses));
const hasSubmittedResponse = computed(() => props.myResponses.some((response) => !response.is_draft));
const { isDueOver } = useResponseDeadline(() => props.detail.response_due_date_time);
const canRespond = computed(
  () =>
    props.detail.is_published &&
    !isDueOver.value &&
    (props.detail.is_duplicate_answer_allowed || !hasSubmittedResponse.value),
);

// 一覧のメニューと同じ判定にする (未公開のうちは結果を見せない)
const canViewResult = computed(() =>
  canViewResults({
    is_published: props.detail.is_published,
    response_viewable_by: props.detail.response_viewable_by,
    is_administrated_by_me: props.detail.admins.includes(me.value?.name ?? ''),
    has_my_response: hasSubmittedResponse.value,
  }),
);

// 押した直後から表示を切り替え、続けて押されても取りこぼさないよう送信は押された順に1つずつ行う。
// 送り終わったらサーバーの値 (取り直した値) の表示に戻す
const pendingRemind = ref<boolean | null>(null);
const isRemindEnabled = computed(() => pendingRemind.value ?? myRemindStatus.value?.is_remind_enabled ?? false);

const remindSwitchId = computed(() => `questionnaire-remind-switch-${props.detail.questionnaire_id}`);

let remindQueue: Promise<void> = Promise.resolve();
let latestRemindRequest = 0;
const handleRemindSwitchUpdate = (nextValue: boolean | undefined) => {
  const isEnabled = nextValue ?? false;

  if (isEnabled === isRemindEnabled.value) {
    return;
  }

  pendingRemind.value = isEnabled;
  const request = ++latestRemindRequest;
  const questionnaireId = props.detail.questionnaire_id;
  // 各操作は失敗をトーストで知らせて reject しないので、1つが失敗しても後の送信は続く
  remindQueue = remindQueue
    .then(() => (isEnabled ? actionRespondLater(questionnaireId) : actionNotRespond(questionnaireId)))
    .finally(() => {
      if (request === latestRemindRequest) pendingRemind.value = null;
    });
};
</script>

<template>
  <div class="questionnaire-actions-container">
    <div class="questionnaire-actions-row-primary">
      <ButtonLink v-if="latestDraft && canRespond" variant="primary" :to="`/responses/${latestDraft.response_id}/edit`">
        <Icon name="mdi:file-document-edit" size="20px" />
        <span>下書きの続きを書く</span>
      </ButtonLink>
      <ButtonLink
        v-else
        variant="primary"
        :to="`/questionnaires/${detail.questionnaire_id}/responses/new`"
        :disabled="!canRespond"
      >
        <Icon name="mdi:send" size="20px" />
        <span>回答する</span>
      </ButtonLink>
      <ButtonLink
        variant="secondary"
        :to="`/questionnaires/${detail.questionnaire_id}/result`"
        :disabled="!canViewResult"
      >
        <Icon name="mdi:text-box-multiple-outline" size="20px" />
        <span>結果を見る</span>
      </ButtonLink>
    </div>
    <div class="questionnaire-actions-row-secondary">
      <ButtonLink variant="secondary" size="sm" :to="`/questionnaires/${detail.questionnaire_id}/questions`">
        <Icon name="mdi:format-list-bulleted" size="18px" />
        <span>質問一覧を見る</span>
      </ButtonLink>
      <div class="remind-switch-item">
        <BaseToggleSwitch
          :input-id="remindSwitchId"
          :disabled="!canRespond"
          :model-value="isRemindEnabled"
          @update:model-value="handleRemindSwitchUpdate"
        />
        <label class="remind-switch-label" :for="remindSwitchId">このアンケートに関するリマインドを受け取る</label>
      </div>
    </div>
  </div>
</template>

<style lang="scss" scoped>
.questionnaire-actions-container {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.questionnaire-actions-row-primary {
  display: grid;
  grid-template-columns: 2fr 1fr;
  gap: 8px;
}

.questionnaire-actions-row-secondary {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.questionnaire-action-button {
  display: flex;
  align-items: center;
  gap: 8px;
  flex: 1;
  justify-content: center;
}

.remind-switch-item {
  display: inline-flex;
  align-items: center;
  gap: 10px;
}

.remind-switch-label {
  font-size: 14px;
  font-weight: 500;
  color: var(--app-text);
  cursor: pointer;
}

@container (max-width: 480px) {
  .questionnaire-actions-row-primary {
    grid-template-columns: 1fr;
  }
}
</style>
