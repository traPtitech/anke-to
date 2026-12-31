// @vitest-environment nuxt
import { mockNuxtImport, mountSuspended } from '@nuxt/test-utils/runtime';
import { flushPromises, type VueWrapper } from '@vue/test-utils';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import { sampleQuestionnaire, sampleResponse } from '~/test/fixtures';
import DetailPage from './index.vue';

const { params } = vi.hoisted(() => ({ params: { questionnaireId: '10' } }));
mockNuxtImport('useRoute', () => () => ({ params, query: {}, path: '/', fullPath: '/' }));

const meResponse = { traq_id: '1', name: 'alice' };
const markdownRenderer = {
  isReadyFor: () => false,
  initialize: async () => undefined,
  render: (content: string) => ({ html: content, messageIds: [], fileIds: [] }),
};

let wrapper: VueWrapper | undefined;
let meMode: 'success' | 'fail' | Promise<Response> = 'success';
let meRequests = 0;
const fetchStub = vi.fn(async (request: Request) => {
  const { pathname } = new URL(request.url);
  if (pathname === '/api/questionnaires/10') {
    return Response.json(sampleQuestionnaire({ title: '合宿調査', admins: ['alice'] }));
  }
  if (pathname === '/api/questionnaires/10/responses') return Response.json([sampleResponse()]);
  if (pathname === '/api/traq/users') return Response.json([]);
  if (pathname === '/api/traq/users/me') {
    meRequests++;
    if (meMode === 'fail') return Response.json({}, { status: 500 });
    if (typeof meMode === 'object') return meMode;
    return Response.json(meResponse);
  }
  return Response.json(meResponse);
});

const mount = async () => {
  wrapper = await mountSuspended(DetailPage, {
    global: { stubs: { Icon: true }, provide: { markdownRenderer } },
  });
  await flushPromises();
};

beforeEach(() => {
  meMode = 'success';
  meRequests = 0;
  fetchStub.mockClear();
  vi.stubGlobal('fetch', fetchStub);
});
afterEach(() => {
  wrapper?.unmount();
  wrapper = undefined;
  clearNuxtData();
  vi.unstubAllGlobals();
});

it('現在の利用者を取得し終えるまで詳細を描画せず、管理者情報を最初から揃って表示する', async () => {
  const me = Promise.withResolvers<Response>();
  meMode = me.promise;

  await mount();

  expect(wrapper!.text()).toContain('アンケートを読み込み中...');
  expect(wrapper!.find('.questionnaire-actions-container').exists()).toBe(false);
  expect(wrapper!.text()).not.toContain('編集する');
  expect(meRequests).toBe(1);

  me.resolve(Response.json(meResponse));
  await flushPromises();

  expect(wrapper!.text()).toContain('合宿調査');
  expect(wrapper!.find('.questionnaire-actions-container').exists()).toBe(true);
  expect(wrapper!.find('.admin-actions-container').exists()).toBe(true);
  expect(wrapper!.text()).toContain('編集する');
  expect(meRequests).toBe(1);
});

it('現在の利用者の取得に失敗しても読み込み中のままにせず、再試行で表示できる', async () => {
  meMode = 'fail';
  await mount();

  expect(wrapper!.text()).not.toContain('アンケートを読み込み中...');
  expect(wrapper!.text()).toContain('アンケート詳細の取得に失敗しました');

  meMode = 'success';
  const retry = wrapper!.findAll('button').find((button) => button.text().includes('再読み込み'));
  if (!retry) throw new Error('再読み込みボタンがありません');
  await retry.trigger('click');
  await flushPromises();

  expect(wrapper!.text()).toContain('合宿調査');
  expect(wrapper!.text()).toContain('編集する');
});
