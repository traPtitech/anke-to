import type { GatewayQuestion } from '~/models/question';
import type { GatewayResponse } from '~/models/response';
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
