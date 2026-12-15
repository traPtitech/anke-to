import { test, expect } from '../fixtures/test';
import { createQuestionnaireViaApi, getWebhooks, uniqueTag, waitForWebhooksMatching } from '../helpers/api';
import type { Locator, Page } from '@playwright/test';

const selectMultiOption = async (page: Page, trigger: Locator, optionText: string) => {
  await trigger.click();
  const overlay = page.locator('.base-multiselect-overlay').last();
  await expect(overlay).toBeVisible();
  const filterInput = overlay.locator('input.base-multiselect-filter');
  await filterInput.fill(optionText);
  const option = overlay.locator('[role="option"]').filter({ hasText: new RegExp(`^\\s*@?${optionText}\\s*$`) }).first();
  await option.click();
  await page.keyboard.press('Escape');
  await expect(overlay).toBeHidden();
};

test.describe('CUJ-02: Questionnaire Draft, Edit, Re-save, Unpublish Guard, Duplicate & Anonymous Lock', () => {
  test('draft creation sends no webhook, double draft save preserves ids/constraints, dirty guard works, publish notifies once, duplicate resets admin to me', async ({
    asUser,
    apiForUser,
  }) => {
    const alice = await asUser('alice');
    const { page } = alice;

    await page.goto('/questionnaires/new');
    const draftTitle = uniqueTag('CUJ02 下書き→公開');
    await page.getByPlaceholder('タイトル (必須)').fill(draftTitle);
    await page.getByPlaceholder('説明').fill('初期下書き説明');
    await page.getByRole('button', { name: '1行テキスト' }).click();
    await page.locator('.question-card').nth(0).getByPlaceholder('質問 (必須)').fill('既存短文');

    const [postDraftRes] = await Promise.all([
      page.waitForResponse((res) => res.url().endsWith('/api/questionnaires') && res.request().method() === 'POST'),
      page.getByRole('button', { name: '一時保存' }).click(),
    ]);
    expect(postDraftRes.status()).toBe(201);
    await expect(page).toHaveURL(/\/questionnaires\/\d+\/edit$/);
    const questionnaireId = Number(new URL(page.url()).pathname.split('/')[2]);

    const hooksAfterDraft = await getWebhooks();
    expect(hooksAfterDraft.filter((w) => w.message.includes(draftTitle))).toHaveLength(0);

    const dueSwitch = page.getByRole('switch', { name: '設定する' });
    if (!(await dueSwitch.isChecked())) {
      await dueSwitch.click();
    }
    await page.getByRole('button', { name: '1週間後' }).click();
    const targetSection = page.locator('.form-element').filter({ has: page.locator('.form-label', { hasText: /^対象者$/ }) });
    await selectMultiOption(page, targetSection.locator('.base-multiselect').nth(1), 'traP');

    await page.getByRole('button', { name: '1行テキスト' }).click();
    const addedText = page.locator('.question-card').nth(1);
    await addedText.getByPlaceholder('質問 (必須)').fill('追加短文1500');
    await addedText.getByPlaceholder('最大文字数 (任意)').fill('1500');
    await addedText.getByPlaceholder('最大文字数 (任意)').blur();

    await page.getByRole('button', { name: '数値' }).click();
    const addedNum = page.locator('.question-card').nth(2);
    await addedNum.getByPlaceholder('質問 (必須)').fill('追加数値範囲');
    await addedNum.getByPlaceholder('最小値 (任意)').fill('2');
    await addedNum.getByPlaceholder('最小値 (任意)').blur();
    await addedNum.getByPlaceholder('最大値 (任意)').fill('8');
    await addedNum.getByPlaceholder('最大値 (任意)').blur();

    const saveDraftBtn = page.getByRole('button', { name: '一時保存' });
    const [firstPatchRes] = await Promise.all([
      page.waitForResponse(
        (res) => res.url().endsWith(`/api/questionnaires/${questionnaireId}`) && res.request().method() === 'PATCH',
      ),
      saveDraftBtn.click(),
    ]);
    expect(firstPatchRes.status()).toBe(200);
    await expect(page.locator('.base-toast-message', { hasText: 'アンケートを一時保存しました' }).first()).toBeVisible();

    const afterFirstRes = await alice.api.get(`/api/questionnaires/${questionnaireId}`);
    expect(afterFirstRes.status()).toBe(200);
    const afterFirstJson = (await afterFirstRes.json()) as { questions: Array<{ question_id: number }> };
    const firstQuestionIds = afterFirstJson.questions.map((q) => q.question_id);
    expect(firstQuestionIds).toHaveLength(3);
    expect(firstQuestionIds.every((id) => id > 0)).toBe(true);

    const [secondPatchRes] = await Promise.all([
      page.waitForResponse(
        (res) => res.url().endsWith(`/api/questionnaires/${questionnaireId}`) && res.request().method() === 'PATCH',
      ),
      saveDraftBtn.click(),
    ]);
    expect(secondPatchRes.status()).toBe(200);
    const afterSecondRes = await alice.api.get(`/api/questionnaires/${questionnaireId}`);
    expect(afterSecondRes.status()).toBe(200);
    const afterSecondJson = (await afterSecondRes.json()) as { questions: Array<{ question_id: number }> };
    expect(afterSecondJson.questions.map((q) => q.question_id)).toEqual(firstQuestionIds);

    await page.reload();
    await expect(page.locator('.question-card')).toHaveCount(3);
    await expect(page.locator('.question-card').nth(1).getByPlaceholder('質問 (必須)')).toHaveValue('追加短文1500');
    await expect(page.locator('.question-card').nth(1).getByPlaceholder('最大文字数 (任意)')).toHaveAttribute('aria-valuenow', '1500');
    await expect(page.locator('.question-card').nth(2).getByPlaceholder('最小値 (任意)')).toHaveAttribute('aria-valuenow', '2');
    await expect(page.locator('.question-card').nth(2).getByPlaceholder('最大値 (任意)')).toHaveAttribute('aria-valuenow', '8');
    await expect(targetSection).toContainText('traP');

    const dirtyTitle = `${draftTitle}-dirty`;
    await page.getByPlaceholder('タイトル (必須)').fill(dirtyTitle);
    page.once('dialog', (dialog) => dialog.dismiss());
    await page.getByRole('link', { name: 'anke-to home' }).click();
    await expect(page).toHaveURL(new RegExp(`/questionnaires/${questionnaireId}/edit$`));
    await expect(page.getByPlaceholder('タイトル (必須)')).toHaveValue(dirtyTitle);

    await page.getByPlaceholder('タイトル (必須)').fill(draftTitle);
    await page.getByRole('button', { name: '送信' }).click();
    await expect(page).toHaveURL(new RegExp(`/questionnaires/${questionnaireId}$`));

    const hooksOnPublish = await waitForWebhooksMatching((w) => w.message.includes(draftTitle), 1);
    expect(hooksOnPublish).toHaveLength(1);
    expect(hooksOnPublish[0]?.validSignature).toBe(true);

    await page.getByRole('link', { name: '編集する' }).click();
    await expect(page).toHaveURL(new RegExp(`/questionnaires/${questionnaireId}/edit$`));

    await expect(page.getByRole('button', { name: '一時保存' })).toHaveCount(0);
    await expect(page.getByRole('button', { name: '下書きに戻す' })).toBeVisible();

    const updatedTitle = `${draftTitle}-編集済`;
    await page.getByPlaceholder('タイトル (必須)').fill(updatedTitle);
    await page.locator('.question-card').nth(2).getByTitle('質問を削除').click();
    const [reEditRes] = await Promise.all([
      page.waitForResponse(
        (res) => res.url().endsWith(`/api/questionnaires/${questionnaireId}`) && res.request().method() === 'PATCH',
      ),
      page.getByRole('button', { name: '送信' }).click(),
    ]);
    expect(reEditRes.status()).toBe(200);
    await expect(page).toHaveURL(new RegExp(`/questionnaires/${questionnaireId}$`));
    await expect(page.locator('h1')).toHaveText(updatedTitle);

    const hooksAfterEdit = await getWebhooks();
    expect(
      hooksAfterEdit.filter((w) => w.message.includes(`/questionnaires/${questionnaireId})`) || w.message.includes(updatedTitle)),
    ).toHaveLength(1);

    const bob = await asUser('bob');
    await bob.page.goto(`/questionnaires/${questionnaireId}`);
    await bob.page.getByRole('button', { name: 'コピーして新しいアンケートを作る' }).click();
    await expect(bob.page).toHaveURL(/\/questionnaires\/new$/);
    await expect(bob.page.getByPlaceholder('タイトル (必須)')).toHaveValue(updatedTitle);
    await expect(bob.page.locator('.question-card')).toHaveCount(2);
    const dupAdminSection = bob.page
      .locator('.form-element')
      .filter({ has: bob.page.locator('.form-label', { hasText: /^管理者$/ }) });
    await expect(dupAdminSection).toContainText('bob');
    await expect(dupAdminSection).not.toContainText('alice');

    const dupTitle = uniqueTag('CUJ02 複製版');
    await bob.page.getByPlaceholder('タイトル (必須)').fill(dupTitle);
    await bob.page.getByRole('button', { name: '送信' }).click();
    await expect(bob.page).toHaveURL(/\/questionnaires\/\d+$/);
    const dupId = Number(new URL(bob.page.url()).pathname.split('/').pop());
    expect(dupId).not.toBe(questionnaireId);

    const bobApi = await apiForUser('bob');
    const dupRes = await bobApi.get(`/api/questionnaires/${dupId}`);
    expect(dupRes.status()).toBe(200);
    const dupJson = (await dupRes.json()) as { admins: string[]; admin: { users: string[]; groups: string[] } };
    expect(dupJson.admins).toEqual(['bob']);
    expect(dupJson.admin).toEqual({ users: ['bob'], groups: [] });
  });

  test('anonymous lock disables checkbox in edit UI and API rejects switching is_anonymous back to false with 405', async ({
    asUser,
  }) => {
    const alice = await asUser('alice');
    const title = uniqueTag('CUJ02 匿名ロック');
    const created = await createQuestionnaireViaApi(alice.api, {
      title,
      is_anonymous: true,
    });

    await alice.page.goto(`/questionnaires/${created.questionnaire_id}/edit`);
    const anonCheckbox = alice.page.locator('label:has-text("匿名回答") input[type="checkbox"]');
    await expect(anonCheckbox).toBeChecked();
    await expect(anonCheckbox).toBeDisabled();
    await expect(alice.page.locator('.anonymous-warning')).toContainText('一度匿名回答にしたアンケートは、公開回答に変更できません');

    const patchRes = await alice.api.patch(`/api/questionnaires/${created.questionnaire_id}`, {
      data: {
        questionnaire_id: created.questionnaire_id,
        title: created.title,
        description: created.description,
        response_due_date_time: created.response_due_date_time,
        response_viewable_by: created.response_viewable_by,
        is_anonymous: false,
        is_duplicate_answer_allowed: created.is_duplicate_answer_allowed,
        is_published: true,
        target: created.target,
        admin: created.admin,
        questions: created.questions,
      },
    });
    expect(patchRes.status()).toBe(405);
  });
});
