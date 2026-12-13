<script lang="ts" setup>
import IconButton from '~/components/ui/icon-button.vue';
import { patchResponse } from '~/composables/type-fetch/anke-to/client';
import type { GatewayQuestionnaire } from '~/models/questionnaire';
import type { GatewayResponse } from '~/models/response';
import ResponseFormBase from './response-form-base.vue';
import { convertToBody, getExistingResponseFormState, useResponseFormStore } from './store';

const toast = useToast();

const props = defineProps<{
  questionnaire: GatewayQuestionnaire;
  response: GatewayResponse;
}>();

const initialState = getExistingResponseFormState(props.questionnaire, props.response);
const { state, valid, atLeastOneFilled } = useResponseFormStore(initialState);
const isEditingDraft = computed(() => props.response.is_draft);
// Date.now() は非リアクティブで、画面を開いたまま期限を迎えてもボタンが有効なまま残るため
const now = ref(Date.now());
let nowTimer: ReturnType<typeof setInterval> | undefined;
onMounted(() => {
  nowTimer = setInterval(() => {
    now.value = Date.now();
  }, 30_000);
});
onBeforeUnmount(() => clearInterval(nowTimer));
const getUnavailableReason = (actionLabel: string) => {
  if (!props.questionnaire.is_published) {
    return `このアンケートはまだ公開されていないため${actionLabel}できません`;
  }

  const due = props.questionnaire.response_due_date_time;
  if (due !== undefined && new Date(due).getTime() < now.value) {
    return `回答期限を過ぎているため${actionLabel}できません`;
  }

  return undefined;
};
const cannotSendReason = computed(() => getUnavailableReason('送信'));
const canSend = computed(() => cannotSendReason.value === undefined);
const cannotSaveDraftReason = computed(() => getUnavailableReason('保存'));
const canSaveDraft = computed(() => cannotSaveDraftReason.value === undefined);
const saveLoading = ref(false);
const sendLoading = ref(false);
const isSubmitting = computed(() => saveLoading.value || sendLoading.value);

const handleSave = async () => {
  if (isSubmitting.value || !isEditingDraft.value) return;

  now.value = Date.now();
  if (!canSaveDraft.value) {
    toast.add({
      summary: cannotSaveDraftReason.value ?? '現在このアンケートには回答を保存できません',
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

  saveLoading.value = true;
  try {
    await patchResponse(
      state.value.response_id,
      {
        ...convertToBody(state.value),
        is_draft: true,
      },
      props.questionnaire.questionnaire_id,
    );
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

  now.value = Date.now();
  if (!canSend.value) {
    toast.add({
      summary: cannotSendReason.value ?? '現在このアンケートには回答できません',
      severity: 'error',
      life: 3000,
    });
    return;
  }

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
    await patchResponse(
      state.value.response_id,
      {
        ...convertToBody(state.value),
        is_draft: false,
      },
      props.questionnaire.questionnaire_id,
    );
    await navigateTo({
      path: `/responses/${state.value.response_id}`,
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
        v-if="isEditingDraft"
        variant="secondary"
        icon="mdi:close"
        :disabled="!canSaveDraft || !atLeastOneFilled || isSubmitting"
        :loading="saveLoading"
        :title="
          !canSaveDraft
            ? cannotSaveDraftReason
            : !atLeastOneFilled
              ? '少なくとも1つの質問に回答してください'
              : ''
        "
        @click="handleSave"
      >
        <span>一時保存</span>
      </IconButton>
      <IconButton
        variant="primary"
        icon="mdi:content-save"
        :disabled="!canSend || !valid || !atLeastOneFilled || isSubmitting"
        :loading="sendLoading"
        :title="
          !canSend
            ? cannotSendReason
            : !atLeastOneFilled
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
