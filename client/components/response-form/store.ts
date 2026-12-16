import {
  checkQuestionFilled,
  checkQuestionValidity,
  type QuestionElement,
} from '~/components/ui/question-element/composables';
import type { PostNewResponseBody } from '~/composables/type-fetch/anke-to/client';
import { buildQuestionElements } from '~/components/ui/question-element/answers';
import type { GatewayQuestionnaire } from '~/models/questionnaire';
import type { GatewayNewResponseBody, GatewayResponse } from '~/models/response';

export type ResponseFormState = {
  body: QuestionElement[];
  // 設問の変更で回答を未選択に戻した理由。body と同じ順番で、対象の設問だけに入る
  notices: (string | undefined)[];
};

const resetInvalidAnswers = (body: QuestionElement[]): (string | undefined)[] => {
  const notices: (string | undefined)[] = [];

  body.forEach((question, index) => {
    switch (question.question_type) {
      case 'SingleChoice': {
        if (question.answer === undefined || question.options.includes(question.answer)) return;
        question.answer = undefined;
        notices[index] = '選択肢の変更により、以前の回答を解除しました。';
        return;
      }
      case 'MultipleChoice': {
        const removed = question.answer.filter((answer) => !question.options.includes(answer));
        if (removed.length === 0) return;
        question.answer = question.answer.filter((answer) => question.options.includes(answer));
        notices[index] = `選択肢の変更により、選べなくなった回答を${removed.length}件外しました。`;
        return;
      }
      case 'Scale': {
        if (
          question.answer === undefined ||
          (question.answer >= question.min_value && question.answer <= question.max_value)
        ) {
          return;
        }
        question.answer = undefined;
        notices[index] = '評価範囲が変わったため、以前の回答を解除しました。';
        return;
      }
      default:
        return;
    }
  });

  return notices;
};

export const getResponseFormState = (
  questionnaire: GatewayQuestionnaire,
  response?: GatewayResponse,
): ResponseFormState => {
  const body = buildQuestionElements(questionnaire.questions, response);
  const notices = response === undefined ? [] : resetInvalidAnswers(body);
  return { body, notices };
};

export const useResponseFormStore = (initialState: ResponseFormState) => {
  const state = ref<ResponseFormState>(initialState);

  const atLeastOneFilled = computed(() => state.value.body.some((q) => checkQuestionFilled(q)));

  const valid = computed(() => state.value.body.every((q) => checkQuestionValidity(q)));

  return { state, valid, atLeastOneFilled };
};

export const convertToBody = (state: ResponseFormState): Omit<PostNewResponseBody, 'is_draft'> => ({
  body: state.body
    .filter((q) => checkQuestionFilled(q))
    .map(
      (q) =>
        ({
          question_id: q.question_id!,
          answer: q.answer,
          question_type: q.question_type,
        }) as GatewayNewResponseBody,
    ),
});
