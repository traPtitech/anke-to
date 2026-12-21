import { test, expect } from '../fixtures/test';
import { createQuestionnaireViaApi, postResponseViaApi, uniqueTag, type CreatedResponse } from '../helpers/api';
import { question, answers } from '../helpers/builders';

test('古いタブで別の設問に答えても、他のタブで提出した修正は消えない', async ({ asUser, apiForUser }) => {
  const { page, context, api, allowConsoleError } = await asUser('bob');
  allowConsoleError(/Failed to load resource.*409/);
  const q = await createQuestionnaireViaApi(await apiForUser('alice'), {
    title: uniqueTag('読書会の発表申込'),
    questions: [question.text('発表題目', { required: true }), question.textLong('発表者からの連絡')],
  });
  const draft = await postResponseViaApi(api, q.questionnaire_id, answers(q, { 発表題目: '仮題' }), true);
  const url = '/responses/' + draft.response_id;
  const latest = await context.newPage();
  for (const tab of [page, latest]) {
    await tab.goto(url + '/edit');
    await expect(tab.getByRole('textbox', { name: '発表題目' })).toHaveValue('仮題');
  }
  const current = async () => {
    const body: CreatedResponse = await (await api.get('/api' + url)).json();
    return {
      draft: body.is_draft,
      title: body.body.find((b) => b.question_id === q.questions[0].question_id)?.answer,
      notes: body.body.find((b) => b.question_id === q.questions[1].question_id)?.answer,
    };
  };
  await latest.getByRole('textbox', { name: '発表題目' }).fill('雪国の冒頭を読む');
  await latest.getByRole('button', { name: '送信', exact: true }).click();
  await expect(latest).toHaveURL(new RegExp(url + '$'));
  const before = await current();
  expect(before.title).toBe('雪国の冒頭を読む');
  expect(before.draft).toBe(false);
  await page.bringToFront();
  await page.getByRole('textbox', { name: '発表者からの連絡' }).fill('スライドを使います');
  const reply = page.waitForResponse((res) => res.url().endsWith('/api' + url) && res.request().method() === 'PATCH');
  await page.getByRole('button', { name: '送信', exact: true }).click();
  const res = await reply;
  expect(res.status()).toBe(409);
  await expect(page.getByText(/別の画面で回答が更新/)).toBeVisible();
  await expect(page.getByRole('textbox', { name: '発表者からの連絡' })).toHaveValue('スライドを使います');
  const after = await current();
  expect(after).toEqual(before);
});

test('作成中のアンケートは説明が長くても短いときと同様に再読み込みで復元できる', async ({ asUser }) => {
  const { page, context } = await asUser('alice');
  const title = page.getByPlaceholder('タイトル (必須)');
  const description = page.getByRole('textbox', { name: '説明', exact: true });
  await page.goto('/questionnaires/new');
  await title.fill('新入生歓迎会のお知らせ');
  await description.fill('仮の説明');
  await description.blur();
  const key = 'NewQuestionnaireForm';
  const draft = await page.evaluate((key) => {
    const value = sessionStorage.getItem(key);
    sessionStorage.removeItem(key);
    return value;
  }, key);
  expect(draft).toBeTruthy();
  await context.addCookies([
    {
      url: page.url().replace('/questionnaires/new', '/'),
      name: key,
      value: encodeURIComponent(draft!),
    },
  ]);
  await page.reload();
  await expect(description).toHaveValue('仮の説明');
  expect((await context.cookies()).some((cookie) => cookie.name === key)).toBe(false);
  const text = '新入生歓迎会に参加する方は、当日の集合場所と持ち物を事前にご確認ください。'.repeat(15);
  await description.fill(text);
  await description.blur();
  await expect(description).toHaveValue(text);
  await title.fill('新入生歓迎会の申込受付');
  await title.blur();
  await page.reload();
  await expect(title).toBeVisible();
  expect(await title.inputValue()).toBe('新入生歓迎会の申込受付');
  expect(await description.inputValue()).toBe(text);
});

test('同じ555文字の英数字と短い日本語は再読み込みで復元できる', async ({ asUser }) => {
  const { page } = await asUser('alice');
  const description = page.getByRole('textbox', { name: '説明', exact: true });
  await page.goto('/questionnaires/new');
  await page.getByPlaceholder('タイトル (必須)').fill('新入生歓迎会のお知らせ');
  for (const text of [
    'a'.repeat(555),
    '新入生歓迎会に参加する方は、当日の集合場所と持ち物を事前にご確認ください。'.repeat(10),
  ]) {
    await description.fill(text);
    await description.blur();
    await page.reload();
    await expect(description).toHaveValue(text);
  }
});
