import type { APIRequestContext } from '@playwright/test';
import {
  DESIGN_GROUP_ID,
  SYSAD_GROUP_ID,
  createQuestionnaireViaApi,
  createUserApiContext,
  futureIso,
  postResponseViaApi,
  type NewQuestionnairePayload,
} from '../helpers/api.ts';
import { answers, question, type AnswerValue } from '../helpers/builders.ts';
import { SCENARIO_USERS, type ScenarioUser } from './users.ts';

export type SeededQuestionnaire = { id: number; title: string };
export type ScenarioKey =
  | 'camp'
  | 'lightningTalk'
  | 'anonymousSurvey'
  | 'closedLodging'
  | 'draftElection'
  | 'duesDueSoon';

type ResponsePlan = { by: ScenarioUser; draft?: boolean; values: Record<string, AnswerValue> };

export async function seedLocalApp(baseURL: string, suffix = '') {
  const contexts = new Map<ScenarioUser, APIRequestContext>();
  try {
    return await seedScenarios(async (user) => {
      const existing = contexts.get(user);
      if (existing) return existing;
      const api = await createUserApiContext(user, baseURL);
      contexts.set(user, api);
      return api;
    }, { suffix });
  } finally {
    await Promise.all([...contexts.values()].map((api) => api.dispose()));
  }
}

