// @vitest-environment nuxt
import { mountSuspended } from '@nuxt/test-utils/runtime';
import { flushPromises, type VueWrapper } from '@vue/test-utils';
import { afterEach, expect, it } from 'vitest';
import { nextTick, reactive } from 'vue';
import { Container } from 'vue3-smooth-dnd';
import QuestionnaireFormBase from './questionnaire-form-base.vue';
import type { QuestionnaireFormSettings } from './type';

let wrapper: VueWrapper;
afterEach(() => {
  wrapper?.unmount();
  document.body.innerHTML = '';
});

const mountForm = async () => {
  const state = reactive<QuestionnaireFormSettings>({
    title: 'アンケート',
    description: '',
    response_viewable_by: 'anyone',
    is_anonymous: false,
    is_duplicate_answer_allowed: false,
    is_published: false,
    target: { users: [], groups: [] },
    admin: { users: ['alice'], groups: [] },
    questions: [],
  });
  wrapper = await mountSuspended(QuestionnaireFormBase, {
    attachTo: document.body,
    props: { modelValue: state },
    global: { stubs: { Icon: true, QuestionnaireMetadataInput: true, teleport: true } },
  });
  return state;
};
const add = async (label: string) => {
  const button = wrapper.findAll('.add-question-button').find((b) => b.text() === label);
  if (!button) throw new Error(label + ' ボタンがありません');
  await button.trigger('click');
  await flushPromises();
};
const optionInputs = () => wrapper.findAll<HTMLInputElement>('.choice-group-label-input');
const optionValues = () => optionInputs().map((input) => input.element.value);
const enterOption = async (index: number, value: string) => {
  await optionInputs()[index]!.setValue(value);
  await flushPromises();
};
const titles = () => wrapper.findAll<HTMLInputElement>('input[placeholder="質問 (必須)"]');

it('各種類の質問を追加し、直下への追加・複製・削除・並び替えができる', async () => {
  const state = await mountForm();
  expect(wrapper.text()).toContain('アンケートに質問を追加してください');
  const labels = ['1行テキスト', '長文テキスト', '数値', 'チェックボックス', 'ラジオボタン', '目盛り'];
  for (const label of labels) await add(label);
  expect(state.questions.map((q) => q.question_type)).toEqual([
    'Text',
    'TextLong',
    'Number',
    'MultipleChoice',
    'SingleChoice',
    'Scale',
  ]);
  for (const label of labels) expect(wrapper.text()).toContain('質問タイプ: ' + label);
  // 追加直後の質問に続けて入力できる
  expect(document.activeElement).toBe(titles()[5]!.element);

  await titles()[0]!.setValue('氏名');
  await wrapper.findAll('.question-add-button')[0]!.trigger('click');
  await flushPromises();
  expect(state.questions.map((q) => q.question_type).slice(0, 3)).toEqual(['Text', 'Text', 'TextLong']);
  expect(document.activeElement).toBe(titles()[1]!.element);

  await wrapper.findAll('button[title="質問を複製"]')[0]!.trigger('click');
  expect(state.questions[1]!.title).toBe('氏名');
  expect(state.questions).toHaveLength(8);
  await wrapper.findAll('button[title="質問を削除"]')[0]!.trigger('click');
  expect(state.questions).toHaveLength(7);
  expect(titles()[0]!.element.value).toBe('氏名');

  wrapper.findComponent(Container).vm.$emit('drop', { removedIndex: 0, addedIndex: 2 });
  await nextTick();
  expect(state.questions[2]!.title).toBe('氏名');
  expect(titles()[2]!.element.value).toBe('氏名');
});

it('送信中はフォームを不活性にしてドラッグも開始できないようにする', async () => {
  await mountForm();
  await add('ラジオボタン');
  const fieldset = wrapper.get<HTMLFieldSetElement>('fieldset.questionnaire-form-fieldset');
  expect(fieldset.attributes('inert')).toBeUndefined();
  await wrapper.setProps({ disabled: true });
  expect(fieldset.element.disabled).toBe(true);
  expect(fieldset.element.inert).toBe(true);
});

it('必須ラベルのクリックでスイッチを切り替えられる', async () => {
  const state = await mountForm();
  await add('1行テキスト');
  const label = wrapper.get<HTMLLabelElement>('.question-card-required-switch label');
  const input = wrapper.get<HTMLInputElement>('.question-card-required-switch input');
  expect(label.attributes('for')).toBe(input.attributes('id'));
  expect(state.questions[0]?.is_required).toBe(false);
  label.element.click();
  await flushPromises();
  expect(state.questions[0]?.is_required).toBe(true);
});

it('質問を削除したら隣の質問へ、最後の1件なら追加ボタンへ移る', async () => {
  await mountForm();
  await add('数値');
  await add('目盛り');
  const remove = async () => {
    const button = wrapper.get<HTMLButtonElement>('button[title="質問を削除"]');
    button.element.focus();
    await button.trigger('click');
    await flushPromises();
  };
  await remove();
  expect(document.activeElement).toBe(titles()[0]!.element);
  await remove();
  expect(document.activeElement).toBe(wrapper.get('.add-question-button').element);
});

