import { test, expect } from '../fixtures/test';
import { createQuestionnaireViaApi, futureIso, postResponseViaApi, uniqueTag } from '../helpers/api';

test.describe('CUJ-06: Close, Expiration, Questionnaire Deletion & Reminder Subscription', () => {
  test('reminder toggle persists per user, closing blocks new/edited responses, extending due date re-opens, and deleting cleans up questionnaire', async ({
    asUser,
    apiForUser,
  }) => {
    const aliceApi = await apiForUser('alice');
    const bobApi = await apiForUser('bob');

    const title = uniqueTag('CUJ06 締切削除リマインド');
    const created = await createQuestionnaireViaApi(aliceApi, {
      title,
      response_due_date_time: futureIso(48),
      target: { users: ['bob'], groups: [] },
      admin: { users: ['alice'], groups: [] },
      is_duplicate_answer_allowed: true,
    });
    const qId = created.questions[0]!.question_id;

    const bobResp = await postResponseViaApi(bobApi, created.questionnaire_id, [
      { question_id: qId, question_type: 'Text', answer: 'before-close' },
    ]);

    const bob = await asUser('bob');
    await bob.page.goto(`/questionnaires/${created.questionnaire_id}`);
    const bobSwitch = bob.page.getByRole('switch', { name: 'このアンケートに関するリマインドを受け取る' });
    await expect(bobSwitch).toBeChecked();
    await Promise.all([
      bob.page.waitForResponse(
        (res) =>
          res.url().endsWith(`/api/questionnaires/${created.questionnaire_id}/myRemindStatus`) &&
          res.request().method() === 'PATCH' &&
          res.status() === 200,
      ),
      bobSwitch.click(),
    ]);
    await expect(bobSwitch).not.toBeChecked();
    await bob.page.reload();
    await expect(bobSwitch).not.toBeChecked();

    const dave = await asUser('dave');
    await dave.page.goto(`/questionnaires/${created.questionnaire_id}`);
    const daveSwitch = dave.page.getByRole('switch', { name: 'このアンケートに関するリマインドを受け取る' });
    await expect(daveSwitch).not.toBeChecked();
    await Promise.all([
      dave.page.waitForResponse(
        (res) =>
          res.url().endsWith(`/api/questionnaires/${created.questionnaire_id}/myRemindStatus`) &&
          res.request().method() === 'PATCH' &&
          res.status() === 200,
      ),
      daveSwitch.click(),
    ]);
    await expect(daveSwitch).toBeChecked();
    await dave.page.reload();
    await expect(daveSwitch).toBeChecked();

    await bob.page.reload();
    await expect(bobSwitch).not.toBeChecked();

    const alice = await asUser('alice');
    await alice.page.goto(`/questionnaires/${created.questionnaire_id}`);
    alice.page.once('dialog', (dialog) => dialog.accept());
    await alice.page.getByRole('button', { name: '締め切る' }).click();
    await expect(alice.page.getByRole('button', { name: '締め切る' })).toBeDisabled();

    await bob.page.reload();
    await expect(bob.page.getByRole('link', { name: '回答する' })).toHaveAttribute('aria-disabled', 'true');
    await expect(bob.page.locator('.due-over-note')).toContainText('回答期限を過ぎているため');
    await bob.page.goto(`/responses/${bobResp.response_id}/edit`);
    await expect(bob.page.getByRole('button', { name: '送信' })).toBeDisabled();

    const postClosed = await bobApi.post(`/api/questionnaires/${created.questionnaire_id}/responses`, {
      data: { is_draft: false, body: [{ question_id: qId, question_type: 'Text', answer: 'after-close' }] },
    });
    expect(postClosed.status()).toBe(422);

    const patchClosed = await bobApi.patch(`/api/responses/${bobResp.response_id}`, {
      data: {
        questionnaire_id: created.questionnaire_id,
        is_draft: false,
        body: [{ question_id: qId, question_type: 'Text', answer: 'edited-after-close' }],
      },
    });
    expect(patchClosed.status()).toBe(405);

    const deleteClosed = await bobApi.delete(`/api/responses/${bobResp.response_id}`);
    expect(deleteClosed.status()).toBe(405);

    await alice.page.goto(`/questionnaires/${created.questionnaire_id}/edit`);
    await alice.page.getByRole('button', { name: '1週間後' }).click();
    await alice.page.getByRole('button', { name: '送信' }).click();
    await expect(alice.page).toHaveURL(new RegExp(`/questionnaires/${created.questionnaire_id}$`));

    await bob.page.goto(`/questionnaires/${created.questionnaire_id}`);
    await expect(bob.page.getByRole('link', { name: '回答する' })).not.toHaveAttribute('aria-disabled', 'true');
    const reopenedPost = await bobApi.post(`/api/questionnaires/${created.questionnaire_id}/responses`, {
      data: { is_draft: false, body: [{ question_id: qId, question_type: 'Text', answer: 'after-reopen' }] },
    });
    expect(reopenedPost.status()).toBe(201);

    await alice.page.goto(`/questionnaires/${created.questionnaire_id}`);
    alice.page.once('dialog', (dialog) => dialog.accept());
    await alice.page.getByRole('button', { name: '削除する' }).click();
    await expect(alice.page).toHaveURL(/\/explorer/);

    expect((await aliceApi.get(`/api/questionnaires/${created.questionnaire_id}`)).status()).toBe(404);
    const deletedResponsesGet = await aliceApi.get(`/api/questionnaires/${created.questionnaire_id}/responses`);
    expect(deletedResponsesGet.status()).toBe(404);
  });

  test('@traP target defaults myRemindStatus ON and traP admin is rejected with 400', async ({
    asUser,
    apiForUser,
  }) => {
    const aliceApi = await apiForUser('alice');
    const carolApi = await apiForUser('carol');

    const invalidPost = await aliceApi.post('/api/questionnaires', {
      data: {
        title: uniqueTag('CUJ06 traP admin reject'),
        description: 'reject traP admin',
        response_due_date_time: futureIso(48),
        response_viewable_by: 'anyone',
        is_anonymous: false,
        is_duplicate_answer_allowed: false,
        is_published: false,
        target: { users: ['traP'], groups: [] },
        admin: { users: ['alice', 'traP'], groups: [] },
        questions: [{ question_type: 'Text', title: 'Q1', description: '', is_required: false }],
      },
    });
    expect(invalidPost.status()).toBe(400);

    const trapSurvey = await createQuestionnaireViaApi(aliceApi, {
      title: uniqueTag('CUJ06 traP target remind'),
      response_due_date_time: futureIso(48),
      target: { users: ['traP'], groups: [] },
      admin: { users: ['alice'], groups: [] },
    });

    const invalidPatch = await aliceApi.patch(`/api/questionnaires/${trapSurvey.questionnaire_id}`, {
      data: {
        title: trapSurvey.title,
        description: trapSurvey.description,
        response_due_date_time: trapSurvey.response_due_date_time,
        response_viewable_by: trapSurvey.response_viewable_by,
        is_anonymous: trapSurvey.is_anonymous,
        is_duplicate_answer_allowed: trapSurvey.is_duplicate_answer_allowed,
        is_published: trapSurvey.is_published,
        admin: { users: ['traP'], groups: [] },
        questions: trapSurvey.questions,
      },
    });
    expect(invalidPatch.status()).toBe(400);

    const onlyAdminRes = await carolApi.get(
      `/api/questionnaires?onlyAdministratedByMe=true&search=${encodeURIComponent(trapSurvey.title)}`,
    );
    expect(onlyAdminRes.status()).toBe(200);
    const onlyAdminBody = (await onlyAdminRes.json()) as { questionnaires: Array<{ questionnaire_id: number }> };
    expect(onlyAdminBody.questionnaires.map((item) => item.questionnaire_id)).not.toContain(trapSurvey.questionnaire_id);

    const onlyTargetRes = await carolApi.get(
      `/api/questionnaires?onlyTargetingMe=true&search=${encodeURIComponent(trapSurvey.title)}`,
    );
    expect(onlyTargetRes.status()).toBe(200);
    const onlyTargetBody = (await onlyTargetRes.json()) as { questionnaires: Array<{ questionnaire_id: number }> };
    expect(onlyTargetBody.questionnaires.map((item) => item.questionnaire_id)).toContain(trapSurvey.questionnaire_id);

    const initialRemindRes = await carolApi.get(`/api/questionnaires/${trapSurvey.questionnaire_id}/myRemindStatus`);
    expect(initialRemindRes.status()).toBe(200);
    expect(await initialRemindRes.json()).toEqual({ is_remind_enabled: true });

    const carol = await asUser('carol');
    await carol.page.goto(`/questionnaires/${trapSurvey.questionnaire_id}`);
    const carolSwitch = carol.page.getByRole('switch', { name: 'このアンケートに関するリマインドを受け取る' });
    await expect(carolSwitch).toBeChecked();
    await Promise.all([
      carol.page.waitForResponse(
        (res) =>
          res.url().endsWith(`/api/questionnaires/${trapSurvey.questionnaire_id}/myRemindStatus`) &&
          res.request().method() === 'PATCH' &&
          res.status() === 200,
      ),
      carolSwitch.click(),
    ]);
    await expect(carolSwitch).not.toBeChecked();
    await carol.page.reload();
    await expect(carolSwitch).not.toBeChecked();

    const cleanupRes = await aliceApi.delete(`/api/questionnaires/${trapSurvey.questionnaire_id}`);
    expect(cleanupRes.ok()).toBe(true);
  });
});
