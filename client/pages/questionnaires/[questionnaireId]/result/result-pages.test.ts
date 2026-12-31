// @vitest-environment nuxt
import { mockNuxtImport, mountSuspended } from '@nuxt/test-utils/runtime';
import { flushPromises, type VueWrapper } from '@vue/test-utils';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import { sampleQuestionnaire, sampleResponse } from '~/test/fixtures';
import ResponsePage from './[responseId].vue';
import ResultPage from './index.vue';

const { params, navigate } = vi.hoisted(() => ({
  params: { questionnaireId: '10', responseId: '1' },
  navigate: vi.fn(),
}));
mockNuxtImport('useRoute', () => () => ({ params, query: {}, path: '/', fullPath: '/' }));
mockNuxtImport('navigateTo', () => navigate);

// 本物の描画器は traQ の一覧などを読み込むため、未初期化 (プレーンテキスト表示) のまま使う
const markdownRenderer = {
  isReadyFor: () => false,
  initialize: async () => undefined,
  render: (content: string) => ({ html: content, messageIds: [], fileIds: [] }),
};

const responses = [
  sampleResponse({
    response_id: 1,
    is_draft: false,
    body: [{ question_id: 1, question_type: 'Text', answer: '一人目の回答' }],
  }),
  sampleResponse({
    response_id: 2,
    respondent: 'bob',
    is_draft: false,
    body: [{ question_id: 1, question_type: 'Text', answer: '二人目の回答' }],
  }),
];

let failing = false;
let wrapper: VueWrapper;
const fetchStub = vi.fn(async (request: Request) => {
  const { pathname } = new URL(request.url);
  if (failing) return Response.json({}, { status: 500 });
  if (pathname === '/api/questionnaires/10') return Response.json(sampleQuestionnaire({ title: '合宿調査' }));
  if (pathname === '/api/questionnaires/10/responses') return Response.json(responses);
  if (pathname === '/api/traq/users') return Response.json([]);
  return Response.json({ traq_id: '1', name: 'alice' });
});

const mount = async (page: typeof ResultPage) => {
  wrapper = await mountSuspended(page, { global: { stubs: { Icon: true }, provide: { markdownRenderer } } });
  await flushPromises();
};
const retry = async () => {
  const button = wrapper.findAll('button').find((b) => b.text().includes('再'));
  if (!button) throw new Error('再試行ボタンがありません');
  await button.trigger('click');
  await flushPromises();
};

beforeEach(() => {
  failing = false;
  params.responseId = '1';
  navigate.mockClear();
  fetchStub.mockClear();
  vi.stubGlobal('fetch', fetchStub);
  vi.spyOn(window, 'scrollTo').mockImplementation(() => {});
});
afterEach(() => {
  wrapper?.unmount();
  clearNuxtData();
  vi.restoreAllMocks();
  vi.unstubAllGlobals();
});

it('結果ページはアンケートと回答の両方を取得して集計を表示する', async () => {
  await mount(ResultPage);

  expect(wrapper.text()).toContain('合宿調査');
  expect(wrapper.text()).toContain('個別の回答を見る (2件)');
  expect(wrapper.text()).toContain('二人目の回答');
});

it('結果の取得に失敗したら集計を出さず、再試行で表示できる', async () => {
  failing = true;
  await mount(ResultPage);
  expect(wrapper.text()).toContain('アンケート結果の取得に失敗しました');
  expect(wrapper.text()).not.toContain('質問ごとの結果');

  failing = false;
  await retry();

  expect(wrapper.text()).not.toContain('取得に失敗しました');
  expect(wrapper.text()).toContain('二人目の回答');
});

it('個別ページはURLの回答だけを表示し、次へで隣の回答のURLへ移る', async () => {
  await mount(ResponsePage);

  expect(wrapper.text()).toContain('一人目の回答');
  expect(wrapper.text()).not.toContain('二人目の回答');
  expect(wrapper.text()).toContain('回答 1 / 2');
  expect(wrapper.text()).not.toContain('編集する');

  await wrapper.get('button[aria-label="次のページ"]').trigger('click');

  expect(navigate).toHaveBeenCalledExactlyOnceWith('/questionnaires/10/result/2');
});

it('末尾の回答を直接開くとページ番号が合い、下側のページャーから前へ戻れる', async () => {
  params.responseId = '2';
  await mount(ResponsePage);
  expect(wrapper.text()).toContain('二人目の回答');
  expect(wrapper.text()).toContain('回答 2 / 2');

  await wrapper.findAll('button[aria-label="前のページ"]')[1]!.trigger('click');

  expect(navigate).toHaveBeenCalledExactlyOnceWith('/questionnaires/10/result/1');
});

it.each(['999', 'abc'])('存在しない回答ID %s は別の回答を見せず、結果画面への導線を出す', async (id) => {
  params.responseId = id;
  await mount(ResponsePage);

  expect(wrapper.text()).toContain('回答が見つかりません');
  expect(wrapper.text()).not.toContain('一人目の回答');
  expect(wrapper.get('a').attributes('href')).toBe('/questionnaires/10/result');
});

it('個別回答の取得失敗は「見つからない」と区別し、再試行で復帰する', async () => {
  failing = true;
  await mount(ResponsePage);
  expect(wrapper.text()).toContain('回答の取得に失敗しました');
  expect(wrapper.text()).not.toContain('回答が見つかりません');

  failing = false;
  await retry();

  expect(wrapper.text()).toContain('一人目の回答');
});

it.each(['0100', '1e0', '+1', '1.0'])('数値として書き方の違う回答 ID (%s) は見つからない扱いにする', async (id) => {
  params.responseId = id;
  await mount(ResponsePage);
  expect(wrapper.text()).toContain('回答が見つかりません');
  expect(wrapper.text()).not.toContain('一人目の回答');
});
