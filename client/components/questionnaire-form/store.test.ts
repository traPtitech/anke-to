// @vitest-environment nuxt

import { createPinia, setActivePinia } from 'pinia';
import { createPersistedState } from 'pinia-plugin-persistedstate';
import { beforeEach, describe, expect, it } from 'vitest';
import { createApp } from 'vue';
import type { GatewayQuestionnaire } from '~/models/questionnaire';
import { convertToBody } from './converter';
import { useStoreNewQuestionnaireForm } from './store';

const sampleDetail = (override: Partial<GatewayQuestionnaire> = {}): GatewayQuestionnaire => ({
  questionnaire_id: 42,
  title: '元アンケート',
  description: '説明',
  response_due_date_time: undefined,
  response_viewable_by: 'anyone',
  is_published: true,
  is_anonymous: false,
  is_duplicate_answer_allowed: true,
  created_at: '2026-01-01T00:00:00Z',
  modified_at: '2026-01-01T00:00:00Z',
  admins: ['alice'],
  admin: { users: ['alice', 'bob'], groups: ['00000000-0000-0000-0000-000000000001'] },
  target: { users: ['traP', 'carol'], groups: [] },
  targets: ['traP', 'carol'],
  respondents: [],
  questions: [
    {
      question_id: 101,
      title: '制約付き設問',
      description: '',
      is_required: true,
      question_type: 'Text',
      max_length: 1200,
      created_at: '2026-01-01T00:00:00Z',
    },
    {
      question_id: 102,
      title: '選択設問',
      description: '',
      is_required: false,
      question_type: 'SingleChoice',
      options: ['A', 'B'],
      created_at: '2026-01-01T00:00:00Z',
    },
  ],
  ...override,
});

describe('アンケート作成ストアと複製状態管理', () => {
  beforeEach(() => {
    setActivePinia(createPinia());
  });

  it('hasAutoPopulatedAdmin と cleanSnapshot を公開し、管理者自動補完で isDirty を汚さない', () => {
    const store = useStoreNewQuestionnaireForm();
    store.reset();

    expect(store.hasAutoPopulatedAdmin).toBe(false);
    store.ensureDefaultAdminUser('alice');

    expect(store.hasAutoPopulatedAdmin).toBe(true);
    expect(store.state.admin.users).toEqual(['alice']);
    expect(store.isDirty).toBe(false);
    expect(store.cleanSnapshot).toBe(JSON.stringify(store.state));

    store.state.admin.users = [];
    store.ensureDefaultAdminUser('alice');
    expect(store.state.admin.users).toEqual([]);
    expect(store.isDirty).toBe(true);
  });

  it('duplicateFromQuestionnaire は複製者を初期管理者へ設定し、@traP 正規化・制約保持・配列独立化・isDirty 初期化を行う', () => {
    const store = useStoreNewQuestionnaireForm();
    const detail = sampleDetail();

    store.duplicateFromQuestionnaire(detail, 'dave');

    expect(store.state.title).toBe('元アンケート');
    expect(store.state.admin).toEqual({ users: ['dave'], groups: [] });
    expect(store.state.target.users).toEqual(['carol']);
    expect(store.state.target.groups).toEqual([ALL_MENTION_USER]);
    expect(store.state.is_published).toBe(false);
    expect(store.hasAutoPopulatedAdmin).toBe(true);
    expect(store.isDirty).toBe(false);

    const textQ = store.state.questions[0];
    expect(textQ?.question_type).toBe('Text');
    if (textQ?.question_type === 'Text') {
      expect(textQ.max_length).toBe(1200);
    }

    const choiceQ = store.state.questions[1];
    expect(choiceQ?.question_type).toBe('SingleChoice');
    if (choiceQ?.question_type === 'SingleChoice') {
      choiceQ.options.push('C');
      expect(detail.questions[1]?.question_type === 'SingleChoice' && detail.questions[1].options).toEqual(['A', 'B']);
    }

    const payload = convertToBody(store.state);
    expect(payload.target.users).toEqual(['carol', ALL_MENTION_USER]);
    expect(payload.target.groups).toEqual([]);
    expect(
      payload.questions.every((q) => ('question_id' in q ? q.question_id === undefined : true)),
    ).toBe(true);
  });

  it('複製元ユーザーの未取得時でも空選択肢に耐え、後続 ensureDefaultAdminUser を受け入れる', () => {
    const store = useStoreNewQuestionnaireForm();
    const detail = sampleDetail({
      questions: [
        {
          question_id: 201,
          title: '選択肢なし',
          description: '',
          is_required: false,
          question_type: 'MultipleChoice',
          options: [],
          created_at: '2026-01-01T00:00:00Z',
        },
      ],
    });

    store.duplicateFromQuestionnaire(detail, undefined);
    expect(store.state.admin.users).toEqual([]);
    expect(store.hasAutoPopulatedAdmin).toBe(false);

    store.ensureDefaultAdminUser('eve');
    expect(store.state.admin.users).toEqual(['eve']);
    expect(store.isDirty).toBe(false);
  });

  it('永続化対象から cleanSnapshot が除外され保存サイズ肥大化を防ぐ', async () => {
    const persisted = new Map<string, string>();
    const pinia = createPinia();
    pinia.use(
      createPersistedState({
        storage: {
          getItem: (key) => persisted.get(key) ?? null,
          setItem: (key, value) => {
            persisted.set(key, value);
          },
        },
      }),
    );
    // Pinia はアプリへ install されるまでプラグインを保留し、$persist が生えないため
    createApp({}).use(pinia);
    setActivePinia(pinia);

    const store = useStoreNewQuestionnaireForm();
    store.duplicateFromQuestionnaire(
      sampleDetail({
        description: 'あ'.repeat(200),
      }),
      'dave',
    );
    store.$persist();

    const raw = persisted.get('NewQuestionnaireForm');
    expect(raw).toBeTypeOf('string');
    const parsed: unknown = JSON.parse(String(raw));
    expect(typeof parsed === 'object' && parsed !== null ? Object.keys(parsed).sort() : []).toEqual([
      'hasAutoPopulatedAdmin',
      'state',
    ]);
    expect(raw).not.toContain('cleanSnapshot');
    expect(encodeURIComponent(String(raw)).length).toBeLessThan(4096);
  });
});
