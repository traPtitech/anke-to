// @vitest-environment nuxt

import { mountSuspended } from '@nuxt/test-utils/runtime';
import { describe, expect, it } from 'vitest';
import { nextTick, reactive, ref } from 'vue';
import {
  checkQuestionFilled,
  checkQuestionValidity,
  getQuestionValidationError,
  useQuestionValidity,
  type QuestionElement,
  type QuestionElementOf,
} from './composables';
import QuestionElementView from './question-element.vue';
import { sampleQuestionElement } from '~/test/fixtures';

const base = {
  question_id: 1,
  title: '設問',
  description: '',
  created_at: '2026-01-01T00:00:00Z',
};

const makeText = (override: Partial<QuestionElementOf<'Text'>> = {}): QuestionElementOf<'Text'> => ({
  ...sampleQuestionElement('Text', '', { title: '設問' }),
  ...override,
});

const makeNumber = (override: Partial<QuestionElementOf<'Number'>> = {}): QuestionElementOf<'Number'> => ({
  ...sampleQuestionElement('Number', undefined, { title: '設問' }),
  ...override,
});

describe('設問バリデーション composables', () => {
  it('初期表示の制約違反下書きは即座に valid=false かつ showError=true になる', async () => {
    const draft = reactive(makeText({ max_length: 3, answer: 'abcd' }));
    const { valid, error, showError } = useQuestionValidity(() => draft);

    expect(valid.value).toBe(false);
    expect(showError.value).toBe(true);
    expect(error.value).toContain('3文字以内');

    const wrapper = await mountSuspended(QuestionElementView, {
      props: { modelValue: draft, mode: 'edit' },
      global: { stubs: { Icon: true, MarkdownBlock: true } },
    });
    expect(wrapper.find('.error-message').exists()).toBe(true);
    expect(wrapper.find('.base-invalid').exists()).toBe(true);
  });

  it('未入力の必須設問は valid=false でも未操作の間は showError=false、編集で空になると showError=true', async () => {
    const required = reactive(makeText({ is_required: true, answer: '' }));
    const { valid, showError } = useQuestionValidity(() => required);

    expect(valid.value).toBe(false);
    expect(showError.value).toBe(false);

    required.answer = 'ok';
    await nextTick();
    expect(valid.value).toBe(true);
    expect(showError.value).toBe(false);

    required.answer = '';
    await nextTick();
    expect(valid.value).toBe(false);
    expect(showError.value).toBe(true);
  });

  it('answer が変わらなくても制約変更と設問オブジェクト差し替えにリアクティブに追従する', async () => {
    const q1 = reactive(makeText({ max_length: 10, answer: 'abc' }));
    const q2 = reactive(makeText({ question_id: 2, is_required: true, answer: '' }));
    const active = ref<QuestionElement>(q1);
    const { valid, showError } = useQuestionValidity(() => active.value);

    expect(valid.value).toBe(true);
    expect(showError.value).toBe(false);

    q1.max_length = 2;
    await nextTick();
    expect(valid.value).toBe(false);
    expect(showError.value).toBe(true);

    active.value = q2;
    await nextTick();
    expect(valid.value).toBe(false);
    expect(showError.value).toBe(false);
  });

  it('絵文字や改行を含む文字列をコードポイント数で正しく判定する', () => {
    const exact = makeText({ max_length: 4, answer: '😀😀\na' });
    expect(checkQuestionValidity(exact)).toBe(true);

    const over = makeText({ max_length: 3, answer: '😀😀\na' });
    expect(checkQuestionValidity(over)).toBe(false);
    expect(getQuestionValidationError(over)).toContain('現在 4 文字');
  });

  it('空白文字は必須では未回答扱い、任意では送信除外と整合し max_length を誤ブロックしない', () => {
    const requiredSpaces = makeText({ is_required: true, answer: '   ' });
    expect(checkQuestionFilled(requiredSpaces)).toBe(false);
    expect(getQuestionValidationError(requiredSpaces)).toBe('回答必須の質問です');

    const optionalSpaces = makeText({ is_required: false, max_length: 2, answer: '     ' });
    expect(checkQuestionFilled(optionalSpaces)).toBe(false);
    expect(checkQuestionValidity(optionalSpaces)).toBe(true);

    const optionalPaddedText = makeText({ is_required: false, max_length: 4, answer: '  abc' });
    expect(checkQuestionFilled(optionalPaddedText)).toBe(true);
    expect(checkQuestionValidity(optionalPaddedText)).toBe(false);
  });

  it('数値の最小値・最大値（小数と境界値を含む）を正しく判定する', () => {
    expect(checkQuestionValidity(makeNumber({ min_value: -1.5, max_value: 2.5, answer: -1.5 }))).toBe(true);
    expect(checkQuestionValidity(makeNumber({ min_value: -1.5, max_value: 2.5, answer: 2.5 }))).toBe(true);
    expect(getQuestionValidationError(makeNumber({ min_value: -1.5, answer: -1.6 }))).toBe(
      '-1.5以上の値を入力してください',
    );
    expect(getQuestionValidationError(makeNumber({ max_value: 2.5, answer: 2.6 }))).toBe(
      '2.5以下の値を入力してください',
    );
  });

  it('view モードおよび未回答 (undefined) を含む回答詳細データでも例外を出さずエラー表示を抑止する', async () => {
    const unansweredText = Object.assign(makeText({ is_required: false, max_length: 10 }), { answer: undefined });
    const unansweredMulti: QuestionElement = Object.assign(
      {
        ...base,
        question_id: 3,
        question_type: 'MultipleChoice' as const,
        is_required: true,
        options: ['A', 'B'],
        answer: [] as string[],
      },
      { answer: undefined },
    );

    expect(checkQuestionFilled(unansweredText)).toBe(false);
    expect(getQuestionValidationError(unansweredText)).toBeNull();
    expect(checkQuestionFilled(unansweredMulti)).toBe(false);
    expect(getQuestionValidationError(unansweredMulti)).toBe('回答必須の質問です');

    const textWrapper = await mountSuspended(QuestionElementView, {
      props: { modelValue: reactive(unansweredText), mode: 'view' },
      global: { stubs: { Icon: true, MarkdownBlock: true } },
    });
    expect(textWrapper.find('.error-message').exists()).toBe(false);

    const multiWrapper = await mountSuspended(QuestionElementView, {
      props: { modelValue: reactive(unansweredMulti), mode: 'view' },
      global: { stubs: { Icon: true, MarkdownBlock: true } },
    });
    expect(multiWrapper.find('.error-message').exists()).toBe(false);
  });
});
