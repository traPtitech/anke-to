import { test, expect } from '../fixtures/test';
import { createQuestionnaireViaApi, uniqueTag } from '../helpers/api';
import { answers, question } from '../helpers/builders';

test.describe('CUJ-03: Response Full Lifecycle', () => {
  test('bob validates, saves draft, hits existing-draft prompt, submits, clears optional answers, cannot revert to draft, and deletes response', async ({
    asUser,
    apiForUser,
  }) => {
    const aliceApi = await apiForUser('alice');
    const created = await createQuestionnaireViaApi(aliceApi, {
      title: uniqueTag('春合宿 事後アンケート'),
      description: '合宿のふりかえりにご協力ください。',
      target: { users: ['bob'], groups: [] },
      questions: [
        question.text('合宿をひとことで', { required: true, maxLength: 1500 }),
        question.textLong('ふりかえり', { required: true, maxLength: 1200 }),
        question.number('平均の睡眠時間 (時間)', { required: true, min: 0.5, max: 10.5 }),
        question.single('次回の合宿', ['また行く', '今回限り']),
        question.multiple('良かった企画', ['ハッカソン', 'LT会', 'BBQ']),
        question.scale('宿の満足度', [0, 5], { minLabel: '不満', maxLabel: '満足' }),
      ],
    });
    // 必須の設問だけに答えた、送信できるはずの回答
    const requiredOnly = answers(created, {
      合宿をひとことで: '別の端末から送った回答',
      ふりかえり: '別の端末から送った回答',
      '平均の睡眠時間 (時間)': 6,
    });

    const bob = await asUser('bob');
    const { page } = bob;

    await page.goto(`/questionnaires/${created.questionnaire_id}`);
    await page.getByRole('link', { name: '回答する' }).click();
    await expect(page).toHaveURL(new RegExp(`/questionnaires/${created.questionnaire_id}/responses/new$`));

    const qEls = page.locator('.question-element-container');
    await expect(qEls).toHaveCount(6);
    const field = (title: string) => qEls.filter({ hasText: title });
    const oneLine = field('合宿をひとことで');
    const review = field('ふりかえり');
    const sleep = field('平均の睡眠時間');
    const nextCamp = field('次回の合宿');
    const events = field('良かった企画');
    const lodging = field('宿の満足度');

    await expect(oneLine.locator('.question-element-hint')).toContainText('最大 1500 文字');
    await expect(review.locator('.question-element-hint')).toContainText('最大 1200 文字');
    await expect(sleep.locator('.question-element-hint')).toContainText('0.5');
    await expect(sleep.locator('.question-element-hint')).toContainText('10.5');

    const submitBtn = page.getByRole('button', { name: '送信' });
    await expect(submitBtn).toBeDisabled();

    await oneLine.locator('input').fill('a'.repeat(1501));
    await expect(oneLine.locator('.error-message')).toContainText('1500文字以内');

    await sleep.locator('input').fill('0.4');
    await sleep.locator('input').blur();
    await expect(sleep.locator('.error-message')).toContainText('0.5以上');
    await expect(submitBtn).toBeDisabled();

    const multilineLongText = `${'夜のLT会で初めて発表した。\n'.repeat(40)}${'あ'.repeat(600)}`;
    expect(multilineLongText.length).toBeGreaterThan(1050);
    expect(multilineLongText.length).toBeLessThanOrEqual(1200);

    await oneLine.locator('input').fill('星がきれいだった');
    await review.locator('textarea').fill(multilineLongText);
    await sleep.locator('input').fill('3.25');
    await sleep.locator('input').blur();

    await nextCamp.locator('label', { hasText: 'また行く' }).click();
    await events.locator('label', { hasText: 'ハッカソン' }).click();
    await events.locator('label', { hasText: 'BBQ' }).click();
    await lodging.locator('.base-rating-option').first().click();

    await expect(submitBtn).toBeEnabled();

    await page.getByRole('button', { name: '一時保存' }).click();
    await expect(page).toHaveURL(/\/responses\/\d+\/edit$/);
    const responseId = Number(new URL(page.url()).pathname.split('/')[2]);

    const dupDraftPost = await bob.api.post(`/api/questionnaires/${created.questionnaire_id}/responses`, {
      data: { is_draft: false, body: requiredOnly },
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
    await expect(mainArea).toContainText('星がきれいだった');
    await expect(mainArea).toContainText('夜のLT会で初めて発表した。');
    await expect(mainArea).toContainText('3.25');
    await expect(mainArea).toContainText('また行く');
    await expect(mainArea).toContainText('ハッカソン');
    await expect(mainArea).toContainText('0 / 5');

    await page.goto(`/responses/${responseId}/edit`);
    await expect(page.getByRole('button', { name: '下書きに戻す' })).toHaveCount(0);
    await expect(page.getByRole('button', { name: '一時保存' })).toHaveCount(0);

    const dupSubmittedPost = await bob.api.post(`/api/questionnaires/${created.questionnaire_id}/responses`, {
      data: { is_draft: false, body: requiredOnly },
    });
    expect(dupSubmittedPost.status()).toBe(409);

    const revertRes = await bob.api.patch(`/api/responses/${responseId}`, {
      data: { questionnaire_id: created.questionnaire_id, is_draft: true, body: requiredOnly },
    });
    expect(revertRes.status()).toBe(400);

    await nextCamp.locator('.question-answer-clear-button').click();
    await lodging.locator('.question-answer-clear-button').click();
    await page.getByRole('button', { name: '送信' }).click();
    await expect(page).toHaveURL(new RegExp(`/responses/${responseId}$`));

    await expect(nextCamp.locator('.answer-empty')).toContainText('(未回答)');
    await expect(lodging.locator('.answer-empty')).toContainText('(未回答)');
    await expect(lodging).not.toContainText('0 / 5');

    await page.goto(`/questionnaires/${created.questionnaire_id}`);
    page.once('dialog', (dialog) => dialog.accept());
    await page.locator('.my-responses-container button[aria-label="削除する"]').click();
    await expect(page.locator('.my-responses-container')).toContainText('まだ回答していません');
    const answerLink = page.getByRole('link', { name: '回答する' });
    await expect(answerLink).not.toHaveAttribute('aria-disabled', 'true');
  });
});
