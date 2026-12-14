// @vitest-environment happy-dom
import { mount } from '@vue/test-utils';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import { defineComponent, h, nextTick, ref } from 'vue';
import { useProgressiveCount } from './use-progressive-count';

beforeEach(() => {
  vi.useFakeTimers();
  // happy-dom の requestIdleCallback を使わず、setTimeout による代替経路も確認できるようにする
  vi.stubGlobal('requestIdleCallback', undefined);
});
afterEach(() => {
  vi.useRealTimers();
  vi.unstubAllGlobals();
});

const mountCounter = (total: ReturnType<typeof ref<number>>, options?: Parameters<typeof useProgressiveCount>[1]) => {
  let count!: ReturnType<typeof useProgressiveCount>;
  const wrapper = mount(
    defineComponent({
      setup() {
        count = useProgressiveCount(() => total.value!, options);
        return () => h('div');
      },
    }),
  );
  return { wrapper, count: () => count.value };
};

it('renders the first items immediately and the rest step by step', async () => {
  const total = ref(50);
  const { count, wrapper } = mountCounter(total, { initial: 10, step: 15 });
  expect(count()).toBe(10);
  await vi.advanceTimersByTimeAsync(16);
  expect(count()).toBe(25);
  await vi.runAllTimersAsync();
  expect(count()).toBe(50);
  wrapper.unmount();
});

it('adds fewer items per step when rendering is slow', async () => {
  const total = ref(1000);
  const { count, wrapper } = mountCounter(total, { initial: 10, step: 100 });
  let now = 0;
  // 100 件の追加に 50ms かかる遅い端末では、予算 25ms に収まる 50 件ずつにする
  vi.spyOn(performance, 'now').mockImplementation(() => (now += 50));
  await vi.advanceTimersByTimeAsync(16);
  expect(count()).toBe(110);
  await vi.advanceTimersByTimeAsync(16);
  expect(count()).toBe(160);
  wrapper.unmount();
});

it('follows changes of the total', async () => {
  const total = ref(5);
  const { count, wrapper } = mountCounter(total, { initial: 10, step: 10 });
  expect(count()).toBe(5);
  total.value = 30;
  await nextTick();
  expect(count()).toBe(10);
  await vi.runAllTimersAsync();
  expect(count()).toBe(30);
  total.value = 3;
  await nextTick();
  expect(count()).toBe(3);
  wrapper.unmount();
});

it('uses requestIdleCallback when available and cancels on unmount', async () => {
  const cancel = vi.fn();
  vi.stubGlobal(
    'requestIdleCallback',
    vi.fn(() => 7),
  );
  vi.stubGlobal('cancelIdleCallback', cancel);
  const total = ref(100);
  const { wrapper } = mountCounter(total);
  expect(window.requestIdleCallback).toHaveBeenCalledOnce();
  wrapper.unmount();
  expect(cancel).toHaveBeenCalledWith(7);
});
