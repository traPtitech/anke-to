export type ToastSeverity = 'success' | 'error' | 'warn';

export type ToastMessageOptions = {
  severity: ToastSeverity;
  summary: string;
  detail?: string;
  /** 表示し続けるミリ秒。省略すると閉じるボタンを押すまで残る */
  life?: number;
  /** 'top' にするとダイアログの上端 (見出しの下) に出す。省略時は通常の位置 */
  placement?: 'default' | 'top';
};

export type ToastMessage = ToastMessageOptions & { id: number };

const messages = ref<ToastMessage[]>([]);
let nextId = 0;
const timers = new Map<number, ReturnType<typeof setTimeout>>();

const remove = (id: number) => {
  clearTimeout(timers.get(id));
  timers.delete(id);
  messages.value = messages.value.filter((message) => message.id !== id);
};

const add = (options: ToastMessageOptions) => {
  const id = nextId++;
  messages.value = [...messages.value, { ...options, id }];
  if (options.life !== undefined) {
    timers.set(
      id,
      setTimeout(() => remove(id), options.life),
    );
  }
};

/** 画面右下に通知を出す。表示は app.vue の BaseToast が担う */
export const useToast = () => ({ add, remove, messages: readonly(messages) });
