import { readFile } from 'node:fs/promises';
import { test, expect } from '../fixtures/test';
import { createQuestionnaireViaApi, postResponseViaApi, uniqueTag } from '../helpers/api';
import { question, answers } from '../helpers/builders';

test('小数2桁で入力した値が再取得後も変わらない', async ({ asUser, apiForUser }) => {
  const { page, api } = await asUser('bob');
  const survey = await createQuestionnaireViaApi(await apiForUser('alice'), {
    title: uniqueTag('交通費の精算'),
    questions: [question.number('運賃 (ユーロ)', { required: true })],
  });
  const direct = await postResponseViaApi(
    await apiForUser('dave'),
    survey.questionnaire_id,
    answers(survey, { '運賃 (ユーロ)': 1.13 }),
  );
  expect(direct.body[0].answer).toBe(1.13);
  await page.goto('/questionnaires/' + survey.questionnaire_id + '/responses/new');
  const fare = page.getByRole('spinbutton', { name: '運賃 (ユーロ)' });
  await fare.fill('1.13');
  await fare.blur();
  await expect(fare).toHaveValue('1.13');
  await page.getByRole('button', { name: '送信', exact: true }).click();
  await expect(page).toHaveURL(/\/responses\/\d+$/);
  const res = await api.get('/api' + new URL(page.url()).pathname);
  const saved = (await res.json()).body[0].answer;
  expect(saved).toBe(1.13);
});

test('許容範囲の下限ちょうどなら送信できる', async ({ asUser, apiForUser }) => {
  const { page } = await asUser('bob');
  const survey = await createQuestionnaireViaApi(await apiForUser('alice'), {
    title: uniqueTag('面積の申請'),
    questions: [question.number('区画の面積', { required: true, min: 0.57, max: 2 })],
  });
  await page.goto('/questionnaires/' + survey.questionnaire_id + '/responses/new');
  const direct = await postResponseViaApi(
    await apiForUser('dave'),
    survey.questionnaire_id,
    answers(survey, { 区画の面積: 0.57 }),
  );
  expect(direct.body[0].answer).toBe(0.57);
  const size = page.getByRole('spinbutton');
  const send = page.getByRole('button', { name: '送信', exact: true });
  await size.fill('0.58');
  await size.blur();
  await expect(send).toBeEnabled();
  await size.fill('0.57');
  await size.blur();
  await expect(send).toBeEnabled();
  await send.click();
  await expect(page).toHaveURL(/\/responses\/\d+$/);
});

test('任意の選択式設問で画面と Markdown の比率が一致する', async ({ asUser, apiForUser }) => {
  const { page, api } = await asUser('alice');
  const survey = await createQuestionnaireViaApi(api, {
    title: uniqueTag('読書会の会場選び'),
    questions: [
      question.single('会場の希望', ['図書館', '講義室']),
      question.multiple('お弁当の希望', ['おにぎり', 'カレー']),
      question.text('希望する本', { required: true }),
    ],
  });
  await postResponseViaApi(
    await apiForUser('bob'),
    survey.questionnaire_id,
    answers(survey, {
      会場の希望: '図書館',
      お弁当の希望: ['おにぎり'],
      希望する本: '雪国',
    }),
  );
  await postResponseViaApi(
    await apiForUser('carol'),
    survey.questionnaire_id,
    answers(survey, { 希望する本: '山月記' }),
  );
  await page.goto('/questionnaires/' + survey.questionnaire_id + '/result');
  const labels = ['図書館', 'おにぎり'];
  const rows = await Promise.all(labels.map((hasText) => page.getByRole('row').filter({ hasText }).innerText()));
  await page.getByRole('button', { name: '出力', exact: true }).click();
  const preview = await page.locator('textarea.export-preview').inputValue();
  const download = page.waitForEvent('download');
  await page
    .locator('.base-dialog')
    .getByRole('button', { name: /ダウンロード/ })
    .click();
  const file = await readFile(await (await download).path(), 'utf8');
  expect(file.trim()).toBe(preview.trim());
  const percent = (s: string) => Number(s.match(/([\d.]+)%/)![1]);
  for (const [i, label] of labels.entries()) {
    const md = file.split('\n').find((l) => l.startsWith('| ' + label + ' |'));
    expect(md).toBeDefined();
    expect(percent(rows[i])).toBe(100);
    expect(percent(md!)).toBe(100);
  }
});
