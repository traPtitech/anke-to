// @vitest-environment nuxt

import { mockNuxtImport, mountSuspended } from '@nuxt/test-utils/runtime';
import { flushPromises, type VueWrapper } from '@vue/test-utils';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type {
  GatewayQuestionMultipleChoice,
  GatewayQuestionScale,
  GatewayQuestionSingleChoice,
  GatewayQuestionText,
} from '~/models/question';
import { sampleQuestion, sampleQuestionnaire, sampleResponse } from '~/test/fixtures';
import ResponseForm from './response-form.vue';
import { convertToBody, getResponseFormState } from './store';

const { post, patch, navigate, toast } = vi.hoisted(() => ({
  post: vi.fn(),
  patch: vi.fn(),
  navigate: vi.fn(),
  toast: vi.fn(),
}));
mockNuxtImport('navigateTo', () => navigate);
vi.mock('~/composables/use-toast', () => ({ useToast: () => ({ add: toast }) }));
vi.mock('~/composables/type-fetch/anke-to/client', () => ({ postNewResponse: post, patchResponse: patch }));

const global = { stubs: { Icon: true, MarkdownBlock: true } };
let wrapper: VueWrapper;
const button = (label: string) => {
  const match = wrapper.findAll<HTMLButtonElement>('button').find((b) => b.text() === label);
  if (!match) throw new Error(label + ' ボタンがありません');
  return match;
};
beforeEach(() => {
  vi.resetAllMocks();
});
afterEach(() => {
  wrapper?.unmount();
  vi.useRealTimers();
  vi.restoreAllMocks();
});

it('必須欄が未入力でも記入済みの項目だけを下書きに保存できる', async () => {
  const [text] = sampleQuestionnaire().questions;
  const questionnaire = sampleQuestionnaire({
    questions: [text, { ...text, question_id: 2, title: '必須', is_required: true }],
  });
  wrapper = await mountSuspended(ResponseForm, { props: { questionnaire }, global });
  expect(button('一時保存').element.disabled).toBe(true);
  await wrapper.get('input').setValue('途中');
  expect(button('送信').element.disabled).toBe(true);
  post.mockResolvedValue({ response_id: 51 });
  await button('一時保存').trigger('click');
  await flushPromises();
  expect(post).toHaveBeenCalledWith(
    10,
    {
      is_draft: true,
      body: [{ question_id: 1, question_type: 'Text', answer: '途中' }],
    },
    expect.any(String),
  );
  expect(navigate).toHaveBeenCalledWith({ path: '/responses/51/edit' });
});

it('画面を開いたまま締切を過ぎた場合、次の時計更新を待たずに送信を止める', async () => {
  vi.useFakeTimers({ toFake: ['Date'] });
  const questionnaire = sampleQuestionnaire({ response_due_date_time: new Date(Date.now() + 1000).toISOString() });
  wrapper = await mountSuspended(ResponseForm, { props: { questionnaire }, global });
  await wrapper.get('input').setValue('回答');
  expect(button('送信').element.disabled).toBe(false);
  vi.setSystemTime(Date.now() + 1001);
  await button('送信').trigger('click');
  expect(post).not.toHaveBeenCalled();
  expect(button('一時保存').element.disabled).toBe(true);
  expect(button('送信').attributes('title')).toContain('回答期限');
});

it('送信処理中の追記と二重送信を防ぎ、失敗後は入力を保持して再試行できる', async () => {
  wrapper = await mountSuspended(ResponseForm, { props: { questionnaire: sampleQuestionnaire() }, global });
  const input = wrapper.get<HTMLInputElement>('input');
  await input.setValue('初稿');
  const request = Promise.withResolvers<never>();
  post.mockReturnValueOnce(request.promise).mockResolvedValueOnce({ response_id: 52 });
  vi.spyOn(console, 'error').mockImplementation(() => {});
  await button('送信').trigger('click');
  expect(input.element.closest('fieldset')?.disabled).toBe(true);
  expect(button('一時保存').element.disabled).toBe(true);
  await button('送信').trigger('click');
  expect(post).toHaveBeenCalledTimes(1);
  request.reject(new Error('offline'));
  await flushPromises();
  expect(navigate).not.toHaveBeenCalled();
  expect(input.element.value).toBe('初稿');
  expect(input.element.closest('fieldset')?.disabled).toBe(false);
  await input.setValue('再送');
  await button('送信').trigger('click');
  await flushPromises();
  expect(post).toHaveBeenLastCalledWith(
    10,
    {
      is_draft: false,
      body: [{ question_id: 1, question_type: 'Text', answer: '再送' }],
    },
    expect.any(String),
  );
  const [[, , firstKey], [, , editedKey]] = post.mock.calls;
  expect(editedKey).not.toBe(firstKey);
  expect(navigate).toHaveBeenCalledWith({ path: '/responses/52' });
});

