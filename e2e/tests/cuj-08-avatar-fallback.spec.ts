import { test, expect } from "../fixtures/test";
import { createQuestionnaireViaApi, uniqueTag } from "../helpers/api";

test.describe("CUJ-08: Avatar fallback on failed image loads", () => {
  test("header and user chips replace failed avatar images with the existing account icon", async ({
    asUser,
    apiForUser,
  }) => {
    const aliceApi = await apiForUser("alice");
    const created = await createQuestionnaireViaApi(aliceApi, {
      title: uniqueTag("CUJ08-AvatarFallback"),
      target: { users: ["bob"], groups: [] },
      admin: { users: ["alice", "bob"], groups: [] },
    });

    const session = await asUser("alice");
    const { page } = session;
    session.allowConsoleError(/Failed to load resource/);

    const failedAvatarUrls: string[] = [];
    await page.route(
      /^https:\/\/image-proxy\.trap\.jp\/icon\//,
      async (route) => {
        failedAvatarUrls.push(route.request().url());
        await route.abort();
      },
    );

    await page.setViewportSize({ width: 375, height: 667 });
    await page.goto(`/questionnaires/${created.questionnaire_id}`);

    const headerAction = page.locator(".header-action-responses");
    await expect(headerAction).toBeVisible();
    await expect
      .poll(() => failedAvatarUrls.some((url) => url.includes("/icon/alice?")))
      .toBe(true);
    await expect(headerAction.locator("img")).toHaveCount(0);
    await expect(headerAction.locator("svg")).toHaveCount(1);
    const headerBox = (await headerAction.boundingBox())!;
    expect(headerBox.width).toBe(32);
    expect(headerBox.height).toBe(32);

    const sidebar = page.locator(".detail-sidebar");
    await sidebar.scrollIntoViewIfNeeded();
    await expect(sidebar.locator("svg.user-chip-avatar")).toHaveCount(4);
    await expect(sidebar.locator("img.user-chip-avatar")).toHaveCount(0);
    expect(failedAvatarUrls.some((url) => url.includes("/icon/bob?"))).toBe(
      true,
    );
    for (const icon of await sidebar.locator("svg.user-chip-avatar").all()) {
      const box = (await icon.boundingBox())!;
      expect(box.width).toBe(18);
      expect(box.height).toBe(18);
    }
  });
});
