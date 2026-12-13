import type { GatewayQuestion } from '~/models/question';

export type QuestionElementMode = 'view' | 'edit';

export type QuestionElementBase = GatewayQuestion & { question_id?: number };
export type QuestionElementText = {
  question_type: 'Text';
  answer: string;
} & QuestionElementBase;
export type QuestionElementTextLong = {
  question_type: 'TextLong';
  answer: string;
} & QuestionElementBase;
export type QuestionElementNumber = {
  question_type: 'Number';
  answer: number | undefined;
} & QuestionElementBase;
export type QuestionElementSingleChoice = {
  question_type: 'SingleChoice';
  answer: string | undefined;
} & QuestionElementBase;
export type QuestionElementMultipleChoice = {
  question_type: 'MultipleChoice';
  answer: string[];
} & QuestionElementBase;
export type QuestionElementScale = {
  question_type: 'Scale';
  answer: number | undefined;
} & QuestionElementBase;
export type QuestionElement =
  | QuestionElementText
  | QuestionElementTextLong
  | QuestionElementNumber
  | QuestionElementSingleChoice
  | QuestionElementMultipleChoice
  | QuestionElementScale;

export const checkQuestionFilled = (question: QuestionElement): boolean => {
  switch (question.question_type) {
    case 'Text':
    case 'TextLong':
      return (question.answer ?? '').trim() !== '';
    case 'Number':
    case 'SingleChoice':
      return question.answer !== undefined;
    case 'MultipleChoice':
      return Array.isArray(question.answer) && question.answer.length > 0;
    case 'Scale':
      return question.answer !== undefined;
    default: {
      const _: never = question;
      return false;
    }
  }
};

export const getQuestionValidationError = (question: QuestionElement): string | null => {
  if (question.is_required && !checkQuestionFilled(question)) {
    return '回答必須の質問です';
  }

  // convertToBody は空白のみの任意テキスト回答を送信対象外にするため、文字数制約も実質回答がある場合のみ検証する
  if ((question.question_type === 'Text' || question.question_type === 'TextLong') && checkQuestionFilled(question)) {
    const text = question.answer ?? '';
    if (question.max_length !== undefined && [...text].length > question.max_length) {
      return `${question.max_length}文字以内で入力してください (現在 ${[...text].length} 文字)`;
    }
  }

  if (question.question_type === 'Number' && question.answer !== undefined) {
    if (question.min_value !== undefined && question.answer < question.min_value) {
      return `${question.min_value}以上の値を入力してください`;
    }
    if (question.max_value !== undefined && question.answer > question.max_value) {
      return `${question.max_value}以下の値を入力してください`;
    }
  }

  return null;
};

export const checkQuestionValidity = (question: QuestionElement): boolean => {
  return getQuestionValidationError(question) === null;
};

export const useQuestionValidity = (
  question: MaybeRefOrGetter<QuestionElement>,
  enabled: MaybeRefOrGetter<boolean> = true,
) => {
  const touched = ref(false);
  let lastQuestion = toValue(question);

  watch(
    [() => toValue(question), () => toValue(question).answer],
    ([nextQ, nextAns], [, prevAns]) => {
      if (nextQ !== lastQuestion) {
        lastQuestion = nextQ;
        touched.value = false;
        return;
      }
      if (!toValue(enabled)) {
        return;
      }
      if (nextAns !== prevAns || Array.isArray(nextAns)) {
        touched.value = true;
      }
    },
    { deep: true },
  );

  // 回答詳細などの view モードでは未回答項目 (undefined) を含む場合があり検証自体を評価しない
  const error = computed(() => (toValue(enabled) ? getQuestionValidationError(toValue(question)) : null));
  const valid = computed(() => error.value === null);
  const showError = computed(
    () => toValue(enabled) && error.value !== null && (touched.value || checkQuestionFilled(toValue(question))),
  );

  return { valid, error, showError };
};
