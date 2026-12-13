import { request as playwrightRequest, type APIRequestContext } from '@playwright/test';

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

export type NewQuestionPayload =
  | {
      question_type: 'Text';
      title: string;
      description: string;
      is_required: boolean;
      max_length?: number;
    }
  | {
      question_type: 'TextLong';
      title: string;
      description: string;
      is_required: boolean;
      max_length?: number;
    }
  | {
      question_type: 'Number';
      title: string;
      description: string;
      is_required: boolean;
      min_value?: number;
      max_value?: number;
    }
  | {
      question_type: 'SingleChoice';
      title: string;
      description: string;
      is_required: boolean;
      options: string[];
    }
  | {
      question_type: 'MultipleChoice';
      title: string;
      description: string;
      is_required: boolean;
      options: string[];
    }
  | {
      question_type: 'Scale';
      title: string;
      description: string;
      is_required: boolean;
      min_value: number;
      max_value: number;
      min_label?: string;
      max_label?: string;
    };

export type NewQuestionnairePayload = {
  title: string;
  description: string;
  response_due_date_time?: string | null;
  response_viewable_by: 'admins' | 'respondents' | 'anyone';
  is_anonymous: boolean;
  is_duplicate_answer_allowed: boolean;
  is_published: boolean;
  target: {
    users: string[];
    groups: string[];
  };
  admin: {
    users: string[];
    groups: string[];
  };
  questions: NewQuestionPayload[];
};

export type CreatedQuestionnaire = {
  questionnaire_id: number;
  title: string;
  description: string;
  response_due_date_time?: string;
  response_viewable_by: 'admins' | 'respondents' | 'anyone';
  is_anonymous: boolean;
  is_duplicate_answer_allowed: boolean;
  is_published: boolean;
  target: { users: string[]; groups: string[] };
  admin: { users: string[]; groups: string[] };
  targets: string[];
  admins: string[];
  respondents: string[];
  respondent_count?: number;
  response_count?: number;
  questions: Array<NewQuestionPayload & { question_id: number }>;
};

export type ResponseBodyPayload =
  | { question_id: number; question_type: 'Text'; answer: string }
  | { question_id: number; question_type: 'TextLong'; answer: string }
  | { question_id: number; question_type: 'Number'; answer: number }
  | { question_id: number; question_type: 'SingleChoice'; answer: string }
  | { question_id: number; question_type: 'MultipleChoice'; answer: string[] }
  | { question_id: number; question_type: 'Scale'; answer: number };

export type CreatedResponse = {
  response_id: number;
  questionnaire_id: number;
  respondent?: string;
  is_anonymous: boolean;
  is_draft: boolean;
  submitted_at: string;
  modified_at: string;
  body: ResponseBodyPayload[];
};

export const createUserApiContext = async (username: string): Promise<APIRequestContext> => {
  return playwrightRequest.newContext({
    baseURL: getBaseUrl(),
    extraHTTPHeaders: {
      'X-Forwarded-User': username,
    },
  });
};

export const createQuestionnaireViaApi = async (
  api: APIRequestContext,
  overrides: Partial<NewQuestionnairePayload> = {},
): Promise<CreatedQuestionnaire> => {
  const payload: NewQuestionnairePayload = {
    title: uniqueTag('E2E Survey'),
    description: 'E2E description',
    response_due_date_time: futureIso(48),
    response_viewable_by: 'anyone',
    is_anonymous: false,
    is_duplicate_answer_allowed: false,
    is_published: true,
    target: {
      users: [],
      groups: [],
    },
    admin: {
      users: ['alice'],
      groups: [],
    },
    questions: [
      {
        question_type: 'Text',
        title: '短文質問',
        description: '',
        is_required: true,
      },
    ],
    ...overrides,
  };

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