it('応答を受け取れなかった送信を同じ内容で再送すると、同じ Idempotency-Key で送って回答を重複させない', async () => {
  vi.spyOn(console, 'error').mockImplementation(() => {});
  wrapper = await mountSuspended(ResponseForm, { props: { questionnaire: sampleQuestionnaire() }, global });
  await wrapper.get('input').setValue('回答');
  post.mockRejectedValueOnce(new Error('500')).mockResolvedValueOnce({ response_id: 53 });

  await button('送信').trigger('click');
  await flushPromises();
  await button('送信').trigger('click');
  await flushPromises();

  expect(post).toHaveBeenCalledTimes(2);
  const [[, , firstKey], [, , retryKey]] = post.mock.calls;
  expect(firstKey).toMatch(/^[A-Za-z0-9_-]{1,64}$/);
  expect(retryKey).toBe(firstKey);
  expect(navigate).toHaveBeenCalledWith({ path: '/responses/53' });
});

it('送信済み回答は下書きに戻せず、元の回答IDに変更を送る', async () => {
  wrapper = await mountSuspended(ResponseForm, {
    props: { questionnaire: sampleQuestionnaire(), response: sampleResponse({ is_draft: false }) },
    global,
  });
  expect(wrapper.text()).not.toContain('一時保存');
  await wrapper.get('input').setValue('訂正');
  await button('送信').trigger('click');
  await flushPromises();
  expect(patch).toHaveBeenCalledWith(
    99,
    { is_draft: false, body: [{ question_id: 1, question_type: 'Text', answer: '訂正' }] },
    10,
  );
  expect(navigate).toHaveBeenCalledWith({ path: '/responses/99' });
});

