import assert from 'node:assert/strict';
import { test } from 'node:test';
import { answers, answerFor, question } from '../helpers/builders.ts';

const topic = { ...question.text('発表題目'), question_id: 3 };
const other = { ...topic, question_id: 5 };

test('同じ題名の設問を回答先として暗黙に選ばない', () => {
  const survey = { title: 'LT 会', questions: [topic, other] };
  assert.throws(() => answers(survey, { 発表題目: '活動報告' }), /発表題目/);
  assert.deepEqual(answerFor(other, '活動報告'), { question_type: 'Text', question_id: 5, answer: '活動報告' });
});

test('型違いの回答と存在しない設問は送信前に検出する', () => {
  assert.throws(() => answerFor(topic, 3), /発表題目/);
  assert.throws(() => answers({ title: 'LT 会', questions: [topic] }, { 持ち時間: 3 }), /持ち時間/);
});
