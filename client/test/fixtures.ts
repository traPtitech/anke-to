import type { DraftAnswerOf } from '~/components/ui/question-element/composables';
import type { QuestionResultResponses } from '~/components/questionnaire-result/composables/use-questionnaire-result';
import {
  questionTypes,
  type AnswerOf,
  type GatewayQuestion,
  type QuestionType,
  type ResponseBodyOf,
} from '~/models/question';
import type { GatewayQuestionnaire } from '~/models/questionnaire';
import type { GatewayResponse } from '~/models/response';

const createdAt = '2026-01-01T00:00:00Z';
const questionBase = { question_id: 1, description: '', is_required: false, created_at: createdAt };

/** 設問タイプごとの代表的な設問。タイプを足すとここが型エラーになる */
const questionSamples: { [T in QuestionType]: GatewayQuestion<T> } = {
  Text: { ...questionBase, title: '一言', question_type: 'Text' },
  TextLong: { ...questionBase, title: '感想', question_type: 'TextLong' },
  Number: { ...questionBase, title: '人数', question_type: 'Number' },
  SingleChoice: { ...questionBase, title: '部屋', question_type: 'SingleChoice', options: ['和室', '洋室'] },
  MultipleChoice: { ...questionBase, title: '曜日', question_type: 'MultipleChoice', options: ['月', '火'] },
  Scale: {
    ...questionBase,
    title: '満足度',
    question_type: 'Scale',
    min_value: 1,
    max_value: 5,
    min_label: '低',
    max_label: '高',
  },
};

/** 設問タイプごとの代表的な回答 (上の設問の選択肢や範囲に収まる値) */
const responseBodySamples: { [T in QuestionType]: ResponseBodyOf<T> } = {
  Text: { question_id: 1, question_type: 'Text', answer: '参加' },
  TextLong: { question_id: 1, question_type: 'TextLong', answer: '楽しみ' },
  Number: { question_id: 1, question_type: 'Number', answer: 2 },
  SingleChoice: { question_id: 1, question_type: 'SingleChoice', answer: '和室' },
  MultipleChoice: { question_id: 1, question_type: 'MultipleChoice', answer: ['月', '火'] },
  Scale: { question_id: 1, question_type: 'Scale', answer: 4 },
};

export const sampleQuestion = <T extends QuestionType>(type: T, override: Partial<GatewayQuestion<T>> = {}) => ({
  ...structuredClone(questionSamples[type]),
  ...override,
});

export const sampleResponseBody = <T extends QuestionType>(type: T, questionId: number, answer?: AnswerOf<T>) =>
  answer === undefined
    ? { ...structuredClone(responseBodySamples[type]), question_id: questionId }
    : { question_id: questionId, question_type: type, answer };

export const sampleQuestionElement = <T extends QuestionType>(
  type: T,
  answer: DraftAnswerOf<T>,
  override: Partial<GatewayQuestion<T>> = {},
) => ({ ...sampleQuestion(type, override), answer });

export const sampleQuestionResult = <T extends QuestionType>(
  type: T,
  responses: QuestionResultResponses<AnswerOf<T>>,
  override: Partial<GatewayQuestion<T>> = {},
) => ({ ...sampleQuestion(type, override), responses });

/** すべての設問タイプを1問ずつ、questionTypes の順に question_id 1 から並べる */
export const sampleQuestionsOfAllTypes = () =>
  questionTypes.map((type, index): GatewayQuestion => sampleQuestion(type, { question_id: index + 1 }));

export const sampleResponseBodiesOfAllTypes = () =>
  questionTypes.map((type, index) => ({ ...structuredClone(responseBodySamples[type]), question_id: index + 1 }));

export const sampleQuestionnaire = (override: Partial<GatewayQuestionnaire> = {}): GatewayQuestionnaire => ({
  questionnaire_id: 10,
  title: 'テストアンケート',
  description: '',
  response_due_date_time: new Date(Date.now() + 86_400_000).toISOString(),
  response_viewable_by: 'anyone',
  is_published: true,
  is_anonymous: false,
  is_duplicate_answer_allowed: false,
  created_at: createdAt,
  modified_at: createdAt,
  admins: ['alice'],
  admin: { users: ['alice'], groups: [] },
  target: { users: [], groups: [] },
  targets: [],
  respondents: [],
  questions: [sampleQuestion('Text', { title: '設問1' })],
  ...override,
});

export const sampleResponse = (override: Partial<GatewayResponse> = {}): GatewayResponse => ({
  response_id: 99,
  questionnaire_id: 10,
  respondent: 'alice',
  is_draft: true,
  is_anonymous: false,
  submitted_at: createdAt,
  modified_at: createdAt,
  body: [sampleResponseBody('Text', 1, '下書き本文')],
  ...override,
});
