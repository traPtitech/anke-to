// @vitest-environment nuxt
import { mockNuxtImport, mountSuspended } from '@nuxt/test-utils/runtime';
import { flushPromises, type VueWrapper } from '@vue/test-utils';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import { reactive, ref } from 'vue';
import QuestionnaireMetadataInput from './questionnaire-metadata-input.vue';
import type { QuestionnaireFormSettings } from './type';

const { users, groups } = vi.hoisted(() => ({
  users: [
    { id: 'u2', name: 'bob', display_name: 'ボブ', is_bot: false },
    { id: 'u1', name: 'alice', display_name: 'Alice', is_bot: false },
    { id: 'u4', name: 'traP', is_bot: false },
    { id: 'u3', name: 'robot', is_bot: true },
  ],
  groups: [{ id: 'g1', name: '17B' }],
}));
const userData = ref<typeof users>();
const groupData = ref<typeof groups>();
mockNuxtImport('getUserAvatarUrl', () => (name: string) => `/avatar/${name}`);
vi.mock('~/composables/type-fetch/anke-to/client', () => ({
  useUsers: () => ({ data: userData }),
  useGroups: () => ({ data: groupData }),
}));

let wrapper: VueWrapper;
beforeEach(() => {
  userData.value = users;
  groupData.value = groups;
  vi.useFakeTimers({ toFake: ['Date'] });
  vi.setSystemTime(new Date(2026, 5, 10, 12, 0));
});
afterEach(() => {
  wrapper?.unmount();
  document.body.innerHTML = '';
  vi.useRealTimers();
  vi.restoreAllMocks();
});

const mountInput = async (override: Partial<QuestionnaireFormSettings> = {}, disableAnonymousOption = false) => {
  const state = reactive<QuestionnaireFormSettings>({
    title: '',
    description: '',
    response_viewable_by: 'anyone',
    is_anonymous: false,
    is_duplicate_answer_allowed: false,
    is_published: false,
    target: { users: [], groups: [] },
    admin: { users: [], groups: [] },
    questions: [],
    ...override,
  });
  wrapper = await mountSuspended(QuestionnaireMetadataInput, {
    attachTo: document.body,
    props: { modelValue: state, disableAnonymousOption },
    global: { stubs: { Icon: true, teleport: true } },
  });
  await flushPromises();
  return state;
};
const local = (iso: string | undefined) => {
  if (!iso) return undefined;
  const d = new Date(iso);
  return [d.getMonth() + 1, d.getDate(), d.getHours(), d.getMinutes()];
};
const dueToggle = () => wrapper.get<HTMLInputElement>('.due-date-mode-option input');
const preset = (label: string) => {
  const match = wrapper.findAll('.due-date-presets button').find((b) => b.text() === label);
  if (!match) throw new Error(label + ' がありません');
  return match;
};
const dueDateInput = () => wrapper.get<HTMLInputElement>('.response-due-date-time-input .base-datepicker-input');

it('タイトル・説明・公開範囲・回答の設定を編集し、不足している項目を指摘する', async () => {
  const state = await mountInput();
  const title = wrapper.get<HTMLInputElement>('#questionnaire-title-input');
  expect(document.activeElement).toBe(title.element);
  expect(title.attributes('aria-label')).toBe('タイトル');
  const labelId = wrapper.get('[role="radiogroup"]').attributes('aria-labelledby');
  expect(document.getElementById(labelId!)?.textContent).toBe('結果の公開範囲');
  await title.trigger('focus');
  expect(wrapper.text()).not.toContain('タイトルを入力してください');
  await title.trigger('blur');
  expect(wrapper.text()).toContain('タイトルを入力してください');
  await title.setValue('合宿');
  await wrapper.get('textarea[placeholder="説明"]').setValue('詳細');
  await wrapper.get('#response-viewable-by-respondents').setValue(true);
  const checkboxes = wrapper.findAll<HTMLInputElement>('.form-bottom-switch input');
  await checkboxes[0]!.setValue(true);
  await checkboxes[1]!.setValue(true);
  expect(state).toMatchObject({
    title: '合宿',
    description: '詳細',
    response_viewable_by: 'respondents',
    is_duplicate_answer_allowed: true,
    is_anonymous: true,
  });
  expect(wrapper.text()).toContain('アンケートの管理者を設定してください');
  expect(wrapper.text()).toContain('匿名回答にすると、公開回答に戻すことはできません');
});

