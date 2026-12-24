<script lang="ts" setup>
import ButtonLink from '~/components/ui/button-link.vue';
import MarkdownBlock from '~/components/ui/markdown/markdown-block.vue';
import QuestionElement from '~/components/ui/question-element/question-element.vue';
import { responseViewableByOptionsMap, type GatewayQuestionnaire } from '~/models/questionnaire';
import type { ResponseFormState } from './store';

const props = defineProps<{
  questionnaire: GatewayQuestionnaire;
  disabled: boolean;
}>();

const state = defineModel<ResponseFormState>({ required: true });

const dueDateString = computed(() => {
  if (props.questionnaire.response_due_date_time === undefined) return '期限なし';
  return formatDate(new Date(props.questionnaire.response_due_date_time));
});
</script>

<template>
  <form class="response-form-container" @submit.prevent>
    <div class="response-form-nav">
      <ButtonLink variant="secondary" :to="`/questionnaires/${props.questionnaire.questionnaire_id}`">
        <Icon name="mdi:chevron-left" size="24px" />
        <span>アンケート詳細画面に戻る</span>
      </ButtonLink>
    </div>

    <div class="response-form-title-row">
      <div class="response-form-title-area">
        <div class="response-form-meta-chips">
          <span v-if="props.questionnaire.is_anonymous" class="meta-chip">
            <Icon name="mdi:incognito" size="13px" />
            匿名
          </span>
          <span class="meta-chip">
            <Icon name="mdi:eye-outline" size="13px" />
            {{ responseViewableByOptionsMap[props.questionnaire.response_viewable_by] }}公開
          </span>
          <span
            class="meta-chip"
            :class="{
              'meta-chip-deadline': props.questionnaire.response_due_date_time !== undefined,
            }"
          >
            <Icon name="mdi:clock-outline" size="13px" />
            {{ dueDateString }}
          </span>
        </div>
        <h1 class="response-form-title">{{ props.questionnaire.title }}</h1>
        <MarkdownBlock
          v-if="props.questionnaire.description"
          class="response-form-description"
          :content="props.questionnaire.description"
        />
      </div>
    </div>

    <fieldset class="question-elements" :disabled="disabled" :inert="disabled">
      <QuestionElement
        v-for="(_, i) in state.body"
        :key="i"
        v-model="state.body[i]"
        :mode="'edit'"
        :notice="state.notices[i]"
      />
    </fieldset>

    <div class="form-action-buttons-container">
      <div class="form-action-buttons">
        <slot name="buttons" />
      </div>
    </div>
  </form>
</template>

<style scoped>
.response-form-container {
  box-sizing: content-box;
  display: flex;
  flex-direction: column;
  gap: 20px;
  width: 100%;
  max-width: 800px;
  padding-right: 176px;
  padding-bottom: 50vh;
  margin: 0 auto;
}

.response-form-nav {
  display: flex;
  align-items: center;
}

.response-form-title-row {
  display: flex;
  gap: 16px;
  align-items: flex-start;
  justify-content: space-between;
  padding: 24px 28px;
  background-color: var(--app-surface-0);
  border: 1px solid var(--app-surface-200);
  border-radius: 12px;
}

.response-form-title-area {
  display: flex;
  flex: 1;
  flex-direction: column;
  gap: 8px;
  min-width: 0;
}

.response-form-meta-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.meta-chip {
  display: inline-flex;
  gap: 4px;
  align-items: center;
  padding: 3px 10px;
  font-size: 12px;
  font-weight: 500;
  color: var(--app-text-muted);
  background-color: color-mix(in srgb, var(--app-surface-0) 70%, var(--app-surface-100));
  border: 1px solid var(--app-surface-200);
  border-radius: 999px;
}

.meta-chip-deadline {
  color: var(--app-orange-600);
  background-color: color-mix(in srgb, var(--app-orange-50) 60%, white);
  border-color: var(--app-orange-200);
}

.response-form-title {
  margin: 0;
  font-size: 22px;
  font-weight: 700;
  line-height: 1.4;
  color: var(--app-text);
  overflow-wrap: anywhere;
}

.response-form-description {
  min-width: 0;
  font-size: 14px;
  color: var(--app-text-muted);
}

.form-action-buttons-container {
  position: fixed;
  z-index: 10;
  display: flex;
  flex-direction: column;
  gap: 8px;
  width: 180px;
  transform: translateX(832px);
}

.form-action-buttons {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.question-elements {
  display: flex;
  flex-direction: column;
  gap: 12px;
  min-width: 0;
  padding: 0;
  margin: 0;
  border: 0;
}

@media screen and (max-width: 1400px) {
  .form-action-buttons-container {
    position: static;
    width: auto;
    transform: none;
  }

  .form-action-buttons {
    display: flex;
    flex-direction: row;
    justify-content: flex-end;
    padding-top: 8px;
  }

  .response-form-container {
    padding-right: 0;
  }
}

@media screen and (max-width: 700px) {
  .response-form-title-row {
    flex-direction: column;
    align-items: stretch;
    padding: 20px;
  }

  .form-action-buttons {
    flex-direction: column;
  }

  .form-action-buttons :deep(button) {
    justify-content: center;
    width: 100%;
  }
}
</style>
