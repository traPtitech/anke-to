import type { components } from '~/composables/type-fetch/anke-to/openapi';

type Schemas = components['schemas'];

export type QuestionType = Schemas['QuestionSettingsByType']['question_type'];

export type QuestionSettingsOf<T extends QuestionType = QuestionType> = Extract<
  Schemas['QuestionSettingsByType'],
  { question_type: T }
>;

export type GatewayQuestion<T extends QuestionType = QuestionType> = Extract<Schemas['Question'], { question_type: T }>;

export type ResponseBodyOf<T extends QuestionType = QuestionType> = Extract<Schemas['ResponseBody'], { question_type: T }>;

export type NewResponseBodyOf<T extends QuestionType = QuestionType> = Extract<
  Schemas['NewResponseBody'],
  { question_type: T }
>;

export type AnswerOf<T extends QuestionType> = ResponseBodyOf<T>['answer'];

/** 集計・出力で同じ扱いをする設問タイプのまとまり */
export type QuestionCategory = 'text' | 'number' | 'choice';

export const questionCategoryByType = {
  Text: 'text',
  TextLong: 'text',
  Number: 'number',
  Scale: 'number',
  SingleChoice: 'choice',
  MultipleChoice: 'choice',
} as const satisfies Record<QuestionType, QuestionCategory>;

export type QuestionTypeIn<C extends QuestionCategory> = {
  [T in QuestionType]: (typeof questionCategoryByType)[T] extends C ? T : never;
}[QuestionType];

export const isQuestionCategory = <Q extends { question_type: QuestionType }, C extends QuestionCategory>(
  question: Q,
  category: C,
): question is Extract<Q, { question_type: QuestionTypeIn<C> }> =>
  questionCategoryByType[question.question_type] === category;

export const questionTypeLabels = {
  Text: '短文',
  TextLong: '長文',
  Number: '数値',
  SingleChoice: '単一選択',
  MultipleChoice: '複数選択',
  Scale: '評価',
} satisfies Record<QuestionType, string>;

/** 質問を追加するボタンの並び順 */
export const questionTypes = [
  'Text',
  'TextLong',
  'Number',
  'MultipleChoice',
  'SingleChoice',
  'Scale',
] as const satisfies readonly QuestionType[];

export const isResponseBodyOf = <T extends QuestionType>(
  body: Schemas['ResponseBody'],
  type: T,
): body is ResponseBodyOf<T> => body.question_type === type;
