// @vitest-environment nuxt

import { mountSuspended } from '@nuxt/test-utils/runtime';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { defineComponent, h, nextTick } from 'vue';
import EditResponseForm from '~/components/response-form/edit-response-form.vue';
import type { GatewayQuestionnaire } from '~/models/questionnaire';
import type { GatewayResponse } from '~/models/response';
import {
  EXPLORER_TAB_COUNTS_KEY,
  closeQuestionnaire,
  deleteQuestionnaireById,
  deleteResponse,
  explorerQuestionnairesKey,
  invalidateQuestionnaireListCaches,
  patchResponse,
  postNewResponse,
  questionnaireDetailKey,
  questionnaireListKey,
  questionnaireRemindStatusKey,
  questionnaireResponsesKey,
  responseDetailKey,
  useGetQuestionnaire,
  useGetResponseWithQuestionnaire,
} from './client';

const sampleQuestionnaire = (override: Partial<GatewayQuestionnaire> = {}): GatewayQuestionnaire => ({
  questionnaire_id: 10,
  title: 'テストアンケート',
  description: '',
  response_due_date_time: new Date(Date.now() + 86_400_000).toISOString(),
  response_viewable_by: 'anyone',
  is_published: true,
  is_anonymous: false,
  is_duplicate_answer_allowed: false,
  created_at: '2026-01-01T00:00:00Z',
  modified_at: '2026-01-01T00:00:00Z',
  admins: ['alice'],
  admin: { users: ['alice'], groups: [] },
  target: { users: [], groups: [] },
  targets: [],
  respondents: [],
  questions: [
    {
      question_id: 1,
      title: '設問1',
      description: '',
      is_required: false,
      question_type: 'Text',
      created_at: '2026-01-01T00:00:00Z',
    },
  ],
  ...override,
});

const sampleResponse = (override: Partial<GatewayResponse> = {}): GatewayResponse => ({
  response_id: 99,
  questionnaire_id: 10,
  respondent: 'alice',
  is_draft: true,
  is_anonymous: false,
  submitted_at: '2026-01-01T00:00:00Z',
  modified_at: '2026-01-01T00:00:00Z',
  body: [{ question_id: 1, question_type: 'Text', answer: '下書き本文' }],
  ...override,
});

const originalFetch = globalThis.fetch;

afterEach(() => {
  globalThis.fetch = originalFetch;
  clearNuxtData();
});

