// @vitest-environment nuxt
import { beforeEach, expect, it, vi } from 'vitest';
import { createPinia, setActivePinia } from 'pinia';
import { nextTick, ref } from 'vue';
import { moveInArray } from '~/utils/array';
import { useChoiceGroupFromControl } from './form-control-element/choice-group';
import {
  addQuestion,
  checkValidity,
  copyQuestion,
  getValidationErrors,
  removeQuestion,
  useStoreNewQuestionnaireForm,
} from './store';
import { convertToBody } from './converter';

beforeEach(() => {
  setActivePinia(createPinia());
});

it('連続して作った質問とコピーを個別に編集・削除でき、一時IDを送信しない', () => {
  const store = useStoreNewQuestionnaireForm();
  store.reset('alice');
  const state = store.state;
  vi.useFakeTimers({ toFake: ['Date'] });
  const random = vi.spyOn(Math, 'random').mockReturnValue(0.5);
  try {
    const first = addQuestion(state, 'SingleChoice');
    const second = addQuestion(state, 'SingleChoice');
    const q = state.questions[0];
    if (q.question_type !== 'SingleChoice') throw new Error('選択式の設問がありません');
    q.options.push('A');
    copyQuestion(state, first, 0);
    expect(new Set(state.questions.map((q) => q.question_id)).size).toBe(3);
    q.options.push('B');
    expect(state.questions[1]).toMatchObject({ options: ['A'] });
    expect(state.questions[2]).toMatchObject({ options: [] });
    expect(removeQuestion(state, second)).toBe(true);
    expect(state.questions).toHaveLength(2);
    expect(JSON.stringify(convertToBody(state).questions)).not.toContain('question_id');
  } finally {
    random.mockRestore();
    vi.useRealTimers();
  }
});

it('選択肢を末尾までドラッグしても入力用の空行は末尾に残り、選択肢が消えない', async () => {
  const options = ref(['月', '火', '水']);
  const { moveOption, updateOption, removeOption } = useChoiceGroupFromControl(options);
  moveOption(0, 3);
  await nextTick();
  expect(options.value).toEqual(['火', '水', '月']);
  updateOption(3, '木');
  removeOption(0);
  await nextTick();
  expect(options.value).toEqual(['水', '月', '木']);
});

it('ドラッグをキャンセルしても質問の順序や内容を変えない', () => {
  const items = ['甲', '乙', '丙'];
  expect(moveInArray(items, 1, null)).toEqual(items);
  expect(moveInArray(items, null, null)).toEqual(items);
  expect(moveInArray(items, 0, 2)).toEqual(['乙', '丙', '甲']);
  expect(items).toEqual(['甲', '乙', '丙']);
});

it('自由記述の上限はAPIが受け取れる正の32ビット整数に限る', () => {
  const store = useStoreNewQuestionnaireForm();
  store.reset('alice');
  store.state.title = 'アンケート';
  addQuestion(store.state, 'TextLong');
  const q = store.state.questions[0];
  if (q.question_type !== 'TextLong') throw new Error('自由記述の設問がありません');
  q.title = '感想';
  q.max_length = 2147483647;
  expect(checkValidity(store.state).ok).toBe(true);
  q.max_length++;
  expect(checkValidity(store.state).ok).toBe(false);
  q.max_length = 1.5;
  expect(checkValidity(store.state).ok).toBe(false);
});

it('前後の空白だけが違う選択肢も重複として扱い、送信できないようにする', () => {
  const store = useStoreNewQuestionnaireForm();
  store.reset('alice');
  const state = store.state;
  state.title = 'タイトル';
  state.description = '説明';
  const id = addQuestion(state, 'MultipleChoice');
  const q = state.questions.find((question) => question.question_id === id);
  if (q?.question_type !== 'MultipleChoice') throw new Error('選択式の設問がありません');
  q.title = '質問';
  q.options = ['選択肢A', ' 選択肢A '];
  expect(getValidationErrors(state).map((error) => error.message)).toContain('選択肢が重複している質問があります');
});
