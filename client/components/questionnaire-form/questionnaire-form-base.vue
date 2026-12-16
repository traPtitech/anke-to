<script lang="ts" setup>
import BaseButton from '~/components/ui/base/base-button.vue';
import BaseToggleSwitch from '~/components/ui/base/base-toggle-switch.vue';
import { Container, Draggable } from 'vue3-smooth-dnd';
import AddQuestionButtons from './add-question-buttons.vue';
import FormControl from './form-control.vue';
import QuestionnaireMetadataInput from './questionnaire-metadata-input.vue';
import { addQuestion, copyQuestion, getValidationErrors, removeQuestion } from './store';
import type { QuestionnaireFormSettings } from './type';

const state = defineModel<QuestionnaireFormSettings>({ required: true });
const props = withDefaults(
  defineProps<{
    disableAnonymousOption?: boolean;
    disabled?: boolean;
  }>(),
  {
    disableAnonymousOption: false,
    disabled: false,
  },
);
const validationErrors = computed(() => getValidationErrors(state.value));
const focusedQuestionId = ref<number | null>(null);

const handleAddQuestion = (type: Parameters<typeof addQuestion>[1], index?: number) => {
  focusedQuestionId.value = addQuestion(state.value, type, index);
};
const form = useTemplateRef<HTMLFormElement>('form');

const handleRemoveQuestion = async (index: number) => {
  const { questions } = state.value;
  removeQuestion(state.value, questions[index].question_id);
  const next = questions[index] ?? questions[index - 1];
  await nextTick();
  if (next) document.getElementById(`question-title-input-${next.question_id}`)?.focus();
  else form.value?.querySelector<HTMLButtonElement>('.add-question-button')?.focus();
};
</script>

<template>
  <form ref="form" class="questionnaire-form-container" @submit.prevent>
    <fieldset :disabled="props.disabled" :inert="props.disabled" class="questionnaire-form-fieldset">
      <QuestionnaireMetadataInput v-model="state" :disable-anonymous-option="props.disableAnonymousOption" />
      <Container
        class="questions-container"
        drag-handle-selector=".drag-handle"
        lock-axis="y"
        @drop="state.questions = moveInArray(state.questions, $event.removedIndex, $event.addedIndex)"
      >
        <Draggable v-for="(question, i) in state.questions" :key="question.question_id" class="question-container">
          <div class="question-card">
            <div class="question-card-number">{{ i + 1 }} 問目</div>
            <div class="question-card-required-switch">
              <label :for="`question-required-${question.question_id}`">必須</label>
              <BaseToggleSwitch
                v-model="question.is_required"
                :input-id="`question-required-${question.question_id}`"
                :aria-label="`${i + 1} 問目を必須にする`"
              />
            </div>
            <div class="question-card-body">
              <div class="question-side-buttons">
                <div class="drag-handle">
                  <Icon size="24px" name="mdi:drag-vertical" class="drag-icon" />
                </div>
                <BaseButton
                  text
                  icon-only
                  class="question-add-button"
                  title="質問を追加"
                  @click="handleAddQuestion(question.question_type, i)"
                >
                  <Icon size="24px" name="mdi:plus-circle-outline" />
                </BaseButton>
              </div>
              <FormControl
                class="question-control"
                :model-value="question"
                :auto-focus-title="focusedQuestionId === question.question_id"
                @update:model-value="Object.assign(state.questions[i], $event)"
                @copy="copyQuestion(state, question.question_id, i)"
                @delete="handleRemoveQuestion(i)"
              />
            </div>
          </div>
        </Draggable>
      </Container>
      <AddQuestionButtons @add-question="handleAddQuestion" />
    </fieldset>
    <div class="form-action-buttons-container">
      <div class="form-action-buttons">
        <slot name="buttons" />
      </div>
      <div v-if="validationErrors.length > 0" class="form-validation-error-messages">
        <small v-for="{ message } in validationErrors" :key="message" class="form-validation-error-message">
          <Icon size="20px" name="mdi:alert-circle" />
          <span>
            {{ message }}
          </span>
        </small>
      </div>
    </div>
  </form>
</template>

<style lang="scss" scoped>
.questionnaire-form-container {
  display: flex;
  flex-direction: column;
  gap: 16px;
  width: 100%;
  max-width: 1080px;
  padding-bottom: 320px;
  margin: 0 auto;
  padding-right: 176px;
  box-sizing: content-box;
}

.questionnaire-form-fieldset {
  border: 0;
  margin: 0;
  padding: 0;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.questions-container {
  display: flex;
  flex-direction: column;
  gap: 16px;
  min-height: 32px;
}

.question-container.question-container.question-container {
  position: relative;
  border: 1px solid var(--app-surface-300);
  border-radius: var(--app-radius-md);
  padding: 16px 16px 16px 16px;
}

.question-card {
  position: relative;
}

.question-card-number {
  position: absolute;
  top: -4px;
  left: 0;
  font-weight: bold;
  line-height: 1;
  color: var(--app-text);
}

.question-card-required-switch {
  position: absolute;
  top: -8px;
  right: 0;
  display: flex;
  align-items: center;
  gap: 8px;
  font-weight: bold;
}

.question-card-body {
  display: flex;
  gap: 8px;
  padding-top: 32px;
}

/* 送信中は fieldset の disabled が効いている間、ドラッグハンドルへの操作を止める */
.questionnaire-form-fieldset:disabled :deep(.drag-handle) {
  pointer-events: none;
  cursor: default;
}

@media screen and (max-width: variables.$breakpoint-sm) {
  .question-container.question-container.question-container {
    padding: 8px 8px 8px 4px;
    gap: 4px;
  }
}

.question-side-buttons {
  display: flex;
  flex-direction: column;
  gap: 16px;
  align-items: center;
  padding: 8px 0;
}

.drag-handle {
  cursor: move;
}

.question-add-button {
  padding: 4px;
  width: 2rem;
  height: 2rem;
}

.question-control {
  flex: 1;
}

.form-action-buttons-container {
  position: fixed;
  transform: translateX(1096px);
  display: flex;
  flex-direction: column;
  gap: 8px;
  width: 180px;
}

.form-action-buttons {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.form-validation-error-message {
  display: flex;
  align-items: center;
  gap: 4px;
  color: var(--app-red-600);
  justify-content: end;
}

.form-validation-error-messages {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

@media screen and (max-width: 1600px) {
  .form-action-buttons-container {
    position: static;
    transform: none;
    width: auto;
  }

  .form-action-buttons {
    display: flex;
    flex-direction: row;
    justify-content: flex-end;
  }

  .questionnaire-form-container {
    padding-right: 0;
  }
}

@media screen and (max-width: variables.$breakpoint-sm) {
  .form-action-buttons {
    flex-direction: column;
  }
}
</style>
