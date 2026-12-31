// @vitest-environment nuxt
import { mockNuxtImport, mountSuspended } from '@nuxt/test-utils/runtime';
import { flushPromises, type VueWrapper } from '@vue/test-utils';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import { sampleQuestionnaire, sampleResponse } from '~/test/fixtures';
import EditPage from './edit.vue';
import ViewPage from './index.vue';

const { params } = vi.hoisted(() => ({ params: { responseId: '1' } }));
mockNuxtImport('useRoute', () => () => ({ params, query: {}, path: '/', fullPath: '/' }));

const markdownRenderer = {
  isReadyFor: () => false,
  initialize: async () => undefined,
  render: (content: string) => ({ html: content, messageIds: [], fileIds: [] }),
};

// 回答 1 は自分の回答、回答 2 は他人 (匿名なら回答者が返らない) の回答
const responses = new Map([
  [
    1,
    sampleResponse({
      response_id: 1,
      is_draft: false,
      body: [{ question_id: 1, question_type: 'Text', answer: '自分の回答' }],
    }),
  ],
  [
    2,
    sampleResponse({
      response_id: 2,
      respondent: undefined,
      is_anonymous: true,
      is_draft: false,
      body: [{ question_id: 1, question_type: 'Text', answer: '他人の回答' }],
    }),
  ],
]);

let wrapper: VueWrapper;
const fetchStub = vi.fn(async (request: Request) => {
  const { pathname, searchParams } = new URL(request.url);
  if (pathname === '/api/questionnaires/10') return Response.json(sampleQuestionnaire());
  if (pathname === '/api/questionnaires/10/responses') {
    expect(searchParams.get('onlyMyResponse')).toBe('true');
    return Response.json([responses.get(1)]);
  }
  const match = /^\/api\/responses\/(\d+)$/.exec(pathname);
  if (match) return Response.json(responses.get(Number(match[1])));
  if (pathname === '/api/traq/users') return Response.json([]);
  return Response.json({ traq_id: '1', name: 'alice' });
});

const mount = async (page: typeof ViewPage) => {
  wrapper = await mountSuspended(page, { global: { stubs: { Icon: true }, provide: { markdownRenderer } } });
  await flushPromises();
};

beforeEach(() => {
  vi.stubGlobal('fetch', fetchStub);
});
afterEach(() => {
  wrapper?.unmount();
  clearNuxtData();
  vi.unstubAllGlobals();
});

it('自分の回答にだけ「編集する」を出し、他人や匿名の回答には出さない', async () => {
  params.responseId = '1';
  await mount(ViewPage);
  expect(wrapper.text()).toContain('自分の回答');
  expect(wrapper.text()).toContain('編集する');

  wrapper.unmount();
  clearNuxtData();
  params.responseId = '2';
  await mount(ViewPage);
  expect(wrapper.text()).toContain('他人の回答');
  expect(wrapper.text()).not.toContain('編集する');
});

it('他人の回答の編集画面はフォームを出さず、編集できないと伝える', async () => {
  params.responseId = '2';
  await mount(EditPage);
  expect(wrapper.text()).toContain('この回答は編集できません');
  expect(wrapper.find('form').exists()).toBe(false);
});
