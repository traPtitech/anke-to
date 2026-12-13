<script lang="ts" setup>
import IconButton from '~/components/ui/icon-button.vue';
import { postNewResponse } from '~/composables/type-fetch/anke-to/client';
import type { GatewayQuestionnaire } from '~/models/questionnaire';
import ResponseFormBase from './response-form-base.vue';
import { convertToBody, getInitialResponseFormState, useResponseFormStore } from './store';

const toast = useToast();

const props = defineProps<{
  questionnaire: GatewayQuestionnaire;
}>();

const initialState = getInitialResponseFormState(props.questionnaire);
const { state, valid, atLeastOneFilled } = useResponseFormStore(initialState);
const saveLoading = ref(false);
const sendLoading = ref(false);
const isSubmitting = computed(() => saveLoading.value || sendLoading.value);

const handleSave = async () => {
  if (isSubmitting.value) return;

  if (!atLeastOneFilled.value) {
    toast.add({
      summary: '少なくとも1つの質問に回答してください',
      severity: 'error',
      life: 3000,
    });
    return;
  }

  saveLoading.value = true;
  try {
    const result = await postNewResponse(props.questionnaire.questionnaire_id, {
      ...convertToBody(state.value),
      is_draft: true,
    });
    if (!result) {
      throw new Error('Failed to save response');
    }
    await navigateTo({
      path: `/responses/${result.response_id}/edit`,
    });
    toast.add({
      summary: '回答を一時保存しました',
      severity: 'success',
      life: 3000,
    });
  } catch (err) {
    console.error(err);
    toast.add({
      summary: '回答の一時保存に失敗しました',
      severity: 'error',
      life: 3000,
    });
  } finally {
    saveLoading.value = false;
  }
};

const handleSend = async () => {
  if (isSubmitting.value) return;

  if (!valid.value) {
    toast.add({
      summary: '入力内容に不備があります',
      detail: '必須項目および入力制約（文字数・数値範囲）を確認してください',
      severity: 'error',
      life: 3000,
    });
    return;
  }

  if (!atLeastOneFilled.value) {
    toast.add({
      summary: '少なくとも1つの質問に回答してください',
      severity: 'error',
      life: 3000,
    });
    return;
  }

  sendLoading.value = true;
  try {
    const result = await postNewResponse(props.questionnaire.questionnaire_id, {
      ...convertToBody(state.value),
      is_draft: false,
    });
    if (!result) {
      throw new Error('Failed to send response');
    }
    await navigateTo({
      path: `/responses/${result.response_id}`,
    });
    toast.add({
      summary: '回答を送信しました',
      severity: 'success',
      life: 3000,
    });
  } catch (err) {
    console.error(err);
    toast.add({
      summary: '回答の送信に失敗しました',
      severity: 'error',
      life: 3000,
    });
  } finally {
    sendLoading.value = false;
  }
};
</script>

<template>
  <ResponseFormBase v-model="state" :questionnaire="questionnaire">
    <template #buttons>
      <IconButton
        variant="secondary"
        icon="mdi:close"
        :disabled="!atLeastOneFilled || isSubmitting"
        :loading="saveLoading"
        :title="!atLeastOneFilled ? '少なくとも1つの質問に回答してください' : ''"
        @click="handleSave"
      >
        <span>一時保存</span>
      </IconButton>
      <IconButton
        variant="primary"
        icon="mdi:content-save"
        :disabled="!valid || !atLeastOneFilled || isSubmitting"
        :loading="sendLoading"
        :title="
          !atLeastOneFilled
            ? '少なくとも1つの質問に回答してください'
            : !valid
              ? '必須項目および入力制約（文字数・数値範囲）を確認してください'
              : ''
        "
        @click="handleSend"
      >
        <span>送信</span>
      </IconButton>
    </template>
  </ResponseFormBase>
</template>