describe('回答編集開始時の設問変更への追従', () => {
  const base = { description: '', is_required: false, created_at: '2026-01-01T00:00:00Z' };
  const singleChoice = (override: Partial<GatewayQuestionSingleChoice> = {}): GatewayQuestionSingleChoice => ({
    ...base,
    question_id: 2,
    title: '単一選択',
    question_type: 'SingleChoice',
    options: ['A', 'B'],
    ...override,
  });
  const multipleChoice = (override: Partial<GatewayQuestionMultipleChoice> = {}): GatewayQuestionMultipleChoice => ({
    ...base,
    question_id: 3,
    title: '複数選択',
    question_type: 'MultipleChoice',
    options: ['A', 'B'],
    ...override,
  });
  const scale = (override: Partial<GatewayQuestionScale> = {}): GatewayQuestionScale => ({
    ...base,
    question_id: 4,
    title: '評価',
    question_type: 'Scale',
    min_value: 1,
    max_value: 5,
    min_label: '低',
    max_label: '高',
    ...override,
  });
  const text = (override: Partial<GatewayQuestionText> = {}): GatewayQuestionText => ({
    ...base,
    question_id: 5,
    title: '自由記述',
    question_type: 'Text',
    ...override,
  });

  const questionItem = (index: number) => wrapper.findAll('.question-element-container')[index]!;

  it('消えた選択肢と範囲外のScaleだけを未選択に戻し、有効な回答と値0を維持して理由を知らせる', async () => {
    const questionnaire = sampleQuestionnaire({
      questions: [
        singleChoice({ question_id: 1, options: ['A', 'C'] }),
        multipleChoice({ question_id: 2, options: ['A', 'C'] }),
        scale({ question_id: 3, min_value: 1, max_value: 5 }),
        scale({ question_id: 4, min_value: 0, max_value: 5 }),
        singleChoice({ question_id: 5, options: ['A', 'B'] }),
        text({ question_id: 6 }),
      ],
    });
    const response = sampleResponse({
      is_draft: false,
      body: [
        { question_id: 1, question_type: 'SingleChoice', answer: 'B' },
        { question_id: 2, question_type: 'MultipleChoice', answer: ['A', 'B', 'D'] },
        { question_id: 3, question_type: 'Scale', answer: 6 },
        { question_id: 4, question_type: 'Scale', answer: 0 },
        { question_id: 5, question_type: 'SingleChoice', answer: 'B' },
        { question_id: 6, question_type: 'Text', answer: '正常な回答' },
      ],
    });

    patch.mockResolvedValue(undefined);
    wrapper = await mountSuspended(ResponseForm, { props: { questionnaire, response }, global });
    await flushPromises();

    expect(patch).not.toHaveBeenCalled();
    expect(post).not.toHaveBeenCalled();

    expect(
      questionItem(0)
        .findAll<HTMLInputElement>('input[type="radio"]')
        .some((r) => r.element.checked),
    ).toBe(false);
    const multiInputs = questionItem(1).findAll<HTMLInputElement>('input[type="checkbox"]');
    expect(multiInputs.map((input) => [input.attributes('value'), input.element.checked])).toEqual([
      ['A', true],
      ['C', false],
    ]);
    expect(
      questionItem(2)
        .findAll<HTMLInputElement>('input[type="radio"]')
        .some((r) => r.element.checked),
    ).toBe(false);
    const zeroScaleRadios = questionItem(3).findAll<HTMLInputElement>('input[type="radio"]');
    expect(zeroScaleRadios).toHaveLength(6);
    expect(zeroScaleRadios[0]!.element.checked).toBe(true);
    expect(
      questionItem(4)
        .findAll<HTMLInputElement>('input[type="radio"]')
        .find((r) => r.element.checked)
        ?.attributes('value'),
    ).toBe('B');
    expect(questionItem(5).get<HTMLInputElement>('input').element.value).toBe('正常な回答');

    const notices = wrapper.findAll('.question-element-notice');
    expect(notices).toHaveLength(3);
    expect(notices[0]!.text()).toBe('選択肢の変更により、以前の回答を解除しました。');
    expect(notices[1]!.text()).toBe('選択肢の変更により、選べなくなった回答を2件外しました。');
    expect(notices[2]!.text()).toBe('評価範囲が変わったため、以前の回答を解除しました。');
    expect(questionItem(0).find('.question-element-notice').exists()).toBe(true);
    expect(questionItem(1).find('.question-element-notice').exists()).toBe(true);
    expect(questionItem(2).find('.question-element-notice').exists()).toBe(true);
    expect(questionItem(4).find('.question-element-notice').exists()).toBe(false);
    expect(questionItem(5).find('.question-element-notice').exists()).toBe(false);

    await button('送信').trigger('click');
    await flushPromises();
    expect(patch).toHaveBeenCalledTimes(1);
    expect(patch).toHaveBeenCalledWith(
      99,
      {
        is_draft: false,
        body: [
          { question_id: 2, question_type: 'MultipleChoice', answer: ['A'] },
          { question_id: 4, question_type: 'Scale', answer: 0 },
          { question_id: 5, question_type: 'SingleChoice', answer: 'B' },
          { question_id: 6, question_type: 'Text', answer: '正常な回答' },
        ],
      },
      10,
    );
  });

  it('必須の回答が消えたら再選択するまで送信できず、再選択後に一度だけサーバーへ保存する', async () => {
    const questionnaire = sampleQuestionnaire({
      questions: [
        singleChoice({ question_id: 1, is_required: true, options: ['C', 'D'] }),
        scale({ question_id: 2, is_required: true, min_value: 1, max_value: 5 }),
      ],
    });
    const response = sampleResponse({
      is_draft: false,
      body: [
        { question_id: 1, question_type: 'SingleChoice', answer: 'B' },
        { question_id: 2, question_type: 'Scale', answer: 6 },
      ],
    });
    patch.mockResolvedValue(undefined);
    wrapper = await mountSuspended(ResponseForm, { props: { questionnaire, response }, global });
    await flushPromises();

    expect(patch).not.toHaveBeenCalled();
    expect(button('送信').element.disabled).toBe(true);

    await questionItem(0).findAll<HTMLInputElement>('input[type="radio"]')[1]!.trigger('change');
    await flushPromises();
    expect(button('送信').element.disabled).toBe(true);

    await questionItem(1).findAll<HTMLInputElement>('input[type="radio"]')[2]!.trigger('change');
    await flushPromises();
    expect(button('送信').element.disabled).toBe(false);

    await button('送信').trigger('click');
    await flushPromises();
    expect(patch).toHaveBeenCalledTimes(1);
    expect(patch).toHaveBeenCalledWith(
      99,
      {
        is_draft: false,
        body: [
          { question_id: 1, question_type: 'SingleChoice', answer: 'D' },
          { question_id: 2, question_type: 'Scale', answer: 3 },
        ],
      },
      10,
    );
  });

  it('下書きでは必須の再選択後も一時保存でき、送信すると下書きを提出済みに更新する', async () => {
    const questionnaire = sampleQuestionnaire({
      questions: [singleChoice({ question_id: 1, is_required: true, options: ['A', 'C'] }), text({ question_id: 2 })],
    });
    const response = sampleResponse({
      is_draft: true,
      body: [
        { question_id: 1, question_type: 'SingleChoice', answer: 'B' },
        { question_id: 2, question_type: 'Text', answer: '下書き本文' },
      ],
    });
    patch.mockResolvedValue(undefined);
    wrapper = await mountSuspended(ResponseForm, { props: { questionnaire, response }, global });
    await flushPromises();

    expect(patch).not.toHaveBeenCalled();
    expect(button('送信').element.disabled).toBe(true);
    expect(button('一時保存').element.disabled).toBe(false);
    await button('一時保存').trigger('click');
    await flushPromises();
    expect(patch).toHaveBeenLastCalledWith(
      99,
      {
        is_draft: true,
        body: [{ question_id: 2, question_type: 'Text', answer: '下書き本文' }],
      },
      10,
    );
    expect(navigate).not.toHaveBeenCalled();

    await questionItem(0).findAll<HTMLInputElement>('input[type="radio"]')[0]!.trigger('change');
    await flushPromises();
    expect(button('送信').element.disabled).toBe(false);
    await button('送信').trigger('click');
    await flushPromises();
    expect(patch).toHaveBeenLastCalledWith(
      99,
      {
        is_draft: false,
        body: [
          { question_id: 1, question_type: 'SingleChoice', answer: 'A' },
          { question_id: 2, question_type: 'Text', answer: '下書き本文' },
        ],
      },
      10,
    );
    expect(navigate).toHaveBeenCalledWith({ path: '/responses/99' });
  });

  it('任意の回答が消えても他の有効な回答があればそのまま送信でき、正常時は理由を出さない', async () => {
    const questionnaire = sampleQuestionnaire({
      questions: [singleChoice({ question_id: 1, options: ['A', 'C'] }), text({ question_id: 2 })],
    });
    const response = sampleResponse({
      is_draft: false,
      body: [
        { question_id: 1, question_type: 'SingleChoice', answer: 'B' },
        { question_id: 2, question_type: 'Text', answer: '残す回答' },
      ],
    });
    patch.mockResolvedValue(undefined);
    wrapper = await mountSuspended(ResponseForm, { props: { questionnaire, response }, global });
    await flushPromises();

    expect(wrapper.findAll('.question-element-notice')).toHaveLength(1);
    expect(button('送信').element.disabled).toBe(false);
    await button('送信').trigger('click');
    await flushPromises();
    expect(patch).toHaveBeenCalledWith(
      99,
      {
        is_draft: false,
        body: [{ question_id: 2, question_type: 'Text', answer: '残す回答' }],
      },
      10,
    );
    wrapper.unmount();

    vi.resetAllMocks();
    patch.mockResolvedValue(undefined);
    const validQuestionnaire = sampleQuestionnaire({
      questions: [
        singleChoice({ question_id: 1, options: ['A', 'B'] }),
        scale({ question_id: 2, min_value: 0, max_value: 5 }),
      ],
    });
    const validResponse = sampleResponse({
      is_draft: false,
      body: [
        { question_id: 1, question_type: 'SingleChoice', answer: 'B' },
        { question_id: 2, question_type: 'Scale', answer: 0 },
      ],
    });
    wrapper = await mountSuspended(ResponseForm, {
      props: { questionnaire: validQuestionnaire, response: validResponse },
      global,
    });
    await flushPromises();
    expect(wrapper.find('.question-element-notice').exists()).toBe(false);
    expect(questionItem(1).findAll<HTMLInputElement>('input[type="radio"]')[0]!.element.checked).toBe(true);
    await button('送信').trigger('click');
    await flushPromises();
    expect(patch).toHaveBeenCalledWith(
      99,
      {
        is_draft: false,
        body: [
          { question_id: 1, question_type: 'SingleChoice', answer: 'B' },
          { question_id: 2, question_type: 'Scale', answer: 0 },
        ],
      },
      10,
    );
  });
});

