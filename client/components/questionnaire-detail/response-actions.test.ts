// @vitest-environment nuxt
import { mockNuxtImport, mountSuspended } from '@nuxt/test-utils/runtime';
import { flushPromises } from '@vue/test-utils';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import { nextTick, ref } from 'vue';
import { sampleQuestionnaire, sampleResponse } from '~/test/fixtures';
import QuestionnaireActions from './questionnaire-actions.vue';
import MyResponses from './questionnaire-my-responses-container.vue';
import NewResponsePage from '~/pages/questionnaires/[questionnaireId]/responses/new.vue';
import type { GatewayResponse } from '~/models/response';

const { remove, remind, toast } = vi.hoisted(() => ({ remove: vi.fn(), remind: vi.fn(), toast: vi.fn() }));
const detail = ref(sampleQuestionnaire());
const responses = ref<GatewayResponse[]>([]);
mockNuxtImport('useRouteQuestionnaireId', () => () => 10);
vi.mock('~/composables/use-toast', () => ({ useToast: () => ({ add: toast }) }));
vi.mock('~/composables/type-fetch/anke-to/client', () => ({
  useGetQuestionnaire: () => ({ data: detail, error: ref() }),
  useGetQuestionnaireResponses: () => ({ data: responses, error: ref() }),
  useMe: () => ({ data: ref({ name: 'bob' }) }),
  useGetMyRemindStatus: () => ({ data: ref({ is_remind_enabled: false }) }),
  deleteResponse: remove,
  patchMyRemindStatus: remind,
}));

const global = { stubs: { Icon: true, MarkdownBlock: true, UserChip: true } };
beforeEach(() => {
  vi.clearAllMocks();
  detail.value = sampleQuestionnaire({ response_viewable_by: 'respondents' });
  responses.value = [
    sampleResponse({ response_id: 1, modified_at: '2026-01-02T12:00:00Z' }),
    sampleResponse({ response_id: 2, modified_at: '2026-01-03T12:00:00Z' }),
    sampleResponse({ response_id: 3, modified_at: '2026-01-01T12:00:00Z' }),
  ];
});
afterEach(() => {
  vi.useRealTimers();
  vi.unstubAllGlobals();
});

it('重複回答不可なら詳細と新規回答の両方が更新日時の最も新しい下書きに案内する', async () => {
  const actions = await mountSuspended(QuestionnaireActions, {
    props: { detail: detail.value, myResponses: responses.value },
    global,
  });
  const page = await mountSuspended(NewResponsePage, { global });
  for (const view of [actions, page]) {
    expect(view.get('a[href="/responses/2/edit"]').text()).toContain('下書きの続きを書く');
  }
  expect(page.find('input[placeholder="回答を入力"]').exists()).toBe(false);
  expect(actions.get('a[href="/questionnaires/10/result"]').attributes('aria-disabled')).toBe('true');
  responses.value.push(sampleResponse({ response_id: 4, is_draft: false }));
  await nextTick();
  expect(page.text()).toContain('すでに回答済み');
  expect(page.find('a[href="/responses/2/edit"]').exists()).toBe(false);
  expect(actions.get('a[href="/questionnaires/10/result"]').attributes('aria-disabled')).toBeUndefined();
  page.unmount();
  actions.unmount();
});

it('重複回答を許可している場合は既存の下書きがあっても新規入力欄を表示する', async () => {
  detail.value = sampleQuestionnaire({ is_duplicate_answer_allowed: true });
  const page = await mountSuspended(NewResponsePage, { global });
  expect(page.get<HTMLInputElement>('input[placeholder="回答を入力"]').element.value).toBe('');
  page.unmount();
});

it('締切後は下書きへの導線とリマインド変更、回答の編集と削除を同時に閉じる', async () => {
  vi.useFakeTimers({ toFake: ['Date', 'setTimeout', 'clearTimeout'] });
  detail.value = sampleQuestionnaire({ response_due_date_time: new Date(Date.now() + 1000).toISOString() });
  const actions = await mountSuspended(QuestionnaireActions, {
    props: { detail: detail.value, myResponses: responses.value },
    global,
  });
  const list = await mountSuspended(MyResponses, {
    props: { detail: detail.value, responses: responses.value },
    global,
  });
  expect(list.findAll('button[aria-label="削除する"]')).toHaveLength(3);
  expect(actions.text()).toContain('下書きの続きを書く');
  vi.advanceTimersByTime(1001);
  await nextTick();
  expect(list.find('button[aria-label="削除する"]').exists()).toBe(false);
  expect(list.find('a[aria-label="編集する"]').exists()).toBe(false);
  expect(actions.text()).not.toContain('下書きの続きを書く');
  expect(actions.get<HTMLInputElement>('input').element.disabled).toBe(true);
  list.unmount();
  actions.unmount();
});

it('削除確認が終わるまでに締切を過ぎたら削除リクエストを送らない', async () => {
  vi.useFakeTimers({ toFake: ['Date'] });
  detail.value = sampleQuestionnaire({ response_due_date_time: new Date(Date.now() + 1000).toISOString() });
  vi.stubGlobal('confirm', () => {
    vi.setSystemTime(Date.now() + 2000);
    return true;
  });
  const list = await mountSuspended(MyResponses, {
    props: { detail: detail.value, responses: responses.value },
    global,
  });
  await list.get('button[aria-label="削除する"]').trigger('click');
  expect(remove).not.toHaveBeenCalled();
  list.unmount();
});

it('削除に失敗したら画面に留まり、トーストで失敗を知らせる', async () => {
  vi.stubGlobal(
    'confirm',
    vi.fn(() => true),
  );
  remove.mockRejectedValue(new Error('500'));
  const list = await mountSuspended(MyResponses, {
    props: { detail: detail.value, responses: responses.value },
    global,
  });
  await list.get('button[aria-label="削除する"]').trigger('click');
  await flushPromises();
  expect(toast).toHaveBeenCalledWith({
    summary: '回答の削除に失敗しました',
    severity: 'error',
    life: 3000,
  });
  expect(list.findAll('.response-item')).toHaveLength(3);
  list.unmount();
});

it('削除を取り消せる。確定後は完了まで別の回答も重ねて削除できない', async () => {
  vi.stubGlobal('confirm', vi.fn().mockReturnValueOnce(false).mockReturnValue(true));
  const request = Promise.withResolvers<undefined>();
  remove.mockReturnValue(request.promise);
  const list = await mountSuspended(MyResponses, {
    props: { detail: detail.value, responses: responses.value },
    global,
  });
  const buttons = list.findAll<HTMLButtonElement>('button[aria-label="削除する"]');
  await buttons[0].trigger('click');
  expect(remove).not.toHaveBeenCalled();
  await buttons[1].trigger('click');
  expect(remove).toHaveBeenCalledWith(2, 10);
  expect(buttons[0].element.disabled).toBe(true);
  request.resolve(undefined);
  await flushPromises();
  expect(buttons[0].element.disabled).toBe(false);
  list.unmount();
});
