import createClient from 'openapi-fetch';
import type { paths } from './openapi';

const client = createClient<paths>({
  baseUrl: '/api',
  fetch: (request: Request) => globalThis.fetch(request),
});

const hashOption = (option: object | undefined) => {
  if (!option) return '';
  return `${Object.entries(option)
    .toSorted(([keyA], [keyB]) => keyA.localeCompare(keyB))
    .map(([key, value]) => `${key}=${value}`)
    .join('&')}`;
};

export const QUESTIONNAIRE_LIST_KEY_PREFIX = '/questionnaires!';
export const EXPLORER_QUESTIONNAIRES_KEY_PREFIX = '/questionnaires/explorer?';
export const EXPLORER_TAB_COUNTS_KEY = '/questionnaires/explorer/tab-counts';

export const questionnaireListKey = (option?: GetQuestionnairesOption) =>
  `${QUESTIONNAIRE_LIST_KEY_PREFIX}${hashOption(option)}`;
export const explorerQuestionnairesKey = (query: GetQuestionnairesOption) =>
  `${EXPLORER_QUESTIONNAIRES_KEY_PREFIX}${JSON.stringify(query)}`;
export const questionnaireDetailKey = (id: number) => `/questionnaires/${id}`;
export const questionnaireRemindStatusKey = (id: number) => `/questionnaires/${id}/myRemindStatus`;
export const questionnaireResponsesKeyPrefix = (id: number) => `/questionnaires/${id}/responses!`;
export const questionnaireResponsesKey = (id: number, params?: GetQuestionnaireResponsesParams) =>
  `${questionnaireResponsesKeyPrefix(id)}${hashOption(params)}`;
export const responseDetailKey = (id: number) => `/responses/${id}`;

const isQuestionnaireListCacheKey = (key: string) =>
  key.startsWith(QUESTIONNAIRE_LIST_KEY_PREFIX) ||
  key.startsWith(EXPLORER_QUESTIONNAIRES_KEY_PREFIX) ||
  key === EXPLORER_TAB_COUNTS_KEY;

const isActiveAsyncDataEntry = (entry: Record<string, unknown> | undefined) => {
  if (entry === undefined) return false;
  if ('_deps' in entry && typeof entry._deps === 'number') {
    return entry._deps > 0;
  }
  return true;
};

// refreshNuxtData だけだと非アクティブなキャッシュが古いまま残り再マウント時に即表示されるため、クリアで次回取得させる
export const invalidateCacheKeys = async (predicate: (key: string) => boolean) => {
  const nuxtApp = useNuxtApp();
  const knownKeys = new Set([...Object.keys(nuxtApp.payload.data), ...Object.keys(nuxtApp._asyncData)]);
  const activeKeys: string[] = [];
  const inactiveKeys: string[] = [];

  for (const key of knownKeys) {
    if (!predicate(key)) continue;
    const entry = nuxtApp._asyncData[key];
    if (isActiveAsyncDataEntry(entry)) {
      activeKeys.push(key);
    } else {
      inactiveKeys.push(key);
    }
  }

  if (inactiveKeys.length > 0) {
    clearNuxtData(inactiveKeys);
  }
  if (activeKeys.length > 0) {
    await refreshNuxtData(activeKeys);
  }
};

export const invalidateQuestionnaireListCaches = () => invalidateCacheKeys(isQuestionnaireListCacheKey);

const invalidateQuestionnaireRelatedCaches = (questionnaireID: number) => {
  const detailKey = questionnaireDetailKey(questionnaireID);
  const responsesPrefix = questionnaireResponsesKeyPrefix(questionnaireID);
  return invalidateCacheKeys(
    (key) => key === detailKey || key.startsWith(responsesPrefix) || isQuestionnaireListCacheKey(key),
  );
};

export type GetQuestionnairesOption = paths['/questionnaires']['get']['parameters']['query'];

export const useGetQuestionnaires = (option?: GetQuestionnairesOption) =>
  useAsyncData(questionnaireListKey(option), () => fetchQuestionnaires(option));