it('選択肢の変更で無効になった回答だけを編集対象から外す', () => {
  const questionnaire = sampleQuestionnaire({
    questions: [sampleQuestion('SingleChoice'), sampleQuestion('MultipleChoice', { question_id: 2 })],
  });
  const response = sampleResponse({
    body: [
      { question_id: 1, question_type: 'SingleChoice', answer: '大広間' },
      { question_id: 2, question_type: 'MultipleChoice', answer: ['月', '水'] },
    ],
  });
  const state = getResponseFormState(questionnaire, response);
  expect(convertToBody(state).body).toEqual([{ question_id: 2, question_type: 'MultipleChoice', answer: ['月'] }]);
  expect(response.body[1].answer).toEqual(['月', '水']);
});

it('下書きを連続で保存するときは直前に保存した版を使う', async () => {
  wrapper = await mountSuspended(ResponseForm, {
    props: { questionnaire: sampleQuestionnaire(), response: sampleResponse({ revision: 3 }) },
    global,
  });
  for (const revision of [3, 4]) {
    await wrapper.get('input').setValue('下書き' + revision);
    await button('一時保存').trigger('click');
    await flushPromises();
    expect(patch).toHaveBeenLastCalledWith(99, expect.objectContaining({ revision, is_draft: true }), 10);
  }
});
