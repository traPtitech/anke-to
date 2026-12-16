import { setupServer } from 'msw/node';
import { afterAll, afterEach, beforeAll, describe, expect, it, vi } from 'vitest';
import type { GatewayQuestionnaire } from '~/models/questionnaire';
import type { GatewayResponse } from '~/models/response';

let server: ReturnType<typeof setupServer>;
let responsesData: GatewayResponse[];
let questionnairesData: GatewayQuestionnaire[];
let originalResponses: GatewayResponse[];
let originalQuestionnaires: GatewayQuestionnaire[];
let originalResponse: GatewayResponse;
let myResponseId: number;

const endpoint = (id: number) => `http://localhost/api/responses/${id}`;

beforeAll(async () => {
  vi.stubEnv('VITE_MY_USER_ID', 'user1');
  // Node には location が無く、MSW が相対パスのハンドラを解決できないため、ブラウザと同じ起点を与える
  vi.stubGlobal('location', new URL('http://localhost/'));
  const mod = await import('./response');
  const questionnaireMod = await import('./questionnaire');
  responsesData = mod.responsesData;
  questionnairesData = questionnaireMod.questionnairesData;
  originalResponses = structuredClone(responsesData);
  originalQuestionnaires = structuredClone(questionnairesData);

  myResponseId = responsesData.find(
    (r) => r.respondent === 'user1' && !r.is_anonymous && r.questionnaire_id === 1,
  )!.response_id;
  originalResponse = structuredClone(responsesData.find((r) => r.response_id === myResponseId)!);

  server = setupServer(...mod.responseHandlers);
  server.listen({ onUnhandledRequest: 'error' });
});

afterEach(() => {
  responsesData.splice(0, responsesData.length, ...structuredClone(originalResponses));
  questionnairesData.splice(0, questionnairesData.length, ...structuredClone(originalQuestionnaires));
});

afterAll(() => {
  server.close();
  vi.unstubAllEnvs();
  vi.unstubAllGlobals();
});

const fetchResponse = async (): Promise<GatewayResponse> => {
  const res = await fetch(endpoint(myResponseId));
  expect(res.status).toBe(200);
  const json: GatewayResponse = await res.json();
  return json;
};

const patchResponse = async (body: GatewayResponse['body'], isDraft = false) => {
  const res = await fetch(endpoint(myResponseId), {
    method: 'PATCH',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ body, is_draft: isDraft }),
  });
  expect(res.status).toBe(200);
  const json: GatewayResponse = await res.json();
  return json;
};

const createResponse = async (questionnaireId: number): Promise<GatewayResponse> => {
  const res = await fetch(`http://localhost/api/questionnaires/${questionnaireId}/responses`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ body: [], is_draft: false }),
  });
  expect(res.status).toBe(201);
  const json: GatewayResponse = await res.json();
  return json;
};

const deleteResponse = async (id: number) => {
  const res = await fetch(endpoint(id), { method: 'DELETE' });
  expect(res.status).toBe(200);
};

describe('PATCH /api/responses/:id', () => {
  it('リクエストから消えた回答を保持せず、実 API と同じく body 全体を置き換える', async () => {
    const nextBody: GatewayResponse['body'] = originalResponse.body
      .filter((answer) => answer.question_id !== 1)
      .map((answer) =>
        answer.question_id === 2 && answer.question_type === 'TextLong'
          ? { ...answer, answer: '更新後の長い回答' }
          : { ...answer },
      );

    const patched = await patchResponse(nextBody);
    expect(patched.body).toEqual(nextBody);
    expect(patched.body.some((answer) => answer.question_id === 1)).toBe(false);

    const fetched = await fetchResponse();
    expect(fetched.body).toEqual(nextBody);
  });

  it('空の body で更新すると、既存の回答がすべて消える', async () => {
    expect(originalResponse.body.length).toBeGreaterThan(0);

    const patched = await patchResponse([], true);
    expect(patched.is_draft).toBe(true);
    expect(patched.body).toEqual([]);

    const fetched = await fetchResponse();
    expect(fetched.body).toEqual([]);
  });
});

describe('POST /api/questionnaires/:id/responses の採番', () => {
  it('削除した回答を再作成しても ID を再利用せず、削除済み ID は取得できない', async () => {
    const first = await createResponse(12);
    const deletedId = first.response_id;

    await deleteResponse(deletedId);
    const fetchDeleted = await fetch(endpoint(deletedId));
    expect(fetchDeleted.status).toBe(404);

    const second = await createResponse(12);
    expect(second.response_id).not.toBe(deletedId);

    const fetchSecond = await fetch(endpoint(second.response_id));
    expect(fetchSecond.status).toBe(200);
    const fetched: GatewayResponse = await fetchSecond.json();
    expect(fetched.response_id).toBe(second.response_id);

    const fetchDeletedAgain = await fetch(endpoint(deletedId));
    expect(fetchDeletedAgain.status).toBe(404);
  });

  it('既存回答を削除した後に作成しても既存の ID と重複しない', async () => {
    const first = await createResponse(12);
    const existingToDelete = 1;

    await deleteResponse(existingToDelete);
    const fetchDeleted = await fetch(endpoint(existingToDelete));
    expect(fetchDeleted.status).toBe(404);

    const second = await createResponse(12);
    expect(second.response_id).not.toBe(first.response_id);
    expect(second.response_id).not.toBe(existingToDelete);

    const ids = responsesData.map((response) => response.response_id);
    expect(new Set(ids).size).toBe(ids.length);

    const fetchSecond = await fetch(endpoint(second.response_id));
    expect(fetchSecond.status).toBe(200);
    const fetched: GatewayResponse = await fetchSecond.json();
    expect(fetched.response_id).toBe(second.response_id);
  });
});
