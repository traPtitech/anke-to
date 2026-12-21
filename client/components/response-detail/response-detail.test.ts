// @vitest-environment nuxt
import { mountSuspended } from '@nuxt/test-utils/runtime';
import { afterEach, expect, it, vi } from 'vitest';
import { nextTick } from 'vue';
import { sampleQuestionnaire, sampleResponse } from '~/test/fixtures';
import ResponseDetail from './response-detail.vue';

const global = {
  stubs: { MarkdownBlock: true, Icon: true, UserChip: { props: ['username'], template: '<span>{{username}}</span>' } },
};
afterEach(() => {
  vi.useRealTimers();
});

it('個別回答を切り替えたとき、前の回答者の本文を新しい回答者の下に残さない', async () => {
  const questionnaire = sampleQuestionnaire();
  const wrapper = await mountSuspended(ResponseDetail, {
    props: { questionnaire, response: sampleResponse({ is_draft: false }), showEditAction: false },
    global,
  });
  expect(wrapper.text()).toContain('alice');
  expect(wrapper.text()).toContain('下書き本文');
  expect(wrapper.text()).not.toContain('編集する');
  await wrapper.setProps({
    response: sampleResponse({
      response_id: 100,
      respondent: 'bob',
      is_draft: false,
      body: [{ question_id: 1, question_type: 'Text', answer: '新しい回答' }],
    }),
  });
  expect(wrapper.text()).toContain('bob');
  expect(wrapper.text()).toContain('新しい回答');
  expect(wrapper.text()).not.toContain('下書き本文');
  await wrapper.setProps({
    response: sampleResponse({ response_id: 101, respondent: undefined, is_draft: false, body: [] }),
  });
  expect(wrapper.text()).not.toContain('新しい回答');
  expect(wrapper.text()).not.toContain('bob');
  wrapper.unmount();
});

it('締切が延長されたら古い締切では編集を止めず、新しい締切後に止める', async () => {
  vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout', 'Date'] });
  const start = Date.now();
  const due = (ms: number) => sampleQuestionnaire({ response_due_date_time: new Date(start + ms).toISOString() });
  const wrapper = await mountSuspended(ResponseDetail, {
    props: { questionnaire: due(1000), response: sampleResponse() },
    global,
  });
  await wrapper.setProps({ questionnaire: due(5000) });
  vi.advanceTimersByTime(2000);
  await nextTick();
  expect(wrapper.text()).toContain('回答を続ける');
  vi.advanceTimersByTime(3001);
  await nextTick();
  expect(wrapper.text()).not.toContain('回答を続ける');
  expect(wrapper.text()).toContain('回答期限を過ぎている');
  wrapper.unmount();
});
