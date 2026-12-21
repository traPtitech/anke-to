import { ref } from 'vue';
import { expect, it } from 'vitest';
import { sampleQuestionnaire, sampleResponse } from '~/test/fixtures';
import { useQuestionnaireResult } from './use-questionnaire-result';

const base = { description: '', is_required: false, created_at: '2026-01-01T00:00:00Z' };

it('下書きと未回答の設問を除いて集計し、回答や設問が変わると追従する', () => {
  const questionnaire = ref(
    sampleQuestionnaire({
      questions: [
        { ...base, question_id: 1, question_type: 'Text', title: '一言' },
        { ...base, question_id: 2, question_type: 'Text', title: '補足' },
      ],
    }),
  );
  const responses = ref([
    sampleResponse({
      response_id: 1,
      is_draft: true,
      body: [{ question_id: 1, question_type: 'Text', answer: '下書き' }],
    }),
    sampleResponse({
      response_id: 2,
      is_draft: false,
      body: [{ question_id: 1, question_type: 'Text', answer: '一次' }],
    }),
    sampleResponse({ response_id: 3, is_draft: false, body: [] }),
  ]);

  const { results } = useQuestionnaireResult(questionnaire, responses);

  expect(results.value.map((result) => result.responses.map((response) => response.answer))).toEqual([['一次'], []]);

  responses.value = [
    ...responses.value,
    sampleResponse({
      response_id: 4,
      is_draft: false,
      body: [{ question_id: 1, question_type: 'Text', answer: '二次' }],
    }),
  ];
  expect(results.value[0]?.responses.map((response) => response.answer)).toEqual(['一次', '二次']);

  questionnaire.value = { ...questionnaire.value, questions: [] };
  expect(results.value).toEqual([]);
});
