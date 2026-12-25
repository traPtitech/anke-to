import { test, expect } from '../fixtures/test';
import { SYSAD_GROUP_ID, uniqueTag, waitForWebhooksMatching } from '../helpers/api';
import type { Locator, Page } from '@playwright/test';
import { selectMember } from '../helpers/select-member';

const selectSingleOption = async (page: Page, trigger: Locator, optionLabel: string) => {
  await trigger.click();
  const overlay = page.locator('.base-select-overlay').last();
  await expect(overlay).toBeVisible();
  await overlay.locator('[role="option"]').filter({ hasText: new RegExp(`^\\s*${optionLabel}\\s*$`) }).first().click();
  await expect(overlay).toBeHidden();
};

test.describe('CUJ-01: Questionnaire Creation & Publication', () => {
  test('all six question actions render their icons in the built app', async ({ asUser }) => {
    const { page } = await asUser('alice');
    await page.goto('/questionnaires/new');
    const toolbar = page.locator('.add-question-toolbar').first();
    for (const name of ['1行テキスト', '長文テキスト', '数値', 'チェックボックス', 'ラジオボタン', '目盛り']) {
      await expect(toolbar.getByRole('button', { name, exact: true }).locator('svg path').first()).toBeVisible();
    }
  });

  test('searches by display name and group name, then selects by keyboard', async ({ asUser }) => {
    const { page } = await asUser('alice');
    await page.setViewportSize({ width: 375, height: 730 });
    await page.goto('/questionnaires/new');
    for (const [label, query, name] of [
      ['対象者のユーザー', 'ﾎﾞﾌﾞ', 'bob'],
      ['対象者のグループ', '@sys', 'SysAd'],
    ] as const) {
      const field = page.getByRole('combobox', { name: label });
      await field.click();
      await expect(field).toBeFocused();
      if (label === '対象者のグループ') {
        await field.fill(SYSAD_GROUP_ID);
        await expect(page.getByText('該当する候補がありません', { exact: true })).toBeVisible();
      }
      await field.fill(query);
      const option = page.getByRole('option', { name: name === 'bob' ? 'bob ボブ' : name, exact: true });
      await expect(option).toBeVisible();
      await expect(field).toHaveAttribute('aria-activedescendant', (await option.getAttribute('id'))!);
      await field.press('Enter');
      await expect(option).toHaveAttribute('aria-selected', 'true');
      await expect(field).toBeInViewport({ ratio: 1 });
      await expect(field).toBeFocused();
      await field.press('Escape');
      const chip = page.getByRole('button', { name: `@${name} の選択を外す`, exact: true });
      await expect(chip).toBeVisible();
      await expect(chip.getByText(`@${name}`, { exact: true })).toBeVisible();
      const height = await chip.evaluate((el) => el.getBoundingClientRect().height);
      expect(height).toBeGreaterThanOrEqual(24);
      expect(height).toBeLessThan(32);
      if (name === 'bob') await expect(chip.locator('img')).toHaveAttribute('src', /\/icon\/bob\?/);
      expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
    }
  });

  test('keeps the input reachable when a long list wraps and tabs past the scrollable listbox', async ({ asUser }) => {
    const { page } = await asUser('alice');
    await page.setViewportSize({ width: 320, height: 568 });
    await page.route('**/api/traq/users', async (route) => {
      const users = Array.from({ length: 100 }, (_, i) => ({
        id: `11111111-1111-4111-8111-${String(i).padStart(12, '0')}`,
        icon_file_id: '99999999-9999-4999-8999-999999999101',
        name: `user${String(i).padStart(2, '0')}`,
        is_bot: false,
      }));
      await route.fulfill({ json: users });
    });
    await page.goto('/questionnaires/new');
    const field = page.getByRole('combobox', { name: '対象者のユーザー' });
    await field.fill('user00');
    await expect(page.getByRole('option', { name: 'user00', exact: true })).toBeVisible();
    await field.press('Enter');
    await expect(page.getByRole('button', { name: '@user00 の選択を外す' })).toBeVisible();
    await field.evaluate((element) => element.scrollIntoView({ block: 'center' }));
    await field.fill('');
    const panel = page.getByRole('listbox', { name: '対象者のユーザー' });
    await expect(panel.getByRole('option').first()).toHaveAttribute('aria-setsize', '100');
    await field.press('ArrowUp');
    const last = panel.getByRole('option', { name: 'user99' });
    await expect(last).toBeInViewport({ ratio: 0.99 });
    await expect(field).toHaveAttribute('aria-activedescendant', (await last.getAttribute('id'))!);
    await field.press('Tab');
    await expect(page.getByRole('button', { name: 'すべて選択' })).toBeFocused();
    await page.keyboard.press('Space');
    await expect(field).toBeInViewport({ ratio: 0.99 });
    await expect(last).toHaveAttribute('aria-selected', 'true');
    await page.keyboard.press('Tab');
    await expect(page.getByRole('combobox', { name: '対象者のグループ' })).toBeFocused();
    await expect(panel).toBeHidden();
  });

  test('dragging reorders options and questions independently', async ({ asUser }) => {
    const { page } = await asUser('alice');
    await page.setViewportSize({ width: 1280, height: 1600 });
    await page.goto('/questionnaires/new');
    await page.getByRole('button', { name: '1行テキスト' }).click();
    await page.getByRole('button', { name: 'ラジオボタン' }).click();
    const cards = page.locator('.question-card');
    const titles = cards.getByPlaceholder('質問 (必須)');
    await titles.first().fill('名前');
    await titles.last().fill('参加日');
    await page.getByPlaceholder('選択肢を追加').fill('土曜');
    await page.getByPlaceholder('選択肢を追加').fill('日曜');
    await page.getByPlaceholder('選択肢 2').blur();

    const choices = page.locator('.choice-group-row .drag-handle');
    await choices.nth(1).dragTo(choices.first(), { steps: 12, targetPosition: { x: 12, y: 2 } });
    await expect(page.getByPlaceholder('選択肢 1')).toHaveValue('日曜');
    await expect(page.getByPlaceholder('選択肢 2')).toHaveValue('土曜');
    await expect(titles.first()).toHaveValue('名前');

    const questions = cards.locator('.question-side-buttons .drag-handle');
    await questions.last().dragTo(questions.first(), { steps: 12, targetPosition: { x: 12, y: 2 } });
    await expect(titles.first()).toHaveValue('参加日');
    await expect(titles.last()).toHaveValue('名前');
    await expect(cards.first().getByPlaceholder('選択肢 1')).toHaveValue('日曜');
  });

  test('multi-select keeps pointer and keyboard navigation in sync', async ({ asUser }) => {
    const { page } = await asUser('alice');
    await page.goto('/questionnaires/new');
    const users = page.getByRole('combobox', { name: '対象者のユーザー' });
    const panel = page.getByRole('listbox', { name: '対象者のユーザー' });
    await users.click();
    await expect(panel).toBeVisible();
    await users.press('Escape');
    await expect(panel).toBeHidden();
    await expect(users).toBeFocused();

    await users.press('ArrowDown');
    await expect(users).toBeFocused();
    await users.press('Tab');
    const selectAll = page.getByRole('button', { name: 'すべて選択' });
    await expect(selectAll).toBeFocused();
    await selectAll.press('Enter');
    await expect(panel.getByRole('option', { name: 'carol', exact: true })).toHaveAttribute('aria-selected', 'true');
    const clearAll = page.getByRole('button', { name: 'すべての選択を外す' });
    await clearAll.press('Space');
    await expect(panel.locator('[aria-selected="true"]')).toHaveCount(0);
    await selectAll.press('Shift+Tab');
    await expect(users).toBeFocused();
    await users.press('Escape');
    await users.press('Tab');
    await expect(page.getByRole('combobox', { name: '対象者のグループ' })).toBeFocused();

    await users.click();
    await panel.getByRole('option', { name: 'carol', exact: true }).click();
    await page.getByRole('button', { name: 'carol の選択を外す' }).click();
    await expect(users).toBeFocused();
    await expect(panel.getByRole('option', { name: 'carol', exact: true })).toHaveAttribute('aria-selected', 'false');
    await page.getByPlaceholder('タイトル (必須)').click();
    await expect(panel).toBeHidden();
  });

  test('narrow screens keep question fields and the calendar within reach', async ({ asUser }) => {
    const { page } = await asUser('alice');
    await page.setViewportSize({ width: 320, height: 568 });
    await page.goto('/questionnaires/new');
    for (const name of ['数値', '目盛り']) {
      await page.getByRole('button', { name, exact: true }).click();
      expect(await page.locator('#app-main').evaluate((el) => el.scrollWidth <= el.clientWidth)).toBe(true);
    }
    await page.locator('.due-date-mode-option').click();
    const input = page.locator('.base-datepicker-input');
    for (const viewport of [
      { width: 320, height: 568 },
      { width: 375, height: 667 },
      { width: 844, height: 390 },
    ]) {
      await page.setViewportSize(viewport);
      await input.evaluate((el) => el.scrollIntoView({ block: 'center' }));
      await input.click();
      const panel = page.locator('.base-datepicker-panel');
      await expect(panel).toBeVisible();
      const field = await input.boundingBox();
      const calendar = await panel.boundingBox();
      if (viewport.width <= 480) expect(calendar!.width).toBeCloseTo(field!.width, 0);
      await expect(panel.locator('.base-datepicker-day[aria-pressed="true"]')).toBeInViewport({ ratio: 0.99 });
      expect(calendar!.x).toBeGreaterThanOrEqual(0);
      expect(calendar!.x + calendar!.width).toBeLessThanOrEqual(viewport.width);
      expect(calendar!.y >= field!.y + field!.height || calendar!.y + calendar!.height <= field!.y).toBe(true);
      await page.keyboard.press('Tab');
      const focusedDay = panel.locator('button.base-datepicker-day:focus');
      await expect(focusedDay).toHaveAttribute('aria-pressed', 'true');
      // 月末は右に移れないので、前日を選ぶ
      await page.keyboard.press('ArrowRight');
      if (await focusedDay.getAttribute('aria-pressed') === 'true') await page.keyboard.press('ArrowLeft');
      await expect(focusedDay).toHaveAttribute('aria-pressed', 'false');
      await page.keyboard.press('Enter');
      await expect(focusedDay).toHaveAttribute('aria-pressed', 'true');
      if (viewport.width > viewport.height) {
        await panel.getByRole('button', { name: '次の月' }).click();
        const lastDay = panel.locator('.base-datepicker-day:enabled').last();
        await lastDay.scrollIntoViewIfNeeded();
        const rect = await lastDay.boundingBox();
        // 座標を指定し、クリック直前の自動スクロールで位置ずれを隠さない
        await page.mouse.click(rect!.x + rect!.width / 2, rect!.y + rect!.height / 2);
        await expect(lastDay).toHaveAttribute('aria-pressed', 'true');
      }
      await page.keyboard.press('Escape');
      await expect(input).toBeFocused();
    }
  });

  test('alice creates and publishes a questionnaire with all 6 question types, validation checks, and webhook notification', async ({
    asUser,
  }) => {
    const alice = await asUser('alice');
    const { page } = alice;

    await page.goto('/questionnaires/new');
    await expect(page.getByPlaceholder('タイトル (必須)')).toBeVisible();

    const adminSection = page.locator('.form-element').filter({ has: page.locator('.form-label', { hasText: /^管理者$/ }) });
    const resetButton = page.getByRole('button', { name: 'リセット' });
    const draftSaveButton = page.getByRole('button', { name: '一時保存' });
    const submitButton = page.getByRole('button', { name: '送信' });

    await expect(adminSection).toContainText('alice');
    await expect(resetButton).toBeDisabled();

    await page.getByPlaceholder('タイトル (必須)').fill('新歓アンケート (書きかけ)');
    await expect(resetButton).toBeEnabled();
    page.once('dialog', (dialog) => dialog.accept());
    await resetButton.click();
    await expect(page.getByPlaceholder('タイトル (必須)')).toHaveValue('');
    await expect(adminSection).toContainText('alice');

    const titleInput = page.getByPlaceholder('タイトル (必須)');
    await titleInput.focus();
    await titleInput.blur();
    await expect(page.locator('.invalid-message')).toContainText('タイトルを入力してください');
    await expect(submitButton).toBeDisabled();

    const title = uniqueTag('新歓オリエンテーション 参加アンケート');
    await titleInput.fill(title);
    await page.getByPlaceholder('説明').fill('**重要**: 当日は [traP](https://trap.jp) の部室に集合です\n- 持ち物: ノート PC');

    await selectMember(page, '対象者のグループ', 'SysAd');
    await selectMember(page, '対象者のユーザー', 'carol');

    const dueSwitch = page.getByRole('switch', { name: '設定する' });
    if (await dueSwitch.isChecked()) {
      await dueSwitch.click();
    }
    await expect(page.locator('.invalid-message')).toContainText('対象者を設定する場合「期限なし」にすることはできません');
    await expect(page.locator('.form-validation-error-messages')).toContainText('対象者が設定されている場合、回答期限は設定必須です');
    await expect(submitButton).toBeDisabled();

    await dueSwitch.click();
    await page.getByRole('button', { name: '3日後' }).click();

    await page.locator('#response-viewable-by-respondents').click();

    await page.getByRole('button', { name: '1行テキスト' }).click();
    await page.getByRole('button', { name: '長文テキスト' }).click();
    await page.getByRole('button', { name: '数値' }).click();
    await page.getByRole('button', { name: 'ラジオボタン' }).click();
    await page.getByRole('button', { name: 'チェックボックス' }).click();
    await page.getByRole('button', { name: '目盛り' }).click();

    const cards = page.locator('.question-card');
    await expect(cards).toHaveCount(6);

    const q1 = cards.nth(0);
    await q1.getByPlaceholder('質問 (必須)').fill('呼んでほしい名前');
    await q1.getByPlaceholder('詳細な説明 (任意)').fill('ハンドルネームでも構いません');
    const q1Max = q1.getByPlaceholder('最大文字数 (任意)');
    await q1Max.fill('0');
    await q1Max.blur();
    const q1MaxVal = await q1Max.inputValue();
    expect(Number(q1MaxVal)).toBeGreaterThanOrEqual(1);
    await q1Max.fill('1500');
    await q1Max.blur();

    const q2 = cards.nth(1);
    await q2.getByPlaceholder('質問 (必須)').fill('興味のある分野と理由');
    await q2.getByPlaceholder('最大文字数 (任意)').fill('1200');
    await q2.getByPlaceholder('最大文字数 (任意)').blur();

    const q3 = cards.nth(2);
    await q3.getByPlaceholder('質問 (必須)').fill('プログラミング経験 (年)');
    await q3.getByPlaceholder('最小値 (任意)').fill('10');
    await q3.getByPlaceholder('最小値 (任意)').blur();
    await q3.getByPlaceholder('最大値 (任意)').fill('5');
    await q3.getByPlaceholder('最大値 (任意)').blur();

    const q4 = cards.nth(3);
    await q4.getByPlaceholder('質問 (必須)').fill('懇親会');
    await q4.getByPlaceholder('選択肢を追加').fill('参加する');
    await q4.getByPlaceholder('選択肢を追加').fill('参加しない');
    const q4RequiredSwitch = q4.locator('.question-card-required-switch input[type="checkbox"]');
    await expect(q4RequiredSwitch).not.toBeChecked();
    await q4.locator('.question-card-required-switch .base-toggleswitch').click();
    await expect(q4RequiredSwitch).toBeChecked();
    await q4.locator('.question-card-required-switch .base-toggleswitch').click();
    await expect(q4RequiredSwitch).not.toBeChecked();

    const q5 = cards.nth(4);
    await q5.getByPlaceholder('質問 (必須)').fill('見学したい班');
    await q5.getByPlaceholder('選択肢を追加').fill('ゲーム班');
    await q5.getByPlaceholder('選択肢を追加').fill('Web班');

    const q6 = cards.nth(5);
    await q6.getByPlaceholder('質問 (必須)').fill('入部への期待');
    await selectSingleOption(page, q6.locator('.base-select').nth(0), '0');
    await selectSingleOption(page, q6.locator('.base-select').nth(1), '5');
    await q6.getByPlaceholder('最小値のラベル (任意)').fill('不安');
    await q6.getByPlaceholder('最大値のラベル (任意)').fill('楽しみ');

    await expect(page.locator('.form-validation-error-messages')).toContainText('数値の最小値は最大値以下を指定してください');
    await expect(submitButton).toBeDisabled();
    await expect(page).toHaveURL(/\/questionnaires\/new$/);

    await q3.getByPlaceholder('最小値 (任意)').fill('-1.5');
    await q3.getByPlaceholder('最小値 (任意)').blur();
    await q3.getByPlaceholder('最大値 (任意)').fill('99.5');
    await q3.getByPlaceholder('最大値 (任意)').blur();

    await q4.getByTitle('質問を複製').click();
    await expect(cards).toHaveCount(7);
    const q4Copy = cards.nth(4);
    await expect(q4Copy.getByPlaceholder('質問 (必須)')).toHaveValue('懇親会');
    await q4Copy.getByPlaceholder('選択肢 1').fill('途中まで参加する');
    await expect(q4.getByPlaceholder('選択肢 1')).toHaveValue('参加する');
    await q4Copy.getByTitle('質問を削除').click();
    await expect(cards).toHaveCount(6);

    await expect(draftSaveButton).toBeEnabled();
    await submitButton.click();

    await expect(page).toHaveURL(/\/questionnaires\/\d+$/);
    await expect(page.getByRole('main')).toBeFocused();
    const createdId = Number(new URL(page.url()).pathname.split('/').pop());
    expect(createdId).toBeGreaterThan(0);

    await expect(page.locator('h1')).toHaveText(title);
    await expect(page.locator('main strong')).toHaveText('重要');
    await expect(page.locator('.sidebar-section', { hasText: '設定' })).toContainText('回答者のみ公開');
    await expect(page.locator('.sidebar-section', { hasText: 'ユーザー' })).toContainText('@SysAd');
    await expect(page.locator('.sidebar-section', { hasText: 'ユーザー' })).toContainText('@carol');
    await expect(page.locator('.sidebar-section', { hasText: '情報' })).toContainText('@alice');

    await page.getByRole('link', { name: '質問一覧を見る' }).click();
    await expect(page).toHaveURL(new RegExp(`/questionnaires/${createdId}/questions$`));
    await expect(page.locator('.question-item')).toHaveCount(6);
    await expect(page.locator('.question-list')).toContainText('呼んでほしい名前');
    await expect(page.locator('.question-list')).toContainText('1500');
    await expect(page.locator('.question-list')).toContainText('1200');
    await expect(page.locator('.question-list')).toContainText('-1.5');
    await expect(page.locator('.question-list')).toContainText('99.5');
    await expect(page.locator('.question-list')).toContainText('参加する');
    await expect(page.locator('.question-list')).toContainText('ゲーム班');
    await expect(page.locator('.question-list')).toContainText('不安');

    const hooks = await waitForWebhooksMatching((w) => w.message.includes(title), 1);
    expect(hooks).toHaveLength(1);
    expect(hooks[0]?.validSignature).toBe(true);
    expect(hooks[0]?.message).toContain(title);
    expect(hooks[0]?.message).toContain('@alice');
    expect(hooks[0]?.message).toContain(`/questionnaires/${createdId}`);
  });
});
