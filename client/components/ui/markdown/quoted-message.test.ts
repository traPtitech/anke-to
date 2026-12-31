// @vitest-environment nuxt
import { flushPromises, mount } from '@vue/test-utils';
import { clearNuxtData } from '#app';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import type { Component } from 'vue';
import MarkdownBlock from './markdown-block.vue';
import QuotedFile from './quoted-file.vue';
import QuotedMessage from './quoted-message.vue';

const id = '01a2ca12-babd-77fd-b0b4-a135f55027a8';
const message = {
  id,
  content: '**本文**',
  channel_path: '/general/dev',
  created_at: '2026-01-02T03:04:00Z',
  updated_at: '2026-01-02T03:04:00Z',
  author: { id, name: 'alice', display_name: 'Alice', icon_file_id: id, is_bot: false },
};
const file = { id, name: '地図.png', mime: 'image/png', thumbnail: { width: 960, height: 480 } };

const respond = vi.fn<(url: string) => Response>();
beforeEach(() => {
  vi.stubGlobal('fetch', async (request: Request) => respond(new URL(request.url).pathname));
});
afterEach(() => {
  clearNuxtData();
  vi.unstubAllGlobals();
  respond.mockReset();
});

const show = async (component: Component, props: Record<string, unknown>, body: unknown, status = 200) => {
  respond.mockImplementation(() => Response.json(body, { status }));
  const wrapper = mount(component, { props, global: { stubs: { Icon: true, MarkdownBlock: true } } });
  const loading = wrapper.text();
  await flushPromises();
  await vi.waitFor(() => expect(wrapper.text()).not.toContain('読み込み中'));
  return { wrapper, loading };
};

it('メッセージの投稿者・本文・投稿先を出し、traQ で開ける', async () => {
  const { wrapper, loading } = await show(QuotedMessage, { messageId: id, depth: 1 }, message);
  expect(loading).toContain('読み込み中');
  expect(respond).toHaveBeenCalledWith(`/api/traq/messages/${id}`);
  expect(wrapper.text()).toContain('Alice');
  expect(wrapper.text()).toContain('#general/dev');
  expect(wrapper.text()).not.toContain('編集済み');
  expect(wrapper.text()).not.toContain('BOT');
  expect(wrapper.get('a').attributes('href')).toBe(`https://q.trap.jp/messages/${id}`);
  expect(wrapper.getComponent(MarkdownBlock).props()).toMatchObject({ content: '**本文**', quoteDepth: 1 });

  await wrapper.get('img').trigger('error');
  expect(wrapper.find('img').exists()).toBe(false);
});

it('編集されたことと Bot の投稿であることを示し、表示名がなければ traQ ID を出す', async () => {
  const { wrapper } = await show(
    QuotedMessage,
    { messageId: id, depth: 1 },
    {
      ...message,
      updated_at: '2026-01-02T04:00:00Z',
      author: { ...message.author, display_name: undefined, is_bot: true },
    },
  );
  expect(wrapper.get('bdi').text()).toBe('alice');
  expect(wrapper.text()).toContain('編集済み');
  expect(wrapper.text()).toContain('BOT');
});

it('見られないメッセージでも traQ へのリンクを残す', async () => {
  const { wrapper } = await show(QuotedMessage, { messageId: id, depth: 1 }, { message: 'not found' }, 404);
  expect(wrapper.text()).toContain('表示できないメッセージ');
  expect(wrapper.get('a').attributes('href')).toBe(`https://q.trap.jp/messages/${id}`);
});

it('画像は縦横比を保った枠に出し、読み込めなければファイル名にする', async () => {
  const { wrapper } = await show(QuotedFile, { fileId: id }, file);
  expect(respond).toHaveBeenCalledWith(`/api/traq/files/${id}`);
  expect(wrapper.get('a').attributes('style')).toContain('width: 480px');
  expect(wrapper.get('img').attributes()).toMatchObject({ alt: '地図.png', src: `/api/traq/files/${id}/thumbnail` });
  expect(wrapper.find('.quoted-file-play').exists()).toBe(false);

  await wrapper.get('img').trigger('error');
  expect(wrapper.find('img').exists()).toBe(false);
  expect(wrapper.text()).toBe('地図.png');
});

it('動画のサムネイルには再生の印を重ねる', async () => {
  const { wrapper } = await show(QuotedFile, { fileId: id }, { ...file, mime: 'video/mp4' });
  expect(wrapper.find('.quoted-file-play').exists()).toBe(true);
});

it.each(['image/svg+xml', 'audio/mpeg', 'video/mp4', 'application/pdf'])(
  'サムネイルのない %s はアイコンと名前で出す',
  async (mime) => {
    const { wrapper } = await show(QuotedFile, { fileId: id }, { id, name: 'ファイル', mime });
    expect(wrapper.find('img').exists()).toBe(false);
    // ビルドに同梱されていないアイコンは空になる
    expect(wrapper.find('svg path').exists()).toBe(true);
    expect(wrapper.text()).toBe('ファイル');
    expect(wrapper.get('a').attributes('href')).toBe(`https://q.trap.jp/files/${id}`);
  },
);

it('見られないファイルでも traQ へのリンクを残す', async () => {
  const { wrapper } = await show(QuotedFile, { fileId: id }, { message: 'not found' }, 404);
  expect(wrapper.text()).toBe('表示できないファイル');
  expect(wrapper.get('a').attributes('href')).toBe(`https://q.trap.jp/files/${id}`);
});
