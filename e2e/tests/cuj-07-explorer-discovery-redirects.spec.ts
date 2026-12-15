import { test, expect } from '../fixtures/test';
import { createQuestionnaireViaApi, futureIso, postResponseViaApi, uniqueTag } from '../helpers/api';

test.describe('CUJ-07: Explorer Discovery, Filtering, Tab Counts, Search, Sorting, Pagination & Legacy Redirects', () => {
  test('pagination, tab counts, advanced filters, sort/search URL sync, regex error recovery, all_responded, and redirects', async ({
    asUser,
    apiForUser,
  }) => {
    const aliceApi = await apiForUser('alice');
    const bobApi = await apiForUser('bob');
    const carolApi = await apiForUser('carol');

    const prefix = uniqueTag('CUJ07');

    const createTargetedBatch = async (start: number, count: number) => {
      await Promise.all(
        Array.from({ length: count }, (_, idx) =>
          createQuestionnaireViaApi(aliceApi, {
            title: `${prefix}-Unanswered-${String(start + idx).padStart(2, '0')}`,
            response_due_date_time: futureIso(48 + idx),
            target: { users: ['bob'], groups: [] },
            admin: { users: ['alice'], groups: [] },
          }),
        ),
      );
    };
    await createTargetedBatch(1, 22);

    const answeredSurvey = await createQuestionnaireViaApi(aliceApi, {
      title: `${prefix}-Answered`,
      response_due_date_time: futureIso(72),
      target: { users: ['bob'], groups: [] },
      admin: { users: ['alice'], groups: [] },
    });
    await postResponseViaApi(bobApi, answeredSurvey.questionnaire_id, [
      { question_id: answeredSurvey.questions[0]!.question_id, question_type: 'Text', answer: 'done' },
    ]);

    const draftRespSurvey = await createQuestionnaireViaApi(aliceApi, {
      title: `${prefix}-HasMyDraft`,
      response_due_date_time: futureIso(72),
      target: { users: ['bob'], groups: [] },
      admin: { users: ['alice'], groups: [] },
    });
    await postResponseViaApi(
      bobApi,
      draftRespSurvey.questionnaire_id,
      [{ question_id: draftRespSurvey.questions[0]!.question_id, question_type: 'Text', answer: 'wip' }],
      true,
    );

    const adminPublishedSurvey = await createQuestionnaireViaApi(bobApi, {
      title: `${prefix}-AdminPublished`,
      response_due_date_time: futureIso(72),
      target: { users: ['carol'], groups: [] },
      admin: { users: ['bob'], groups: [] },
    });

    const adminDraftSurvey = await createQuestionnaireViaApi(bobApi, {
      title: `${prefix}-AdminDraft`,
      is_published: false,
      response_due_date_time: futureIso(72),
      target: { users: [], groups: [] },
      admin: { users: ['bob'], groups: [] },
    });

    const closedSurvey = await createQuestionnaireViaApi(aliceApi, {
      title: `${prefix}-ClosedDue`,
      response_due_date_time: futureIso(72),
      target: { users: ['bob'], groups: [] },
      admin: { users: ['alice'], groups: [] },
    });
    await aliceApi.post(`/api/questionnaires/${closedSurvey.questionnaire_id}/close`);

    const bob = await asUser('bob');
    const { page } = bob;

    await page.goto('/explorer');
    const searchInput = page.getByLabel('アンケートのタイトルで検索').first();
    await searchInput.fill(prefix);
    await expect(page).toHaveURL(new RegExp(`search=${prefix}`));
    await expect(page.locator('.card-list .card')).toHaveCount(20);
    const extractDetailIds = () =>
      page.locator('.card-list .card a[href^="/questionnaires/"]').evaluateAll((els) =>
        els
          .map((el) => el.getAttribute('href')?.match(/^\/questionnaires\/(\d+)$/)?.[1] ?? '')
          .filter((id) => id.length > 0),
      );
    const page1Ids = await extractDetailIds();
    expect(page1Ids).toHaveLength(20);

    await page.locator('.base-paginator-page', { hasText: /^2$/ }).first().click();
    await expect(page).toHaveURL(/page=2/);
    await expect(page.locator('.card-list .card')).toHaveCount(6);
    const page2Ids = await extractDetailIds();
    expect(page2Ids).toHaveLength(6);

    const allPagedIds = new Set([...page1Ids, ...page2Ids]);
    expect(allPagedIds.size).toBe(26);

    await page.locator('.base-paginator-page', { hasText: /^1$/ }).first().click();
    await expect(page.locator('.card-list .card')).toHaveCount(20);

    await page.locator('.tab-row button', { hasText: '回答済み' }).click();
    await expect(page.locator('.card-list')).toContainText(`${prefix}-Answered`);
    await expect(page.locator('.card-list .card')).toHaveCount(1);

    await page.locator('.tab-row button', { hasText: '下書き' }).click();
    await expect(page.locator('.card-list')).toContainText(`${prefix}-HasMyDraft`);

    await page.locator('.tab-row button', { hasText: '管理中' }).click();
    await expect(page.locator('.card-list')).toContainText(adminPublishedSurvey.title);
    await expect(page.locator('.card-list')).toContainText(adminDraftSurvey.title);

    await page.locator('.tab-row button', { hasText: 'すべて' }).click();
    await page.locator('.due-toggle').click();
    await expect(page).toHaveURL(/filter=.*due/);

    await page.locator('.sort-menu-trigger').click();
    await page.locator('[role="menuitemradio"]', { hasText: /タイトル/ }).first().click();
    await expect(page).toHaveURL(/sort=title/);

    await page.reload();
    await expect(searchInput).toHaveValue(prefix);
    await expect(page.locator('.due-toggle-input')).toBeChecked();
    await expect(page.locator('.card-list')).not.toContainText(closedSurvey.title);

    await page.getByRole('button', { name: '高度なフィルタを開く' }).click();
    await expect(page.locator('.advanced-filter-panel')).toBeVisible();
    await page.locator('.advanced-filter-block', { hasText: '管理' }).getByRole('button', { name: '管理中 (下書き)' }).click();
    await expect(page.locator('.card-list')).toContainText(adminDraftSurvey.title);
    await expect(page.locator('.card-list')).not.toContainText(adminPublishedSurvey.title);

    await page.locator('.advanced-filter-block', { hasText: '管理' }).getByRole('button', { name: 'フィルタなし' }).click();
    await page.locator('.due-toggle').click();
    bob.allowConsoleError(/(400|Failed to load resource|Bad Request)/i);
    await searchInput.fill('[invalid');
    await expect(page.locator('.error-state-panel')).toBeVisible();

    await searchInput.fill(answeredSurvey.title);
    await expect(page.locator('.error-state-panel')).toHaveCount(0);
    await expect(page.locator('.card-list')).toContainText(answeredSurvey.title);

    // 接頭辞の外にあることが保証された回答対象アンケートを用意し、検索解除で件数が増えることを確認する
    const allRespSurvey = await createQuestionnaireViaApi(aliceApi, {
      title: uniqueTag('CUJ07-AllResponded'),
      target: { users: ['bob', 'carol'], groups: [] },
    });

    // 共有 DB は他プロジェクトのテストが並行して更新するため、全件数ではなく接頭辞で絞った件数を API と突き合わせる
    const allTab = page.locator('.tab-row button', { hasText: 'すべて' });
    const readTabCount = async () => Number((await allTab.textContent())?.match(/\d+/)?.[0] ?? Number.NaN);
    await searchInput.fill(prefix);
    const scopedApiRes = await bobApi.get(`/api/questionnaires?page=1&search=${encodeURIComponent(prefix)}`);
    expect(scopedApiRes.status()).toBe(200);
    const scopedCount = ((await scopedApiRes.json()) as { total_records: number }).total_records;
    await expect.poll(readTabCount).toBe(scopedCount);
    await searchInput.fill('');
    await expect.poll(readTabCount).toBeGreaterThan(scopedCount);
    const qAllId = allRespSurvey.questions[0]!.question_id;

    const getAllRespStatus = async () => {
      const r = await aliceApi.get(`/api/questionnaires?search=${encodeURIComponent(allRespSurvey.title)}`);
      const j = (await r.json()) as { questionnaires: Array<{ questionnaire_id: number; all_responded: boolean }> };
      return j.questionnaires.find((x) => x.questionnaire_id === allRespSurvey.questionnaire_id)?.all_responded;
    };

    expect(await getAllRespStatus()).toBe(false);

    await postResponseViaApi(carolApi, allRespSurvey.questionnaire_id, [
      { question_id: qAllId, question_type: 'Text', answer: 'carol-final' },
    ]);
    expect(await getAllRespStatus()).toBe(false);

    const bobDraft = await postResponseViaApi(
      bobApi,
      allRespSurvey.questionnaire_id,
      [{ question_id: qAllId, question_type: 'Text', answer: 'draft-only' }],
      true,
    );
    expect(await getAllRespStatus()).toBe(false);

    const submitDraftRes = await bobApi.patch(`/api/responses/${bobDraft.response_id}`, {
      data: {
        questionnaire_id: allRespSurvey.questionnaire_id,
        is_draft: false,
        body: [{ question_id: qAllId, question_type: 'Text', answer: 'bob-final' }],
      },
    });
    expect(submitDraftRes.status()).toBe(200);
    expect(await getAllRespStatus()).toBe(true);

    await page.goto('/');
    await expect(page).toHaveURL(/\/explorer/);

    await page.goto('/administrates');
    await expect(page).toHaveURL(/\/explorer/);

    await page.goto('/responses');
    await expect(page).toHaveURL(/\/explorer/);

    await page.goto(`/questionnaires/${answeredSurvey.questionnaire_id}?tab=questions`);
    await expect(page).toHaveURL(new RegExp(`/questionnaires/${answeredSurvey.questionnaire_id}/questions$`));

    await page.goto(`/questionnaires/results/${answeredSurvey.questionnaire_id}`);
    await expect(page).toHaveURL(new RegExp(`/questionnaires/${answeredSurvey.questionnaire_id}/result$`));

    await page.goto(`/responses/new/${allRespSurvey.questionnaire_id}`);
    await expect(page).toHaveURL(new RegExp(`/questionnaires/${allRespSurvey.questionnaire_id}/responses/new$`));
  });
});
