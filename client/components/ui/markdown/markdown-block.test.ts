// @vitest-environment happy-dom

import { mount } from '@vue/test-utils';
import { ref } from 'vue';
import { describe, expect, it, vi } from 'vitest';
import MarkdownBlock from './markdown-block.vue';

const createRenderer = (options?: { initialized?: boolean; error?: Error }) => {
  const ready = ref(options?.initialized ?? false);
  return {
    ready,
    isReadyFor: vi.fn(() => ready.value),
    initialize: vi.fn(async () => options?.error),
    renderToHtml: vi.fn((content: string) => `<strong>${content}</strong>`),
  };
};

const mountMarkdownBlock = (renderer: ReturnType<typeof createRenderer>) =>
  mount(MarkdownBlock, {
    props: {
      content: 'original markdown',
    },
    global: {
      provide: {
        markdownRenderer: renderer,
      },
    },
  });

describe('MarkdownBlock', () => {
  it('renders Markdown after initialization', async () => {
    const renderer = createRenderer({ initialized: true });
    const wrapper = mountMarkdownBlock(renderer);

    await vi.waitFor(() => expect(renderer.initialize).toHaveBeenCalledWith('original markdown'));
    expect(wrapper.html()).toContain('<strong>original markdown</strong>');
  });

  it('shows readable plain text while the renderer is deferred', () => {
    const renderer = createRenderer();
    const wrapper = mountMarkdownBlock(renderer);

    expect(wrapper.get('.markdown-plain-text').text()).toBe('original markdown');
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
