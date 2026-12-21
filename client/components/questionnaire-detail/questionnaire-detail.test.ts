// @vitest-environment nuxt
import { mockNuxtImport, mountSuspended } from '@nuxt/test-utils/runtime';
import type { DOMWrapper } from '@vue/test-utils';
import { enableAutoUnmount, flushPromises } from '@vue/test-utils';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import { ref } from 'vue';
import { useStoreNewQuestionnaireForm } from '~/components/questionnaire-form/store';
import { sampleQuestionnaire, sampleResponse } from '~/test/fixtures';
import QuestionnaireDetail from './questionnaire-detail.vue';

const api = vi.hoisted(() => ({
  toast: vi.fn(),
  navigate: vi.fn(),
  remind: vi.fn(),
  remove: vi.fn(),
  close: vi.fn(),
}));
const me = ref({ name: 'alice' });
const remindStatus = ref({ is_remind_enabled: false });

mockNuxtImport('navigateTo', () => api.navigate);
vi.mock('~/composables/use-toast', () => ({ useToast: () => ({ add: api.toast }) }));
vi.mock('~/composables/type-fetch/anke-to/client', async (importOriginal) => ({
  ...(await importOriginal<typeof import('~/composables/type-fetch/anke-to/client')>()),
  useMe: () => ({ data: me }),
  useUsers: () => ({ data: ref([]) }),
  useGroups: () => ({ data: ref([]) }),
  useGetMyRemindStatus: () => ({ data: remindStatus }),
  patchMyRemindStatus: api.remind,
  deleteQuestionnaireById: api.remove,
  closeQuestionnaire: api.close,
}));

enableAutoUnmount(afterEach);
beforeEach(() => {
  vi.resetAllMocks();
  me.value = { name: 'alice' };
  remindStatus.value = { is_remind_enabled: false };
  vi.stubGlobal(
    'confirm',
    vi.fn(() => true),
  );
  vi.spyOn(console, 'error').mockImplementation(() => {});
});
afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

const mountDetail = (override: Parameters<typeof sampleQuestionnaire>[0] = {}) =>
  mountSuspended(QuestionnaireDetail, {
    props: { detail: sampleQuestionnaire(override), myResponses: [sampleResponse()] },
    global: { stubs: { Icon: true, QuestionnaireRespondentsContainer: true, MarkdownBlock: true } },
  });
type View = Awaited<ReturnType<typeof mountDetail>>;

const button = (view: View, label: string) => {
  const found = view.findAll('button').find((b) => b.attributes('aria-label') === label || b.text() === label);
  if (!found) throw new Error(`button not found: ${label}`);
  return found as DOMWrapper<HTMLButtonElement>;
};
const lastToast = () => api.toast.mock.lastCall?.[0];

it('題名・設定・管理者を表示し、管理者でない利用者には管理操作を出さない', async () => {
  me.value = { name: 'bob' };
  const view = await mountDetail({
    title: '合宿の出欠',
    response_due_date_time: undefined,
    response_viewable_by: 'admins',
    is_anonymous: true,
    is_duplicate_answer_allowed: true,
  });
  expect(view.get('h1').text()).toBe('合宿の出欠');
  const sidebar = view.get('.detail-sidebar').text();
  for (const text of ['期限なし', '匿名', '複数回答', '@alice', '管理者', '2026/01/01'])
    expect(sidebar).toContain(text);
  expect(view.find('.admin-actions-container').exists()).toBe(false);
});

it('管理者には管理操作を出し、記名・単一回答と期限を表示する', async () => {
  const view = await mountDetail({ response_due_date_time: '2099-03-04T05:06:00Z' });
  expect(view.find('.admin-actions-container').exists()).toBe(true);
  const sidebar = view.get('.detail-sidebar').text();
  for (const text of ['記名', '単一回答', '2099/03/04']) expect(sidebar).toContain(text);
});

it('削除は確認して初めて実行し、成功したら一覧に移動する', async () => {
  vi.mocked(confirm).mockReturnValueOnce(false);
  const view = await mountDetail();
  await button(view, '削除する').trigger('click');
  expect(api.remove).not.toHaveBeenCalled();

  await button(view, '削除する').trigger('click');
  await flushPromises();
  expect(api.remove).toHaveBeenCalledExactlyOnceWith(10);
  expect(api.navigate).toHaveBeenCalledExactlyOnceWith('/explorer');
  expect(lastToast()).toMatchObject({ severity: 'success' });
});

