<script lang="ts" setup>
import BaseInputText from '~/components/ui/base/base-input-text.vue';
import BaseTextarea from '~/components/ui/base/base-textarea.vue';
import BaseCheckbox from '~/components/ui/base/base-checkbox.vue';
import BaseRadioButton from '~/components/ui/base/base-radio-button.vue';
import { onMounted } from 'vue';
import { responseViewableByOptionsMap, type GatewayResponseShareType } from '~/models/questionnaire';
import ResponseDueDateTimeInput from './response-due-date-time-input.vue';
import type { QuestionnaireFormSettings } from './type';
import UserSpecifierInput from './user-specifier-input.vue';

const state = defineModel<QuestionnaireFormSettings>({ required: true });
const props = withDefaults(
  defineProps<{
    disableAnonymousOption?: boolean;
  }>(),
  {
    disableAnonymousOption: false,
  },
);
const isTitleFocused = ref(false);
const showTitleRequiredErrorAfterBlur = computed(() => state.value.title.trim() === '' && !isTitleFocused.value);
const showAdminRequiredError = computed(
  () => state.value.admin.users.length === 0 && state.value.admin.groups.length === 0,
);

onMounted(() => {
  document.getElementById('questionnaire-title-input')?.focus();
});

const responseViewableByOptions = Object.entries(responseViewableByOptionsMap).map(([value, label]) => ({
  label,
  value: value as GatewayResponseShareType,
}));

const visibilityLabelId = useId();
const allowDuplicateId = useId();
const isAnonymousId = useId();
</script>

<template>
  <div class="questionnaire-metadata-input-container">
    <div class="questionnaire-title-input-container">
      <BaseInputText
        id="questionnaire-title-input"
        v-model="state.title"
        :invalid="showTitleRequiredErrorAfterBlur"
        size="large"
        required
        aria-label="タイトル"
        placeholder="タイトル (必須)"
        @focus="isTitleFocused = true"
        @blur="isTitleFocused = false"
      />
      <div class="invalid-message-slot">
        <small v-if="showTitleRequiredErrorAfterBlur" class="invalid-message" role="alert">
          <Icon name="mdi:alert-circle" size="20px" />
          <span>タイトルを入力してください</span>
        </small>
      </div>
    </div>
    <BaseTextarea v-model="state.description" aria-label="説明" placeholder="説明" auto-resize />
    <div class="form-elements">
      <div class="form-element">
        <p :id="visibilityLabelId" class="form-label">結果の公開範囲</p>
        <div class="radio-group" role="radiogroup" :aria-labelledby="visibilityLabelId">
          <label
            v-for="option in responseViewableByOptions"
            :key="option.value"
            class="radio-option"
            :for="`response-viewable-by-${option.value}`"
          >
            <BaseRadioButton
              v-model="state.response_viewable_by"
              :input-id="`response-viewable-by-${option.value}`"
              name="response-viewable-by"
              :value="option.value"
            />
            <span>{{ option.label }}</span>
          </label>
        </div>
      </div>
      <ResponseDueDateTimeInput v-model="state" class="form-element" />
      <div class="form-element">
        <p class="form-label">対象者</p>
        <small>未回答の対象者は自動でリマインドされます</small>
        <UserSpecifierInput v-model="state.target" label="対象者" allow-all-mention-group />
      </div>
      <div class="form-element">
        <p class="form-label">管理者</p>
        <small>管理者はアンケートを編集できます</small>
        <UserSpecifierInput v-model="state.admin" label="管理者" />
        <div class="invalid-message-slot">
          <small v-if="showAdminRequiredError" class="invalid-message" role="alert">
            <Icon name="mdi:alert-circle" size="20px" />
            <span>アンケートの管理者を設定してください</span>
          </small>
        </div>
      </div>
      <div class="form-element">
        <label class="form-bottom-switch" :for="allowDuplicateId">
          <BaseCheckbox v-model="state.is_duplicate_answer_allowed" :input-id="allowDuplicateId" binary />
          <p class="form-label">複数回答を許可</p>
        </label>
        <div class="form-element anonymous-option">
          <label class="form-bottom-switch" :for="isAnonymousId">
            <BaseCheckbox
              v-model="state.is_anonymous"
              :input-id="isAnonymousId"
              :disabled="props.disableAnonymousOption"
              binary
            />
            <p class="form-label">匿名回答</p>
          </label>
          <small v-if="props.disableAnonymousOption" class="anonymous-warning">
            一度匿名回答にしたアンケートは、公開回答に変更できません
            <br />
            公開回答にしたい場合は、このアンケートを複製して匿名回答をオフにしたアンケートを新しく作成してください
          </small>
          <small v-else>匿名回答にすると、公開回答に戻すことはできません</small>
        </div>
      </div>
    </div>
  </div>
</template>

<style lang="scss" scoped>
.questionnaire-metadata-input-container {
  display: flex;
  flex-direction: column;
  gap: 16px;
  border: 1px solid var(--app-surface-300);
  border-radius: var(--app-radius-md);
  padding: 16px;
}

.questionnaire-title-input-container {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.form-elements {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 32px 16px;
  margin-top: 16px;
}

@media screen and (max-width: variables.$breakpoint-lg) {
  .form-elements {
    grid-template-columns: 1fr;
  }
}

.form-element {
  display: flex;
  flex-direction: column;
  gap: 8px;
  min-width: 0;
}

.form-bottom-switch {
  display: flex;
  flex-direction: row;
  gap: 16px;
  align-items: center;
}

.form-label {
  font-weight: bold;
}

.anonymous-option {
  gap: 8px;
}

.anonymous-warning {
  color: var(--app-orange-600);
}

.radio-group {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.radio-option {
  display: flex;
  align-items: center;
  gap: 8px;
}

.invalid-message-slot {
  display: flex;
  align-items: center;
  min-height: 20px;
}

.invalid-message {
  display: flex;
  align-items: center;
  gap: 2px;
  line-height: 20px;
  color: var(--app-red-500);
}
</style>
