import { http, HttpResponse } from 'msw';
import type { components, paths } from '~/composables/type-fetch/anke-to/openapi';
import { responsesData } from '~/mocks/handlers/response';
import { myUserId, oneDayAfter, oneDayBefore, twoWeeksAfter } from '~/mocks/handlers/util';
import type { GatewayQuestionnaire } from '~/models/questionnaire';

type QuestionnaireSummary = components['schemas']['QuestionnaireSummary'];

const defaultQuestionnaire: Omit<GatewayQuestionnaire, 'questionnaire_id' | 'title'> = {
  description: '',
  response_due_date_time: undefined,
  created_at: oneDayBefore,
  modified_at: oneDayBefore,
  is_duplicate_answer_allowed: false,
  is_anonymous: false,
  is_published: true,
  response_viewable_by: 'anyone',
  admin: { users: [myUserId], groups: [] },
  admins: [myUserId],
  target: { users: [myUserId], groups: [] },
  targets: [myUserId],
  questions: [
    {
      question_id: 1,
      title: '質問1',
      description: '質問1の説明',
      question_type: 'Text',
      is_required: true,
      created_at: oneDayBefore,
    },
    {
      question_id: 2,
      title: '質問2',
      description: '質問2の説明',
      question_type: 'TextLong',
      is_required: true,
      created_at: oneDayBefore,
    },
    {
      question_id: 3,
      title: '質問3',
      description: '質問3の説明',
      question_type: 'Number',
      is_required: true,
      created_at: oneDayBefore,
    },
    {
      question_id: 4,
      title: '質問4',
      description: '質問4の説明',
      question_type: 'SingleChoice',
      is_required: true,
      options: ['選択肢1', '選択肢2', '選択肢3'],
      created_at: oneDayBefore,
    },
    {
      question_id: 5,
      title: '質問5',
      description: '質問5の説明',
      question_type: 'MultipleChoice',
      is_required: true,
      options: ['選択肢1', '選択肢2', '選択肢3'],
      created_at: oneDayBefore,
    },
    {
      question_id: 6,
      title: '質問6',
      description: '質問6の説明',
      question_type: 'Scale',
      is_required: true,
      min_value: 1,
      min_label: '最小値',
      max_value: 5,
      max_label: '最大値',
      created_at: oneDayBefore,
    },
  ],
  respondents: [],
};

const generatedQuestionnaires: GatewayQuestionnaire[] = Array.from({ length: 52 }, (_, i) => {
  const id = 100 + i;
  const isPublished = i % 6 !== 0;
  const isAnonymous = i % 9 === 0;
  const isDuplicateAllowed = i % 5 === 0;
  const myTargetIncluded = i % 4 !== 0;
  const myResponded = myTargetIncluded && i % 3 === 0;

  const targetUsers = myTargetIncluded ? [myUserId, `dummy-user-${id}`] : [`dummy-user-${id}`];

  const respondents = myResponded ? [myUserId, `dummy-user-${id}`] : [];

  return {
    ...defaultQuestionnaire,
    questionnaire_id: id,
    title: `ダミーアンケート ${id}`,
    description: `ページネーション確認用のダミーアンケート ${id}`,
    is_published: isPublished,
    is_anonymous: isAnonymous,
    is_duplicate_answer_allowed: isDuplicateAllowed,
    target: { users: targetUsers, groups: [] },
    targets: targetUsers,
    respondents,
    admins: [myUserId],
    admin: { users: [myUserId], groups: [] },
  };
});

