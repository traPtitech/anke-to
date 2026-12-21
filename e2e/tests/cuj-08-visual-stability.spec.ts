import type { Page } from '@playwright/test';
import { test, expect } from '../fixtures/test';
import {
  createQuestionnaireViaApi,
  postResponseViaApi,
  uniqueTag,
} from '../helpers/api';

// 通常のブラウザと同じくスクロールバーが幅を取る状態にして、ガター変化を測れるようにする。
// Playwright の既定の headless は --hide-scrollbars を付けるため、そのままでは差が出ない。
test.use({ launchOptions: { ignoreDefaultArgs: ['--hide-scrollbars'] } });

const settleFrames = (page: Page) =>
  page.evaluate(
    () =>
      new Promise<void>((resolve) => {
        requestAnimationFrame(() => requestAnimationFrame(() => resolve()));
      }),
  );

const readMainMetrics = (page: Page) =>
  page.evaluate(() => {
    const main = document.getElementById('app-main')!;
    return {
      clientWidth: main.clientWidth,
      offsetWidth: main.offsetWidth,
      scrollbarWidth: main.offsetWidth - main.clientWidth,
      scrollHeight: main.scrollHeight,
      clientHeight: main.clientHeight,
      scrollTop: main.scrollTop,
    };
  });

// locator.boundingBox() は要素が現れるまで待つため、描画前の位置確認には使わない
const readActionsBoxWithoutWaiting = (page: Page) =>
  page.evaluate(() => {
    const element = document.querySelector('.questionnaire-actions-container');
    if (!element) return null;
    const rect = element.getBoundingClientRect();
    return { x: rect.x, y: rect.y, width: rect.width, height: rect.height };
  });

