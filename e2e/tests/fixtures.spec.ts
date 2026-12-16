import { test, expect, type UserSession } from '../fixtures/test';
import { seedScenarios, type ScenarioKey, type SeededQuestionnaire } from '../fixtures/scenarios';
import { createUserApiContext, uniqueTag, type CreatedResponse } from '../helpers/api';
import type { APIRequestContext } from '@playwright/test';

test.describe('開発用の初期データが利用者の役割に応じて表示される', () => {
  // 初期データを1度だけ投入するため、同じワーカーで順に実行する
  test.describe.configure({ mode: 'default' });

  let scenarios: Record<ScenarioKey, SeededQuestionnaire>;
  let suffix: string;

  test.beforeAll(async ({}, testInfo) => {
    testInfo.setTimeout(60_000);
    suffix = uniqueTag('seed');
    const contexts = new Map<string, APIRequestContext>();
    scenarios = await seedScenarios(async (user) => {
      if (!contexts.has(user)) contexts.set(user, await createUserApiContext(user));
      return contexts.get(user)!;
    }, { suffix });
    await Promise.all([...contexts.values()].map((c) => c.dispose()));
  });

  const titlesInTab = async ({ page }: UserSession, tab: string) => {
    await page.goto(`/explorer?search=${encodeURIComponent(suffix)}`);
    await page.locator('.tab-row button', { hasText: tab }).click();
    await expect(page.locator('.tab-row button', { hasText: tab })).toHaveAttribute('aria-pressed', 'true');
    return page.locator('.card-list .card');
  };

  test('cp20 の一覧で、未回答・回答済み・管理中のアンケートが分かれる', async ({ asUser }) => {
    const cp20 = await asUser('cp20');
    const expectTab = async (tab: string, keys: ScenarioKey[]) => {
      const cards = await titlesInTab(cp20, tab);
      await expect(cards).toHaveCount(keys.length);
      for (const key of keys) await expect(cards.filter({ hasText: scenarios[key].title })).toHaveCount(1);
    };
    await expectTab('未回答', ['camp', 'duesDueSoon']);
    await expectTab('回答済み', ['lightningTalk', 'anonymousSurvey', 'closedLodging']);
    await expectTab('管理中', ['closedLodging', 'draftElection']);
  });

  test('dave は下書きのある合宿アンケートを下書きタブで見つけられる', async ({ asUser }) => {
    const cards = await titlesInTab(await asUser('dave'), '下書き');
    await expect(cards).toHaveCount(1);
    await expect(cards).toContainText(scenarios.camp.title);
  });

  test('回答者は全6種の設問の結果を見られ、対象外の人は下書きのアンケートを見られない', async ({ asUser }) => {
    const bob = await asUser('bob');
    await bob.page.goto(`/questionnaires/${scenarios.camp.id}/result`);
    for (const text of [
      '同室を希望する人',
      '食物アレルギーや配慮してほしいこと',
      '参加日数',
      '交通手段',
      '参加したい企画',
      '去年の合宿の満足度',
      '車 (運転する)',
      'ハッカソン',
    ]) {
      await expect(bob.page.getByText(text).first()).toBeVisible();
    }

    const carol = await asUser('carol');
    expect((await carol.api.get(`/api/questionnaires/${scenarios.draftElection.id}`)).ok()).toBe(false);
  });

  test('匿名アンケートの結果は管理者だけが見られ、回答者は返らない', async ({ asUser }) => {
    const alice = await asUser('alice');
    expect((await alice.api.get(`/api/questionnaires/${scenarios.anonymousSurvey.id}/responses`)).status()).toBe(403);

    const dave = await asUser('dave');
    const res = await dave.api.get(`/api/questionnaires/${scenarios.anonymousSurvey.id}/responses`);
    const responses = (await res.json()) as CreatedResponse[];
    expect(responses).toHaveLength(4);
    expect(responses.every((r) => r.respondent === undefined)).toBe(true);

    await dave.page.goto(`/questionnaires/${scenarios.anonymousSurvey.id}/result`);
    await expect(dave.page.getByText('告知が直前になりがち').first()).toBeVisible();
  });
});
