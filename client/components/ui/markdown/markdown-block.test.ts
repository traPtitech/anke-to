// @vitest-environment happy-dom

import { mount } from '@vue/test-utils';
import { ref } from 'vue';
import { describe, expect, it, vi } from 'vitest';

const { preloadMarkdownIt } = vi.hoisted(() => ({ preloadMarkdownIt: vi.fn() }));
vi.mock('./composables', async (importOriginal) => {
  const actual = await importOriginal<typeof import('./composables')>();
  return { ...actual, preloadMarkdownIt };
});

import MarkdownBlock from './markdown-block.vue';
import QuotedFile from './quoted-file.vue';
import QuotedMessage from './quoted-message.vue';

// Vitest 5 はテスト開始時にモックの呼び出し履歴を消す。import 時点の回数を記録する。
const preloadsOnImport = preloadMarkdownIt.mock.calls.length;

const createRenderer = (options?: { initialized?: boolean; error?: Error }) => {
  const ready = ref(options?.initialized ?? false);
  return {
    ready,
    isReadyFor: vi.fn(() => ready.value),
    initialize: vi.fn(async () => options?.error),
    render: vi.fn((content: string, _options?: { embed?: boolean }) => ({ html: `<strong>${content}</strong>`, messageIds: ['message-id'], fileIds: ['file-id'] })),
  };
};

const mountMarkdownBlock = (renderer: ReturnType<typeof createRenderer>) =>
  mount(MarkdownBlock, {
    props: {
      content: 'original markdown',
    },
    global: {
      stubs: { QuotedMessage: true, QuotedFile: true },
      provide: {
        markdownRenderer: renderer,
      },
    },
  });

describe('MarkdownBlock', () => {
  it('starts loading the renderer before the content arrives', () => {
    expect(preloadsOnImport).toBe(1);
  });

  it('renders Markdown after initialization', async () => {
    const renderer = createRenderer({ initialized: true });
    const wrapper = mountMarkdownBlock(renderer);

    await vi.waitFor(() => expect(renderer.initialize).toHaveBeenCalledWith('original markdown'));
    expect(wrapper.html()).toContain('<strong>original markdown</strong>');
  });

  it('expands linked traQ messages and files unless told not to', async () => {
    const renderer = createRenderer({ initialized: true });
    const wrapper = mountMarkdownBlock(renderer);
    expect(wrapper.findAllComponents(QuotedMessage).map((q) => q.props())).toEqual([
      { messageId: 'message-id', depth: 1 },
    ]);
    expect(wrapper.findAllComponents(QuotedFile).map((f) => f.props('fileId'))).toEqual(['file-id']);
    expect(renderer.render).toHaveBeenLastCalledWith('original markdown', { embed: true });

    await wrapper.setProps({ hideQuotes: true });
    expect(wrapper.findComponent(QuotedMessage).exists()).toBe(false);
    expect(wrapper.findComponent(QuotedFile).exists()).toBe(false);
    // 展開しないときは、本文からリンクを除かせない
    expect(renderer.render).toHaveBeenLastCalledWith('original markdown', { embed: false });
  });

  it('stops expanding at a quote inside a quote', async () => {
    const wrapper = mountMarkdownBlock(createRenderer({ initialized: true }));
    await wrapper.setProps({ quoteDepth: 1 });
    expect(wrapper.findComponent(QuotedMessage).props('depth')).toBe(2);
    await wrapper.setProps({ quoteDepth: 2 });
    expect(wrapper.findComponent(QuotedMessage).exists()).toBe(false);
  });

  it('shows readable plain text while the renderer is deferred', () => {
    const renderer = createRenderer();
    const wrapper = mountMarkdownBlock(renderer);

    expect(wrapper.get('.markdown-plain-text').text()).toBe('original markdown');
  });

  it('keeps paragraph structure in the fallback to avoid shifting content when rendered', () => {
    const renderer = createRenderer();
    const wrapper = mount(MarkdownBlock, {
      props: { content: 'first paragraph\n\nsecond paragraph' },
      global: { provide: { markdownRenderer: renderer } },
    });

    expect(wrapper.findAll('.markdown-plain-text p').map((p) => p.text())).toEqual([
      'first paragraph',
      'second paragraph',
    ]);
  });

  it('shows the original content and allows retrying after initialization fails', async () => {
    const renderer = createRenderer({ error: new Error('load failed') });
    const wrapper = mountMarkdownBlock(renderer);

    await vi.waitFor(() => expect(wrapper.find('[role="alert"]').exists()).toBe(true));

    expect(wrapper.get('[role="alert"]').text()).toContain('Markdown の表示に失敗しました。');
    expect(wrapper.get('pre').text()).toBe('original markdown');

    renderer.initialize.mockClear();
    await wrapper.get('button').trigger('click');

    expect(renderer.initialize).toHaveBeenCalledOnce();
  });

  it('renders after the renderer becomes ready', async () => {
    const renderer = createRenderer();
    const wrapper = mountMarkdownBlock(renderer);
    renderer.ready.value = true;
    await wrapper.vm.$nextTick();

    expect(wrapper.html()).toContain('<strong>original markdown</strong>');
  });

  it('loads again when the content changes before it is ready', async () => {
    const renderer = createRenderer();
    const wrapper = mountMarkdownBlock(renderer);
    await wrapper.setProps({ content: ':stamp:' });

    expect(renderer.initialize).toHaveBeenCalledWith(':stamp:');
  });
});
