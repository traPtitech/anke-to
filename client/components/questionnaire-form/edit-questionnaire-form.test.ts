// @vitest-environment nuxt

import { mountSuspended } from '@nuxt/test-utils/runtime';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { nextTick } from 'vue';
import type { GatewayQuestionnaire } from '~/models/questionnaire';
import EditQuestionnaireForm from './edit-questionnaire-form.vue';

const flushAsync = async () => {
  await Promise.resolve();
  await nextTick();
  await Promise.resolve();
  await nextTick();
};

const { mockAddToast, mockPatchQuestionnaireById } = vi.hoisted(() => ({
  mockAddToast: vi.fn(),
  mockPatchQuestionnaireById: vi.fn(),
}));

vi.mock('primevue/usetoast', () => ({
  useToast: () => ({ add: mockAddToast }),
}));

vi.mock('~/composables/type-fetch/anke-to/client', async () => {
  const actual = await vi.importActual<typeof import('~/composables/type-fetch/anke-to/client')>(
    '~/composables/type-fetch/anke-to/client',
  );
  return {
    ...actual,
    patchQuestionnaireById: mockPatchQuestionnaireById,
  };
});

const baseQuestionnaire = (): GatewayQuestionnaire => ({
  questionnaire_id: 77,
  title: '既存アンケート',
  description: '',
  response_viewable_by: 'anyone',
  is_published: false,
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
      question_id: 500,
      title: '設問1',
      description: '',
      is_required: false,
      question_type: 'Text',
      max_length: 1200,
      created_at: '2026-01-01T00:00:00Z',
    },
  ],
});

describe('EditQuestionnaireForm 保存中のロックと再取得分岐', () => {
  beforeEach(() => {
    mockAddToast.mockReset();
    mockPatchQuestionnaireById.mockReset();
  });

  it('保存中は fieldset が disabled になり、明示取得結果で制約を維持する', async () => {
    let resolvePatch!: (val: GatewayQuestionnaire | undefined) => void;
    mockPatchQuestionnaireById.mockReturnValueOnce(
      new Promise<GatewayQuestionnaire | undefined>((resolve) => {
        resolvePatch = resolve;
      }),
    );

    const initial = baseQuestionnaire();
    const wrapper = await mountSuspended(EditQuestionnaireForm, {
      props: { questionnaire: initial },
      global: { stubs: { Icon: true, QuestionnaireMetadataInput: true } },
    });

    const fieldset = wrapper.get<HTMLFieldSetElement>('fieldset.questionnaire-form-fieldset');
    expect(fieldset.element.disabled).toBe(false);

    const saveBtn = wrapper.findAll('button').find((b) => b.text().includes('一時保存'));
    expect(saveBtn).toBeDefined();
    await saveBtn!.trigger('click');

    expect(fieldset.element.disabled).toBe(true);

    resolvePatch({
      ...initial,
      questions: [{ ...initial.questions[0]!, question_id: 901 }],
    });
    await flushAsync();

    expect(fieldset.element.disabled).toBe(false);
    expect(mockAddToast).toHaveBeenCalledWith(expect.objectContaining({ severity: 'success' }));
  });

  it('PATCH 後の再取得に失敗してもローカル設問を失わず警告トーストを出す', async () => {
    mockPatchQuestionnaireById.mockResolvedValueOnce(undefined);

    const wrapper = await mountSuspended(EditQuestionnaireForm, {
      props: { questionnaire: baseQuestionnaire() },
      global: { stubs: { Icon: true, QuestionnaireMetadataInput: true } },
    });

    const saveBtn = wrapper.findAll('button').find((b) => b.text().includes('一時保存'));
    await saveBtn!.trigger('click');
    await flushAsync();

    expect(mockAddToast).toHaveBeenCalledWith(expect.objectContaining({ severity: 'warn' }));
    expect(wrapper.findAll('.question-container')).toHaveLength(1);
  });
});
