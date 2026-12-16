import { computed, toValue, type MaybeRefOrGetter } from 'vue';

import {
  isResponseBodyOf,
  type AnswerOf,
  type GatewayQuestion,
  type QuestionType,
  type ResponseBodyOf,
} from '~/models/question';
import type { GatewayQuestionnaire } from '~/models/questionnaire';
import type { GatewayResponse } from '~/models/response';

export type QuestionResultResponses<AnswerType> = {
  response_id: number;
  answer: AnswerType;
  /** 匿名回答では空文字 */
  respondent: string;
}[];

export type QuestionResultOf<T extends QuestionType> = GatewayQuestion<T> & {
  responses: QuestionResultResponses<AnswerOf<T>>;
};

export type QuestionResult = { [T in QuestionType]: QuestionResultOf<T> }[QuestionType];

const collectResponses = <A>(
  question: GatewayQuestion,
  responses: GatewayResponse[],
  pickAnswer: (body: ResponseBodyOf) => A | undefined,
): QuestionResultResponses<A> =>
  responses.flatMap((r) => {
    if (r.is_draft) return [];
    const body = r.body.find((b) => b.question_id === question.question_id);
    const answer = body === undefined ? undefined : pickAnswer(body);
    return answer === undefined ? [] : [{ response_id: r.response_id, answer, respondent: r.respondent ?? '' }];
  });

export const getResultForQuestion = (question: GatewayQuestion, responses: GatewayResponse[]): QuestionResult => {
  switch (question.question_type) {
    case 'Text':
      return {
        ...question,
        responses: collectResponses(question, responses, (b) => (isResponseBodyOf(b, 'Text') ? b.answer : undefined)),
      };
    case 'TextLong':
      return {
        ...question,
        responses: collectResponses(question, responses, (b) =>
          isResponseBodyOf(b, 'TextLong') ? b.answer : undefined,
        ),
      };
    case 'Number':
      return {
        ...question,
        responses: collectResponses(question, responses, (b) => (isResponseBodyOf(b, 'Number') ? b.answer : undefined)),
      };
    case 'SingleChoice':
      return {
        ...question,
        responses: collectResponses(question, responses, (b) =>
          isResponseBodyOf(b, 'SingleChoice') ? b.answer : undefined,
        ),
      };
    case 'MultipleChoice':
      return {
        ...question,
        responses: collectResponses(question, responses, (b) =>
          isResponseBodyOf(b, 'MultipleChoice') ? b.answer : undefined,
        ),
      };
    case 'Scale':
      return {
        ...question,
        responses: collectResponses(question, responses, (b) => (isResponseBodyOf(b, 'Scale') ? b.answer : undefined)),
      };
  }
};

export const useQuestionnaireResult = (
  questionnaire: MaybeRefOrGetter<GatewayQuestionnaire>,
  responses: MaybeRefOrGetter<GatewayResponse[]>,
) => {
  const results = computed(() =>
    toValue(questionnaire).questions.map((q) => getResultForQuestion(q, toValue(responses))),
  );

  return {
    results,
  };
};
