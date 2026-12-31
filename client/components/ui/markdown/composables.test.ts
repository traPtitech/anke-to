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
  expect(renderer.render('**本文**').html).toContain('<strong>本文</strong>');
  wrapper.unmount();
});

it('複数の本文で初期化を共有し、取得したスタンプを描画する', async () => {
  const { renderer, wrapper } = mountRenderer();
  await Promise.all([renderer.initialize(':hello:'), renderer.initialize(':hello:')]);
  await renderer.initialize(':hello:');
  expect(stamps.execute).toHaveBeenCalledTimes(1);
  expect(renderer.isReadyFor(':hello:')).toBe(true);
  expect(renderer.render('**本文** :hello:').html).toContain('<strong>本文</strong>');
  expect(renderer.render(':hello:').html).toContain('https://image-proxy.trap.jp/stamp/stamp-id');
  wrapper.unmount();
});

it('スタンプも埋め込みも無い本文では traQ の一覧を取得しない', async () => {
  const { renderer, wrapper } = mountRenderer();
  expect(await renderer.initialize('**本文** 12時に集合')).toBeUndefined();
  expect(renderer.isReadyFor('**本文** 12時に集合')).toBe(true);
  expect(renderer.render('**本文**').html).toContain('<strong>本文</strong>');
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
  expect(renderer.render('**復旧**').html).toContain('<strong>復旧</strong>');
  wrapper.unmount();
});

const messageUrl = 'https://q.trap.jp/messages/01a2ca12-babd-77fd-b0b4-a135f55027a8';
const fileId = '01a2ca12-babd-77fd-b0b4-a135f55027a9';
const fileUrl = `https://q.trap.jp/files/${fileId}`;

it.each([
  ['メッセージのリンクだけ', messageUrl, [messageUrl]],
  ['ファイルのリンクだけ', fileUrl, [fileUrl]],
  ['文章の後', `詳細はこちら\n${messageUrl}`, [messageUrl]],
  ['連続するリンク', `${messageUrl}\n\n${fileUrl}`, [messageUrl, fileUrl]],
  ['外部のリンクだけ', 'https://example.com/', ['https://example.com/']],
  ['外部のリンクの前', `${messageUrl}\nhttps://example.com/`, [messageUrl, 'https://example.com/']],
])('本文に書いた URL を省かずリンクとして描画する: %s', async (_, content, urls) => {
  const { renderer, wrapper } = mountRenderer();
  await renderer.initialize(content);
  const html = renderer.render(content).html;
  const body = new DOMParser().parseFromString(html, 'text/html').body;
  const links = [...body.querySelectorAll('a')];
  expect(links.map((a) => a.getAttribute('href'))).toEqual(urls);
  expect(links.map((a) => a.textContent)).toEqual(urls);
  expect(links.every((a) => a.target === '_blank' && a.rel.includes('noopener'))).toBe(true);
  expect(html.match(/<\/a>/g)).toHaveLength(urls.length);
  wrapper.unmount();
});

const quotedId = '01a2ca12-babd-77fd-b0b4-a135f55027a8';

it.each([
  ['末尾のリンクは本文から除く', `詳細\n${messageUrl}\n${fileUrl}`, '<p>詳細</p>\n', [quotedId], [fileId]],
  ['リンクだけなら本文を空にする', `${messageUrl}\n${messageUrl}`, '', [quotedId], []],
])('展開するとき: %s', async (_, content, html, messageIds, fileIds) => {
  const { renderer, wrapper } = mountRenderer();
  await renderer.initialize(content);
  expect(renderer.render(content, { embed: true })).toEqual({ html, messageIds, fileIds });
  wrapper.unmount();
});

it('文中のリンクは残したまま展開する', async () => {
  const content = `詳細は ${messageUrl} を参照`;
  const { renderer, wrapper } = mountRenderer();
  await renderer.initialize(content);
  const rendered = renderer.render(content, { embed: true });
  expect(rendered.html).toContain(`href="${messageUrl}"`);
  expect(rendered.messageIds).toEqual([quotedId]);
  wrapper.unmount();
});

it.each([
  ['外部のリンク', 'https://example.com/'],
  ['コードと伏せ字の中', `\`${messageUrl}\` !!${messageUrl}!!`],
  ['他のサイトの同じパス', messageUrl.replace('q.trap.jp', 'example.com')],
])('展開の対象にしない: %s', async (_, content) => {
  const { renderer, wrapper } = mountRenderer();
  await renderer.initialize(content);
  expect(renderer.render(content, { embed: true })).toMatchObject({ messageIds: [], fileIds: [] });
  wrapper.unmount();
});
