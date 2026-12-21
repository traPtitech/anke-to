// @vitest-environment nuxt

import { mountSuspended } from '@nuxt/test-utils/runtime';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { defineComponent, h } from 'vue';
import { patchQuestionnaireById } from './client';

const originalFetch = globalThis.fetch;

afterEach(() => {
  globalThis.fetch = originalFetch;
  clearNuxtData();
});

describe('patchQuestionnaireById のキャッシュ更新', () => {
  it('表示中の詳細キャッシュを更新し、購読数 (_deps) を増やさない', async () => {
    const key = '/questionnaires/7';
    const Host = defineComponent({
      setup() {
        const { data } = useAsyncData(key, async () => ({ questionnaire_id: 7, title: '旧タイトル' }));
        return () => h('div', data.value?.title ?? '');
      },
    });
    const wrapper = await mountSuspended(Host);
    expect(wrapper.text()).toBe('旧タイトル');

    const nuxtApp = useNuxtApp();
    const depsBefore = nuxtApp._asyncData[key]?._deps;

    globalThis.fetch = vi.fn(async (input: RequestInfo | URL) => {
      const url = typeof input === 'string' ? input : input instanceof URL ? input.toString() : input.url;
      const body = url.endsWith('/questionnaires/7')
        ? { questionnaire_id: 7, title: '新タイトル' }
        : { questionnaires: [], page_max: 1 };
      return new Response(JSON.stringify(body), { status: 200, headers: { 'Content-Type': 'application/json' } });
    });

    const refreshed = await patchQuestionnaireById(7, {} as never);

    expect(refreshed).toMatchObject({ title: '新タイトル' });
    expect(wrapper.text()).toBe('新タイトル');
    expect(nuxtApp._asyncData[key]?._deps).toBe(depsBefore);

    wrapper.unmount();
  });
});
