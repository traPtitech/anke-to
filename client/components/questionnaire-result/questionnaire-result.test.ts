// @vitest-environment nuxt
import { mountSuspended } from '@nuxt/test-utils/runtime';
import { DOMWrapper, flushPromises, type VueWrapper } from '@vue/test-utils';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import { sampleQuestionnaire, sampleResponse } from '~/test/fixtures';
import QuestionnaireResult from './questionnaire-result.vue';

const { toast } = vi.hoisted(() => ({ toast: vi.fn() }));
vi.mock('~/composables/use-toast', () => ({ useToast: () => ({ add: toast }) }));

const base = { description: '', is_required: false, created_at: '2026-01-01T00:00:00Z' };
const scale = { min_value: 1, max_value: 5, min_label: '低', max_label: '高' };
const questionnaire = sampleQuestionnaire({
  title: '合宿調査',
  questions: [
    { ...base, question_id: 1, question_type: 'Text', title: '一言', is_required: true },
    { ...base, question_id: 2, question_type: 'TextLong', title: '感想' },
    { ...base, question_id: 3, question_type: 'Number', title: '人数' },
    { ...base, question_id: 4, question_type: 'SingleChoice', title: '部屋', options: ['和室', '洋室'] },
    { ...base, question_id: 5, question_type: 'MultipleChoice', title: '曜日', options: ['月', '火'] },
    { ...base, ...scale, question_id: 6, question_type: 'Scale', title: '満足度' },
    { ...base, question_id: 7, question_type: 'Text', title: '補足' },
  ],
});

const answers = (text: string, long: string, num: number, room: string, days: string[], score: number) => [
  { question_id: 1, question_type: 'Text' as const, answer: text },
  { question_id: 2, question_type: 'TextLong' as const, answer: long },
  { question_id: 3, question_type: 'Number' as const, answer: num },
  { question_id: 4, question_type: 'SingleChoice' as const, answer: room },
  { question_id: 5, question_type: 'MultipleChoice' as const, answer: days },
  { question_id: 6, question_type: 'Scale' as const, answer: score },
];

const responses = [
  sampleResponse({ response_id: 1, is_draft: false, body: answers('参加', '楽しみ', 2, '和室', ['月', '火'], 4) }),
  sampleResponse({
    response_id: 2,
    respondent: 'bob',
    is_draft: false,
    body: answers('不参加', '残念', 0, '和室', ['火'], 5),
  }),
  sampleResponse({
    response_id: 3,
    respondent: 'carol',
    is_draft: true,
    body: answers('書きかけ', '下書き感想', 9, '洋室', ['月'], 1),
  }),
];

// 本物の描画器は traQ の一覧などを読み込むため、未初期化 (プレーンテキスト表示) のまま使う
const markdownRenderer = {
  isReadyFor: () => false,
  initialize: async () => undefined,
  render: (content: string) => ({ html: content, messageIds: [], fileIds: [] }),
};
const global = { stubs: { Icon: true, teleport: true }, provide: { markdownRenderer } };
const writeText = vi.fn();
let wrapper: VueWrapper;

const mount = async (override = {}, list = responses) => {
  wrapper = await mountSuspended(QuestionnaireResult, {
    props: { questionnaire: { ...questionnaire, ...override }, responses: list },
    global,
    // ポップアップ (popover) は DOM に繋がっていないと開けないので、document に付ける
    attachTo: document.body,
  });
  // 設問や回答は少しずつ描画されるので、すべて表示されるまで待つ
  // カバレッジ計測で並列に走らせると遅くなるため、待ち時間を長めにとる
  await vi.waitFor(
    () => expect(wrapper.findAll('.question-result-card')).toHaveLength(questionnaire.questions.length),
    {
      timeout: 10_000,
    },
  );
};
const card = (title: string) => {
  const match = wrapper.findAll('.question-result-card').find((c) => c.get('.question-result-title').text() === title);
  if (!match) throw new Error(title + ' の集計がありません');
  return match;
};
const rows = (title: string) =>
  card(title)
    .findAll('tbody tr')
    .map((tr) => tr.findAll('td').map((td) => td.text().replace(/\s+/g, ' ')));
const hrefs = (title: string) =>
  card(title)
    .findAll('a')
    .map((a) => a.attributes('href'));