it('一度匿名にしたアンケートは匿名設定を解除できないことを示す', async () => {
  await mountInput({ is_anonymous: true }, true);
  expect(wrapper.findAll<HTMLInputElement>('.form-bottom-switch input')[1]!.element.disabled).toBe(true);
  expect(wrapper.text()).toContain('公開回答に変更できません');
});

it('回答期限を有効にすると1週間後になり、候補から選んで解除できる', async () => {
  const state = await mountInput();
  expect(state.response_due_date_time).toBeUndefined();
  await dueToggle().setValue(true);
  await flushPromises();
  expect(local(state.response_due_date_time)).toEqual([6, 17, 23, 59]);
  expect(dueDateInput().element.value).toBe('2026/06/17 23:59');
  for (const [label, day] of [
    ['明日', 11],
    ['3日後', 13],
    ['1週間後', 17],
  ] as const) {
    await preset(label).trigger('click');
    await flushPromises();
    expect(local(state.response_due_date_time)).toEqual([6, day, 23, 59]);
    expect(dueDateInput().element.value).toBe(`2026/06/${day} 23:59`);
  }
  await dueToggle().setValue(false);
  await flushPromises();
  expect(state.response_due_date_time).toBeUndefined();
  expect(wrapper.find('.due-date-presets').exists()).toBe(false);
});

it('時刻の増減は日付をまたがず時と分をそれぞれ循環させる', async () => {
  const state = await mountInput({ response_due_date_time: new Date(2026, 5, 20, 23, 59).toISOString() });
  await dueDateInput().trigger('focus');
  await flushPromises();
  const press = async (index: number) => {
    await wrapper.findAll('.custom-time-picker .base-inputnumber-increment-button')[index]!.trigger('click');
    await flushPromises();
  };
  await press(0);
  expect(local(state.response_due_date_time)).toEqual([6, 20, 0, 59]);
  await press(1);
  expect(local(state.response_due_date_time)).toEqual([6, 20, 0, 0]);
});

it('サーバー形式の回答期限を読み込んでも、同じ日時を表す文字列へ書き換えない', async () => {
  const original = '2026-06-20T12:00:00Z';
  const state = await mountInput({ response_due_date_time: original });
  expect(state.response_due_date_time).toBe(original);
  expect(dueDateInput().element.value).not.toBe('');
  const offsetOriginal = '2026-06-20T21:00:00+09:00';
  state.response_due_date_time = offsetOriginal;
  await flushPromises();
  expect(state.response_due_date_time).toBe(offsetOriginal);
});

it('過去の期限を指摘し、外部で期限が更新されると表示へ反映する', async () => {
  const state = await mountInput({ response_due_date_time: new Date(2026, 5, 1, 9, 0).toISOString() });
  expect(wrapper.text()).toContain('過去の日時を設定することはできません');
  state.response_due_date_time = new Date(2026, 6, 1, 18, 30).toISOString();
  await flushPromises();
  expect(dueDateInput().element.value).toBe('2026/07/01 18:30');
  expect(wrapper.text()).not.toContain('過去の日時を設定することはできません');
});

const selector = (label: string) => wrapper.get<HTMLInputElement>(`input[role="combobox"][aria-label="${label}"]`);
const open = async (label: string) => {
  await selector(label).trigger('click');
  await flushPromises();
};
const options = () => wrapper.findAll('[role="option"]');
const choose = async (label: string) => {
  const option = options().find((o) => o.get('.combo-name > span').text() === label);
  if (!option) throw new Error(label + ' がありません');
  await option.trigger('click');
  await flushPromises();
};

it('一覧の取得中に入力しても検索語は残り、保存済みのグループを名前で表示する', async () => {
  userData.value = undefined;
  groupData.value = undefined;
  const state = await mountInput({ admin: { users: [], groups: ['g1'] } });
  const field = selector('対象者のユーザー');
  await field.setValue('@ali');
  expect(options()).toHaveLength(0);
  userData.value = users;
  groupData.value = groups;
  await flushPromises();
  expect(field.element.value).toBe('@ali');
  expect(options().map((o) => o.text())).toEqual(['alice']);
  expect(wrapper.get('button .group-chip-name').text()).toBe('@17B');
  expect(state.admin.groups).toEqual(['g1']);
});