export const fetchQuestionnaires = async (option?: GetQuestionnairesOption, signal?: AbortSignal) => {
  const res = await client.GET('/questionnaires', {
    params: { query: option },
    signal,
  });
  if (res.data === undefined) {
    throw new Error('No data returned from the API');
  }
  return res.data;
};

export const useGetQuestionnaire = (id: number) =>
  useAsyncData(questionnaireDetailKey(id), () => fetchQuestionnaire(id));

export const fetchQuestionnaire = async (questionnaireID: number) => {
  const res = await client.GET('/questionnaires/{questionnaireID}', {
    params: { path: { questionnaireID } },
  });
  if (res.data === undefined) {
    throw new Error('No data returned from the API');
  }
  return res.data;
};

export const fetchMyRemindStatus = async (questionnaireID: number) => {
  const res = await client.GET('/questionnaires/{questionnaireID}/myRemindStatus', {
    params: { path: { questionnaireID } },
  });
  if (res.data === undefined) {
    throw new Error('No data returned from the API');
  }
  return res.data;
};

export const useGetMyRemindStatus = (questionnaireID: number) =>
  useAsyncData(questionnaireRemindStatusKey(questionnaireID), async () => fetchMyRemindStatus(questionnaireID));

export type PostQuestionnaireBody = paths['/questionnaires']['post']['requestBody']['content']['application/json'];
// idempotencyKey: 同じ作成操作の再送で同じ値を渡すと、サーバーは重複作成せず最初に作成したものを返す
export const postNewQuestionnaire = async (data: PostQuestionnaireBody, idempotencyKey?: string) => {
  const res = await client.POST('/questionnaires', {
    params: { header: { 'Idempotency-Key': idempotencyKey } },
    body: data,
  });
  if (res.data === undefined) {
    throw new Error('No data returned from the API');
  }

  await invalidateQuestionnaireListCaches();

  return res.data;
};

export type PatchMyRemindStatusBody =
  paths['/questionnaires/{questionnaireID}/myRemindStatus']['patch']['requestBody']['content']['application/json'];
export const patchMyRemindStatus = async (questionnaireID: number, body: PatchMyRemindStatusBody) => {
  const res = await client.PATCH('/questionnaires/{questionnaireID}/myRemindStatus', {
    params: { path: { questionnaireID } },
    body,
  });

  if (!res.response.ok) {
    throw new Error('Failed to patch remind status');
  }

  const remindKey = questionnaireRemindStatusKey(questionnaireID);
  await invalidateCacheKeys((key) => key === remindKey);
};

export const deleteQuestionnaireById = async (questionnaireID: number) => {
  const res = await client.DELETE('/questionnaires/{questionnaireID}', {
    params: { path: { questionnaireID } },
  });
  if (!res.response.ok) {
    throw new Error('Failed to delete questionnaire');
  }

  const responsesPrefix = questionnaireResponsesKeyPrefix(questionnaireID);
  clearNuxtData([questionnaireDetailKey(questionnaireID), questionnaireRemindStatusKey(questionnaireID)]);
  clearNuxtData((key) => key.startsWith(responsesPrefix));
  await invalidateQuestionnaireListCaches();
};

export type PatchQuestionnaireBody =
  paths['/questionnaires/{questionnaireID}']['patch']['requestBody']['content']['application/json'];
