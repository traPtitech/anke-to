import type { GatewayQuestionnaire } from '~/models/questionnaire';
import type { GatewayResponse } from '~/models/response';

export const sampleQuestionnaire = (override: Partial<GatewayQuestionnaire> = {}): GatewayQuestionnaire => ({
  questionnaire_id: 10,
  title: 'テストアンケート',
  description: '',
  response_due_date_time: new Date(Date.now() + 86_400_000).toISOString(),
  response_viewable_by: 'anyone',
  is_published: true,
  is_anonymous: false,
  is_duplicate_answer_allowed: false,
  created_at: '2026-01-01T00:00:00Z',
  modified_at: '2026-01-01T00:00:00Z',
  admins: ['alice'],
  admin: { users: ['alice'], groups: [] },
  target: { users: [], groups: [] },
  targets: [],
  respondents: [],
  questions: [
    {
      question_id: 1,
      title: '設問1',
      description: '',
      is_required: false,
      question_type: 'Text',
      created_at: '2026-01-01T00:00:00Z',
    },
  ],
  ...override,
});

export const sampleResponse = (override: Partial<GatewayResponse> = {}): GatewayResponse => ({
  response_id: 99,
  questionnaire_id: 10,
  respondent: 'alice',
  is_draft: true,
  is_anonymous: false,
  submitted_at: '2026-01-01T00:00:00Z',
  modified_at: '2026-01-01T00:00:00Z',
  body: [{ question_id: 1, question_type: 'Text', answer: '下書き本文' }],
  ...override,
});
