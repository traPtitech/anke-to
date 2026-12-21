// @vitest-environment nuxt
import { mountSuspended } from '@nuxt/test-utils/runtime';
import { flushPromises, type VueWrapper } from '@vue/test-utils';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import { sampleQuestionnaire } from '~/test/fixtures';
import RespondentsContainer from './respondents-container.vue';

const { toast } = vi.hoisted(() => ({ toast: vi.fn() }));
vi.mock('~/composables/use-toast', () => ({ useToast: () => ({ add: toast }) }));

const users = [
  { traq_id: '1', name: 'alice', is_bot: false },
  { traq_id: '2', name: 'bob', is_bot: false },
  { traq_id: '3', name: 'carol', is_bot: false },
  { traq_id: '4', name: 'BOT_remind', is_bot: true },
];
const writeText = vi.fn();
let wrapper: VueWrapper;

const mount = async (override: Parameters<typeof sampleQuestionnaire>[0], responseCount?: number) => {
  wrapper = await mountSuspended(RespondentsContainer, {
    props: { questionnaire: sampleQuestionnaire(override), responseCount },
    global: { stubs: { Icon: true } },
  });
  await flushPromises();
};
const section = (label: string) => {
  const match = wrapper.findAll('.sidebar-people-item').find((item) => item.text().startsWith(label));
  if (!match) throw new Error(label + ' 欄がありません');
  return match;
};

beforeEach(() => {
  toast.mockClear();
  writeText.mockReset().mockResolvedValue(undefined);
  vi.spyOn(navigator.clipboard, 'writeText').mockImplementation(writeText);
  vi.stubGlobal(
    'fetch',
    vi.fn(async (request: Request) =>
      Response.json(new URL(request.url).pathname === '/api/traq/users' ? users : { traq_id: '1', name: 'alice' }),
    ),
  );
});
afterEach(() => {
  wrapper?.unmount();
  clearNuxtData();
  vi.restoreAllMocks();
  vi.unstubAllGlobals();
});

it('回答済みと未回答を分けて表示し、それぞれをメンション形式でコピーできる', async () => {
  await mount({ targets: ['alice', 'bob', 'carol'], respondents: ['bob'] });

  expect(section('回答済み').text()).toContain('回答済み (1)');
  expect(section('回答済み').text()).toContain('@bob');
  expect(section('未回答').text()).toContain('@alice');
  expect(section('未回答').text()).toContain('@carol');
  expect(section('未回答').text()).not.toContain('@bob');

  await section('回答済み').get('button.copy-mentions-trigger').trigger('click');
  await section('未回答').get('button.copy-mentions-trigger').trigger('click');
  await flushPromises();

  expect(writeText.mock.calls).toEqual([['@bob'], ['@alice @carol']]);
  expect(toast.mock.calls.map(([message]) => message.summary)).toEqual([
    '回答者一覧をコピーしました',
    '未回答者一覧をコピーしました',
  ]);
});

it('クリップボードに書けないときは、どちらのコピーも失敗として知らせる', async () => {
  writeText.mockRejectedValue(new Error('denied'));
  await mount({ targets: ['alice', 'bob'], respondents: ['bob'] });

  await section('回答済み').get('button.copy-mentions-trigger').trigger('click');
  await section('未回答').get('button.copy-mentions-trigger').trigger('click');
  await flushPromises();

  expect(toast.mock.calls.map(([message]) => message.severity)).toEqual(['error', 'error']);
});

it('全員宛てはbotを除く全ユーザーに展開して未回答者を数える', async () => {
  await mount({ targets: ['traP'], respondents: ['alice'] });

  await section('未回答').get('button.copy-mentions-trigger').trigger('click');
  await flushPromises();

  expect(writeText).toHaveBeenCalledWith('@bob @carol');
});

it('回答者も未回答の対象者もいなければ、空であることを示してコピーさせない', async () => {
  await mount({ targets: [], respondents: [] });

  for (const label of ['回答済み', '未回答']) {
    expect(section(label).text()).toContain('いません');
    expect(section(label).find('button.copy-mentions-trigger').exists()).toBe(false);
  }
});

it('匿名アンケートは回答数だけを示し、回答者と未回答者を明かさない', async () => {
  await mount({ is_anonymous: true, targets: ['alice', 'bob'], respondents: ['alice'] }, 7);

  expect(section('回答済み').text()).toBe('回答済み (7)');
  expect(wrapper.text()).not.toContain('未回答');
  expect(section('回答済み').text()).not.toContain('@');
  expect(wrapper.find('button.copy-mentions-trigger').exists()).toBe(false);
});
