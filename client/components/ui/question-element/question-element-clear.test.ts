// @vitest-environment nuxt

import { mountSuspended } from '@nuxt/test-utils/runtime';
import { describe, expect, it } from 'vitest';
import { nextTick, reactive } from 'vue';
import { checkQuestionValidity, type QuestionElementScale, type QuestionElementSingleChoice } from './composables';
import QuestionElement from './question-element.vue';

const base = { title: '設問', description: '', created_at: '2026-01-01T00:00:00Z' };

const singleChoice = (override: Partial<QuestionElementSingleChoice> = {}) =>
  reactive({
    ...base,
    question_type: 'SingleChoice',
    options: ['A', 'B'],
    is_required: false,
    answer: 'B',
    ...override,
  } as QuestionElementSingleChoice);

const scale = (override: Partial<QuestionElementScale> = {}) =>
  reactive({
    ...base,
    question_type: 'Scale',
    min_value: 1,
    max_value: 5,
    min_label: '低',
    max_label: '高',
    is_required: false,
    answer: 3,
    ...override,
  } as QuestionElementScale);

const mountQuestion = (question: QuestionElementSingleChoice | QuestionElementScale) =>
  mountSuspended(QuestionElement, {
    props: { modelValue: question, mode: 'edit' },
    global: { stubs: { Icon: true, MarkdownBlock: true } },
  });

const clearButton = '.question-answer-clear-button';
const hiddenClass = 'question-answer-clear-button-hidden';

describe('選択の解除', () => {
  it.each([
    ['単一選択', singleChoice],
    ['評価', scale],
  ])('任意の%sは解除ボタンで未回答に戻せる', async (_, create) => {
    const question = create();
    const wrapper = await mountQuestion(question);
    expect(wrapper.findAll<HTMLInputElement>('input[type="radio"]').some((r) => r.element.checked)).toBe(true);
    expect(wrapper.get(clearButton).classes()).not.toContain(hiddenClass);

    await wrapper.get(clearButton).trigger('click');
    await nextTick();

    expect(question.answer).toBeUndefined();
    expect(wrapper.findAll<HTMLInputElement>('input[type="radio"]').some((r) => r.element.checked)).toBe(false);
    expect(wrapper.get(clearButton).classes()).toContain(hiddenClass);
  });

  it('必須の設問と閲覧時には解除ボタンを出さない', async () => {
    for (const question of [singleChoice({ is_required: true }), scale({ is_required: true })]) {
      expect((await mountQuestion(question)).find(clearButton).exists()).toBe(false);
    }
    const view = await mountSuspended(QuestionElement, {
      props: { modelValue: singleChoice(), mode: 'view' },
      global: { stubs: { Icon: true, MarkdownBlock: true } },
    });
    expect(view.find(clearButton).exists()).toBe(false);
  });

  it('必須の評価で同じ星をもう一度押すと未回答として扱う', async () => {
    const question = scale({ is_required: true });
    const wrapper = await mountQuestion(question);

    await wrapper.findAll('.p-rating-option')[2]!.trigger('click');

    expect(question.answer).toBeUndefined();
    expect(checkQuestionValidity(question)).toBe(false);
  });
});
