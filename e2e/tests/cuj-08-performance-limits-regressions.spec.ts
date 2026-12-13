import { test, expect } from '../fixtures/test';
import {
  createQuestionnaireViaApi,
  getTraqStats,
  postResponseViaApi,
  resetTraqStats,
  uniqueTag,
} from '../helpers/api';

test.describe('CUJ-08: Memory, Performance & Boundary Regressions', () => {
  test('enforces 2MB body limit with 413', async ({ apiForUser }) => {
    const aliceApi = await apiForUser('alice');
    const created = await createQuestionnaireViaApi(aliceApi, {
      title: uniqueTag('CUJ08 BodyLimit'),
      questions: [
        {
          question_type: 'TextLong',
          title: '巨大入力',
          description: '',
          is_required: true,
        },
      ],
    });

    const oversizedRes = await aliceApi.post(`/api/questionnaires/${created.questionnaire_id}/responses`, {
      data: {
        is_draft: false,
        body: [
          {
            question_id: created.questions[0]!.question_id,
            question_type: 'TextLong',
            answer: 'x'.repeat(2_300_000),
          },
        ],
      },
    });
    expect(oversizedRes.status()).toBe(413);
  });

  test('streams 0, 1, and 250 responses as valid JSON and renders result + detail UI smoothly', async ({
    asUser,
    apiForUser,
  }) => {
    const aliceApi = await apiForUser('alice');
    const bobApi = await apiForUser('bob');

    const created = await createQuestionnaireViaApi(aliceApi, {
      title: uniqueTag('CUJ08 Stream250'),
      is_duplicate_answer_allowed: true,
      response_viewable_by: 'anyone',
      questions: [
        { question_type: 'Text', title: 'S1', description: '', is_required: true },
        { question_type: 'Number', title: 'S2', description: '', is_required: true },
        { question_type: 'SingleChoice', title: 'S3', description: '', is_required: true, options: ['A', 'B'] },
      ],
    });
    const [q1, q2, q3] = created.questions;

    const zeroRes = await aliceApi.get(`/api/questionnaires/${created.questionnaire_id}/responses`);
    expect(zeroRes.status()).toBe(200);
    expect(await zeroRes.json()).toEqual([]);

    const firstResp = await postResponseViaApi(bobApi, created.questionnaire_id, [
      { question_id: q1!.question_id, question_type: 'Text', answer: 'item-0' },
      { question_id: q2!.question_id, question_type: 'Number', answer: 0 },
      { question_id: q3!.question_id, question_type: 'SingleChoice', answer: 'A' },
    ]);
    const oneRes = await aliceApi.get(`/api/questionnaires/${created.questionnaire_id}/responses`);
    expect(oneRes.status()).toBe(200);
    expect(await oneRes.json()).toHaveLength(1);

    const remaining = Array.from({ length: 249 }, (_, idx) => idx + 1);
    for (let i = 0; i < remaining.length; i += 25) {
      const batch = remaining.slice(i, i + 25);
      await Promise.all(
        batch.map((n) =>
          postResponseViaApi(bobApi, created.questionnaire_id, [
            { question_id: q1!.question_id, question_type: 'Text', answer: `item-${n}` },
            { question_id: q2!.question_id, question_type: 'Number', answer: n },
            { question_id: q3!.question_id, question_type: 'SingleChoice', answer: n % 2 === 0 ? 'A' : 'B' },
          ]),
        ),
      );
    }

    const allRes = await aliceApi.get(`/api/questionnaires/${created.questionnaire_id}/responses`);
    expect(allRes.status()).toBe(200);
    const allJson = (await allRes.json()) as Array<{ response_id: number }>;
    expect(allJson).toHaveLength(250);

    const alice = await asUser('alice');
    await alice.page.goto(`/questionnaires/${created.questionnaire_id}/result`);
    await expect(alice.page.locator('.question-result-count').first()).toContainText('回答 250 件');

    await alice.page.goto(`/questionnaires/${created.questionnaire_id}/result/${firstResp.response_id}`);
    await expect(alice.page.locator('body')).toContainText('item-0');
  });

  test('caches traQ endpoints with singleflight deduplication and zero upstream hits within TTL', async ({
    apiForUser,
  }) => {
    const aliceApi = await apiForUser('alice');

    await resetTraqStats();
    await Promise.all([
      ...Array.from({ length: 10 }, () => aliceApi.get('/api/traq/users')),
      ...Array.from({ length: 10 }, () => aliceApi.get('/api/traq/groups')),
      ...Array.from({ length: 10 }, () => aliceApi.get('/api/traq/stamps')),
      ...Array.from({ length: 10 }, () => aliceApi.get('/api/traq/channels')),
    ]);

    const firstStats = await getTraqStats();
    expect(firstStats['/users'] ?? 0).toBeLessThanOrEqual(1);
    expect(firstStats['/groups'] ?? 0).toBeLessThanOrEqual(1);
    expect(firstStats['/stamps'] ?? 0).toBeLessThanOrEqual(1);
    expect(firstStats['/channels'] ?? 0).toBeLessThanOrEqual(1);

    await resetTraqStats();
    const responses = await Promise.all([
      ...Array.from({ length: 10 }, () => aliceApi.get('/api/traq/users')),
      ...Array.from({ length: 10 }, () => aliceApi.get('/api/traq/groups')),
      ...Array.from({ length: 10 }, () => aliceApi.get('/api/traq/stamps')),
      ...Array.from({ length: 10 }, () => aliceApi.get('/api/traq/channels')),
    ]);
    for (const r of responses) {
      expect(r.status()).toBe(200);
    }

    const warmStats = await getTraqStats();
    expect(warmStats['/users'] ?? 0).toBe(0);
    expect(warmStats['/groups'] ?? 0).toBe(0);
    expect(warmStats['/stamps'] ?? 0).toBe(0);
    expect(warmStats['/channels'] ?? 0).toBe(0);
  });

  test('allows >1000 codepoint max_length with Japanese/emoji/newlines and rejects exceeding count', async ({
    asUser,
    apiForUser,
  }) => {
    const aliceApi = await apiForUser('alice');
    const created = await createQuestionnaireViaApi(aliceApi, {
      title: uniqueTag('CUJ08 MaxLen2000'),
      questions: [
        {
          question_type: 'Text',
          title: '短文2000',
          description: '',
          is_required: true,
          max_length: 2000,
        },
        {
          question_type: 'TextLong',
          title: '長文2000',
          description: '',
          is_required: true,
          max_length: 2000,
        },
      ],
    });
    const [qText, qLong] = created.questions;

    const short1500 = `${'あ'.repeat(1200)}${'🎉'.repeat(100)}${'a'.repeat(200)}`;
    const long1500 = `${'行あ\n'.repeat(300)}${'🎉'.repeat(200)}${'x'.repeat(400)}`;
    expect([...short1500].length).toBe(1500);
    expect([...long1500].length).toBe(1500);

    const bob = await asUser('bob');
    await bob.page.goto(`/questionnaires/${created.questionnaire_id}/responses/new`);

    const qEls = bob.page.locator('.question-element-container');
    await qEls.nth(0).locator('input').fill(short1500);
    await qEls.nth(1).locator('textarea').fill(long1500);

    const submitBtn = bob.page.getByRole('button', { name: '送信' });
    await expect(submitBtn).toBeEnabled();
    await submitBtn.click();
    await expect(bob.page).toHaveURL(/\/responses\/\d+$/);

    const carolApi = await apiForUser('carol');
    const carol = await asUser('carol');
    await carol.page.goto(`/questionnaires/${created.questionnaire_id}/responses/new`);
    const carolEls = carol.page.locator('.question-element-container');
    await carolEls.nth(0).locator('input').fill('あ'.repeat(2001));
    await expect(carolEls.nth(0).locator('.error-message')).toContainText('2000文字以内');
    await expect(carol.page.getByRole('button', { name: '送信' })).toBeDisabled();

    const apiOverLimit = await carolApi.post(`/api/questionnaires/${created.questionnaire_id}/responses`, {
      data: {
        is_draft: false,
        body: [
          { question_id: qText!.question_id, question_type: 'Text', answer: '🎉'.repeat(2001) },
          { question_id: qLong!.question_id, question_type: 'TextLong', answer: 'ok' },
        ],
      },
    });
    expect(apiOverLimit.status()).toBe(400);
  });
});