it('質問の必須項目と説明を入力し、タイトルを離れた後にだけ空欄を指摘する', async () => {
  const state = await mountForm();
  await add('1行テキスト');
  expect(wrapper.text()).not.toContain('質問のタイトルを入力してください');
  await titles()[0]!.trigger('blur');
  expect(wrapper.text()).toContain('質問のタイトルを入力してください');
  await titles()[0]!.trigger('focus');
  expect(wrapper.text()).not.toContain('質問のタイトルを入力してください');
  await titles()[0]!.setValue('氏名');
  await wrapper.get('textarea[placeholder="詳細な説明 (任意)"]').setValue('本名で');
  await wrapper.get('.question-card-required-switch input').setValue(true);
  expect(state.questions[0]).toMatchObject({ title: '氏名', description: '本名で', is_required: true });
});

it('テキストの最大文字数と数値の範囲は入力でき、消すと未指定に戻る', async () => {
  const state = await mountForm();
  await add('1行テキスト');
  await add('長文テキスト');
  await add('数値');
  const fill = async (placeholder: string, value: string, index = 0) => {
    const input = wrapper.findAll<HTMLInputElement>(`input[placeholder="${placeholder}"]`)[index]!;
    await input.trigger('focus');
    input.element.value = value;
    await input.trigger('blur');
    await flushPromises();
  };
  await fill('最大文字数 (任意)', '20', 0);
  await fill('最大文字数 (任意)', '500', 1);
  await fill('最小値 (任意)', '1.5');
  await fill('最大値 (任意)', '1');
  expect(state.questions[0]).toMatchObject({ max_length: 20 });
  expect(state.questions[1]).toMatchObject({ max_length: 500 });
  expect(state.questions[2]).toMatchObject({ min_value: 1.5, max_value: 1 });
  expect(wrapper.text()).toContain('数値の最小値は最大値以下を指定してください');

  await fill('最大文字数 (任意)', '', 0);
  await fill('最大文字数 (任意)', '', 1);
  await fill('最小値 (任意)', '');
  await fill('最大値 (任意)', '');
  for (const q of state.questions) {
    expect(q).not.toMatchObject({ max_length: expect.any(Number) });
    expect(q).not.toMatchObject({ min_value: expect.any(Number) });
    expect(q).not.toMatchObject({ max_value: expect.any(Number) });
  }
});

it('目盛りの両端の値とラベルを選べる', async () => {
  const state = await mountForm();
  await add('目盛り');
  const choose = async (index: number, value: string) => {
    await wrapper.findAll('.scale-input-group .base-select')[index]!.trigger('click');
    await flushPromises();
    const option = wrapper.findAll('[role="option"]').find((o) => o.text() === value);
    if (!option) throw new Error(value + ' がありません');
    await option.trigger('click');
    await flushPromises();
  };
  await choose(0, '0');
  await choose(1, '10');
  await wrapper.get('input[placeholder="最小値のラベル (任意)"]').setValue('低い');
  await wrapper.get('input[placeholder="最大値のラベル (任意)"]').setValue('高い');
  expect(state.questions[0]).toMatchObject({ min_value: 0, max_value: 10, min_label: '低い', max_label: '高い' });
});

it.each(['ラジオボタン', 'チェックボックス'])(
  '%sの選択肢を追加・移動・削除し、空欄と重複は入力を離れてから指摘する',
  async (label) => {
    const state = await mountForm();
    await add(label);
    await enterOption(0, '月');
    await enterOption(1, '火');
    expect(optionValues()).toEqual(['月', '火', '']);
    expect(state.questions[0]).toMatchObject({ options: ['月', '火'] });

    await optionInputs()[1]!.trigger('focus');
    await enterOption(1, '月');
    expect(wrapper.text()).not.toContain('選択肢が重複しています');
    await optionInputs()[1]!.trigger('blur');
    expect(wrapper.get('.choice-group-message-slot [role="alert"]').text()).toBe('選択肢が重複しています');

    await optionInputs()[1]!.trigger('focus');
    await enterOption(1, ' ');
    expect(wrapper.text()).not.toContain('選択肢を入力してください');
    await optionInputs()[1]!.trigger('blur');
    expect(wrapper.get('.choice-group-message-slot [role="alert"]').text()).toBe('選択肢を入力してください');
    await enterOption(1, '水');

    optionInputs()[0]!.element.focus();
    await optionInputs()[0]!.trigger('keydown', { key: 'ArrowDown' });
    expect(document.activeElement).toBe(optionInputs()[1]!.element);
    await optionInputs()[1]!.trigger('keydown', { key: 'ArrowUp' });
    expect(document.activeElement).toBe(optionInputs()[0]!.element);
    await optionInputs()[0]!.trigger('keydown', { key: 'ArrowUp' });
    expect(document.activeElement).toBe(optionInputs()[0]!.element);

    wrapper.findAllComponents(Container)[1]!.vm.$emit('drop', { removedIndex: 0, addedIndex: 1 });
    await flushPromises();
    expect(state.questions[0]).toMatchObject({ options: ['水', '月'] });
    const removeButton = wrapper.get<HTMLButtonElement>('.delete-choice-button');
    removeButton.element.focus();
    await removeButton.trigger('click');
    await flushPromises();
    expect(optionValues()).toEqual(['月', '']);
    expect(document.activeElement).toBe(optionInputs()[0]!.element);
    expect(state.questions[0]).toMatchObject({ options: ['月'] });
  },
);

it('選択肢がないことは質問カードの外へ移った時だけ指摘する', async () => {
  await mountForm();
  await add('ラジオボタン');
  const inside = optionInputs()[0]!.element;
  titles()[0]!.element.focus();
  inside.focus();
  await nextTick();
  expect(wrapper.text()).not.toContain('選択肢を追加してください');
  inside.blur();
  await nextTick();
  expect(wrapper.text()).toContain('選択肢を追加してください');
});
