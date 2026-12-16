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

    await wrapper.findAll('.base-rating-option')[2]!.trigger('click');

    expect(question.answer).toBeUndefined();
    expect(checkQuestionValidity(question)).toBe(false);
  });

  it('min_value が 0 の評価で星と値が正しく対応し解除できる', async () => {
    const question = scale({ min_value: 0, max_value: 5, answer: undefined });
    const wrapper = await mountQuestion(question);

    const stars = wrapper.findAll('.base-rating-option');
    expect(stars).toHaveLength(6);
    expect(wrapper.get('[role="radiogroup"]').attributes('aria-label')).toBe(question.title);
    expect(stars[0]!.get('input').attributes('aria-label')).toBe('0');

    await stars[0]!.trigger('click');
    expect(question.answer).toBe(0);

    await stars[5]!.trigger('click');
    expect(question.answer).toBe(5);

    await wrapper.get(clearButton).trigger('click');
    await nextTick();
    expect(question.answer).toBeUndefined();
  });

  it('負の min_value (-2..2) で星と値が正しく対応する', async () => {
    const question = scale({ min_value: -2, max_value: 2, answer: undefined });
    const wrapper = await mountQuestion(question);

    const stars = wrapper.findAll('.base-rating-option');
    expect(stars).toHaveLength(5);

    await stars[0]!.trigger('click');
    expect(question.answer).toBe(-2);

    await stars[2]!.trigger('click');
    expect(question.answer).toBe(0);

    await stars[4]!.trigger('click');
    expect(question.answer).toBe(2);
  });

  it('保存済みの回答 0 が初期表示時に選択済みとして反映される', async () => {
    const question = scale({ min_value: 0, max_value: 5, answer: 0 });
    const wrapper = await mountQuestion(question);

    const radios = wrapper.findAll<HTMLInputElement>('input[type="radio"]');
    expect(radios).toHaveLength(6);
    expect(radios[0]!.element.checked).toBe(true);
    expect(radios[1]!.element.checked).toBe(false);
    expect(wrapper.get(clearButton).classes()).not.toContain(hiddenClass);
  });

  it.each([
    ['単一選択', singleChoice],
    ['評価', scale],
  ])('任意の%sは解除後も同じ設問の先頭の選択肢へフォーカスを戻す', async (_, create) => {
    const question = create();
    const wrapper = await mountSuspended(QuestionElement, {
      props: { modelValue: question, mode: 'edit' },
      attachTo: document.body,
      global: { stubs: { Icon: true, MarkdownBlock: true } },
    });
    const button = wrapper.get<HTMLButtonElement>(clearButton);
    button.element.focus();
    expect(document.activeElement).toBe(button.element);

    await button.trigger('click');
    await nextTick();

    expect(question.answer).toBeUndefined();
    expect(document.activeElement).toBe(wrapper.findAll<HTMLInputElement>('input[type="radio"]')[0]!.element);
    wrapper.unmount();
  });

  it('min_value と max_value が同一でも 1 つの星として選択・解除できる', async () => {
    const question = scale({ min_value: 3, max_value: 3, answer: undefined });
    const wrapper = await mountQuestion(question);

    const stars = wrapper.findAll('.base-rating-option');
    expect(stars).toHaveLength(1);

    await stars[0]!.trigger('click');
    expect(question.answer).toBe(3);

    await wrapper.get(clearButton).trigger('click');
    await nextTick();
    expect(question.answer).toBeUndefined();
  });
});
