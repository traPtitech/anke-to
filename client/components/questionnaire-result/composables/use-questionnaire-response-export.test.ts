import { expect, it } from 'vitest';
import { sampleQuestionnaire, sampleResponse } from '~/test/fixtures';
import { useQuestionnaireResponseExport } from './use-questionnaire-response-export';

const base = { description: '', is_required: false, created_at: '2026-01-01T00:00:00Z' };
const questionnaire = sampleQuestionnaire({
  questions: [
    { ...base, question_id: 1, question_type: 'Text', title: '備考' },
    { ...base, question_id: 2, question_type: 'Number', title: '人数' },
    { ...base, question_id: 3, question_type: 'MultipleChoice', title: '曜日', options: ['月', '火'] },
  ],
});
const responses = [
  sampleResponse({
    is_draft: false,
    body: [
      { question_id: 3, question_type: 'MultipleChoice', answer: ['月', '火'] },
      { question_id: 2, question_type: 'Number', answer: 0 },
      { question_id: 1, question_type: 'Text', answer: 'A,"B"\rC|D' },
    ],
  }),
  sampleResponse({
    response_id: 100,
    respondent: 'bob',
    is_draft: false,
    body: [
      { question_id: 2, question_type: 'Number', answer: 3 },
      { question_id: 3, question_type: 'MultipleChoice', answer: ['火'] },
    ],
  }),
];

it('集計から下書きを除き、複数選択の票数と回答者数を区別する', () => {
  const { createPreviewText } = useQuestionnaireResponseExport({
    questionnaire,
    responses: [...responses, sampleResponse({ response_id: 101 })],
  });
  const { summary } = JSON.parse(createPreviewText({ target: 'summary', format: 'json' }));
  expect(summary).toMatchObject({
    response_count: 2,
    questions: [
      { response_count: 1, samples: ['A,"B"\rC|D'] },
      { response_count: 2, min: 0, max: 3, average: 1.5 },
      { response_count: 2, option_counts: { 月: 1, 火: 2 } },
    ],
  });
  const csv = createPreviewText({ target: 'summary', format: 'csv' });
  expect(csv).toContain('2,人数,Number,2,average,1.50');
  expect(csv).toContain('3,曜日,MultipleChoice,2,option:火,2');
  const md = createPreviewText({ target: 'summary', format: 'md' });
  expect(md).toContain('| 月 | 1 | 50.00% | alice |');
  expect(md).toContain('| 火 | 2 | 100.00% | alice, bob |');
  expect(md).not.toContain('下書き本文');
});

it('回答順が異なっても設問順に並べ、未回答と数値の0を区別する', () => {
  const { createPreviewText } = useQuestionnaireResponseExport({ questionnaire, responses });
  const csv = createPreviewText({ target: 'responses', format: 'csv' });
  expect(csv).toContain('false,"A,""B""\rC|D",0,月 / 火');
  expect(csv).toContain('false,,3,火');
  const md = createPreviewText({ target: 'responses', format: 'md' });
  expect(md).toContain('A,"B"<br>C\\|D | 0 | 月 / 火');
  const json = JSON.parse(createPreviewText({ target: 'responses', format: 'json' }));
  expect(json.responses[0].answers).toEqual(responses[0].body);
});

it('復帰文字だけの改行でもCSVの回答が別レコードに分かれない', () => {
  const { createPreviewText } = useQuestionnaireResponseExport({
    questionnaire,
    responses: [
      sampleResponse({ is_draft: false, body: [{ question_id: 1, question_type: 'Text', answer: '上\r下' }] }),
    ],
  });
  expect(createPreviewText({ target: 'responses', format: 'csv' })).toContain('"上\r下"');
});

it('未回答の任意設問があっても回答率の分母はその設問に回答した人数にする', () => {
  const questionnaireWithOptionalChoice = sampleQuestionnaire({
    questions: [
      { ...base, question_id: 1, question_type: 'SingleChoice', title: '部屋', options: ['和室', '洋室'] },
      { ...base, question_id: 2, question_type: 'Text', title: '備考' },
    ],
  });
  const partialResponses = [
    sampleResponse({
      response_id: 1,
      is_draft: false,
      respondent: 'alice',
      body: [{ question_id: 1, question_type: 'SingleChoice', answer: '和室' }],
    }),
    sampleResponse({
      response_id: 2,
      is_draft: false,
      respondent: 'bob',
      body: [{ question_id: 2, question_type: 'Text', answer: '未回答' }],
    }),
  ];
  const { createPreviewText } = useQuestionnaireResponseExport({
    questionnaire: questionnaireWithOptionalChoice,
    responses: partialResponses,
  });

  expect(createPreviewText({ target: 'summary', format: 'md' })).toContain('| 和室 | 1 | 100.00% | alice |');
  const { summary } = JSON.parse(createPreviewText({ target: 'summary', format: 'json' }));
  expect(summary.response_count).toBe(2);
  expect(summary.questions[0].response_count).toBe(1);
});

it('Markdown の表でバックスラッシュを含む回答のエスケープが壊れない', () => {
  const { createPreviewText } = useQuestionnaireResponseExport({
    questionnaire,
    responses: [
      sampleResponse({
        is_draft: false,
        body: [{ question_id: 1, question_type: 'Text', answer: 'a\\|b' }],
      }),
    ],
  });
  const row = String.raw`a\\\|b`;
  expect(createPreviewText({ target: 'summary', format: 'md' })).toContain(row);
  expect(createPreviewText({ target: 'responses', format: 'md' })).toContain(row);
});

it('回答が空でも各形式を出力でき、指定した出力日時をそのまま使う', () => {
  const { createPreviewText } = useQuestionnaireResponseExport({ questionnaire, responses: [] });
  const exportedAt = '2026-02-03T04:05:06.000Z';

  expect(createPreviewText({ target: 'summary', format: 'md' })).toContain('| 回答なし | 0 | 0.00% | - |');
  expect(createPreviewText({ target: 'summary', format: 'csv' })).toContain(
    'question_id,title,question_type,response_count,metric_key,metric_value',
  );
  const summaryJson = JSON.parse(createPreviewText({ target: 'summary', format: 'json' }, exportedAt));
  expect(summaryJson.exported_at).toBe(exportedAt);
  expect(summaryJson.summary.response_count).toBe(0);

  expect(createPreviewText({ target: 'responses', format: 'json' }, exportedAt)).toContain(exportedAt);
  expect(createPreviewText({ target: 'responses', format: 'md' }, exportedAt)).toContain(`- 出力日時: ${exportedAt}`);
});
