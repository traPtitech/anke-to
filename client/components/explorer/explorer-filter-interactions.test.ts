// @vitest-environment nuxt
import { mockNuxtImport, mountSuspended } from '@nuxt/test-utils/runtime';
import { enableAutoUnmount, flushPromises } from '@vue/test-utils';
import { afterEach, beforeEach, expect, it, onTestFinished, vi } from 'vitest';
import { reactive } from 'vue';
import ExplorerAdvancedFilterGrid from './explorer-advanced-filter-grid.vue';
import ExplorerFilterPanel from './explorer-filter-panel.vue';
import ExplorerLoadingSkeleton from './explorer-loading-skeleton.vue';

const route = reactive<{ path: string; query: Record<string, string> }>({ path: '/explorer', query: {} });
mockNuxtImport('useRoute', () => () => route);

enableAutoUnmount(afterEach);
beforeEach(() => {
  route.query = {};
  vi.spyOn(useRouter(), 'replace').mockImplementation(async (to) => {
    if (typeof to === 'object' && to.query) {
      route.query = {};
      for (const [key, value] of Object.entries(to.query)) {
        if (typeof value === 'string') route.query[key] = value;
      }
    }
  });
});
afterEach(() => vi.restoreAllMocks());

class TestAnimation extends EventTarget implements Animation {
  readonly overallProgress = null;
  currentTime: CSSNumberish | null = null;
  effect: AnimationEffect | null = null;
  readonly finished: Promise<Animation> = Promise.resolve(this);
  id = '';
  oncancel: ((this: Animation, ev: AnimationPlaybackEvent) => unknown) | null = null;
  onfinish: ((this: Animation, ev: AnimationPlaybackEvent) => unknown) | null = null;
  onremove: ((this: Animation, ev: AnimationPlaybackEvent) => unknown) | null = null;
  readonly pending = false;
  readonly playState: AnimationPlayState = 'idle';
  playbackRate = 1;
  readonly ready: Promise<Animation> = Promise.resolve(this);
  readonly replaceState: AnimationReplaceState = 'removed';
  startTime: CSSNumberish | null = null;
  timeline: AnimationTimeline | null = null;
  readonly cancel = vi.fn(() => {
    this.dispatchEvent(new Event('cancel'));
  });

  constructor(readonly keyframes: Keyframe[]) {
    super();
  }

  commitStyles() {}
  finish() {}
  pause() {}
  persist() {}
  play() {}
  reverse() {}
  updatePlaybackRate() {}
}

const mockAnimations = () => {
  const animations: TestAnimation[] = [];
  const original = Object.getOwnPropertyDescriptor(HTMLElement.prototype, 'animate');
  const animate: HTMLElement['animate'] = (keyframes) => {
    const animation = new TestAnimation(Array.isArray(keyframes) ? keyframes : []);
    animations.push(animation);
    return animation;
  };
  HTMLElement.prototype.animate = animate;
  onTestFinished(() => {
    if (original) Object.defineProperty(HTMLElement.prototype, 'animate', original);
    else Reflect.deleteProperty(HTMLElement.prototype, 'animate');
  });
  return animations;
};

const queryList = (matches: boolean): MediaQueryList => {
  const list = window.matchMedia('(prefers-reduced-motion: reduce)');
  Object.defineProperty(list, 'matches', { value: matches });
  return list;
};

const rect = (height: number): DOMRect => new DOMRect(0, 0, 0, height);

const mountPanel = (props = {}, stubs = {}) =>
  mountSuspended(ExplorerFilterPanel, {
    props,
    global: { stubs: { Icon: true, ExplorerAdvancedFilterGrid, ...stubs } },
  });
type Panel = Awaited<ReturnType<typeof mountPanel>>;

const button = (view: Panel, text: string) => {
  const found = view.findAll<HTMLButtonElement>('button').find((b) => b.text() === text);
  if (!found) throw new Error(`button not found: ${text}`);
  return found;
};
const toggle = async (view: Panel) => {
  await view.get('.advanced-filter-toggle').trigger('click');
  await flushPromises();
};

it('タブ件数は読込中を「?」とし、読込後は未取得のタブを0件にする', async () => {
  const view = await mountPanel({ tabCountsLoading: true, tabCounts: { all: 7 } });
  expect(button(view, 'すべて (?)').attributes('aria-pressed')).toBe('true');
  await view.setProps({ tabCountsLoading: false });
  expect(button(view, 'すべて (7)').exists()).toBe(true);
  expect(button(view, '下書き (0)').attributes('aria-pressed')).toBe('false');
});

