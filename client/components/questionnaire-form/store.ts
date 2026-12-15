import type { GatewayQuestionnaire } from '~/models/questionnaire';
import { normalizeQuestionnaireTargetsForForm } from './converter';
import type {
  QuestionnaireFormSettings,
  QuestionSettings,
  QuestionSettingsBase,
  QuestionSettingsByType,
  QuestionSettingsMultipleChoice,
  QuestionSettingsNumber,
  QuestionSettingsScale,
  QuestionSettingsSingleChoice,
  QuestionSettingsText,
  QuestionSettingsTextLong,
} from './type';

export const MAX_TEXT_LENGTH = 2147483647;

const getDefaultQuestionnaireFormSettings = (adminUser?: string): QuestionnaireFormSettings => ({
  title: '',
  description: '',
  response_due_date_time: undefined,
  response_viewable_by: 'anyone',
  is_anonymous: false,
  is_duplicate_answer_allowed: false,
  target: {
    users: [],
    groups: [],
  },
  admin: {
    users: adminUser ? [adminUser] : [],
    groups: [],
  },
  questions: [],
  is_published: false,
});

const createDefaultQuestionSettingsBase = (): QuestionSettingsBase => ({
  question_id: createId(),
  title: '',
  description: '',
  is_required: false,
});

const defaultQuestionSettingsText: QuestionSettingsText = {
  question_type: 'Text',
};

const defaultQuestionSettingsTextLong: QuestionSettingsTextLong = {
  question_type: 'TextLong',
};

const defaultQuestionSettingsNumber: QuestionSettingsNumber = {
  question_type: 'Number',
};

const defaultQuestionSettingsSingleChoice: QuestionSettingsSingleChoice = {
  question_type: 'SingleChoice',
  options: [],
};

const defaultQuestionSettingsMultipleChoice: QuestionSettingsMultipleChoice = {
  question_type: 'MultipleChoice',
  options: [],
};

const defaultQuestionSettingsScale: QuestionSettingsScale = {
  question_type: 'Scale',
  min_value: 1,
  max_value: 5,
};

const defaultQuestionSettingsByType = {
  Text: defaultQuestionSettingsText,
  TextLong: defaultQuestionSettingsTextLong,
  Number: defaultQuestionSettingsNumber,
  SingleChoice: defaultQuestionSettingsSingleChoice,
  MultipleChoice: defaultQuestionSettingsMultipleChoice,
  Scale: defaultQuestionSettingsScale,
} satisfies Record<QuestionSettings['question_type'], QuestionSettingsByType>;

export const useStoreNewQuestionnaireForm = defineStore(
  'NewQuestionnaireForm',
  () => {
    const state = ref<QuestionnaireFormSettings>(getDefaultQuestionnaireFormSettings());
    const getStateSnapshot = (value: QuestionnaireFormSettings) => JSON.stringify(value);
    const cleanSnapshot = ref(getStateSnapshot(state.value));
    const hasAutoPopulatedAdmin = ref(false);
    const isDirty = ref(false);
    const syncDirty = () => {
      isDirty.value = getStateSnapshot(state.value) !== cleanSnapshot.value;
    };
    const reset = (adminUser?: string) => {
      const nextState = getDefaultQuestionnaireFormSettings(adminUser);
      cleanSnapshot.value = getStateSnapshot(nextState);
      state.value = nextState;
      hasAutoPopulatedAdmin.value = Boolean(adminUser);
      syncDirty();
    };
    const ensureDefaultAdminUser = (adminUser: string) => {
      if (hasAutoPopulatedAdmin.value) return;
      if (state.value.admin.users.length > 0 || state.value.admin.groups.length > 0) {
        hasAutoPopulatedAdmin.value = true;
        return;
      }
      hasAutoPopulatedAdmin.value = true;
      const wasDirty = isDirty.value;
      state.value.admin.users = [adminUser];
      if (!wasDirty) {
        cleanSnapshot.value = getStateSnapshot(state.value);
      }
      syncDirty();
    };
    const duplicateFromQuestionnaire = (detail: GatewayQuestionnaire, adminUser?: string) => {
      const nextState: QuestionnaireFormSettings = {
        title: detail.title,
        description: detail.description,
        response_due_date_time: detail.response_due_date_time,
        response_viewable_by: detail.response_viewable_by,
        is_anonymous: detail.is_anonymous,
        is_duplicate_answer_allowed: detail.is_duplicate_answer_allowed,
        target: normalizeQuestionnaireTargetsForForm(detail.target),
        admin: {
          users: adminUser ? [adminUser] : [],
          groups: [],
        },
        questions: detail.questions.map((q) =>
          q.question_type === 'SingleChoice' || q.question_type === 'MultipleChoice'
            ? {
                ...q,
                options: [...(q.options ?? [])],
                question_id: createId(),
              }
            : {
                ...q,
                question_id: createId(),
              },
        ),
        is_published: false,
      };
      state.value = nextState;
      cleanSnapshot.value = getStateSnapshot(nextState);
      hasAutoPopulatedAdmin.value = Boolean(adminUser);
      syncDirty();
    };

    watch(state, syncDirty, { deep: true, immediate: true, flush: 'sync' });
    return {
      state,
      cleanSnapshot,
      hasAutoPopulatedAdmin,
      isDirty,
      reset,
      ensureDefaultAdminUser,
      duplicateFromQuestionnaire,
    };
  },
  // cleanSnapshot まで永続化すると Cookie 4KiB 上限を超えやすくなるため、復元に必要な項目だけを保存する
  { persist: { pick: ['state', 'hasAutoPopulatedAdmin'] } },
);

