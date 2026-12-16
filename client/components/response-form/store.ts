import {
  checkQuestionFilled,
  checkQuestionValidity,
  type QuestionElement,
} from '~/components/ui/question-element/composables';
import type { PostNewResponseBody } from '~/composables/type-fetch/anke-to/client';
import { buildQuestionElements, toNewResponseBody } from '~/components/ui/question-element/answers';
import type { GatewayQuestionnaire } from '~/models/questionnaire';
import type { GatewayResponse } from '~/models/response';

export type ResponseFormState = { body: QuestionElement[] };

export const getResponseFormState = (
  questionnaire: GatewayQuestionnaire,
  response?: GatewayResponse,
): ResponseFormState => ({
  body: buildQuestionElements(questionnaire.questions, response),
});

export const useResponseFormStore = (initialState: ResponseFormState) => {
  const state = ref<ResponseFormState>(initialState);

  const atLeastOneFilled = computed(() => state.value.body.some((q) => checkQuestionFilled(q)));

  const valid = computed(() => state.value.body.every((q) => checkQuestionValidity(q)));

  return { state, valid, atLeastOneFilled };
};

export const convertToBody = (state: ResponseFormState): Omit<PostNewResponseBody, 'is_draft'> => ({
  body: state.body
    .filter((q) => checkQuestionFilled(q))
    .map((q) => toNewResponseBody(q, q.question_id!))
    .filter((body) => body !== undefined),
});