export const questionnairesData: GatewayQuestionnaire[] = [
  {
    ...defaultQuestionnaire,
    questionnaire_id: 1,
    title: 'テスト用のアンケート',
    description:
      "ここに **Markdown** 形式で *アンケート* の ~~説明~~ を==書けます==。\n\n# 見出し1\n## 見出し2\n### 見出し3\n\n> 引用も書けるよ\n> \n> - 引用の中のリスト\n\n- リスト\n  - ネストもOK\n  - [リンク](https://example.com) もある\n1. 番号付き\n2. リスト\n\n**太字** と *斜体* と ~~打ち消し~~ と `インラインコード`\n\n---\n\n| 見出し | 値 |\n| --- | --- |\n| サンプル | 123 |\n| ほげ | 456 |\n\n```ts\n// コードブロックも書けるよ\nconst answer = 42;\nconsole.log('Hello World', answer);\n```\n\n:traq: ← スタンプは使えるのかな？",
    response_due_date_time: oneDayAfter,
    admins: [myUserId],
    admin: { users: [myUserId], groups: [] },
    targets: ['user1', 'user2', 'user3', myUserId],
    target: { users: ['user1', 'user2', 'user3', myUserId], groups: [] },
    respondents: ['user1', 'user2', 'user3', myUserId],
  },
  {
    ...defaultQuestionnaire,
    questionnaire_id: 2,
    title: '大量回答者向けアンケート (200人以上が回答)',
    description: '大量の回答データをテストするためのアンケートです',
    response_due_date_time: twoWeeksAfter,
    admins: [myUserId],
    admin: { users: [myUserId], groups: [] },
    targets: Array.from({ length: 200 }, (_, i) => `user${200 + i}`),
    target: {
      users: Array.from({ length: 200 }, (_, i) => `user${200 + i}`),
      groups: [],
    },
    respondents: Array.from({ length: 200 }, (_, i) => `user${200 + i}`),
  },
  {
    ...defaultQuestionnaire,
    questionnaire_id: 3,
    title: '既に自分が回答したアンケート (自分が対象)',
    targets: [myUserId],
    respondents: [myUserId],
  },
  {
    ...defaultQuestionnaire,
    questionnaire_id: 4,
    title: '既に自分が回答したアンケート (自分が対象ではない)',
    targets: [],
    respondents: [myUserId],
  },
  {
    ...defaultQuestionnaire,
    questionnaire_id: 5,
    title: '自分の下書きが残っているアンケート',
    respondents: [],
  },
  {
    ...defaultQuestionnaire,
    questionnaire_id: 6,
    title: '自分の下書きが残っているアンケート (回答済み)',
    is_duplicate_answer_allowed: true,
    respondents: [myUserId],
  },
  {
    ...defaultQuestionnaire,
    questionnaire_id: 7,
    title: '自分が管理者のアンケート (未公開)',
    admin: { users: [myUserId], groups: [] },
    admins: [myUserId],
    is_published: false,
  },
  {
    ...defaultQuestionnaire,
    questionnaire_id: 8,
    title: '自分が管理者のアンケート (公開済み)',
    admin: { users: [myUserId], groups: [] },
    admins: [myUserId],
    is_published: true,
  },
  {
    ...defaultQuestionnaire,
    questionnaire_id: 9,
    title: '自分が管理者のアンケート (全員回答済み)',
    admin: { users: [myUserId], groups: [] },
    admins: [myUserId],
    is_published: true,
    target: { users: [myUserId], groups: [] },
    targets: [myUserId],
    respondents: [myUserId],
  },
  {
    ...defaultQuestionnaire,
    questionnaire_id: 10,
    title: '回答が非公開のアンケート',
    response_viewable_by: 'admins',
    admin: { users: [], groups: [] },
    admins: [],
  },
  {
    ...defaultQuestionnaire,
    questionnaire_id: 11,
    title: '回答が回答者のみに公開されるアンケート',
    response_viewable_by: 'respondents',
    admin: { users: [], groups: [] },
    admins: [],
  },
  {
    ...defaultQuestionnaire,
    questionnaire_id: 12,
    title: '複数回答できるアンケート',
    is_duplicate_answer_allowed: true,
  },
  {
    ...defaultQuestionnaire,
    questionnaire_id: 13,
    title: '匿名回答のアンケート',
    description: 'このアンケートは匿名で回答できます。回答者の情報は表示されません。',
    is_anonymous: true,
    admins: [myUserId],
    admin: { users: [myUserId], groups: [] },
    targets: ['anonymous1', 'anonymous2', 'anonymous3', 'anonymous4', 'anonymous5'],
    target: {
      users: ['anonymous1', 'anonymous2', 'anonymous3', 'anonymous4', 'anonymous5'],
      groups: [],
    },
    respondents: ['anonymous1', 'anonymous2', 'anonymous3', 'anonymous4', 'anonymous5'],
  },
  {
    ...defaultQuestionnaire,
    questionnaire_id: 14,
    title: '未回答者がいるアンケート',
    description: '未回答者の表示とメンションコピーを確認するためのダミーアンケートです。',
    response_due_date_time: oneDayAfter,
    admins: [myUserId],
    admin: { users: [myUserId], groups: [] },
    targets: ['cp20', 'kaitoyama', 'Eraxyso', myUserId],
    target: { users: ['cp20', 'kaitoyama', 'Eraxyso', myUserId], groups: [] },
    // only the current user has responded, others are 未回答
    respondents: [myUserId],
  },
  ...generatedQuestionnaires,
];

type Question = components['schemas']['Question'];

let nextQuestionnaireId =
  questionnairesData.reduce((max, questionnaire) => Math.max(max, questionnaire.questionnaire_id), 0) + 1;
let nextQuestionId =
  questionnairesData.reduce(
    (max, questionnaire) =>
      questionnaire.questions.reduce((innerMax, question) => Math.max(innerMax, question.question_id ?? 0), max),
    0,
  ) + 1;

