// @vitest-environment nuxt
import { mockNuxtImport, mountSuspended } from '@nuxt/test-utils/runtime';
import { flushPromises, type VueWrapper } from '@vue/test-utils';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import { ref } from 'vue';
import NewQuestionnaireForm from './new-questionnaire-form.vue';
import { useStoreNewQuestionnaireForm } from './store';

const { post, navigate, toast } = vi.hoisted(() => ({ post: vi.fn(), navigate: vi.fn(), toast: vi.fn() }));
mockNuxtImport('navigateTo', () => navigate);
vi.mock('~/composables/use-toast', () => ({ useToast: () => ({ add: toast }) }));
vi.mock('~/composables/type-fetch/anke-to/client', () => ({
  postNewQuestionnaire: post,
  useMe: () => ({ data: ref({ name: 'alice' }) }),
}));

let wrapper: VueWrapper;
const title = () => wrapper.get<HTMLInputElement>('#questionnaire-title-input');
const button = (label: string) => {
  const match = wrapper.findAll<HTMLButtonElement>('button').find((b) => b.text() === label);
  if (!match) throw new Error(label + ' ボタンがありません');
  return match;
};
beforeEach(async () => {
  vi.resetAllMocks();
  useStoreNewQuestionnaireForm().reset();
  wrapper = await mountSuspended(NewQuestionnaireForm, { global: { stubs: { Icon: true, UserSpecifierInput: true } } });
});
afterEach(() => {
  wrapper?.unmount();
  vi.restoreAllMocks();
  vi.unstubAllGlobals();
});

it('タイトルだけなら下書きに保存でき、保存後は次の作成に前の内容を持ち越さない', async () => {
  await title().setValue('  ');
  await button('一時保存').trigger('click');
  expect(post).not.toHaveBeenCalled();
  expect(toast).toHaveBeenCalledWith(expect.objectContaining({ severity: 'error' }));
  await title().setValue('調整中');
  expect(button('送信').element.disabled).toBe(true);
  post.mockResolvedValue({ questionnaire_id: 42 });
  await button('一時保存').trigger('click');
  await flushPromises();
  expect(post).toHaveBeenCalledWith(
    expect.objectContaining({
      title: '調整中',
      is_published: false,
      questions: [],
      admin: { users: ['alice'], groups: [] },
    }),
    expect.any(String),
  );
  expect(navigate).toHaveBeenCalledWith({ path: '/questionnaires/42/edit' });
  expect(title().element.value).toBe('');
  expect(button('リセット').element.disabled).toBe(true);
});

it('公開に失敗しても質問を残し、再試行の成功時にだけ入力をリセットする', async () => {
  vi.spyOn(console, 'error').mockImplementation(() => {});
  await title().setValue('参加登録');
  await button('1行テキスト').trigger('click');
  const question = wrapper.get<HTMLInputElement>('input[placeholder="質問 (必須)"]');
  await question.setValue('氏名');
  const attempt = Promise.withResolvers<never>();
  post.mockReturnValueOnce(attempt.promise).mockResolvedValueOnce({ questionnaire_id: 43 });
  await button('送信').trigger('click');
  expect(button('一時保存').element.disabled).toBe(true);
  expect(button('リセット').element.disabled).toBe(true);
  attempt.reject(new Error('offline'));
  await flushPromises();
  expect(navigate).not.toHaveBeenCalled();
  expect(question.element.value).toBe('氏名');
  expect(title().element.value).toBe('参加登録');
  await button('送信').trigger('click');
  await flushPromises();
  expect(post).toHaveBeenCalledTimes(2);
  expect(post).toHaveBeenLastCalledWith(
    expect.objectContaining({
      is_published: true,
      questions: [expect.objectContaining({ title: '氏名', question_type: 'Text' })],
    }),
    expect.any(String),
  );
  const [[, firstKey], [, retryKey]] = post.mock.calls;
  expect(retryKey).toBe(firstKey);
  expect(navigate).toHaveBeenCalledWith({ path: '/questionnaires/43' });
  expect(title().element.value).toBe('');
});

it('同じ内容の再送は同じ Idempotency-Key で送り、内容を変えた送信と作成成功後の次の作成には新しいキーを使う', async () => {
  vi.spyOn(console, 'error').mockImplementation(() => {});
  post
    .mockRejectedValueOnce(new Error('500'))
    .mockRejectedValueOnce(new Error('500'))
    .mockRejectedValueOnce(new Error('500'))
    .mockResolvedValueOnce({ questionnaire_id: 44 })
    .mockResolvedValueOnce({ questionnaire_id: 45 });
  const save = async (value: string) => {
    await title().setValue(value);
    await button('一時保存').trigger('click');
    await flushPromises();
    return post.mock.lastCall?.[1];
  };

  const first = await save('説明会');
  const retried = await save('説明会');
  const edited = await save('説明会 (訂正)');
  const editedRetried = await save('説明会 (訂正)');
  const nextQuestionnaire = await save('説明会 (訂正)');

  expect(first).toMatch(/^[A-Za-z0-9_-]{1,64}$/);
  expect(retried).toBe(first);
  expect(edited).not.toBe(first);
  expect(editedRetried).toBe(edited);
  expect(nextQuestionnaire).not.toBe(edited);
  expect(navigate).toHaveBeenCalledTimes(2);
});

it('リセットを取り消した場合は編集中の内容を残す', async () => {
  vi.stubGlobal('confirm', vi.fn().mockReturnValueOnce(false).mockReturnValueOnce(true));
  await title().setValue('作成中');
  await button('リセット').trigger('click');
  expect(title().element.value).toBe('作成中');
  await button('リセット').trigger('click');
  expect(title().element.value).toBe('');
  expect(post).not.toHaveBeenCalled();
});
