import type { APIRequestContext } from '@playwright/test';
import { test, expect } from '../fixtures/test';
import { createQuestionnaireViaApi, postResponseViaApi, uniqueTag, type CreatedQuestionnaire } from '../helpers/api';
import { answers, questionnaireEdit } from '../helpers/builders';

// 既定の設問「今日の感想」への回答
const impression = (target: CreatedQuestionnaire, text: string) => answers(target, { 今日の感想: text });
const submit = (api: APIRequestContext, target: CreatedQuestionnaire, text: string, isDraft = false) =>
  postResponseViaApi(api, target.questionnaire_id, impression(target, text), isDraft);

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
      title: uniqueTag('定例会の感想 管理者のみ閲覧'),
      response_viewable_by: 'admins',
      target: { users: ['bob', 'carol'], groups: [] },
    });

    const bobAdminsResp = await submit(bobApi, adminsSurvey, '進行が早くて助かった');
    const carolAdminsResp = await submit(carolApi, adminsSurvey, '資料を事前に共有してほしい');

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
      title: uniqueTag('合宿の感想 回答者のみ閲覧'),
      response_viewable_by: 'respondents',
      target: { users: ['bob', 'dave'], groups: [] },
    });

    expect((await daveApi.get(`/api/questionnaires/${respOnlySurvey.questionnaire_id}/responses`)).status()).toBe(403);

    const bobRespOnly = await submit(bobApi, respOnlySurvey, '温泉が良かった');
    expect((await bobApi.get(`/api/questionnaires/${respOnlySurvey.questionnaire_id}/responses`)).status()).toBe(200);

    const delBobResp = await bobApi.delete(`/api/responses/${bobRespOnly.response_id}`);
    expect(delBobResp.status()).toBe(200);
    expect((await bobApi.get(`/api/questionnaires/${respOnlySurvey.questionnaire_id}/responses`)).status()).toBe(403);

    const anyoneSurvey = await createQuestionnaireViaApi(aliceApi, {
      title: uniqueTag('LT会の感想 誰でも閲覧'),
      response_viewable_by: 'anyone',
    });
    expect((await daveApi.get(`/api/questionnaires/${anyoneSurvey.questionnaire_id}/responses`)).status()).toBe(200);
    const daveSession = await asUser('dave');
    await daveSession.page.goto(`/questionnaires/${anyoneSurvey.questionnaire_id}/result`);
    await expect(daveSession.page.locator('h1')).toHaveText(anyoneSurvey.title);

    const draftTitle = uniqueTag('方針説明会の感想 公開前');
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
            body: impression(draftSurvey, '公開前に回答してみる'),
          },
        })
      ).status(),
    ).toBe(403);
    expect(
      (
        await aliceApi.post(`/api/questionnaires/${draftSurvey.questionnaire_id}/responses`, {
          data: {
            is_draft: false,
            body: impression(draftSurvey, '管理者として先に回答してみる'),
          },
        })
      ).status(),
    ).toBe(422);

    const bobSearchDraft = await bobApi.get(`/api/questionnaires?search=${encodeURIComponent(draftTitle)}`);
    expect(bobSearchDraft.status()).toBe(200);
    const bobSearchJson = (await bobSearchDraft.json()) as { questionnaires: unknown[] };
    expect(bobSearchJson.questionnaires).toHaveLength(0);

    const toggledSurvey = await createQuestionnaireViaApi(aliceApi, {
      title: uniqueTag('新歓の感想 後で非公開に戻す'),
      is_published: true,
      response_viewable_by: 'anyone',
    });
    const alicePriorResp = await submit(aliceApi, toggledSurvey, '運営おつかれさまでした');
    const bobPriorResp = await submit(bobApi, toggledSurvey, '説明会が分かりやすかった');
    const unpublishRes = await aliceApi.patch(`/api/questionnaires/${toggledSurvey.questionnaire_id}`, {
      data: questionnaireEdit(toggledSurvey, { is_published: false }),
    });
    expect(unpublishRes.status()).toBe(200);

    expect((await bobApi.get(`/api/responses/${bobPriorResp.response_id}`)).status()).toBe(403);
    expect(
      (
        await bobApi.patch(`/api/responses/${bobPriorResp.response_id}`, {
          data: {
            questionnaire_id: toggledSurvey.questionnaire_id,
            is_draft: false,
            body: impression(toggledSurvey, '説明会が分かりやすかった (追記)'),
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
            body: impression(toggledSurvey, '運営おつかれさまでした (追記)'),
          },
        })
      ).status(),
    ).toBe(405);
    expect((await aliceApi.delete(`/api/responses/${alicePriorResp.response_id}`)).status()).toBe(405);

    const bobDraftResp = await submit(bobApi, anyoneSurvey, '書きかけの感想', true);
    expect((await aliceApi.get(`/api/responses/${bobDraftResp.response_id}`)).status()).toBe(404);
    expect((await daveApi.get(`/api/responses/${bobDraftResp.response_id}`)).status()).toBe(404);

    const aliceDraftQuery = await aliceApi.get(`/api/questionnaires/${anyoneSurvey.questionnaire_id}/responses?isDraft=true`);
    expect(aliceDraftQuery.status()).toBe(200);
    const aliceDraftList = (await aliceDraftQuery.json()) as Array<{ response_id: number }>;
    expect(aliceDraftList.some((r) => r.response_id === bobDraftResp.response_id)).toBe(false);

    expect(
      (
        await bobApi.patch(`/api/questionnaires/${anyoneSurvey.questionnaire_id}`, {
          data: questionnaireEdit(anyoneSurvey),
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
            body: impression(anyoneSurvey, '他人の下書きを書き換える'),
          },
        })
      ).status(),
    ).toBe(403);
    expect((await carolApi.delete(`/api/responses/${bobDraftResp.response_id}`)).status()).toBe(403);
  });
});
