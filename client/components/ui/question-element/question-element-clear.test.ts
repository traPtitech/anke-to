// @vitest-environment nuxt

import { mountSuspended } from '@nuxt/test-utils/runtime';
import { enableAutoUnmount } from '@vue/test-utils';
import { afterEach, describe, expect, it } from 'vitest';
import { reactive } from 'vue';
import { checkQuestionValidity, type QuestionElementScale, type QuestionElementSingleChoice } from './composables';
import QuestionElement from './question-element.vue';

// body に残ると useId の id が次のテストと重複し、label が別の input を指す
enableAutoUnmount(afterEach);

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
    // 未接続の要素では label や radio の click が change まで伝わらない
    attachTo: document.body,
    global: { stubs: { Icon: true, MarkdownBlock: true } },
  });

const flushTimers = () => new Promise((resolve) => setTimeout(resolve));

describe('選択の解除', () => {
  it.each(['input[type="radio"]', 'label'])('任意の単一選択で選択中の%sをもう一度押すと解除する', async (selector) => {
    const question = singleChoice();
    const wrapper = await mountQuestion(question);
    const radios = wrapper.findAll<HTMLInputElement>('input[type="radio"]');
    expect(radios[1]!.element.checked).toBe(true);

    wrapper.findAll<HTMLElement>(selector)[1]!.element.click();
    await flushTimers();

    expect(question.answer).toBeUndefined();
    expect(radios.some((r) => r.element.checked)).toBe(false);

    wrapper.findAll<HTMLElement>(selector)[1]!.element.click();
    await flushTimers();
    expect(question.answer).toBe('B');
  });

  it('任意の単一選択で選択中にSpaceを押すと解除する', async () => {
    const question = singleChoice();
    const wrapper = await mountQuestion(question);

    await wrapper.findAll('input[type="radio"]')[1]!.trigger('keyup', { key: ' ' });

    expect(question.answer).toBeUndefined();
  });

  it('別の選択肢を押したときは解除せずに選び直す', async () => {
    const question = singleChoice();
    const wrapper = await mountQuestion(question);

    wrapper.findAll<HTMLInputElement>('input[type="radio"]')[0]!.element.click();
    await flushTimers();

    expect(question.answer).toBe('A');
  });

  it('必須の単一選択では解除しない', async () => {
    const question = singleChoice({ is_required: true });
    const wrapper = await mountQuestion(question);

    wrapper.findAll<HTMLInputElement>('input[type="radio"]')[1]!.element.click();
    await flushTimers();

    expect(question.answer).toBe('B');
  });

  it('任意の評価で同じ星をもう一度押すと解除する', async () => {
    const question = scale();
    const wrapper = await mountQuestion(question);

    await wrapper.findAll('.p-rating-option')[2]!.trigger('click');

    expect(question.answer).toBeUndefined();
  });

  it('必須の評価で同じ星をもう一度押すと未回答として扱う', async () => {
    const question = scale({ is_required: true });
    const wrapper = await mountQuestion(question);

    await wrapper.findAll('.p-rating-option')[2]!.trigger('click');

    expect(question.answer).toBeUndefined();
    expect(checkQuestionValidity(question)).toBe(false);
  });
});
