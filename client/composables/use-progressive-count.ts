import { type MaybeRefOrGetter, nextTick, onBeforeUnmount, onMounted, shallowRef, toValue, watch } from 'vue';

type Options = {
  /** 最初の描画で表示する件数。初回表示を遅らせないよう、見えている範囲より少し多い程度にする */
  initial?: number;
  /** 最初に 1 回のアイドル時間で追加する件数。以降は描画にかかった時間から調整する */
  step?: number;
};

// 1 回の追加にかける時間の目安。50ms を超えるタスクは入力の応答を遅らせる
const stepBudgetMs = 25;
const maxStep = 200;

const scheduleIdle = (callback: () => void) => {
  if (typeof window.requestIdleCallback === 'function') {
    const id = window.requestIdleCallback(callback, { timeout: 200 });
    return () => window.cancelIdleCallback(id);
  }
  const id = setTimeout(callback, 16);
  return () => clearTimeout(id);
};

/**
 * 長いリストを一度に描画せず、最初の initial 件の後は step 件ずつアイドル時間に描画件数を増やす。
 * 数百件の回答を 1 つのタスクで描画すると弱い端末では数秒間操作を受け付けなくなるため、
 * 描画を短いタスクに分けて入力に応答できるようにする。最終的には全件を描画する。
 */
export const useProgressiveCount = (total: MaybeRefOrGetter<number>, { initial = 10, step = 10 }: Options = {}) => {
  const count = shallowRef(Math.min(initial, toValue(total)));
  let currentStep = step;
  let cancel: (() => void) | undefined;
  let mounted = false;

  const schedule = () => {
    if (!mounted || cancel || count.value >= toValue(total)) return;
    cancel = scheduleIdle(async () => {
      const start = performance.now();
      count.value = Math.min(count.value + currentStep, toValue(total));
      await nextTick();
      // 端末の速さに合わせ、次の追加が予算に収まる件数にする
      const elapsed = performance.now() - start;
      currentStep = Math.max(1, Math.min(maxStep, Math.round((currentStep * stepBudgetMs) / Math.max(elapsed, 1))));
      cancel = undefined;
      schedule();
    });
  };

  watch(
    () => toValue(total),
    (next) => {
      if (count.value > next) count.value = next;
      else if (count.value < Math.min(initial, next)) count.value = Math.min(initial, next);
      schedule();
    },
  );

  onMounted(() => {
    mounted = true;
    schedule();
  });

  onBeforeUnmount(() => {
    mounted = false;
    cancel?.();
    cancel = undefined;
  });

  return count;
};