const requireBlob = (value: unknown): Blob => {
  if (!(value instanceof Blob)) throw new Error('Blob が作られていません');
  return value;
};

const button = (label: string) => {
  const match = wrapper.findAll('button').find((b) => b.text() === label);
  if (!match) throw new Error(label + ' ボタンがありません');
  return match;
};

beforeEach(() => {
  toast.mockClear();
  writeText.mockReset().mockResolvedValue(undefined);
  vi.spyOn(navigator.clipboard, 'writeText').mockImplementation(writeText);
});
afterEach(() => {
  wrapper?.unmount();
  vi.restoreAllMocks();
});

it('下書きを除いた回答を設問の形式ごとに集計し、回答者から個別回答へ辿れる', async () => {
  await mount();

  expect(wrapper.text()).not.toContain('書きかけ');
  expect(wrapper.text()).not.toContain('下書き感想');
  expect(wrapper.text()).not.toContain('@carol');
  expect(card('一言').text()).toContain('Q1 / 7');
  expect(card('一言').text()).toContain('必須');
  expect(card('感想').text()).toContain('任意');
  expect(card('一言').text()).toContain('回答 2 件');
  expect(card('一言').text()).toContain('不参加');
  expect(card('感想').text()).toContain('楽しみ');
  expect(rows('人数')).toHaveLength(2);
  expect(rows('人数')).toEqual(
    expect.arrayContaining([
      ['0', '@bob'],
      ['2', '@alice'],
    ]),
  );
  expect(rows('部屋')).toEqual([['和室', '2件 (100.0%)', '@alice@bob']]);
  expect(rows('曜日')).toEqual([
    ['火', '2件 (100.0%)', '@alice@bob'],
    ['月', '1件 (50.0%)', '@alice'],
  ]);
  expect(rows('満足度')).toEqual([
    ['4', '1件 (50.0%)', '@alice'],
    ['5', '1件 (50.0%)', '@bob'],
  ]);
  for (const title of ['一言', '感想']) {
    expect(hrefs(title)).toEqual(['/questionnaires/10/result/1', '/questionnaires/10/result/2']);
  }
  expect(hrefs('人数').toSorted()).toEqual(['/questionnaires/10/result/1', '/questionnaires/10/result/2']);
  expect(hrefs('曜日')).toEqual([
    '/questionnaires/10/result/1',
    '/questionnaires/10/result/2',
    '/questionnaires/10/result/1',
  ]);
  expect(card('補足').text()).toContain('この質問にはまだ回答がありません');
  expect(card('補足').find('button').exists()).toBe(false);
  expect(wrapper.text()).toContain('個別の回答を見る (2件)');
  expect(wrapper.findAll('.question-result-description')).toHaveLength(0);
});

it('下書きが先頭にあっても個別回答への導線は提出済みの回答だけを数えて指す', async () => {
  const draftFirst = [
    sampleResponse({ response_id: 3, is_draft: true, body: answers('下書き', '', 1, '和室', ['月'], 3) }),
    sampleResponse({ response_id: 1, is_draft: false, body: answers('参加', '楽しみ', 2, '和室', ['月', '火'], 4) }),
  ];
  await mount({}, draftFirst);

  expect(wrapper.text()).toContain('個別の回答を見る (1件)');
  const link = wrapper.findAll('a').find((a) => a.text().includes('個別の回答を見る'));
  expect(link?.attributes('href')).toBe('/questionnaires/10/result/1');
});

it('設問全体と選択肢ごとのコピーは、それぞれの回答者だけを対象にする', async () => {
  await mount();

  await card('曜日').get('button[aria-label="Q5 の回答者をコピー"]').trigger('click');
  await card('曜日').get('button[aria-label="「月」の回答者をコピー"]').trigger('click');
  await flushPromises();

  expect(writeText.mock.calls).toEqual([['@alice @bob'], ['@alice']]);
});

it('匿名アンケートでは回答者名・個別回答への導線・回答者コピーを一切出さない', async () => {
  await mount({ is_anonymous: true });

  expect(wrapper.text()).not.toMatch(/@alice|@bob/);
  expect(wrapper.html()).not.toContain('/questionnaires/10/result/');
  expect(wrapper.text()).not.toContain('個別の回答を見る');
  expect(wrapper.text()).not.toContain('回答者をコピー');
  expect(rows('部屋')).toEqual([['和室', '2件 (100.0%)']]);
  expect(rows('人数').flat().toSorted()).toEqual(['0', '2']);
  expect(card('一言').text()).toContain('参加');
});