export const patchQuestionnaireById = async (questionnaireID: number, body: PatchQuestionnaireBody) => {
  // await 後は Nuxt のコンテキストが失われうるため、最初の await より前に取得する
  const nuxtApp = useNuxtApp();
  const res = await client.PATCH('/questionnaires/{questionnaireID}', {
    params: { path: { questionnaireID } },
    body,
  });

  if (!res.response.ok) {
    throw new Error('Failed to patch questionnaire');
  }

  await invalidateQuestionnaireListCaches();
  try {
    const refreshed = await fetchQuestionnaire(questionnaireID);
    const detailKey = questionnaireDetailKey(questionnaireID);
    // await 後は Vue の effect scope 外となり useNuxtData() が _deps をリークさせるため、既存キャッシュを直接更新する
    const entry = nuxtApp._asyncData[detailKey];
    if (entry !== undefined) {
      if (entry.data.value !== undefined) {
        entry.data.value = refreshed;
      }
    } else if (nuxtApp.payload.data[detailKey] !== undefined) {
      nuxtApp.payload.data[detailKey] = refreshed;
    }
    return refreshed;
  } catch (err) {
    // PATCH 自体は成功しているため、再取得失敗で編集画面のエラー境界をトリガーせず呼び出し元へ通知を委ねる
    console.error(err);
    return undefined;
  }
};

type GetQuestionnaireResponsesParams =
  paths['/questionnaires/{questionnaireID}/responses']['get']['parameters']['query'];

export const fetchQuestionnaireResponses = async (
  questionnaireID: number,
  params?: GetQuestionnaireResponsesParams,
) => {
  const res = await client.GET('/questionnaires/{questionnaireID}/responses', {
    params: { path: { questionnaireID }, query: params },
  });
  if (res.data === undefined) {
    throw new Error('No data returned from the API');
  }
  return res.data;
};

export const useGetQuestionnaireResponses = (questionnaireID: number, params?: GetQuestionnaireResponsesParams) =>
  useAsyncData(questionnaireResponsesKey(questionnaireID, params), () =>
    fetchQuestionnaireResponses(questionnaireID, params),
  );

export const useGetResponse = (responseID: number) =>
  useAsyncData(responseDetailKey(responseID), async () => {
    const res = await client.GET('/responses/{responseID}', {
      params: { path: { responseID } },
    });
    if (res.data === undefined) {
      throw new Error('No data returned from the API');
    }
    return res.data;
  });

export const useGetResponseWithQuestionnaire = (responseID: number) => {
  const { data: response, error: responseError, refresh: refreshResponse } = useGetResponse(responseID);

  const questionnaireID = computed(() => response.value?.questionnaire_id);
  const pendingQuestionnaireKey = `/responses/${responseID}/questionnaire/pending`;

  // 詳細キーのキャッシュはアンケート詳細画面と共有され、最初に登録した handler/enabled が生き続ける。
  // 回答データ破棄後も再取得できるよう、一度解決した ID を保持し enabled には回答の状態を使わない
  let resolvedQuestionnaireID: number | undefined;
  const {
    data: questionnaire,
    error: questionnaireError,
    refresh: refreshQuestionnaire,
  } = useAsyncData(
    () =>
      questionnaireID.value !== undefined ? questionnaireDetailKey(questionnaireID.value) : pendingQuestionnaireKey,
    async () => {
      resolvedQuestionnaireID = questionnaireID.value ?? resolvedQuestionnaireID;
      return resolvedQuestionnaireID === undefined ? null : fetchQuestionnaire(resolvedQuestionnaireID);
    },
  );

  const refresh = async () => {
    await refreshResponse();
    if (questionnaireID.value !== undefined) {
      await refreshQuestionnaire();
    }
  };

  return {
    response,
    responseError,
    questionnaire,
    questionnaireError,
    refresh,
  };
};

export type PostNewResponseBody =
  paths['/questionnaires/{questionnaireID}/responses']['post']['requestBody']['content']['application/json'];
// idempotencyKey: 同じ回答の再送で同じ値を渡すと、サーバーは重複作成せず最初に作成したものを返す
export const postNewResponse = async (questionnaireID: number, data: PostNewResponseBody, idempotencyKey?: string) => {
  const res = await client.POST('/questionnaires/{questionnaireID}/responses', {
    params: { path: { questionnaireID }, header: { 'Idempotency-Key': idempotencyKey } },
    body: data,
  });

  if (res.data === undefined) {
    throw new Error('No data returned from the API');
  }

  await invalidateQuestionnaireRelatedCaches(questionnaireID);

  return res.data;
};

