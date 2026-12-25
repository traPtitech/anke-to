<script lang="ts" setup>
import ButtonLink from '~/components/ui/button-link.vue';
import QuestionElement from '~/components/ui/question-element/question-element.vue';
import UserChip from '~/components/ui/user-chip.vue';
import type { GatewayQuestionnaire } from '~/models/questionnaire';
import type { GatewayResponse } from '~/models/response';
import { buildQuestionElements } from '~/components/ui/question-element/answers';

const props = withDefaults(
  defineProps<{
    questionnaire: GatewayQuestionnaire;
    response: GatewayResponse;
    backTo?: string;
    backLabel?: string;
    showBackNavigation?: boolean;
    showEditAction?: boolean;
  }>(),
  {
    backLabel: 'アンケート詳細画面に戻る',
    showBackNavigation: true,
    showEditAction: true,
  },
);

const bodies = computed(() => buildQuestionElements(props.questionnaire.questions, props.response));

const isDraft = computed(() => props.response.is_draft);
const respondent = computed(() => props.response.respondent);
const { isDueOver } = useResponseDeadline(() => props.questionnaire.response_due_date_time);

const resolvedBackTo = computed(() => props.backTo ?? `/questionnaires/${props.questionnaire.questionnaire_id}`);
</script>

<template>
  <div class="response-detail-container">
    <div v-if="props.showBackNavigation" class="response-detail-nav">
      <ButtonLink variant="secondary" :to="resolvedBackTo">
        <Icon name="mdi:chevron-left" size="24px" />
        <span>{{ props.backLabel }}</span>
      </ButtonLink>
    </div>

    <div class="response-detail-title-row">
      <div class="response-detail-title-area">
        <div class="response-detail-badge-row">
          <span v-if="isDraft" class="response-badge response-badge-draft">
            <Icon name="mdi:file-document-edit-outline" size="14px" />
            下書き
          </span>
          <span v-else class="response-badge response-badge-submitted">
            <Icon name="mdi:check-circle-outline" size="14px" />
            回答済み
          </span>
        </div>
        <h1 class="response-detail-title">{{ questionnaire.title }}</h1>
        <div v-if="respondent" class="response-detail-respondent-row">
          <span class="response-detail-respondent-label">回答者</span>
          <UserChip :username="respondent" />
        </div>
      </div>
    </div>

    <div class="question-elements">
      <QuestionElement v-for="body in bodies" :key="body.question_id" :model-value="body" :mode="'view'" />
    </div>

    <div v-if="props.showEditAction" class="response-detail-footer">
      <ButtonLink
        v-if="!isDueOver"
        variant="primary"
        class="response-edit-button"
        :to="`/responses/${response.response_id}/edit`"
      >
        <Icon name="mdi:pencil" size="18px" />
        <span>{{ isDraft ? '回答を続ける' : '編集する' }}</span>
      </ButtonLink>
      <small v-else class="response-edit-note">回答期限を過ぎているため、この回答は編集できません。</small>
    </div>
  </div>
</template>

<style scoped>
.response-detail-container {
  display: flex;
  flex-direction: column;
  gap: 20px;
  width: 100%;
  max-width: 800px;
  padding-bottom: 24px;
  margin: 0 auto;
}

.response-detail-nav {
  display: flex;
  align-items: center;
}

.response-detail-title-row {
  display: flex;
  gap: 16px;
  align-items: flex-start;
  justify-content: space-between;
  padding: 24px 28px;
  background-color: var(--app-surface-0);
  border: 1px solid var(--app-surface-200);
  border-radius: 12px;
}

.response-detail-title-area {
  display: flex;
  flex: 1;
  flex-direction: column;
  gap: 8px;
  min-width: 0;
}

.response-detail-badge-row {
  display: flex;
  gap: 6px;
}

.response-badge {
  display: inline-flex;
  gap: 4px;
  align-items: center;
  padding: 3px 10px;
  font-size: 12px;
  font-weight: 600;
  border-radius: 999px;
}

.response-badge-draft {
  color: white;
  background-color: var(--app-primary-500);
}

.response-badge-submitted {
  color: var(--app-green-700);
  background-color: color-mix(in srgb, var(--app-green-500) 15%, white);
  border: 1px solid var(--app-green-200);
}

.response-detail-title {
  margin: 0;
  font-size: 22px;
  font-weight: 700;
  line-height: 1.4;
  color: var(--app-text);
  overflow-wrap: anywhere;
}

.response-detail-respondent-row {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  align-items: center;
  margin-top: 12px;
}

.response-detail-respondent-label {
  font-size: 12px;
  font-weight: 600;
  color: var(--app-text-muted);
}

.response-edit-button {
  display: flex;
  flex-shrink: 0;
  gap: 6px;
  align-items: center;
  white-space: nowrap;
}

.question-elements {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.response-detail-footer {
  display: flex;
  justify-content: flex-end;
  padding-top: 8px;
}

.response-edit-note {
  color: var(--app-text-muted);
}

@media screen and (max-width: 600px) {
  .response-detail-title-row {
    flex-direction: column;
    align-items: stretch;
    padding: 20px;
  }

  .response-edit-button {
    justify-content: center;
    width: 100%;
  }
}
</style>
