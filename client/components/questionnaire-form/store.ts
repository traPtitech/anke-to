import type { GatewayQuestionnaire } from '~/models/questionnaire';
import { normalizeQuestionnaireTargetsForForm } from './converter';
import { isQuestionCategory, type QuestionSettingsOf, type QuestionType } from '~/models/question';
import type { QuestionnaireFormSettings, QuestionSettings, QuestionSettingsBase } from './type';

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

const defaultQuestionSettingsByType: { [T in QuestionType]: QuestionSettingsOf<T> } = {
  Text: { question_type: 'Text' },
  TextLong: { question_type: 'TextLong' },
  Number: { question_type: 'Number' },
  SingleChoice: { question_type: 'SingleChoice', options: [] },
  MultipleChoice: { question_type: 'MultipleChoice', options: [] },
  Scale: { question_type: 'Scale', min_value: 1, max_value: 5 },
};

/** 選択肢の配列を共有しないように複製し、新しい仮 ID を振る */
export const cloneQuestionSettings = (
  question: Omit<QuestionSettingsBase, 'question_id'> & QuestionSettingsOf,
  questionId: number,
): QuestionSettings =>
  'options' in question
    ? { ...question, options: [...question.options], question_id: questionId }
    : { ...question, question_id: questionId };

const DRAFT_KEY = 'NewQuestionnaireForm';

type Draft = { state: QuestionnaireFormSettings; hasAutoPopulatedAdmin: boolean };

const loadDraft = (): Partial<Draft> => {
  // 以前は Cookie に保存していた
  const legacy = useCookie<string | null>(DRAFT_KEY, { decode: decodeURIComponent });
  try {
    if (legacy.value) {
      if (sessionStorage.getItem(DRAFT_KEY) === null) sessionStorage.setItem(DRAFT_KEY, legacy.value);
      legacy.value = null;
    }
    return JSON.parse(sessionStorage.getItem(DRAFT_KEY) ?? '{}');
  } catch (error) {
    console.error('Failed to load the questionnaire draft', error);
    return {};
  }
};

const saveDraft = (draft: Draft) => {
  try {
    sessionStorage.setItem(DRAFT_KEY, JSON.stringify(draft));
  } catch (error) {
    console.error('Failed to save the questionnaire draft', error);
  }
};

export const createNewQuestionnaireForm = () => {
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
      questions: detail.questions.map((q) => cloneQuestionSettings(q, createId())),
      is_published: false,
    };
    state.value = nextState;
    cleanSnapshot.value = getStateSnapshot(nextState);
    hasAutoPopulatedAdmin.value = Boolean(adminUser);
    syncDirty();
  };

  watch(state, syncDirty, { deep: true, immediate: true, flush: 'sync' });

  const draft = loadDraft();
  state.value = { ...state.value, ...draft.state };
  hasAutoPopulatedAdmin.value = draft.hasAutoPopulatedAdmin ?? false;
  watch(
    [state, hasAutoPopulatedAdmin],
    () => saveDraft({ state: state.value, hasAutoPopulatedAdmin: hasAutoPopulatedAdmin.value }),
    { deep: true },
  );

  return {
    state,
    cleanSnapshot,
    hasAutoPopulatedAdmin,
    isDirty,
    reset,
    ensureDefaultAdminUser,
    duplicateFromQuestionnaire,
  };
};

let sharedForm: ReturnType<typeof createNewQuestionnaireForm> | undefined;

/** 作成中のアンケート。画面を移っても残るように、アプリ全体で 1つを共有する */
export const useNewQuestionnaireForm = () =>
  // 最初に呼んだコンポーネントが破棄されても、保存などの watch を止めない
  (sharedForm ??= effectScope(true).run(createNewQuestionnaireForm)!);

export const addQuestion = (state: QuestionnaireFormSettings, type: QuestionType, index?: number): number => {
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

  const newQuestion = cloneQuestionSettings(question, createId());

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

  if (state.questions.some((q) => isQuestionCategory(q, 'choice') && q.options.length === 0)) {
    errors.push({ message: '選択肢がない質問があります' });
  }

  if (state.questions.some((q) => isQuestionCategory(q, 'choice') && q.options.some((o) => o.trim() === ''))) {
    errors.push({ message: '選択肢に空欄が含まれる質問があります' });
  }

  if (
    state.questions.some(
      (q) =>
        isQuestionCategory(q, 'choice') &&
        // 質問カードの表示と同じく、前後の空白を除いて比べる
        new Set(q.options.map((o) => o.trim())).size !== q.options.length,
    )
  ) {
    errors.push({ message: '選択肢が重複している質問があります' });
  }

  if (
    state.questions.some(
      (q) =>
        isQuestionCategory(q, 'text') &&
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