it('回答がまだ無ければ個別回答への導線を出さず、各設問に未回答を示す', async () => {
  await mount({}, []);

  expect(wrapper.text()).not.toContain('個別の回答を見る');
  expect(wrapper.findAll('.question-result-empty')).toHaveLength(7);
});

it('出力ダイアログで選んだ内容を、プレビューと同じままコピー・ダウンロードできる', async () => {
  await mount();
  expect(wrapper.find('textarea').exists()).toBe(false);
  await button('出力').trigger('click');

  const preview = () => wrapper.get<HTMLTextAreaElement>('textarea').element.value;
  expect(preview()).toContain('# 合宿調査 集計結果');

  const choose = async (index: number, label: string) => {
    await wrapper.findAll('[role="combobox"]')[index]!.trigger('click');
    await flushPromises();
    const option = wrapper.findAll('[role="option"]').find((o) => o.text() === label);
    if (!option) throw new Error(label + ' の選択肢がありません');
    await new DOMWrapper(option.element).trigger('click');
    await flushPromises();
  };
  await choose(0, '個別の回答');
  await choose(1, 'CSV (.csv)');
  expect(preview()).toContain('response_id,respondent,submitted_at,is_draft');

  await button('コピー').trigger('click');
  await flushPromises();
  expect(writeText).toHaveBeenLastCalledWith(preview());
  expect(toast).toHaveBeenLastCalledWith(expect.objectContaining({ severity: 'success' }));

  writeText.mockRejectedValue(new Error('denied'));
  await button('コピー').trigger('click');
  await flushPromises();
  expect(toast).toHaveBeenLastCalledWith(expect.objectContaining({ severity: 'error' }));

  const createUrl = vi.spyOn(URL, 'createObjectURL').mockReturnValue('blob:result');
  const revokeUrl = vi.spyOn(URL, 'revokeObjectURL').mockImplementation(() => {});
  const downloads: string[] = [];
  vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(function (this: HTMLAnchorElement) {
    downloads.push(this.download);
  });
  await button('ダウンロード').trigger('click');

  expect(downloads).toEqual(['questionnaire-10-合宿調査-responses.csv']);
  const blob = requireBlob(createUrl.mock.calls[0]![0]);
  expect(blob.type).toBe('text/csv;charset=utf-8');
  expect(await blob.text()).toBe(preview());
  expect(revokeUrl).toHaveBeenCalledWith('blob:result');
  expect(document.querySelector('a[download]')).toBeNull();

  // 出力日時入りの JSON でも、ダウンロード内容がプレビューと一致する
  await choose(0, '集計結果');
  await choose(1, 'JSON (.json)');
  const jsonPreview = preview();
  vi.spyOn(Date.prototype, 'toISOString').mockReturnValue('2099-01-01T00:00:00.000Z');
  downloads.length = 0;
  createUrl.mockClear();
  await button('ダウンロード').trigger('click');

  expect(downloads).toEqual(['questionnaire-10-合宿調査-summary.json']);
  expect(await requireBlob(createUrl.mock.calls[0]![0]).text()).toBe(jsonPreview);
});

it('長いタイトルでもダウンロードのファイル名が長すぎない', async () => {
  await mount({ title: 'あ'.repeat(300) });

  await button('出力').trigger('click');
  const createUrl = vi.spyOn(URL, 'createObjectURL').mockReturnValue('blob:result');
  vi.spyOn(URL, 'revokeObjectURL').mockImplementation(() => {});
  const downloads: string[] = [];
  vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(function (this: HTMLAnchorElement) {
    downloads.push(this.download);
  });
  await button('ダウンロード').trigger('click');

  expect(downloads).toHaveLength(1);
  expect(new TextEncoder().encode(downloads[0]).length).toBeLessThanOrEqual(255);
  expect(downloads[0]).toMatch(/^questionnaire-10-.*-summary\.md$/);
  expect(createUrl).toHaveBeenCalled();
});
