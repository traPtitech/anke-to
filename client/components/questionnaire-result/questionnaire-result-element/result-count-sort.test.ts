// @vitest-environment nuxt

import { mountSuspended } from '@nuxt/test-utils/runtime';
import { describe, expect, it } from 'vitest';
import type {
  QuestionResultMultipleChoice,
  QuestionResultScale,
  QuestionResultSingleChoice,
} from '../composables/use-questionnaire-result';
import { aggregateResponseCounts } from './aggregate-counts';
import MultipleChoiceResult from './multiple-choice-result.vue';
import ScaleResult from './scale-result.vue';
import SingleChoiceResult from './single-choice-result.vue';

const baseQuestion = {
  question_id: 1,
  title: 'テスト設問',
  description: '',
  is_required: true,
  created_at: '2026-01-01T00:00:00Z',
};

const makeResponses = <T>(pairs: readonly [T, number][]) => {
  const rows: { response_id: number; answer: T; respondent: string }[] = [];
  let id = 1;
  for (const [answer, count] of pairs) {
    for (let i = 0; i < count; i++) {
      rows.push({ response_id: id, answer, respondent: `user${id}` });
      id++;
    }
  }
  return rows;
};

interface TableWrapper {
  findAll: (selector: string) => Array<{
    findAll: (selector: string) => Array<{ text: () => string }>;
  }>;
}

const rowCountTexts = (wrapper: TableWrapper) =>
  wrapper.findAll('tbody tr').map((tr) => tr.findAll('td')[1]?.text().trim() ?? '');

describe('集計テーブルの回答数数値ソート', () => {
  it('aggregateResponseCounts は数値の count と表示文字列 countAndRate を分離して返す', () => {
    const responses = makeResponses([
      ['two', 2],
      ['ten', 10],
      ['hundred', 100],
    ]);
    const rows = aggregateResponseCounts(responses, (r) => [r.answer], true);
    expect(rows.map((r) => [r.key, r.count, r.countAndRate])).toEqual([
      ['two', 2, '2件 (1.8%)'],
      ['ten', 10, '10件 (8.9%)'],
      ['hundred', 100, '100件 (89.3%)'],
    ]);
  });

  it('SingleChoiceResult で 2件 / 10件 / 100件 が降順・昇順ともに数値順で並ぶ', async () => {
    const result: QuestionResultSingleChoice = {
      ...baseQuestion,
      question_type: 'SingleChoice',
      options: ['A', 'B', 'C'],
      responses: makeResponses([
        ['B', 10],
        ['A', 2],
        ['C', 100],
      ]),
    };

    const wrapper = await mountSuspended(SingleChoiceResult, {
      props: { result, isAnonymous: true, questionnaireId: 1 },
    });

    expect(rowCountTexts(wrapper)).toEqual(['100件 (89.3%)', '10件 (8.9%)', '2件 (1.8%)']);

    await wrapper.findAll('th')[1]!.trigger('click');
    expect(rowCountTexts(wrapper)).toEqual(['2件 (1.8%)', '10件 (8.9%)', '100件 (89.3%)']);
  });

  it('MultipleChoiceResult で 2件 / 10件 / 100件 が降順・昇順ともに数値順で並ぶ', async () => {
    const result: QuestionResultMultipleChoice = {
      ...baseQuestion,
      question_type: 'MultipleChoice',
      options: ['A', 'B', 'C'],
      responses: makeResponses([
        [['A'], 2],
        [['C'], 100],
        [['B'], 10],
      ]),
    };

    const wrapper = await mountSuspended(MultipleChoiceResult, {
      props: { result, isAnonymous: true, questionnaireId: 1 },
    });

    expect(rowCountTexts(wrapper)).toEqual(['100件 (89.3%)', '10件 (8.9%)', '2件 (1.8%)']);

    await wrapper.findAll('th')[1]!.trigger('click');
    expect(rowCountTexts(wrapper)).toEqual(['2件 (1.8%)', '10件 (8.9%)', '100件 (89.3%)']);
  });

  it('ScaleResult は初期値で回答値昇順を保ち、回答数列クリックで昇順・降順とも数値順になる', async () => {
    const result: QuestionResultScale = {
      ...baseQuestion,
      question_type: 'Scale',
      min_value: 1,
      max_value: 5,
      min_label: '低',
      max_label: '高',
      responses: makeResponses([
        [3, 100],
        [1, 10],
        [5, 2],
      ]),
    };

    const wrapper = await mountSuspended(ScaleResult, {
      props: { result, isAnonymous: true, questionnaireId: 1 },
    });

    expect(rowCountTexts(wrapper)).toEqual(['10件 (8.9%)', '100件 (89.3%)', '2件 (1.8%)']);

    await wrapper.findAll('th')[1]!.trigger('click');
    expect(rowCountTexts(wrapper)).toEqual(['2件 (1.8%)', '10件 (8.9%)', '100件 (89.3%)']);

    await wrapper.findAll('th')[1]!.trigger('click');
    expect(rowCountTexts(wrapper)).toEqual(['100件 (89.3%)', '10件 (8.9%)', '2件 (1.8%)']);
  });
});