export const addQuestion = (
  state: QuestionnaireFormSettings,
  type: QuestionSettings['question_type'],
  index?: number,
): number => {
  const newQuestion = {
    ...createDefaultQuestionSettingsBase(),
    ...structuredClone(defaultQuestionSettingsByType[type]),
  };

  if (index === undefined) {
    state.questions.push(newQuestion);
    return newQuestion.question_id;
  }

  state.questions = insertToArray(state.questions, index + 1, newQuestion);
  return newQuestion.question_id;
};

export const copyQuestion = (state: QuestionnaireFormSettings, id: number, index?: number) => {
  const question = state.questions.find((q) => q.question_id === id);
  if (question === undefined) return false;

  const newQuestion: QuestionSettings =
    'options' in question
      ? {
          ...question,
          options: [...question.options],
          question_id: createId(),
        }
      : {
          ...question,
          question_id: createId(),
        };

  if (index === undefined) {
    state.questions.push(newQuestion);
    return true;
  }

  state.questions = insertToArray(state.questions, index + 1, newQuestion);
  return true;
};

export const removeQuestion = (state: QuestionnaireFormSettings, id: number) => {
  const index = state.questions.findIndex((q) => q.question_id === id);
  if (index === -1) return false;
  state.questions.splice(index, 1);
  return true;
};

type Error = { message: string };

type Validity = { ok: false; errors: Error[] } | { ok: true };

export const getValidationErrors = (state: QuestionnaireFormSettings): Error[] => {
  const errors: Error[] = [];

  if (state.title.trim() === '') {
    errors.push({ message: 'アンケートのタイトルを入力してください' });
  }

  if (state.response_due_date_time !== undefined && new Date(state.response_due_date_time) < new Date()) {
    errors.push({ message: '回答期限は未来の日時を指定してください' });
  }

  if ((state.target.users.length > 0 || state.target.groups.length > 0) && state.response_due_date_time === undefined) {
    errors.push({
      message: '対象者が設定されている場合、回答期限は設定必須です',
    });
  }

  if (state.admin.users.length === 0 && state.admin.groups.length === 0) {
    errors.push({ message: 'アンケートの管理者を設定してください' });
  }

  if (state.questions.length === 0) {
    errors.push({ message: 'アンケートに質問を追加してください' });
  }

  if (state.questions.some((q) => q.title.trim() === '')) {
    errors.push({ message: 'タイトルが空欄の質問があります' });
  }

  if (
    state.questions.some(
      (q) => (q.question_type === 'SingleChoice' || q.question_type === 'MultipleChoice') && q.options.length === 0,
    )
  ) {
    errors.push({ message: '選択肢がない質問があります' });
  }

  if (
    state.questions.some(
      (q) =>
        (q.question_type === 'SingleChoice' || q.question_type === 'MultipleChoice') &&
        q.options.some((o) => o.trim() === ''),
    )
  ) {
    errors.push({ message: '選択肢に空欄が含まれる質問があります' });
  }

  if (
    state.questions.some(
      (q) =>
        (q.question_type === 'SingleChoice' || q.question_type === 'MultipleChoice') &&
        // 質問カードの表示と同じく、前後の空白を除いて比べる
        new Set(q.options.map((o) => o.trim())).size !== q.options.length,
    )
  ) {
    errors.push({ message: '選択肢が重複している質問があります' });
  }

  if (
    state.questions.some(
      (q) =>
        (q.question_type === 'Text' || q.question_type === 'TextLong') &&
        q.max_length !== undefined &&
        (!Number.isInteger(q.max_length) || q.max_length <= 0 || q.max_length > MAX_TEXT_LENGTH),
    )
  ) {
    errors.push({ message: `最大文字数は1以上${MAX_TEXT_LENGTH}以下の整数を指定してください` });
  }

  if (
    state.questions.some(
      (q) =>
        q.question_type === 'Number' &&
        q.min_value !== undefined &&
        q.max_value !== undefined &&
        q.min_value > q.max_value,
    )
  ) {
    errors.push({ message: '数値の最小値は最大値以下を指定してください' });
  }

  if (state.questions.some((q) => q.question_type === 'Scale' && q.min_value > q.max_value)) {
    errors.push({ message: '目盛りの最小値は最大値以下を指定してください' });
  }

  return errors;
};

export const checkValidity = (state: QuestionnaireFormSettings): Validity => {
  const errors = getValidationErrors(state);

  if (errors.length > 0) {
    return {
      ok: false,
      errors,
    };
  }

  return { ok: true };
};
