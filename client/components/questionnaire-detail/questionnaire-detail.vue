<script lang="ts" setup>
import BaseButton from '~/components/ui/base/base-button.vue';
import QuestionnaireBasicInfoContainer from '~/components/ui/questionnaire/basic-info-container.vue';
import QuestionnaireMiscInfoContainer from '~/components/ui/questionnaire/misc-info-container.vue';
import QuestionnaireRespondentsContainer from '~/components/ui/questionnaire/respondents-container.vue';
import QuestionnaireTitleContainer from '~/components/ui/questionnaire/title-container.vue';
import { useMe } from '~/composables/type-fetch/anke-to/client';
import type { GatewayResponse } from '~/models/response';
import { useQuestionnaireActions } from './action';
import QuestionnaireActions from './questionnaire-actions.vue';
import QuestionnaireAdminActions from './questionnaire-admin-actions.vue';
import QuestionnaireMyResponsesContainer from './questionnaire-my-responses-container.vue';
import type { QuestionnaireDetail } from './type';

const props = defineProps<{
  detail: QuestionnaireDetail;
  myResponses: GatewayResponse[];
}>();

const { data: me } = useMe();
const { actionDuplicate } = useQuestionnaireActions();
const isQuestionnaireAdmin = computed(() => props.detail.admins.includes(me.value?.name ?? ''));
</script>

<template>
  <div class="detail-page">
    <div class="detail-title-area">
      <QuestionnaireTitleContainer :questionnaire="detail" />
    </div>

    <div class="detail-columns">
      <div class="detail-main">
        <section v-if="isQuestionnaireAdmin" class="main-section">
          <QuestionnaireAdminActions :detail="detail" />
        </section>

        <section class="main-section">
          <QuestionnaireActions :detail="detail" :my-responses="myResponses" />
        </section>

        <section class="main-section">
          <QuestionnaireMyResponsesContainer :detail="detail" :responses="myResponses" />
        </section>

        <BaseButton severity="secondary" outlined class="duplicate-button" @click="actionDuplicate(detail)">
          <Icon name="mdi:content-copy" size="20px" />
          <span>コピーして新しいアンケートを作る</span>
        </BaseButton>
      </div>

      <aside class="detail-sidebar">
        <QuestionnaireBasicInfoContainer :questionnaire="detail" />
        <QuestionnaireRespondentsContainer :questionnaire="detail" />
        <QuestionnaireMiscInfoContainer :questionnaire="detail" />
      </aside>
    </div>
  </div>
</template>

<style lang="scss" scoped>
.detail-page {
  --detail-section-radius: 6px;
  width: 100%;
  max-width: 1080px;
  margin: 0 auto;
  display: flex;
  flex-direction: column;
  gap: 24px;
  padding-bottom: 50vh;
  container-type: inline-size;
}

.detail-title-area {
  border: 1px solid var(--app-surface-200);
  background-color: var(--app-surface-0);
  border-radius: var(--detail-section-radius);
  padding: 32px;
}

.detail-title-area :deep(h1) {
  margin: 0 0 8px;
  font-size: 24px;
  font-weight: 700;
  line-height: 1.4;
  overflow-wrap: anywhere;
}

.detail-columns {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 320px;
  gap: 32px;
  align-items: start;
}

.detail-main {
  display: flex;
  flex-direction: column;
  min-width: 0;
  gap: 28px;
}

.main-section {
  min-width: 0;
  padding: 24px;
  border-radius: var(--detail-section-radius);
  border: 1px solid var(--app-surface-200);
  background-color: var(--app-surface-0);
}

.duplicate-button {
  width: 100%;
}

.detail-sidebar {
  display: flex;
  flex-direction: column;
  min-width: 0;
  gap: 28px;
  overflow-wrap: anywhere;
  padding: 20px;
  border: 1px solid var(--app-surface-200);
  border-radius: var(--detail-section-radius);
  background-color: var(--app-surface-0);
  position: sticky;
  top: 24px;
}

@container (max-width: 768px) {
  .detail-columns {
    grid-template-columns: minmax(0, 1fr);
    gap: 20px;
  }

  .detail-sidebar {
    position: static;
  }
}

@container (max-width: 480px) {
  .detail-title-area {
    padding: 20px;
  }

  .detail-title-area :deep(h1) {
    font-size: 20px;
  }

  .main-section {
    padding: 16px;
  }

  .detail-sidebar {
    padding: 16px;
  }
}
</style>
