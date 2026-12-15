<script lang="ts" setup>
import BaseButton from './base-button.vue';
import BaseIcon from './base-icon.vue';
import { iconTimes } from './icons';
import { pushModalHost, removeModalHost } from './use-modal-host';

defineOptions({ inheritAttrs: false });

// class や style (幅の指定など) はダイアログ本体に付く
const props = defineProps<{ header: string }>();
const visible = defineModel<boolean>('visible', { required: true });

const titleId = useId();
const dialogRef = useTemplateRef<HTMLDialogElement>('dialog');
let previouslyFocused: HTMLElement | null = null;

const close = () => {
  visible.value = false;
};

// ネイティブの <dialog> を showModal() で開く。外側の操作と読み上げを止め (inert)、
// 最初のフォーカス (autofocus の閉じるボタン) と Escape (cancel イベント) はブラウザに任せる。
// v-if で出し入れし、閉じるアニメーションの間はモーダルのまま残す。
// フォーカスは要素が消えてから (after-leave で) 戻す。残っている間はダイアログの外が inert でフォーカスできない。
// テンプレート参照は leave の始めに null になるので、そこでは要素がもう消えているとき (Transition が無いとき) だけ戻す
const restoreFocus = () => {
  previouslyFocused?.focus();
  previouslyFocused = null;
};

// トーストなどは閉じるアニメーションが終わるまでダイアログの中に残す (暗幕の下に隠さない)
const handleAfterLeave = (element: Element) => {
  if (element instanceof HTMLElement) removeModalHost(element);
  restoreFocus();
};

watch(
  dialogRef,
  (dialog, previous) => {
    if (!dialog) {
      // Transition が無く、要素がもう消えているときはここで後片付けする (あれば after-leave で行う)
      if (previous && !previous.isConnected) handleAfterLeave(previous);
      return;
    }
    previouslyFocused = document.activeElement instanceof HTMLElement ? document.activeElement : null;
    if (!dialog.open) dialog.showModal();
    pushModalHost(dialog);
  },
  { flush: 'post' },
);

onBeforeUnmount(() => {
  if (dialogRef.value) removeModalHost(dialogRef.value);
  restoreFocus();
});

// 背景 (::backdrop) を押したときは <dialog> 自身に click が届く。
// 中で押して背景で離したとき (文字の選択など) は閉じないよう、押し始めも背景だったときだけ閉じる
let pressedOnBackdrop = false;
const handlePointerdown = (event: PointerEvent) => {
  pressedOnBackdrop = event.target === event.currentTarget;
};
// ダブルクリックの 2回目 (detail > 1) は、開くボタンを押した続きなので閉じない
const handleClick = (event: MouseEvent) => {
  if (pressedOnBackdrop && event.detail <= 1 && event.target === event.currentTarget) close();
  pressedOnBackdrop = false;
};
</script>

<template>
  <Transition name="base-dialog" @after-leave="handleAfterLeave">
    <dialog
      v-if="visible"
      ref="dialog"
      class="base-dialog-root"
      :aria-labelledby="titleId"
      @cancel.prevent="close"
      @pointerdown="handlePointerdown"
      @click="handleClick"
    >
      <div class="base-dialog" v-bind="$attrs">
        <div class="base-dialog-header">
          <span :id="titleId" class="base-dialog-title">{{ props.header }}</span>
          <div class="base-dialog-header-actions">
            <BaseButton
              class="base-dialog-close-button"
              severity="secondary"
              text
              rounded
              icon-only
              aria-label="閉じる"
              autofocus
              @click="close"
            >
              <BaseIcon :icon="iconTimes" />
            </BaseButton>
          </div>
        </div>
        <div class="base-dialog-content">
          <slot />
        </div>
      </div>
    </dialog>
  </Transition>
</template>

<style>
/* <dialog> は top layer に出す外枠。見た目はすべて中の .base-dialog が持つ。
   transform を付けると中へ移したトースト (position: fixed) の基準が変わるので、外枠には付けない */
.base-dialog-root {
  max-width: none;
  max-height: none;
  padding: 0;
  margin: auto;
  overflow: visible;
  color: inherit;
  background: none;
  border: 0;
}

.base-dialog-root::backdrop {
  background: rgb(0 0 0 / 40%);
}

/* 開いている間は後ろのページをスクロールさせない (ページは <main> の中でスクロールする) */
:root:has(.base-dialog-root:modal) #app-main {
  overflow: hidden;
}

.base-dialog {
  display: flex;
  flex-direction: column;
  max-height: 90dvh;
  color: var(--app-surface-700);
  outline: none;
  background: var(--app-surface-0);
  border: 1px solid var(--app-surface-200);
  border-radius: 12px;
  box-shadow: 0 1px 3px rgb(0 0 0 / 30%);
}
.base-dialog-header {
  display: flex;
  flex-shrink: 0;
  align-items: center;
  justify-content: space-between;
  padding: 1.5rem;
  anchor-name: --dialog-header;
}

.base-dialog-title {
  font-size: 1.25rem;
  font-weight: 600;
}

.base-dialog-header-actions {
  display: flex;
  gap: 0.5rem;
  align-items: center;
}

.base-dialog-content {
  flex-grow: 1;
  padding: 0 1.5rem 1.5rem;
  overflow-y: auto;
}

/* Vue の Transition は <dialog> 自身のアニメーションの長さで消すタイミングを決める。
   そのため不透明度は外枠で、拡大縮小は中の本体で、暗幕は ::backdrop で動かす */
.base-dialog-enter-active {
  animation: base-dialog-fade-in 300ms cubic-bezier(0.19, 1, 0.22, 1);
}

.base-dialog-enter-active .base-dialog {
  animation: base-dialog-scale-in 300ms cubic-bezier(0.19, 1, 0.22, 1);
}

.base-dialog-enter-active::backdrop {
  animation: base-dialog-mask-in 0.3s;
}

.base-dialog-leave-active {
  animation: base-dialog-fade-out 300ms cubic-bezier(0.19, 1, 0.22, 1) forwards;
}

.base-dialog-leave-active .base-dialog {
  animation: base-dialog-scale-out 300ms cubic-bezier(0.19, 1, 0.22, 1) forwards;
}

.base-dialog-leave-active::backdrop {
  animation: base-dialog-mask-out 0.3s forwards;
}

@keyframes base-dialog-fade-in {
  from {
    opacity: 0;
  }
}

@keyframes base-dialog-fade-out {
  to {
    opacity: 0;
  }
}

@keyframes base-dialog-scale-in {
  from {
    transform: scale(0.93);
  }
}

@keyframes base-dialog-scale-out {
  to {
    transform: scale(0.93);
  }
}

@keyframes base-dialog-mask-in {
  from {
    background: transparent;
  }
}

@keyframes base-dialog-mask-out {
  to {
    background: transparent;
  }
}
</style>
