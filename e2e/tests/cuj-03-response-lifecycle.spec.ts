import { test, expect } from '../fixtures/test';
import { createQuestionnaireViaApi, futureIso, uniqueTag } from '../helpers/api';

test.describe('CUJ-03: Response Full Lifecycle', () => {
  test('bob validates, saves draft, hits existing-draft prompt, submits, clears optional answers, cannot revert to draft, and deletes response', async ({
    asUser,
    apiForUser,
  }) => {
    const aliceApi = await apiForUser('alice');
    const title = uniqueTag('CUJ03 回答ライフサイクル');
    const created = await createQuestionnaireViaApi(aliceApi, {
      title,
      description: '全6設問タイプテスト',
      response_due_date_time: futureIso(48),
      response_viewable_by: 'anyone',
      is_anonymous: false,
      is_duplicate_answer_allowed: false,
      is_published: true,
      target: { users: ['bob'], groups: [] },
      admin: { users: ['alice'], groups: [] },
      questions: [
        {
          question_type: 'Text',
          title: 'R1 短文必須',
          description: '最大1500文字',
          is_required: true,
          max_length: 1500,
        },
        {
          question_type: 'TextLong',
          title: 'R2 長文必須',
          description: '最大1200文字',
          is_required: true,
          max_length: 1200,
        },
        {
          question_type: 'Number',
          title: 'R3 数値必須',
          description: '小数可',
          is_required: true,
          min_value: 0.5,
          max_value: 10.5,
        },
        {
          question_type: 'SingleChoice',
          title: 'R4 単一任意',
          description: '',
          is_required: false,
          options: ['OptionA', 'OptionB'],
        },
        {
          question_type: 'MultipleChoice',
          title: 'R5 複数任意',
          description: '',
          is_required: false,
          options: ['Check1', 'Check2', 'Check3'],
        },
        {
          question_type: 'Scale',
          title: 'R6 目盛り任意',
          description: '0が選択できること',
          is_required: false,
          min_value: 0,
          max_value: 5,
          min_label: '最低',
          max_label: '最高',
        },
      ],
    });

    const bob = await asUser('bob');
    const { page } = bob;

    await page.goto(`/questionnaires/${created.questionnaire_id}`);
    await page.getByRole('link', { name: '回答する' }).click();
    await expect(page).toHaveURL(new RegExp(`/questionnaires/${created.questionnaire_id}/responses/new$`));

    const qEls = page.locator('.question-element-container');
    await expect(qEls).toHaveCount(6);

    await expect(qEls.nth(0).locator('.question-element-hint')).toContainText('最大 1500 文字');
    await expect(qEls.nth(1).locator('.question-element-hint')).toContainText('最大 1200 文字');
    await expect(qEls.nth(2).locator('.question-element-hint')).toContainText('0.5');
    await expect(qEls.nth(2).locator('.question-element-hint')).toContainText('10.5');

    const submitBtn = page.getByRole('button', { name: '送信' });
    await expect(submitBtn).toBeDisabled();

    await qEls.nth(0).locator('input').fill('a'.repeat(1501));
    await expect(qEls.nth(0).locator('.error-message')).toContainText('1500文字以内');

    await qEls.nth(2).locator('input').fill('0.4');
    await qEls.nth(2).locator('input').blur();
    await expect(qEls.nth(2).locator('.error-message')).toContainText('0.5以上');
    await expect(submitBtn).toBeDisabled();

    const multilineLongText = `${'一行目の長文テストです。\n'.repeat(40)}${'あ'.repeat(650)}`;
    expect(multilineLongText.length).toBeGreaterThan(1050);
    expect(multilineLongText.length).toBeLessThanOrEqual(1200);

    await qEls.nth(0).locator('input').fill('有効な短文回答');
    await qEls.nth(1).locator('textarea').fill(multilineLongText);
    await qEls.nth(2).locator('input').fill('3.25');
    await qEls.nth(2).locator('input').blur();

    await qEls.nth(3).locator('label', { hasText: 'OptionA' }).click();
    await qEls.nth(4).locator('label', { hasText: 'Check1' }).click();
    await qEls.nth(4).locator('label', { hasText: 'Check3' }).click();
    await qEls.nth(5).locator('.base-rating-option').nth(0).click();

    await expect(submitBtn).toBeEnabled();

    await page.getByRole('button', { name: '一時保存' }).click();
    await expect(page).toHaveURL(/\/responses\/\d+\/edit$/);
    const responseId = Number(new URL(page.url()).pathname.split('/')[2]);

    const dupDraftPost = await bob.api.post(`/api/questionnaires/${created.questionnaire_id}/responses`, {
      data: {
        is_draft: false,
        body: [
          { question_id: created.questions[0]!.question_id, question_type: 'Text', answer: 'dup-draft' },
          { question_id: created.questions[1]!.question_id, question_type: 'TextLong', answer: 'dup-draft' },
          { question_id: created.questions[2]!.question_id, question_type: 'Number', answer: 3.25 },
        ],
      },
    });
    expect(dupDraftPost.status()).toBe(409);

    await page.goto(`/questionnaires/${created.questionnaire_id}/responses/new`);
    await expect(page.getByText(/作成中の下書きがあります/)).toBeVisible();
    await page.getByRole('link', { name: '下書きの続きを書く' }).click();
    await expect(page).toHaveURL(new RegExp(`/responses/${responseId}/edit$`));

    await page.goto(`/questionnaires/${created.questionnaire_id}`);
    await expect(page.locator('.draft-chip')).toHaveText('下書き');
    await page.getByRole('link', { name: '下書きの続きを書く' }).click();
    await expect(page).toHaveURL(new RegExp(`/responses/${responseId}/edit$`));

    await page.getByRole('button', { name: '送信' }).click();
    await expect(page).toHaveURL(new RegExp(`/responses/${responseId}$`));
    const mainArea = page.locator('main');
    await expect(mainArea).toContainText('有効な短文回答');
    await expect(mainArea).toContainText('一行目の長文テストです。');
    await expect(mainArea).toContainText('3.25');
    await expect(mainArea).toContainText('OptionA');
    await expect(mainArea).toContainText('Check1');
    await expect(mainArea).toContainText('0 / 5');

    await page.goto(`/responses/${responseId}/edit`);
    await expect(page.getByRole('button', { name: '下書きに戻す' })).toHaveCount(0);
    await expect(page.getByRole('button', { name: '一時保存' })).toHaveCount(0);

    const dupSubmittedPost = await bob.api.post(`/api/questionnaires/${created.questionnaire_id}/responses`, {
      data: {
        is_draft: false,
        body: [
          { question_id: created.questions[0]!.question_id, question_type: 'Text', answer: 'dup-submitted' },
          { question_id: created.questions[1]!.question_id, question_type: 'TextLong', answer: 'dup-submitted' },
          { question_id: created.questions[2]!.question_id, question_type: 'Number', answer: 3.25 },
        ],
      },
    });
    expect(dupSubmittedPost.status()).toBe(409);

    const revertRes = await bob.api.patch(`/api/responses/${responseId}`, {
      data: {
        questionnaire_id: created.questionnaire_id,
        is_draft: true,
        body: [
          { question_id: created.questions[0]!.question_id, question_type: 'Text', answer: 'x' },
          { question_id: created.questions[1]!.question_id, question_type: 'TextLong', answer: 'y' },
          { question_id: created.questions[2]!.question_id, question_type: 'Number', answer: 3.25 },
        ],
      },
    });
    expect(revertRes.status()).toBe(400);

    const editEls = page.locator('.question-element-container');
    await editEls.nth(3).locator('.question-answer-clear-button').click();
    await editEls.nth(5).locator('.question-answer-clear-button').click();
    await page.getByRole('button', { name: '送信' }).click();
    await expect(page).toHaveURL(new RegExp(`/responses/${responseId}$`));

    const detailQuestions = page.locator('.question-element-container');
    await expect(detailQuestions.nth(3).locator('.answer-empty')).toContainText('(未回答)');
    await expect(detailQuestions.nth(5).locator('.answer-empty')).toContainText('(未回答)');
    await expect(detailQuestions.nth(5)).not.toContainText('0 / 5');

    await page.goto(`/questionnaires/${created.questionnaire_id}`);
    page.once('dialog', (dialog) => dialog.accept());
    await page.locator('.my-responses-container button[aria-label="削除する"]').click();
    await expect(page.locator('.my-responses-container')).toContainText('まだ回答していません');
    const answerLink = page.getByRole('link', { name: '回答する' });
    await expect(answerLink).not.toHaveAttribute('aria-disabled', 'true');
  });
});
