import type { components } from '../../client/composables/type-fetch/anke-to/openapi.ts';
import type {
  CreatedQuestion,
  CreatedQuestionnaire,
  NewQuestionPayload,
  NewQuestionnairePayload,
  ResponseBodyPayload,
} from './api.ts';

type QuestionOptions = { description?: string; required?: boolean };

const base = (title: string, { description = '', required = false }: QuestionOptions) => ({
  title,
  description,
  is_required: required,
});

export const question = {
  text: (title: string, o: QuestionOptions & { maxLength?: number } = {}): NewQuestionPayload => ({
    question_type: 'Text',
    ...base(title, o),
    max_length: o.maxLength,
  }),
  textLong: (title: string, o: QuestionOptions & { maxLength?: number } = {}): NewQuestionPayload => ({
    question_type: 'TextLong',
    ...base(title, o),
    max_length: o.maxLength,
  }),
  number: (title: string, o: QuestionOptions & { min?: number; max?: number } = {}): NewQuestionPayload => ({
    question_type: 'Number',
    ...base(title, o),
    min_value: o.min,
    max_value: o.max,
  }),
  single: (title: string, options: string[], o: QuestionOptions = {}): NewQuestionPayload => ({
    question_type: 'SingleChoice',
    ...base(title, o),
    options,
  }),
  multiple: (title: string, options: string[], o: QuestionOptions = {}): NewQuestionPayload => ({
    question_type: 'MultipleChoice',
    ...base(title, o),
    options,
  }),
  scale: (
    title: string,
    [min, max]: [number, number],
    o: QuestionOptions & { minLabel?: string; maxLabel?: string } = {},
  ): NewQuestionPayload => ({
    question_type: 'Scale',
    ...base(title, o),
    min_value: min,
    max_value: max,
    min_label: o.minLabel,
    max_label: o.maxLabel,
  }),
};

export const questionnaire = (
  title: string,
  overrides: Partial<NewQuestionnairePayload> = {},
): NewQuestionnairePayload => ({
  title,
  description: '',
  response_viewable_by: 'anyone',
  is_anonymous: false,
  is_duplicate_answer_allowed: false,
  is_published: true,
  target: { users: [], groups: [] },
  admin: { users: [], groups: [] },
  questions: [question.text('ひとこと', { required: true })],
  ...overrides,
});

export type AnswerValue = ResponseBodyPayload['answer'];

export const answerFor = (q: CreatedQuestion, answer: AnswerValue): ResponseBodyPayload => {
  const { question_id, question_type } = q;
  switch (question_type) {
    case 'MultipleChoice':
      if (Array.isArray(answer)) return { question_id, question_type, answer };
      break;
    case 'Number':
    case 'Scale':
      if (typeof answer === 'number') return { question_id, question_type, answer };
      break;
    case 'Text':
    case 'TextLong':
    case 'SingleChoice':
      if (typeof answer === 'string') return { question_id, question_type, answer };
      break;
    default:
      question_type satisfies never;
  }
  throw new Error(`"${q.title}" requires a ${question_type} answer, got ${JSON.stringify(answer)}`);
};

export const answers = (
  target: CreatedQuestionnaire,
  byTitle: Record<string, AnswerValue>,
): ResponseBodyPayload[] =>
  Object.entries(byTitle).map(([title, value]) => {
    const matches = target.questions.filter((q) => q.title === title);
    if (matches.length === 0) throw new Error(`Question "${title}" not found in "${target.title}"`);
    if (matches.length > 1) throw new Error(`Multiple questions named "${title}". Select one with answerFor().`);
    return answerFor(matches[0], value);
  });

type EditQuestionnairePayload = components['schemas']['EditQuestionnaire'];

/** 作成済みのアンケートを PATCH /api/questionnaires/{id} の本文にし、一部の項目だけ差し替える */
export const questionnaireEdit = (
  current: CreatedQuestionnaire,
  overrides: Partial<EditQuestionnairePayload> = {},
): EditQuestionnairePayload => ({
  questionnaire_id: current.questionnaire_id,
  title: current.title,
  description: current.description,
  response_due_date_time: current.response_due_date_time,
  response_viewable_by: current.response_viewable_by,
  is_anonymous: current.is_anonymous,
  is_duplicate_answer_allowed: current.is_duplicate_answer_allowed,
  is_published: current.is_published,
  target: current.target,
  admin: current.admin,
  questions: current.questions,
  ...overrides,
});
