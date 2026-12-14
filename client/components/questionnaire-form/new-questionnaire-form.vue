<script lang="ts" setup>
import IconButton from '~/components/ui/icon-button.vue';
import { postNewQuestionnaire, useMe } from '~/composables/type-fetch/anke-to/client';
import { convertToBody } from './converter';
import QuestionnaireFormBase from './questionnaire-form-base.vue';
import { checkValidity, useStoreNewQuestionnaireForm } from './store';

const toast = useToast();

const newQuestionnaireFormStore = useStoreNewQuestionnaireForm();
const { state, isDirty } = storeToRefs(newQuestionnaireFormStore);
const { reset, ensureDefaultAdminUser } = newQuestionnaireFormStore;
const isValidQuestionnaire = computed(() => checkValidity(state.value).ok);
const { data: me } = useMe();
const saveLoading = ref(false);
const sendLoading = ref(false);
const isSubmitting = computed(() => saveLoading.value || sendLoading.value);
const idempotencyKey = useIdempotencyKey();
// 失敗後の再送で同じアンケートを重複作成しないよう、同じ内容には同じ Idempotency-Key を付ける
const postQuestionnaire = async (isPublished: boolean) => {
  const body = convertToBody({ ...state.value, is_published: isPublished });
  const result = await postNewQuestionnaire(body, idempotencyKey.keyFor(body));
  idempotencyKey.settle();
  return result;
};

watch(
  me,
  (meValue) => {
    if (meValue === undefined) return;
    ensureDefaultAdminUser(meValue.name);
  },
  { immediate: true },
);

const handleReset = () => {
  if (confirm('この操作は取り消せません。本当に入力内容をリセットしますか？')) {
    reset(me.value?.name);
  }
};

const handleSave = async () => {
  if (isSubmitting.value) return;

  if (state.value.title.trim() === '') {
    toast.add({
      summary: 'アンケートのタイトルを入力してください。',
      severity: 'error',
      life: 3000,
    });
    return;
  }

  saveLoading.value = true;
  try {
    const result = await postQuestionnaire(false);
    if (!result) {
      throw new Error('Failed to create questionnaire');
    }
    reset(me.value?.name);
    await navigateTo({
      path: `/questionnaires/${result.questionnaire_id}/edit`,
    });
    toast.add({
      summary: 'アンケートを保存しました',
      severity: 'success',
      life: 3000,
    });
  } catch (err) {
    console.error(err);
    toast.add({
      summary: 'アンケートの一時保存に失敗しました',
      severity: 'error',
      life: 3000,
    });
  } finally {
    saveLoading.value = false;
  }
};

const handleSend = async () => {
  if (isSubmitting.value) return;
  if (!isValidQuestionnaire.value) return;

  sendLoading.value = true;
  try {
    const result = await postQuestionnaire(true);
    if (!result) {
      throw new Error('Failed to create questionnaire');
    }
    reset(me.value?.name);
    await navigateTo({
      path: `/questionnaires/${result.questionnaire_id}`,
    });
    toast.add({
      summary: 'アンケートを送信しました',
      severity: 'success',
      life: 3000,
    });
  } catch (err) {
    console.error(err);
    toast.add({
      summary: 'アンケートの送信に失敗しました',
      severity: 'error',
      life: 3000,
    });
  } finally {
    sendLoading.value = false;
  }
};
</script>

<template>
  <QuestionnaireFormBase v-model="state" :disabled="isSubmitting">
    <template #buttons>
      <IconButton
        variant="secondary"
        icon="mdi:arrow-u-left-bottom"
        :disabled="!isDirty || isSubmitting"
        @click="handleReset"
      >
        <span>リセット</span>
      </IconButton>
      <IconButton
        variant="secondary"
        icon="mdi:close"
        :disabled="isSubmitting"
        :loading="saveLoading"
        @click="handleSave"
      >
        <span>一時保存</span>
      </IconButton>
      <IconButton
        variant="primary"
        icon="mdi:content-save"
        :disabled="!isValidQuestionnaire || isSubmitting"
        :loading="sendLoading"
        @click="handleSend"
      >
        <span>送信</span>
      </IconButton>
    </template>
  </QuestionnaireFormBase>
</template>