it('詳細条件を組み合わせるとURLと選択中タブが追従し、解除すると条件が消える', async () => {
  route.query = { page: '2' };
  const view = await mountPanel();
  await toggle(view);
  const choose = async (title: string, label: string) => {
    const block = view.findAll('.advanced-filter-block').find((b) => b.get('.advanced-filter-title').text() === title);
    const option = block?.findAll('button').find((b) => b.text() === label);
    if (!option) throw new Error(`${title}: ${label}`);
    await option.trigger('click');
    await flushPromises();
  };

  await choose('対象', '自分が対象');
  expect(route.query).toEqual({ filter: 'targeting' });
  await choose('回答状態', '自分が未回答');
  expect(button(view, '未回答 (0)').attributes('aria-pressed')).toBe('true');
  await choose('下書き', '下書きあり');
  await choose('管理', '管理中 (下書き)');
  expect(route.query.filter).toBe('administered,draft,targeting,unanswered,unpublished');
  expect(view.findAll('.tab-row button[aria-pressed="true"]')).toHaveLength(0);

  await choose('回答状態', '自分が回答済み');
  await choose('管理', '管理中 (全て)');
  expect(route.query.filter).toBe('administered,answered,draft,targeting');
  for (const title of ['対象', '回答状態', '下書き', '管理']) await choose(title, 'フィルタなし');
  expect(route.query.filter).toBeUndefined();
});

it('「期限内のみ」は他の条件を保ったまま付け外しする', async () => {
  route.query = { filter: 'answered', page: '3' };
  const view = await mountPanel();
  const due = view.get('.due-toggle-input');
  await due.setValue(true);
  expect(route.query).toEqual({ filter: 'answered,due' });
  await due.setValue(false);
  expect(route.query).toEqual({ filter: 'answered' });
});

it('開閉アニメーション中に閉じ直しても途中の状態から続け、完了後に入力欄を取り除く', async () => {
  const animations = mockAnimations();
  vi.spyOn(window, 'matchMedia').mockReturnValue(queryList(false));
  vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockReturnValue(rect(200));
  const view = await mountPanel({}, { transition: false });
  await toggle(view);
  const panel = () => view.find<HTMLElement>('.advanced-filter-panel');
  expect(animations[0].keyframes.map((frame) => frame.height)).toEqual(['0px', '200px']);
  expect(panel().element.style.overflow).toBe('hidden');

  await toggle(view);
  expect(animations[0].cancel).toHaveBeenCalled();
  expect(animations[1].keyframes.at(-1)).toMatchObject({ height: '0px', opacity: 0 });
  expect(panel().exists()).toBe(true);
  animations[1].dispatchEvent(new Event('finish'));
  await flushPromises();
  expect(panel().exists()).toBe(false);

  await toggle(view);
  animations[2].dispatchEvent(new Event('finish'));
  expect(panel().element.style.overflow).toBe('');
});

it('展開後に画面幅が変わって高さが変わっても、今の高さから閉じる', async () => {
  const animations = mockAnimations();
  vi.spyOn(window, 'matchMedia').mockReturnValue(queryList(false));
  let height = 200;
  vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockImplementation(() => rect(height));
  const view = await mountPanel({}, { transition: false });
  await toggle(view);
  expect(animations[0].keyframes.map((frame) => frame.height)).toEqual(['0px', '200px']);
  animations[0].dispatchEvent(new Event('finish'));
  await flushPromises();

  // 一覧幅のリサイズでフィルターパネルの自然な高さが 200px → 340px に変わった
  height = 340;
  await toggle(view);
  expect(animations[1].keyframes.map((frame) => frame.height)).toEqual(['340px', '0px']);
  animations[1].dispatchEvent(new Event('finish'));
  await flushPromises();
  expect(view.find('.advanced-filter-panel').exists()).toBe(false);
});

it('視差効果を減らす設定では待たずに閉じる', async () => {
  vi.spyOn(window, 'matchMedia').mockReturnValue(queryList(true));
  const view = await mountPanel({}, { transition: false });
  await toggle(view);
  await toggle(view);
  expect(view.find('.advanced-filter-panel').exists()).toBe(false);
});

it('読込中の骨組みは指定件数を表示し、読み上げ対象にしない', async () => {
  const view = await mountSuspended(ExplorerLoadingSkeleton, {
    props: { cardCount: 3 },
    global: { stubs: { Icon: true } },
  });
  expect(view.findAll('.skeleton-card')).toHaveLength(3);
  expect(view.get('.explorer-loading-skeleton').attributes('aria-hidden')).toBe('true');
});
