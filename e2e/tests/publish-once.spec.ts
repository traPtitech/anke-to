import { expect, test } from '../fixtures/test';
import { uniqueTag, getWebhooks } from '../helpers/api';

test('公開後に応答だけを失っても再送でアンケートと通知が増えない', async ({ asUser }) => {
  const { page, api, allowConsoleError } = await asUser('alice');
  const title = uniqueTag('新歓展示の担当希望');
  await page.goto('/questionnaires/new');
  await page.getByPlaceholder('タイトル (必須)').fill(title);
  await page.getByRole('button', { name: '1行テキスト' }).click();
  await page.getByPlaceholder('質問 (必須)').fill('担当できる時間帯');
  const submit = page.getByRole('button', { name: '送信' });
  const endpoint = '/api/questionnaires';
  allowConsoleError(/Failed to fetch|ERR_CONNECTION_RESET/);
  let createdId: number | undefined;
  await page.route('**' + endpoint, async (route) => {
    const created = await route.fetch();
    expect(created.status()).toBe(201);
    createdId = (await created.json()).questionnaire_id;
    await route.abort('connectionreset');
  }, { times: 1 });
  await submit.click();
  await expect(page.getByText('アンケートの送信に失敗しました')).toBeVisible();
  await submit.click();
  await expect(page).toHaveURL(`/questionnaires/${createdId}`);
  const response = await api.get(endpoint, { params: { search: title } });
  expect(response.ok()).toBe(true);
  expect((await response.json()).questionnaires).toMatchObject([{ questionnaire_id: createdId }]);
  expect((await getWebhooks()).filter((w) => w.message.includes(title))).toHaveLength(1);
});