it('削除に失敗したら画面に留まって失敗を知らせる', async () => {
  api.remove.mockRejectedValue(new Error('500'));
  const view = await mountDetail();
  await button(view, '削除する').trigger('click');
  await flushPromises();
  expect(api.navigate).not.toHaveBeenCalled();
  expect(lastToast()).toMatchObject({ severity: 'error', summary: 'アンケートの削除に失敗しました。' });
});

it('締め切り中は二重送信を防ぎ、失敗したら再試行できる', async () => {
  const request = Promise.withResolvers<undefined>();
  api.close.mockReturnValue(request.promise);
  const view = await mountDetail();
  const close = button(view, '締め切る');
  await close.trigger('click');
  expect(close.element.disabled).toBe(true);
  expect(close.attributes('aria-busy')).toBe('true');
  request.reject(new Error('500'));
  await flushPromises();
  expect(close.element.disabled).toBe(false);
  expect(api.close).toHaveBeenCalledExactlyOnceWith(10);
  expect(lastToast()).toMatchObject({ severity: 'error' });
});

it.each([
  { enabled: false, next: true, summary: 'このアンケートのリマインドを受け取る設定にしました' },
  { enabled: true, next: false, summary: 'このアンケートのリマインドを受け取らない設定にしました' },
])('リマインドを$nextに切り替え、結果を通知する', async ({ enabled, next, summary }) => {
  remindStatus.value = { is_remind_enabled: enabled };
  const view = await mountDetail();
  await view.get('input[role="switch"]').trigger('change');
  await flushPromises();
  expect(api.remind).toHaveBeenCalledExactlyOnceWith(10, { is_remind_enabled: next });
  expect(lastToast()).toMatchObject({ severity: 'success', summary });
});

it('リマインドを素早く続けて切り替えても、押した順に送って最後の状態にそろえる', async () => {
  remindStatus.value = { is_remind_enabled: false };
  const view = await mountDetail();
  const toggle = view.get<HTMLInputElement>('input[role="switch"]');
  await toggle.trigger('change');
  // 送信の完了を待たずにもう一度押す
  expect(toggle.element.checked).toBe(true);
  await toggle.trigger('change');
  expect(toggle.element.checked).toBe(false);
  await flushPromises();
  expect(api.remind.mock.calls).toEqual([
    [10, { is_remind_enabled: true }],
    [10, { is_remind_enabled: false }],
  ]);
});

it('リマインドの更新に失敗したら知らせる', async () => {
  api.remind.mockRejectedValue(new Error('500'));
  const view = await mountDetail();
  await view.get('input[role="switch"]').trigger('change');
  await flushPromises();
  expect(lastToast()).toMatchObject({ severity: 'error', summary: '回答設定の更新に失敗しました' });
});

it('複製は自分だけを管理者にした未公開の下書きを作って作成画面に移る', async () => {
  me.value = { name: 'bob' };
  const view = await mountDetail({
    title: '複製元',
    questions: [
      {
        question_id: 1,
        title: '好きな色',
        description: '',
        is_required: true,
        question_type: 'SingleChoice',
        created_at: '2026-01-01T00:00:00Z',
        options: ['赤', '青'],
      },
    ],
  });
  await button(view, 'コピーして新しいアンケートを作る').trigger('click');
  await flushPromises();
  expect(api.navigate).toHaveBeenCalledExactlyOnceWith('/questionnaires/new');
  const { state } = useStoreNewQuestionnaireForm();
  expect(state).toMatchObject({ title: '複製元', is_published: false, admin: { users: ['bob'], groups: [] } });
  expect(state.questions[0]).toMatchObject({ title: '好きな色', options: ['赤', '青'] });
  expect(state.questions[0].question_id).not.toBe(1);
  expect(lastToast()).toMatchObject({ summary: 'アンケートを複製しました。' });
});

it.each([
  { is_published: true, disabled: undefined },
  { is_published: false, disabled: 'true' },
])(
  '結果を見るは一覧のメニューと同じく、未公開のうちは選べない (公開: $is_published)',
  async ({ is_published, disabled }) => {
    const view = await mountDetail({ is_published, response_viewable_by: 'anyone' });
    const link = view.findAll('a').find((a) => a.text().includes('結果を見る'));
    expect(link?.attributes('aria-disabled')).toBe(disabled);
  },
);
