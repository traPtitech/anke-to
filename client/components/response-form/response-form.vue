<script lang="ts" setup>
import IconButton from '~/components/ui/icon-button.vue';
import { patchResponse, postNewResponse } from '~/composables/type-fetch/anke-to/client';
import type { GatewayQuestionnaire } from '~/models/questionnaire';
import type { GatewayResponse } from '~/models/response';
import ResponseFormBase from './response-form-base.vue';
import { convertToBody, getResponseFormState, useResponseFormStore } from './store';

const toast = useToast();

const props = defineProps<{
  questionnaire: GatewayQuestionnaire;
  response?: GatewayResponse;
}>();

let revision = props.response?.revision;
const initialState = getResponseFormState(props.questionnaire, props.response);
const { state, valid, atLeastOneFilled } = useResponseFormStore(initialState);
const allowDraft = computed(() => props.response?.is_draft ?? true);
const { isDueOver, refresh } = useResponseDeadline(() => props.questionnaire.response_due_date_time);
const getUnavailableReason = (actionLabel: string) => {
  if (!props.questionnaire.is_published) {
    return `このアンケートはまだ公開されていないため${actionLabel}できません`;
  }

  if (isDueOver.value) {
    return `回答期限を過ぎているため${actionLabel}できません`;
  }

  return undefined;
};
const disabledReason = (draft: boolean) => {
  const unavailable = getUnavailableReason(draft ? '保存' : '送信');
  if (unavailable) return unavailable;
  if (!atLeastOneFilled.value) return '少なくとも1つの質問に回答してください';
  if (!draft && !valid.value) return '必須項目および入力制約 (文字数・数値範囲) を確認してください';
  return '';
};

const pending = ref<'draft' | 'send'>();
const idempotencyKey = useIdempotencyKey();
const submit = async (draft: boolean) => {
  if (pending.value || (draft && !allowDraft.value)) return;
  refresh();
  const reason = disabledReason(draft);
  if (reason) {
    toast.add({ summary: reason, severity: 'error', life: 3000 });
    return;
  }

  pending.value = draft ? 'draft' : 'send';
  const action = draft ? '一時保存' : '送信';
  try {
    const body = { ...convertToBody(state.value), is_draft: draft };
    const questionnaireID = props.questionnaire.questionnaire_id;
    let responseID = props.response?.response_id;
    if (responseID === undefined) {
      const created = await postNewResponse(questionnaireID, body, idempotencyKey.keyFor({ questionnaireID, body }));
      idempotencyKey.settle();
      responseID = created.response_id;
    } else {
      const result = await patchResponse(responseID, { ...body, revision }, questionnaireID);
      if (result === 'conflict') {
        toast.add({
          summary: '別の画面で回答が更新されたため保存できませんでした。入力内容を控えてから再読み込みしてください。',
          severity: 'error',
          life: 10000,
        });
        return;
      }
      if (revision !== undefined) revision++;
    }
    if (!draft || !props.response) {
      await navigateTo({ path: `/responses/${responseID}${draft ? '/edit' : ''}` });
    }
    toast.add({ summary: `回答を${action}しました`, severity: 'success', life: 3000 });
  } catch (err) {
    console.error(err);
    toast.add({ summary: `回答の${action}に失敗しました`, severity: 'error', life: 3000 });
  } finally {
    pending.value = undefined;
  }
};
</script>

<template>
  <ResponseFormBase v-model="state" :questionnaire="questionnaire" :disabled="!!pending">
    <template #buttons>
      <IconButton
        v-if="allowDraft"
        variant="secondary"
        icon="mdi:close"
        :disabled="!!pending || !!disabledReason(true)"
        :loading="pending === 'draft'"
        :title="disabledReason(true)"
        @click="submit(true)"
      >
        <span>一時保存</span>
      </IconButton>
      <IconButton
        variant="primary"
        icon="mdi:content-save"
        :disabled="!!pending || !!disabledReason(false)"
        :loading="pending === 'send'"
        :title="disabledReason(false)"
        @click="submit(false)"
      >
        <span>送信</span>
      </IconButton>
    </template>
  </ResponseFormBase>
</template>
