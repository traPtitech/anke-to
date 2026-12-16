// @vitest-environment nuxt
import { mount } from '@vue/test-utils';
import { afterEach, expect, it, vi } from 'vitest';
import { defineComponent, shallowRef } from 'vue';
import { preloadMarkdownIt, provideMarkdownRenderer } from './composables';

const resource = (value: unknown) => {
  const data = shallowRef<unknown>();
  const error = shallowRef<Error | null>(null);
  return {
    data,
    error,
    execute: vi.fn(async () => {
      data.value = error.value ? null : value;
    }),
  };
};
const stamps = resource([{ id: 'stamp-id', name: 'hello', file_id: 'file-id' }]);
const users = resource([]);
const channels = resource([]);
vi.mock('~/composables/type-fetch/anke-to/client', () => ({
  useMe: () => resource({ id: 'me' }),
  useUsers: () => users,
  useChannels: () => channels,
  useGroups: () => resource([]),
  useStamps: () => stamps,
}));

afterEach(() => {
  stamps.error.value = null;
  for (const r of [stamps, users, channels]) r.data.value = undefined;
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

it('本文が届く前に preload すると initialize を待たずに描画できる', async () => {
  preloadMarkdownIt();
  const { renderer, wrapper } = mountRenderer();
  await vi.waitFor(() => expect(renderer.isReadyFor('**本文**')).toBe(true));
  expect(renderer.renderToHtml('**本文**')).toContain('<strong>本文</strong>');
  wrapper.unmount();
});

it('複数の本文で初期化を共有し、取得したスタンプを描画する', async () => {
  const { renderer, wrapper } = mountRenderer();
  await Promise.all([renderer.initialize(':hello:'), renderer.initialize(':hello:')]);
  await renderer.initialize(':hello:');
  expect(stamps.execute).toHaveBeenCalledTimes(1);
  expect(renderer.isReadyFor(':hello:')).toBe(true);
  expect(renderer.renderToHtml('**本文** :hello:')).toContain('<strong>本文</strong>');
  expect(renderer.renderToHtml(':hello:')).toContain('https://image-proxy.trap.jp/stamp/stamp-id');
  wrapper.unmount();
});

it('スタンプも埋め込みも無い本文では traQ の一覧を取得しない', async () => {
  const { renderer, wrapper } = mountRenderer();
  expect(await renderer.initialize('**本文** 12時に集合')).toBeUndefined();
  expect(renderer.isReadyFor('**本文** 12時に集合')).toBe(true);
  expect(renderer.renderToHtml('**本文**')).toContain('<strong>本文</strong>');
  expect(stamps.execute).not.toHaveBeenCalled();
  expect(users.execute).not.toHaveBeenCalled();
  expect(channels.execute).not.toHaveBeenCalled();
  expect(renderer.isReadyFor(':hello:')).toBe(false);
  wrapper.unmount();
});

it('埋め込みを含む本文ではチャンネルなどの一覧を取得する', async () => {
  const { renderer, wrapper } = mountRenderer();
  await renderer.initialize('!{"type":"channel","raw":"#gps","id":"c"}');
  expect(channels.execute).toHaveBeenCalledTimes(1);
  expect(users.execute).toHaveBeenCalledTimes(1);
  expect(stamps.execute).not.toHaveBeenCalled();
  wrapper.unmount();
});

it('スタンプ取得の失敗を返し、再試行で復旧する', async () => {
  vi.spyOn(console, 'error').mockImplementation(() => {});
  const { renderer, wrapper } = mountRenderer();
  stamps.error.value = new Error('offline');
  expect(await renderer.initialize(':hello:')).toBe(stamps.error.value);
  // 失敗したのはスタンプだけなので、スタンプを使わない本文は描画できる
  expect(renderer.isReadyFor('**復旧**')).toBe(true);
  stamps.error.value = null;
  expect(await renderer.initialize(':hello:')).toBeUndefined();
  expect(renderer.isReadyFor(':hello:')).toBe(true);
  expect(renderer.renderToHtml('**復旧**')).toContain('<strong>復旧</strong>');
  wrapper.unmount();
});
