import { test, expect } from "../fixtures/test";
import {
  createQuestionnaireViaApi,
  getTraqStats,
  postResponseViaApi,
  resetTraqStats,
  uniqueTag,
} from "../helpers/api";
import { answers, question } from "../helpers/builders";

test.describe("CUJ-08: Memory, Performance & Boundary Regressions", () => {
  test("resubmitting after the response to a stored answer was lost reuses the Idempotency-Key and stores it once", async ({
    asUser,
    apiForUser,
  }) => {
    const aliceApi = await apiForUser("alice");
    const created = await createQuestionnaireViaApi(aliceApi);
    const bob = await asUser("bob");
    const { page } = bob;
    // 応答を失った1回目の送信はフォームがエラーとして記録する
    bob.allowConsoleError(/Failed to fetch|ERR_CONNECTION_RESET/);
    const postPath = `/api/questionnaires/${created.questionnaire_id}/responses`;
    const sentKeys: string[] = [];
    // 1回目はサーバーで保存させたうえで、ブラウザには応答が届かなかったことにする
    await page.route(
      `**${postPath}`,
      async (route) => {
        sentKeys.push(
          (await route.request().headerValue("idempotency-key")) ?? "",
        );
        await route.fetch();
        await route.abort("connectionreset");
      },
      { times: 1 },
    );

    await page.goto(
      `/questionnaires/${created.questionnaire_id}/responses/new`,
    );
    await page
      .locator(".question-element-container")
      .nth(0)
      .locator("input")
      .fill("一度だけ保存される回答");
    await page.getByRole("button", { name: "送信" }).click();
    await expect(
      page
        .locator(".base-toast-message", { hasText: "回答の送信に失敗しました" })
        .first(),
    ).toBeVisible();

    const [retryRes] = await Promise.all([
      page.waitForResponse(
        (res) =>
          res.url().endsWith(postPath) && res.request().method() === "POST",
      ),
      page.getByRole("button", { name: "送信" }).click(),
    ]);
    expect(retryRes.status()).toBe(201);
    sentKeys.push(
      (await retryRes.request().headerValue("idempotency-key")) ?? "",
    );
    await expect(page).toHaveURL(/\/responses\/\d+$/);

    expect(sentKeys[0]).toMatch(/^[A-Za-z0-9_-]{1,64}$/);
    expect(sentKeys[1]).toBe(sentKeys[0]);
    const stored = (await (await aliceApi.get(postPath)).json()) as Array<{
      respondent: string;
    }>;
    expect(
      stored.filter((response) => response.respondent === "bob"),
    ).toHaveLength(1);
  });

  test("enforces 2MB body limit with 413", async ({ apiForUser }) => {
    const aliceApi = await apiForUser("alice");
    const created = await createQuestionnaireViaApi(aliceApi, {
      title: uniqueTag("活動報告の提出"),
      questions: [question.textLong("活動報告", { required: true })],
    });

    const oversizedRes = await aliceApi.post(
      `/api/questionnaires/${created.questionnaire_id}/responses`,
      {
        data: {
          is_draft: false,
          body: answers(created, { 活動報告: "x".repeat(2_300_000) }),
        },
      },
    );
    expect(oversizedRes.status()).toBe(413);
  });

  test("streams 0, 1, and 250 responses as valid JSON and renders result + detail UI smoothly", async ({
    asUser,
    apiForUser,
  }) => {
    const aliceApi = await apiForUser("alice");
    const bobApi = await apiForUser("bob");

    const created = await createQuestionnaireViaApi(aliceApi, {
      title: uniqueTag("大規模イベント 受付"),
      is_duplicate_answer_allowed: true,
      questions: [
        question.text("受付番号", { required: true }),
        question.number("同伴者の人数", { required: true }),
        question.single("懇親会", ["参加", "不参加"], { required: true }),
      ],
    });
    const reception = (n: number) =>
      answers(created, {
        受付番号: `受付-${String(n).padStart(3, "0")}`,
        同伴者の人数: n % 4,
        懇親会: n % 2 === 0 ? "参加" : "不参加",
      });

    const zeroRes = await aliceApi.get(
      `/api/questionnaires/${created.questionnaire_id}/responses`,
    );
    expect(zeroRes.status()).toBe(200);
    expect(await zeroRes.json()).toEqual([]);

    const firstResp = await postResponseViaApi(
      bobApi,
      created.questionnaire_id,
      reception(0),
    );
    const oneRes = await aliceApi.get(
      `/api/questionnaires/${created.questionnaire_id}/responses`,
    );
    expect(oneRes.status()).toBe(200);
    expect(await oneRes.json()).toHaveLength(1);

    const remaining = Array.from({ length: 249 }, (_, idx) => idx + 1);
    for (let i = 0; i < remaining.length; i += 25) {
      const batch = remaining.slice(i, i + 25);
      await Promise.all(
        batch.map((n) =>
          postResponseViaApi(bobApi, created.questionnaire_id, reception(n)),
        ),
      );
    }

    const allRes = await aliceApi.get(
      `/api/questionnaires/${created.questionnaire_id}/responses`,
    );
    expect(allRes.status()).toBe(200);
    const allJson = (await allRes.json()) as Array<{ response_id: number }>;
    expect(allJson).toHaveLength(250);

    const alice = await asUser("alice");
    await alice.page.goto(`/questionnaires/${created.questionnaire_id}/result`);
    await expect(
      alice.page.locator(".question-result-count").first(),
    ).toContainText("回答 250 件");

    await alice.page.goto(
      `/questionnaires/${created.questionnaire_id}/result/${firstResp.response_id}`,
    );
    await expect(alice.page.locator("body")).toContainText("受付-000");
  });

  test("caches traQ endpoints with singleflight deduplication and zero upstream hits within TTL", async ({
    apiForUser,
  }) => {
    const aliceApi = await apiForUser("alice");

    await resetTraqStats();
    await Promise.all([
      ...Array.from({ length: 10 }, () => aliceApi.get("/api/traq/users")),
      ...Array.from({ length: 10 }, () => aliceApi.get("/api/traq/groups")),
      ...Array.from({ length: 10 }, () => aliceApi.get("/api/traq/stamps")),
      ...Array.from({ length: 10 }, () => aliceApi.get("/api/traq/channels")),
    ]);

    const firstStats = await getTraqStats();
    expect(firstStats["/users"] ?? 0).toBeLessThanOrEqual(1);
    expect(firstStats["/groups"] ?? 0).toBeLessThanOrEqual(1);
    expect(firstStats["/stamps"] ?? 0).toBeLessThanOrEqual(1);
    expect(firstStats["/channels"] ?? 0).toBeLessThanOrEqual(1);

    await resetTraqStats();
    const responses = await Promise.all([
      ...Array.from({ length: 10 }, () => aliceApi.get("/api/traq/users")),
      ...Array.from({ length: 10 }, () => aliceApi.get("/api/traq/groups")),
      ...Array.from({ length: 10 }, () => aliceApi.get("/api/traq/stamps")),
      ...Array.from({ length: 10 }, () => aliceApi.get("/api/traq/channels")),
    ]);
    for (const r of responses) {
      expect(r.status()).toBe(200);
    }

    const warmStats = await getTraqStats();
    expect(warmStats["/users"] ?? 0).toBe(0);
    expect(warmStats["/groups"] ?? 0).toBe(0);
    expect(warmStats["/stamps"] ?? 0).toBe(0);
    expect(warmStats["/channels"] ?? 0).toBe(0);
  });

  test("allows >1000 codepoint max_length with Japanese/emoji/newlines and rejects exceeding count", async ({
    asUser,
    apiForUser,
  }) => {
    const aliceApi = await apiForUser("alice");
    const created = await createQuestionnaireViaApi(aliceApi, {
      title: uniqueTag("部誌の原稿募集"),
      questions: [
        question.text("あらすじ", { required: true, maxLength: 2000 }),
        question.textLong("本文", { required: true, maxLength: 2000 }),
      ],
    });

    const short1500 = `${"あ".repeat(1200)}${"🎉".repeat(100)}${"a".repeat(200)}`;
    const long1500 = `${"行あ\n".repeat(300)}${"🎉".repeat(200)}${"x".repeat(400)}`;
    expect([...short1500].length).toBe(1500);
    expect([...long1500].length).toBe(1500);

    const bob = await asUser("bob");
    await bob.page.goto(
      `/questionnaires/${created.questionnaire_id}/responses/new`,
    );

    const qEls = bob.page.locator(".question-element-container");
    await qEls.nth(0).locator("input").fill(short1500);
    await qEls.nth(1).locator("textarea").fill(long1500);

    const submitBtn = bob.page.getByRole("button", { name: "送信" });
    await expect(submitBtn).toBeEnabled();
    await submitBtn.click();
    await expect(bob.page).toHaveURL(/\/responses\/\d+$/);

    const carolApi = await apiForUser("carol");
    const carol = await asUser("carol");
    await carol.page.goto(
      `/questionnaires/${created.questionnaire_id}/responses/new`,
    );
    const carolEls = carol.page.locator(".question-element-container");
    await carolEls.nth(0).locator("input").fill("あ".repeat(2001));
    await expect(carolEls.nth(0).locator(".error-message")).toContainText(
      "2000文字以内",
    );
    await expect(
      carol.page.getByRole("button", { name: "送信" }),
    ).toBeDisabled();

    const apiOverLimit = await carolApi.post(
      `/api/questionnaires/${created.questionnaire_id}/responses`,
      {
        data: {
          is_draft: false,
          body: answers(created, { あらすじ: "🎉".repeat(2001), 本文: "ok" }),
        },
      },
    );
    expect(apiOverLimit.status()).toBe(400);
  });
});
