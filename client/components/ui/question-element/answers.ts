import type { GatewayQuestion } from '~/models/question';
import type { GatewayNewResponseBody, GatewayResponse } from '~/models/response';
import type { QuestionElement } from './composables';

export const buildQuestionElements = (questions: GatewayQuestion[], response?: GatewayResponse): QuestionElement[] => {
  const answers = new Map(response?.body.map(({ question_id, answer }) => [question_id, answer]));
  return questions.map((question): QuestionElement => {
    const answer = question.question_id === undefined ? undefined : answers.get(question.question_id);
    switch (question.question_type) {
      case 'Text':
      case 'TextLong':
        return { ...question, answer: typeof answer === 'string' ? answer : '' };
      case 'Number':
      case 'Scale':
        return { ...question, answer: typeof answer === 'number' ? answer : undefined };
      case 'SingleChoice':
        return { ...question, answer: typeof answer === 'string' ? answer : undefined };
      case 'MultipleChoice':
        return { ...question, answer: Array.isArray(answer) ? [...answer] : [] };
    }
  });
};

/** 送信できる回答にする。未回答 (undefined) なら返さない */
export const toNewResponseBody = (
  question: QuestionElement,
  question_id: number,
): GatewayNewResponseBody | undefined => {
  switch (question.question_type) {
    case 'Text':
    case 'TextLong':
      return { question_id, question_type: question.question_type, answer: question.answer };
    case 'MultipleChoice':
      return { question_id, question_type: question.question_type, answer: question.answer };
    case 'Number':
    case 'Scale':
      return question.answer === undefined
        ? undefined
        : { question_id, question_type: question.question_type, answer: question.answer };
    case 'SingleChoice':
      return question.answer === undefined
        ? undefined
        : { question_id, question_type: question.question_type, answer: question.answer };
    default: {
      const _: never = question;
      return undefined;
    }
  }
};
