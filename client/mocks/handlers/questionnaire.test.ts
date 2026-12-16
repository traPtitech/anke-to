// @vitest-environment happy-dom
import { setupServer } from 'msw/node';
import { afterAll, afterEach, beforeAll, describe, expect, it, vi } from 'vitest';
import type { GatewayQuestionnaire } from '~/models/questionnaire';

const baseUrl = 'http://localhost:3000/api';

type Question = GatewayQuestionnaire['questions'][number];

let questionnairesData: GatewayQuestionnaire[];
let originalQuestionnaires: GatewayQuestionnaire[];
const server = setupServer();

beforeAll(async () => {
  vi.stubEnv('VITE_MY_USER_ID', 'mock-tester');
  // response.ts が questionnaire.ts の questionnairesData を初期化時に参照するため、response.ts 側から評価する
  await import('./response');
  const { questionnaireHandlers, questionnairesData: loadedQuestionnairesData } = await import('./questionnaire');
  questionnairesData = loadedQuestionnairesData;
  originalQuestionnaires = structuredClone(questionnairesData);
  server.use(...questionnaireHandlers);
  server.listen({ onUnhandledRequest: 'error' });
});

afterEach(() => {
  questionnairesData.splice(0, questionnairesData.length, ...structuredClone(originalQuestionnaires));
});

afterAll(() => {
  server.close();
  vi.unstubAllEnvs();
});

const requestJson = async <T>(path: string, init?: RequestInit): Promise<T> => {
  const response = await fetch(`${baseUrl}${path}`, {
    ...init,
    headers: { 'Content-Type': 'application/json', ...init?.headers },
  });
  expect(response.status).toBeLessThan(300);
  const data: T = await response.json();
  return data;
};

const createQuestionnaire = async (): Promise<GatewayQuestionnaire> =>
  requestJson<GatewayQuestionnaire>('/questionnaires', {
    method: 'POST',
    body: JSON.stringify({
      title: 'モック編集テスト',
      description: '',
      response_viewable_by: 'anyone',
      is_anonymous: false,
      is_duplicate_answer_allowed: false,
      is_published: false,
      target: { users: [], groups: [] },
      admin: { users: ['mock-tester'], groups: [] },
      questions: [
        { title: '設問1', description: '', is_required: false, question_type: 'Text' },
        { title: '設問2', description: '', is_required: false, question_type: 'Number' },
        { title: '設問3', description: '', is_required: false, question_type: 'TextLong' },
      ],
    }),
  });

const patchQuestionnaire = async (
  questionnaire: GatewayQuestionnaire,
  questions: Question[],
): Promise<GatewayQuestionnaire> =>
  requestJson<GatewayQuestionnaire>(`/questionnaires/${questionnaire.questionnaire_id}`, {
    method: 'PATCH',
    body: JSON.stringify({
      questionnaire_id: questionnaire.questionnaire_id,
      title: questionnaire.title,
      description: questionnaire.description,
      response_viewable_by: questionnaire.response_viewable_by,
      is_anonymous: questionnaire.is_anonymous,
      is_duplicate_answer_allowed: questionnaire.is_duplicate_answer_allowed,
      is_published: questionnaire.is_published,
      target: questionnaire.target,
      admin: questionnaire.admin,
      questions,
    }),
  });

const fetchQuestionnaire = (questionnaireId: number): Promise<GatewayQuestionnaire> =>
  requestJson<GatewayQuestionnaire>(`/questionnaires/${questionnaireId}`);

