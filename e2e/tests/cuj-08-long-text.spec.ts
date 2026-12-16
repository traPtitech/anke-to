import type { Page } from '@playwright/test';
import { test, expect } from '../fixtures/test';
import { createQuestionnaireViaApi, postResponseViaApi, uniqueTag } from '../helpers/api';

// 長い連続文字列はスペースで区切られないため、折り返し CSS が無いと要素幅やページ幅を押し広げる
const longToken = (prefix: string, length = 120) => `${prefix}-${'X'.repeat(length)}`;

const expectNoPageOverflow = async (page: Page) => {
  const metrics = await page.evaluate(() => {
    const root = document.documentElement;
    const main = document.getElementById('app-main');
    return {
      documentOverflow: root.scrollWidth - root.clientWidth,
      mainOverflow: main ? main.scrollWidth - main.clientWidth : 0,
    };
  });
  expect(metrics.documentOverflow).toBeLessThanOrEqual(0);
  expect(metrics.mainOverflow).toBeLessThanOrEqual(0);
};

const expectTextFits = async (page: Page, selector: string, expectedTexts?: string[]) => {
  const locator = page.locator(selector);
  await expect(locator.first()).toBeVisible();
  if (expectedTexts) {
    const texts = await locator.allTextContents();
    for (const expectedText of expectedTexts) {
      expect(texts.some((text) => text.includes(expectedText))).toBe(true);
    }
  }

  const layouts = await locator.evaluateAll((elements) =>
    elements.map((element) => {
      const rect = element.getBoundingClientRect();
      const root = document.documentElement;
      return {
        text: (element.textContent ?? '').replace(/\s+/g, ' ').trim(),
        clientWidth: element.clientWidth,
        scrollWidth: element.scrollWidth,
        left: rect.left,
        right: rect.right,
        viewportWidth: root.clientWidth,
      };
    }),
  );

  for (const layout of layouts) {
    expect(layout.scrollWidth, `${selector} "${layout.text}" scrollWidth`).toBeLessThanOrEqual(
      layout.clientWidth + 1,
    );
    expect(layout.left, `${selector} "${layout.text}" left`).toBeGreaterThanOrEqual(-0.5);
    expect(layout.right, `${selector} "${layout.text}" right`).toBeLessThanOrEqual(layout.viewportWidth + 0.5);
  }
};

test.describe('CUJ-08: Long text layout at narrow viewports', () => {
  test('survey detail, response form, and response detail fit long continuous text at 320 and 375px', async ({
    asUser,
    apiForUser,
  }) => {
    const aliceApi = await apiForUser('alice');
    const bobApi = await apiForUser('bob');

    const surveyTitle = longToken('SurveyTitle');
    const textQuestionTitle = longToken('QuestionTitle', 140);
    const singleChoiceTitle = '単一選択の設問';
    const multipleChoiceTitle = '複数選択の設問';
    const scaleTitle = '評価の設問';
    const longSingleOption = longToken('SingleOption', 140);
    const longMultipleOption = longToken('MultipleOption', 140);
    const minLabel = longToken('MinLabel', 100);
    const maxLabel = longToken('MaxLabel', 100);

    const created = await createQuestionnaireViaApi(aliceApi, {
      title: surveyTitle,
      description: '長文レイアウト確認用',
      is_duplicate_answer_allowed: true,
      response_viewable_by: 'anyone',
      target: { users: [], groups: [] },
      admin: { users: ['alice'], groups: [] },
      questions: [
        {
          question_type: 'Text',
          title: textQuestionTitle,
          description: '',
          is_required: true,
        },
        {
          question_type: 'SingleChoice',
          title: singleChoiceTitle,
          description: '',
          is_required: true,
          options: [longSingleOption, '選択肢B'],
        },
        {
          question_type: 'MultipleChoice',
          title: multipleChoiceTitle,
          description: '',
          is_required: true,
          options: [longMultipleOption, '選択肢C'],
        },
        {
          question_type: 'Scale',
          title: scaleTitle,
          description: '',
          is_required: true,
          min_value: 0,
          max_value: 5,
          min_label: minLabel,
          max_label: maxLabel,
        },
      ],
    });

    const [textQuestion, singleQuestion, multipleQuestion, scaleQuestion] = created.questions;
    const response = await postResponseViaApi(bobApi, created.questionnaire_id, [
      { question_id: textQuestion!.question_id, question_type: 'Text', answer: '短文の回答' },
      {
        question_id: singleQuestion!.question_id,
        question_type: 'SingleChoice',
        answer: longSingleOption,
      },
      {
        question_id: multipleQuestion!.question_id,
        question_type: 'MultipleChoice',
        answer: [longMultipleOption, '選択肢C'],
      },
      { question_id: scaleQuestion!.question_id, question_type: 'Scale', answer: 3 },
    ]);

    const { page } = await asUser('bob');

    for (const width of [320, 375]) {
      await page.setViewportSize({ width, height: 800 });

      // アンケート詳細: 見出しとサイドバーのチップが画面幅に収まる
      await page.goto(`/questionnaires/${created.questionnaire_id}`);
      await expect(page.locator('.detail-title-area h1')).toHaveText(surveyTitle);
      await expectNoPageOverflow(page);
      await expectTextFits(page, '.detail-title-area h1');
      await expectTextFits(page, '.detail-sidebar .attribute-chip');
      await expectTextFits(page, '.detail-sidebar .ui-chip');

      // 回答フォーム: 見出し・設問タイトル・選択肢・Scale の端ラベルが折り返して収まる
      await page.goto(`/questionnaires/${created.questionnaire_id}/responses/new`);
      await expect(page.locator('.response-form-title')).toHaveText(surveyTitle);
      await expect(page.locator('.question-element-container')).toHaveCount(4);
      await expectNoPageOverflow(page);
      await expectTextFits(page, '.response-form-title');
      await expectTextFits(page, '.question-element-title', [textQuestionTitle]);
      await expectTextFits(page, '.question-element-single-choice-label', [longSingleOption]);
      await expectTextFits(page, '.question-element-multiple-choice-label', [longMultipleOption]);
      await expectTextFits(page, '.scale-edge-label', [minLabel, maxLabel]);
      await expectTextFits(page, '.meta-chip');
      await expectTextFits(page, '.question-element-type-chip');

      // 回答詳細: 見出し・設問タイトル・回答チップ・Scale の回答表示が収まる
      await page.goto(`/responses/${response.response_id}`);
      await expect(page.locator('.response-detail-title')).toHaveText(surveyTitle);
      await expect(page.locator('.question-element-container')).toHaveCount(4);
      await expectNoPageOverflow(page);
      await expectTextFits(page, '.response-detail-title');
      await expectTextFits(page, '.question-element-title', [textQuestionTitle]);
      await expectTextFits(page, '.answer-chip', [longSingleOption, longMultipleOption]);
      await expectTextFits(page, '.response-detail-respondent-row .ui-chip');
      await expectTextFits(page, '.scale-answer-sub', [minLabel, maxLabel]);
    }
  });
});
