import { test, expect } from '../fixtures/test';
import { createQuestionnaireViaApi, postResponseViaApi, uniqueTag } from '../helpers/api';
import { question, answers, questionnaireEdit } from '../helpers/builders';

for (const draft of [true, false]) {
  test('選択肢が変わった後も' + (draft ? '下書きの提出' : '提出済み回答の修正') + 'ができる', async ({ asUser }) => {
    const alice = await asUser('alice');
    const bob = await asUser('bob');
    const q = await createQuestionnaireViaApi(alice.api, {
      title: uniqueTag('学園祭のシフト希望'),
      questions: [
        question.multiple('参加できる時間', ['土曜午前', '日曜午後'], {
          required: true,
        }),
      ],
    });
    const r = await postResponseViaApi(
      bob.api,
      q.questionnaire_id,
      answers(q, { 参加できる時間: ['土曜午前'] }),
      draft,
    );
    const path = '/questionnaires/' + q.questionnaire_id;
    await alice.page.goto(path + '/edit');
    await alice.page.getByRole('textbox', { name: '選択肢 1', exact: true }).fill('土曜午後');
    await alice.page.getByRole('button', { name: '送信', exact: true }).click();
    await expect(alice.page).toHaveURL(new RegExp(path + '$'));
    const page = bob.page;
    await page.goto('/responses/' + r.response_id + '/edit');
    await expect(page.getByText('土曜午後', { exact: true })).toBeVisible();
    await expect(page.getByText('土曜午前', { exact: true })).toHaveCount(0);
    await page.getByText('日曜午後', { exact: true }).click();
    await expect(page.getByRole('checkbox', { name: '日曜午後' })).toBeChecked();
    const response = page.waitForResponse(
      (res) => res.url().endsWith('/api/responses/' + r.response_id) && res.request().method() === 'PATCH',
    );
    await page.getByRole('button', { name: '送信', exact: true }).click();
    const res = await response;
    const sent = res.request().postDataJSON().body[0].answer;
    expect.soft(sent).toEqual(['日曜午後']);
    expect(res.status()).toBe(200);
  });
}

test('選択した時間帯が変更されなければ、同じ募集の別の選択肢が変わっても提出できる', async ({ asUser, apiForUser }) => {
  const admin = await apiForUser('alice');
  const { page, api } = await asUser('dave');
  const q = await createQuestionnaireViaApi(admin, {
    title: uniqueTag('学園祭のシフト希望'),
    questions: [
      question.multiple('参加できる時間', ['土曜午前', '日曜午後'], {
        required: true,
      }),
    ],
  });
  const draft = await postResponseViaApi(api, q.questionnaire_id, answers(q, { 参加できる時間: ['日曜午後'] }), true);
  const next = await admin.patch('/api/questionnaires/' + q.questionnaire_id, {
    data: questionnaireEdit(q, {
      questions: [
        {
          ...q.questions[0],
          question_type: 'MultipleChoice',
          options: ['土曜午後', '日曜午後'],
        },
      ],
    }),
  });
  expect(next.status()).toBe(200);
  await page.goto('/responses/' + draft.response_id + '/edit');
  await expect(page.getByRole('checkbox', { name: '日曜午後' })).toBeChecked();
  await page.getByText('土曜午後', { exact: true }).click();
  await page.getByRole('button', { name: '送信', exact: true }).click();
  await expect(page).toHaveURL(new RegExp('/responses/' + draft.response_id + '$'));
  const saved = await (await api.get('/api/responses/' + draft.response_id)).json();
  expect(saved.is_draft).toBe(false);
  expect(saved.body[0].answer.sort()).toEqual(['土曜午後', '日曜午後'].sort());
});
