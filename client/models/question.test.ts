import { describe, expect, expectTypeOf, it } from 'vitest';
import type { components } from '~/composables/type-fetch/anke-to/openapi';
import {
  isQuestionCategory,
  questionCategoryByType,
  questionTypeLabels,
  questionTypes,
  type QuestionType,
  type ResponseBodyOf,
} from './question';

describe('設問タイプ', () => {
  it('生成型の設問・回答・新規回答で同じタイプを扱う', () => {
    expectTypeOf<(typeof questionTypes)[number]>().toEqualTypeOf<QuestionType>();
    expectTypeOf<ResponseBodyOf['question_type']>().toEqualTypeOf<QuestionType>();
    expectTypeOf<components['schemas']['NewResponseBody']['question_type']>().toEqualTypeOf<QuestionType>();
  });

  it('並び順の一覧はすべてのタイプを1回ずつ含む', () => {
    expect([...questionTypes].sort()).toEqual(Object.keys(questionTypeLabels).sort());
    expect(new Set(questionTypes).size).toBe(questionTypes.length);
  });

  it('分類で絞り込める', () => {
    const choices = questionTypes.filter((type) => isQuestionCategory({ question_type: type }, 'choice'));
    expect(choices).toEqual(['MultipleChoice', 'SingleChoice']);
    expect(Object.keys(questionCategoryByType).sort()).toEqual([...questionTypes].sort());
  });
});
