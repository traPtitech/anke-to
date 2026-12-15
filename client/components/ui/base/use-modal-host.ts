// 開いているモーダルの <dialog> を開いた順に持つ。
// モーダルが開くと、その外側は操作も読み上げもできなくなり (inert)、表示も top layer の下に隠れる。
// トーストのように、ダイアログが開いていても見せて操作させたいものは、一番上のダイアログの中へ移す。
const openModals = shallowRef<readonly HTMLElement[]>([]);

export const modalHost = computed<HTMLElement | 'body'>(() => openModals.value.at(-1) ?? 'body');

export const pushModalHost = (dialog: HTMLElement) => {
  openModals.value = [...openModals.value.filter((element) => element !== dialog), dialog];
};

export const removeModalHost = (dialog: HTMLElement) => {
  openModals.value = openModals.value.filter((element) => element !== dialog);
};
