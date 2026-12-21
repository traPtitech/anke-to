import { request as playwrightRequest, type APIRequestContext } from '@playwright/test';
import { question, questionnaire } from './builders.ts';
import type { components } from '../../client/composables/type-fetch/anke-to/openapi.ts';

export const SYSAD_GROUP_ID = '22222222-2222-4222-8222-222222222201';
export const DESIGN_GROUP_ID = '22222222-2222-4222-8222-222222222202';

export const getBaseUrl = () => {
  const url = process.env.E2E_BASE_URL;
  if (!url) {
    throw new Error('E2E_BASE_URL is not set');
  }
  return url;
};

export const getFakeTraqUrl = () => {
  const url = process.env.E2E_FAKE_TRAQ_URL;
  if (!url) {
    throw new Error('E2E_FAKE_TRAQ_URL is not set');
  }
  return url;
};

export const uniqueTag = (prefix: string) =>
  `${prefix}-${Date.now()}-${Math.random().toString(36).slice(2, 8)}`;

export const futureIso = (hoursFromNow = 48) =>
  new Date(Date.now() + hoursFromNow * 60 * 60 * 1000).toISOString();

type Schemas = components['schemas'];

export type NewQuestionPayload = Schemas['NewQuestion'];
export type NewQuestionnairePayload = Schemas['NewQuestionnaire'];
export type CreatedQuestion = Schemas['Question'] & { question_id: number };
export type CreatedQuestionnaire = Omit<Schemas['QuestionnaireDetail'], 'questions'> & {
  questions: CreatedQuestion[];
};
export type ResponseBodyPayload = Schemas['NewResponseBody'];
export type CreatedResponse = Schemas['Response'];

export const createUserApiContext = async (username: string, baseURL = getBaseUrl()): Promise<APIRequestContext> => {
  return playwrightRequest.newContext({
    baseURL,
    extraHTTPHeaders: {
      'X-Forwarded-User': username,
    },
  });
};

export const createQuestionnaireViaApi = async (
  api: APIRequestContext,
  overrides: Partial<NewQuestionnairePayload> = {},
): Promise<CreatedQuestionnaire> => {
  const payload = questionnaire(uniqueTag('E2E 動作確認アンケート'), {
    description: 'E2E テストが作成したアンケートです。',
    response_due_date_time: futureIso(48),
    admin: { users: ['alice'], groups: [] },
    questions: [question.text('今日の感想', { required: true })],
    ...overrides,
  });

  const res = await api.post('/api/questionnaires', { data: payload });
  if (!res.ok()) {
    throw new Error(`POST /api/questionnaires failed (${res.status()}): ${await res.text()}`);
  }
  return (await res.json()) as CreatedQuestionnaire;
};

export const postResponseViaApi = async (
  api: APIRequestContext,
  questionnaireId: number,
  body: ResponseBodyPayload[],
  isDraft = false,
): Promise<CreatedResponse> => {
  const res = await api.post(`/api/questionnaires/${questionnaireId}/responses`, {
    data: {
      is_draft: isDraft,
      body,
    },
  });
  if (!res.ok()) {
    throw new Error(
      `POST /api/questionnaires/${questionnaireId}/responses failed (${res.status()}): ${await res.text()}`,
    );
  }
  return (await res.json()) as CreatedResponse;
};

export type WebhookRecord = {
  webhookId: string;
  message: string;
  signature: string;
  validSignature: boolean;
  query: string;
  receivedAt: string;
};

export const getWebhooks = async (): Promise<WebhookRecord[]> => {
  const res = await fetch(`${getFakeTraqUrl()}/_test/webhooks`);
  if (!res.ok) throw new Error(`Failed to fetch webhooks: ${res.status}`);
  const data = (await res.json()) as { webhooks: WebhookRecord[] };
  return data.webhooks;
};

export const clearWebhooks = async (): Promise<void> => {
  const res = await fetch(`${getFakeTraqUrl()}/_test/webhooks`, { method: 'DELETE' });
  if (!res.ok) throw new Error(`Failed to clear webhooks: ${res.status}`);
};

export const getTraqStats = async (): Promise<Record<string, number>> => {
  const res = await fetch(`${getFakeTraqUrl()}/_test/stats`);
  if (!res.ok) throw new Error(`Failed to fetch stats: ${res.status}`);
  const data = (await res.json()) as { stats: Record<string, number> };
  return data.stats;
};

export const resetTraqStats = async (): Promise<void> => {
  const res = await fetch(`${getFakeTraqUrl()}/_test/stats/reset`, { method: 'POST' });
  if (!res.ok) throw new Error(`Failed to reset stats: ${res.status}`);
};

export const waitForWebhooksMatching = async (
  predicate: (w: WebhookRecord) => boolean,
  expectedCount = 1,
  timeoutMs = 5_000,
): Promise<WebhookRecord[]> => {
  const deadline = Date.now() + timeoutMs;
  while (Date.now() < deadline) {
    const hooks = await getWebhooks();
    const matched = hooks.filter(predicate);
    if (matched.length >= expectedCount) {
      return matched;
    }
    await new Promise((r) => setTimeout(r, 100));
  }
  const finalHooks = await getWebhooks();
  return finalHooks.filter(predicate);
};