describe('API クライアントのキャッシュキー統合とライフサイクル', () => {
  it('Explorer 系の unmounted キャッシュはクリアされ、一覧・件数ともに古いデータが残らない', async () => {
    const nuxtApp = useNuxtApp();
    const explorerKey = explorerQuestionnairesKey({ page: 1 });
    const legacyListKey = questionnaireListKey({ page: 1 });
    const unrelatedKey = '/unrelated/key';

    nuxtApp.payload.data[explorerKey] = { questionnaires: [], page_max: 1, total_records: 0 };
    nuxtApp.payload.data[EXPLORER_TAB_COUNTS_KEY] = { unanswered: 1, all: 1, answered: 0, administered: 0, draft: 0 };
    nuxtApp.payload.data[legacyListKey] = { questionnaires: [], page_max: 1, total_records: 0 };
    nuxtApp.payload.data[unrelatedKey] = 'keep';

    await invalidateQuestionnaireListCaches();

    expect(nuxtApp.payload.data[explorerKey]).toBeUndefined();
    expect(nuxtApp.payload.data[EXPLORER_TAB_COUNTS_KEY]).toBeUndefined();
    expect(nuxtApp.payload.data[legacyListKey]).toBeUndefined();
    expect(nuxtApp.payload.data[unrelatedKey]).toBe('keep');
  });

  it('購読中のアクティブキャッシュは消去されず再取得される', async () => {
    let fetchCount = 0;
    const explorerKey = explorerQuestionnairesKey({ page: 2 });

    const Host = defineComponent({
      setup() {
        const { data } = useAsyncData(explorerKey, async () => {
          fetchCount += 1;
          return { page: 2, count: fetchCount };
        });
        return () => h('div', String(data.value?.count ?? ''));
      },
    });

    const wrapper = await mountSuspended(Host);
    expect(fetchCount).toBe(1);
    expect(wrapper.text()).toBe('1');

    await invalidateQuestionnaireListCaches();
    await nextTick();
    expect(fetchCount).toBe(2);
    expect(wrapper.text()).toBe('2');

    wrapper.unmount();
    await invalidateQuestionnaireListCaches();
    expect(useNuxtApp().payload.data[explorerKey]).toBeUndefined();
  });

  it('回答の送信・更新・削除・締切・アンケート削除が関連キーを一貫して更新・破棄する', async () => {
    const questionnaire = sampleQuestionnaire();
    const response = sampleResponse();
    globalThis.fetch = vi.fn(async (input: RequestInfo | URL) => {
      const url = typeof input === 'string' ? input : input instanceof URL ? input.toString() : input.url;
      if (url.includes('/responses') && !url.includes('/questionnaires/')) {
        return new Response(JSON.stringify(response), {
          status: 200,
          headers: { 'Content-Type': 'application/json' },
        });
      }
      if (url.includes('/questionnaires/10/responses')) {
        return new Response(JSON.stringify([response]), {
          status: 201,
          headers: { 'Content-Type': 'application/json' },
        });
      }
      return new Response(JSON.stringify(questionnaire), {
        status: 200,
        headers: { 'Content-Type': 'application/json' },
      });
    });

    const nuxtApp = useNuxtApp();
    const explorerKey = explorerQuestionnairesKey({ page: 1 });
    const detailKey = questionnaireDetailKey(10);
    const responsesKey = questionnaireResponsesKey(10, { onlyMyResponse: true });
    const respKey = responseDetailKey(99);
    const remindKey = questionnaireRemindStatusKey(10);

    const seedAll = () => {
      nuxtApp.payload.data[explorerKey] = { cached: true };
      nuxtApp.payload.data[EXPLORER_TAB_COUNTS_KEY] = { cached: true };
      nuxtApp.payload.data[detailKey] = { cached: true };
      nuxtApp.payload.data[responsesKey] = [{ cached: true }];
      nuxtApp.payload.data[respKey] = { cached: true };
      nuxtApp.payload.data[remindKey] = { is_remind_enabled: true };
    };

    seedAll();
    await postNewResponse(10, { is_draft: false, body: [] });
    expect(nuxtApp.payload.data[explorerKey]).toBeUndefined();
    expect(nuxtApp.payload.data[EXPLORER_TAB_COUNTS_KEY]).toBeUndefined();
    expect(nuxtApp.payload.data[detailKey]).toBeUndefined();
    expect(nuxtApp.payload.data[responsesKey]).toBeUndefined();

    seedAll();
    await patchResponse(99, { is_draft: false, body: [] }, 10);
    expect(nuxtApp.payload.data[respKey]).toBeUndefined();
    expect(nuxtApp.payload.data[detailKey]).toBeUndefined();
    expect(nuxtApp.payload.data[explorerKey]).toBeUndefined();

    seedAll();
    await deleteResponse(99, 10);
    expect(nuxtApp.payload.data[respKey]).toBeUndefined();
    expect(nuxtApp.payload.data[detailKey]).toBeUndefined();
    expect(nuxtApp.payload.data[responsesKey]).toBeUndefined();
    expect(nuxtApp.payload.data[EXPLORER_TAB_COUNTS_KEY]).toBeUndefined();

    seedAll();
    await closeQuestionnaire(10);
    expect(nuxtApp.payload.data[detailKey]).toBeUndefined();
    expect(nuxtApp.payload.data[explorerKey]).toBeUndefined();

    seedAll();
    await deleteQuestionnaireById(10);
    expect(nuxtApp.payload.data[detailKey]).toBeUndefined();
    expect(nuxtApp.payload.data[remindKey]).toBeUndefined();
    expect(nuxtApp.payload.data[responsesKey]).toBeUndefined();
    expect(nuxtApp.payload.data[explorerKey]).toBeUndefined();
  });

  it('useGetResponseWithQuestionnaire は questionnaireDetailKey を共有し、詳細キャッシュを分裂させない', async () => {
    const questionnaire = sampleQuestionnaire();
    const response = sampleResponse();

    globalThis.fetch = vi.fn(async (input: RequestInfo | URL) => {
      const url = typeof input === 'string' ? input : input instanceof URL ? input.toString() : input.url;
      if (url.endsWith('/responses/99')) {
        return new Response(JSON.stringify(response), {
          status: 200,
          headers: { 'Content-Type': 'application/json' },
        });
      }
      if (url.endsWith('/questionnaires/10')) {
        return new Response(JSON.stringify(questionnaire), {
          status: 200,
          headers: { 'Content-Type': 'application/json' },
        });
      }
      return new Response('{}', { status: 404 });
    });

    let loadedTitle: string | undefined;
    const Host = defineComponent({
      setup() {
        const state = useGetResponseWithQuestionnaire(99);
        return () => {
          loadedTitle = state.questionnaire.value?.title;
          return h('div', loadedTitle ?? '');
        };
      },
    });

    await mountSuspended(Host);
    for (let i = 0; i < 10 && loadedTitle === undefined; i++) {
      await Promise.resolve();
      await nextTick();
    }

    const nuxtApp = useNuxtApp();
    expect(loadedTitle).toBe('テストアンケート');
    expect(nuxtApp.payload.data[questionnaireDetailKey(10)]).toBeDefined();
    expect(Object.keys(nuxtApp.payload.data).some((k) => k.startsWith('/responses/99/questionnaire/10'))).toBe(false);
  });

  it('回答詳細からアンケート詳細へ遷移して回答データが破棄されても、共有された詳細キャッシュは再取得できる', async () => {
    let questionnaireFetchCount = 0;
    globalThis.fetch = vi.fn(async (input: RequestInfo | URL) => {
      const url = typeof input === 'string' ? input : input instanceof URL ? input.toString() : input.url;
      if (url.endsWith('/responses/77')) {
        return new Response(JSON.stringify(sampleResponse({ response_id: 77, questionnaire_id: 11 })), {
          status: 200,
          headers: { 'Content-Type': 'application/json' },
        });
      }
      if (url.endsWith('/questionnaires/11')) {
        questionnaireFetchCount += 1;
        return new Response(JSON.stringify(sampleQuestionnaire({ questionnaire_id: 11, title: `取得${questionnaireFetchCount}回目` })), {
          status: 200,
          headers: { 'Content-Type': 'application/json' },
        });
      }
      return new Response('{}', { status: 404 });
    });

    const flush = async () => {
      for (let i = 0; i < 10; i++) {
        await Promise.resolve();
        await nextTick();
      }
    };

    const ResponsePage = defineComponent({
      setup() {
        const state = useGetResponseWithQuestionnaire(77);
        return () => h('div', state.questionnaire.value?.title ?? '');
      },
    });
    const QuestionnairePage = defineComponent({
      setup() {
        const { data } = useGetQuestionnaire(11);
        return () => h('div', data.value?.title ?? '');
      },
    });

    const responsePage = await mountSuspended(ResponsePage);
    await flush();
    expect(questionnaireFetchCount).toBe(1);

    const questionnairePage = await mountSuspended(QuestionnairePage);
    responsePage.unmount();
    clearNuxtData(responseDetailKey(77));
    await flush();

    await refreshNuxtData(questionnaireDetailKey(11));
    await flush();
    expect(questionnaireFetchCount).toBe(2);
    expect(questionnairePage.text()).toBe('取得2回目');
    questionnairePage.unmount();
  });

  it('期限切れ・非公開アンケートの編集画面では下書きの一時保存ボタンを無効化する', async () => {
    const response = sampleResponse();

    const activeWrapper = await mountSuspended(EditResponseForm, {
      props: { questionnaire: sampleQuestionnaire(), response },
      global: { stubs: { Icon: true, MarkdownBlock: true } },
    });
    const activeSaveBtn = activeWrapper.findAll('button').find((b) => b.text().includes('一時保存'));
    expect(activeSaveBtn).toBeDefined();
    expect(activeSaveBtn?.attributes('disabled')).toBeUndefined();

    const expiredWrapper = await mountSuspended(EditResponseForm, {
      props: {
        questionnaire: sampleQuestionnaire({
          response_due_date_time: new Date(Date.now() - 86_400_000).toISOString(),
        }),
        response,
      },
      global: { stubs: { Icon: true, MarkdownBlock: true } },
    });
    const expiredSaveBtn = expiredWrapper.findAll('button').find((b) => b.text().includes('一時保存'));
    expect(expiredSaveBtn).toBeDefined();
    expect(expiredSaveBtn?.attributes('disabled')).toBeDefined();

    const unpublishedWrapper = await mountSuspended(EditResponseForm, {
      props: {
        questionnaire: sampleQuestionnaire({ is_published: false }),
        response,
      },
      global: { stubs: { Icon: true, MarkdownBlock: true } },
    });
    const unpublishedSaveBtn = unpublishedWrapper.findAll('button').find((b) => b.text().includes('一時保存'));
    expect(unpublishedSaveBtn).toBeDefined();
    expect(unpublishedSaveBtn?.attributes('disabled')).toBeDefined();
  });
});