it('対象者を選ぶと回答期限が必須になり、bot は候補に出さない', async () => {
  const state = await mountInput();
  await open('対象者のユーザー');
  expect(options().map((o) => o.get('.combo-name > span').text())).toEqual(['alice', 'bob']);
  expect(options()[0]!.get('img').attributes('src')).toBe('/avatar/alice');
  await choose('bob');
  expect(state.target.users).toEqual(['bob']);
  const chip = wrapper.get('button .user-chip-name');
  expect(chip.text()).toBe('@bob');
  expect(chip.element.closest('.combo')?.querySelector('.combo-leading')).toBeNull();
  const avatar = wrapper.get('button img.user-chip-avatar');
  expect(avatar.attributes('src')).toBe('/avatar/bob');
  expect(avatar.attributes('alt')).toBe('');
  await avatar.trigger('error');
  expect(wrapper.get('button svg.user-chip-avatar').attributes('style')).toContain('font-size: 18px');
  expect(local(state.response_due_date_time)).toEqual([6, 17, 23, 59]);
  await dueToggle().setValue(false);
  await flushPromises();
  expect(wrapper.text()).toContain('「期限なし」にすることはできません');
});

it('対象者候補のアバター取得に失敗してもアカウントアイコンを表示して選べる', async () => {
  const state = await mountInput();
  await open('対象者のユーザー');
  await options()[0]!.get('img').trigger('error');
  expect(options()[0]!.find('img').exists()).toBe(false);
  const icon = options()[0]!.get('svg.user-icon');
  expect(icon.classes()).toContain('iconify--mdi');
  expect(icon.attributes('style')).toContain('font-size: 28px');
  await choose('alice');
  expect(state.target.users).toEqual(['alice']);
});

it('表示名とグループ名で検索し、値にはtraQ IDとグループのUUIDを使う', async () => {
  const state = await mountInput();
  await open('対象者のユーザー');
  await selector('対象者のユーザー').setValue('ﾎﾞﾌﾞ');
  expect(options()).toHaveLength(1);
  expect(options()[0]!.text()).toContain('ボブ');
  await choose('bob');
  expect(state.target.users).toEqual(['bob']);
  await selector('対象者のユーザー').trigger('keydown', { key: 'Escape' });
  await open('対象者のグループ');
  await selector('対象者のグループ').setValue('g1');
  expect(options()).toHaveLength(0);
  await selector('対象者のグループ').setValue('＠１７ｂ');
  expect(options().map((o) => o.text())).toEqual(['17B']);
  await choose('17B');
  expect(state.target.groups).toEqual(['g1']);
  expect(wrapper.get('button .group-chip-icon + span').text()).toBe('@17B');
  await selector('対象者のグループ').setValue('@trap');
  expect(options().map((o) => o.text())).toEqual(['traP']);
});

it('全員グループは対象者にだけ指定でき、管理者には通常のユーザーとグループを指定する', async () => {
  const state = await mountInput();
  await open('対象者のグループ');
  expect(options().map((o) => o.text())).toContain('traP');
  await choose('17B');
  expect(state.target.groups).toEqual(['g1']);
  await selector('対象者のグループ').trigger('keydown', { key: 'Escape' });
  await flushPromises();
  await open('管理者のグループ');
  const adminOptions = options();
  expect(adminOptions.map((o) => o.text())).toEqual(['17B']);
  await adminOptions[0]!.trigger('click');
  await flushPromises();
  expect(state.admin.groups).toEqual(['g1']);
  expect(wrapper.text()).not.toContain('アンケートの管理者を設定してください');
});

it('絞り込んだ候補の全選択と解除は、候補外の選択を変えない', async () => {
  const state = await mountInput({ admin: { users: ['bob'], groups: [] } });
  await open('管理者のユーザー');
  const filter = selector('管理者のユーザー');
  await filter.setValue('ALI');
  await flushPromises();
  expect(options().map((o) => o.text())).toEqual(['alice']);
  await wrapper.get('button[aria-label="すべて選択"]').trigger('click');
  await flushPromises();
  expect(state.admin.users).toEqual(['bob', 'alice']);
  await wrapper.get('button[aria-label="すべての選択を外す"]').trigger('click');
  await flushPromises();
  expect(state.admin.users).toEqual(['bob']);
});
