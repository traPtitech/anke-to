import { expect, test } from '../fixtures/test';
import { createQuestionnaireViaApi, postResponseViaApi, uniqueTag } from '../helpers/api';
import { answers, question } from '../helpers/builders';

test('回答者限定の集計は最後の提出を消した時点で閲覧できなくなる', async ({ asUser, apiForUser }) => {
  const survey = await createQuestionnaireViaApi(await apiForUser('alice'), {
    title: uniqueTag('LT 会の発表申し込み'),
    target: { users: ['bob'], groups: [] },
    questions: [question.text('発表題目', { required: true })],
    response_viewable_by: 'respondents',
    is_duplicate_answer_allowed: true,
  });
  const { page, api } = await asUser('bob');
  for (const title of ['型で防ぐ不具合', '設問設計のコツ']) {
    await postResponseViaApi(api, survey.questionnaire_id, answers(survey, { 発表題目: title }));
  }
  const result = page.getByRole('link', { name: '結果を見る' });
  const remove = page.getByRole('button', { name: '削除する' });
  for (const count of [2, 1, 0]) {
    await page.goto(`/explorer?search=${encodeURIComponent(survey.title)}`);
    await page.locator('.tab-row button', { hasText: count ? '回答済み' : '未回答' }).click();
    await page.getByRole('link', { name: survey.title }).click();
    await expect(result).toBeVisible();
    await expect(remove).toHaveCount(count);
    const responses = await api.get(`/api/questionnaires/${survey.questionnaire_id}/responses`);
    expect(responses.status()).toBe(count ? 200 : 403);
    if (!count) {
      await expect(result).toHaveAttribute('aria-disabled', 'true');
      break;
    }
    await expect(result).not.toHaveAttribute('aria-disabled', 'true');
    page.once('dialog', (dialog) => dialog.accept());
    await remove.first().click();
    await expect(remove).toHaveCount(count - 1);
  }
});
