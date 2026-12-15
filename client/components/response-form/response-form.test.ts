// @vitest-environment nuxt

import { mockNuxtImport, mountSuspended } from '@nuxt/test-utils/runtime';
import { flushPromises, type VueWrapper } from '@vue/test-utils';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import { sampleQuestionnaire, sampleResponse } from '~/test/fixtures';
import ResponseForm from './response-form.vue';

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