test.describe('CUJ-08: Visual stability (gutter, dialog, async layout shift)', () => {
  test('explorer keeps its content position and gutter when the result count changes', async ({
    asUser,
    apiForUser,
  }) => {
    const aliceApi = await apiForUser('alice');
    const prefix = uniqueTag('CUJ08-Gutter');
    await Promise.all(
      Array.from({ length: 12 }, (_, index) =>
        createQuestionnaireViaApi(aliceApi, {
          title: `${prefix}-${String(index).padStart(2, '0')}`,
        }),
      ),
    );

    const { page } = await asUser('alice');
    const explorer = page.locator('.explorer-page');
    const search = page.getByLabel('アンケートのタイトルで検索').first();
    const boxOf = async () => {
      const box = (await explorer.boundingBox())!;
      return { x: box.x, width: box.width };
    };

    await page.setViewportSize({ width: 1280, height: 800 });
    await page.goto(`/explorer?search=${encodeURIComponent(prefix)}`);
    await expect(page.locator('.card-list .card')).toHaveCount(12);
    await expect(page.locator('.tab-row button', { hasText: 'すべて' })).toContainText('12');
    await settleFrames(page);

    const initialBox = await boxOf();
    const initialMain = await readMainMetrics(page);
    expect(initialMain.scrollHeight).toBeGreaterThan(initialMain.clientHeight);

    // 検索で結果が 1 件に絞られると縦スクロールバーが消える
    await search.fill(`${prefix}-00`);
    await expect(page.locator('.card-list .card')).toHaveCount(1);
    await settleFrames(page);
    const narrowedBox = await boxOf();
    const narrowedMain = await readMainMetrics(page);
    expect(narrowedMain.scrollHeight).toBeLessThanOrEqual(narrowedMain.clientHeight);
    expect(narrowedMain.clientWidth).toBe(initialMain.clientWidth);
    expect(Math.abs(narrowedBox.x - initialBox.x)).toBeLessThanOrEqual(0.5);
    expect(Math.abs(narrowedBox.width - initialBox.width)).toBeLessThanOrEqual(0.5);

    // 検索を解除して結果が増えても同じ位置・幅に戻る
    await search.fill(prefix);
    await expect(page.locator('.card-list .card')).toHaveCount(12);
    await settleFrames(page);
    const restoredBox = await boxOf();
    const restoredMain = await readMainMetrics(page);
    expect(restoredMain.scrollHeight).toBeGreaterThan(restoredMain.clientHeight);
    expect(restoredMain.clientWidth).toBe(initialMain.clientWidth);
    expect(Math.abs(restoredBox.x - initialBox.x)).toBeLessThanOrEqual(0.5);
    expect(Math.abs(restoredBox.width - initialBox.width)).toBeLessThanOrEqual(0.5);

    // 狭い画面では検索欄が隠れるため、0 件のタブへ切り替えてガターの変化を確かめる
    await page.setViewportSize({ width: 375, height: 667 });
    await page.goto(`/explorer?search=${encodeURIComponent(prefix)}`);
    await expect(page.locator('.card-list .card')).toHaveCount(12);
    await expect(page.locator('.tab-row button', { hasText: 'すべて' })).toContainText('12');
    await settleFrames(page);
    const mobileBox = await boxOf();
    const mobileMain = await readMainMetrics(page);
    expect(mobileMain.scrollHeight).toBeGreaterThan(mobileMain.clientHeight);

    await page.locator('.tab-row button', { hasText: '回答済み' }).click();
    await expect(page.locator('.card-list .card')).toHaveCount(0);
    await expect(page.locator('.state-box')).toBeVisible();
    await settleFrames(page);
    const emptyBox = await boxOf();
    const emptyMain = await readMainMetrics(page);
    expect(emptyMain.scrollHeight).toBeLessThanOrEqual(emptyMain.clientHeight);
    expect(emptyMain.clientWidth).toBe(mobileMain.clientWidth);
    expect(Math.abs(emptyBox.x - mobileBox.x)).toBeLessThanOrEqual(0.5);
    expect(Math.abs(emptyBox.width - mobileBox.width)).toBeLessThanOrEqual(0.5);
  });

  test('export dialog keeps the result page gutter, background position, and scroll position stable', async ({
    asUser,
    apiForUser,
  }) => {
    const aliceApi = await apiForUser('alice');
    const bobApi = await apiForUser('bob');
    const created = await createQuestionnaireViaApi(aliceApi, {
      title: uniqueTag('CUJ08-DialogGutter'),
      is_duplicate_answer_allowed: true,
      questions: Array.from({ length: 6 }, (_, index) => ({
        question_type: 'Text' as const,
        title: `設問 ${index + 1}`,
        description: '',
        is_required: true,
      })),
    });
    for (let responseIndex = 0; responseIndex < 3; responseIndex++) {
      await postResponseViaApi(
        bobApi,
        created.questionnaire_id,
        created.questions.map((question) => ({
          question_id: question.question_id,
          question_type: 'Text' as const,
          answer: `回答 ${responseIndex + 1} の本文 `.repeat(8),
        })),
      );
    }

    const { page } = await asUser('alice');
    const main = page.locator('#app-main');
    const content = page.locator('.questionnaire-result-container');
    const snapshot = async () => {
      const box = (await content.boundingBox())!;
      const metrics = await readMainMetrics(page);
      return {
        clientWidth: metrics.clientWidth,
        scrollTop: metrics.scrollTop,
        scrollable: metrics.scrollHeight > metrics.clientHeight,
        x: box.x,
        width: box.width,
      };
    };

    for (const viewport of [
      { width: 1280, height: 800 },
      { width: 375, height: 667 },
    ]) {
      await page.setViewportSize(viewport);
      await page.goto(`/questionnaires/${created.questionnaire_id}/result`);
      await expect(content).toBeVisible();
      const exportButton = page.getByRole('button', { name: '出力', exact: true });
      await expect(exportButton).toBeVisible();
      await expect.poll(async () => (await snapshot()).scrollable).toBe(true);

      // ダイアログを開く前のスクロール位置を保ち、Playwright の自動スクロールを避けて開く
      await main.evaluate((element) => {
        element.scrollTop = 300;
      });
      await expect.poll(() => main.evaluate((element) => element.scrollTop)).toBeGreaterThan(0);
      await settleFrames(page);
      const before = await snapshot();

      await exportButton.evaluate((element) => (element as HTMLElement).click());
      const dialog = page.locator('dialog[open]');
      await expect(dialog).toBeVisible();
      await expect(dialog).toContainText('出力対象');
      await settleFrames(page);
      const during = await snapshot();
      expect(during.clientWidth).toBe(before.clientWidth);
      expect(Math.abs(during.x - before.x)).toBeLessThanOrEqual(0.5);
      expect(Math.abs(during.width - before.width)).toBeLessThanOrEqual(0.5);
      expect(Math.abs(during.scrollTop - before.scrollTop)).toBeLessThanOrEqual(1);

      await page.keyboard.press('Escape');
      await expect(dialog).toHaveCount(0);
      await settleFrames(page);
      const after = await snapshot();
      expect(after.clientWidth).toBe(before.clientWidth);
      expect(Math.abs(after.x - before.x)).toBeLessThanOrEqual(0.5);
      expect(Math.abs(after.width - before.width)).toBeLessThanOrEqual(0.5);
      expect(Math.abs(after.scrollTop - before.scrollTop)).toBeLessThanOrEqual(1);
    }
  });

  test('detail page does not move already visible sections when the current user finishes loading', async ({
    asUser,
    apiForUser,
  }) => {
    const aliceApi = await apiForUser('alice');
    const created = await createQuestionnaireViaApi(aliceApi, {
      title: uniqueTag('CUJ08-DetailShift'),
    });
    const { page } = await asUser('alice');

    let releaseMe = () => {};
    let meGate = Promise.resolve();
    await page.route('**/api/traq/users/me', async (route) => {
      await meGate;
      await route.continue();
    });

    const actions = page.locator('.questionnaire-actions-container');
    const editLink = page.getByRole('link', { name: '編集する' });

    for (const viewport of [
      { width: 1280, height: 800 },
      { width: 375, height: 667 },
    ]) {
      await page.setViewportSize(viewport);
      meGate = new Promise<void>((resolve) => {
        releaseMe = resolve;
      });
      const detailResponse = page.waitForResponse(
        (response) =>
          response.request().method() === 'GET' &&
          new RegExp(`/api/questionnaires/${created.questionnaire_id}(?:\\?.*)?$`).test(response.url()),
      );
      await page.goto(`/questionnaires/${created.questionnaire_id}`);
      await detailResponse;
      await settleFrames(page);

      // 管理者情報が届く前に描画済みのセクション位置を控える
      // 読み込み中は要素がまだ無いので、ここでは待たずに取得する
      const before = await readActionsBoxWithoutWaiting(page);

      releaseMe();
      await expect(editLink).toBeVisible();
      await settleFrames(page);
      const after = await actions.boundingBox();
      expect(after).not.toBeNull();
      if (before) {
        expect(Math.abs(after!.y - before.y)).toBeLessThanOrEqual(1);
      }
    }
  });
});
