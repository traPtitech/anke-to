import { test, expect } from '../fixtures/test';
import { createQuestionnaireViaApi, postResponseViaApi, uniqueTag } from '../helpers/api';

test.describe('CUJ-05: Authorization & Visibility Matrix', () => {
  test('enforces unauthenticated 401, response_viewable_by (admins/respondents/anyone + delete revoke), draft isolation, and mutation guards', async ({
    asUser,
    apiForUser,
  }) => {
    const anonApi = await apiForUser('-');
    const unauthRes = await anonApi.get('/api/questionnaires');
    expect(unauthRes.status()).toBe(401);

    const aliceApi = await apiForUser('alice');
    const bobApi = await apiForUser('bob');
    const carolApi = await apiForUser('carol');
    const daveApi = await apiForUser('dave');

    const adminsSurvey = await createQuestionnaireViaApi(aliceApi, {
      title: uniqueTag('CUJ05 AdminsOnly'),
      response_viewable_by: 'admins',
      target: { users: ['bob', 'carol'], groups: [] },
    });
    const qAdminsId = adminsSurvey.questions[0]!.question_id;

    const bobAdminsResp = await postResponseViaApi(bobApi, adminsSurvey.questionnaire_id, [
      { question_id: qAdminsId, question_type: 'Text', answer: 'bob-secret' },
    ]);
    const carolAdminsResp = await postResponseViaApi(carolApi, adminsSurvey.questionnaire_id, [
      { question_id: qAdminsId, question_type: 'Text', answer: 'carol-secret' },
    ]);

    expect((await aliceApi.get(`/api/questionnaires/${adminsSurvey.questionnaire_id}/responses`)).status()).toBe(200);
    expect((await bobApi.get(`/api/questionnaires/${adminsSurvey.questionnaire_id}/responses`)).status()).toBe(403);
    expect((await daveApi.get(`/api/questionnaires/${adminsSurvey.questionnaire_id}/responses`)).status()).toBe(403);

    expect((await bobApi.get(`/api/responses/${bobAdminsResp.response_id}`)).status()).toBe(200);
    expect((await bobApi.get(`/api/responses/${carolAdminsResp.response_id}`)).status()).toBe(403);

    const bobSession = await asUser('bob');
    await bobSession.page.goto(`/questionnaires/${adminsSurvey.questionnaire_id}`);
    await expect(bobSession.page.getByRole('link', { name: '結果を見る' })).toHaveAttribute('aria-disabled', 'true');

    bobSession.allowConsoleError(/(status of 403|Failed to load resource|Forbidden)/i);
    await bobSession.page.goto(`/questionnaires/${adminsSurvey.questionnaire_id}/result`);
    await expect(bobSession.page.getByRole('alert')).toBeVisible();

    const respOnlySurvey = await createQuestionnaireViaApi(aliceApi, {
      title: uniqueTag('CUJ05 RespondentsOnly'),
      response_viewable_by: 'respondents',
      target: { users: ['bob', 'dave'], groups: [] },
    });
    const qRespOnlyId = respOnlySurvey.questions[0]!.question_id;

    expect((await daveApi.get(`/api/questionnaires/${respOnlySurvey.questionnaire_id}/responses`)).status()).toBe(403);

    const bobRespOnly = await postResponseViaApi(bobApi, respOnlySurvey.questionnaire_id, [
      { question_id: qRespOnlyId, question_type: 'Text', answer: 'bob-visible-when-answered' },
    ]);
    expect((await bobApi.get(`/api/questionnaires/${respOnlySurvey.questionnaire_id}/responses`)).status()).toBe(200);

    const delBobResp = await bobApi.delete(`/api/responses/${bobRespOnly.response_id}`);
    expect(delBobResp.status()).toBe(200);
    expect((await bobApi.get(`/api/questionnaires/${respOnlySurvey.questionnaire_id}/responses`)).status()).toBe(403);

    const anyoneSurvey = await createQuestionnaireViaApi(aliceApi, {
      title: uniqueTag('CUJ05 Anyone'),
      response_viewable_by: 'anyone',
    });
    expect((await daveApi.get(`/api/questionnaires/${anyoneSurvey.questionnaire_id}/responses`)).status()).toBe(200);
    const daveSession = await asUser('dave');
    await daveSession.page.goto(`/questionnaires/${anyoneSurvey.questionnaire_id}/result`);
    await expect(daveSession.page.locator('h1')).toHaveText(anyoneSurvey.title);

    const draftTitle = uniqueTag('CUJ05 DraftSurvey');
    const draftSurvey = await createQuestionnaireViaApi(aliceApi, {
      title: draftTitle,
      is_published: false,
      response_viewable_by: 'anyone',
    });
    expect((await bobApi.get(`/api/questionnaires/${draftSurvey.questionnaire_id}`)).status()).toBe(403);
    expect((await daveApi.get(`/api/questionnaires/${draftSurvey.questionnaire_id}/responses`)).status()).toBe(403);
    expect((await bobApi.get(`/api/questionnaires/${draftSurvey.questionnaire_id}/myRemindStatus`)).status()).toBe(403);
    expect(
      (
        await bobApi.patch(`/api/questionnaires/${draftSurvey.questionnaire_id}/myRemindStatus`, {
          data: { is_remind_enabled: true },
        })
      ).status(),
    ).toBe(403);
    expect(
      (
        await bobApi.post(`/api/questionnaires/${draftSurvey.questionnaire_id}/responses`, {
          data: {
            is_draft: false,
            body: [{ question_id: draftSurvey.questions[0]!.question_id, question_type: 'Text', answer: 'nope' }],
          },
        })
      ).status(),
    ).toBe(403);
    expect(
      (
        await aliceApi.post(`/api/questionnaires/${draftSurvey.questionnaire_id}/responses`, {
          data: {
            is_draft: false,
            body: [{ question_id: draftSurvey.questions[0]!.question_id, question_type: 'Text', answer: 'admin-nope' }],
          },
        })
      ).status(),
    ).toBe(422);

    const bobSearchDraft = await bobApi.get(`/api/questionnaires?search=${encodeURIComponent(draftTitle)}`);
    expect(bobSearchDraft.status()).toBe(200);
    const bobSearchJson = (await bobSearchDraft.json()) as { questionnaires: unknown[] };
    expect(bobSearchJson.questionnaires).toHaveLength(0);

    const toggledSurvey = await createQuestionnaireViaApi(aliceApi, {
      title: uniqueTag('CUJ05 ToggleUnpublish'),
      is_published: true,
      response_viewable_by: 'anyone',
    });
    const tQId = toggledSurvey.questions[0]!.question_id;
    const alicePriorResp = await postResponseViaApi(aliceApi, toggledSurvey.questionnaire_id, [
      { question_id: tQId, question_type: 'Text', answer: 'alice-prior' },
    ]);
    const bobPriorResp = await postResponseViaApi(bobApi, toggledSurvey.questionnaire_id, [
      { question_id: tQId, question_type: 'Text', answer: 'bob-prior' },
    ]);
    const unpublishRes = await aliceApi.patch(`/api/questionnaires/${toggledSurvey.questionnaire_id}`, {
      data: {
        questionnaire_id: toggledSurvey.questionnaire_id,
        title: toggledSurvey.title,
        description: toggledSurvey.description,
        response_due_date_time: toggledSurvey.response_due_date_time,
        response_viewable_by: toggledSurvey.response_viewable_by,
        is_anonymous: toggledSurvey.is_anonymous,
        is_duplicate_answer_allowed: toggledSurvey.is_duplicate_answer_allowed,
        is_published: false,
        target: toggledSurvey.target,
        admin: toggledSurvey.admin,
        questions: toggledSurvey.questions,
      },
    });
    expect(unpublishRes.status()).toBe(200);

    expect((await bobApi.get(`/api/responses/${bobPriorResp.response_id}`)).status()).toBe(403);
    expect(
      (
        await bobApi.patch(`/api/responses/${bobPriorResp.response_id}`, {
          data: {
            questionnaire_id: toggledSurvey.questionnaire_id,
            is_draft: false,
            body: [{ question_id: tQId, question_type: 'Text', answer: 'bob-edit' }],
          },
        })
      ).status(),
    ).toBe(403);
    expect((await bobApi.delete(`/api/responses/${bobPriorResp.response_id}`)).status()).toBe(403);

    const bobMyRespRes = await bobApi.get('/api/responses/myResponses');
    expect(bobMyRespRes.status()).toBe(200);
    const bobMyResps = (await bobMyRespRes.json()) as {
      response_groups: Array<{ responses: Array<{ response_id: number }> }>;
    };
    const allBobMyRespIds = bobMyResps.response_groups.flatMap((g) => g.responses.map((r) => r.response_id));
    expect(allBobMyRespIds).not.toContain(bobPriorResp.response_id);

    expect(
      (
        await aliceApi.patch(`/api/responses/${alicePriorResp.response_id}`, {
          data: {
            questionnaire_id: toggledSurvey.questionnaire_id,
            is_draft: false,
            body: [{ question_id: tQId, question_type: 'Text', answer: 'alice-edit' }],
          },
        })
      ).status(),
    ).toBe(405);
    expect((await aliceApi.delete(`/api/responses/${alicePriorResp.response_id}`)).status()).toBe(405);

    const bobDraftResp = await postResponseViaApi(
      bobApi,
      anyoneSurvey.questionnaire_id,
      [{ question_id: anyoneSurvey.questions[0]!.question_id, question_type: 'Text', answer: 'private-draft' }],
      true,
    );
    expect((await aliceApi.get(`/api/responses/${bobDraftResp.response_id}`)).status()).toBe(404);
    expect((await daveApi.get(`/api/responses/${bobDraftResp.response_id}`)).status()).toBe(404);

    const aliceDraftQuery = await aliceApi.get(`/api/questionnaires/${anyoneSurvey.questionnaire_id}/responses?isDraft=true`);
    expect(aliceDraftQuery.status()).toBe(200);
    const aliceDraftList = (await aliceDraftQuery.json()) as Array<{ response_id: number }>;
    expect(aliceDraftList.some((r) => r.response_id === bobDraftResp.response_id)).toBe(false);

    expect(
      (
        await bobApi.patch(`/api/questionnaires/${anyoneSurvey.questionnaire_id}`, {
          data: {
            questionnaire_id: anyoneSurvey.questionnaire_id,
            title: anyoneSurvey.title,
            description: anyoneSurvey.description,
            response_due_date_time: anyoneSurvey.response_due_date_time,
            response_viewable_by: anyoneSurvey.response_viewable_by,
            is_anonymous: anyoneSurvey.is_anonymous,
            is_duplicate_answer_allowed: anyoneSurvey.is_duplicate_answer_allowed,
            is_published: true,
            target: anyoneSurvey.target,
            admin: anyoneSurvey.admin,
            questions: anyoneSurvey.questions,
          },
        })
      ).status(),
    ).toBe(403);
    expect((await bobApi.post(`/api/questionnaires/${anyoneSurvey.questionnaire_id}/close`)).status()).toBe(403);
    expect((await bobApi.delete(`/api/questionnaires/${anyoneSurvey.questionnaire_id}`)).status()).toBe(403);

    expect(
      (
        await carolApi.patch(`/api/responses/${bobDraftResp.response_id}`, {
          data: {
            questionnaire_id: anyoneSurvey.questionnaire_id,
            is_draft: false,
            body: [{ question_id: anyoneSurvey.questions[0]!.question_id, question_type: 'Text', answer: 'hijack' }],
          },
        })
      ).status(),
    ).toBe(403);
    expect((await carolApi.delete(`/api/responses/${bobDraftResp.response_id}`)).status()).toBe(403);
  });
});