const seedScenarios = async (
  apiFor: (user: ScenarioUser) => Promise<APIRequestContext>,
  { suffix = '' }: { suffix?: string } = {},
): Promise<Record<ScenarioKey, SeededQuestionnaire>> => {
  const create = async (
    owner: ScenarioUser,
    title: string,
    payload: Partial<NewQuestionnairePayload>,
    responses: ResponsePlan[] = [],
  ): Promise<SeededQuestionnaire> => {
    const fullTitle = suffix ? `${title} ${suffix}` : title;
    const detail = await createQuestionnaireViaApi(await apiFor(owner), { title: fullTitle, ...payload });
    for (const r of responses) {
      await postResponseViaApi(await apiFor(r.by), detail.questionnaire_id, answers(detail, r.values), r.draft);
    }
    return { id: detail.questionnaire_id, title: fullTitle };
  };

  const camp = await create(
    'alice',
    '春合宿 参加アンケート',
    {
      description:
        '3月の春合宿の参加確認です。**締切までに**回答してください。\n\n- 日程: 3/20〜3/22\n- 場所: 伊豆の研修施設\n\nhttps://q.trap.jp/messages/66666666-6666-4666-8666-666666666601',
      response_due_date_time: futureIso(24 * 14),
      response_viewable_by: 'respondents',
      target: { users: ['carol', 'dave', 'cp20'], groups: [SYSAD_GROUP_ID] },
      admin: { users: ['alice'], groups: [] },
      questions: [
        question.text('同室を希望する人', { description: 'traQ ID で書いてください', maxLength: 50 }),
        question.textLong('食物アレルギーや配慮してほしいこと'),
        question.number('参加日数', { required: true, min: 1, max: 3 }),
        question.single('交通手段', ['電車', '車 (運転する)', '車 (同乗)'], { required: true }),
        question.multiple('参加したい企画', ['ハッカソン', 'LT会', 'BBQ', 'ボードゲーム']),
        question.scale('去年の合宿の満足度', [1, 5], { required: true, minLabel: '不満', maxLabel: '満足' }),
      ],
    },
    [
      {
        by: 'bob',
        values: {
          同室を希望する人: 'carol',
          食物アレルギーや配慮してほしいこと: 'そばアレルギーがあります。\n夜は早めに寝たいです。',
          参加日数: 3,
          交通手段: '車 (運転する)',
          参加したい企画: ['ハッカソン', 'BBQ'],
          去年の合宿の満足度: 4,
        },
      },
      { by: 'carol', values: { 参加日数: 2, 交通手段: '電車', 参加したい企画: ['LT会'], 去年の合宿の満足度: 5 } },
      { by: 'dave', draft: true, values: { 参加日数: 1, 交通手段: '車 (同乗)' } },
    ],
  );

  const lightningTalk = await create(
    'carol',
    '冬のLT会 発表者募集',
    {
      description: '誰でも何回でも応募できます。対象者の指定はありません。',
      response_due_date_time: undefined,
      is_duplicate_answer_allowed: true,
      response_viewable_by: 'anyone',
      admin: { users: ['carol'], groups: [DESIGN_GROUP_ID] },
      questions: [
        question.text('発表タイトル', { required: true, maxLength: 60 }),
        question.textLong('概要'),
        question.single('発表時間', ['5分', '10分'], { required: true }),
      ],
    },
    [
      { by: 'alice', values: { 発表タイトル: 'Go の pprof 入門', 発表時間: '10分' } },
      { by: 'alice', values: { 発表タイトル: 'MariaDB のインデックスを眺める', 発表時間: '5分' } },
      { by: 'bob', values: { 発表タイトル: 'Nuxt 4 に上げた話', 概要: '移行で詰まった所を紹介します', 発表時間: '5分' } },
      { by: 'cp20', values: { 発表タイトル: 'E2E テストを速くする', 発表時間: '10分' } },
    ],
  );

  const anonymousSurvey = await create(
    'dave',
    'サークル運営満足度調査 (匿名)',
    {
      description: '回答者は管理者にも表示されません。結果は管理者のみ閲覧できます。',
      response_due_date_time: futureIso(24 * 7),
      is_anonymous: true,
      response_viewable_by: 'admins',
      target: { users: [...SCENARIO_USERS], groups: [] },
      admin: { users: ['dave'], groups: [] },
      questions: [
        question.scale('運営への満足度', [1, 10], { required: true, minLabel: '低い', maxLabel: '高い' }),
        question.multiple('改善してほしいこと', ['連絡の早さ', 'イベントの数', '部室の環境', '特になし'], {
          required: true,
        }),
        question.textLong('自由記述'),
      ],
    },
    [
      { by: 'alice', values: { 運営への満足度: 8, 改善してほしいこと: ['イベントの数'] } },
      { by: 'bob', values: { 運営への満足度: 6, 改善してほしいこと: ['連絡の早さ', '部室の環境'], 自由記述: '告知が直前になりがち' } },
      { by: 'carol', values: { 運営への満足度: 9, 改善してほしいこと: ['特になし'] } },
      { by: 'cp20', values: { 運営への満足度: 7, 改善してほしいこと: ['部室の環境'] } },
    ],
  );

  const closedLodging = await create(
    'alice',
    '夏合宿 宿泊先の希望調査',
    {
      description: '回答は締め切りました。',
      response_due_date_time: futureIso(24 * 3),
      target: { users: ['cp20'], groups: [SYSAD_GROUP_ID] },
      admin: { users: ['alice', 'cp20'], groups: [] },
      questions: [
        question.single('希望する宿', ['A 旅館', 'B ホテル', 'どちらでも'], { required: true }),
        question.number('予算の上限 (円)', { min: 0 }),
      ],
    },
    [
      { by: 'bob', values: { 希望する宿: 'A 旅館', '予算の上限 (円)': 12000 } },
      { by: 'cp20', values: { 希望する宿: 'どちらでも' } },
    ],
  );
  const closeRes = await (await apiFor('alice')).post(`/api/questionnaires/${closedLodging.id}/close`);
  if (!closeRes.ok()) throw new Error(`Failed to close questionnaire (${closeRes.status()}): ${await closeRes.text()}`);

  const draftElection = await create('cp20', '来期の役員選挙 立候補受付', {
    description: '公開前の下書きです。',
    response_due_date_time: futureIso(24 * 30),
    is_published: false,
    target: { users: [...SCENARIO_USERS], groups: [] },
    admin: { users: ['cp20', 'alice'], groups: [] },
    questions: [
      question.single('立候補する役職', ['部長', '副部長', '会計'], { required: true }),
      question.textLong('意気込み', { required: true }),
    ],
  });

  const duesDueSoon = await create(
    'alice',
    '部費の支払い確認',
    {
      description: '今日中に回答してください。',
      response_due_date_time: futureIso(3),
      response_viewable_by: 'admins',
      target: { users: ['cp20', 'dave'], groups: [] },
      admin: { users: ['alice'], groups: [] },
      questions: [question.single('支払い方法', ['現金', '振込', '未払い'], { required: true })],
    },
    [{ by: 'dave', values: { 支払い方法: '振込' } }],
  );

  return { camp, lightningTalk, anonymousSurvey, closedLodging, draftElection, duesDueSoon };
};