describe('MSW PATCH /api/questionnaires/:id の設問更新', () => {
  it('既存設問のIDを維持し、新規設問にIDを割り当て、削除した設問を再読込でも消す', async () => {
    const created = await createQuestionnaire();
    const firstId = created.questions[0]!.question_id!;
    const secondId = created.questions[1]!.question_id!;
    const thirdId = created.questions[2]!.question_id!;

    const patched = await patchQuestionnaire(created, [
      { ...created.questions[2]! },
      { ...created.questions[0]!, title: '設問1 更新' },
      {
        title: '追加設問',
        description: '',
        is_required: true,
        question_type: 'SingleChoice',
        options: ['選択肢A'],
      },
    ]);

    expect(patched.questions.map((question) => question.title)).toEqual(['設問3', '設問1 更新', '追加設問']);
    expect(patched.questions[0]!.question_id).toBe(thirdId);
    expect(patched.questions[1]!.question_id).toBe(firstId);
    const addedId = patched.questions[2]!.question_id;
    expect(addedId).toBeTypeOf('number');
    expect(addedId).not.toBe(secondId);
    expect(patched.questions.map((question) => question.question_id)).not.toContain(secondId);

    const reloaded = await fetchQuestionnaire(created.questionnaire_id);
    expect(reloaded.questions.map((question) => question.question_id)).toEqual([thirdId, firstId, addedId]);
    expect(reloaded.questions.map((question) => question.title)).toEqual(['設問3', '設問1 更新', '追加設問']);
  });

  it('PATCH で採番された設問IDは次の PATCH でも維持される', async () => {
    const created = await createQuestionnaire();
    const patched = await patchQuestionnaire(created, [
      ...created.questions.slice(0, 2),
      { title: '新規設問', description: '', is_required: false, question_type: 'Text' },
    ]);
    const generatedId = patched.questions[2]!.question_id!;
    const preservedIds = patched.questions.map((question) => question.question_id);

    const reloaded = await fetchQuestionnaire(created.questionnaire_id);
    const nextPatched = await patchQuestionnaire(reloaded, [
      ...reloaded.questions.slice(0, 2),
      { ...reloaded.questions[2]!, title: '新規設問 更新' },
      { title: 'さらに追加', description: '', is_required: false, question_type: 'Number' },
    ]);

    expect(nextPatched.questions.slice(0, 3).map((question) => question.question_id)).toEqual(preservedIds);
    expect(nextPatched.questions[2]).toMatchObject({ question_id: generatedId, title: '新規設問 更新' });
    const nextAddedId = nextPatched.questions[3]!.question_id;
    expect(nextAddedId).toBeTypeOf('number');
    expect(nextAddedId).not.toBe(generatedId);

    const finalReload = await fetchQuestionnaire(created.questionnaire_id);
    expect(finalReload.questions.map((question) => question.question_id)).toEqual([...preservedIds, nextAddedId]);
  });
});

describe('MSW /api/questionnaires の採番', () => {
  it('削除したアンケートを再作成しても ID を再利用せず、削除済み ID は取得できない', async () => {
    const created = await createQuestionnaire();
    const deletedId = created.questionnaire_id;

    const deleteResponse = await fetch(`${baseUrl}/questionnaires/${deletedId}`, { method: 'DELETE' });
    expect(deleteResponse.status).toBe(200);
    const fetchDeleted = await fetch(`${baseUrl}/questionnaires/${deletedId}`);
    expect(fetchDeleted.status).toBe(404);

    const recreated = await createQuestionnaire();
    expect(recreated.questionnaire_id).not.toBe(deletedId);

    const fetched = await fetchQuestionnaire(recreated.questionnaire_id);
    expect(fetched.questionnaire_id).toBe(recreated.questionnaire_id);

    const fetchDeletedAgain = await fetch(`${baseUrl}/questionnaires/${deletedId}`);
    expect(fetchDeletedAgain.status).toBe(404);
  });

  it('既存アンケートを削除した後に作成しても既存の ID と重複しない', async () => {
    const first = await createQuestionnaire();
    const existingToDelete = 100;

    const deleteResponse = await fetch(`${baseUrl}/questionnaires/${existingToDelete}`, { method: 'DELETE' });
    expect(deleteResponse.status).toBe(200);

    const second = await createQuestionnaire();
    expect(second.questionnaire_id).not.toBe(first.questionnaire_id);
    expect(second.questionnaire_id).not.toBe(existingToDelete);

    const ids = questionnairesData.map((questionnaire) => questionnaire.questionnaire_id);
    expect(new Set(ids).size).toBe(ids.length);

    const fetched = await fetchQuestionnaire(second.questionnaire_id);
    expect(fetched.questionnaire_id).toBe(second.questionnaire_id);
    const fetchDeleted = await fetch(`${baseUrl}/questionnaires/${existingToDelete}`);
    expect(fetchDeleted.status).toBe(404);
  });
});
