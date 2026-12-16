import fs from 'node:fs/promises';
import type { Locator, Page } from '@playwright/test';
import { test, expect } from '../fixtures/test';
import { createQuestionnaireViaApi, getBaseUrl, postResponseViaApi, uniqueTag } from '../helpers/api';

type Rect = { x: number; y: number; width: number; height: number };
const overlaps = (a: Rect, b: Rect) =>
  a.x < b.x + b.width && b.x < a.x + a.width && a.y < b.y + b.height && b.y < a.y + a.height;

const selectExportOption = async (page: Page, combobox: Locator, optionLabel: string) => {
  await combobox.click();
  const overlay = page.locator('.base-select-overlay').last();
  await expect(overlay).toBeVisible();
  await overlay.locator('[role="option"]', { hasText: optionLabel }).first().click();
  await expect(overlay).toBeHidden();
};

test.describe('CUJ-04: Duplicate Responses, Anonymous Questionnaires, Aggregated Results & Export', () => {
  test('multi-response statistics, individual pagination, and MD/CSV/JSON export (preview + download)', async ({
    asUser,
    apiForUser,
  }) => {
    const aliceApi = await apiForUser('alice');
    const bobApi = await apiForUser('bob');
    const carolApi = await apiForUser('carol');

    const title = uniqueTag('CUJ04 集計と出力');
    const created = await createQuestionnaireViaApi(aliceApi, {
      title,
      response_viewable_by: 'anyone',
      is_anonymous: false,
      is_duplicate_answer_allowed: true,
      questions: [
        {
          question_type: 'SingleChoice',
          title: '単一',
          description: '',
          is_required: true,
          options: ['Apple', 'Banana'],
        },
        {
          question_type: 'MultipleChoice',
          title: '複数',
          description: '',
          is_required: true,
          options: ['Tag1', 'Tag2', 'Tag3'],
        },
        {
          question_type: 'Number',
          title: '数値',
          description: '',
          is_required: true,
          min_value: 0,
          max_value: 100,
        },
        {
          question_type: 'Scale',
          title: '目盛り',
          description: '',
          is_required: true,
          min_value: 1,
          max_value: 5,
        },
        {
          question_type: 'Text',
          title: '短文',
          description: '',
          is_required: true,
        },
        {
          question_type: 'TextLong',
          title: '長文',
          description: '',
          is_required: true,
        },
      ],
    });

    const [qSingle, qMulti, qNum, qScale, qText, qLong] = created.questions;

    await postResponseViaApi(bobApi, created.questionnaire_id, [
      { question_id: qSingle!.question_id, question_type: 'SingleChoice', answer: 'Apple' },
      { question_id: qMulti!.question_id, question_type: 'MultipleChoice', answer: ['Tag1', 'Tag2'] },
      { question_id: qNum!.question_id, question_type: 'Number', answer: 10 },
      { question_id: qScale!.question_id, question_type: 'Scale', answer: 4 },
      { question_id: qText!.question_id, question_type: 'Text', answer: 'bob-first' },
      { question_id: qLong!.question_id, question_type: 'TextLong', answer: 'long-first' },
    ]);

    await postResponseViaApi(bobApi, created.questionnaire_id, [
      { question_id: qSingle!.question_id, question_type: 'SingleChoice', answer: 'Banana' },
      { question_id: qMulti!.question_id, question_type: 'MultipleChoice', answer: ['Tag1', 'Tag3'] },
      { question_id: qNum!.question_id, question_type: 'Number', answer: 20 },
      { question_id: qScale!.question_id, question_type: 'Scale', answer: 2 },
      { question_id: qText!.question_id, question_type: 'Text', answer: 'bob-second' },
      { question_id: qLong!.question_id, question_type: 'TextLong', answer: 'long-second' },
    ]);

    await postResponseViaApi(carolApi, created.questionnaire_id, [
      { question_id: qSingle!.question_id, question_type: 'SingleChoice', answer: 'Apple' },
      { question_id: qMulti!.question_id, question_type: 'MultipleChoice', answer: ['Tag1'] },
      { question_id: qNum!.question_id, question_type: 'Number', answer: 30 },
      { question_id: qScale!.question_id, question_type: 'Scale', answer: 5 },
      { question_id: qText!.question_id, question_type: 'Text', answer: 'carol-first' },
      { question_id: qLong!.question_id, question_type: 'TextLong', answer: 'long-third' },
    ]);

    const alice = await asUser('alice');
    const { page } = alice;

    const detailRes = await aliceApi.get(`/api/questionnaires/${created.questionnaire_id}`);
    expect(detailRes.status()).toBe(200);
    const detailJson = await detailRes.json();
    expect(detailJson.response_count).toBe(3);
    expect(detailJson.respondent_count).toBe(2);

    await page.goto(`/questionnaires/${created.questionnaire_id}`);
    const userSection = page.locator('.sidebar-section', { hasText: 'ユーザー' });
    await expect(userSection).toContainText('回答済み (3)');
    await expect(userSection).toContainText('@bob');
    await expect(userSection).toContainText('(2)');

    await page.getByRole('link', { name: '結果を見る' }).click();
    await expect(page).toHaveURL(new RegExp(`/questionnaires/${created.questionnaire_id}/result$`));
    await expect(page.locator('main')).toContainText('bob-first');
    await expect(page.locator('main')).toContainText('carol-first');

    await page.locator('a.clickable-user-chip-link').first().click();
    await expect(page).toHaveURL(new RegExp(`/questionnaires/${created.questionnaire_id}/result/\\d+$`));
    const firstResponseUrl = page.url();
    await page.locator('.base-paginator-next').first().click();
    await expect(page).not.toHaveURL(firstResponseUrl);
    await page.locator('.base-paginator-prev').first().click();
    await expect(page).toHaveURL(firstResponseUrl);

    await page.getByRole('link', { name: '結果画面に戻る' }).first().click();
    await expect(page).toHaveURL(new RegExp(`/questionnaires/${created.questionnaire_id}/result$`));

    await page.getByRole('button', { name: '出力' }).click();
    const dialog = page.locator('.base-dialog');
    await expect(dialog).toBeVisible();
    const targetCombobox = dialog.locator('[role="combobox"]').nth(0);
    const formatCombobox = dialog.locator('[role="combobox"]').nth(1);
    const preview = dialog.locator('textarea.export-preview');

    await selectExportOption(page, targetCombobox, '集計結果');
    await selectExportOption(page, formatCombobox, 'JSON (.json)');
    const summaryJson = JSON.parse(await preview.inputValue()) as {
      questionnaire: { questionnaire_id: number; question_count: number };
      summary: {
        response_count: number;
        questions: Array<{
          question_type: string;
          response_count: number;
          option_counts?: Record<string, number>;
          min?: number;
          max?: number;
          average?: number;
          samples?: string[];
        }>;
      };
    };
    expect(summaryJson.questionnaire.questionnaire_id).toBe(created.questionnaire_id);
    expect(summaryJson.questionnaire.question_count).toBe(6);
    expect(summaryJson.summary.response_count).toBe(3);
    expect(summaryJson.summary.questions.find((q) => q.question_type === 'SingleChoice')?.option_counts).toEqual({
      Apple: 2,
      Banana: 1,
    });
    expect(summaryJson.summary.questions.find((q) => q.question_type === 'MultipleChoice')?.option_counts).toEqual({
      Tag1: 3,
      Tag2: 1,
      Tag3: 1,
    });
    const numSummary = summaryJson.summary.questions.find((q) => q.question_type === 'Number');
    expect(numSummary?.min).toBe(10);
    expect(numSummary?.max).toBe(30);
    expect(numSummary?.average).toBe(20);

    const [summaryDownload] = await Promise.all([
      page.waitForEvent('download'),
      dialog.getByRole('button', { name: /ダウンロード/ }).click(),
    ]);
    const summaryPath = await summaryDownload.path();
    expect(summaryPath).toBeTruthy();
    const summaryFileText = await fs.readFile(summaryPath!, 'utf8');
    const summaryFileJson = JSON.parse(summaryFileText) as { summary: { response_count: number } };
    expect(summaryFileJson.summary.response_count).toBe(3);

    await selectExportOption(page, targetCombobox, '個別の回答');
    await selectExportOption(page, formatCombobox, 'CSV (.csv)');
    const csvPreview = await preview.inputValue();
    expect(csvPreview).toContain('bob-first');
    expect(csvPreview).toContain('carol-first');

    const [csvDownload] = await Promise.all([
      page.waitForEvent('download'),
      dialog.getByRole('button', { name: /ダウンロード/ }).click(),
    ]);
    const csvPath = await csvDownload.path();
    const csvFileText = await fs.readFile(csvPath!, 'utf8');
    expect(csvFileText).toContain('bob-first');

    await selectExportOption(page, formatCombobox, 'Markdown (.md)');
    const mdPreview = await preview.inputValue();
    expect(mdPreview).toContain('bob-first');

    // モーダルの <dialog> の中で開いたセレクトは、Escape でそれだけが閉じる
    await targetCombobox.click();
    const selectOverlay = page.locator('.base-select-overlay');
    await expect(selectOverlay).toBeVisible();
    // 位置は CSS のアンカー配置で決まる: セレクトの真下に左端を揃え、幅はセレクト以上
    const comboboxBox = (await dialog.locator('.base-select').first().boundingBox())!;
    const overlayBox = (await selectOverlay.boundingBox())!;
    expect(Math.abs(overlayBox.x - comboboxBox.x)).toBeLessThanOrEqual(1);
    expect(overlayBox.y).toBeGreaterThanOrEqual(comboboxBox.y + comboboxBox.height);
    expect(overlayBox.y).toBeLessThanOrEqual(comboboxBox.y + comboboxBox.height + 4);
    expect(overlayBox.width).toBeGreaterThanOrEqual(comboboxBox.width - 1);
    await page.keyboard.press('Escape');
    await expect(selectOverlay).toBeHidden();
    await expect(dialog).toBeVisible();

    // トーストはダイアログの上に出て、閉じるボタンを押せる (ダイアログの外は inert になる)
    await page.setViewportSize({ width: 640, height: 360 });
    await dialog.getByRole('button', { name: 'コピー' }).click();
    const toast = page.locator('.base-toast-message').first();
    await expect(toast).toBeVisible();
    const header = dialog.locator('.base-dialog-header');
    await expect.poll(async () => {
      const box = (await header.boundingBox())!;
      return (await toast.boundingBox())!.y - box.y - box.height;
    }).toBeGreaterThanOrEqual(0);
    await toast.getByRole('button', { name: '閉じる' }).click();
    await expect(toast).toBeHidden();

    // Escape でダイアログを閉じると、開いたボタンへフォーカスが戻る
    await page.keyboard.press('Escape');
    await expect(dialog).toBeHidden();
    await expect(page.getByRole('button', { name: '出力', exact: true })).toBeFocused();
  });

  test('export dialog copy notifications stay above the actions on desktop and mobile', async ({
    asUser,
    apiForUser,
  }) => {
    const aliceApi = await apiForUser('alice');
    const bobApi = await apiForUser('bob');
    const created = await createQuestionnaireViaApi(aliceApi, {
      title: uniqueTag('CUJ04 出力通知'),
      questions: [{ question_type: 'Text', title: '回答', description: '', is_required: true }],
    });
    await postResponseViaApi(bobApi, created.questionnaire_id, [
      { question_id: created.questions[0]!.question_id, question_type: 'Text', answer: '確認用の回答' },
    ]);

    const { page, context } = await asUser('alice');
    await context.grantPermissions(['clipboard-read', 'clipboard-write'], {
      origin: new URL(getBaseUrl()).origin,
    });

    const settleAnimations = async (toast: Locator) => {
      await expect(toast).toBeVisible();
      await expect
        .poll(() =>
          toast.evaluate((element) => {
            const animationsSettled = element
              .getAnimations({ subtree: true })
              .every((animation) => animation.playState !== 'running' && !animation.pending);
            const transitionClassesCleared = Array.from(element.classList).every(
              (className) => !className.endsWith('-enter-active') && !className.endsWith('-leave-active'),
            );
            return animationsSettled && transitionClassesCleared;
          }),
        )
        .toBe(true);
    };

    for (const viewport of [
      { width: 800, height: 720 },
      { width: 1024, height: 768 },
      { width: 1280, height: 720 },
      { width: 375, height: 667 },
    ]) {
      await page.setViewportSize(viewport);
      await page.goto(`/questionnaires/${created.questionnaire_id}/result`);
      await page.getByRole('button', { name: '出力', exact: true }).click();
      const dialog = page.locator('dialog[open]');
      await expect(dialog).toBeVisible();
      const header = dialog.locator('.base-dialog-header');
      const actions = dialog.locator('.export-dialog-actions');
      const copyButton = dialog.getByRole('button', { name: 'コピー' });
      const downloadButton = dialog.getByRole('button', { name: /ダウンロード/ });

      const expectToastAboveActions = async (toast: Locator) => {
        await expect(toast).toBeVisible();
        await settleAnimations(toast);
        const [toastBox, headerBox, actionsBox] = await Promise.all([
          toast.boundingBox(),
          header.boundingBox(),
          actions.boundingBox(),
        ]);
        expect(toastBox).not.toBeNull();
        expect(headerBox).not.toBeNull();
        expect(actionsBox).not.toBeNull();
        expect(toastBox!.y).toBeGreaterThanOrEqual(headerBox!.y + headerBox!.height);
        expect(toastBox!.y + toastBox!.height).toBeLessThanOrEqual(actionsBox!.y);
        expect(overlaps(toastBox!, actionsBox!)).toBe(false);
        for (const button of [copyButton, downloadButton]) {
          const buttonBox = await button.boundingBox();
          expect(buttonBox).not.toBeNull();
          expect(overlaps(toastBox!, buttonBox!)).toBe(false);
        }
        expect(toastBox!.x).toBeGreaterThanOrEqual(0);
        expect(toastBox!.x + toastBox!.width).toBeLessThanOrEqual(viewport.width);
        expect(toastBox!.y).toBeGreaterThanOrEqual(0);
        expect(toastBox!.y + toastBox!.height).toBeLessThanOrEqual(viewport.height);
      };

      const expectDownloadWorks = async () => {
        const [download] = await Promise.all([page.waitForEvent('download'), downloadButton.click()]);
        expect(await download.path()).toBeTruthy();
      };

      await copyButton.click();
      const successToast = page.locator('.base-toast-message-success');
      await expect(successToast).toContainText('コピーしました');
      await expectToastAboveActions(successToast);
      await expectDownloadWorks();
      await successToast.getByRole('button', { name: '閉じる' }).click();
      await expect(successToast).toHaveCount(0);

      await page.evaluate(() => {
        Object.defineProperty(navigator.clipboard, 'writeText', {
          configurable: true,
          value: () => Promise.reject(new DOMException('Clipboard write denied', 'NotAllowedError')),
        });
      });
      await copyButton.click();
      const errorToast = page.locator('.base-toast-message-error');
      await expect(errorToast).toContainText('コピーに失敗しました');
      await expectToastAboveActions(errorToast);
      await expectDownloadWorks();
      await errorToast.getByRole('button', { name: '閉じる' }).click();
      await expect(errorToast).toHaveCount(0);
      await page.evaluate(() => {
        delete (navigator.clipboard as unknown as Record<string, unknown>).writeText;
      });

      await page.keyboard.press('Escape');
      await expect(dialog).toHaveCount(0);

      // ダイアログ外の通常通知は元の位置のまま
      await page.getByRole('button', { name: '回答済みのユーザーへのメンションをコピー' }).click();
      const normalToast = page.locator('.base-toast-message-success');
      await expect(normalToast).toContainText('回答者一覧をコピーしました');
      await settleAnimations(normalToast);
      const normalBox = (await normalToast.boundingBox())!;
      const appHeaderBox = (await page.locator('header.header').boundingBox())!;
      if (viewport.width > 768) {
        expect(normalBox.y).toBeGreaterThan(viewport.height / 2);
        expect(normalBox.x + normalBox.width).toBeGreaterThan(viewport.width - 40);
      } else {
        expect(normalBox.y).toBeGreaterThanOrEqual(appHeaderBox.y + appHeaderBox.height);
        expect(normalBox.y).toBeLessThanOrEqual(appHeaderBox.y + appHeaderBox.height + 20);
      }
      await normalToast.getByRole('button', { name: '閉じる' }).click();
      await expect(normalToast).toHaveCount(0);
    }
  });

  test('anonymous questionnaire never leaks respondent IDs across APIs, UI, or exports', async ({
    asUser,
    apiForUser,
  }) => {
    const aliceApi = await apiForUser('alice');
    const bobApi = await apiForUser('bob');
    const carolApi = await apiForUser('carol');

    const title = uniqueTag('CUJ04 匿名保護');
    const created = await createQuestionnaireViaApi(aliceApi, {
      title,
      response_viewable_by: 'anyone',
      is_anonymous: true,
      is_duplicate_answer_allowed: false,
      questions: [
        {
          question_type: 'Text',
          title: '秘密意見',
          description: '',
          is_required: true,
        },
      ],
    });
    const qId = created.questions[0]!.question_id;

    const bobAnonResp = await postResponseViaApi(bobApi, created.questionnaire_id, [
      { question_id: qId, question_type: 'Text', answer: 'anon-alpha-opinion' },
    ]);
    await postResponseViaApi(carolApi, created.questionnaire_id, [
      { question_id: qId, question_type: 'Text', answer: 'anon-beta-opinion' },
    ]);

    for (const api of [aliceApi, bobApi]) {
      const detailRes = await api.get(`/api/questionnaires/${created.questionnaire_id}`);
      expect(detailRes.status()).toBe(200);
      const detail = await detailRes.json();
      expect(detail.respondents).toEqual([]);
      expect(detail.respondent_count).toBe(2);
      expect(detail.response_count).toBe(2);

      const responsesRes = await api.get(`/api/questionnaires/${created.questionnaire_id}/responses`);
      expect(responsesRes.status()).toBe(200);
      const responses = (await responsesRes.json()) as Array<Record<string, unknown>>;
      expect(responses).toHaveLength(2);
      for (const r of responses) {
        expect(Object.prototype.hasOwnProperty.call(r, 'respondent')).toBe(false);
        expect(r.is_anonymous).toBe(true);
      }

      const singleRes = await api.get(`/api/responses/${bobAnonResp.response_id}`);
      expect(singleRes.status()).toBe(200);
      const singleJson = (await singleRes.json()) as Record<string, unknown>;
      expect(Object.prototype.hasOwnProperty.call(singleJson, 'respondent')).toBe(false);
      expect(singleJson.is_anonymous).toBe(true);
    }

    const dave = await asUser('dave');
    const { page } = dave;
    await page.goto(`/questionnaires/${created.questionnaire_id}/result`);

    await expect(page.locator('body')).toContainText('anon-alpha-opinion');
    await expect(page.locator('body')).toContainText('anon-beta-opinion');
    await expect(page.locator('a.clickable-user-chip-link')).toHaveCount(0);

    const bodyText = await page.locator('main').innerText();
    expect(bodyText).not.toContain('bob');
    expect(bodyText).not.toContain('carol');

    await page.getByRole('button', { name: '出力' }).click();
    const dialog = page.locator('.base-dialog');
    await expect(dialog).toBeVisible();
    const targetCombobox = dialog.locator('[role="combobox"]').nth(0);
    const formatCombobox = dialog.locator('[role="combobox"]').nth(1);
    await selectExportOption(page, targetCombobox, '個別の回答');
    const preview = dialog.locator('textarea.export-preview');

    for (const fmt of ['Markdown (.md)', 'CSV (.csv)', 'JSON (.json)']) {
      await selectExportOption(page, formatCombobox, fmt);
      const text = await preview.inputValue();
      expect(text).toContain('anon-alpha-opinion');
      expect(text).not.toContain('bob');
      expect(text).not.toContain('carol');

      const [dl] = await Promise.all([
        page.waitForEvent('download'),
        dialog.getByRole('button', { name: /ダウンロード/ }).click(),
      ]);
      const dlPath = await dl.path();
      const dlText = await fs.readFile(dlPath!, 'utf8');
      expect(dlText).toContain('anon-alpha-opinion');
      expect(dlText).not.toContain('bob');
      expect(dlText).not.toContain('carol');
    }
  });
});