const createNewQuestion = (question: Question): Question => ({
  ...question,
  question_id: nextQuestionId++,
  created_at: new Date().toISOString(),
});

const updateExistingQuestion = (question: Question, existingQuestion?: Question): Question => ({
  ...question,
  question_id: existingQuestion?.question_id ?? question.question_id,
  created_at: existingQuestion?.created_at ?? question.created_at,
});

const submittedResponses = (questionnaireId: number) =>
  responsesData.filter((response) => response.questionnaire_id === questionnaireId && !response.is_draft);

export const toDetail = (q: GatewayQuestionnaire): GatewayQuestionnaire => {
  const responses = submittedResponses(q.questionnaire_id);
  const responseRespondents = responses.map((response) => response.respondent);
  const respondentIds = responseRespondents.length > 0 ? responseRespondents : q.respondents;

  return {
    ...q,
    respondents: q.is_anonymous ? [] : q.respondents,
    respondent_count: new Set(respondentIds).size,
    response_count: responses.length > 0 ? responses.length : q.respondents.length,
  };
};

export const toSummary = (q: GatewayQuestionnaire): QuestionnaireSummary => ({
  questionnaire_id: q.questionnaire_id,
  title: q.title,
  description: q.description,
  response_due_date_time: q.response_due_date_time,
  is_published: q.is_published,
  is_duplicate_answer_allowed: q.is_duplicate_answer_allowed,
  is_anonymous: q.is_anonymous,
  response_viewable_by: q.response_viewable_by,
  created_at: q.created_at,
  modified_at: q.modified_at,
  all_responded: q.targets.every((user) => q.respondents.includes(user)),
  has_my_draft: responsesData.some(
    (r) => r.questionnaire_id === q.questionnaire_id && r.is_draft && r.respondent === myUserId,
  ),
  is_targeting_me: q.targets.includes(myUserId),
  has_my_response: q.respondents.includes(myUserId),
  is_administrated_by_me: q.admins.includes(myUserId),
  responded_date_time_by_me: responsesData.find(
    (r) => r.questionnaire_id === q.questionnaire_id && r.respondent === myUserId && !r.is_draft,
  )?.submitted_at,
});

const questionnairesSortFunc: Record<string, (a: QuestionnaireSummary, b: QuestionnaireSummary) => number> = {
  created_at: (a, b) => new Date(b.created_at).getTime() - new Date(a.created_at).getTime(),
  modified_at: (a, b) => new Date(b.modified_at).getTime() - new Date(a.modified_at).getTime(),
  title: (a, b) => a.title.localeCompare(b.title),
  '-created_at': (a, b) => new Date(a.created_at).getTime() - new Date(b.created_at).getTime(),
  '-modified_at': (a, b) => new Date(a.modified_at).getTime() - new Date(b.modified_at).getTime(),
  '-title': (a, b) => b.title.localeCompare(a.title),
};

type GetQuestionnairesResponse = paths['/questionnaires']['get']['responses']['200']['content']['application/json'];

type PostQuestionnaireRequest = paths['/questionnaires']['post']['requestBody']['content']['application/json'];

type PatchQuestionnaireBody =
  paths['/questionnaires/{questionnaireID}']['patch']['requestBody']['content']['application/json'];

type GetQuestionnaireResponse =
  paths['/questionnaires/{questionnaireID}']['get']['responses']['200']['content']['application/json'];

