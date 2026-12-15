// @vitest-environment nuxt

import { mountSuspended } from '@nuxt/test-utils/runtime';
import { describe, expect, it } from 'vitest';
import type { QuestionResultNumber } from '../composables/use-questionnaire-result';
import NumberResult from './number-result.vue';

const makeResult = (count: number): QuestionResultNumber => ({
  question_id: 1,
  title: '人数',
  description: '',
  is_required: false,
  question_type: 'Number',
  responses: Array.from({ length: count }, (_, i) => ({
    response_id: i + 1,
    answer: count - i,
    respondent: `user${i + 1}`,
  })),
});

const mountNumberResult = (count: number) =>
  mountSuspended(NumberResult, {
    props: { result: makeResult(count), isAnonymous: false, questionnaireId: 1 },
  });

describe('NumberResult', () => {
  it('表の高さを超える行数では仮想スクロールにして、全行は描画しない', async () => {
    const wrapper = await mountNumberResult(300);

    const scroller = wrapper.find('.base-datatable-virtual');
    expect(scroller.exists()).toBe(true);
    expect(scroller.attributes('style')).toContain('height: 500px');
    expect(wrapper.findAll('tbody tr').length).toBeLessThan(300);
  });

  it('表に収まる行数では仮想スクロールにせず、全行を回答の順のまま描画して高さの上限だけを付ける', async () => {
    const wrapper = await mountNumberResult(3);

    expect(wrapper.find('.base-datatable-virtual').exists()).toBe(false);
    expect(wrapper.find('.base-datatable-table-container').attributes('style')).toContain('max-height: 500px');
    expect(wrapper.findAll('tbody tr').map((tr) => tr.find('td').text())).toEqual(['3', '2', '1']);
  });
});
