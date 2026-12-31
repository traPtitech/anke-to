import { expect, test } from '../fixtures/test';
import { createQuestionnaireViaApi, uniqueTag } from '../helpers/api';
import { questionnaire } from '../helpers/builders';

const messageUrl = (id: string) => `https://q.trap.jp/messages/${id}`;
const announcement = messageUrl('66666666-6666-4666-8666-666666666601');
const reply = messageUrl('66666666-6666-4666-8666-666666666602');
const privateMessage = messageUrl('66666666-6666-4666-8666-666666666699');

const describedBy = (title: string, description: string) =>
  questionnaire(title, { description, admin: { users: ['alice'], groups: [] } });

test('説明の traQ のメッセージを添付や引用の引用ごと展開し、一覧ではリンクのまま出す', async ({ asUser }) => {
  const { page, api } = await asUser('alice');
  const title = uniqueTag('引用つきの告知');
  const { questionnaire_id } = await createQuestionnaireViaApi(api, describedBy(title, announcement));

  await page.goto(`/questionnaires/${questionnaire_id}`);
  const quotes = page.getByRole('article', { name: '引用された traQ のメッセージ' });
  // 互いに引用し合う投稿でも、引用の引用で止まる
  await expect(quotes).toHaveCount(2);

  const quote = quotes.first();
  await expect(quote).toContainText('ボブ');
  await expect(quote.locator('strong', { hasText: '集合場所' })).toBeVisible();
  await expect(quote.getByRole('link', { name: '#general/dev' }).last()).toHaveAttribute('href', announcement);
  await expect(quote).toContainText('(編集済み)');
  await expect(quote.getByRole('link', { name: 'しおり.pdf' })).toBeVisible();

  const image = quote.getByRole('img', { name: '地図.png' });
  await expect
    .poll(() => image.evaluate((img) => (img instanceof HTMLImageElement ? img.naturalWidth : 0)))
    .toBeGreaterThan(0);
  const box = await image.boundingBox();
  expect(box && box.width / box.height).toBeCloseTo(2, 1);

  const nested = quotes.nth(1);
  await expect(nested).toContainText('集合場所はどこですか？');
  // 展開しない段では、本文のリンクを残す
  await expect(nested.getByRole('link', { name: announcement })).toBeVisible();

  await page.setViewportSize({ width: 320, height: 640 });
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(320);

  await page.goto(`/explorer?search=${encodeURIComponent(title)}`);
  await expect(page.getByRole('link', { name: announcement })).toBeVisible();
  await expect(quotes).toHaveCount(0);
});

test('公開チャンネルにないメッセージは中身を見せず、traQ へのリンクを残す', async ({ asUser }) => {
  const { page, api, allowConsoleError } = await asUser('alice');
  allowConsoleError(/404/);
  const { questionnaire_id } = await createQuestionnaireViaApi(
    api,
    describedBy(uniqueTag('見られない引用'), `${privateMessage}\n${reply}`),
  );

  await page.goto(`/questionnaires/${questionnaire_id}`);
  await expect(page.getByRole('link', { name: '表示できないメッセージ' })).toHaveAttribute('href', privateMessage);
  await expect(page.getByText('集合場所はどこですか？').first()).toBeVisible();
  await expect(page.getByText('秘密の相談')).toHaveCount(0);

  const res = await api.get('/api/traq/messages/66666666-6666-4666-8666-666666666699');
  expect(res.status()).toBe(404);
  expect(await res.text()).not.toContain('秘密の相談');
});