export const questionnaireHandlers = [
  http.get('/api/questionnaires', (req) => {
    const pageSize = 20;

    const searchParams = new URL(req.request.url).searchParams;

    const sort = searchParams.get('sort') ?? 'created_at';
    const search = searchParams.get('search') ?? '';
    const page = parseInt(searchParams.get('page') ?? '1');
    const onlyTargetingMe = searchParams.get('onlyTargetingMe') === 'true';
    const onlyAdministratedByMe = searchParams.get('onlyAdministratedByMe') === 'true';
    const notOverDue = searchParams.get('notOverDue') === 'true';
    const isDraftRaw = searchParams.get('isDraft');
    const isDraft = isDraftRaw === 'true' ? true : isDraftRaw === 'false' ? false : undefined;
    const hasMyDraftRaw = searchParams.get('hasMyDraft');
    const hasMyDraft = hasMyDraftRaw === 'true' ? true : hasMyDraftRaw === 'false' ? false : undefined;
    const hasMyResponseRaw = searchParams.get('hasMyResponse');
    const hasMyResponse = hasMyResponseRaw === 'true' ? true : hasMyResponseRaw === 'false' ? false : undefined;

    const questionnaires: QuestionnaireSummary[] = questionnairesData.map(toSummary);

    const filteredQuestionnaires = questionnaires
      .filter((q) => {
        const detail = questionnairesData.find((data) => data.questionnaire_id === q.questionnaire_id);

        const matchesSearch = q.title.toLowerCase().includes(search.toLowerCase());
        const isTargetingMe = !onlyTargetingMe || q.is_targeting_me;
        const isAdministeredByMe = !onlyAdministratedByMe || detail?.admins.includes(myUserId);
        const isNotOverDue =
          !notOverDue || !q.response_due_date_time || new Date(q.response_due_date_time) > new Date();
        const matchesIsDraft = isDraft === undefined || detail?.is_published === !isDraft;
        const matchesHasMyDraft = hasMyDraft === undefined || (hasMyDraft === true ? q.has_my_draft : !q.has_my_draft);
        const matchesHasMyResponse =
          hasMyResponse === undefined || (hasMyResponse === true ? q.has_my_response : !q.has_my_response);
        return (
          matchesSearch &&
          isTargetingMe &&
          isAdministeredByMe &&
          isNotOverDue &&
          matchesIsDraft &&
          matchesHasMyDraft &&
          matchesHasMyResponse
        );
      })
      .toSorted(questionnairesSortFunc[sort]);

    const pagedQuestionnaires = filteredQuestionnaires.slice((page - 1) * pageSize, page * pageSize);

    const response: GetQuestionnairesResponse = {
      page_max: Math.ceil(filteredQuestionnaires.length / pageSize),
      total_records: filteredQuestionnaires.length,
      questionnaires: pagedQuestionnaires,
    };

    return HttpResponse.json(response);
  }),

  http.post('/api/questionnaires', async (req) => {
    const body = (await req.request.json()) as PostQuestionnaireRequest;
    const questions = body.questions.map((question) => createNewQuestion(question));
    const newQuestionnaire: GatewayQuestionnaire = {
      ...body,
      questionnaire_id: nextQuestionnaireId++,
      created_at: new Date().toISOString(),
      modified_at: new Date().toISOString(),
      questions,
      targets: body.target?.users ?? [],
      admins: body.admin?.users ?? [],
      respondents: [],
    };
    questionnairesData.push(newQuestionnaire);
    return HttpResponse.json(toDetail(newQuestionnaire), { status: 201 });
  }),

  http.get('/api/questionnaires/:id', (req) => {
    const { id } = req.params;
    const questionnaire = questionnairesData.find((q) => q.questionnaire_id === Number(id));
    if (!questionnaire) {
      return HttpResponse.json({ error: 'Questionnaire not found' }, { status: 404 });
    }

    const response: GetQuestionnaireResponse = toDetail(questionnaire);

    return HttpResponse.json(response);
  }),

  http.patch('/api/questionnaires/:id', async (req) => {
    const id = Number(req.params.id);
    const body = (await req.request.json()) as PatchQuestionnaireBody;
    const index = questionnairesData.findIndex((q) => q.questionnaire_id === id);
    if (index === -1) {
      return HttpResponse.json({ error: 'Questionnaire not found' }, { status: 404 });
    }
    const questionnaire = questionnairesData[index];
    const existingQuestionsById = new Map(
      questionnaire.questions
        .filter((question) => question.question_id !== undefined)
        .map((question) => [question.question_id, question]),
    );
    const questions = body.questions.map((question) => {
      if (question.question_id === undefined || question.question_id === null) {
        return createNewQuestion(question);
      }
      return updateExistingQuestion(question, existingQuestionsById.get(question.question_id));
    });

    questionnairesData[index] = {
      ...questionnaire,
      ...body,
      questions,
      modified_at: new Date().toISOString(),
    };

    return HttpResponse.json(toDetail(questionnairesData[index]));
  }),

  http.delete('/api/questionnaires/:id', (req) => {
    const { id } = req.params;
    const index = questionnairesData.findIndex((q) => q.questionnaire_id === Number(id));
    if (index === -1) {
      return HttpResponse.json({ error: 'Questionnaire not found' }, { status: 404 });
    }
    questionnairesData.splice(index, 1);
    return HttpResponse.json({ message: 'Questionnaire deleted' });
  }),

  http.post('/api/questionnaires/:id/close', (req) => {
    const { id } = req.params;
    const index = questionnairesData.findIndex((q) => q.questionnaire_id === Number(id));
    if (index === -1) {
      return HttpResponse.json({ error: 'Questionnaire not found' }, { status: 404 });
    }
    questionnairesData[index] = {
      ...questionnairesData[index],
      response_due_date_time: new Date().toISOString(),
      modified_at: new Date().toISOString(),
    };
    return HttpResponse.json(toDetail(questionnairesData[index]));
  }),
];
