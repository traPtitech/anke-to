// @vitest-environment nuxt
import { mount } from '@vue/test-utils';
import { afterEach, expect, it, vi } from 'vitest';
import { defineComponent, shallowRef } from 'vue';
import { provideMarkdownRenderer } from './composables';

const resource = (value: unknown) => ({
  data: shallowRef(value),
  error: shallowRef<Error | null>(null),
  execute: vi.fn().mockResolvedValue(undefined),
});
const stamps = resource([{ id: 'stamp-id', name: 'hello', file_id: 'file-id' }]);
vi.mock('~/composables/type-fetch/anke-to/client', () => ({
  useMe: () => resource({ id: 'me' }),
  useUsers: () => resource([]),
  useChannels: () => resource([]),
  useGroups: () => resource([]),
  useStamps: () => stamps,
}));

afterEach(() => {
  stamps.error.value = null;
  vi.clearAllMocks();
  vi.restoreAllMocks();
});

function mountRenderer() {
  let renderer!: ReturnType<typeof provideMarkdownRenderer>;
  const wrapper = mount(
    defineComponent({
      setup() {
        renderer = provideMarkdownRenderer();
        return () => null;
      },
    }),
  );
  return { renderer, wrapper };
}

it('複数の本文で初期化を共有し、取得したスタンプを描画する', async () => {
  const { renderer, wrapper } = mountRenderer();
  await Promise.all([renderer.initialize(), renderer.initialize()]);
  await renderer.initialize();
  expect(stamps.execute).toHaveBeenCalledTimes(1);
  expect(renderer.initialized.value).toBe(true);
  expect(renderer.renderToHtml('**本文** :hello:')).toContain('<strong>本文</strong>');
  expect(renderer.renderToHtml(':hello:')).toContain('https://image-proxy.trap.jp/stamp/stamp-id');
  wrapper.unmount();
});

it('他の取得が成功してもスタンプ取得の失敗を通知し、再試行で復旧する', async () => {
  vi.spyOn(console, 'error').mockImplementation(() => {});
  const { renderer, wrapper } = mountRenderer();
  stamps.error.value = new Error('offline');
  await renderer.initialize();
  expect(renderer.initializationError.value).toBe(stamps.error.value);
  expect(renderer.initialized.value).toBe(false);
  stamps.error.value = null;
  await renderer.initialize();
  expect(renderer.initializationError.value).toBeUndefined();
  expect(renderer.initialized.value).toBe(true);
  expect(renderer.renderToHtml('**復旧**')).toContain('<strong>復旧</strong>');
  wrapper.unmount();
});
