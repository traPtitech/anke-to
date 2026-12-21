import { ref, watch } from 'vue';

// 期限変更時とアンマウント時に古いタイマーを破棄する。
// ブラウザのタイマーが遅延した場合に備え、送信直前にも確認できるようにする。
export const useResponseDeadline = (getDeadline: () => string | undefined) => {
  const isDueOver = ref(false);
  const refresh = () => {
    const due = getDeadline();
    isDueOver.value = due !== undefined && Date.parse(due) < Date.now();
  };
  watch(
    getDeadline,
    (due, _, onCleanup) => {
      let timer: ReturnType<typeof setTimeout> | undefined;
      const update = () => {
        refresh();
        if (due === undefined || isDueOver.value) return;
        const delay = Date.parse(due) - Date.now() + 1;
        if (Number.isFinite(delay)) timer = setTimeout(update, Math.min(delay, 2 ** 31 - 1));
      };
      update();
      onCleanup(() => clearTimeout(timer));
    },
    { immediate: true },
  );
  return { isDueOver, refresh };
};
