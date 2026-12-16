// @vitest-environment nuxt

import { mockNuxtImport, mountSuspended } from '@nuxt/test-utils/runtime';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { defineComponent, h, nextTick } from 'vue';
import { isNavigationFailure, NavigationFailureType, RouterView } from 'vue-router';
import type { GatewayQuestionnaire } from '~/models/questionnaire';
import EditQuestionnaireForm from './edit-questionnaire-form.vue';

const flushAsync = async () => {
  await Promise.resolve();
  await nextTick();
  await Promise.resolve();
  await nextTick();
};

const { mockAddToast, mockNavigate, mockPatchQuestionnaireById } = vi.hoisted(() => ({
  mockNavigate: vi.fn(),
  mockAddToast: vi.fn(),
  mockPatchQuestionnaireById: vi.fn(),
}));

mockNuxtImport('navigateTo', () => mockNavigate);

vi.mock('~/composables/use-toast', () => ({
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

  it('サーバー形式の回答期限を開いただけでは未保存として扱わない', async () => {
    const wrapper = await mountSuspended(EditQuestionnaireForm, {
      props: {
        questionnaire: {
          ...baseQuestionnaire(),
          response_due_date_time: '2099-01-01T00:00:00Z',
        },
      },
      global: { stubs: { Icon: true, UserSpecifierInput: true } },
    });
    await flushAsync();
    const event = new Event('beforeunload', { cancelable: true });
    window.dispatchEvent(event);
    expect(event.defaultPrevented).toBe(false);
    wrapper.unmount();
  });
});

describe('EditQuestionnaireForm の送信と失敗時の扱い', () => {
  beforeEach(() => {
    mockAddToast.mockReset();
    mockNavigate.mockReset();
    mockPatchQuestionnaireById.mockReset();
  });

  const mountForm = async (override: Partial<GatewayQuestionnaire> = {}) => {
    const wrapper = await mountSuspended(EditQuestionnaireForm, {
      props: { questionnaire: { ...baseQuestionnaire(), ...override } },
      global: { stubs: { Icon: true, QuestionnaireMetadataInput: true } },
    });
    const click = async (label: string) => {
      const button = wrapper.findAll('button').find((b) => b.text() === label);
      if (!button) throw new Error(label + ' ボタンがありません');
      await button.trigger('click');
      await flushAsync();
    };
    const title = wrapper.get<HTMLInputElement>('input[placeholder="質問 (必須)"]');
    const isLeaveBlocked = () => {
      const event = new Event('beforeunload', { cancelable: true });
      window.dispatchEvent(event);
      return event.defaultPrevented;
    };
    return { wrapper, click, title, isLeaveBlocked };
  };

  it('未保存の変更がある間だけ離脱を確認し、保存に失敗しても入力を残す', async () => {
    vi.spyOn(console, 'error').mockImplementation(() => {});
    const { wrapper, click, title, isLeaveBlocked } = await mountForm();
    expect(isLeaveBlocked()).toBe(false);
    await title.setValue('変更した設問');
    expect(isLeaveBlocked()).toBe(true);

    mockPatchQuestionnaireById.mockRejectedValueOnce(new Error('offline'));
    await click('一時保存');
    expect(mockAddToast).toHaveBeenCalledWith(
      expect.objectContaining({ severity: 'error', summary: 'アンケートの一時保存に失敗しました' }),
    );
    expect(title.element.value).toBe('変更した設問');
    expect(isLeaveBlocked()).toBe(true);

    mockPatchQuestionnaireById.mockResolvedValueOnce(undefined);
    await click('一時保存');
    expect(isLeaveBlocked()).toBe(false);
    wrapper.unmount();
  });

  it('公開済みのアンケートを下書きに戻せない時は公開状態のままにする', async () => {
    vi.spyOn(console, 'error').mockImplementation(() => {});
    const { wrapper, click } = await mountForm({ is_published: true });
    mockPatchQuestionnaireById.mockRejectedValueOnce(new Error('offline'));
    await click('下書きに戻す');
    expect(mockAddToast).toHaveBeenCalledWith(
      expect.objectContaining({ summary: 'アンケートを下書きに戻せませんでした' }),
    );
    expect(wrapper.text()).toContain('下書きに戻す');
    wrapper.unmount();
  });

  it('未保存の変更がある状態で確認をキャンセルすると遷移を中断して画面に留まる', async () => {
    const confirmSpy = vi.fn(() => false);
    vi.stubGlobal('confirm', confirmSpy);
    const router = useRouter();
    const originalPath = router.currentRoute.value.fullPath;
    const routePath = '/__edit-questionnaire-form-leave-test';
    const removeRoute = router.addRoute({
      path: routePath,
      component: defineComponent({
        setup: () => () => h(EditQuestionnaireForm, { questionnaire: baseQuestionnaire() }),
      }),
    });
    const wrapper = await mountSuspended(defineComponent({ setup: () => () => h(RouterView) }), {
      global: { stubs: { Icon: true, QuestionnaireMetadataInput: true } },
    });
    try {
      await router.push(routePath);
      await flushAsync();
      const title = wrapper.get<HTMLInputElement>('input[placeholder="質問 (必須)"]');
      await title.setValue('変更した設問');
      const currentPath = router.currentRoute.value.fullPath;
      const result = await router.push('/questionnaires/1');
      expect(confirmSpy).toHaveBeenCalledWith('保存していない変更は破棄されます。ページを離れますか？');
      expect(isNavigationFailure(result, NavigationFailureType.aborted)).toBe(true);
      expect(router.currentRoute.value.fullPath).toBe(currentPath);
    } finally {
      wrapper.unmount();
      removeRoute();
      await router.replace(originalPath);
      vi.restoreAllMocks();
      vi.unstubAllGlobals();
    }
  });

  it('タイトルが空ならアンケートを保存も送信もしない', async () => {
    const { wrapper, click } = await mountForm({ title: ' ' });
    await click('一時保存');
    await click('送信');
    expect(mockPatchQuestionnaireById).not.toHaveBeenCalled();
    expect(mockAddToast).toHaveBeenCalledWith(expect.objectContaining({ severity: 'error' }));
    wrapper.unmount();
  });

  it('送信に失敗したら画面に留まり、再試行に成功すると詳細へ移動する', async () => {
    vi.spyOn(console, 'error').mockImplementation(() => {});
    const { wrapper, click, title } = await mountForm();
    await title.setValue('公開する設問');
    mockPatchQuestionnaireById.mockRejectedValueOnce(new Error('offline'));
    await click('送信');
    expect(mockNavigate).not.toHaveBeenCalled();
    expect(mockAddToast).toHaveBeenCalledWith(expect.objectContaining({ summary: 'アンケートの送信に失敗しました' }));

    await click('送信');
    expect(mockPatchQuestionnaireById).toHaveBeenLastCalledWith(
      77,
      expect.objectContaining({
        is_published: true,
        questions: [expect.objectContaining({ question_id: 500, title: '公開する設問' })],
      }),
    );
    expect(mockNavigate).toHaveBeenCalledWith({ path: '/questionnaires/77' });
    expect(mockAddToast).toHaveBeenCalledWith(expect.objectContaining({ severity: 'success' }));
    wrapper.unmount();
  });
});