export type PatchResponseBody = paths['/responses/{responseID}']['patch']['requestBody']['content']['application/json'];
export const patchResponse = async (responseID: number, data: PatchResponseBody, questionnaireID?: number) => {
  const res = await client.PATCH('/responses/{responseID}', {
    params: { path: { responseID } },
    body: data,
  });

  if (res.response.status === 409) return 'conflict';
  if (!res.response.ok) {
    throw new Error('Failed to patch response');
  }

  const respKey = responseDetailKey(responseID);
  const tasks: Promise<void>[] = [invalidateCacheKeys((key) => key === respKey)];
  if (questionnaireID !== undefined) {
    tasks.push(invalidateQuestionnaireRelatedCaches(questionnaireID));
  }
  await Promise.all(tasks);
  return 'saved';
};

export const deleteResponse = async (responseID: number, questionnaireId?: number) => {
  const res = await client.DELETE('/responses/{responseID}', {
    params: { path: { responseID } },
  });

  if (!res.response.ok) {
    throw new Error('Failed to delete response');
  }

  clearNuxtData(responseDetailKey(responseID));
  if (questionnaireId !== undefined) {
    await invalidateQuestionnaireRelatedCaches(questionnaireId);
  }
};

export const closeQuestionnaire = async (questionnaireID: number) => {
  const res = await client.POST('/questionnaires/{questionnaireID}/close', {
    params: { path: { questionnaireID } },
  });
  if (!res.response.ok) {
    throw new Error('Failed to close questionnaire');
  }

  await invalidateQuestionnaireRelatedCaches(questionnaireID);
};

type TraqResourceOptions = {
  immediate?: boolean;
};

export const useMe = (options: TraqResourceOptions = {}) =>
  useAsyncData(
    '/me',
    async () => {
      const res = await client.GET('/traq/users/me');
      if (res.data === undefined) {
        throw new Error('No data returned from the API');
      }
      return res.data;
    },
    options,
  );

export const useUsers = (options: TraqResourceOptions = {}) =>
  useAsyncData(
    '/users',
    async () => {
      const res = await client.GET('/traq/users');
      if (res.data === undefined) {
        throw new Error('No data returned from the API');
      }
      return res.data;
    },
    options,
  );

export const useGroups = (options: TraqResourceOptions = {}) =>
  useAsyncData(
    '/groups',
    async () => {
      const res = await client.GET('/traq/groups');
      if (res.data === undefined) {
        throw new Error('No data returned from the API');
      }
      return res.data;
    },
    options,
  );

export const useStamps = (options: TraqResourceOptions = {}) =>
  useAsyncData(
    '/stamps',
    async () => {
      const res = await client.GET('/traq/stamps');
      if (res.data === undefined) {
        throw new Error('No data returned from the API');
      }
      return res.data;
    },
    options,
  );

export const useChannels = (options: TraqResourceOptions = {}) =>
  useAsyncData(
    '/channels',
    async () => {
      const res = await client.GET('/traq/channels');
      if (res.data === undefined) {
        throw new Error('No data returned from the API');
      }
      return res.data;
    },
    options,
  );

export const useTraqMessage = (messageID: string) =>
  useAsyncData(`/traq/messages/${messageID}`, async () => {
    const res = await client.GET('/traq/messages/{messageID}', { params: { path: { messageID } } });
    if (res.data === undefined) {
      throw new Error('No data returned from the API');
    }
    return res.data;
  });

export const useTraqFile = (fileID: string) =>
  useAsyncData(`/traq/files/${fileID}`, async () => {
    const res = await client.GET('/traq/files/{fileID}', { params: { path: { fileID } } });
    if (res.data === undefined) {
      throw new Error('No data returned from the API');
    }
    return res.data;
  });

export const traqFileThumbnailUrl = (fileID: string) => `/api/traq/files/${encodeURIComponent(fileID)}/thumbnail`;
